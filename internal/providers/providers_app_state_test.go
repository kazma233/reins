// 应用状态反显的跨工具共用行为：能力表（不写入的模型元数据）、默认思考
// 等级回读、定点反显与全量状态一致、漂移与协议门控（对齐 tests/providers.rs
// 的共用一节）。
package providers

import (
	"slices"
	"strings"
	"testing"
)

// 应用弹窗的「不写入的模型元数据」清单来自能力表：各工具都写窗口，Claude
// 另写最大输出，OpenCode 与 Pi 与 ZCode 四类全覆盖，Grok 缺最大输出与图像
// 输入，Codex 缺最大输出，dsh 缺"推理能力"布尔（只能经思考等级字典或显式
// false 间接表达）。
func TestAppStatesDeclareUnwrittenModelFields(t *testing.T) {
	home := newIsolated(t)
	state := home.state(t)
	fields := func(app ProviderApp) []string {
		return findAppState(t, state, app).UnwrittenModelFields
	}

	assertStringSlice(t, fields(agentsGrokbuild), "最大输出", "图像输入")
	assertStringSlice(t, fields(agentsCodex), "最大输出")
	codexState := findAppState(t, state, agentsCodex)
	assertStringSlice(t, codexState.ApplyNotes, CodexRestartHint)
	if !slices.Contains(codexState.BehaviorNotes, CodexRestartHint) {
		t.Fatalf("Codex ApplyNotes 应并入 BehaviorNotes：%v", codexState.BehaviorNotes)
	}
	assertStringSlice(t, fields(agentsClaude), "图像输入", "推理能力")
	if len(fields(agentsOpencode)) != 0 {
		t.Fatalf("opencode：%v", fields(agentsOpencode))
	}
	if len(fields(agentsPi)) != 0 {
		t.Fatalf("pi：%v", fields(agentsPi))
	}
	// ZCode 四类都有落点：思考档位写 optionSpecs.reasoningLevel.values。
	if len(fields(agentsZcode)) != 0 {
		t.Fatalf("zcode：%v", fields(agentsZcode))
	}
	// dsh 的模型条目（PiAiModelProfile）有 contextWindow/maxTokens/input/
	// reasoningEfforts 落点；"推理能力"布尔本身没有独立字段。
	assertStringSlice(t, fields(agentsDsh), "推理能力")
}

// 反读当前默认思考等级：应用弹窗据此预选，重新应用才不会悄悄改掉它。
func TestAppliedReasoningLevelIsReadBackForEachApp(t *testing.T) {
	cases := []struct {
		app      ProviderApp
		protocol ProviderProtocol
	}{
		{agentsCodex, ProtocolOpenaiResponses},
		{agentsClaude, ProtocolAnthropicMessages},
		{agentsOpencode, ProtocolOpenaiChatCompletions},
		{agentsPi, ProtocolOpenaiChatCompletions},
		{agentsGrokbuild, ProtocolOpenaiChatCompletions},
		{agentsDsh, ProtocolOpenaiChatCompletions},
	}
	for _, testCase := range cases {
		home := newIsolated(t)
		home.seedProvider(t, "p1", testCase.protocol, "https://p1.test/v1")
		home.apply(t, "p1", testCase.app, []string{"model-a"}, "model-a", new(ReasoningHigh))

		state := home.state(t)
		appState := findAppState(t, state, testCase.app)
		if appState.DefaultReasoningLevel == nil || *appState.DefaultReasoningLevel != ReasoningHigh {
			t.Fatalf("%s 反读等级：%v", testCase.app, appState.DefaultReasoningLevel)
		}
	}
}

// 旧版 providers.yaml 的 app_settings 默认档在工具配置反读不到时作为回退
// 初值；配置里已有档位时以配置为准，不允许旧设置覆盖。
func TestLegacyAppReasoningLevelSeedsMissingConfigReadback(t *testing.T) {
	home := newIsolated(t)
	seedOpencodeFile(t, home, 0, `{}`)
	home.seedProvider(t, "p1", ProtocolOpenaiResponses, "https://p1.test/v1")
	home.apply(t, "p1", agentsOpencode, []string{"model-a"}, "model-a", nil)
	if err := home.store.SetAppReasoningLevel(agentsOpencode, new(ReasoningMax)); err != nil {
		t.Fatal(err)
	}

	state := home.state(t)
	opencode := findAppState(t, state, agentsOpencode)
	if opencode.DefaultReasoningLevel == nil || *opencode.DefaultReasoningLevel != ReasoningMax {
		t.Fatalf("配置无反读档位时应回退到旧设置 max：%v", opencode.DefaultReasoningLevel)
	}
	if opencode.AppReasoningLevel == nil || *opencode.AppReasoningLevel != ReasoningMax {
		t.Fatalf("appReasoningLevel 应保留旧设置：%v", opencode.AppReasoningLevel)
	}

	// 配置里写入 high 后，旧设置 max 不得覆盖反读结果。
	home.apply(t, "p1", agentsOpencode, []string{"model-a"}, "model-a", new(ReasoningHigh))
	state = home.state(t)
	opencode = findAppState(t, state, agentsOpencode)
	if opencode.DefaultReasoningLevel == nil || *opencode.DefaultReasoningLevel != ReasoningHigh {
		t.Fatalf("配置已有档位时应以配置为准：%v", opencode.DefaultReasoningLevel)
	}
}

// 定点反显（写操作后按工具刷新）与全量状态里的同一张卡片一致。
func TestAppStateInnerMatchesFullStateEntry(t *testing.T) {
	home := newIsolated(t)
	home.seedModel(t, "p1", "model-a")
	home.apply(t, "p1", agentsGrokbuild, []string{"model-a"}, "model-a", nil)

	full := home.state(t)
	expected := findAppState(t, full, agentsGrokbuild)
	single, err := appStateInner(home.store, home.env, agentsGrokbuild, "")
	if err != nil {
		t.Fatalf("app state: %v", err)
	}
	if !reflectDeepEqual(*single, *expected) {
		t.Fatalf("定点反显应与全量状态一致：\n%+v\n---\n%+v", *single, *expected)
	}
}

func TestDriftedBaseURLIsReportedAndProtocolGateBlocksApply(t *testing.T) {
	home := newIsolated(t)
	home.seedModel(t, "p1", "model-a")
	home.apply(t, "p1", agentsCodex, []string{"model-a"}, "model-a", nil)

	// 平台 base_url 变化 → 反显为漂移。
	home.seedModel(t, "p1", "model-a")
	if _, err := home.store.Upsert(providerInput("p1", ProtocolOpenaiResponses, "https://p1.test/v2")); err != nil {
		t.Fatal(err)
	}
	state := home.state(t)
	codex := findAppState(t, state, agentsCodex)
	if codex.Entries[0].Status != EntryStatusDrifted {
		t.Fatalf("status: %s", codex.Entries[0].Status)
	}

	// 协议不兼容：chat_completions 平台不能应用到 Codex。
	home.seedProvider(t, "p2", ProtocolOpenaiChatCompletions, "https://p2.test/v1")
	_, err := applyProviderInner(home.store, home.env,
		plan("p2", agentsCodex, []string{"model-a"}, "model-a", nil))
	if err == nil {
		t.Fatal("协议不兼容应报错")
	}
	if !strings.Contains(err.Error(), "不支持") {
		t.Fatalf("错误文案不符：%s", err.Error())
	}
}
