package workspace

import (
	"strings"
	"testing"
	"time"

	domain "reins/internal/workspace"
)

// 新增/修改技能路径失败（如重名）走应用内通知（重复类为警告通知），不在弹窗
// 内预留错误位；弹窗保持可重试。
func TestSKILLSPathSaveErrorGoesToNotifier(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onGetSkillPathPresets = func() ([]domain.SkillPathPreset, error) { return nil, nil }
	api.onCreateSkillPath = func(name, dir, agent string) (*domain.WorkspacePathMutationResult, error) {
		return nil, domain.PathAlreadyExistsError{Message: "技能路径已存在：reins"}
	}
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skills-add-path")
	app.Press("id:skills-add-path")
	waitExists(t, app, "id:skill-path-dialog")
	app.Type("id:skill-path-name", "reins")
	app.Type("id:skill-path-dir", "/tmp/reins")
	app.Press("id:skill-path-submit")
	waitExists(t, app, "id:skill-path-save-error >> text:技能路径已存在：reins")
	waitExists(t, app, "id:skill-path-save-error >> text:警告")
	if app.Exists("id:skill-path-save-error >> text:错误") {
		t.Fatal("重复类错误应使用警告通知")
	}
	if app.Exists("id:skill-path-dialog-error") {
		t.Fatal("保存失败不应在弹窗内预留错误位")
	}
	if !app.Exists("id:skill-path-dialog") {
		t.Fatal("保存失败弹窗应保持打开可重试")
	}
	view := app.Find("id:skill-path-save-error")
	if view == nil || view.Props.Role == 0 {
		t.Fatalf("通知节点异常：%+v", view)
	}
}

// 新增 MCP 路径失败（如重复）走应用内通知；弹窗保持可重试。
func TestMCPPathSaveErrorGoesToNotifier(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onGetMcpPathPresets = func() ([]domain.McpPathPreset, error) { return nil, nil }
	api.onGetMcpFormatInfos = func() ([]domain.McpFormatInfo, error) {
		return []domain.McpFormatInfo{{ConfigType: "common", Description: "通用", PrefixRequired: true}}, nil
	}
	api.onCreateMcpPath = func(name, configPath, configType, prefix, agent string) (*domain.WorkspacePathMutationResult, error) {
		return nil, domain.PathAlreadyExistsError{Message: "MCP 路径已存在：reins"}
	}
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-path-create-open")
	app.Press("id:mcp-path-create-open")
	waitExists(t, app, "id:mcp-path-dialog")
	waitExists(t, app, "id:mcp-path-format-common")
	app.Type("id:mcp-path-name", "reins")
	app.Type("id:mcp-path-config", "/tmp/reins/.mcp.json")
	app.Press("id:mcp-path-format-common")
	app.Type("id:mcp-path-prefix", "mcpServers")
	app.Press("id:mcp-path-submit")
	waitExists(t, app, "id:mcp-path-save-error >> text:MCP 路径已存在：reins")
	waitExists(t, app, "id:mcp-path-save-error >> text:警告")
	if app.Exists("id:mcp-path-save-error >> text:错误") {
		t.Fatal("重复类错误应使用警告通知")
	}
	if app.Exists("id:mcp-path-dialog-error") {
		t.Fatal("保存失败不应在弹窗内预留错误位")
	}
	if !app.Exists("id:mcp-path-dialog") {
		t.Fatal("保存失败弹窗应保持打开可重试")
	}
}

// 非重复类保存失败仍走常驻错误通知（不能被重复分类吞成警告）。
func TestPathSaveNonDuplicateErrorUsesErrorNotification(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onGetSkillPathPresets = func() ([]domain.SkillPathPreset, error) { return nil, nil }
	api.onCreateSkillPath = func(name, dir, agent string) (*domain.WorkspacePathMutationResult, error) {
		return nil, errString("磁盘写失败")
	}
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skills-add-path")
	app.Press("id:skills-add-path")
	waitExists(t, app, "id:skill-path-dialog")
	app.Type("id:skill-path-name", "reins")
	app.Type("id:skill-path-dir", "/tmp/reins")
	app.Press("id:skill-path-submit")
	waitExists(t, app, "id:skill-path-save-error >> text:磁盘写失败")
	waitExists(t, app, "id:skill-path-save-error >> text:错误")
	if app.Exists("id:skill-path-save-error >> text:警告") {
		t.Fatal("非重复类错误不应使用警告通知")
	}
}

// 绑定工具的技能路径整条只读（编辑弹窗：查看标题、无保存按钮、字段不可改）；
// 未绑定条目正常可编辑。
func TestBoundSkillPathEditDialogIsReadOnly(t *testing.T) {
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
	if !app.Exists("text:查看技能路径") {
		t.Fatal("绑定工具的路径标题应为查看技能路径")
	}
	if app.Exists("id:skill-path-submit") || app.Exists("id:skill-path-pick-dir") {
		t.Fatal("绑定工具的路径不应有保存或选择目录入口")
	}
	if app.Enabled("id:skill-path-name") || app.Enabled("id:skill-path-dir") {
		t.Fatal("绑定工具的路径字段应只读")
	}
	app.Press("id:skill-path-cancel")
	waitGone(t, app, "id:skill-path-dialog")
	app.Press("id:skill-path-card-edit-1")
	waitExists(t, app, "id:skill-path-dialog")
	if !app.Exists("id:skill-path-submit") || !app.Enabled("id:skill-path-name") {
		t.Fatal("未绑定路径应可编辑")
	}
	app.Press("id:skill-path-cancel")
	waitGone(t, app, "id:skill-path-dialog")
}

// 绑定工具的 MCP 路径整条只读；未绑定条目正常可编辑。
func TestBoundMcpPathEditDialogIsReadOnly(t *testing.T) {
	state := emptyState()
	state.Document.Config.McpPaths = []domain.McpPathView{
		{ID: "my-app", Name: "my-app", ConfigPath: "/code/my-app/.mcp.json", ConfigPrefix: "mcpServers", PrefixRequired: true, Agent: "claude"},
		{ID: "custom", Name: "custom", ConfigPath: "/tmp/custom.json", ConfigPrefix: "mcpServers", PrefixRequired: true},
	}
	api := newFakeAPI(state)
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-path-card-edit-my-app")
	app.Press("id:mcp-path-card-edit-my-app")
	waitExists(t, app, "id:mcp-path-dialog")
	if !app.Exists("text:查看 MCP 路径") {
		t.Fatal("绑定工具的 MCP 路径标题应为查看 MCP 路径")
	}
	if app.Exists("id:mcp-path-submit") || app.Exists("id:mcp-path-pick-config") {
		t.Fatal("绑定工具的 MCP 路径不应有保存或选择配置入口")
	}
	if app.Enabled("id:mcp-path-name") || app.Enabled("id:mcp-path-config") || app.Enabled("id:mcp-path-prefix") {
		t.Fatal("绑定工具的 MCP 路径字段应只读")
	}
	if !app.Exists("id:mcp-path-cancel >> text:关闭") {
		t.Fatal("绑定工具的 MCP 路径查看弹窗关闭按钮应写「关闭」")
	}
	app.Press("id:mcp-path-cancel")
	waitGone(t, app, "id:mcp-path-dialog")
	app.Press("id:mcp-path-card-edit-custom")
	waitExists(t, app, "id:mcp-path-dialog")
	if !app.Exists("id:mcp-path-submit") || !app.Enabled("id:mcp-path-name") {
		t.Fatal("未绑定 MCP 路径应可编辑")
	}
	if !app.Exists("id:mcp-path-cancel >> text:取消") {
		t.Fatal("未绑定 MCP 路径编辑弹窗关闭按钮应写「取消」")
	}
	app.Press("id:mcp-path-cancel")
	waitGone(t, app, "id:mcp-path-dialog")
}

// 同名不同工具的路径在列表中并存，行内 TestID 用索引保持唯一。
func TestDuplicateDisplayNamesDifferentAgentsCoexist(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillPaths = []domain.SkillPathView{
		{ID: "my-app", Name: "my-app", Dir: "/code/a/my-app/.claude/skills", Agent: "claude"},
		{ID: "my-app · codex", Name: "my-app", Dir: "/code/b/my-app/.agents/skills", Agent: "codex"},
	}
	state.Document.Config.McpPaths = []domain.McpPathView{
		{ID: "my-app", Name: "my-app", ConfigPath: "/code/a/my-app/.mcp.json", ConfigPrefix: "mcpServers", PrefixRequired: true, Agent: "claude"},
		{ID: "my-app · codex", Name: "my-app", ConfigPath: "/code/b/my-app/.codex/config.toml", ConfigPrefix: "mcp_servers", PrefixRequired: true, Agent: "codex"},
	}
	api := newFakeAPI(state)
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skill-path-card-0")
	waitExists(t, app, "id:skill-path-card-1")
	if !app.Exists("id:skill-path-name-0 >> text:my-app") || !app.Exists("id:skill-path-name-1 >> text:my-app") {
		t.Fatal("同项目不同工具的路径应同名并存")
	}
	if !hasCanvasDescendant(app.Find("id:skill-path-agent-icon-my-app")) ||
		!hasCanvasDescendant(app.Find("id:skill-path-agent-icon-my-app · codex")) {
		t.Fatal("同名不同工具的技能路径图标 TestID 应使用存储键保持唯一")
	}
	mcpApp := startMcpView(t, api)
	waitExists(t, mcpApp, "id:mcp-path-card-0")
	waitExists(t, mcpApp, "id:mcp-path-card-1")
	if !hasCanvasDescendant(mcpApp.Find("id:mcp-path-agent-icon-my-app")) ||
		!hasCanvasDescendant(mcpApp.Find("id:mcp-path-agent-icon-my-app · codex")) {
		t.Fatal("同名不同工具的 MCP 路径图标 TestID 应使用存储键保持唯一")
	}
}

// 创建 MCP 路径弹窗：下方列出所有工具；项目目录为空时点击工具回填全局预设且
// 不绑定工具；选择项目目录后点击工具回填项目级并锁定字段；清除项目目录恢复全局。
func TestMcpPathToolPickerGlobalAndProjectModes(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onGetMcpPathPresets = func() ([]domain.McpPathPreset, error) {
		return []domain.McpPathPreset{
			{AgentKey: "codex", Name: "Codex", ConfigPath: "/home/.codex/config.toml", ConfigPrefix: "mcp_servers", ConfigType: "common"},
			{AgentKey: "claude", Name: "Claude Code", ConfigPath: "/home/.claude.json", ConfigPrefix: "mcpServers", ConfigType: "common"},
		}, nil
	}
	api.onGetMcpFormatInfos = func() ([]domain.McpFormatInfo, error) {
		return []domain.McpFormatInfo{{ConfigType: "common", Description: "通用", PrefixRequired: true}}, nil
	}
	api.onGetProjectPresets = func(dir string) ([]domain.ProjectPathPreset, error) {
		return []domain.ProjectPathPreset{
			{AgentKey: "claude", Label: "Claude Code", FolderName: "app", McpConfigPath: "/code/app/.mcp.json", McpConfigPrefix: "mcpServers", McpConfigType: "common"},
			{AgentKey: "codex", Label: "Codex", FolderName: "app", McpConfigPath: "/code/app/.codex/config.toml", McpConfigPrefix: "mcp_servers", McpConfigType: "common"},
		}, nil
	}
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-path-create-open")
	app.Press("id:mcp-path-create-open")
	waitExists(t, app, "id:mcp-path-dialog")
	// 工具区在路径详情下方，列出所有工具。
	detailFrame := app.Find("id:mcp-path-detail-group").WindowFrame()
	toolsFrame := app.Find("id:mcp-path-tool-group").WindowFrame()
	if toolsFrame.Origin.Y < detailFrame.Origin.Y {
		t.Fatalf("工具选择应在路径详情下方：detail=%+v tools=%+v", detailFrame, toolsFrame)
	}
	for _, key := range []string{"codex", "claude", "opencode", "zcode", "grokbuild", "pi", "dsh", "hermes"} {
		waitExists(t, app, "id:mcp-path-tool-"+key)
	}
	if app.Exists("id:mcp-path-quick-fill") {
		t.Fatal("底栏快捷填充弹层应已移除")
	}
	// 全局模式：点击工具回填全局预设，字段可编辑、不绑定工具。
	// 工具选择在上、项目目录控制器在下。
	toolFrame := app.Find("id:mcp-path-tool-codex").WindowFrame()
	rootFrame := app.Find("id:mcp-path-project-root").WindowFrame()
	if toolFrame.Origin.Y >= rootFrame.Origin.Y {
		t.Fatalf("工具选择应在项目目录上方：tool=%+v root=%+v", toolFrame, rootFrame)
	}
	app.Press("id:mcp-path-tool-codex")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-name").Text == "Codex" })
	if got := app.Find("id:mcp-path-config").Text; got != "/home/.codex/config.toml" {
		t.Fatalf("global config path = %q", got)
	}
	if got := app.Find("id:mcp-path-prefix").Text; got != "mcp_servers" {
		t.Fatalf("global prefix = %q", got)
	}
	if !app.Enabled("id:mcp-path-name") || !app.Enabled("id:mcp-path-config") {
		t.Fatal("全局工具预设不绑定工具，字段仍可编辑")
	}
	// 选择项目目录：再次点击工具变为项目级，绑定工具、名称锁定、字段只读。
	app.Type("id:mcp-path-project-root", "/code/app")
	app.Submit("id:mcp-path-project-root")
	waitExists(t, app, "id:mcp-path-tool-claude")
	app.Press("id:mcp-path-tool-claude")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-config").Text == "/code/app/.mcp.json" })
	if got := app.Find("id:mcp-path-name").Text; got != "app" {
		t.Fatalf("project name = %q", got)
	}
	if app.Enabled("id:mcp-path-name") || app.Enabled("id:mcp-path-config") || app.Enabled("id:mcp-path-format-common") {
		t.Fatal("项目级绑定后字段与格式选择应只读/禁用")
	}
	// 项目级下切换另一个工具：覆盖为新的项目级预设。
	app.Press("id:mcp-path-tool-codex")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-config").Text == "/code/app/.codex/config.toml" })
	if got := app.Find("id:mcp-path-prefix").Text; got != "mcp_servers" {
		t.Fatalf("project switch prefix = %q", got)
	}
	// 清除项目目录：回到全局模式，恢复该工具全局预设并解锁字段。
	app.Press("id:mcp-path-project-clear")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-config").Text == "/home/.codex/config.toml" })
	if got := app.Find("id:mcp-path-name").Text; got != "Codex" {
		t.Fatalf("cleared project name = %q", got)
	}
	if !app.Enabled("id:mcp-path-name") || !app.Enabled("id:mcp-path-config") {
		t.Fatal("清除项目目录后字段应恢复可编辑")
	}
	app.Press("id:mcp-path-submit")
	waitGone(t, app, "id:mcp-path-dialog")
	args := api.args("CreateMcpPath")
	if len(args) != 5 || args[0] != "Codex" || args[1] != "/home/.codex/config.toml" || args[4] != "" {
		t.Fatalf("CreateMcpPath args = %#v", args)
	}
	// 编辑态不显示工具选择区。
	state := emptyState()
	state.Document.Config.McpPaths = []domain.McpPathView{{ID: "p1", Name: "p1", ConfigPath: "/tmp/p1.json", ConfigPrefix: "servers", PrefixRequired: true}}
	api.setState(state)
	app.Press("id:mcp-refresh")
	waitExists(t, app, "id:mcp-path-card-edit-p1")
	app.Press("id:mcp-path-card-edit-p1")
	waitExists(t, app, "id:mcp-path-dialog")
	if app.Exists("id:mcp-path-tool-group") {
		t.Fatal("编辑弹窗不显示工具选择区")
	}
}

// 技能路径创建弹窗同样：下方所有工具可选；全局点击不绑定，项目目录选定后
// 点击绑定并锁定；清除项目目录恢复全局。
func TestSkillPathToolPickerGlobalAndProjectModes(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onGetSkillPathPresets = func() ([]domain.SkillPathPreset, error) {
		return []domain.SkillPathPreset{
			{AgentKey: "codex", Name: "Codex", Dir: "/home/.codex/skills"},
			{AgentKey: "claude", Name: "Claude Code", Dir: "/home/.claude/skills"},
			{AgentKey: "hermes", Name: "HermesAgent", Dir: "/home/.hermes/skills"},
		}, nil
	}
	api.onGetProjectPresets = func(dir string) ([]domain.ProjectPathPreset, error) {
		return []domain.ProjectPathPreset{
			{AgentKey: "claude", Label: "Claude Code", FolderName: "app", SkillDir: "/code/app/.claude/skills"},
			{AgentKey: "codex", Label: "Codex", FolderName: "app", SkillDir: "/code/app/.agents/skills"},
		}, nil
	}
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skills-add-path")
	app.Press("id:skills-add-path")
	waitExists(t, app, "id:skill-path-dialog")
	detailFrame := app.Find("id:skill-path-detail-group").WindowFrame()
	toolsFrame := app.Find("id:skill-path-tool-group").WindowFrame()
	if toolsFrame.Origin.Y < detailFrame.Origin.Y {
		t.Fatalf("工具选择应在路径详情下方：detail=%+v tools=%+v", detailFrame, toolsFrame)
	}
	for _, key := range []string{"codex", "claude", "opencode", "zcode", "grokbuild", "pi", "dsh", "hermes"} {
		waitExists(t, app, "id:skill-path-tool-"+key)
	}
	app.Press("id:skill-path-tool-codex")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:skill-path-name").Text == "Codex" })
	if got := app.Find("id:skill-path-dir").Text; got != "/home/.codex/skills" {
		t.Fatalf("global skill dir = %q", got)
	}
	if !app.Enabled("id:skill-path-name") || !app.Enabled("id:skill-path-dir") {
		t.Fatal("全局工具预设不绑定工具，字段仍可编辑")
	}
	// 双向互斥：全局选中 HermesAgent（无项目布局）后项目目录选择被禁用并 hover 提示。
	app.Press("id:skill-path-tool-hermes")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:skill-path-name").Text == "HermesAgent" })
	if app.Enabled("id:skill-path-project-root") || app.Enabled("id:skill-path-project-pick") {
		t.Fatal("选中 HermesAgent 后项目目录选择应禁用")
	}
	app.Hover("id:skill-path-project-root")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("id:skill-path-project-blocked-tip >> text:/HermesAgent 不支持项目级技能路径。/")
	})
	// 改选支持项目级的工具后恢复可选项目目录。
	app.Press("id:skill-path-tool-codex")
	app.WaitUntil(2*time.Second, func() bool { return app.Enabled("id:skill-path-project-root") })
	// 工具在上、项目目录在下；选项目目录：HermesAgent 无项目布局，置灰并 hover 提示；点击支持的工具回填并绑定。
	toolFrame := app.Find("id:skill-path-tool-codex").WindowFrame()
	rootFrame := app.Find("id:skill-path-project-root").WindowFrame()
	if toolFrame.Origin.Y >= rootFrame.Origin.Y {
		t.Fatalf("工具选择应在项目目录上方：tool=%+v root=%+v", toolFrame, rootFrame)
	}
	app.Type("id:skill-path-project-root", "/code/app")
	app.Submit("id:skill-path-project-root")
	waitExists(t, app, "id:skill-path-tool-claude")
	if !app.Find("id:skill-path-tool-hermes").Props.Disabled {
		t.Fatal("HermesAgent 无项目布局，项目级下应禁用")
	}
	app.Hover("id:skill-path-tool-hermes")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("id:skill-path-tool-tip-hermes >> text:/HermesAgent 不支持项目级技能路径。/")
	})
	app.Press("id:skill-path-tool-claude")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:skill-path-dir").Text == "/code/app/.claude/skills" })
	if got := app.Find("id:skill-path-name").Text; got != "app" {
		t.Fatalf("project skill name = %q", got)
	}
	if app.Enabled("id:skill-path-name") || app.Enabled("id:skill-path-dir") {
		t.Fatal("项目级绑定后字段应只读")
	}
	app.Press("id:skill-path-tool-codex")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:skill-path-dir").Text == "/code/app/.agents/skills" })
	app.Press("id:skill-path-project-clear")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:skill-path-dir").Text == "/home/.codex/skills" })
	if got := app.Find("id:skill-path-name").Text; got != "Codex" {
		t.Fatalf("cleared project skill name = %q", got)
	}
	if !app.Enabled("id:skill-path-name") || !app.Enabled("id:skill-path-dir") {
		t.Fatal("清除项目目录后字段应恢复可编辑")
	}
	app.Press("id:skill-path-submit")
	waitGone(t, app, "id:skill-path-dialog")
	args := api.args("CreateSkillPath")
	if len(args) != 3 || args[0] != "Codex" || args[1] != "/home/.codex/skills" || args[2] != "" {
		t.Fatalf("CreateSkillPath args = %#v", args)
	}
	// 编辑态不显示工具选择区。
	state := emptyState()
	state.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "custom", Name: "custom", Dir: "/tmp/custom"}}
	api.setState(state)
	app.Press("id:skills-refresh")
	waitExists(t, app, "id:skill-path-card-edit-0")
	app.Press("id:skill-path-card-edit-0")
	waitExists(t, app, "id:skill-path-dialog")
	if app.Exists("id:skill-path-tool-group") {
		t.Fatal("编辑弹窗不显示工具选择区")
	}
}

// MCP DSH：全局点击展开 profile 选择；项目级下 DSH/Hermes 禁用并 hover 提示；
// 没有 profile 时 DSH 直接禁用并提示。
func TestMcpPathDshProfilesAndUnsupportedProjectTools(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onGetMcpPathPresets = func() ([]domain.McpPathPreset, error) {
		return []domain.McpPathPreset{
			{AgentKey: "codex", Name: "Codex", ConfigPath: "/home/.codex/config.toml", ConfigPrefix: "mcp_servers", ConfigType: "common"},
			{AgentKey: "dsh", Name: "DeepSeek Harness · desktop", ConfigPath: "/home/.dsh/profiles/desktop/cordis.patch.yml", ConfigPrefix: "", ConfigType: "dsh"},
			{AgentKey: "dsh", Name: "DeepSeek Harness · web", ConfigPath: "/home/.dsh/profiles/web/cordis.patch.yml", ConfigPrefix: "", ConfigType: "dsh"},
		}, nil
	}
	api.onGetMcpFormatInfos = func() ([]domain.McpFormatInfo, error) {
		return []domain.McpFormatInfo{
			{ConfigType: "common", Description: "通用", PrefixRequired: true},
			{ConfigType: "dsh", Description: "DSH", PrefixRequired: false},
		}, nil
	}
	api.onGetProjectPresets = func(dir string) ([]domain.ProjectPathPreset, error) {
		return []domain.ProjectPathPreset{
			{AgentKey: "claude", Label: "Claude Code", FolderName: "app", McpConfigPath: "/code/app/.mcp.json", McpConfigPrefix: "mcpServers", McpConfigType: "common"},
		}, nil
	}
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-path-create-open")
	app.Press("id:mcp-path-create-open")
	waitExists(t, app, "id:mcp-path-dialog")
	waitExists(t, app, "id:mcp-path-tool-dsh")
	app.Press("id:mcp-path-tool-dsh")
	waitExists(t, app, "id:mcp-path-preset-DeepSeek Harness · desktop")
	waitExists(t, app, "id:mcp-path-preset-DeepSeek Harness · web")
	if !app.Exists("id:mcp-path-preset-DeepSeek Harness · web >> text:web") ||
		app.Exists("id:mcp-path-preset-DeepSeek Harness · web >> text:DeepSeek Harness · web") {
		t.Fatal("profile 浮层按钮只显示 profile 名，不重复 DeepSeek Harness 前缀")
	}
	desktopFrame := app.Find("id:mcp-path-preset-DeepSeek Harness · desktop").WindowFrame()
	webFrame := app.Find("id:mcp-path-preset-DeepSeek Harness · web").WindowFrame()
	if desktopFrame.Origin.Y != webFrame.Origin.Y {
		t.Fatalf("profile 按钮应 flex 横排：desktop=%+v web=%+v", desktopFrame, webFrame)
	}
	app.Press("id:mcp-path-preset-DeepSeek Harness · web")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-name").Text == "DeepSeek Harness · web" })
	if got := app.Find("id:mcp-path-config").Text; got != "/home/.dsh/profiles/web/cordis.patch.yml" {
		t.Fatalf("dsh profile config = %q", got)
	}
	// profile 选项保留 Pressed 选中语义，触发器可访问名称包含当前 profile。
	app.Press("id:mcp-path-tool-dsh")
	waitExists(t, app, "id:mcp-path-preset-DeepSeek Harness · web")
	if !app.Find("id:mcp-path-preset-DeepSeek Harness · web").Props.Pressed {
		t.Fatal("选中的 profile 选项应带 Pressed 语义")
	}
	if !strings.Contains(app.Find("id:mcp-path-tool-dsh").Props.Label, "web") {
		t.Fatalf("DSH profile 触发器可访问名称应包含当前 profile：%q", app.Find("id:mcp-path-tool-dsh").Props.Label)
	}
	app.Press("id:mcp-path-tool-dsh")
	waitGone(t, app, "id:mcp-path-preset-DeepSeek Harness · web")
	// 双向互斥：选中 DSH 后项目目录选择被禁用并 hover 提示。
	if app.Enabled("id:mcp-path-project-root") || app.Enabled("id:mcp-path-project-pick") {
		t.Fatal("选中 DeepSeek Harness 后项目目录选择应禁用")
	}
	app.Hover("id:mcp-path-project-root")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("id:mcp-path-project-blocked-tip >> text:/DeepSeek Harness 不支持项目级 MCP 路径。/")
	})
	// 改选支持项目级的工具后恢复项目目录可选。
	app.Press("id:mcp-path-tool-codex")
	app.WaitUntil(2*time.Second, func() bool { return app.Enabled("id:mcp-path-project-root") })
	// 项目级：DSH 与 HermesAgent 不支持项目级 MCP，禁用并 hover 提示。
	app.Type("id:mcp-path-project-root", "/code/app")
	app.Submit("id:mcp-path-project-root")
	waitExists(t, app, "id:mcp-path-tool-claude")
	if !app.Find("id:mcp-path-tool-dsh").Props.Disabled {
		t.Fatal("DeepSeek Harness 不支持项目级 MCP，应禁用")
	}
	if !app.Find("id:mcp-path-tool-hermes").Props.Disabled {
		t.Fatal("HermesAgent 不支持项目级 MCP，应禁用")
	}
	app.Hover("id:mcp-path-tool-dsh")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("id:mcp-path-tool-tip-dsh >> text:/DeepSeek Harness 不支持项目级 MCP 路径。/")
	})
	app.Hover("id:mcp-path-tool-hermes")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("id:mcp-path-tool-tip-hermes >> text:/HermesAgent 不支持项目级 MCP 路径。/")
	})
}

// 全局选中 HermesAgent（无项目布局）时，项目目录输入与选择禁用并 hover 提示。
func TestMcpPathHermesGlobalDisablesProjectDirectory(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onGetMcpPathPresets = func() ([]domain.McpPathPreset, error) {
		return []domain.McpPathPreset{
			{AgentKey: "codex", Name: "Codex", ConfigPath: "/home/.codex/config.toml", ConfigPrefix: "mcp_servers", ConfigType: "common"},
			{AgentKey: "hermes", Name: "HermesAgent", ConfigPath: "/home/.hermes/config.yaml", ConfigPrefix: "mcp_servers", ConfigType: "common"},
		}, nil
	}
	api.onGetMcpFormatInfos = func() ([]domain.McpFormatInfo, error) {
		return []domain.McpFormatInfo{{ConfigType: "common", Description: "通用", PrefixRequired: true}}, nil
	}
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-path-create-open")
	app.Press("id:mcp-path-create-open")
	waitExists(t, app, "id:mcp-path-dialog")
	app.Press("id:mcp-path-tool-hermes")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-name").Text == "HermesAgent" })
	if app.Enabled("id:mcp-path-project-root") || app.Enabled("id:mcp-path-project-pick") {
		t.Fatal("选中 HermesAgent 后项目目录选择应禁用")
	}
	app.Hover("id:mcp-path-project-root")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("id:mcp-path-project-blocked-tip >> text:/HermesAgent 不支持项目级 MCP 路径。/")
	})
	app.Press("id:mcp-path-tool-codex")
	app.WaitUntil(2*time.Second, func() bool { return app.Enabled("id:mcp-path-project-root") })
}

// 没有 DSH profile 时：DSH 工具在全局模式直接禁用并 hover 提示原因。
func TestMcpPathDshWithoutProfilesIsDisabledWithTooltip(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onGetMcpPathPresets = func() ([]domain.McpPathPreset, error) {
		return []domain.McpPathPreset{
			{AgentKey: "codex", Name: "Codex", ConfigPath: "/home/.codex/config.toml", ConfigPrefix: "mcp_servers", ConfigType: "common"},
		}, nil
	}
	api.onGetMcpFormatInfos = func() ([]domain.McpFormatInfo, error) {
		return []domain.McpFormatInfo{{ConfigType: "common", Description: "通用", PrefixRequired: true}}, nil
	}
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-path-create-open")
	app.Press("id:mcp-path-create-open")
	waitExists(t, app, "id:mcp-path-dialog")
	waitExists(t, app, "id:mcp-path-tool-dsh")
	if !app.Find("id:mcp-path-tool-dsh").Props.Disabled {
		t.Fatal("没有 profile 时 DSH 应禁用")
	}
	app.Hover("id:mcp-path-tool-dsh")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("id:mcp-path-tool-tip-dsh >> text:/未发现 DeepSeek Harness 的 profile，无法添加该工具的 MCP 路径。/")
	})
}

// 预设加载失败与目录/文件选择失败都走应用内通知，不在弹窗内显示错误位。
func TestPathDialogLoadAndPickErrorsGoToNotifier(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onGetSkillPathPresets = func() ([]domain.SkillPathPreset, error) { return nil, errString("预设坏了") }
	api.onSelectSkillPathDirectory = func(*string) (*domain.WorkspaceSelection, error) { return nil, errString("目录选择坏了") }
	api.onSelectProjectDirectory = func(*string) (*domain.WorkspaceSelection, error) { return nil, errString("项目选择坏了") }
	api.onGetProjectPresets = func(string) ([]domain.ProjectPathPreset, error) { return nil, errString("项目预设坏了") }
	api.onSelectMcpPathConfigFile = func(*string) (*domain.WorkspaceSelection, error) { return nil, errString("配置文件选择坏了") }
	api.onGetMcpPathPresets = func() ([]domain.McpPathPreset, error) { return nil, errString("MCP 预设坏了") }
	api.onGetMcpFormatInfos = func() ([]domain.McpFormatInfo, error) { return nil, errString("格式坏了") }

	app := startSkillsView(t, api)
	waitExists(t, app, "id:skills-add-path")
	app.Press("id:skills-add-path")
	waitExists(t, app, "id:skill-path-dialog")
	waitExists(t, app, "id:skill-path-presets-error >> text:预设坏了")
	if app.Exists("id:skill-path-dialog >> id:skill-path-presets-error") {
		t.Fatal("preset failure must not stay inline in dialog")
	}
	app.Press("id:skill-path-pick-dir")
	waitExists(t, app, "id:skill-path-pick-dir-error >> text:目录选择坏了")
	app.Press("id:skill-path-pick-dir-error-close")
	waitGone(t, app, "id:skill-path-pick-dir-error")
	app.Press("id:skill-path-project-pick")
	waitExists(t, app, "id:skill-path-project-pick-error >> text:项目选择坏了")
	app.Press("id:skill-path-project-pick-error-close")
	waitGone(t, app, "id:skill-path-project-pick-error")
	app.Type("id:skill-path-project-root", "/code/app")
	app.Submit("id:skill-path-project-root")
	waitExists(t, app, "id:skill-path-project-error >> text:项目预设坏了")
	if app.Exists("id:skill-path-dialog >> id:skill-path-project-error") {
		t.Fatal("project preset failure must not stay inline in dialog")
	}
	if app.Exists("text:按 Enter 或离开输入框后加载可用工具。") {
		t.Fatal("project preset failure must not keep the pending-load hint")
	}
	app.Press("id:skill-path-cancel")
	waitGone(t, app, "id:skill-path-dialog")

	mcpApp := startMcpView(t, api)
	waitExists(t, mcpApp, "id:mcp-path-create-open")
	mcpApp.Press("id:mcp-path-create-open")
	waitExists(t, mcpApp, "id:mcp-path-dialog")
	waitExists(t, mcpApp, "id:mcp-path-presets-error >> text:MCP 预设坏了")
	waitExists(t, mcpApp, "id:mcp-path-formats-error >> text:格式坏了")
	if mcpApp.Exists("id:mcp-path-dialog >> id:mcp-path-presets-error") || mcpApp.Exists("id:mcp-path-dialog >> id:mcp-path-formats-error") {
		t.Fatal("MCP preset/format failures must not stay inline in dialog")
	}
	mcpApp.Press("id:mcp-path-pick-config")
	waitExists(t, mcpApp, "id:mcp-path-pick-config-error >> text:配置文件选择坏了")
	for _, id := range []string{"mcp-path-presets-error", "mcp-path-formats-error", "mcp-path-pick-config-error"} {
		mcpApp.Press("id:" + id + "-close")
		waitGone(t, mcpApp, "id:"+id)
	}
	mcpApp.Press("id:mcp-path-project-pick")
	waitExists(t, mcpApp, "id:mcp-path-project-pick-error >> text:项目选择坏了")
	mcpApp.Press("id:mcp-path-project-pick-error-close")
	waitGone(t, mcpApp, "id:mcp-path-project-pick-error")
	mcpApp.Type("id:mcp-path-project-root", "/code/app")
	mcpApp.Submit("id:mcp-path-project-root")
	waitExists(t, mcpApp, "id:mcp-path-project-error >> text:项目预设坏了")
	if mcpApp.Exists("id:mcp-path-dialog >> id:mcp-path-project-error") {
		t.Fatal("MCP project preset failure must not stay inline in dialog")
	}
	if mcpApp.Exists("text:按 Enter 或离开输入框后加载可用工具。") {
		t.Fatal("MCP project preset failure must not keep the pending-load hint")
	}
}

// 项目目录加载成功但当前工具没有项目内路径时走应用内错误通知（技能/MCP 两侧）。
func TestPathProjectMissingToolGoesToNotifier(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onGetSkillPathPresets = func() ([]domain.SkillPathPreset, error) {
		return []domain.SkillPathPreset{{AgentKey: "codex", Name: "Codex", Dir: "/home/.codex/skills"}}, nil
	}
	api.onGetMcpPathPresets = func() ([]domain.McpPathPreset, error) {
		return []domain.McpPathPreset{{AgentKey: "codex", Name: "Codex", ConfigPath: "/home/.codex/config.toml", ConfigPrefix: "mcp_servers", ConfigType: "common"}}, nil
	}
	api.onGetMcpFormatInfos = func() ([]domain.McpFormatInfo, error) {
		return []domain.McpFormatInfo{{ConfigType: "common", Description: "通用", PrefixRequired: true}}, nil
	}
	api.onGetProjectPresets = func(string) ([]domain.ProjectPathPreset, error) { return nil, nil }

	skills := startSkillsView(t, api)
	waitExists(t, skills, "id:skills-add-path")
	skills.Press("id:skills-add-path")
	waitExists(t, skills, "id:skill-path-dialog")
	skills.Press("id:skill-path-tool-codex")
	skills.WaitUntil(2*time.Second, func() bool { return skills.Find("id:skill-path-name").Text == "Codex" })
	skills.Type("id:skill-path-project-root", "/code/app")
	skills.Submit("id:skill-path-project-root")
	waitExists(t, skills, "id:skill-path-project-error >> text:该工具没有可用的项目内路径。")

	mcp := startMcpView(t, api)
	waitExists(t, mcp, "id:mcp-path-create-open")
	mcp.Press("id:mcp-path-create-open")
	waitExists(t, mcp, "id:mcp-path-dialog")
	mcp.Press("id:mcp-path-tool-codex")
	mcp.WaitUntil(2*time.Second, func() bool { return mcp.Find("id:mcp-path-name").Text == "Codex" })
	mcp.Type("id:mcp-path-project-root", "/code/app")
	mcp.Submit("id:mcp-path-project-root")
	waitExists(t, mcp, "id:mcp-path-project-error >> text:该工具没有可用的项目内路径。")
}

// 同名不同工具的 MCP 路径在同步矩阵里按存储键区分列与勾选，提交的 PathID 用存储键。
func TestMCPSyncMatrixUsesStorageKeyForDuplicateDisplayNames(t *testing.T) {
	state := emptyState()
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	state.Document.Config.McpPaths = []domain.McpPathView{
		{ID: "my-app", Name: "my-app", ConfigPath: "/code/a/my-app/.mcp.json", ConfigPrefix: "mcpServers", PrefixRequired: true, Agent: "claude"},
		{ID: "my-app · codex", Name: "my-app", ConfigPath: "/code/b/my-app/.codex/config.toml", ConfigPrefix: "mcp_servers", PrefixRequired: true, Agent: "codex"},
	}
	state.Inspection.Mcps = []domain.McpInspection{{Name: "alpha", Paths: []domain.McpPathStateInspection{
		{PathID: "my-app", State: domain.PathStatePresent, Detail: "present"},
		{PathID: "my-app · codex", State: domain.PathStateMissing, Detail: "missing"},
	}}}
	api := newFakeAPI(state)
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-sync-open")
	app.Press("id:mcp-sync-open")
	waitExists(t, app, "id:mcp-sync-dialog")
	waitExists(t, app, "id:mcp-sync-check-alpha-my-app")
	waitExists(t, app, "id:mcp-sync-check-alpha-my-app · codex")
	waitExists(t, app, "text:已勾选 1 格")
	app.Press("id:mcp-sync-check-alpha-my-app · codex")
	waitExists(t, app, "text:已勾选 2 格")
	app.Press("id:mcp-sync-start")
	app.WaitUntil(2*time.Second, func() bool { return api.count("SyncMcpsToPaths") == 1 })
	recorded := api.args("SyncMcpsToPaths")
	input, ok := recorded[0].(domain.McpSyncInput)
	if !ok {
		t.Fatalf("SyncMcpsToPaths input = %#v", recorded)
	}
	seen := map[string]bool{}
	for _, cell := range input.Cells {
		if cell.ServerName == "alpha" {
			seen[cell.PathID] = true
		}
	}
	if !seen["my-app"] || !seen["my-app · codex"] {
		t.Fatalf("sync cells must use storage-key PathIDs: %+v", input.Cells)
	}
}

// 技能导入弹窗的本地目录/批量文件选择失败走应用内通知，不落到预览错误位。
func TestSkillImportPickerErrorsGoToNotifier(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onSelectLocalSkillSourceDirectory = func(*string) (*domain.WorkspaceSelection, error) {
		return nil, errString("本地目录坏了")
	}
	api.onSelectSkillBatchImportFile = func() (*domain.SkillBatchImportFile, error) {
		return nil, errString("批量文件坏了")
	}
	app := startSkillsView(t, api)
	openSkillSources(t, app)
	app.Press("id:skills-add-source")
	waitExists(t, app, "id:skill-import-dialog")
	app.Press("id:skill-import-kind-local")
	waitExists(t, app, "id:skill-import-local-pick")
	app.Press("id:skill-import-local-pick")
	waitExists(t, app, "id:skill-import-pick-local-error >> text:本地目录坏了")
	if app.Exists("id:skill-import-dialog-error") {
		t.Fatal("local directory pick failure must not use dialog inline error")
	}
	app.Press("id:skill-import-kind-batch")
	waitExists(t, app, "id:skill-import-batch-pick")
	app.Press("id:skill-import-batch-pick")
	waitExists(t, app, "id:skill-import-pick-batch-error >> text:批量文件坏了")
	if app.Exists("id:skill-import-dialog-error") {
		t.Fatal("batch file pick failure must not use dialog inline error")
	}
}
