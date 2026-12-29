package providers

import (
	"slices"
	"testing"

	"reins/internal/agents"
	domain "reins/internal/providers"
)

func profileAppState(profile string, providerID string, defaultModel string, level *domain.ReasoningLevel) domain.ProviderAppState {
	return appState(func(s *domain.ProviderAppState) {
		s.App = agents.ProviderDsh
		s.Profile = profile
		s.Additive = true
		s.PerModelReasoning = false
		s.SupportedProtocols = []domain.ProviderProtocol{
			domain.ProtocolOpenaiResponses, domain.ProtocolOpenaiChatCompletions, domain.ProtocolAnthropicMessages,
		}
		s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}
		s.DefaultReasoningLevel = level
		s.Entries = []domain.ProviderAppEntry{testEntry(providerID, func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"model-a", "model-b"}
			if defaultModel != "" {
				e.DefaultModelID = new(defaultModel)
			}
		})}
	})
}

func TestPROV22DshProfileModelRules(t *testing.T) {
	provider := testProvider(func(p *domain.ProviderView) {
		p.Models = []domain.ProviderModelView{testModel("model-a"), testModel("model-b")}
	})
	desktop := profileAppState("desktop", "openrouter", "model-a", levelPointer(domain.ReasoningLow))
	web := profileAppState("web", "openrouter", "model-b", levelPointer(domain.ReasoningHigh))
	state := stateOf([]domain.ProviderAppState{desktop, web, appState(func(s *domain.ProviderAppState) {
		s.App = agents.ProviderCodex
		s.Additive = false
		s.PerModelReasoning = true
		s.Entries = []domain.ProviderAppEntry{testEntry("openrouter", func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"model-a"}
		})}
	})}, []domain.ProviderView{provider})

	// 目标身份、展示名与 key 规则。
	if got := targetOfApp(agents.ProviderCodex); got.key() != "codex" || got.label() != "Codex" {
		t.Fatalf("non-dsh target = %q %q", got.key(), got.label())
	}
	webTarget := providerTarget{App: agents.ProviderDsh, Profile: "web"}
	if webTarget.key() != "dsh-web" || webTarget.label() != "DeepSeek Harness · web" {
		t.Fatalf("dsh target = %q %q", webTarget.key(), webTarget.label())
	}

	// findAppState 按 (app, profile) 精确匹配。
	if got := findAppState(&state, agents.ProviderDsh, "web"); got == nil || got.Profile != "web" {
		t.Fatalf("find web = %+v", got)
	}
	if got := findAppState(&state, agents.ProviderDsh, "desktop"); got == nil || got.Profile != "desktop" {
		t.Fatalf("find desktop = %+v", got)
	}
	if got := findAppState(&state, agents.ProviderDsh, "missing"); got != nil {
		t.Fatalf("missing profile should be nil: %+v", got)
	}
	if got := findAppState(&state, agents.ProviderDsh, ""); got != nil {
		t.Fatalf("empty profile must not match dsh targets: %+v", got)
	}

	// 已应用目标是 (app, profile) 列表，两个 profile 独立。
	gotApplied := providerAppliedTargets(state, "openrouter")
	wantApplied := []providerTarget{{App: agents.ProviderDsh, Profile: "desktop"}, {App: agents.ProviderDsh, Profile: "web"}, targetOfApp(agents.ProviderCodex)}
	if !slices.Equal(gotApplied, wantApplied) {
		t.Fatalf("applied targets = %v, want %v", gotApplied, wantApplied)
	}

	// 应用目标列表逐 profile 展开，状态由各自 profile state 决定。
	targets := providerApplyTargets(state, provider)
	gotTargets := make([]providerTarget, 0, len(targets))
	for _, target := range targets {
		gotTargets = append(gotTargets, targetOfState(target.AppState))
	}
	if !slices.Equal(gotTargets, wantApplied) {
		t.Fatalf("apply targets = %v, want %v", gotTargets, wantApplied)
	}

	// 应用输入带 profile。
	input := providerApplyInput(&web, provider, webTarget, applySelection{
		ModelIDs: []string{"model-a", "model-b"}, DefaultModelID: "model-b",
		DefaultReasoningLevel: nil,
	})
	if input.App != agents.ProviderDsh || input.Profile != "web" {
		t.Fatalf("apply input target = %s/%q", input.App, input.Profile)
	}

	// 同步候选逐 profile 展开，label 使用目标名。
	syncApps := providerSyncApps(state, provider)
	if len(syncApps) != 3 || syncApps[0].Target != (providerTarget{App: agents.ProviderDsh, Profile: "desktop"}) ||
		syncApps[1].Target != webTarget || syncApps[2].Target != targetOfApp(agents.ProviderCodex) {
		t.Fatalf("sync apps = %+v", syncApps)
	}
	blocked := providerSyncTargets([]providerSyncApp{
		{Target: webTarget, Blockers: []string{"未设 API Key。"}},
		{Target: targetOfApp(agents.ProviderDsh), Blockers: []string{"协议不兼容。"}},
	})
	if len(blocked.Targets) != 0 || !slices.Equal(blocked.SkipLines, []string{
		"DeepSeek Harness · web（未设 API Key）",
		"DeepSeek Harness（协议不兼容）",
	}) {
		t.Fatalf("blocked sync targets = %+v", blocked)
	}

	// 初始选择合并多个 profile 的已写模型；sync 输入按目标 profile 取当前默认。
	if got := initialSyncSelection(state, provider, []providerTarget{webTarget, targetOfApp(agents.ProviderCodex)}); !slices.Equal(got, []string{"model-a", "model-b"}) {
		t.Fatalf("initial sync selection = %v", got)
	}
	webInput := providerSyncInput(state, provider, webTarget, []string{"model-a", "model-b"}, nil)
	if webInput.App != agents.ProviderDsh || webInput.Profile != "web" || webInput.DefaultModelID != "model-b" ||
		webInput.DefaultReasoningLevel == nil || *webInput.DefaultReasoningLevel != domain.ReasoningHigh {
		t.Fatalf("web sync input = %+v", webInput)
	}
	desktopInput := providerSyncInput(state, provider, providerTarget{App: agents.ProviderDsh, Profile: "desktop"}, []string{"model-a", "model-b"}, nil)
	if desktopInput.Profile != "desktop" || desktopInput.DefaultModelID != "model-a" ||
		desktopInput.DefaultReasoningLevel == nil || *desktopInput.DefaultReasoningLevel != domain.ReasoningLow {
		t.Fatalf("desktop sync input = %+v", desktopInput)
	}

	// 逐模型思考等级提示按目标名去重展示，DSH 两个 profile 均标记不支持。
	supported, unsupported := perModelReasoningAppLabels([]domain.ProviderAppState{desktop, web, state.Apps[2]})
	if !slices.Equal(supported, []string{"Codex"}) || !slices.Equal(unsupported, []string{"DeepSeek Harness · desktop", "DeepSeek Harness · web"}) {
		t.Fatalf("reasoning labels supported=%v unsupported=%v", supported, unsupported)
	}
}
