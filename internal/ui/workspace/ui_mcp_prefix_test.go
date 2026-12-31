package workspace

import (
	"testing"
	"time"

	domain "reins/internal/workspace"
)

func TestMCP05PrefixRequiredFallbackWhenFormatInfosUnavailable(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onGetMcpFormatInfos = func() ([]domain.McpFormatInfo, error) {
		return nil, errString("格式坏了")
	}
	api.onGetMcpPathPresets = func() ([]domain.McpPathPreset, error) {
		return []domain.McpPathPreset{
			{AgentKey: "codex", Name: "Codex", ConfigPath: "/home/.codex/config.toml", ConfigPrefix: "", ConfigType: "common"},
			{AgentKey: "dsh", Name: "DeepSeek Harness · web", ConfigPath: "/home/.dsh/profiles/web/cordis.patch.yml", ConfigPrefix: "", ConfigType: "dsh"},
		}, nil
	}
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-panel")
	app.Press("id:mcp-path-create-open")
	waitExists(t, app, "id:mcp-path-dialog")
	waitExists(t, app, "id:mcp-path-tool-codex")

	// 格式信息缺失时仍按后端规则要求 common 填 configPrefix。
	app.Press("id:mcp-path-tool-codex")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-config").Text == "/home/.codex/config.toml" })
	app.Press("id:mcp-path-submit")
	waitExists(t, app, "text:请填写 configPrefix。")
	if api.count("CreateMcpPath") != 0 {
		t.Fatal("missing required prefix must not submit")
	}

	// DSH 下拉选 profile 后允许空前缀提交。
	app.Press("id:mcp-path-tool-dsh")
	waitExists(t, app, "id:mcp-path-preset-DeepSeek Harness · web")
	app.Press("id:mcp-path-preset-DeepSeek Harness · web")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-config").Text == "/home/.dsh/profiles/web/cordis.patch.yml" })
	if got := app.Find("id:mcp-path-prefix").Text; got != "" {
		t.Fatalf("dsh preset prefix = %q", got)
	}
	app.Press("id:mcp-path-submit")
	waitGone(t, app, "id:mcp-path-dialog")
	if api.count("CreateMcpPath") != 1 {
		t.Fatalf("CreateMcpPath calls = %d", api.count("CreateMcpPath"))
	}
	args := api.args("CreateMcpPath")
	if len(args) != 5 || args[0] != "DeepSeek Harness · web" || args[1] != "/home/.dsh/profiles/web/cordis.patch.yml" || args[2] != "dsh" || args[3] != "" || args[4] != "" {
		t.Fatalf("CreateMcpPath args = %#v", args)
	}
}
