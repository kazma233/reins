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
	api.onGetProjectPresets = func(dir string) ([]domain.ProjectPathPreset, error) {
		return []domain.ProjectPathPreset{
			{AgentKey: "claude", Label: "Claude Code", SuggestedName: "app · Claude Code", McpConfigPath: "/app/.mcp.json", McpConfigPrefix: "mcpServers", McpConfigType: "common"},
			{AgentKey: "dsh", Label: "DeepSeek Harness", SuggestedName: "app · DeepSeek Harness", McpConfigPath: "/app/cordis.yml", McpConfigPrefix: "", McpConfigType: "dsh"},
		}, nil
	}
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-panel")
	app.Press("id:mcp-path-create-open")
	waitExists(t, app, "id:mcp-path-dialog")
	app.Type("id:mcp-path-project-root", "/code/app")
	app.Submit("id:mcp-path-project-root")
	waitExists(t, app, "id:mcp-path-project-agent-claude")

	// common 格式信息缺失时仍要求 configPrefix。
	app.Press("id:mcp-path-project-agent-claude")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-config").Text == "/app/.mcp.json" })
	app.Clear("id:mcp-path-prefix")
	app.Press("id:mcp-path-submit")
	waitExists(t, app, "text:请填写 configPrefix。")
	if api.count("CreateMcpPath") != 0 {
		t.Fatal("missing prefix must not submit")
	}

	// dsh 允许空前缀，格式信息缺失时也不应误拦。
	app.Press("id:mcp-path-project-agent-dsh")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-config").Text == "/app/cordis.yml" })
	if got := app.Find("id:mcp-path-prefix").Text; got != "" {
		t.Fatalf("dsh preset prefix = %q", got)
	}
	app.Press("id:mcp-path-submit")
	waitGone(t, app, "id:mcp-path-dialog")
	if api.count("CreateMcpPath") != 1 {
		t.Fatalf("CreateMcpPath calls = %d", api.count("CreateMcpPath"))
	}
}
