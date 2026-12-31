package workspace

import (
	"testing"
	"time"

	domain "reins/internal/workspace"
)

func TestMCP21DshProfilePathPresetsAndRows(t *testing.T) {
	state := emptyState()
	state.Document.Config.McpPaths = []domain.McpPathView{
		{
			ID:   "DeepSeek Harness · desktop",
			Name: "DeepSeek Harness · desktop", ConfigPath: "/home/.dsh/profiles/desktop/cordis.patch.yml",
			MCPFormatDescription: "DSH 格式", MCPFormatExamples: []domain.McpFormatExample{}, PrefixRequired: false,
		},
		{
			ID:   "DeepSeek Harness · web",
			Name: "DeepSeek Harness · web", ConfigPath: "/home/.dsh/profiles/web/cordis.patch.yml",
			MCPFormatDescription: "DSH 格式", MCPFormatExamples: []domain.McpFormatExample{}, PrefixRequired: false,
		},
	}
	api := newFakeAPI(state)
	api.onGetMcpPathPresets = func() ([]domain.McpPathPreset, error) {
		return []domain.McpPathPreset{
			{AgentKey: "codex", Name: "Codex", ConfigPath: "/home/.codex/config.toml", ConfigPrefix: "mcp_servers", ConfigType: "common"},
			{AgentKey: "dsh", Name: "DeepSeek Harness · desktop", ConfigPath: "/home/.dsh/profiles/desktop/cordis.patch.yml", ConfigPrefix: "", ConfigType: "dsh"},
			{AgentKey: "dsh", Name: "DeepSeek Harness · web", ConfigPath: "/home/.dsh/profiles/web/cordis.patch.yml", ConfigPrefix: "", ConfigType: "dsh"},
		}, nil
	}
	api.onGetMcpFormatInfos = func() ([]domain.McpFormatInfo, error) {
		return []domain.McpFormatInfo{
			{ConfigType: "common", Description: "通用格式", PrefixRequired: true},
			{ConfigType: "dsh", Description: "DSH 格式", PrefixRequired: false},
		}, nil
	}
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-paths-table-header")
	if !app.Exists("id:mcp-path-name-0 >> text:DeepSeek Harness · desktop") ||
		!app.Exists("id:mcp-path-name-1 >> text:DeepSeek Harness · web") {
		t.Fatal("dsh profile paths must render as independent rows")
	}
	if !app.Exists(`id:mcp-path-config-1 >> text:"/home/.dsh/profiles/web/cordis.patch.yml"`) {
		t.Fatal("dsh profile config path missing")
	}
	app.Press("id:mcp-path-create-open")
	waitExists(t, app, "id:mcp-path-dialog")
	app.Press("id:mcp-path-tool-dsh")
	waitExists(t, app, "id:mcp-path-preset-DeepSeek Harness · desktop")
	waitExists(t, app, "id:mcp-path-preset-DeepSeek Harness · web")

	app.Press("id:mcp-path-preset-DeepSeek Harness · web")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Find("id:mcp-path-name").Text == "DeepSeek Harness · web"
	})
	if got := app.Find("id:mcp-path-config").Text; got != "/home/.dsh/profiles/web/cordis.patch.yml" {
		t.Fatalf("profile preset config path = %q", got)
	}
	if got := app.Find("id:mcp-path-prefix").Text; got != "" {
		t.Fatalf("profile preset prefix = %q", got)
	}
	if selected := app.Find("id:mcp-path-format-dsh"); selected == nil || !selected.Props.Pressed {
		t.Fatal("profile preset should select dsh config format")
	}
	app.Press("id:mcp-path-submit")
	waitGone(t, app, "id:mcp-path-dialog")
	args := api.args("CreateMcpPath")
	if len(args) != 5 || args[0] != "DeepSeek Harness · web" || args[1] != "/home/.dsh/profiles/web/cordis.patch.yml" ||
		args[2] != "dsh" || args[3] != "" || args[4] != "" {
		t.Fatalf("CreateMcpPath args = %#v", args)
	}
}
