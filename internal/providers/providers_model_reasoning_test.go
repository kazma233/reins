package providers

import (
	"path/filepath"
	"strings"
	"testing"

	"reins/internal/agents"
)

var perModelReasoningTestAdapters = []struct {
	name string
	app  ProviderApp
}{
	{"opencode", agentsOpencode},
	{"pi", agentsPi},
	{"grokbuild", agentsGrokbuild},
	{"dsh", agentsDsh},
}

func applyModelReasoning(t *testing.T, home *isolated, providerID string, app ProviderApp, models []string, defaultModel string, levels map[string]ReasoningLevel) {
	t.Helper()
	input := plan(providerID, app, models, defaultModel, nil)
	input.ModelReasoningLevels = levels
	if _, err := applyProviderInner(home.store, home.env, input); err != nil {
		t.Fatalf("apply %s → %s: %v", providerID, app, err)
	}
}

func entryForProvider(t *testing.T, state *ProvidersState, app ProviderApp, providerID string) ProviderAppEntry {
	t.Helper()
	appState := findAppState(t, state, app)
	for _, entry := range appState.Entries {
		if entry.ProviderID != nil && *entry.ProviderID == providerID {
			return entry
		}
	}
	t.Fatalf("%s 中找不到平台 %s 的条目：%+v", app, providerID, appState.Entries)
	return ProviderAppEntry{}
}

func TestPerModelDefaultReasoningApplyAndInspect(t *testing.T) {
	adapters := []struct {
		name string
		app  ProviderApp
	}{
		{"codex", agents.ProviderCodex},
		{"claude", agents.ProviderClaude},
		{"opencode", agents.ProviderOpencode},
		{"pi", agents.ProviderPi},
		{"grokbuild", agents.ProviderGrokbuild},
	}
	levels := map[string]ReasoningLevel{"model-a": ReasoningHigh, "model-b": ReasoningLow}
	for _, tc := range adapters {
		t.Run(tc.name, func(t *testing.T) {
			home := newIsolated(t)
			protocol := ProtocolOpenaiResponses
			if tc.app == agents.ProviderClaude {
				protocol = ProtocolAnthropicMessages
			}
			home.seedProviderWithModels(t, "p1", protocol, "https://p1.test/v1", []string{"model-a", "model-b"})
			applyModelReasoning(t, home, "p1", tc.app, []string{"model-a", "model-b"}, "model-a", levels)

			state := home.state(t)
			appState := findAppState(t, state, tc.app)
			if !appState.PerModelReasoning {
				t.Fatalf("%s 应声明 PerModelReasoning", tc.app)
			}
			entry := entryForProvider(t, state, tc.app, "p1")
			for modelID, want := range levels {
				if got := entry.ModelReasoningLevels[modelID]; got != want {
					t.Fatalf("%s 模型 %s 反读思考等级 = %q，want %q（全部：%+v）", tc.app, modelID, got, want, entry.ModelReasoningLevels)
				}
			}
		})
	}
}

func TestPerModelReasoningIgnoredForUnsupportedTools(t *testing.T) {
	levels := map[string]ReasoningLevel{"model-a": ReasoningHigh}
	for _, app := range []ProviderApp{agents.ProviderDsh, agents.ProviderZcode} {
		t.Run(string(app), func(t *testing.T) {
			home := newIsolated(t)
			home.seedProviderWithModels(t, "p1", ProtocolOpenaiResponses, "https://p1.test/v1", []string{"model-a"})
			applyModelReasoning(t, home, "p1", app, []string{"model-a"}, "model-a", levels)
			state := home.state(t)
			appState := findAppState(t, state, app)
			if appState.PerModelReasoning {
				t.Fatalf("%s 不应声明 PerModelReasoning", app)
			}
			entry := entryForProvider(t, state, app, "p1")
			if len(entry.ModelReasoningLevels) != 0 {
				t.Fatalf("%s 应忽略逐模型思考等级：%+v", app, entry.ModelReasoningLevels)
			}
		})
	}
}

func TestModelReasoningLevelsDisplayDoesNotMergeGlobal(t *testing.T) {
	t.Run("claude", func(t *testing.T) {
		home := newIsolated(t)
		home.seedProvider(t, "agg", ProtocolAnthropicMessages, "https://agg.test/api")
		path := mustClaudeSettingsPath(t, home.env)
		mustMkdirAll(t, filepath.Dir(path))
		mustWrite(t, path, `{"env":{"ANTHROPIC_BASE_URL":"https://agg.test/api"},"model":"model-a","effortLevel":"high"}`)

		state := home.state(t)
		entry := entryForProvider(t, state, agentsClaude, "agg")
		if len(entry.ModelReasoningLevels) != 0 {
			t.Fatalf("只有全局 effortLevel 时不应显示模型思考等级：%+v", entry.ModelReasoningLevels)
		}

		mustWrite(t, path, `{"env":{"ANTHROPIC_BASE_URL":"https://agg.test/api"},"model":"model-a","effortLevel":"high","modelSettings":{"model-a":{"effortLevel":"low"}}}`)
		state = home.state(t)
		entry = entryForProvider(t, state, agentsClaude, "agg")
		if len(entry.ModelReasoningLevels) != 1 || entry.ModelReasoningLevels["model-a"] != ReasoningLow {
			t.Fatalf("应如实展示 modelSettings 中的模型等级：%+v", entry.ModelReasoningLevels)
		}
	})

	t.Run("pi", func(t *testing.T) {
		home := newIsolated(t)
		home.seedProviderWithModels(t, "p1", ProtocolOpenaiResponses, "https://p1.test/v1", []string{"model-a"})
		home.apply(t, "p1", agentsPi, []string{"model-a"}, "model-a", levelPtr(ReasoningHigh))

		state := home.state(t)
		entry := entryForProvider(t, state, agentsPi, "p1")
		if len(entry.ModelReasoningLevels) != 0 {
			t.Fatalf("只有全局 defaultThinkingLevel 时不应显示模型思考等级：%+v", entry.ModelReasoningLevels)
		}

		applyModelReasoning(t, home, "p1", agentsPi, []string{"model-a"}, "model-a", map[string]ReasoningLevel{"model-a": ReasoningMedium})
		state = home.state(t)
		entry = entryForProvider(t, state, agentsPi, "p1")
		if len(entry.ModelReasoningLevels) != 1 || entry.ModelReasoningLevels["model-a"] != ReasoningMedium {
			t.Fatalf("应如实展示 modelThinkingLevels 中的模型等级：%+v", entry.ModelReasoningLevels)
		}
	})
}

func TestClaudeModelSettingsMergePreservesOtherFields(t *testing.T) {
	home := newIsolated(t)
	path := mustClaudeSettingsPath(t, home.env)
	mustMkdirAll(t, filepath.Dir(path))
	mustWrite(t, path, `{"modelSettings":{"model-a":{"maxEffortLevel":"max"},"claude-other":{"effortLevel":"low"}}}`)
	home.seedProviderWithModels(t, "agg", ProtocolAnthropicMessages, "https://agg.test/api", []string{"model-a", "model-b"})

	applyModelReasoning(t, home, "agg", agentsClaude, []string{"model-a", "model-b"}, "model-a", map[string]ReasoningLevel{
		"model-a": ReasoningHigh,
		"model-b": ReasoningMedium,
	})
	applied := mustJSON(t, mustRead(t, path))
	if jstr(t, applied, "modelSettings", "model-a", "effortLevel") != "high" {
		t.Fatalf("model-a effortLevel: %v", jopt(applied, "modelSettings", "model-a"))
	}
	if jstr(t, applied, "modelSettings", "model-a", "maxEffortLevel") != "max" {
		t.Fatalf("已有 modelSettings 字段应保留：%v", jopt(applied, "modelSettings", "model-a"))
	}
	if jstr(t, applied, "modelSettings", "model-b", "effortLevel") != "medium" {
		t.Fatalf("model-b effortLevel: %v", jopt(applied, "modelSettings", "model-b"))
	}
	if jstr(t, applied, "modelSettings", "claude-other", "effortLevel") != "low" {
		t.Fatalf("其他模型设置应保留：%v", jopt(applied, "modelSettings"))
	}
	if jopt(applied, "effortLevel") != nil {
		t.Fatalf("未传 DefaultReasoningLevel 时不应写顶层 effortLevel：%v", applied["effortLevel"])
	}
}

func TestClaudeModelSettingsClearsEmptyLevelAndEntry(t *testing.T) {
	home := newIsolated(t)
	path := mustClaudeSettingsPath(t, home.env)
	mustMkdirAll(t, filepath.Dir(path))
	mustWrite(t, path, `{"modelSettings":{"model-a":{"effortLevel":"low","maxEffortLevel":"max"},"model-b":{"effortLevel":"low"},"claude-other":{"effortLevel":"low"}}}`)
	home.seedProviderWithModels(t, "agg", ProtocolAnthropicMessages, "https://agg.test/api", []string{"model-a", "model-b"})

	applyModelReasoning(t, home, "agg", agentsClaude, []string{"model-a", "model-b"}, "model-a", map[string]ReasoningLevel{
		"model-a": "",
		"model-b": "",
	})
	applied := mustJSON(t, mustRead(t, path))
	if _, has := jopt(applied, "modelSettings", "model-a").(map[string]any)["effortLevel"]; has {
		t.Fatalf("空值应清除 model-a 的 effortLevel：%v", jopt(applied, "modelSettings", "model-a"))
	}
	if jstr(t, applied, "modelSettings", "model-a", "maxEffortLevel") != "max" {
		t.Fatalf("清除 effortLevel 时应保留其他字段：%v", jopt(applied, "modelSettings", "model-a"))
	}
	if jopt(applied, "modelSettings", "model-b") != nil {
		t.Fatalf("清除后空条目应移除：%v", jopt(applied, "modelSettings", "model-b"))
	}
	if jstr(t, applied, "modelSettings", "claude-other", "effortLevel") != "low" {
		t.Fatalf("其他模型设置应保留：%v", jopt(applied, "modelSettings"))
	}
}

func TestPiRemoveCleansModelThinkingLevelsPrefix(t *testing.T) {
	t.Run("keeps other provider keys", func(t *testing.T) {
		home := newIsolated(t)
		home.seedProviderWithModels(t, "p1", ProtocolOpenaiResponses, "https://p1.test/v1", []string{"model-a"})
		settingsPath := mustPiSettingsPath(t, home.env)
		mustMkdirAll(t, filepath.Dir(settingsPath))
		mustWrite(t, settingsPath, `{"modelThinkingLevels":{"external/model-x":"low"}}`)
		applyModelReasoning(t, home, "p1", agentsPi, []string{"model-a"}, "model-a", map[string]ReasoningLevel{"model-a": ReasoningHigh})
		before := mustJSON(t, mustRead(t, settingsPath))
		if jstr(t, before, "modelThinkingLevels", "reins-p1/model-a") != "high" {
			t.Fatalf("应用后应写入本平台键：%v", jopt(before, "modelThinkingLevels"))
		}
		if err := home.removeFrom(t, "p1", agentsPi); err != nil {
			t.Fatalf("remove: %v", err)
		}
		after := mustJSON(t, mustRead(t, settingsPath))
		if jopt(after, "modelThinkingLevels", "reins-p1/model-a") != nil {
			t.Fatalf("移除应清理本平台前缀键：%v", jopt(after, "modelThinkingLevels"))
		}
		if jstr(t, after, "modelThinkingLevels", "external/model-x") != "low" {
			t.Fatalf("其他 provider 的键应保留：%v", jopt(after, "modelThinkingLevels"))
		}
	})

	t.Run("removes empty map", func(t *testing.T) {
		home := newIsolated(t)
		home.seedProviderWithModels(t, "p1", ProtocolOpenaiResponses, "https://p1.test/v1", []string{"model-a"})
		applyModelReasoning(t, home, "p1", agentsPi, []string{"model-a"}, "model-a", map[string]ReasoningLevel{"model-a": ReasoningHigh})
		settingsPath := mustPiSettingsPath(t, home.env)
		if err := home.removeFrom(t, "p1", agentsPi); err != nil {
			t.Fatalf("remove: %v", err)
		}
		after := mustJSON(t, mustRead(t, settingsPath))
		if _, has := after["modelThinkingLevels"]; has {
			t.Fatalf("前缀键清空后应删除 modelThinkingLevels：%v", after)
		}
	})
}

func TestGrokPerModelDefaultLevelDowngradedToMenu(t *testing.T) {
	home := newIsolated(t)
	input := providerInput("p1", ProtocolOpenaiChatCompletions, "https://p1.test/v1")
	reasoning := true
	input.Models = []ProviderModelInput{{
		ID:              "model-a",
		Label:           "Model A",
		Reasoning:       &reasoning,
		ReasoningLevels: []ReasoningLevel{ReasoningLow, ReasoningHigh, ReasoningMax},
	}}
	if _, err := home.store.Upsert(input); err != nil {
		t.Fatal(err)
	}
	applyPlan := plan("p1", agentsGrokbuild, []string{"model-a"}, "model-a", nil)
	applyPlan.ModelReasoningLevels = map[string]ReasoningLevel{"model-a": ReasoningXhigh}

	preview, err := previewApplyInner(home.store, home.env, applyPlan)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if joined := strings.Join(preview.Warnings, "\n"); !strings.Contains(joined, "已降为 high") {
		t.Fatalf("预警告应包含降档结果：%+v", preview.Warnings)
	}
	result, err := applyProviderInner(home.store, home.env, applyPlan)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if joined := strings.Join(result.Warnings, "\n"); !strings.Contains(joined, "已降为 high") {
		t.Fatalf("apply warnings = %+v", result.Warnings)
	}
	content := mustRead(t, mustGrokConfigPath(t, home.env))
	if !strings.Contains(content, `default_reasoning_effort = 'high'`) {
		t.Fatalf("降档后的等级应写入默认档：\n%s", content)
	}
	entry := entryForProvider(t, home.state(t), agentsGrokbuild, "p1")
	if got := entry.ModelReasoningLevels["model-a"]; got != ReasoningHigh {
		t.Fatalf("反读模型默认档 = %q，want high", got)
	}
}

func TestGrokPerModelNonReasoningDefaultWarnsAndPreservesExistingLevel(t *testing.T) {
	home := newIsolated(t)
	input := providerInput("p1", ProtocolOpenaiChatCompletions, "https://p1.test/v1")
	reasoning := false
	input.Models = []ProviderModelInput{{ID: "model-a", Label: "Model A", Reasoning: &reasoning}}
	if _, err := home.store.Upsert(input); err != nil {
		t.Fatal(err)
	}
	path := mustGrokConfigPath(t, home.env)
	mustMkdirAll(t, filepath.Dir(path))
	mustWrite(t, path, "[models]\ndefault = \"reins-p1--model-a\"\ndefault_reasoning_effort = \"high\"\n")
	applyPlan := plan("p1", agentsGrokbuild, []string{"model-a"}, "model-a", nil)
	applyPlan.ModelReasoningLevels = map[string]ReasoningLevel{"model-a": ""}

	preview, err := previewApplyInner(home.store, home.env, applyPlan)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if joined := strings.Join(preview.Warnings, "\n"); !strings.Contains(joined, "不支持思考等级") || !strings.Contains(joined, "跳过默认思考等级写入") {
		t.Fatalf("非推理默认模型应发出跳过写入警告：%+v", preview.Warnings)
	}
	result, err := applyProviderInner(home.store, home.env, applyPlan)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if joined := strings.Join(result.Warnings, "\n"); !strings.Contains(joined, "不支持思考等级") {
		t.Fatalf("apply warnings = %+v", result.Warnings)
	}
	content := mustRead(t, path)
	if !strings.Contains(content, `default_reasoning_effort = "high"`) {
		t.Fatalf("非推理默认模型应跳过写入并保留已有默认档：\n%s", content)
	}
	if !strings.Contains(content, "supports_reasoning_effort = false") {
		t.Fatalf("非推理模型仍应写显式 false：\n%s", content)
	}
}

func TestCodexUnsupportedPerModelReasoningLevelWarnsAndSkips(t *testing.T) {
	home := newIsolated(t)
	home.seedProviderWithModels(t, "p1", ProtocolOpenaiResponses, "https://p1.test/v1", []string{"model-a"})
	applyPlan := plan("p1", agentsCodex, []string{"model-a"}, "model-a", nil)
	applyPlan.ModelReasoningLevels = map[string]ReasoningLevel{"model-a": ReasoningOff}

	preview, err := previewApplyInner(home.store, home.env, applyPlan)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	joined := strings.Join(preview.Warnings, "\n")
	if !strings.Contains(joined, "Codex 不支持思考等级 none") || !strings.Contains(joined, "跳过模型 model-a 的默认思考等级写入") {
		t.Fatalf("不支持的逐模型档位应跳过并警告：%+v", preview.Warnings)
	}
	result, err := applyProviderInner(home.store, home.env, applyPlan)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if joined := strings.Join(result.Warnings, "\n"); !strings.Contains(joined, "跳过模型 model-a") {
		t.Fatalf("apply warnings = %+v", result.Warnings)
	}
	catalogPath, err := codexCatalogPath(home.env)
	if err != nil {
		t.Fatalf("codex catalog path: %v", err)
	}
	catalog := mustRead(t, catalogPath)
	if strings.Contains(catalog, "default_reasoning_level") {
		t.Fatalf("不支持的档位不应写入 Codex 目录默认档：\n%s", catalog)
	}
}
