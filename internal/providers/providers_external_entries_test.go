// 外部条目（用户手工配置）的移除与反显：默认引用随删除清空、Grok 独立模型
// 条目、Claude 不支持结构化删除。
package providers

import (
	"path/filepath"
	"strings"
	"testing"
)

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
