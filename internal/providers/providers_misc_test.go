// 跨工具共用行为：能力表、定点反显一致性、漂移与门控、平台删除、预览
// 脱敏、外部条目（对齐 tests/providers.rs 的对应小节）。
package providers

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	toml "github.com/pelletier/go-toml/v2"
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
		home.apply(t, "p1", testCase.app, []string{"model-a"}, "model-a", levelPtr(ReasoningHigh))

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
	if err := home.store.SetAppReasoningLevel(agentsOpencode, levelPtr(ReasoningMax)); err != nil {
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
	home.apply(t, "p1", agentsOpencode, []string{"model-a"}, "model-a", levelPtr(ReasoningHigh))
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
	single, err := appStateInner(home.store, home.env, agentsGrokbuild)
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

func TestDeleteProviderBlockedByClaudeReferenceThenSucceeds(t *testing.T) {
	home := newIsolated(t)
	home.seedProvider(t, "agg", ProtocolAnthropicMessages, "https://agg.test/api")
	home.apply(t, "agg", agentsClaude, []string{"model-a"}, "model-a", nil)

	_, err := deleteProviderInner(home.store, home.env, "agg")
	if err == nil {
		t.Fatal("Claude 引用中的平台不应允许删除")
	}
	if !strings.Contains(err.Error(), "Claude Code") {
		t.Fatalf("错误应点名 Claude Code：%s", err.Error())
	}

	if err := home.removeFrom(t, "agg", agentsClaude); err != nil {
		t.Fatalf("remove: %v", err)
	}
	result, err := deleteProviderInner(home.store, home.env, "agg")
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if !strings.Contains(result.Detail, "已删除") {
		t.Fatalf("detail: %s", result.Detail)
	}
	state, err := providersStateInner(home.store, home.env)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Providers) != 0 {
		t.Fatalf("providers: %d", len(state.Providers))
	}
	// 明文 Key 随平台条目一起从文件里消失。
	raw := mustRead(t, home.store.ConfigPath())
	if strings.Contains(raw, "sk-test-secret") {
		t.Fatalf("Key 应随删除消失：\n%s", raw)
	}
}

func previewFileBySuffix(t *testing.T, preview *ProviderApplyPreview, suffix string) ProviderFilePreview {
	t.Helper()
	for _, file := range preview.Files {
		if strings.HasSuffix(file.Path, suffix) {
			return file
		}
	}
	t.Fatalf("预览缺少文件后缀 %s：%+v", suffix, preview.Files)
	return ProviderFilePreview{}
}

// renderAllPreviews：把每个文件的旧/新原文拼成一段文本，供预览断言使用。
func renderAllPreviews(t *testing.T, preview *ProviderApplyPreview) string {
	t.Helper()
	var builder strings.Builder
	for _, file := range preview.Files {
		builder.WriteString(file.OldContent)
		builder.WriteString("\n")
		builder.WriteString(file.NewContent)
		builder.WriteString("\n")
	}
	return builder.String()
}

// 预览返回旧/新原文且不写盘；API Key 不做脱敏。
func TestPreviewShowsRawContentAndDoesNotWrite(t *testing.T) {
	home := newIsolated(t)
	home.seedModel(t, "p1", "model-a")

	preview, err := previewApplyInner(home.store, home.env,
		plan("p1", agentsCodex, []string{"model-a"}, "model-a", nil))
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	config := previewFileBySuffix(t, preview, "config.toml")
	if config.Exists || config.OldContent != "" {
		t.Fatalf("目标文件尚不存在应为空旧内容：%+v", config)
	}
	if !strings.Contains(config.NewContent, `experimental_bearer_token = 'sk-test-secret'`) {
		t.Fatalf("预览新内容应直接含真实 Key：\n%s", config.NewContent)
	}
	if strings.Contains(config.NewContent, "******") {
		t.Fatal("不应再出现脱敏占位")
	}
	mustNotExist(t, mustCodexConfigPath(t, home.env))

	// 缺 Key 时预览直接报错。
	home.clearKey(t, "p1")
	if _, err := previewApplyInner(home.store, home.env,
		plan("p1", agentsCodex, []string{"model-a"}, "model-a", nil)); err == nil {
		t.Fatal("缺 Key 预览应报错")
	}
}

// 先 apply 再 preview：旧文件与新内容都返回真实原文，不脱敏。
func TestPreviewAfterApplyShowsRawOldAndNewContent(t *testing.T) {
	home := newIsolated(t)
	home.seedModel(t, "p1", "model-a")

	home.apply(t, "p1", agentsCodex, []string{"model-a"}, "model-a", nil)
	preview, err := previewApplyInner(home.store, home.env,
		plan("p1", agentsCodex, []string{"model-a"}, "model-a", nil))
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	config := previewFileBySuffix(t, preview, "config.toml")
	if !config.Exists || !strings.Contains(config.OldContent, "sk-test-secret") ||
		!strings.Contains(config.NewContent, "sk-test-secret") {
		t.Fatalf("旧/新原文都应含真实 Key：\nold:\n%s\nnew:\n%s", config.OldContent, config.NewContent)
	}
	if strings.Contains(config.OldContent, "******") || strings.Contains(config.NewContent, "******") {
		t.Fatal("不应再出现脱敏占位")
	}
}

func TestRegistrationKeyUsesReinsPrefix(t *testing.T) {
	if got := RegistrationKey("openrouter"); got != "reins-openrouter" {
		t.Fatalf("registration key: %s", got)
	}
}

// TOML 落盘走文档级无损编辑：只改 Reins 自己的键/表，保留用户注释与排版；
// 新建表追加在最近父表子树之后，不重排其他表。
func TestProviderTOMLPreservesCommentsAndAppendsAfterParent(t *testing.T) {
	t.Run("codex", func(t *testing.T) {
		home := newIsolated(t)
		home.seedModel(t, "p1", "model-a")
		path := mustCodexConfigPath(t, home.env)
		mustMkdirAll(t, filepath.Dir(path))
		mustWrite(t, path, "# top user comment\n"+
			"model = 'gpt-5' # user model comment\n\n"+
			"[model_providers.openai]\n"+
			"# user provider comment\n"+
			"name = 'OpenAI' # keep name\n"+
			"base_url = 'https://api.openai.com/v1'\n\n"+
			"# tools block comment\n"+
			"[tools]\n"+
			"web = true\n")

		home.apply(t, "p1", agentsCodex, []string{"model-a"}, "model-a", nil)
		content := mustRead(t, path)
		for _, kept := range []string{
			"# top user comment",
			"# user provider comment",
			"name = 'OpenAI' # keep name",
			"# tools block comment",
			"[tools]\nweb = true\n",
			"model = 'model-a' # user model comment",
		} {
			if !strings.Contains(content, kept) {
				t.Fatalf("应保留用户内容 %q：\n%s", kept, content)
			}
		}
		newTable := strings.Index(content, "[model_providers.reins-p1]")
		openai := strings.Index(content, "base_url = 'https://api.openai.com/v1'")
		tools := strings.Index(content, "# tools block comment")
		if newTable < 0 || openai < 0 || tools < 0 || !(openai < newTable && newTable < tools) {
			t.Fatalf("新表应追加在最近父表子树之后、后续表之前：\n%s", content)
		}
	})

	t.Run("grokbuild", func(t *testing.T) {
		home := newIsolated(t)
		home.seedModel(t, "p1", "model-a")
		path := mustGrokConfigPath(t, home.env)
		mustMkdirAll(t, filepath.Dir(path))
		mustWrite(t, path, "# grok top comment\n"+
			"[model_providers.other]\n"+
			"# other provider comment\n"+
			"base_url = 'https://other.test/v1' # endpoint\n\n"+
			"# grok tools comment\n"+
			"[tools]\n"+
			"web = true\n")

		home.apply(t, "p1", agentsGrokbuild, []string{"model-a"}, "model-a", nil)
		content := mustRead(t, path)
		for _, kept := range []string{
			"# grok top comment",
			"# other provider comment",
			"base_url = 'https://other.test/v1' # endpoint",
			"# grok tools comment",
			"[tools]\nweb = true\n",
		} {
			if !strings.Contains(content, kept) {
				t.Fatalf("应保留用户内容 %q：\n%s", kept, content)
			}
		}
		newTable := strings.Index(content, "[model_providers.reins-p1]")
		other := strings.Index(content, "base_url = 'https://other.test/v1' # endpoint")
		tools := strings.Index(content, "# grok tools comment")
		if newTable < 0 || other < 0 || tools < 0 || !(other < newTable && newTable < tools) {
			t.Fatalf("新表应追加在最近父表子树之后、后续表之前：\n%s", content)
		}
	})
}

// 已有 Reins 表按键级同步：保留表头/键注释，清掉不再写入的旧键；重复应用
// 字节幂等。
func TestProviderTOMLStaleKeyRemovalAndIdempotence(t *testing.T) {
	t.Run("codex", func(t *testing.T) {
		home := newIsolated(t)
		home.seedModel(t, "p1", "model-a")
		path := mustCodexConfigPath(t, home.env)
		mustMkdirAll(t, filepath.Dir(path))
		mustWrite(t, path, "# root comment\n"+
			"model_provider = 'reins-p1'\n"+
			"model = 'old' # keep model comment\n\n"+
			"# provider header comment\n"+
			"[model_providers.reins-p1]\n"+
			"# name comment\n"+
			"name = 'Old' # display comment\n"+
			"base_url = 'https://old.test/v1' # endpoint comment\n"+
			"wire_api = 'responses'\n"+
			"experimental_bearer_token = 'old-token'\n"+
			"stale_key = true\n")

		home.apply(t, "p1", agentsCodex, []string{"model-a"}, "model-a", nil)
		first := mustRead(t, path)
		for _, kept := range []string{
			"# root comment",
			"# provider header comment",
			"# name comment",
			"name = 'Label p1' # display comment",
			"base_url = 'https://p1.test/v1' # endpoint comment",
			"model = 'model-a' # keep model comment",
			"wire_api = 'responses'",
		} {
			if !strings.Contains(first, kept) {
				t.Fatalf("应保留或原位更新 %q：\n%s", kept, first)
			}
		}
		if strings.Contains(first, "stale_key") {
			t.Fatalf("不再写入的旧键应移除：\n%s", first)
		}
		home.apply(t, "p1", agentsCodex, []string{"model-a"}, "model-a", nil)
		if second := mustRead(t, path); second != first {
			t.Fatalf("重复应用应字节幂等：\n--- first ---\n%s\n--- second ---\n%s", first, second)
		}
	})

	t.Run("grokbuild", func(t *testing.T) {
		home := newIsolated(t)
		home.seedModel(t, "p1", "model-a")
		path := mustGrokConfigPath(t, home.env)
		mustMkdirAll(t, filepath.Dir(path))
		mustWrite(t, path, "# grok root comment\n"+
			"model_providers.reins-p1 = { base_url = 'https://old.test/v1', api_backend = 'responses', stale_key = true }\n\n"+
			"# model table comment\n"+
			"[model.reins-p1--model-a]\n"+
			"# model name comment\n"+
			"name = 'Old' # model label comment\n"+
			"model = 'model-a'\n"+
			"model_provider = 'reins-p1'\n"+
			"stale_key = true\n")

		home.apply(t, "p1", agentsGrokbuild, []string{"model-a"}, "model-a", nil)
		first := mustRead(t, path)
		for _, kept := range []string{
			"# grok root comment",
			"# model table comment",
			"# model name comment",
			"name = 'Label model-a' # model label comment",
		} {
			if !strings.Contains(first, kept) {
				t.Fatalf("应保留或原位更新 %q：\n%s", kept, first)
			}
		}
		if strings.Contains(first, "stale_key") {
			t.Fatalf("不再写入的旧键应移除：\n%s", first)
		}
		home.apply(t, "p1", agentsGrokbuild, []string{"model-a"}, "model-a", nil)
		if second := mustRead(t, path); second != first {
			t.Fatalf("重复应用应字节幂等：\n--- first ---\n%s\n--- second ---\n%s", first, second)
		}
	})
}

func TestProviderTOMLInvalidConfigReportsContractWithoutWriting(t *testing.T) {
	for _, testCase := range []struct {
		name string
		app  ProviderApp
		path func(*testing.T, *isolated) string
	}{
		{"codex", agentsCodex, func(t *testing.T, home *isolated) string { return mustCodexConfigPath(t, home.env) }},
		{"grokbuild", agentsGrokbuild, func(t *testing.T, home *isolated) string { return mustGrokConfigPath(t, home.env) }},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			home := newIsolated(t)
			home.seedModel(t, "p1", "model-a")
			path := testCase.path(t, home)
			mustMkdirAll(t, filepath.Dir(path))
			original := "# secret-marker\n[model_providers.reins-p1\nbase_url = 'https://p1.test/v1'\n"
			mustWrite(t, path, original)

			plan := plan("p1", testCase.app, []string{"model-a"}, "model-a", nil)
			want := "TOML 解析失败：" + path
			if _, err := previewApplyInner(home.store, home.env, plan); err == nil || err.Error() != want {
				t.Fatalf("预览应报解析失败契约：%v", err)
			}
			if _, err := applyProviderInner(home.store, home.env, plan); err == nil || err.Error() != want {
				t.Fatalf("应用应报解析失败契约：%v", err)
			}
			if got := mustRead(t, path); got != original {
				t.Fatalf("解析失败不得改写文件：\n got: %q\nwant: %q", got, original)
			}
		})
	}
}

func TestProviderTOMLPreservesUTF8BOM(t *testing.T) {
	home := newIsolated(t)
	home.seedModel(t, "p1", "model-a")
	path := mustCodexConfigPath(t, home.env)
	mustMkdirAll(t, filepath.Dir(path))
	mustWrite(t, path, "\xef\xbb\xbf# top comment\nmodel = 'old' # keep model\n")

	home.apply(t, "p1", agentsCodex, []string{"model-a"}, "model-a", nil)
	content := mustRead(t, path)
	if !strings.HasPrefix(content, "\xef\xbb\xbf") {
		t.Fatalf("应保留 BOM：%q", content)
	}
	for _, kept := range []string{"# top comment", "model = 'model-a' # keep model"} {
		if !strings.Contains(content, kept) {
			t.Fatalf("应保留 %q：\n%s", kept, content)
		}
	}
}

func TestProviderTOMLPreservesLocalDateValue(t *testing.T) {
	home := newIsolated(t)
	home.seedModel(t, "p1", "model-a")
	path := mustCodexConfigPath(t, home.env)
	mustMkdirAll(t, filepath.Dir(path))
	mustWrite(t, path, "date = 2024-01-02 # keep local date\n\n"+
		"[tools]\nrelease = 2024-06-01 # keep release\n\n"+
		"[model_providers.other]\nbase_url = 'https://other.test/v1'\n")

	home.apply(t, "p1", agentsCodex, []string{"model-a"}, "model-a", nil)
	content := mustRead(t, path)
	for _, kept := range []string{
		"date = 2024-01-02 # keep local date",
		"release = 2024-06-01 # keep release",
	} {
		if !strings.Contains(content, kept) {
			t.Fatalf("LocalDate 应原样保留 %q：\n%s", kept, content)
		}
	}
	root := mustTOML(t, content)
	date, ok := root["date"].(toml.LocalDate)
	if !ok || date.Year != 2024 || date.Month != 1 || date.Day != 2 {
		t.Fatalf("LocalDate 类型应保留：%#v (%T)", root["date"], root["date"])
	}
}

// Grok 旧式 reasoning_efforts 数组表按键级/元素级同步：保留数组表形态与
// 元素内注释，更新值与 default 键，删除多余元素，且重复应用字节幂等。
func TestGrokTOMLReconcilesLegacyReasoningEffortsArrayTables(t *testing.T) {
	home := newIsolated(t)
	home.seedModel(t, "p1", "model-a")
	path := mustGrokConfigPath(t, home.env)
	mustMkdirAll(t, filepath.Dir(path))
	mustWrite(t, path, "# grok top comment\n"+
		"[model_providers.reins-p1]\n"+
		"base_url = 'https://p1.test/v1'\n"+
		"api_backend = 'responses'\n\n"+
		"[model.reins-p1--model-a]\n"+
		"name = 'Old'\n"+
		"model = 'model-a'\n"+
		"model_provider = 'reins-p1'\n\n"+
		"# keep menu comment\n"+
		"[[model.reins-p1--model-a.reasoning_efforts]]\n"+
		"# low comment\n"+
		"value = 'low' # low trailing\n\n"+
		"# high item comment\n"+
		"[[model.reins-p1--model-a.reasoning_efforts]]\n"+
		"value = 'high' # value trailing\n\n"+
		"[[model.reins-p1--model-a.reasoning_efforts]]\n"+
		"value = 'high'\n"+
		"# dropmax comment\n"+
		"[[model.reins-p1--model-a.reasoning_efforts]]\n"+
		"value = 'minimal'\n")

	home.apply(t, "p1", agentsGrokbuild, []string{"model-a"}, "model-a", levelPtr(ReasoningMedium))
	content := mustRead(t, path)
	for _, kept := range []string{
		"# grok top comment",
		"# keep menu comment",
		"# low comment",
		"value = 'low' # low trailing",
		"# high item comment",
		"value = 'medium' # value trailing",
	} {
		if !strings.Contains(content, kept) {
			t.Fatalf("数组表元素应保留或原位更新 %q：\n%s", kept, content)
		}
	}
	if strings.Contains(content, "minimal") {
		t.Fatalf("多余数组表元素应删除：\n%s", content)
	}
	if strings.Contains(content, "reasoning_efforts = [") || strings.Count(content, "[[model.reins-p1--model-a.reasoning_efforts]]") != 3 {
		t.Fatalf("应保留数组表形态且只保留三个元素：\n%s", content)
	}
	root := mustTOML(t, content)
	assertGrokMenu(t, root, "reins-p1--model-a", "low", "medium", "high")
	assertGrokMenuDefault(t, root, "reins-p1--model-a", "medium")

	first := content
	home.apply(t, "p1", agentsGrokbuild, []string{"model-a"}, "model-a", levelPtr(ReasoningMedium))
	if second := mustRead(t, path); second != first {
		t.Fatalf("数组表同步重复应用应字节幂等：\n--- first ---\n%s\n--- second ---\n%s", first, second)
	}
}

func TestGrokTOMLRemoveKeepsSharedModelTableHeader(t *testing.T) {
	t.Run("provider", func(t *testing.T) {
		home := newIsolated(t)
		home.seedModel(t, "p1", "model-a")
		path := mustGrokConfigPath(t, home.env)
		mustMkdirAll(t, filepath.Dir(path))
		mustWrite(t, path, "# user model header comment\n"+
			"[model]\n\n"+
			"[model.\"reins-p1--model-a\"]\n"+
			"model = 'model-a'\n"+
			"model_provider = 'reins-p1'\n\n"+
			"[model_providers.reins-p1]\n"+
			"base_url = 'https://p1.test/v1'\n"+
			"api_backend = 'responses'\n")

		if err := home.removeFrom(t, "p1", agentsGrokbuild); err != nil {
			t.Fatalf("remove: %v", err)
		}
		content := mustRead(t, path)
		if !strings.Contains(content, "# user model header comment") || !strings.Contains(content, "[model]") {
			t.Fatalf("共享 [model] 表头及注释应保留：\n%s", content)
		}
		if strings.Contains(content, "reins-p1--model-a") {
			t.Fatalf("Reins 模型条目应删除：\n%s", content)
		}
	})

	t.Run("standalone", func(t *testing.T) {
		home := newIsolated(t)
		path := mustGrokConfigPath(t, home.env)
		mustMkdirAll(t, filepath.Dir(path))
		mustWrite(t, path, "# user model header comment\n"+
			"[model]\n\n"+
			"[model.\"my-model\"]\n"+
			"base_url = 'https://gw.test/v1'\n"+
			"model = 'm1'\n")

		if err := home.removeExternal(t, agentsGrokbuild, "my-model"); err != nil {
			t.Fatalf("remove external: %v", err)
		}
		content := mustRead(t, path)
		if !strings.Contains(content, "# user model header comment") || !strings.Contains(content, "[model]") {
			t.Fatalf("共享 [model] 表头及注释应保留：\n%s", content)
		}
		if strings.Contains(content, "my-model") {
			t.Fatalf("独立模型条目应删除：\n%s", content)
		}
	})
}

// ---------------------------------------------------------------------------
// External entries
// ---------------------------------------------------------------------------

func TestCodexRemoveExternalClearsActiveProvider(t *testing.T) {
	home := newIsolated(t)
	path := mustCodexConfigPath(t, home.env)
	mustMkdirAll(t, filepath.Dir(path))
	mustWrite(t, path, "model_provider = \"my-gateway\"\nmodel_reasoning_effort = \"low\"\nmodel = \"m1\"\n"+
		"[model_providers.my-gateway]\nname = \"Gateway\"\nbase_url = \"https://gw.test/v1\"\n")

	// 活动 Provider 仍指向该条目时随删除清空；model 是裸模型名，保持不动。
	if err := home.removeExternal(t, agentsCodex, "my-gateway"); err != nil {
		t.Fatalf("remove external: %v", err)
	}

	content := mustRead(t, path)
	if strings.Contains(content, "my-gateway") {
		t.Fatalf("条目应被删除：\n%s", content)
	}
	root := mustTOML(t, content)
	if _, has := root["model_provider"]; has {
		t.Fatal("model_provider 应随删除清空")
	}
	if _, has := root["model_reasoning_effort"]; has {
		t.Fatal("model_reasoning_effort 应随删除清空")
	}
	if model, ok := root["model"].(string); !ok || model != "m1" {
		t.Fatalf("model 应保持不动：%v", root["model"])
	}
}

func TestOpencodeRemoveExternalClearsDefaultModel(t *testing.T) {
	home := newIsolated(t)
	path := mustOpencodeCandidatePaths(t, home.env)[0]
	mustMkdirAll(t, filepath.Dir(path))
	mustWrite(t, path, `{
		"model": "my-gateway/m1",
		"provider": {
			"my-gateway": {
				"npm": "@ai-sdk/openai",
				"options": { "baseURL": "https://gw.test/v1" }
			}
		}
	}`)

	// 默认模型指向被删条目时随删除清空。
	if err := home.removeExternal(t, agentsOpencode, "my-gateway"); err != nil {
		t.Fatalf("remove external: %v", err)
	}

	removed := mustJSON(t, mustRead(t, path))
	if jopt(removed, "provider", "my-gateway") != nil {
		t.Fatal("条目应被删除")
	}
	if jopt(removed, "model") != nil {
		t.Fatal("默认模型应随删除清空")
	}
}

func TestPiRemoveExternalClearsDefaultProvider(t *testing.T) {
	home := newIsolated(t)
	models := mustPiModelsPath(t, home.env)
	settings := mustPiSettingsPath(t, home.env)
	mustMkdirAll(t, filepath.Dir(models))
	mustWrite(t, models, `{
		"providers": {
			"my-gateway": {
				"api": "openai-completions",
				"baseUrl": "https://gw.test/v1",
				"apiKey": "sk-test"
			}
		}
	}`)
	mustWrite(t, settings, `{"defaultProvider":"my-gateway"}`)

	// 默认 Provider 指向被删条目时随删除清空。
	if err := home.removeExternal(t, agentsPi, "my-gateway"); err != nil {
		t.Fatalf("remove external: %v", err)
	}

	content := mustRead(t, models)
	if strings.Contains(content, "my-gateway") {
		t.Fatalf("条目应被删除：\n%s", content)
	}
	removed := mustJSON(t, mustRead(t, settings))
	if jopt(removed, "defaultProvider") != nil {
		t.Fatal("默认 Provider 应随删除清空")
	}
}

func TestGrokRemoveExternalRemovesModelsAndClearsDefault(t *testing.T) {
	home := newIsolated(t)
	path := mustGrokConfigPath(t, home.env)
	mustMkdirAll(t, filepath.Dir(path))
	mustWrite(t, path, "models.default = \"my-gateway--m1\"\n"+
		"[model_providers.my-gateway]\nname = \"Gateway\"\nbase_url = \"https://gw.test/v1\"\n"+
		"[model.my-gateway--m1]\nmodel_provider = \"my-gateway\"\nmodel = \"m1\"\n"+
		"[model.other--m]\nmodel_provider = \"other\"\nmodel = \"m2\"\n")

	// 默认模型仍引用该条目时随删除清空。
	if err := home.removeExternal(t, agentsGrokbuild, "my-gateway"); err != nil {
		t.Fatalf("remove external: %v", err)
	}

	content := mustRead(t, path)
	if strings.Contains(content, "my-gateway") {
		t.Fatalf("条目应被删除：\n%s", content)
	}
	if !strings.Contains(content, "other--m") {
		t.Fatalf("其他条目应保留：\n%s", content)
	}
	root := mustTOML(t, content)
	if jopt(root, "models", "default") != nil {
		t.Fatal("models.default 应随删除清空")
	}
}

// 用户手工写的官方简化式 [model.<键>]（自带 base_url、不挂 model_provider）
// 不落在 model_providers 里，按模型键反显为外部配置；reins- 模型条目仍归入
// 对应 Provider 条目，不重复列出。
func TestGrokStandaloneModelEntryShowsAsExternal(t *testing.T) {
	home := newIsolated(t)
	home.seedProvider(t, "acme", ProtocolOpenaiResponses, "https://gw.test/v1")
	path := mustGrokConfigPath(t, home.env)
	mustMkdirAll(t, filepath.Dir(path))
	mustWrite(t, path, "[model.\"my-model\"]\n"+
		"api_backend = \"responses\"\napi_key = \"sk-test-secret\"\n"+
		"base_url = \"https://gw.test/v1\"\nmodel = \"chat-a\"\nname = \"My Model\"\n"+
		"[model.\"reins-acme--chat-b\"]\n"+
		"model = \"chat-b\"\nmodel_provider = \"reins-acme\"\n"+
		"[model_providers.reins-acme]\nbase_url = \"https://gw.test/v1\"\napi_backend = \"responses\"\n"+
		"[models]\ndefault = \"reins-acme--chat-b\"\n")

	state := home.state(t)
	grok := findAppState(t, state, agentsGrokbuild)
	if len(grok.Entries) != 2 {
		t.Fatalf("entries：%+v", grok.Entries)
	}
	var applied, standalone *ProviderAppEntry
	for i := range grok.Entries {
		switch grok.Entries[i].Key {
		case "reins-acme":
			applied = &grok.Entries[i]
		case "my-model":
			standalone = &grok.Entries[i]
		}
	}
	if applied == nil || standalone == nil {
		t.Fatalf("entries：%+v", grok.Entries)
	}
	if applied.Status != EntryStatusApplied {
		t.Fatalf("status: %s", applied.Status)
	}
	if len(applied.ModelIDs) != 1 || applied.ModelIDs[0] != "chat-b" {
		t.Fatalf("model ids: %v", applied.ModelIDs)
	}
	if applied.DefaultModelID == nil || *applied.DefaultModelID != "chat-b" {
		t.Fatalf("default: %v", applied.DefaultModelID)
	}
	if standalone.Status != EntryStatusExternal {
		t.Fatalf("status: %s", standalone.Status)
	}
	if standalone.BaseURL == nil || *standalone.BaseURL != "https://gw.test/v1" {
		t.Fatalf("base url: %v", standalone.BaseURL)
	}
	if standalone.Protocol == nil || *standalone.Protocol != ProtocolOpenaiResponses {
		t.Fatalf("protocol: %v", standalone.Protocol)
	}
}

// 挂在外部 Provider 条目下的模型条目由该 Provider 条目代表，不单独列为外部条目。
func TestGrokModelMountedOnProviderIsNotListedSeparately(t *testing.T) {
	home := newIsolated(t)
	path := mustGrokConfigPath(t, home.env)
	mustMkdirAll(t, filepath.Dir(path))
	mustWrite(t, path, "[model_providers.my-gateway]\nbase_url = \"https://gw.test/v1\"\n"+
		"[model.my-gateway--m1]\nmodel_provider = \"my-gateway\"\nmodel = \"m1\"\n")

	state := home.state(t)
	grok := findAppState(t, state, agentsGrokbuild)
	if len(grok.Entries) != 1 {
		t.Fatalf("entries：%+v", grok.Entries)
	}
	if grok.Entries[0].Key != "my-gateway" {
		t.Fatalf("key: %s", grok.Entries[0].Key)
	}
	if grok.Entries[0].Status != EntryStatusExternal {
		t.Fatalf("status: %s", grok.Entries[0].Status)
	}
}

// 独立模型条目按模型键结构化删除；被 [models].default 引用时一并清默认值，
// 其余模型键与 Provider 条目不受影响。
func TestGrokRemoveExternalRemovesStandaloneModelAndClearsDefault(t *testing.T) {
	home := newIsolated(t)
	path := mustGrokConfigPath(t, home.env)
	mustMkdirAll(t, filepath.Dir(path))
	mustWrite(t, path, "models.default = \"standalone-a\"\nmodels.default_reasoning_effort = \"high\"\n"+
		"[model.\"standalone-a\"]\nbase_url = \"https://gw.test/v1\"\nmodel = \"chat-a\"\n"+
		"[model.\"standalone-b\"]\napi_key = \"sk-test-secret\"\n"+
		"[model_providers.my-gateway]\nbase_url = \"https://gw.test/v1\"\n")

	if err := home.removeExternal(t, agentsGrokbuild, "standalone-a"); err != nil {
		t.Fatalf("remove external: %v", err)
	}

	content := mustRead(t, path)
	if strings.Contains(content, "standalone-a") {
		t.Fatalf("独立模型应被删除：\n%s", content)
	}
	if !strings.Contains(content, "standalone-b") || !strings.Contains(content, "my-gateway") {
		t.Fatalf("其余条目应保留：\n%s", content)
	}
	root := mustTOML(t, content)
	if value, has := root["models"]; has {
		models, ok := value.(map[string]any)
		if !ok {
			t.Fatalf("models 段类型异常：%v", value)
		}
		if _, has := models["default"]; has {
			t.Fatal("default 应被清掉")
		}
		if _, has := models["default_reasoning_effort"]; has {
			t.Fatal("default_reasoning_effort 应被清掉")
		}
	}
}

func TestClaudeRemoveExternalUnsupported(t *testing.T) {
	home := newIsolated(t)
	// Claude 外部配置内嵌在 env 中，没有可结构化删除的条目。
	if err := home.removeExternal(t, agentsClaude, "env"); err == nil {
		t.Fatal("Claude 外部条目删除应固定报错")
	}
}

// ---------------------------------------------------------------------------
// 断言小工具
// ---------------------------------------------------------------------------

func assertStringSlice(t *testing.T, got []string, expected ...string) {
	t.Helper()
	if len(got) != len(expected) {
		t.Fatalf("应为 %v：%v", expected, got)
	}
	for i := range expected {
		if got[i] != expected[i] {
			t.Fatalf("应为 %v：%v", expected, got)
		}
	}
}
