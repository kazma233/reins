package workspace

import (
	"math"
	"regexp"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	domain "reins/internal/workspace"
)

func assertWithinWindow(t *testing.T, name string, frame core.Bounds) {
	t.Helper()
	if frame.Size.Width <= 0 || frame.Size.Height <= 0 {
		t.Fatalf("%s has empty frame %+v", name, frame)
	}
	if frame.Origin.X < -0.5 || frame.Origin.Y < -0.5 || frame.Origin.X+frame.Size.Width > 1200.5 || frame.Origin.Y+frame.Size.Height > 800.5 {
		t.Fatalf("%s frame %+v outside 1200x800", name, frame)
	}
}

func assertNoCardSurface(t *testing.T, app *nsgotest.App, id string) {
	t.Helper()
	row := app.Find("id:" + id)
	if row == nil {
		t.Fatalf("missing table row %s", id)
	}
	if row.Style.BorderWidth != 0 || row.Style.CornerRadius != 0 {
		t.Fatalf("%s must be a flat table row, not a card: style=%+v", id, row.Style)
	}
}

func assertAlignedX(t *testing.T, label string, got, want *nsgotest.View) {
	t.Helper()
	gotFrame := got.WindowFrame()
	wantFrame := want.WindowFrame()
	if math.Abs(float64(gotFrame.Origin.X-wantFrame.Origin.X)) > 0.5 {
		t.Fatalf("%s left edge %v does not align with title %v", label, gotFrame.Origin.X, wantFrame.Origin.X)
	}
}

func assertHeaderColumnsAlign(t *testing.T, app *nsgotest.App, pairs [][2]string) {
	t.Helper()
	for _, pair := range pairs {
		head := app.Find("id:" + pair[0]).WindowFrame()
		cell := app.Find("id:" + pair[1]).WindowFrame()
		if math.Abs(float64(head.Origin.X-cell.Origin.X)) > 8.5 {
			t.Fatalf("header %q should align with its column %q: header=%+v cell=%+v", pair[0], pair[1], head, cell)
		}
	}
}

func TestWorkspaceToplevelPagesTablesFitWindow(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "git", ID: "s1", Repo: "https://github.com/acme/skills.git", Ref: new("main"), Label: "https://github.com/acme/skills.git · main", Description: new("官方技能库"), IncludeNamePatterns: []string{"agent-*"}, IncludePathPatterns: []string{"python/*"}, AssociatedPathCount: new(1)},
		{Type: "local", ID: "l1", RootPath: "/tmp/local-skills", Label: "/tmp/local-skills", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: new(1)},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "codex", Name: "codex", Dir: "/Users/example/.codex/skills"}}
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{"-y", "server"}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	state.Document.Config.McpPaths = []domain.McpPathView{{ID: "claude", Name: "claude", ConfigPath: "/tmp/claude.json", ConfigPrefix: "mcpServers", PrefixRequired: true}}
	api := newFakeAPI(state)
	app, switchTo := startWorkspaceModes(t, api, "skills")
	waitExists(t, app, "id:skills-paths-table-header")

	if app.Exists("id:workspace-page") || app.Exists("id:workspace-tabs") {
		t.Fatal("workspace shell page and tabs must be removed")
	}
	if app.Exists("id:skills-source-search") || app.Exists("id:skills-add-source") || app.Exists("id:skills-export-json") {
		t.Fatal("source actions belong to the sources subpage")
	}
	if app.Exists("id:skills-sync-sources") || app.Exists("id:skills-sources-last-fetched") {
		t.Fatal("global fetch controls belong to the git sources classification")
	}
	for _, id := range []string{
		"skills-page", "skills-panel", "skills-refresh",
		"skills-panel-actions", "skills-panel-body", "skills-sync-detected", "skills-open-sources", "skills-add-path",
		"skills-paths-actions", "skills-paths-column", "skills-paths-header", "skills-paths-scroll",
		"skills-paths-table", "skills-paths-table-header", "skill-path-card-0",
	} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	skillsHeader := app.Find("id:page-header").WindowFrame()
	for _, id := range []string{"skills-open-sources", "skills-sync-detected"} {
		frame := app.Find("id:" + id).WindowFrame()
		if frame.Origin.X < skillsHeader.Origin.X-0.5 || frame.Origin.X+frame.Size.Width > skillsHeader.Origin.X+skillsHeader.Size.Width+0.5 {
			t.Fatalf("page header action %s must stay in the page header: entry=%+v header=%+v", id, frame, skillsHeader)
		}
	}
	skillsPathsHeader := app.Find("id:skills-paths-header").WindowFrame()
	for _, id := range []string{"skills-add-path", "skills-refresh"} {
		frame := app.Find("id:" + id).WindowFrame()
		if frame.Origin.X < skillsPathsHeader.Origin.X-0.5 || frame.Origin.Y < skillsPathsHeader.Origin.Y-0.5 ||
			frame.Origin.X+frame.Size.Width > skillsPathsHeader.Origin.X+skillsPathsHeader.Size.Width+0.5 ||
			frame.Origin.Y+frame.Size.Height > skillsPathsHeader.Origin.Y+skillsPathsHeader.Size.Height+0.5 {
			t.Fatalf("%s must sit above the path table: action=%+v header=%+v", id, frame, skillsPathsHeader)
		}
	}
	if kind := app.Find("id:skills-paths-scroll").Kind; kind != nsgotest.KindScroll {
		t.Fatalf("skills paths scroll kind = %v, want scroll", kind)
	}
	assertNoCardSurface(t, app, "skill-path-card-0")
	assertHeaderColumnsAlign(t, app, [][2]string{
		{"skills-paths-table-header >> text:名称", "skill-path-name-0"},
		{"skills-paths-table-header >> text:已装", "skill-path-installed-empty-0"},
		{"skills-paths-table-header >> text:外部 / 待清理", "skill-path-external-pending-empty-0"},
		{"skills-paths-table-header >> text:技能目录", "skill-path-dir-cell-codex"},
	})

	// Home -> sources subpage uses the unified page header and back control.
	// 默认 Git 分类在前，本地来源在第二个 Tab。
	openSkillSources(t, app)
	waitExists(t, app, "id:skills-sources-table-header")
	for _, id := range []string{
		"skills-sources-page", "skills-sources-back", "skills-sources-actions", "skills-sources-panel-body",
		"skills-source-search", "skills-add-source", "skills-refresh", "skills-source-tabs",
		"skills-source-tab-local", "skills-source-tab-git",
		"skills-sources-column", "skills-sources-header", "skills-git-sources-header",
		"skills-git-sources-actions", "skills-sync-sources", "skills-sources-last-fetched", "skills-export-json",
		"skills-sources-scroll", "skills-sources-table", "skills-sources-table-header", "source-card-0",
	} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	if got := app.Find("id:skills-export-json >> text:导出"); got == nil {
		t.Fatal("导出按钮文案应为「导出」")
	}
	// 表头顺序：时间 / 全部拉取 / 导出 从左到右。
	lastFetchedFrame := app.Find("id:skills-sources-last-fetched").WindowFrame()
	syncFrame := app.Find("id:skills-sync-sources").WindowFrame()
	exportFrame := app.Find("id:skills-export-json").WindowFrame()
	if !(lastFetchedFrame.Origin.X < syncFrame.Origin.X && syncFrame.Origin.X < exportFrame.Origin.X) {
		t.Fatalf("Git 表头顺序应为 时间/全部拉取/导出：%+v %+v %+v", lastFetchedFrame, syncFrame, exportFrame)
	}
	if got := app.Find("id:skills-sources-back").Props.Label; got != "返回 Skills" {
		t.Fatalf("skills sources back label = %q", got)
	}
	sourcesHeader := app.Find("id:skills-sources-header").WindowFrame()
	for _, id := range []string{"skills-source-search", "skills-add-source", "skills-refresh", "skills-source-tabs"} {
		frame := app.Find("id:" + id).WindowFrame()
		if frame.Origin.Y < sourcesHeader.Origin.Y-0.5 || frame.Origin.Y+frame.Size.Height > sourcesHeader.Origin.Y+sourcesHeader.Size.Height+0.5 {
			t.Fatalf("%s must sit above the sources table, not in the page header: action=%+v header=%+v", id, frame, sourcesHeader)
		}
	}
	assertNoCardSurface(t, app, "source-card-0")
	if header := app.Find("id:page-header").WindowFrame(); app.Find("id:skills-sources-back").WindowFrame().Origin.X < header.Origin.X-0.5 ||
		app.Find("id:skills-sources-back").WindowFrame().Origin.Y < header.Origin.Y-0.5 ||
		app.Find("id:skills-sources-back").WindowFrame().Origin.Y+app.Find("id:skills-sources-back").WindowFrame().Size.Height > header.Origin.Y+header.Size.Height+0.5 {
		t.Fatalf("skills sources back button must live inside the unified page header: header=%+v", header)
	}
	assertHeaderColumnsAlign(t, app, [][2]string{
		{"skills-sources-table-header >> text:来源", "source-cell-0"},
		{"skills-sources-table-header >> text:分支 / 上次拉取", "source-sync-0"},
		{"skills-sources-table-header >> text:匹配规则", "source-rules-0"},
	})
	gitSourceTitle := app.Find("id:source-card-0 >> text:官方技能库")
	gitSourceRepo := app.Find("id:source-cell-0 >> text:https://github.com/acme/skills.git")
	if gitSourceTitle == nil || gitSourceRepo == nil {
		t.Fatal("Git 来源标题与副标题缺失")
	}
	if diff := math.Abs(float64(gitSourceTitle.WindowFrame().Origin.X - gitSourceRepo.WindowFrame().Origin.X)); diff > 0.5 {
		t.Fatalf("来源列标题与下方链接应左对齐：title=%+v repo=%+v", gitSourceTitle.WindowFrame(), gitSourceRepo.WindowFrame())
	}
	// 匹配规则纯文字展示：名称与路径匹配在同一行文本内，允许换行。
	ruleText := app.Find("id:source-rules-0 >> text:名称：agent-*　路径：python/*")
	if ruleText == nil {
		t.Fatal("source rule text missing")
	}
	// 切到本地分类：独立表格，不出现拉取与导出控件。
	app.Press("id:skills-source-tab-local")
	waitExists(t, app, "id:skills-local-sources-table-header")
	if app.Exists("id:skills-sync-sources") || app.Exists("id:skills-sources-last-fetched") || app.Exists("id:skills-export-json") {
		t.Fatal("local tab must not show git fetch/export controls")
	}
	for _, id := range []string{"skills-local-sources-scroll", "skills-local-sources-table", "skills-local-sources-table-header", "source-card-0"} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	assertNoCardSurface(t, app, "source-card-0")
	assertHeaderColumnsAlign(t, app, [][2]string{
		{"skills-local-sources-table-header >> text:来源", "source-cell-0"},
		{"skills-local-sources-table-header >> text:匹配规则", "source-rules-0"},
	})
	if api.count("GetWorkspaceState") != 1 {
		t.Fatalf("subpage navigation must not refetch: calls=%d", api.count("GetWorkspaceState"))
	}
	backToSkillsHome(t, app)
	if app.Exists("id:skills-sources-table-header") {
		t.Fatal("back must return to the Skills home table")
	}
	if api.count("GetWorkspaceState") != 1 {
		t.Fatalf("returning home must not refetch: calls=%d", api.count("GetWorkspaceState"))
	}

	switchTo("mcp")
	waitExists(t, app, "id:mcp-page")
	waitExists(t, app, "id:mcp-paths-table-header")
	if app.Exists("id:mcp-create-open") {
		t.Fatal("MCP server creation belongs to the MCP servers subpage")
	}
	for _, id := range []string{
		"mcp-page", "mcp-panel", "mcp-refresh",
		"mcp-panel-actions", "mcp-panel-body", "mcp-sync-open", "mcp-path-create-open", "mcp-sync-detected", "mcp-open-servers",
		"mcp-paths-actions", "mcp-paths-column", "mcp-paths-header", "mcp-paths-scroll",
		"mcp-paths-table", "mcp-paths-table-header", "mcp-path-card-0",
	} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	mcpHeader := app.Find("id:page-header").WindowFrame()
	for _, id := range []string{"mcp-open-servers", "mcp-sync-detected"} {
		frame := app.Find("id:" + id).WindowFrame()
		if frame.Origin.X < mcpHeader.Origin.X-0.5 || frame.Origin.X+frame.Size.Width > mcpHeader.Origin.X+mcpHeader.Size.Width+0.5 {
			t.Fatalf("page header action %s must stay in the page header: entry=%+v header=%+v", id, frame, mcpHeader)
		}
	}
	mcpPathsHeader := app.Find("id:mcp-paths-header").WindowFrame()
	for _, id := range []string{"mcp-sync-open", "mcp-path-create-open", "mcp-refresh"} {
		frame := app.Find("id:" + id).WindowFrame()
		if frame.Origin.X < mcpPathsHeader.Origin.X-0.5 || frame.Origin.Y < mcpPathsHeader.Origin.Y-0.5 ||
			frame.Origin.X+frame.Size.Width > mcpPathsHeader.Origin.X+mcpPathsHeader.Size.Width+0.5 ||
			frame.Origin.Y+frame.Size.Height > mcpPathsHeader.Origin.Y+mcpPathsHeader.Size.Height+0.5 {
			t.Fatalf("%s must sit above the path table: action=%+v header=%+v", id, frame, mcpPathsHeader)
		}
	}
	assertNoCardSurface(t, app, "mcp-path-card-0")
	assertHeaderColumnsAlign(t, app, [][2]string{
		{"mcp-paths-table-header >> text:名称", "mcp-path-name-0"},
		{"mcp-paths-table-header >> text:配置文件", "mcp-path-config-0"},
		{"mcp-paths-table-header >> text:前缀", "mcp-path-prefix-0"},
		{"mcp-paths-table-header >> text:MCP", "mcp-path-mcp-0"},
	})
	openMcpServers(t, app)
	for _, id := range []string{
		"mcp-servers-page", "mcp-servers-back", "mcp-servers-actions", "mcp-create-open", "mcp-refresh",
		"mcp-servers-column", "mcp-servers-header", "mcp-servers-scroll",
		"mcp-servers-table", "mcp-servers-table-header", "mcp-card-0", "mcp-card-edit-alpha",
	} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	if got := app.Find("id:mcp-servers-back").Props.Label; got != "返回 MCP" {
		t.Fatalf("MCP servers back label = %q", got)
	}
	serversHeader := app.Find("id:mcp-servers-header").WindowFrame()
	for _, id := range []string{"mcp-create-open", "mcp-refresh"} {
		frame := app.Find("id:" + id).WindowFrame()
		if frame.Origin.Y < serversHeader.Origin.Y-0.5 || frame.Origin.Y+frame.Size.Height > serversHeader.Origin.Y+serversHeader.Size.Height+0.5 {
			t.Fatalf("%s must sit above the MCP servers table, not in the page header: action=%+v header=%+v", id, frame, serversHeader)
		}
	}
	assertNoCardSurface(t, app, "mcp-card-0")
	backFrame := app.Find("id:mcp-servers-back").WindowFrame()
	headerFrame := app.Find("id:page-header").WindowFrame()
	if backFrame.Origin.X < headerFrame.Origin.X-0.5 || backFrame.Origin.Y < headerFrame.Origin.Y-0.5 ||
		backFrame.Origin.Y+backFrame.Size.Height > headerFrame.Origin.Y+headerFrame.Size.Height+0.5 {
		t.Fatalf("MCP servers back button must live inside the unified page header: back=%+v header=%+v", backFrame, headerFrame)
	}
	assertHeaderColumnsAlign(t, app, [][2]string{
		{"mcp-servers-table-header >> text:服务", "mcp-cell-0"},
		{"mcp-servers-table-header >> text:传输", "mcp-transport-0"},
		{"mcp-servers-table-header >> text:摘要", "mcp-summary-0"},
	})
	if api.count("GetWorkspaceState") != 2 {
		t.Fatalf("entering MCP loads once, calls=%d", api.count("GetWorkspaceState"))
	}
	backToMcpHome(t, app)
	if api.count("GetWorkspaceState") != 2 {
		t.Fatalf("returning from MCP servers must not refetch, calls=%d", api.count("GetWorkspaceState"))
	}
}

func TestWorkspaceTableRowsStackAndKeepActionsInside(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/sources/one", Label: "来源一", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: new(1)},
		{Type: "local", ID: "s2", RootPath: "/sources/two", Label: "来源二", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: new(1)},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{
		{ID: "codex", Name: "codex", Dir: "/codex/skills"},
		{ID: "claude", Name: "claude", Dir: "/claude/skills"},
	}
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
		{Name: "beta", Transport: domain.TransportHTTP, URL: new("https://beta.example.com/mcp"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	state.Document.Config.McpPaths = []domain.McpPathView{
		{ID: "claude", Name: "claude", ConfigPath: "/tmp/claude.json", ConfigPrefix: "mcpServers", PrefixRequired: true},
		{ID: "pi", Name: "pi", ConfigPath: "/tmp/pi.json", ConfigPrefix: "mcpServers", PrefixRequired: true},
	}
	api := newFakeAPI(state)
	app, switchTo := startWorkspaceModes(t, api, "skills")
	waitExists(t, app, "id:skill-path-card-1")
	openLocalSourcesTab(t, app)
	waitExists(t, app, "id:source-card-1")

	for _, pair := range [][2]string{{"source-card-0", "source-card-1"}} {
		first := app.Find("id:" + pair[0]).WindowFrame()
		second := app.Find("id:" + pair[1]).WindowFrame()
		if math.Abs(float64(second.Origin.Y-(first.Origin.Y+first.Size.Height))) > 0.5 {
			t.Fatalf("%s and %s should be adjacent table rows: first=%+v second=%+v", pair[0], pair[1], first, second)
		}
	}
	sourceRow := app.Find("id:source-card-0").WindowFrame()
	sourceAction := app.Find("id:source-manage-0").WindowFrame()
	if sourceAction.Origin.X < sourceRow.Origin.X-0.5 || sourceAction.Origin.X+sourceAction.Size.Width > sourceRow.Origin.X+sourceRow.Size.Width+0.5 {
		t.Fatalf("source action must stay inside its row: row=%+v action=%+v", sourceRow, sourceAction)
	}
	backToSkillsHome(t, app)
	waitExists(t, app, "id:skill-path-card-1")
	firstPath := app.Find("id:skill-path-card-0").WindowFrame()
	secondPath := app.Find("id:skill-path-card-1").WindowFrame()
	if math.Abs(float64(secondPath.Origin.Y-(firstPath.Origin.Y+firstPath.Size.Height))) > 0.5 {
		t.Fatalf("path rows should be adjacent: first=%+v second=%+v", firstPath, secondPath)
	}
	pathAction := app.Find("id:skill-path-manage-0").WindowFrame()
	if pathAction.Origin.X < firstPath.Origin.X-0.5 || pathAction.Origin.X+pathAction.Size.Width > firstPath.Origin.X+firstPath.Size.Width+0.5 {
		t.Fatalf("path action must stay inside its row: row=%+v action=%+v", firstPath, pathAction)
	}

	switchTo("mcp")
	waitExists(t, app, "id:mcp-page")
	waitExists(t, app, "id:mcp-path-card-1")
	firstMcpPath := app.Find("id:mcp-path-card-0").WindowFrame()
	secondMcpPath := app.Find("id:mcp-path-card-1").WindowFrame()
	if math.Abs(float64(secondMcpPath.Origin.Y-(firstMcpPath.Origin.Y+firstMcpPath.Size.Height))) > 0.5 {
		t.Fatalf("MCP path rows should be adjacent: first=%+v second=%+v", firstMcpPath, secondMcpPath)
	}
	openMcpServers(t, app)
	waitExists(t, app, "id:mcp-card-1")
	firstMcp := app.Find("id:mcp-card-0").WindowFrame()
	secondMcp := app.Find("id:mcp-card-1").WindowFrame()
	if math.Abs(float64(secondMcp.Origin.Y-(firstMcp.Origin.Y+firstMcp.Size.Height))) > 0.5 {
		t.Fatalf("MCP server rows should be adjacent: first=%+v second=%+v", firstMcp, secondMcp)
	}
}

func TestWorkspaceTablesLongContentStaysInsideRows(t *testing.T) {
	longDir := "/Users/example/workspace/" + strings.Repeat("nested-segment/", 14) + "skills"
	longConfig := "/Users/example/workspace/" + strings.Repeat("nested-segment/", 14) + "mcp.json"
	longDescription := "官方技能库（" + strings.Repeat("很长的来源说明标题", 6) + "）"
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: longDir, Label: longDir, Description: new(longDescription), AssociatedPathCount: new(1)},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "longpath", Name: "longpath", Dir: longDir}}
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	state.Document.Config.McpPaths = []domain.McpPathView{{ID: "very-long-mcp-path-name-for-layout-testing", Name: "very-long-mcp-path-name-for-layout-testing", ConfigPath: longConfig, ConfigPrefix: "mcpServers", PrefixRequired: true}}
	api := newFakeAPI(state)
	app, switchTo := startWorkspaceModes(t, api, "skills")
	waitExists(t, app, "id:skill-path-card-0")

	row := app.Find("id:skill-path-card-0").WindowFrame()
	dirTrigger := app.Find("id:skill-path-dir-longpath")
	if len(dirTrigger.Children) == 0 {
		t.Fatal("path entry must render its directory line")
	}
	dirText := dirTrigger.Children[0]
	if dirText.MaxLines != 2 {
		t.Fatalf("long path should wrap up to two lines: MaxLines=%d", dirText.MaxLines)
	}
	if frame := dirText.WindowFrame(); frame.Origin.X < row.Origin.X-0.5 || frame.Origin.X+frame.Size.Width > row.Origin.X+row.Size.Width+0.5 {
		t.Fatalf("long path overflows its row: text=%+v row=%+v", frame, row)
	}
	openLocalSourcesTab(t, app)
	waitExists(t, app, "id:source-card-0")
	sourceRow := app.Find("id:source-card-0").WindowFrame()
	sourceTitle := app.Find("id:source-card-0 >> text:" + longDescription)
	if sourceTitle == nil || sourceTitle.MaxLines != 1 {
		t.Fatalf("long source title should clamp to one line with tooltip access: %+v", sourceTitle)
	}
	if frame := sourceTitle.WindowFrame(); frame.Origin.X < sourceRow.Origin.X-0.5 || frame.Origin.X+frame.Size.Width > sourceRow.Origin.X+sourceRow.Size.Width+0.5 {
		t.Fatalf("source title overflows row: title=%+v row=%+v", frame, sourceRow)
	}
	sourceLabel := app.Find("id:source-cell-0 >> text:/" + regexp.QuoteMeta(longDir) + "/")
	if sourceLabel == nil || sourceLabel.MaxLines != 1 {
		t.Fatalf("source label subtitle must be single-line: %+v", sourceLabel)
	}
	if diff := math.Abs(float64(sourceTitle.WindowFrame().Origin.X - sourceLabel.WindowFrame().Origin.X)); diff > 0.5 {
		t.Fatalf("来源列标题与下方链接应左对齐：title=%+v label=%+v", sourceTitle.WindowFrame(), sourceLabel.WindowFrame())
	}

	switchTo("mcp")
	waitExists(t, app, "id:mcp-path-card-0")
	pathRow := app.Find("id:mcp-path-card-0").WindowFrame()
	configLine := app.Find("id:mcp-path-config-0 >> text:/" + regexp.QuoteMeta(longConfig) + "/")
	if configLine == nil || configLine.MaxLines != 2 {
		t.Fatalf("MCP path line should wrap up to two lines: %+v", configLine)
	}
	if frame := configLine.WindowFrame(); frame.Origin.X < pathRow.Origin.X-0.5 || frame.Origin.X+frame.Size.Width > pathRow.Origin.X+pathRow.Size.Width+0.5 {
		t.Fatalf("MCP path line overflows row: text=%+v row=%+v", frame, pathRow)
	}
	mcpPathTitle := app.Find("text:very-long-mcp-path-name-for-layout-testing")
	if mcpPathTitle == nil || mcpPathTitle.MaxLines != 1 {
		t.Fatalf("long MCP path name should clamp to one line with tooltip: %+v", mcpPathTitle)
	}
	if frame := mcpPathTitle.WindowFrame(); frame.Origin.X < pathRow.Origin.X-0.5 || frame.Origin.X+frame.Size.Width > pathRow.Origin.X+pathRow.Size.Width+0.5 {
		t.Fatalf("MCP path title overflows row: title=%+v row=%+v", frame, pathRow)
	}

	// MCP form is grouped and stays in the window, reachable from the servers subpage.
	openMcpServers(t, app)
	app.Press("id:mcp-create-open")
	waitExists(t, app, "id:mcp-create-dialog")
	for _, id := range []string{"mcp-form-basic", "mcp-form-connection", "mcp-form-advanced", "mcp-name", "mcp-homepage", "mcp-args", "mcp-env", "mcp-timeout", "mcp-submit"} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	app.Press("id:mcp-create-close")
	waitGone(t, app, "id:mcp-create-dialog")
}

func TestMCPSyncMatrixHeadersClampLongNames(t *testing.T) {
	longServer := "very-long-mcp-server-name-that-must-not-overlap-the-checkbox-column"
	longPath := "very-long-mcp-path-name-that-must-not-overlap-cells"
	state := emptyState()
	state.Document.Config.Mcps = []domain.McpConfigView{{
		Name: longServer, Transport: domain.TransportStdio, Command: new("npx"),
		Args: []string{}, Env: map[string]string{}, Headers: map[string]string{},
	}}
	state.Document.Config.McpPaths = []domain.McpPathView{{
		ID: longPath, Name: longPath, ConfigPath: "/tmp/" + longPath + ".json", ConfigPrefix: "mcpServers", PrefixRequired: true,
	}}
	api := newFakeAPI(state)
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-panel")
	app.Press("id:mcp-sync-open")
	waitExists(t, app, "id:mcp-sync-dialog")
	waitExists(t, app, "id:mcp-sync-matrix")
	rowHeader := app.Find("id:mcp-sync-row-header-" + longServer).WindowFrame()
	rowText := app.Find("id:mcp-sync-row-header-" + longServer + " >> text:" + longServer)
	if rowText == nil || rowText.MaxLines != 1 {
		t.Fatalf("row header name must clamp to one line: %+v", rowText)
	}
	if frame := rowText.WindowFrame(); frame.Origin.X+frame.Size.Width > rowHeader.Origin.X+rowHeader.Size.Width+0.5 {
		t.Fatalf("row header text overflows its cell: text=%+v cell=%+v", frame, rowHeader)
	}
	cell := app.Find("id:mcp-sync-cell-" + longServer + "-" + longPath).WindowFrame()
	if rowHeader.Origin.X+rowHeader.Size.Width > cell.Origin.X+0.5 {
		t.Fatalf("row header overlaps the next column: header=%+v cell=%+v", rowHeader, cell)
	}
	colHeader := app.Find("id:mcp-sync-col-header-" + longPath).WindowFrame()
	colText := app.Find("id:mcp-sync-col-header-" + longPath + " >> text:" + longPath)
	if colText == nil || colText.MaxLines != 1 {
		t.Fatalf("column header name must clamp to one line: %+v", colText)
	}
	if frame := colText.WindowFrame(); frame.Origin.X+frame.Size.Width > colHeader.Origin.X+colHeader.Size.Width+0.5 {
		t.Fatalf("column header text overflows its cell: text=%+v cell=%+v", frame, colHeader)
	}
}

func TestWorkspaceDialogsFitWindowAndMatrixScrolls(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/sources/s1", Label: "来源一", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: new(1)},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "codex", Name: "codex", Dir: "/codex/skills"}}
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	for i := 1; i <= 8; i++ {
		name := "p" + itoa(i)
		state.Document.Config.McpPaths = append(state.Document.Config.McpPaths, domain.McpPathView{
			ID: name, Name: name, ConfigPath: "/tmp/" + name + ".json", ConfigPrefix: "mcpServers", PrefixRequired: true,
		})
	}
	api := newFakeAPI(state)
	app, switchTo := startWorkspaceModes(t, api, "skills")
	waitExists(t, app, "id:skills-paths-table-header")

	// Skill manage (wide) dialog stays inside the window with fixed footer.
	app.Press("id:skill-path-manage-0")
	waitExists(t, app, "id:skill-manage-dialog")
	for _, id := range []string{"skill-manage-dialog", "skill-manage-close", "skill-manage-footer-close", "skill-manage-apply"} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	app.Press("id:skill-manage-close")
	waitGone(t, app, "id:skill-manage-dialog")

	// Import dialog with its tallest form (batch JSON) keeps footer visible.
	openLocalSourcesTab(t, app)
	app.Press("id:skills-add-source")
	waitExists(t, app, "id:skill-import-dialog")
	app.Press("id:skill-import-kind-batch")
	waitExists(t, app, "id:skill-import-batch-json")
	for _, id := range []string{"skill-import-dialog", "skill-import-submit", "skill-import-close"} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	app.Press("id:skill-import-close")
	waitGone(t, app, "id:skill-import-dialog")

	// MCP sync with many path columns must scroll the matrix horizontally
	// instead of pushing the dialog outside the window.
	switchTo("mcp")
	waitExists(t, app, "id:mcp-page")
	waitExists(t, app, "id:mcp-panel")
	app.Press("id:mcp-sync-open")
	waitExists(t, app, "id:mcp-sync-dialog")
	waitExists(t, app, "id:mcp-sync-matrix")
	scroll := app.Find("id:mcp-sync-matrix-scroll")
	if scroll.Kind != nsgotest.KindScroll {
		t.Fatalf("mcp sync matrix wrapper kind = %v, want scroll", scroll.Kind)
	}
	for _, id := range []string{"mcp-sync-dialog", "mcp-sync-close", "mcp-sync-start", "mcp-sync-matrix-scroll"} {
		assertWithinWindow(t, id, app.Find("id:"+id).WindowFrame())
	}
	dialogFrame := app.Find("id:mcp-sync-dialog").WindowFrame()
	scrollFrame := app.Find("id:mcp-sync-matrix-scroll").WindowFrame()
	if scrollFrame.Origin.X < dialogFrame.Origin.X-0.5 || scrollFrame.Origin.X+scrollFrame.Size.Width > dialogFrame.Origin.X+dialogFrame.Size.Width+0.5 {
		t.Fatalf("matrix scroll frame %+v overflows dialog %+v", scrollFrame, dialogFrame)
	}
	if cellFrame := app.Find("id:mcp-sync-check-alpha-p1").WindowFrame(); cellFrame.Origin.X < scrollFrame.Origin.X-0.5 || cellFrame.Origin.X+cellFrame.Size.Width > scrollFrame.Origin.X+scrollFrame.Size.Width+0.5 {
		t.Fatalf("first matrix cell frame %+v overflows scroll viewport %+v", cellFrame, scrollFrame)
	}
	colHeader := app.Find("id:mcp-sync-col-header-p1").WindowFrame()
	cell := app.Find("id:mcp-sync-cell-alpha-p1").WindowFrame()
	if colHeader.Size.Width < 100 || cell.Size.Width < 100 {
		t.Fatalf("matrix column too narrow: header=%+v cell=%+v", colHeader, cell)
	}
	if colHeader.Origin.X < cell.Origin.X-0.5 || colHeader.Origin.X > cell.Origin.X+0.5 {
		t.Fatalf("matrix header/cell misaligned: header=%+v cell=%+v", colHeader, cell)
	}
	app.Press("id:mcp-sync-close")
	waitGone(t, app, "id:mcp-sync-dialog")
}

func TestWorkspaceListTitlesAvoidNestedHoverHighlight(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/sources/one", Label: "来源一", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: new(1)},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "codex", Name: "codex", Dir: "/codex/skills"}}
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	state.Document.Config.McpPaths = []domain.McpPathView{{ID: "p1", Name: "p1", ConfigPath: "/tmp/p1.json", ConfigPrefix: "mcpServers", PrefixRequired: true}}
	api := newFakeAPI(state)
	app, switchTo := startWorkspaceModes(t, api, "skills")

	waitExists(t, app, "id:skill-path-card-0")
	assertRowHoverOnly(t, app, "skill-path-card-0", "skill-path-card-edit-0")
	openLocalSourcesTab(t, app)
	waitExists(t, app, "id:source-card-0")
	assertRowHoverOnly(t, app, "source-card-0", "source-card-edit-0")

	switchTo("mcp")
	waitExists(t, app, "id:mcp-path-card-0")
	assertRowHoverOnly(t, app, "mcp-path-card-0", "mcp-path-card-edit-p1")
	openMcpServers(t, app)
	waitExists(t, app, "id:mcp-card-0")
	assertRowHoverOnly(t, app, "mcp-card-0", "mcp-card-edit-alpha")
}

func assertRowHoverOnly(t *testing.T, app *nsgotest.App, rowID, titleID string) {
	t.Helper()
	row := app.Find("id:" + rowID)
	title := app.Find("id:" + titleID)
	if row == nil || title == nil {
		t.Fatalf("missing row %s or title %s", rowID, titleID)
	}
	baseRowBackground := row.Style.Background
	baseTitleBackground := title.Style.Background
	app.Hover("id:" + titleID)
	row = app.Find("id:" + rowID)
	title = app.Find("id:" + titleID)
	if !row.Hovered || row.Style.Background == baseRowBackground {
		t.Fatalf("hovering title %s must highlight its row %s: hovered=%v base=%v hover=%v", titleID, rowID, row.Hovered, baseRowBackground, row.Style.Background)
	}
	if title.Style.Background != baseTitleBackground {
		t.Fatalf("title button %s must not add a nested hover highlight: base=%v hover=%v", titleID, baseTitleBackground, title.Style.Background)
	}
	app.HoverOut()
}

func TestWorkspaceTableRowsHoverAndPressRegions(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/sources/one", Label: "来源一", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: new(1)},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "codex", Name: "codex", Dir: "/codex/skills"}}
	api := newFakeAPI(state)
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skill-path-card-0")

	// Detail click follows the same edit path as the title button.
	app.Press("id:skill-path-dir-codex")
	waitExists(t, app, "id:skill-path-dialog")
	app.Press("id:skill-path-cancel")
	waitGone(t, app, "id:skill-path-dialog")
	app.Press("id:skill-path-manage-0")
	waitExists(t, app, "id:skill-manage-dialog")
	if app.Exists("id:skill-path-dialog") {
		t.Fatal("path row action button must not trigger the edit dialog")
	}
	app.Press("id:skill-manage-close")
	waitGone(t, app, "id:skill-manage-dialog")

	openLocalSourcesTab(t, app)
	waitExists(t, app, "id:source-card-0")
	source := app.Find("id:source-card-0")
	baseBackground := source.Style.Background
	app.Hover("id:source-cell-0")
	source = app.Find("id:source-card-0")
	if !source.Hovered || source.Style.Background == baseBackground {
		t.Fatalf("hovering source row content must highlight the whole row: hovered=%v base=%v hover=%v", source.Hovered, baseBackground, source.Style.Background)
	}
	app.HoverOut()
	source = app.Find("id:source-card-0")
	if source.Hovered || source.Style.Background != baseBackground {
		t.Fatalf("leaving source row must restore rest state: hovered=%v background=%v want=%v", source.Hovered, source.Style.Background, baseBackground)
	}
	app.Press("id:source-manage-0")
	waitExists(t, app, "id:source-associated-dialog")
	if app.Exists("id:source-edit-dialog") {
		t.Fatal("source action button must not trigger the edit dialog")
	}
}
