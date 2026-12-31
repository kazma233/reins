package workspace

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"

	domain "reins/internal/workspace"
)

func hasCanvasDescendant(view *nsgotest.View) bool {
	if view == nil {
		return false
	}
	for _, child := range view.Children {
		if child.Kind == nsgotest.KindCanvas || hasCanvasDescendant(child) {
			return true
		}
	}
	return false
}

// 绑定工具的技能路径行在名称文字之后显示对应工具图标；未绑定条目
// 保持纯文本名称，不渲染图标。
func TestSkillPathAgentIconShownOnBoundRow(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillPaths = []domain.SkillPathView{
		{ID: "my-app", Name: "my-app", Dir: "/code/my-app/.claude/skills", Agent: "claude"},
		{ID: "custom", Name: "custom", Dir: "/tmp/custom-skills"},
	}
	api := newFakeAPI(state)
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skill-path-card-0")
	if app.Exists("id:skill-path-agent-icon-custom") {
		t.Fatal("未绑定工具的路径不应显示工具图标")
	}
	icon := app.Find("id:skill-path-agent-icon-my-app")
	if !hasCanvasDescendant(icon) {
		t.Fatal("绑定工具的路径应显示工具图标")
	}
	nameCell := app.Find("id:skill-path-name-0").WindowFrame()
	nameText := app.Find("id:skill-path-name-0 >> text:my-app").WindowFrame()
	iconFrame := icon.WindowFrame()
	if iconFrame.Origin.X < nameText.Origin.X+nameText.Size.Width-0.5 {
		t.Fatalf("图标应紧跟名称文字之后：icon=%+v name=%+v", iconFrame, nameText)
	}
	if iconFrame.Origin.X+iconFrame.Size.Width > nameCell.Origin.X+nameCell.Size.Width+0.5 {
		t.Fatalf("图标不应越出名称单元格：icon=%+v cell=%+v", iconFrame, nameCell)
	}
	nameCenter := nameText.Origin.Y + nameText.Size.Height/2
	iconCenter := iconFrame.Origin.Y + iconFrame.Size.Height/2
	if diff := nameCenter - iconCenter; diff > 1 || diff < -1 {
		t.Fatalf("图标应与名称同一行垂直居中：icon=%+v name=%+v", iconFrame, nameText)
	}
}

// 创建弹窗下方列出所有工具：未选项目目录时点击工具回填全局预设，不绑定工具、字段可编辑。
func TestSkillPathGlobalToolSelectionWithoutBindingAgent(t *testing.T) {
	state := emptyState()
	api := newFakeAPI(state)
	api.onGetSkillPathPresets = func() ([]domain.SkillPathPreset, error) {
		return []domain.SkillPathPreset{{AgentKey: "claude", Name: "Claude Code", Dir: "/home/.claude/skills"}}, nil
	}
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skills-add-path")
	app.Press("id:skills-add-path")
	waitExists(t, app, "id:skill-path-dialog")
	waitExists(t, app, "id:skill-path-tool-claude")
	if !app.Exists("id:skill-path-project-root") {
		t.Fatal("项目目录控制器应位于下方工具区")
	}
	app.Press("id:skill-path-tool-claude")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:skill-path-name").Text == "Claude Code" })
	if got := app.Find("id:skill-path-dir").Text; got != "/home/.claude/skills" {
		t.Fatalf("preset dir = %q", got)
	}
	if !app.Enabled("id:skill-path-name") {
		t.Fatal("全局工具预设不绑定工具，名称仍可编辑")
	}
	app.Press("id:skill-path-submit")
	waitGone(t, app, "id:skill-path-dialog")
	args := api.args("CreateSkillPath")
	if len(args) != 3 || args[0] != "Claude Code" || args[1] != "/home/.claude/skills" || args[2] != "" {
		t.Fatalf("CreateSkillPath args = %#v", args)
	}
}

// 项目目录选定后点击工具：绑定工具、名称固定为项目目录名且字段只读。
func TestSkillPathProjectToolSelectionBindsAgentAndLocksName(t *testing.T) {
	state := emptyState()
	api := newFakeAPI(state)
	api.onGetProjectPresets = func(dir string) ([]domain.ProjectPathPreset, error) {
		return []domain.ProjectPathPreset{
			{AgentKey: "claude", Label: "Claude Code", SuggestedName: "app · Claude Code", FolderName: "app", SkillDir: "/code/app/.claude/skills"},
		}, nil
	}
	api.onGetSkillPathPresets = func() ([]domain.SkillPathPreset, error) { return nil, nil }
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skills-add-path")
	app.Press("id:skills-add-path")
	waitExists(t, app, "id:skill-path-dialog")
	app.Type("id:skill-path-project-root", "/code/app")
	app.Submit("id:skill-path-project-root")
	waitExists(t, app, "id:skill-path-tool-claude")
	app.Press("id:skill-path-tool-claude")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:skill-path-name").Text == "app" })
	if app.Enabled("id:skill-path-name") {
		t.Fatal("绑定工具后名称不可编辑")
	}
	app.Press("id:skill-path-submit")
	waitGone(t, app, "id:skill-path-dialog")
	args := api.args("CreateSkillPath")
	if len(args) != 3 || args[0] != "app" || args[1] != "/code/app/.claude/skills" || args[2] != "claude" {
		t.Fatalf("CreateSkillPath args = %#v", args)
	}
}

// 编辑绑定工具的技能路径时名称只读；未绑定条目仍可改名称。
func TestSkillPathBoundNameReadonlyInEditDialog(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillPaths = []domain.SkillPathView{
		{ID: "my-app", Name: "my-app", Dir: "/code/my-app/.claude/skills", Agent: "claude"},
		{ID: "custom", Name: "custom", Dir: "/tmp/custom-skills"},
	}
	api := newFakeAPI(state)
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skill-path-card-edit-0")
	app.Press("id:skill-path-card-edit-0")
	waitExists(t, app, "id:skill-path-dialog")
	if app.Enabled("id:skill-path-name") {
		t.Fatal("编辑绑定工具的路径名称应只读")
	}
	app.Press("id:skill-path-cancel")
	waitGone(t, app, "id:skill-path-dialog")
	app.Press("id:skill-path-card-edit-1")
	waitExists(t, app, "id:skill-path-dialog")
	if !app.Enabled("id:skill-path-name") {
		t.Fatal("未绑定路径的名称应可编辑")
	}
	app.Press("id:skill-path-cancel")
	waitGone(t, app, "id:skill-path-dialog")
}

// 绑定工具的 MCP 路径行同样在名称文字后显示图标，编辑时名称只读。
func TestMcpPathAgentIconAndReadonlyName(t *testing.T) {
	state := emptyState()
	state.Document.Config.McpPaths = []domain.McpPathView{
		{ID: "my-app", Name: "my-app", ConfigPath: "/code/my-app/.mcp.json", ConfigPrefix: "mcpServers", PrefixRequired: true, Agent: "claude"},
		{ID: "custom", Name: "custom", ConfigPath: "/tmp/custom.json", ConfigPrefix: "mcpServers", PrefixRequired: true},
	}
	api := newFakeAPI(state)
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-path-card-0")
	if !hasCanvasDescendant(app.Find("id:mcp-path-agent-icon-my-app")) {
		t.Fatal("绑定工具的 MCP 路径应显示工具图标")
	}
	if app.Exists("id:mcp-path-agent-icon-custom") {
		t.Fatal("未绑定工具的 MCP 路径不应显示图标")
	}
	app.Press("id:mcp-path-card-edit-my-app")
	waitExists(t, app, "id:mcp-path-dialog")
	if app.Enabled("id:mcp-path-name") {
		t.Fatal("编辑绑定工具的 MCP 路径名称应只读")
	}
	app.Press("id:mcp-path-close")
	waitGone(t, app, "id:mcp-path-dialog")
}
