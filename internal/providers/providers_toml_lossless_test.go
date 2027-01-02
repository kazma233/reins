// TOML 落盘的文档级无损编辑：保留用户注释/排版/BOM/LocalDate，按键级与
// 数组表元素级同步旧键，重复应用字节幂等。
package providers

import (
	"path/filepath"
	"strings"
	"testing"

	toml "github.com/pelletier/go-toml/v2"
)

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

	home.apply(t, "p1", agentsGrokbuild, []string{"model-a"}, "model-a", new(ReasoningMedium))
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
	home.apply(t, "p1", agentsGrokbuild, []string{"model-a"}, "model-a", new(ReasoningMedium))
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
