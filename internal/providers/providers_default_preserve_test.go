package providers

import "testing"

func applyPreserve(t *testing.T, home *isolated, providerID string, app ProviderApp, models []string, defaultModel string, level *ReasoningLevel, preserve bool) {
	t.Helper()
	input := plan(providerID, app, models, defaultModel, level)
	input.PreserveDefaultModel = preserve
	if _, err := applyProviderInner(home.store, home.env, input); err != nil {
		t.Fatalf("apply %s → %s: %v", providerID, app, err)
	}
}

func appProviderDefault(t *testing.T, state *ProvidersState, app ProviderApp, providerID string) string {
	t.Helper()
	entry := entryForProvider(t, state, app, providerID)
	if entry.DefaultModelID != nil {
		return *entry.DefaultModelID
	}
	return ""
}

func TestAdditiveAdaptersPreserveDefaultModelOnAutoApply(t *testing.T) {
	for _, tc := range perModelReasoningTestAdapters {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("preserves other provider default", func(t *testing.T) {
				home := newIsolated(t)
				home.seedProviderWithModels(t, "p1", ProtocolOpenaiResponses, "https://p1.test/v1", []string{"m1"})
				home.seedProviderWithModels(t, "p2", ProtocolOpenaiResponses, "https://p2.test/v1", []string{"m2"})
				applyPreserve(t, home, "p1", tc.app, []string{"m1"}, "m1", levelPtr(ReasoningHigh), false)
				applyPreserve(t, home, "p2", tc.app, []string{"m2"}, "m2", levelPtr(ReasoningLow), true)

				state := home.state(t)
				if got := appProviderDefault(t, state, tc.app, "p1"); got != "m1" {
					t.Fatalf("同步其他平台后应保留原默认模型 m1，实际 %q", got)
				}
				if got := appProviderDefault(t, state, tc.app, "p2"); got != "" {
					t.Fatalf("同步不应把 p2 设为默认，实际 %q", got)
				}
				appState := findAppState(t, state, tc.app)
				if appState.DefaultReasoningLevel == nil || *appState.DefaultReasoningLevel != ReasoningHigh {
					t.Fatalf("同步其他平台后应保留原默认思考等级 high，实际 %v", appState.DefaultReasoningLevel)
				}

				// 显式切换默认（工具抽屉）不带保留标记，必须覆盖现有默认。
				applyPreserve(t, home, "p2", tc.app, []string{"m2"}, "m2", levelPtr(ReasoningLow), false)
				state = home.state(t)
				if got := appProviderDefault(t, state, tc.app, "p2"); got != "m2" {
					t.Fatalf("显式切换应写入 p2 默认 m2，实际 %q", got)
				}
				if got := appProviderDefault(t, state, tc.app, "p1"); got != "" {
					t.Fatalf("显式切换后 p1 不应仍是默认，实际 %q", got)
				}
				appState = findAppState(t, state, tc.app)
				if appState.DefaultReasoningLevel == nil || *appState.DefaultReasoningLevel != ReasoningLow {
					t.Fatalf("显式切换后默认思考等级应为 low，实际 %v", appState.DefaultReasoningLevel)
				}
			})

			t.Run("sets default when absent", func(t *testing.T) {
				home := newIsolated(t)
				home.seedProviderWithModels(t, "p2", ProtocolOpenaiResponses, "https://p2.test/v1", []string{"m2"})
				applyPreserve(t, home, "p2", tc.app, []string{"m2"}, "m2", levelPtr(ReasoningHigh), true)
				state := home.state(t)
				if got := appProviderDefault(t, state, tc.app, "p2"); got != "m2" {
					t.Fatalf("没有默认模型时应写入首个已选模型 m2，实际 %q", got)
				}
			})

			t.Run("replaces removed own default", func(t *testing.T) {
				home := newIsolated(t)
				home.seedProviderWithModels(t, "p1", ProtocolOpenaiResponses, "https://p1.test/v1", []string{"m1", "m2"})
				applyPreserve(t, home, "p1", tc.app, []string{"m1", "m2"}, "m1", levelPtr(ReasoningHigh), false)
				applyPreserve(t, home, "p1", tc.app, []string{"m2"}, "m2", levelPtr(ReasoningLow), true)
				state := home.state(t)
				if got := appProviderDefault(t, state, tc.app, "p1"); got != "m2" {
					t.Fatalf("本次移除默认模型后应改为已选首项 m2，实际 %q", got)
				}
			})
		})
	}
}

func TestOpencodePreserveDefaultModelUsesEffectiveDefaultAcrossFiles(t *testing.T) {
	home := newIsolated(t)
	home.seedProviderWithModels(t, "p1", ProtocolOpenaiResponses, "https://p1.test/v1", []string{"m1"})
	home.seedProviderWithModels(t, "p2", ProtocolOpenaiResponses, "https://p2.test/v1", []string{"m2"})
	applyPreserve(t, home, "p1", agentsOpencode, []string{"m1"}, "m1", levelPtr(ReasoningHigh), false)
	paths := mustOpencodeCandidatePaths(t, home.env)
	if len(paths) != 2 {
		t.Fatalf("opencode paths = %v", paths)
	}
	// 低优先级 opencode.json 有生效默认，高优先级 opencode.jsonc 存在但无 model 键。
	mustWrite(t, paths[1], "{}")
	applyPreserve(t, home, "p2", agentsOpencode, []string{"m2"}, "m2", levelPtr(ReasoningLow), true)

	jsonc := mustJSON(t, mustRead(t, paths[1]))
	if _, has := jsonc["model"]; has {
		t.Fatalf("不应覆盖低优先级文件里的生效默认：%v", jsonc["model"])
	}
	state := home.state(t)
	if got := appProviderDefault(t, state, agentsOpencode, "p1"); got != "m1" {
		t.Fatalf("生效默认仍应属于 p1 m1，实际 %q", got)
	}
}
