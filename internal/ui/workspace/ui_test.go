package workspace

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

// testClockBase 是 nsgotest 默认 ManualClock 的起点（2026-01-01 UTC）；涉及
// 全局拉取 12 小时判断的夹具都相对它计算，不依赖真实墙钟。
var testClockBase = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func emptyState() *domain.WorkspaceState {
	return &domain.WorkspaceState{
		Document: &domain.WorkspaceConfigDocument{
			ConfigPath: "/tmp/config.yaml", Exists: true,
			Config: &domain.WorkspaceConfigView{
				SkillPaths: []domain.SkillPathView{}, McpPaths: []domain.McpPathView{},
				SkillSources: []domain.SkillSourceConfigView{}, Mcps: []domain.McpConfigView{},
			},
			Validation: domain.ValidationReport{Valid: true, Problems: []domain.ConfigProblem{}, Warnings: []string{}},
		},
		Inspection: &domain.WorkspaceInspection{ConfigPath: "/tmp/config.yaml", SkillPaths: []domain.SkillPathInspection{}, Mcps: []domain.McpInspection{}, Warnings: []string{}},
	}
}

func workspaceTestRoot(notifier *shared.Notifier, content core.Node) core.Node {
	return core.View{Style: ui.FillRest, Children: []core.Node{content, notifier.Node()}}
}

func startSkillsView(t *testing.T, api API) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		notifier := shared.NewNotifier(cx)
		return workspaceTestRoot(notifier, NewSkillsViewWithAPI(cx, api, notifier))
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
}

func startMcpView(t *testing.T, api API) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		notifier := shared.NewNotifier(cx)
		return workspaceTestRoot(notifier, NewMcpViewWithAPI(cx, api, notifier))
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
}

// startWorkspaceModes mirrors the app-level mode switch between the Skills
// and MCP top-level pages (plus an unrelated page for WS-08).
func startWorkspaceModes(t *testing.T, api API, initial string) (*nsgotest.App, func(string)) {
	t.Helper()
	var mode *core.Signal[string]
	root := func(cx *core.Scope) core.Node {
		notifier := shared.NewNotifier(cx)
		return core.Func(func(cx *core.Scope) core.Node {
			mode = core.NewSignal(cx, initial)
			return workspaceTestRoot(notifier, core.Dynamic(func(cx *core.Scope) core.Node {
				switch mode.Get() {
				case "mcp":
					return NewMcpViewWithAPI(cx, api, notifier)
				case "other":
					return core.View{
						TestID: "other-page",
						Style:  ui.FillRest,
						Children: []core.Node{
							core.Text{Content: "other"},
						},
					}
				default:
					return NewSkillsViewWithAPI(cx, api, notifier)
				}
			}))
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	switchTo := func(target string) {
		app.Post(func() {
			if mode != nil {
				mode.Set(target)
			}
		})
		app.Settle()
	}
	return app, switchTo
}

func waitExists(t *testing.T, app *nsgotest.App, selector string) {
	t.Helper()
	app.WaitUntil(3*time.Second, func() bool { return app.Exists(selector) })
}

func waitGone(t *testing.T, app *nsgotest.App, selector string) {
	t.Helper()
	app.WaitUntil(3*time.Second, func() bool { return !app.Exists(selector) })
}

func openSkillSources(t *testing.T, app *nsgotest.App) {
	t.Helper()
	waitExists(t, app, "id:skills-open-sources")
	app.Press("id:skills-open-sources")
	waitExists(t, app, "id:skills-source-tabs")
}

// openGitSourcesTab 确保进入技能来源子页并切到 Git 来源分类。
func openGitSourcesTab(t *testing.T, app *nsgotest.App) {
	t.Helper()
	if !app.Exists("id:skills-sources-page") {
		openSkillSources(t, app)
	}
	waitExists(t, app, "id:skills-source-tab-git")
	app.Press("id:skills-source-tab-git")
	waitExists(t, app, "id:skills-sources-table-header")
}

// openLocalSourcesTab 确保进入技能来源子页并切到本地来源分类。
func openLocalSourcesTab(t *testing.T, app *nsgotest.App) {
	t.Helper()
	if !app.Exists("id:skills-sources-page") {
		openSkillSources(t, app)
	}
	waitExists(t, app, "id:skills-source-tab-local")
	app.Press("id:skills-source-tab-local")
	waitExists(t, app, "id:skills-local-sources-table-header")
}

func backToSkillsHome(t *testing.T, app *nsgotest.App) {
	t.Helper()
	waitExists(t, app, "id:skills-sources-back")
	app.Press("id:skills-sources-back")
	waitExists(t, app, "id:skills-paths-table-header")
}

func openMcpServers(t *testing.T, app *nsgotest.App) {
	t.Helper()
	waitExists(t, app, "id:mcp-open-servers")
	app.Press("id:mcp-open-servers")
	waitExists(t, app, "id:mcp-servers-table-header")
}

func backToMcpHome(t *testing.T, app *nsgotest.App) {
	t.Helper()
	waitExists(t, app, "id:mcp-servers-back")
	app.Press("id:mcp-servers-back")
	waitExists(t, app, "id:mcp-paths-table-header")
}

func TestWS01WorkspaceSkillsAndMcpToplevelBootstrap(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/tmp/a", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, Label: "本地来源"},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "codex", Name: "codex", Dir: "/tmp/skills"}}
	state.Document.Config.Mcps = []domain.McpConfigView{{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{"-y", "server"}, Env: map[string]string{}, Headers: map[string]string{}}}
	state.Document.Config.McpPaths = []domain.McpPathView{{ID: "claude", Name: "claude", ConfigPath: "/tmp/claude.json", ConfigPrefix: "mcpServers", PrefixRequired: true}}
	state.Inspection.Mcps = []domain.McpInspection{{Name: "alpha", Paths: []domain.McpPathStateInspection{{PathID: "claude", State: domain.PathStatePresent, Detail: "已存在"}}}}
	api := newFakeAPI(state)
	app, switchTo := startWorkspaceModes(t, api, "skills")

	waitExists(t, app, "id:skills-paths-table-header")
	if app.Exists("id:workspace-page") || app.Exists("id:workspace-tabs") {
		t.Fatal("config shell page and tabs must be removed")
	}
	if !app.Exists("id:skills-page") || !app.Exists("id:skills-panel") {
		t.Fatal("skills top-level page shell missing")
	}
	if api.count("GetWorkspaceState") != 1 {
		t.Fatalf("initial Skills GetWorkspaceState calls = %d, want 1", api.count("GetWorkspaceState"))
	}
	if !app.Exists("text:codex") {
		t.Fatal("skill path should render on the Skills home page")
	}
	if app.Exists("text:本地来源") {
		t.Fatal("skill sources belong to the sources subpage, not the home page")
	}
	if app.Exists("text:alpha") {
		t.Fatal("mcp content must not show on skills page")
	}
	openLocalSourcesTab(t, app)
	waitExists(t, app, "text:本地来源")
	if api.count("GetWorkspaceState") != 1 {
		t.Fatalf("entering sources subpage must not refetch state, calls = %d", api.count("GetWorkspaceState"))
	}
	switchTo("mcp")
	waitExists(t, app, "id:mcp-page")
	waitExists(t, app, "id:mcp-paths-table-header")
	if app.Exists("id:skills-page") || app.Exists("text:本地来源") {
		t.Fatal("skills content must not show on mcp page")
	}
	if app.Exists("id:mcp-servers-table") || app.Exists("id:mcp-card-0") {
		t.Fatal("mcp server management table belongs to the MCP servers subpage, not the home page")
	}
	if api.count("GetWorkspaceState") != 2 {
		t.Fatalf("entering MCP page should load its own state, calls = %d", api.count("GetWorkspaceState"))
	}
	if !app.Exists("id:mcp-panel") || !app.Exists("id:mcp-refresh") || !app.Exists("id:mcp-panel-actions") {
		t.Fatal("MCP top-level page header/action area missing")
	}
	openMcpServers(t, app)
	waitExists(t, app, "text:alpha")
	switchTo("skills")
	waitExists(t, app, "id:skills-page")
	waitExists(t, app, "id:skills-paths-table-header")
	if app.Exists("id:mcp-page") {
		t.Fatal("mcp page must unmount when returning to skills")
	}
	if app.Exists("id:skills-sources-table-header") {
		t.Fatal("re-entering Skills must land on the home page")
	}
	if api.count("GetWorkspaceState") != 3 {
		t.Fatalf("re-entering Skills should reload its own state, calls = %d", api.count("GetWorkspaceState"))
	}
}

func TestWS02WorkspaceToplevelPagesIsolated(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/tmp/a", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, Label: "skills-only-source"},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "codex", Name: "codex", Dir: "/tmp/skills"}}
	state.Document.Config.Mcps = []domain.McpConfigView{{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}}}
	state.Document.Config.McpPaths = []domain.McpPathView{{ID: "claude", Name: "claude", ConfigPath: "/tmp/claude.json", ConfigPrefix: "mcpServers", PrefixRequired: true}}
	api := newFakeAPI(state)
	app, switchTo := startWorkspaceModes(t, api, "skills")
	waitExists(t, app, "id:skills-page")
	openLocalSourcesTab(t, app)
	waitExists(t, app, "text:skills-only-source")
	app.Type("id:skills-source-search", "zzz")
	app.Advance(250 * time.Millisecond)
	waitExists(t, app, "text:当前没有匹配的本地来源。")

	switchTo("mcp")
	waitExists(t, app, "id:mcp-page")
	openMcpServers(t, app)
	waitExists(t, app, "text:alpha")
	if app.Exists("id:skills-page") || app.Exists("id:skills-source-search") {
		t.Fatal("skills page local state must not survive into MCP page")
	}
	app.Press("id:mcp-create-open")
	waitExists(t, app, "id:mcp-create-dialog")
	switchTo("skills")
	waitExists(t, app, "id:skills-page")
	if app.Exists("id:mcp-page") || app.Exists("id:mcp-create-dialog") {
		t.Fatal("MCP dialog must be disposed on top-level page switch")
	}
	openLocalSourcesTab(t, app)
	waitExists(t, app, "text:skills-only-source")
	if api.count("GetWorkspaceState") != 3 {
		t.Fatalf("each top-level page entry loads once, calls = %d, want 3", api.count("GetWorkspaceState"))
	}
}

func TestWS04WorkspaceRefreshResetsPage(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/tmp/a", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, Label: "本地来源"},
	}
	state.Document.Config.Mcps = []domain.McpConfigView{{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}}}
	api := newFakeAPI(state)
	app, switchTo := startWorkspaceModes(t, api, "skills")
	waitExists(t, app, "id:skills-paths-table-header")
	openLocalSourcesTab(t, app)
	waitExists(t, app, "text:本地来源")
	app.Type("id:skills-source-search", "zzz")
	app.Advance(250 * time.Millisecond)
	waitExists(t, app, "text:当前没有匹配的本地来源。")
	app.Press("id:skills-refresh")
	// 刷新重置面板局部状态：搜索清空、分类回到默认 Git 页。
	waitExists(t, app, "id:skills-sources-table-header")
	openLocalSourcesTab(t, app)
	waitExists(t, app, "text:本地来源")
	if api.count("GetWorkspaceState") != 2 {
		t.Fatalf("skills refresh should reload once, calls = %d", api.count("GetWorkspaceState"))
	}
	switchTo("mcp")
	waitExists(t, app, "id:mcp-page")
	openMcpServers(t, app)
	waitExists(t, app, "id:mcp-card-edit-alpha")
	updated := emptyState()
	updated.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
		{Name: "beta", Transport: domain.TransportStdio, Command: new("uvx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	api.setState(updated)
	app.Press("id:mcp-refresh")
	waitExists(t, app, "id:mcp-servers-table-header")
	waitExists(t, app, "id:mcp-card-edit-beta")
	if api.count("GetWorkspaceState") != 4 {
		t.Fatalf("mcp refresh should reload once after MCP entry, calls = %d", api.count("GetWorkspaceState"))
	}
}

// 来源子页 Git/本地分段 Tab：默认 Git、搜索同时过滤并更新计数、分类空态与
// 控件归属（导出/全部拉取/上次拉取只在 Git 分类）。
func TestSKILLS01SourceTabsFilterCountsAndEmptyStates(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "git", ID: "g1", Repo: "https://github.com/acme/skills.git", Ref: new("main"), Label: "https://github.com/acme/skills.git · main", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}},
		{Type: "local", ID: "l1", RootPath: "/tmp/local-skills", Label: "/tmp/local-skills", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}},
	}
	api := newFakeAPI(state)
	app := startSkillsView(t, api)
	openSkillSources(t, app)
	waitExists(t, app, "id:skills-sources-table-header")
	if !app.Exists("text:Git 来源 · 1") || !app.Exists("text:本地来源 · 1") {
		t.Fatal("tab counts should reflect filtered sources")
	}
	if app.Exists("id:skills-local-sources-table") || !app.Exists("id:skills-export-json") || !app.Exists("id:skills-sync-sources") || !app.Exists("id:skills-sources-last-fetched") {
		t.Fatal("Git tab should show Git table and fetch/export controls only")
	}
	app.Type("id:skills-source-search", "zzz")
	app.Advance(250 * time.Millisecond)
	waitExists(t, app, "text:当前没有匹配的 Git 来源。")
	waitExists(t, app, "text:Git 来源 · 0")
	waitExists(t, app, "text:本地来源 · 0")
	app.Press("id:skills-source-tab-local")
	waitExists(t, app, "text:当前没有匹配的本地来源。")
	if !app.Exists("id:skills-local-sources-table-header") {
		t.Fatal("local tab should render local table header")
	}
	if app.Exists("id:skills-export-json") || app.Exists("id:skills-sync-sources") || app.Exists("id:skills-sources-last-fetched") {
		t.Fatal("local tab must not render Git fetch/export controls")
	}
	app.Press("id:skills-source-tab-git")
	waitExists(t, app, "text:当前没有匹配的 Git 来源。")
	app.Clear("id:skills-source-search")
	app.Advance(250 * time.Millisecond)
	waitExists(t, app, "text:Git 来源 · 1")
	waitExists(t, app, "text:本地来源 · 1")
	waitExists(t, app, "id:skills-export-json")
}

func TestWS03WorkspaceLoadFailureRetry(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onGetWorkspaceState = func(call int) (*domain.WorkspaceState, error) {
		if call == 1 {
			return nil, errString("读取配置失败：磁盘不可读")
		}
		return emptyState(), nil
	}
	app := startSkillsView(t, api)
	waitExists(t, app, "text:读取配置失败：磁盘不可读")
	app.Press("id:workspace-load-error-retry")
	app.WaitUntil(3*time.Second, func() bool { return api.count("GetWorkspaceState") >= 2 })
	t.Logf("after retry press calls=%d", api.count("GetWorkspaceState"))
	app.Settle()
	if api.count("GetWorkspaceState") != 2 {
		t.Fatalf("calls = %d", api.count("GetWorkspaceState"))
	}
	app.WaitUntil(3*time.Second, func() bool { return !app.Exists("text:读取配置失败：磁盘不可读") })
}

type errString string

func (e errString) Error() string { return string(e) }

func TestSKILLS04SkillPathCreateEditValidationAndDelete(t *testing.T) {
	state := emptyState()
	api := newFakeAPI(state)
	presetCalls := 0
	api.onGetSkillPathPresets = func() ([]domain.SkillPathPreset, error) {
		presetCalls++
		if presetCalls == 1 {
			return nil, errString("读取预设失败。")
		}
		return []domain.SkillPathPreset{{AgentKey: "codex", Name: "Codex", Dir: "/home/.codex/skills"}}, nil
	}
	api.onSelectSkillPathDirectory = func(current *string) (*domain.WorkspaceSelection, error) {
		return &domain.WorkspaceSelection{WorkspaceDir: "/picked/skills"}, nil
	}
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skills-paths-table-header")
	app.Press("id:skills-add-path")
	waitExists(t, app, "id:skill-path-dialog")
	// 预设加载失败走应用内通知，不再在弹窗内显示错误位。
	waitExists(t, app, "id:skill-path-presets-error >> text:读取预设失败。")
	if app.Exists("id:skill-path-presets-error-retry") {
		t.Fatal("preset load failure must not render an inline retry box")
	}
	app.Press("id:skill-path-cancel")
	waitGone(t, app, "id:skill-path-dialog")
	app.Press("id:skills-add-path")
	waitExists(t, app, "id:skill-path-dialog")
	waitExists(t, app, "id:skill-path-tool-codex")
	app.Press("id:skill-path-tool-codex")
	if got := app.Find("id:skill-path-name").Text; got != "Codex" {
		t.Fatalf("preset name = %q", got)
	}
	if got := app.Find("id:skill-path-dir").Text; got != "/home/.codex/skills" {
		t.Fatalf("preset dir = %q", got)
	}
	// Clear fields and submit empty: both validation errors appear at once.
	app.Clear("id:skill-path-name")
	app.Clear("id:skill-path-dir")
	app.Press("id:skill-path-submit")
	waitExists(t, app, "text:请填写条目名。")
	waitExists(t, app, "text:请填写技能目录，或先选一个预设。")
	if api.count("CreateSkillPath") != 0 {
		t.Fatal("invalid submit must not call API")
	}
	// Typing clears the field error.
	app.Type("id:skill-path-name", "mine")
	waitGone(t, app, "text:请填写条目名。")
	app.Press("id:skill-path-pick-dir")
	app.WaitUntil(3*time.Second, func() bool { return app.Find("id:skill-path-dir").Text == "/picked/skills" })
	if api.count("SelectSkillPathDirectory") != 1 {
		t.Fatal("picker should be called once")
	}
	waitGone(t, app, "text:请填写技能目录，或先选一个预设。")
	app.Press("id:skill-path-submit")
	waitGone(t, app, "id:skill-path-dialog")
	if api.count("CreateSkillPath") != 1 {
		t.Fatalf("CreateSkillPath calls = %d", api.count("CreateSkillPath"))
	}
	args := api.args("CreateSkillPath")
	if len(args) != 3 || args[0] != "mine" || args[1] != "/picked/skills" || args[2] != "" {
		t.Fatalf("CreateSkillPath args = %#v", args)
	}
	// After create, reload returned same empty state, so card edit is done via path card with state update.
	updated := emptyState()
	updated.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "mine", Name: "mine", Dir: "/picked/skills"}}
	api.setState(updated)
	app.Press("id:skills-refresh")
	waitExists(t, app, "id:skill-path-card-edit-0")
	app.Press("id:skill-path-card-edit-0")
	waitExists(t, app, "id:skill-path-dialog")
	if got := app.Find("id:skill-path-name").Text; got != "mine" {
		t.Fatalf("edit name = %q", got)
	}
	// Delete from edit opens confirmation and closes edit, then confirm calls DeleteSkillPath.
	app.Press("id:skill-path-delete")
	waitGone(t, app, "id:skill-path-dialog")
	waitExists(t, app, "id:skill-path-delete-dialog")
	waitExists(t, app, "text:删除技能路径: mine")
	if !app.Exists("text:删除只移除这条技能路径") {
		// Description is one text node; check a stable substring through WaitUntil below.
		app.WaitUntil(2*time.Second, func() bool {
			for _, node := range app.Query("text:/删除只移除这条技能路径/") {
				_ = node
				return true
			}
			return false
		})
	}
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:skill-path-delete-dialog")
	if api.count("DeleteSkillPath") != 1 || api.args("DeleteSkillPath")[0] != "mine" {
		t.Fatalf("DeleteSkillPath args = %#v", api.args("DeleteSkillPath"))
	}
}

func TestSKILLS07ImportDialogModesAndDebounce(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onDiscoverGitSkills = func(repo string, ref *string, refresh bool) (*domain.SkillDiscoveryResultView, error) {
		return &domain.SkillDiscoveryResultView{
			DiscoveryID: "disc-1", Repo: repo, Ref: ref,
			IncludeNamePatterns: []string{}, IncludePathPatterns: []string{},
			Skills:         []domain.DiscoveredSkill{{Name: "alpha", RelativePath: "alpha"}, {Name: "beta", RelativePath: "nested/beta", Description: new("Beta skill")}},
			ExcludedSkills: []domain.DiscoveredSkill{{Name: "gamma", RelativePath: "gamma"}},
		}, nil
	}
	api.onFilterDiscoveredSkills = func(id string, name, path []string) (*domain.SkillDiscoveryResultView, error) {
		return &domain.SkillDiscoveryResultView{
			DiscoveryID: id, Repo: "https://example.com/acme/skills.git",
			IncludeNamePatterns: name, IncludePathPatterns: path,
			Skills:         []domain.DiscoveredSkill{{Name: "alpha", RelativePath: "alpha"}},
			ExcludedSkills: []domain.DiscoveredSkill{{Name: "beta", RelativePath: "nested/beta"}, {Name: "gamma", RelativePath: "gamma"}},
		}, nil
	}
	api.onSelectLocalSkillSourceDirectory = func(current *string) (*domain.WorkspaceSelection, error) {
		return &domain.WorkspaceSelection{WorkspaceDir: "/local/skills"}, nil
	}
	api.onDiscoverLocalSkills = func(path string) (*domain.SkillDiscoveryResultView, error) {
		return &domain.SkillDiscoveryResultView{DiscoveryID: "local-1", Repo: path, IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, Skills: []domain.DiscoveredSkill{{Name: "local-skill", RelativePath: "local-skill"}}, ExcludedSkills: []domain.DiscoveredSkill{}}, nil
	}
	api.onSelectSkillBatchImportFile = func() (*domain.SkillBatchImportFile, error) {
		return &domain.SkillBatchImportFile{Path: "/tmp/sources.json", Content: `[{"repo":"https://example.com/a.git","ref":"main"}]`}, nil
	}
	api.onImportBatchGitSkills = func(input domain.BatchGitSkillImportInput) (*domain.BatchGitSkillImportResult, error) {
		return &domain.BatchGitSkillImportResult{
			ImportedCount: 2, SucceededCount: 1, FailedCount: 1,
			Items: []domain.BatchGitSkillImportItemResult{
				{Repo: "https://example.com/a.git", Ref: new("main"), ImportedCount: 2, SkillNames: []string{"alpha", "beta"}},
				{Repo: "https://example.com/b.git", Ref: nil, Error: new("仓库不可读")},
			},
		}, nil
	}
	app := startSkillsView(t, api)
	openSkillSources(t, app)

	app.Press("id:skills-add-source")
	waitExists(t, app, "id:skill-import-dialog")
	if !app.Find("id:skill-import-kind-git").Props.Pressed || app.Find("id:skill-import-kind-local").Props.Pressed {
		t.Fatal("import source kind should start on git")
	}
	if app.Find("id:skill-import-kind-git").Style.Background == app.Find("id:skill-import-kind-local").Style.Background {
		t.Fatal("import source kind choices need distinct selected styling")
	}
	app.Press("id:skill-import-scan")
	waitExists(t, app, "text:缺少 git 仓库地址。")
	app.Type("id:skill-import-repo", "https://example.com/acme/skills.git")
	app.Press("id:skill-import-scan")
	waitExists(t, app, "text:将导入 2 个 skills · 排除 1 项")
	if args := api.args("DiscoverGitSkills"); len(args) != 3 || args[2] != true {
		t.Fatalf("新增来源扫描应带 refresh=true：%#v", args)
	}
	if app.Exists("id:discovery-included-list") == false || app.Exists("id:discovery-excluded-list") == false {
		t.Fatal("discovery preview columns missing")
	}
	app.Type("id:skill-import-name-patterns", "alpha*")
	app.Advance(300 * time.Millisecond)
	waitExists(t, app, "text:将导入 1 个 skills · 匹配 1 项 · 排除 2 项")
	if api.count("FilterDiscoveredSkills") != 1 {
		t.Fatalf("Filter calls = %d", api.count("FilterDiscoveredSkills"))
	}
	app.Press("id:skill-import-submit")
	waitGone(t, app, "id:skill-import-dialog")
	if api.count("ImportDiscoveredSkills") != 1 {
		t.Fatalf("ImportDiscoveredSkills calls = %d", api.count("ImportDiscoveredSkills"))
	}
	args := api.args("ImportDiscoveredSkills")
	if len(args) != 4 || args[0] != "disc-1" {
		t.Fatalf("import args = %#v", args)
	}

	// Batch git mode: pick file fills content, submit closes dialog and failures go to notification.
	app.Press("id:skills-add-source")
	waitExists(t, app, "id:skill-import-dialog")
	app.Press("id:skill-import-kind-batch")
	waitExists(t, app, "id:skill-import-batch-json")
	app.Press("id:skill-import-batch-pick")
	waitExists(t, app, "text:sources.json")
	app.Press("id:skill-import-submit")
	waitGone(t, app, "id:skill-import-dialog")
	waitExists(t, app, "id:skill-import-error")
	if !app.Exists("id:skill-import-error >> text:https://example.com/b.git：仓库不可读") {
		t.Fatal("batch import failure notification missing")
	}
	if app.Exists("id:batch-import-results") {
		t.Fatal("batch import result list must be removed")
	}
	app.Press("id:skill-import-error-close")
	waitGone(t, app, "id:skill-import-error")
	// Reopen preserves last source kind (batch-git) and reset other state.
	app.Press("id:skills-add-source")
	waitExists(t, app, "id:skill-import-dialog")
	if app.Exists("id:skill-import-batch-json") == false {
		t.Fatal("last source kind should be preserved")
	}
	app.Press("id:skill-import-kind-local")
	waitExists(t, app, "id:skill-import-local-pick")
	app.Press("id:skill-import-kind-git")
	waitExists(t, app, "id:skill-import-repo")
	if got := app.Find("id:skill-import-ref").Text; got != "main" {
		t.Fatalf("ref after switching to git = %q", got)
	}
	app.Press("id:skill-import-kind-local")
	app.Press("id:skill-import-local-pick")
	waitExists(t, app, "text:将导入 1 个 skills")
	app.Press("id:skill-import-submit")
	waitGone(t, app, "id:skill-import-dialog")
	if api.count("ImportDiscoveredSkills") != 2 {
		t.Fatalf("local import should call import again: %d", api.count("ImportDiscoveredSkills"))
	}
}

func TestSKILLS09SourceEditDeleteAndExport(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{
			Type: "git", ID: "git-1", Repo: "https://github.com/acme/skills.git", Ref: new("dev"),
			Description: new("官方技能库"), Label: "https://github.com/acme/skills.git · dev",
			IncludeNamePatterns: []string{"alpha*"}, IncludePathPatterns: []string{"docs/*"},
			LastFetchedAt: int64Ptr(1700000000000), AssociatedPathCount: new(1),
		},
		{Type: "local", ID: "local-1", RootPath: "/local/skills", Label: "/local/skills", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: new(0)},
		{Type: "git", ID: "git-2", Repo: "https://github.com/acme/other.git", Ref: nil, Label: "https://github.com/acme/other.git · main", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}},
	}
	api := newFakeAPI(state)
	api.onDiscoverGitSkills = func(repo string, ref *string, refresh bool) (*domain.SkillDiscoveryResultView, error) {
		return &domain.SkillDiscoveryResultView{DiscoveryID: "d-edit", Repo: repo, Ref: ref, IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, Skills: []domain.DiscoveredSkill{{Name: "alpha", RelativePath: "alpha"}}, ExcludedSkills: []domain.DiscoveredSkill{}}, nil
	}
	api.onFilterDiscoveredSkills = func(id string, name, path []string) (*domain.SkillDiscoveryResultView, error) {
		return &domain.SkillDiscoveryResultView{DiscoveryID: id, Repo: "https://github.com/acme/skills.git", IncludeNamePatterns: name, IncludePathPatterns: path, Skills: []domain.DiscoveredSkill{{Name: "alpha", RelativePath: "alpha"}}, ExcludedSkills: []domain.DiscoveredSkill{}}, nil
	}
	deleteCalls := 0
	api.onDeleteSkillSource = func(id string) (*domain.WorkspaceState, error) {
		deleteCalls++
		if deleteCalls == 1 {
			return nil, errString("磁盘写失败")
		}
		return state, nil
	}
	app := startSkillsView(t, api)
	openGitSourcesTab(t, app)
	waitExists(t, app, "id:source-card-0")
	if !app.Exists("text:官方技能库") || !app.Exists("text:分支：dev") {
		t.Fatal("source row title/meta missing")
	}
	branchLine := app.Find("id:source-sync-0 >> text:分支：dev")
	fetchedLine := app.Find("id:source-sync-0 >> text:/上次拉取：/")
	if branchLine == nil || fetchedLine == nil {
		t.Fatal("git source sync cell must show branch and last-fetch lines")
	}
	branchFrame := branchLine.WindowFrame()
	fetchedFrame := fetchedLine.WindowFrame()
	if branchLine.MaxLines != 1 || fetchedLine.MaxLines != 1 {
		t.Fatalf("sync lines must each stay single-line: branch=%d fetched=%d", branchLine.MaxLines, fetchedLine.MaxLines)
	}
	if fetchedFrame.Origin.Y < branchFrame.Origin.Y+branchFrame.Size.Height-0.5 {
		t.Fatalf("last-fetch line must sit below the branch line: branch=%+v fetched=%+v", branchFrame, fetchedFrame)
	}
	if !app.Exists("id:source-cell-0 >> text:https://github.com/acme/skills.git") {
		t.Fatal("source row subtitle should show repo without duplicated branch suffix")
	}
	if app.Exists("id:source-cell-0 >> text:https://github.com/acme/skills.git · dev") || app.Exists("id:source-cell-0 >> text:/ · /") {
		t.Fatal("source row must not duplicate branch inside the repo label")
	}
	if !app.Exists("id:source-cell-1 >> text:https://github.com/acme/other.git") || app.Exists("id:source-cell-2 >> text:/ · /") {
		t.Fatal("git source without description should also omit the branch suffix from its title")
	}
	waitExists(t, app, "text:匹配全部")
	if !app.Exists("id:source-manage-0") {
		t.Fatal("manage links card missing")
	}
	// Export scope is visible git sources after search.
	app.Press("id:skills-export-json")
	waitExists(t, app, "id:source-export-dialog")
	jsonText := app.Find("id:source-export-json").Text
	if !containsAll(jsonText, `"repo": "https://github.com/acme/skills.git"`, `"ref": "dev"`, `"description": "官方技能库"`, `"include_name_patterns"`) {
		t.Fatalf("export json = %s", jsonText)
	}
	if containsAll(jsonText, "/local/skills") {
		t.Fatalf("local source must not be in export: %s", jsonText)
	}
	if !containsAll(jsonText, "other.git") {
		t.Fatalf("other git source should be in export: %s", jsonText)
	}
	app.Press("id:source-export-copy")
	waitExists(t, app, "text:已复制")
	if app.Clipboard != jsonText || !app.ClipboardSensitive {
		t.Fatalf("clipboard=%q sensitive=%v", app.Clipboard, app.ClipboardSensitive)
	}
	app.Advance(1500 * time.Millisecond)
	waitExists(t, app, "id:source-export-copy >> text:复制 JSON")
	app.Press("id:source-export-close")
	waitGone(t, app, "id:source-export-dialog")

	// Search "other" narrows export to git-2.
	app.Type("id:skills-source-search", "other")
	app.Advance(250 * time.Millisecond)
	waitGone(t, app, "text:官方技能库")
	app.Press("id:skills-export-json")
	waitExists(t, app, "id:source-export-dialog")
	filtered := app.Find("id:source-export-json").Text
	if !containsAll(filtered, "other.git", `"ref": "main"`) || containsAll(filtered, "skills.git") {
		t.Fatalf("filtered export = %s", filtered)
	}
	app.Press("id:source-export-close")
	waitGone(t, app, "id:source-export-dialog")
	app.Clear("id:skills-source-search")
	app.Advance(250 * time.Millisecond)
	waitExists(t, app, "text:官方技能库")

	// 本地来源分类：AssociatedPathCount 0 disables manage。
	app.Press("id:skills-source-tab-local")
	waitExists(t, app, "id:skills-local-sources-table-header")
	if !app.Exists("id:source-manage-0") || app.Enabled("id:source-manage-0") {
		t.Fatal("manage links should be disabled when count is 0")
	}
	app.Press("id:skills-source-tab-git")
	waitExists(t, app, "id:skills-sources-table-header")
	waitExists(t, app, "text:官方技能库")

	// Open source edit: auto preview runs discover+filter.
	app.Press("id:source-card-edit-0")
	waitExists(t, app, "id:source-edit-dialog")
	waitExists(t, app, "text:将导入 1 个 skills · 匹配 2 项")
	if api.count("DiscoverGitSkills") != 1 || api.count("FilterDiscoveredSkills") != 1 {
		t.Fatalf("auto preview calls discover=%d filter=%d", api.count("DiscoverGitSkills"), api.count("FilterDiscoveredSkills"))
	}
	if args := api.args("DiscoverGitSkills"); len(args) != 3 || args[2] != false {
		t.Fatalf("编辑来源预览应只读缓存（refresh=false）：%#v", args)
	}
	if got := app.Find("id:source-edit-ref").Text; got != "dev" {
		t.Fatalf("source edit ref = %q", got)
	}
	app.Press("id:source-edit-delete")
	waitGone(t, app, "id:source-edit-dialog")
	waitExists(t, app, "id:source-delete-dialog")
	waitExists(t, app, "text:删除来源: https://github.com/acme/skills.git · dev")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("text:/删除后会移除技能路径中指向该来源的软链接/")
	})
	app.Press("id:dialog-confirm")
	waitExists(t, app, "text:磁盘写失败")
	if !app.Exists("id:source-delete-dialog") {
		t.Fatal("delete failure must keep dialog open")
	}
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:source-delete-dialog")
	if api.count("DeleteSkillSource") != 2 || api.args("DeleteSkillSource")[0] != "git-1" {
		t.Fatalf("DeleteSkillSource args = %#v", api.args("DeleteSkillSource"))
	}
}

func containsAll(text string, parts ...string) bool {
	for _, part := range parts {
		if !containsString(text, part) {
			return false
		}
	}
	return true
}

func containsString(text, part string) bool {
	for i := 0; i+len(part) <= len(text); i++ {
		if text[i:i+len(part)] == part {
			return true
		}
	}
	return false
}

func TestSKILLS11SkillPathManageApplyConflictAndRemoval(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/sources/s1", Label: "来源一", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "codex", Name: "codex", Dir: "/codex/skills"}}
	state.Inspection.SkillPaths = []domain.SkillPathInspection{{ID: "codex", Name: "codex", DirExists: true, DirState: domain.SkillPathDirReady, DirStateDetail: "目录存在。"}}
	state.SkillPathOverviews = []domain.SkillPathOverview{{ID: "codex", Name: "codex", Dir: "/codex/skills", InstalledCount: 1, PendingCleanupCount: 1, ExternalCount: 2}}
	api := newFakeAPI(state)
	contentCalls := 0
	api.onGetPathContent = func(pathName string) (*domain.SkillPathContent, error) {
		contentCalls++
		baseLinks := []domain.SkillLinkAssociation{
			{SkillName: "alpha", DestinationPath: "/codex/skills/alpha", SourcePath: "/sources/s1/alpha", MatchedSourceIDs: []string{"s1"}, State: domain.LinkStateLinked},
			{SkillName: "old", DestinationPath: "/codex/skills/old", SourcePath: "/sources/s1/old", MatchedSourceIDs: []string{"s1"}, State: domain.LinkStateExcluded},
			{SkillName: "gone", DestinationPath: "/codex/skills/gone", SourcePath: "/sources/s1/gone", MatchedSourceIDs: []string{"s1"}, State: domain.LinkStateSourceMissed},
			{SkillName: "extra", DestinationPath: "/codex/skills/extra", SourcePath: "/elsewhere/extra", MatchedSourceIDs: []string{}, State: domain.LinkStateUnmanaged},
		}
		if contentCalls > 1 {
			baseLinks = []domain.SkillLinkAssociation{
				{SkillName: "alpha", DestinationPath: "/codex/skills/alpha", SourcePath: "/sources/s1/alpha", MatchedSourceIDs: []string{"s1"}, State: domain.LinkStateLinked},
				{SkillName: "beta", DestinationPath: "/codex/skills/beta", SourcePath: "/sources/s1/beta", MatchedSourceIDs: []string{"s1"}, State: domain.LinkStateLinked},
			}
		}
		return &domain.SkillPathContent{
			Name: pathName, Dir: "/codex/skills", DirExists: true,
			Links: baseLinks,
			ExternalSkills: []domain.ExternalSkillView{
				{Name: "external-one", Path: "/codex/skills/external-one", Description: new("外部说明")},
			},
		}, nil
	}
	api.onGetSyncSkillOptions = func(sourceID string) (*domain.SyncSkillOptionsResult, error) {
		return &domain.SyncSkillOptionsResult{Skills: []domain.SyncSkillOption{
			{Name: "alpha", RelativePath: "alpha", Matched: true},
			{Name: "beta", RelativePath: "beta", Matched: true, Description: new("Beta desc")},
			{Name: "old", RelativePath: "old", Matched: false},
		}}, nil
	}
	previewCalls := 0
	api.onPreviewSkillPathChanges = func(input domain.SkillPathChangeInput) (*domain.SkillPathChangePreview, error) {
		previewCalls++
		return &domain.SkillPathChangePreview{Sources: []domain.SkillPathChangeSource{
			{SourceID: "s1", Conflicts: []domain.SourceSyncConflict{{SkillName: "beta", PathID: "codex", ExistingKind: "目录", Detail: "落点已有同名目录"}}},
		}}, nil
	}
	api.onApplySkillPathChanges = func(input domain.SkillPathChangeInput, overwrite []string) ([]domain.SkillDistributionReceipt, error) {
		return []domain.SkillDistributionReceipt{{
			PathID: "codex", SourceID: "s1", Status: domain.SkillDistributionApplied,
			Removed: []domain.SkillSyncItem{{SkillName: "gone"}},
			Applied: []domain.SkillSyncItem{{SkillName: "beta"}},
		}}, nil
	}
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skill-path-manage-0")
	installed := app.Find("id:skill-path-installed-codex")
	if installed.Props.Label != "已装 1 个技能" || len(installed.Children) != 1 || installed.Children[0].Text != "1" {
		t.Fatalf("installed count must render count-only with accessible label: label=%q children=%d", installed.Props.Label, len(installed.Children))
	}
	external := app.Find("id:skill-path-external-codex")
	pending := app.Find("id:skill-path-pending-codex")
	overflow := app.Find("id:skill-path-external-pending-codex")
	if overflow.Props.Label != "外部/非受管 2 个技能，待清理 1 项" ||
		external.Text != "2" || pending.Text != "1" || app.Find("id:skill-path-overflow-slash-codex").Text != "/" {
		t.Fatalf("merged overflow counts must render external/pending with accessible label: label=%q external=%q pending=%q",
			overflow.Props.Label, external.Text, pending.Text)
	}
	installedFrame := installed.WindowFrame()
	overflowFrame := overflow.WindowFrame()
	if overflowFrame.Origin.Y-installedFrame.Origin.Y < -0.5 || overflowFrame.Origin.Y-installedFrame.Origin.Y > 0.5 {
		t.Fatalf("overflow counts must share the row with installed count: installed=%+v overflow=%+v", installedFrame, overflowFrame)
	}
	if overflowFrame.Origin.X < installedFrame.Origin.X+installedFrame.Size.Width-0.5 {
		t.Fatalf("overflow counts must sit to the right of installed count: installed=%+v overflow=%+v", installedFrame, overflowFrame)
	}
	if app.Exists("text:已装 1 个技能") || app.Exists("text:外部/非受管 2") || app.Exists("text:待清理 1") {
		t.Fatal("path table summary missing or count labels leaked")
	}
	app.Press("id:skill-path-manage-0")
	waitExists(t, app, "id:skill-manage-dialog")
	waitExists(t, app, "text:管理技能: codex")
	waitExists(t, app, "id:skill-manage-section-header-s1")
	waitExists(t, app, "text:已关联 3 项")
	// Expand -> auto load skills.
	app.Press("id:skill-manage-section-header-s1")
	waitExists(t, app, "text:全选当前已匹配技能")
	// 展开区内容与区块标题文字左缘对齐，而不是贴在卡片左缘。
	assertAlignedX(t, "skill manage section body",
		app.Find("id:skill-manage-select-matched-s1"),
		app.Find("id:skill-manage-section-title-s1"))
	if api.count("GetSyncSkillOptions") != 1 {
		t.Fatalf("GetSyncSkillOptions calls = %d", api.count("GetSyncSkillOptions"))
	}
	waitExists(t, app, "id:skill-manage-unmanaged-section")
	waitExists(t, app, "id:skill-manage-external-section")
	// Search auto filters; matched beta row visible.
	app.Type("id:skill-manage-search", "beta")
	waitExists(t, app, "text:Beta desc")
	app.Clear("id:skill-manage-search")
	waitExists(t, app, "id:skill-manage-skill-s1-alpha")
	// Toggle beta checked (alpha is checked by default).
	app.Press("id:skill-manage-skill-s1-beta")
	waitExists(t, app, "text:1 个来源有未应用改动")
	if !app.Enabled("id:skill-manage-apply") {
		t.Fatal("apply should be enabled with dirty section")
	}
	app.Press("id:skill-manage-apply")
	waitExists(t, app, "id:skill-manage-conflict-dialog")
	waitExists(t, app, "text:覆盖已有内容")
	waitExists(t, app, "text:落点已有同名目录")
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:skill-manage-conflict-dialog")
	waitExists(t, app, "text:已关联 2 项")
	if api.count("PreviewSkillPathChanges") != 1 || api.count("ApplySkillPathChanges") != 1 {
		t.Fatalf("preview=%d apply=%d", api.count("PreviewSkillPathChanges"), api.count("ApplySkillPathChanges"))
	}
	applyArgs := api.args("ApplySkillPathChanges")
	if len(applyArgs) != 2 {
		t.Fatalf("apply args = %#v", applyArgs)
	}
	overwrite, ok := applyArgs[1].([]string)
	if !ok || len(overwrite) != 1 || overwrite[0] != "s1" {
		t.Fatalf("overwrite ids = %#v", applyArgs[1])
	}
	input, ok := applyArgs[0].(domain.SkillPathChangeInput)
	if !ok || len(input.Sources) != 1 || len(input.Sources[0].RelativePaths) != 2 {
		t.Fatalf("apply input = %#v", applyArgs[0])
	}
	// Dialog stays open after successful apply.
	if !app.Exists("id:skill-manage-dialog") {
		t.Fatal("manage dialog should stay open after apply")
	}
	// Close and reopen to test external double-confirm removal.
	app.Press("id:skill-manage-close")
	waitGone(t, app, "id:skill-manage-dialog")
	app.Press("id:skill-path-manage-0")
	waitExists(t, app, "id:skill-manage-external-section")
	app.Press("id:skill-manage-external-remove-external-one")
	waitExists(t, app, "text:删除外部技能 external-one")
	app.Press("id:dialog-confirm")
	waitExists(t, app, "text:再次确认删除外部技能 external-one")
	waitExists(t, app, "text:确认删除目录")
	if api.count("RemoveSkillPathEntry") != 0 {
		t.Fatal("first external confirmation must not call domain entry")
	}
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:skill-manage-remove-dialog")
	if api.count("RemoveSkillPathEntry") != 1 {
		t.Fatalf("RemoveSkillPathEntry calls = %d", api.count("RemoveSkillPathEntry"))
	}
	args := api.args("RemoveSkillPathEntry")
	if len(args) != 3 || args[0] != "codex" || args[1] != "external-one" || args[2] != domain.SkillPathEntryExternalSkill {
		t.Fatalf("remove args = %#v", args)
	}
}

func TestWS06WS07ConfigProblemsPlacementAndDeleteBranches(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "dup", RootPath: "/sources/dup", Label: "重复来源", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}},
	}
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "dup", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	state.Document.Validation = domain.ValidationReport{Valid: false, Problems: []domain.ConfigProblem{
		{Kind: "", ID: "", Message: "YAML 解析失败"},
		{Kind: domain.ConfigEntrySkillSource, ID: "dup", Message: "skill source id 重复：dup"},
		{Kind: domain.ConfigEntrySkillSource, ID: "weird", Message: "未知 skill source type：weird"},
		{Kind: domain.ConfigEntrySkillSource, ID: "", Message: "发现空的 skill source id。"},
		{Kind: domain.ConfigEntrySkillPath, ID: "broken", Message: "技能路径 broken 解析不了"},
		{Kind: domain.ConfigEntryMcp, ID: "dup", Message: "mcp name 重复：dup"},
		{Kind: domain.ConfigEntryMcpPath, ID: "bad", Message: "MCP 路径 bad config_path 不能为空。"},
	}, Warnings: []string{}}
	api := newFakeAPI(state)
	app, switchTo := startWorkspaceModes(t, api, "skills")
	waitExists(t, app, "id:skills-paths-table-header")
	if !app.Exists("text:YAML 解析失败") {
		t.Fatal("document problem missing")
	}
	if !app.Exists("text:技能路径 broken 解析不了") {
		t.Fatal("skill path problem missing on home page")
	}
	if app.Exists("text:skill source id 重复：dup") {
		t.Fatal("source problem must not render on the home page")
	}
	// 解析不了的来源按不存在处理：来源表不显示、不提供删除入口。
	openSkillSources(t, app)
	if app.Exists("text:skill source id 重复：dup") || app.Exists("text:未知 skill source type：weird") {
		t.Fatal("unresolvable sources must be treated as nonexistent")
	}
	if app.Exists("label:删除问题条目：dup") || app.Exists("label:删除问题条目：weird") {
		t.Fatal("source problem delete entries must not render")
	}
	// MCP path problem delete: fixed copy, no cleanup preview.
	switchTo("mcp")
	waitExists(t, app, "id:mcp-page")
	waitExists(t, app, "text:MCP 路径 bad config_path 不能为空。")
	app.Press("label:删除问题条目：bad")
	waitExists(t, app, "id:mcp-path-delete-dialog")
	waitExists(t, app, "text:删除 MCP 路径: bad")
	waitExists(t, app, "text:/删除只移除这条 MCP 路径登记，不会删除任何工具配置文件里的 MCP 条目/")
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:mcp-path-delete-dialog")
	args := api.args("DeleteMcpPath")
	if len(args) != 1 || args[0] != "bad" {
		t.Fatalf("DeleteMcpPath args = %#v", args)
	}
	// MCP duplicate problem delete shows duplicate prefix and calls DeleteWorkspaceMCP.
	openMcpServers(t, app)
	waitExists(t, app, "text:mcp name 重复：dup")
	app.Press("label:删除问题条目：dup")
	waitExists(t, app, "id:mcp-delete-dialog")
	waitExists(t, app, "text:删除 MCP 服务: dup")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("text:/这个名字下的登记不止一条，删除时全部移除。删除后会一并移除各 MCP 路径配置文件里该 MCP 服务的条目。/")
	})
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:mcp-delete-dialog")
	if api.count("DeleteWorkspaceMCP") != 1 || api.args("DeleteWorkspaceMCP")[0] != "dup" {
		t.Fatalf("DeleteWorkspaceMCP args = %#v", api.args("DeleteWorkspaceMCP"))
	}
	// Skill path problem delete confirmation exact description.
	switchTo("skills")
	waitExists(t, app, "id:skills-page")
	waitExists(t, app, "text:技能路径 broken 解析不了")
	app.Press("label:删除问题条目：broken")
	waitExists(t, app, "id:skill-path-delete-dialog")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("text:/删除只移除这条技能路径，不会移除任何 skills：已写入的目录链接与目录里的内容都原样保留。想清掉某条链接，先在「管理技能」里单独移除。/")
	})
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:skill-path-delete-dialog")
	if api.count("DeleteSkillPath") != 1 || api.args("DeleteSkillPath")[0] != "broken" {
		t.Fatalf("DeleteSkillPath args = %#v", api.args("DeleteSkillPath"))
	}
}

func TestMCP03MCPCreateRenameAndDeleteFlows(t *testing.T) {
	api := newFakeAPI(emptyState())
	app := startMcpView(t, api)
	openMcpServers(t, app)
	app.Press("id:mcp-create-open")
	waitExists(t, app, "id:mcp-create-dialog")
	if !app.Find("id:mcp-transport-stdio").Props.Pressed || app.Find("id:mcp-transport-http").Props.Pressed {
		t.Fatal("transport choice should start on stdio")
	}
	stdioBg := app.Find("id:mcp-transport-stdio").Style.Background
	httpBg := app.Find("id:mcp-transport-http").Style.Background
	if stdioBg == 0 || stdioBg == httpBg {
		t.Fatalf("transport choices need distinct selected styling: stdio=%v http=%v", stdioBg, httpBg)
	}
	app.Press("id:mcp-transport-http")
	waitExists(t, app, "id:mcp-url")
	if !app.Find("id:mcp-transport-http").Props.Pressed || app.Find("id:mcp-transport-stdio").Props.Pressed {
		t.Fatal("transport choice should move to http")
	}
	app.Press("id:mcp-transport-stdio")
	waitExists(t, app, "id:mcp-command")
	app.Press("id:mcp-submit")
	waitExists(t, app, "text:请填写 MCP 名称。")
	waitExists(t, app, "text:stdio 模式需要填写 command。")
	if api.count("CreateWorkspaceMCP") != 0 {
		t.Fatal("invalid create must not call API")
	}
	app.Type("id:mcp-name", "my-server")
	waitGone(t, app, "text:请填写 MCP 名称。")
	app.Type("id:mcp-command", "npx")
	waitGone(t, app, "text:stdio 模式需要填写 command。")
	app.Type("id:mcp-timeout", "2500")
	app.Type("id:mcp-env", "BAD")
	app.Press("id:mcp-submit")
	waitExists(t, app, "text:Env 第「BAD」行缺少 “=”，每行需要写成 KEY=VALUE。")
	if !app.Exists("id:mcp-create-dialog") {
		t.Fatal("invalid env must keep create dialog open")
	}
	app.Clear("id:mcp-env")
	app.Type("id:mcp-env", "KEY=value")
	app.Type("id:mcp-args", "-y\nserver")
	argsHeight := app.Find("id:mcp-args").WindowFrame().Size.Height
	envHeight := app.Find("id:mcp-env").WindowFrame().Size.Height
	if argsHeight > 72.5 || envHeight > 72.5 {
		t.Fatalf("Args/Env must keep fixed height and scroll overflow: args=%.1f env=%.1f", argsHeight, envHeight)
	}
	app.Press("id:mcp-submit")
	waitGone(t, app, "id:mcp-create-dialog")
	if api.count("CreateWorkspaceMCP") != 1 {
		t.Fatalf("CreateWorkspaceMCP calls = %d", api.count("CreateWorkspaceMCP"))
	}
	payload, ok := api.args("CreateWorkspaceMCP")[0].(mcpPayload)
	if !ok || payload.Name != "my-server" || payload.Transport != domain.TransportStdio || payload.Command == nil || *payload.Command != "npx" {
		t.Fatalf("create payload = %#v", payload)
	}
	if payload.Timeout == nil || *payload.Timeout != 2500 || payload.Env["KEY"] != "value" || len(payload.Args) != 2 {
		t.Fatalf("create payload fields = %#v", payload)
	}

	// Edit an installed server: rename confirmation runs once.
	state := emptyState()
	state.Document.Config.Mcps = []domain.McpConfigView{{Name: "alpha", Transport: domain.TransportHTTP, URL: new("https://example.com/mcp"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}}}
	state.Document.Config.McpPaths = []domain.McpPathView{{ID: "p1", Name: "p1", ConfigPath: "/tmp/p1.json", ConfigPrefix: "mcpServers", PrefixRequired: true}, {ID: "p2", Name: "p2", ConfigPath: "/tmp/p2.json", ConfigPrefix: "mcpServers", PrefixRequired: true}}
	state.Inspection.Mcps = []domain.McpInspection{{Name: "alpha", Paths: []domain.McpPathStateInspection{{PathID: "p1", State: domain.PathStatePresent, Detail: "存在"}, {PathID: "p2", State: domain.PathStatePresent, Detail: "存在"}}}}
	api.setState(state)
	app.Press("id:mcp-refresh")
	waitExists(t, app, "id:mcp-card-edit-alpha")
	app.Press("id:mcp-card-edit-alpha")
	waitExists(t, app, "id:mcp-create-dialog")
	waitExists(t, app, "text:编辑 MCP 服务")
	if app.Exists("text:删除 MCP 服务") == false {
		t.Fatal("delete button missing in edit dialog")
	}
	app.Clear("id:mcp-name")
	app.Type("id:mcp-name", "bad name")
	app.Press("id:mcp-submit")
	waitExists(t, app, "text:MCP 名称只能包含字母、数字、- 和 _。")
	app.Clear("id:mcp-name")
	app.Type("id:mcp-name", "beta")
	app.Press("id:mcp-submit")
	waitExists(t, app, "id:mcp-rename-confirm-dialog")
	waitExists(t, app, "text:重命名并同步: alpha → beta")
	waitExists(t, app, "text:该 MCP 服务已安装到 2 条 MCP 路径，重命名后需要同步更新这些路径的配置。")
	waitExists(t, app, "text:同步 2 条路径")
	if api.count("UpdateWorkspaceMCP") != 0 {
		t.Fatal("rename must wait for confirmation")
	}
	app.Press("id:dialog-cancel")
	waitGone(t, app, "id:mcp-rename-confirm-dialog")
	if app.Exists("id:mcp-create-dialog") == false {
		t.Fatal("cancelling rename should keep edit dialog")
	}
	app.Press("id:mcp-submit")
	waitExists(t, app, "id:mcp-rename-confirm-dialog")
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:mcp-rename-confirm-dialog")
	waitGone(t, app, "id:mcp-create-dialog")
	if api.count("UpdateWorkspaceMCP") != 1 {
		t.Fatalf("UpdateWorkspaceMCP calls = %d", api.count("UpdateWorkspaceMCP"))
	}
	updateArgs := api.args("UpdateWorkspaceMCP")
	if updateArgs[0] != "alpha" {
		t.Fatalf("update original = %#v", updateArgs[0])
	}
	// Rename failure keeps confirmation open with fallback error.
	app.Press("id:mcp-card-edit-alpha")
	waitExists(t, app, "id:mcp-create-dialog")
	app.Clear("id:mcp-name")
	app.Type("id:mcp-name", "gamma")
	api.onUpdateWorkspaceMCP = func(original string, payload mcpPayload) (*domain.WorkspaceMcpMutationResult, error) {
		return nil, errString("磁盘忙")
	}
	app.Press("id:mcp-submit")
	waitExists(t, app, "id:mcp-rename-confirm-dialog")
	app.Press("id:dialog-confirm")
	waitExists(t, app, "text:磁盘忙")
	if !app.Exists("id:mcp-rename-confirm-dialog") {
		t.Fatal("rename failure must keep confirmation open")
	}
	app.Press("id:dialog-cancel")
	waitGone(t, app, "id:mcp-rename-confirm-dialog")
	// Unchanged name saves directly without confirmation.
	api.onUpdateWorkspaceMCP = nil
	app.Clear("id:mcp-name")
	app.Type("id:mcp-name", "alpha")
	app.Press("id:mcp-submit")
	waitGone(t, app, "id:mcp-create-dialog")
	if app.Exists("id:mcp-rename-confirm-dialog") {
		t.Fatal("unchanged name must not ask rename confirmation")
	}
	// Delete from edit: edit closes first, duplicate false base description.
	app.Press("id:mcp-card-edit-alpha")
	waitExists(t, app, "id:mcp-create-dialog")
	deleteAttempts := 0
	api.onDeleteWorkspaceMCP = func(name string) (*domain.WorkspaceMcpMutationResult, error) {
		deleteAttempts++
		if deleteAttempts == 1 {
			return nil, errString("删除失败原因")
		}
		return &domain.WorkspaceMcpMutationResult{ServerName: name}, nil
	}
	app.Press("id:mcp-delete-from-edit")
	waitGone(t, app, "id:mcp-create-dialog")
	waitExists(t, app, "id:mcp-delete-dialog")
	waitExists(t, app, "text:删除 MCP 服务: alpha")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("text:/删除后会一并移除各 MCP 路径配置文件里该 MCP 服务的条目。/")
	})
	app.Press("id:dialog-confirm")
	waitExists(t, app, "text:删除失败原因")
	if !app.Exists("id:mcp-delete-dialog") {
		t.Fatal("delete failure must keep confirm open")
	}
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:mcp-delete-dialog")
	if api.count("DeleteWorkspaceMCP") != 2 || api.args("DeleteWorkspaceMCP")[0] != "alpha" {
		t.Fatalf("DeleteWorkspaceMCP args = %#v", api.args("DeleteWorkspaceMCP"))
	}
}

func TestMCP19UnmanagedMcpQuickFill(t *testing.T) {
	state := emptyState()
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	state.Document.Config.McpPaths = []domain.McpPathView{
		{ID: "p1", Name: "p1", ConfigPath: "/tmp/p1.json", ConfigPrefix: "mcpServers", PrefixRequired: true},
		{ID: "p2", Name: "p2", ConfigPath: "/tmp/p2.json", ConfigPrefix: "mcpServers", PrefixRequired: true},
	}
	state.Inspection.McpPaths = []domain.McpPathInspection{
		{PathID: "p1", State: domain.PathStatePresent, Detail: "目标配置读取成功。", Entries: []domain.McpPathEntryInspection{
			{Name: "alpha", Managed: true, Detail: "目标配置里已经存在同名条目。"},
			{Name: "manual-tool", Managed: false, Detail: "该条目不在 Reins 登记里，非受管。", Prefill: &domain.McpEntryPrefill{
				Transport: domain.TransportStdio, Command: new("npx"),
				Args: []string{"-y", "manual-pkg"}, Env: map[string]string{"KEY": "value"}, Headers: map[string]string{}, Timeout: uint64Ptr(1500),
			}},
			{Name: "remote-tool", Managed: false, Detail: "该条目不在 Reins 登记里，非受管。", Prefill: &domain.McpEntryPrefill{
				Transport: domain.TransportHTTP, Args: []string{}, Env: map[string]string{},
				URL: new("https://remote.example/mcp"), Headers: map[string]string{"X-Key": "value"},
			}},
		}},
		{PathID: "p2", State: domain.PathStatePresent, Detail: "目标配置读取成功。", Entries: []domain.McpPathEntryInspection{
			{Name: "manual-tool", Managed: false, Detail: "该条目不在 Reins 登记里，非受管。", Prefill: &domain.McpEntryPrefill{
				Transport: domain.TransportSSE, Args: []string{}, Env: map[string]string{},
				URL: new("https://duplicate.example/sse"), Headers: map[string]string{},
			}},
			{Name: "broken-tool", Managed: false, Detail: "该条目不在 Reins 登记里，非受管。"},
		}},
	}
	api := newFakeAPI(state)
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-paths-table-header")
	openMcpServers(t, app)
	app.Press("id:mcp-create-open")
	waitExists(t, app, "id:mcp-create-dialog")
	waitExists(t, app, "id:mcp-unmanaged-row")
	waitExists(t, app, "text:未受管控：")
	for _, name := range []string{"broken-tool", "manual-tool", "remote-tool"} {
		if !app.Exists("id:mcp-unmanaged-fill-" + name) {
			t.Fatalf("missing unmanaged fill button: %s", name)
		}
	}
	if app.Exists("id:mcp-unmanaged-fill-alpha") {
		t.Fatal("managed entries must not appear in the unmanaged row")
	}
	if got := app.Find("id:mcp-unmanaged-fill-manual-tool").Props.Label; got != "快速填写 MCP：manual-tool" {
		t.Fatalf("unmanaged button label = %q", got)
	}

	// Validation errors clear when quick fill applies a candidate.
	app.Press("id:mcp-submit")
	waitExists(t, app, "text:请填写 MCP 名称。")
	waitExists(t, app, "text:stdio 模式需要填写 command。")
	app.Press("id:mcp-unmanaged-fill-manual-tool")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-name").Text == "manual-tool" })
	waitGone(t, app, "text:请填写 MCP 名称。")
	waitGone(t, app, "text:stdio 模式需要填写 command。")
	if got := app.Find("id:mcp-command").Text; got != "npx" {
		t.Fatalf("command after quick fill = %q", got)
	}
	if got := app.Find("id:mcp-args").Text; got != "-y\nmanual-pkg" {
		t.Fatalf("args after quick fill = %q", got)
	}
	if got := app.Find("id:mcp-env").Text; got != "KEY=value" {
		t.Fatalf("env after quick fill = %q", got)
	}
	if got := app.Find("id:mcp-timeout >> role:spinbutton").Text; got != "1500" {
		t.Fatalf("timeout after quick fill = %q", got)
	}
	if !app.Find("id:mcp-transport-stdio").Props.Pressed {
		t.Fatal("stdio quick fill should select stdio transport")
	}
	if api.count("CreateWorkspaceMCP") != 0 {
		t.Fatal("quick fill must not create the server by itself")
	}

	// Switching candidate replaces every field and switches transport.
	app.Press("id:mcp-unmanaged-fill-remote-tool")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-name").Text == "remote-tool" })
	waitExists(t, app, "id:mcp-url")
	if got := app.Find("id:mcp-url").Text; got != "https://remote.example/mcp" {
		t.Fatalf("url after remote quick fill = %q", got)
	}
	if got := app.Find("id:mcp-headers").Text; got != "X-Key=value" {
		t.Fatalf("headers after remote quick fill = %q", got)
	}
	if got := app.Find("id:mcp-timeout >> role:spinbutton").Text; got != "" {
		t.Fatalf("remote timeouts should clear: %q", got)
	}
	if !app.Find("id:mcp-transport-http").Props.Pressed {
		t.Fatal("remote quick fill should select http transport")
	}
	app.Press("id:mcp-submit")
	waitGone(t, app, "id:mcp-create-dialog")
	if api.count("CreateWorkspaceMCP") != 1 {
		t.Fatalf("CreateWorkspaceMCP calls = %d", api.count("CreateWorkspaceMCP"))
	}
	remotePayload, ok := api.args("CreateWorkspaceMCP")[0].(mcpPayload)
	if !ok || remotePayload.Name != "remote-tool" || remotePayload.Transport != domain.TransportHTTP ||
		remotePayload.URL == nil || *remotePayload.URL != "https://remote.example/mcp" ||
		remotePayload.Headers["X-Key"] != "value" || remotePayload.Command != nil || remotePayload.Timeout != nil {
		t.Fatalf("remote quick fill payload = %+v", remotePayload)
	}

	// Stdio candidate keeps args/env/timeout and submits through the normal path.
	app.Press("id:mcp-create-open")
	waitExists(t, app, "id:mcp-create-dialog")
	app.Press("id:mcp-unmanaged-fill-manual-tool")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-name").Text == "manual-tool" })
	app.Press("id:mcp-submit")
	waitGone(t, app, "id:mcp-create-dialog")
	if api.count("CreateWorkspaceMCP") != 2 {
		t.Fatalf("CreateWorkspaceMCP calls = %d", api.count("CreateWorkspaceMCP"))
	}
	stdioPayload, ok := api.args("CreateWorkspaceMCP")[0].(mcpPayload)
	if !ok || stdioPayload.Name != "manual-tool" || stdioPayload.Transport != domain.TransportStdio ||
		stdioPayload.Command == nil || *stdioPayload.Command != "npx" ||
		len(stdioPayload.Args) != 2 || stdioPayload.Env["KEY"] != "value" ||
		stdioPayload.Timeout == nil || *stdioPayload.Timeout != 1500 || stdioPayload.URL != nil {
		t.Fatalf("stdio quick fill payload = %+v", stdioPayload)
	}

	// Malformed entries still appear; clicking fills only the name.
	app.Press("id:mcp-create-open")
	waitExists(t, app, "id:mcp-create-dialog")
	app.Press("id:mcp-unmanaged-fill-broken-tool")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-name").Text == "broken-tool" })
	if app.Find("id:mcp-command").Text != "" || app.Find("id:mcp-timeout >> role:spinbutton").Text != "" || !app.Find("id:mcp-transport-stdio").Props.Pressed {
		t.Fatal("entry without prefill should reset to an empty stdio form")
	}
	app.Press("id:mcp-create-close")
	waitGone(t, app, "id:mcp-create-dialog")

	// Edit mode must not render the unmanaged quick-fill row.
	app.Press("id:mcp-card-edit-alpha")
	waitExists(t, app, "id:mcp-create-dialog")
	if app.Exists("id:mcp-unmanaged-row") {
		t.Fatal("edit dialog must not show unmanaged quick fill")
	}
	app.Press("id:mcp-create-close")
	waitGone(t, app, "id:mcp-create-dialog")

	// Refreshed state without unmanaged entries hides the row.
	refreshed := emptyState()
	refreshed.Document.Config.Mcps = state.Document.Config.Mcps
	refreshed.Document.Config.McpPaths = state.Document.Config.McpPaths
	api.setState(refreshed)
	app.Press("id:mcp-refresh")
	waitExists(t, app, "id:mcp-servers-table-header")
	app.Press("id:mcp-create-open")
	waitExists(t, app, "id:mcp-create-dialog")
	if app.Exists("id:mcp-unmanaged-row") {
		t.Fatal("empty unmanaged candidates must hide the quick-fill row")
	}
}

func TestSKILLS19SyncDetectedPathButton(t *testing.T) {
	api := newFakeAPI(emptyState())
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skills-paths-table-header")
	waitExists(t, app, "id:skills-sync-detected")
	if got := app.Find("id:skills-sync-detected").Props.Label; got != "同步已存在路径" {
		t.Fatalf("skills sync button label = %q", got)
	}
	if api.count("SyncDetectedSkillPaths") != 0 {
		t.Fatal("loading the Skills page must not auto-sync detected paths")
	}

	api.onSyncDetectedSkillPaths = func() (*domain.DetectedPathSyncResult, error) {
		updated := emptyState()
		updated.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "Codex", Name: "Codex", Dir: "/tmp/home/.agents/skills"}}
		updated.Inspection.SkillPaths = []domain.SkillPathInspection{{ID: "Codex", Name: "Codex", DirExists: true, DirState: domain.SkillPathDirReady}}
		api.setState(updated)
		return &domain.DetectedPathSyncResult{Added: []string{"Codex"}, UpdatedPaths: []string{"/tmp/config.yaml"}}, nil
	}
	app.Press("id:skills-sync-detected")
	waitExists(t, app, "text:Codex")
	if api.count("SyncDetectedSkillPaths") != 1 {
		t.Fatalf("SyncDetectedSkillPaths calls = %d", api.count("SyncDetectedSkillPaths"))
	}
	if api.count("GetWorkspaceState") != 2 {
		t.Fatalf("success should background reload workspace state, calls = %d", api.count("GetWorkspaceState"))
	}

	api.onSyncDetectedSkillPaths = func() (*domain.DetectedPathSyncResult, error) {
		return nil, errString("扫描失败示例")
	}
	app.Press("id:skills-sync-detected")
	waitExists(t, app, "id:skills-sync-detected-error >> text:扫描失败示例")
	if !app.Exists("text:Codex") {
		t.Fatal("failed sync must keep the existing path table")
	}
}

func TestMCP20SyncDetectedPathButton(t *testing.T) {
	api := newFakeAPI(emptyState())
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-paths-table-header")
	waitExists(t, app, "id:mcp-sync-detected")
	if got := app.Find("id:mcp-sync-detected").Props.Label; got != "同步已存在路径" {
		t.Fatalf("mcp sync button label = %q", got)
	}
	if api.count("SyncDetectedMcpPaths") != 0 {
		t.Fatal("loading the MCP page must not auto-sync detected paths")
	}

	api.onSyncDetectedMcpPaths = func() (*domain.DetectedPathSyncResult, error) {
		updated := emptyState()
		updated.Document.Config.McpPaths = []domain.McpPathView{{
			ID:   "Claude Code",
			Name: "Claude Code", ConfigPath: "/tmp/home/.claude.json",
			ConfigPrefix: "mcpServers", PrefixRequired: true,
		}}
		api.setState(updated)
		return &domain.DetectedPathSyncResult{Added: []string{"Claude Code"}, UpdatedPaths: []string{"/tmp/config.yaml"}}, nil
	}
	app.Press("id:mcp-sync-detected")
	waitExists(t, app, "text:Claude Code")
	if api.count("SyncDetectedMcpPaths") != 1 {
		t.Fatalf("SyncDetectedMcpPaths calls = %d", api.count("SyncDetectedMcpPaths"))
	}
	if api.count("GetWorkspaceState") != 2 {
		t.Fatalf("success should background reload workspace state, calls = %d", api.count("GetWorkspaceState"))
	}

	api.onSyncDetectedMcpPaths = func() (*domain.DetectedPathSyncResult, error) {
		return nil, errString("写配置失败示例")
	}
	app.Press("id:mcp-sync-detected")
	waitExists(t, app, "id:mcp-sync-detected-error >> text:写配置失败示例")
	if !app.Exists("text:Claude Code") {
		t.Fatal("failed sync must keep the existing MCP path table")
	}
}

func TestMCP03TimeoutNumericInputEmptyClearsValue(t *testing.T) {
	api := newFakeAPI(emptyState())
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-paths-table-header")
	openMcpServers(t, app)
	app.Press("id:mcp-create-open")
	waitExists(t, app, "id:mcp-create-dialog")
	if !app.Exists("label:增加 100 毫秒") || !app.Exists("label:减少 100 毫秒") {
		t.Fatal("timeout number input should expose increment/decrement buttons")
	}
	app.Type("id:mcp-name", "num-server")
	app.Type("id:mcp-command", "npx")
	app.Type("id:mcp-timeout", "2500")
	app.Clear("id:mcp-timeout")
	app.Press("id:mcp-submit")
	waitGone(t, app, "id:mcp-create-dialog")
	if api.count("CreateWorkspaceMCP") != 1 {
		t.Fatalf("CreateWorkspaceMCP calls = %d", api.count("CreateWorkspaceMCP"))
	}
	payload, ok := api.args("CreateWorkspaceMCP")[0].(mcpPayload)
	if !ok || payload.Name != "num-server" {
		t.Fatalf("create payload = %#v", payload)
	}
	if payload.Timeout != nil {
		t.Fatalf("cleared timeout must omit value, got %v", *payload.Timeout)
	}
}

func TestMCP05MCPPathCreateFormatsComposerAndDelete(t *testing.T) {
	api := newFakeAPI(emptyState())
	presetCalls := 0
	api.onGetMcpPathPresets = func() ([]domain.McpPathPreset, error) {
		presetCalls++
		if presetCalls == 1 {
			return nil, errString("预设坏了")
		}
		return []domain.McpPathPreset{
			{AgentKey: "codex", Name: "Codex", ConfigPath: "/home/.codex/config.toml", ConfigPrefix: "mcp_servers", ConfigType: "common"},
			{AgentKey: "dsh", Name: "DeepSeek Harness · web", ConfigPath: "/home/.dsh/cordis.yml", ConfigPrefix: "", ConfigType: "dsh"},
		}, nil
	}
	formatCalls := 0
	api.onGetMcpFormatInfos = func() ([]domain.McpFormatInfo, error) {
		formatCalls++
		if formatCalls == 1 {
			return nil, errString("格式坏了")
		}
		return []domain.McpFormatInfo{
			{ConfigType: "common", Description: "通用格式说明", FormatExamples: []domain.McpFormatExample{{Label: "示例", Body: "mcp_servers: {}"}}, PrefixRequired: true},
			{ConfigType: "dsh", Description: "DSH 格式说明", PrefixRequired: false},
		}, nil
	}
	api.onSelectMcpPathConfigFile = func(current *string) (*domain.WorkspaceSelection, error) {
		return &domain.WorkspaceSelection{WorkspaceDir: "/picked/config.json"}, nil
	}
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-paths-table-header")
	app.Press("id:mcp-path-create-open")
	waitExists(t, app, "id:mcp-path-dialog")
	// 预设/格式加载失败走应用内通知，不再在弹窗内显示错误位。
	waitExists(t, app, "id:mcp-path-presets-error >> text:预设坏了")
	waitExists(t, app, "id:mcp-path-formats-error >> text:格式坏了")
	if app.Exists("id:mcp-path-presets-error-retry") || app.Exists("id:mcp-path-formats-error-retry") {
		t.Fatal("preset/format load failure must not render inline retry boxes")
	}
	app.Press("id:mcp-path-cancel")
	waitGone(t, app, "id:mcp-path-dialog")
	app.Press("id:mcp-path-create-open")
	waitExists(t, app, "id:mcp-path-dialog")
	waitExists(t, app, "id:mcp-path-format-common")
	waitExists(t, app, "id:mcp-path-tool-codex")
	app.Press("id:mcp-path-submit")
	waitExists(t, app, "text:请填写条目名。")
	waitExists(t, app, "text:请填写 MCP 配置文件路径，或先选一个预设。")
	waitExists(t, app, "text:请选择 MCP 配置格式。")
	if app.Exists("text:请填写 configPrefix。") {
		t.Fatal("prefix should not be required before choosing a format")
	}
	// 格式选择区独立成面板；未选中的选项无 Pressed 状态。
	if app.Find("id:mcp-path-format-common").Props.Pressed {
		t.Fatal("format option should start unselected")
	}
	app.Press("id:mcp-path-format-common")
	waitGone(t, app, "text:请选择 MCP 配置格式。")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-prefix").Text == "mcp_servers" })
	selected := app.Find("id:mcp-path-format-common")
	unselected := app.Find("id:mcp-path-format-dsh")
	if !selected.Props.Pressed || unselected.Props.Pressed {
		t.Fatalf("format selection state not reflected: common=%v dsh=%v", selected.Props.Pressed, unselected.Props.Pressed)
	}
	if selected.Style.Background == 0 || selected.Style.Background == unselected.Style.Background {
		t.Fatalf("selected and unselected format options must be visually distinct: selected=%v unselected=%v",
			selected.Style.Background, unselected.Style.Background)
	}
	formatPanel := app.Find("id:mcp-path-format-panel")
	if formatPanel == nil {
		t.Fatal("config format section missing")
	}
	if formatPanel.Style.BorderWidth != 0 || formatPanel.Style.Background != 0 {
		t.Fatalf("配置格式选项不应有灰色背景/边框：%+v", formatPanel.Style)
	}
	panelFrame := formatPanel.WindowFrame()
	if prefixFrame := app.Find("id:mcp-path-prefix").WindowFrame(); prefixFrame.Origin.Y >= panelFrame.Origin.Y {
		t.Fatalf("configPrefix must sit above format panel: prefix=%+v panel=%+v", prefixFrame, panelFrame)
	}
	if app.Exists("id:mcp-path-format-panel >> id:mcp-path-format-example-code-0") {
		t.Fatal("配置格式选项面板不包含说明/示例预览")
	}
	if !app.Exists("id:mcp-path-format-panel >> id:mcp-path-format-common") {
		t.Fatal("配置格式选项应留在路径详情中")
	}
	preview := app.Find("id:mcp-path-format-preview")
	if !app.Exists("id:mcp-path-format-preview >> text:格式预览") {
		t.Fatal("底部格式预览缺少标题")
	}
	previewFrame := preview.WindowFrame()
	toolFrame := app.Find("id:mcp-path-tool-group").WindowFrame()
	if previewFrame.Origin.Y < toolFrame.Origin.Y {
		t.Fatalf("格式预览应在最底部（快捷填充之后）：preview=%+v tools=%+v", previewFrame, toolFrame)
	}
	if !app.Exists("id:mcp-path-format-preview >> id:mcp-path-format-example-code-0") {
		t.Fatal("格式示例应在底部预览面板内")
	}
	exampleCode := app.Find("id:mcp-path-format-example-code-0")
	if exampleCode.Style.Background == preview.Style.Background || exampleCode.Style.BorderWidth == 0 {
		t.Fatalf("format example needs its own code surface: code=%+v preview=%+v", exampleCode.Style, preview.Style)
	}
	if app.Exists("text:通用格式说明") == false || app.Exists("text:mcp_servers: {}") == false {
		t.Fatal("format description/examples missing")
	}
	app.Clear("id:mcp-path-prefix")
	app.Press("id:mcp-path-submit")
	waitExists(t, app, "text:请填写 configPrefix。")
	// Format switch auto-fills representative prefix only when empty or belonging to another format.
	app.Press("id:mcp-path-format-dsh")
	if got := app.Find("id:mcp-path-prefix").Text; got != "" {
		t.Fatalf("dsh representative prefix = %q", got)
	}
	app.Press("id:mcp-path-format-common")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-prefix").Text == "mcp_servers" })
	waitGone(t, app, "text:请填写 configPrefix。")
	app.Clear("id:mcp-path-prefix")
	app.Type("id:mcp-path-prefix", "custom_prefix")
	app.Press("id:mcp-path-format-dsh")
	app.Press("id:mcp-path-format-common")
	if got := app.Find("id:mcp-path-prefix").Text; got != "custom_prefix" {
		t.Fatalf("custom prefix must not be overwritten: %q", got)
	}
	// 全局点击工具回填名称/配置路径/格式/前缀，不绑定工具、名称仍可编辑。
	app.Press("id:mcp-path-tool-codex")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-config").Text == "/home/.codex/config.toml" })
	if got := app.Find("id:mcp-path-name").Text; got != "Codex" {
		t.Fatalf("preset name = %q", got)
	}
	if got := app.Find("id:mcp-path-prefix").Text; got != "mcp_servers" {
		t.Fatalf("preset prefix = %q", got)
	}
	if !app.Enabled("id:mcp-path-name") {
		t.Fatal("内置工具预设不绑定工具，名称仍可编辑")
	}
	app.Press("id:mcp-path-submit")
	waitGone(t, app, "id:mcp-path-dialog")
	if api.count("CreateMcpPath") != 1 {
		t.Fatalf("CreateMcpPath calls = %d", api.count("CreateMcpPath"))
	}
	args := api.args("CreateMcpPath")
	if len(args) != 5 || args[0] != "Codex" || args[1] != "/home/.codex/config.toml" || args[2] != "common" || args[3] != "mcp_servers" || args[4] != "" {
		t.Fatalf("preset CreateMcpPath args = %#v", args)
	}
	// 未绑定工具的 MCP 路径可自由命名并选择格式提交。
	app.Press("id:mcp-path-create-open")
	waitExists(t, app, "id:mcp-path-dialog")
	app.Type("id:mcp-path-name", "mine")
	app.Press("id:mcp-path-pick-config")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:mcp-path-config").Text == "/picked/config.json" })
	app.Press("id:mcp-path-format-common")
	app.Press("id:mcp-path-submit")
	waitGone(t, app, "id:mcp-path-dialog")
	args = api.args("CreateMcpPath")
	if len(args) != 5 || args[0] != "mine" || args[1] != "/picked/config.json" || args[2] != "common" || args[3] != "mcp_servers" || args[4] != "" {
		t.Fatalf("custom CreateMcpPath args = %#v", args)
	}

	// Edit delete with cleanup preview names branch and failure branch.
	state := emptyState()
	state.Document.Config.McpPaths = []domain.McpPathView{
		{ID: "p1", Name: "p1", ConfigPath: "/tmp/p1.json", ConfigPrefix: "mcpServers", PrefixRequired: true, MCPFormatDescription: "存量说明", MCPFormatExamples: []domain.McpFormatExample{{Label: "示例", Body: "{}"}}},
		{ID: "p2", Name: "p2", ConfigPath: "/tmp/p2.json", ConfigPrefix: "mcpServers", PrefixRequired: true},
	}
	api.setState(state)
	app.Press("id:mcp-refresh")
	waitExists(t, app, "id:mcp-path-card-edit-p1")
	app.Press("id:mcp-path-card-edit-p1")
	waitExists(t, app, "id:mcp-path-dialog")
	waitExists(t, app, "text:存量说明")
	formatInfo := app.Find("id:mcp-path-format-info")
	if formatInfo == nil || formatInfo.Style.BorderWidth == 0 {
		t.Fatal("edit MCP path format info must be a bordered inset panel")
	}
	if prefixFrame, infoFrame := app.Find("id:mcp-path-prefix").WindowFrame(), formatInfo.WindowFrame(); prefixFrame.Origin.Y >= infoFrame.Origin.Y {
		t.Fatalf("configPrefix must sit above format info panel: prefix=%+v info=%+v", prefixFrame, infoFrame)
	}
	if detailFrame, infoFrame := app.Find("id:mcp-path-detail-group").WindowFrame(), formatInfo.WindowFrame(); infoFrame.Origin.Y < detailFrame.Origin.Y {
		t.Fatalf("编辑态格式预览应位于路径详情下方（最底部）：info=%+v detail=%+v", infoFrame, detailFrame)
	}
	editCode := app.Find("id:mcp-path-format-example-code-0")
	if editCode == nil || editCode.Style.Background == formatInfo.Style.Background {
		t.Fatalf("edit format example needs its own code surface: code=%+v info=%+v", editCode, formatInfo)
	}
	if frame := editCode.WindowFrame(); frame.Origin.X < formatInfo.WindowFrame().Origin.X-0.5 ||
		frame.Origin.X+frame.Size.Width > formatInfo.WindowFrame().Origin.X+formatInfo.WindowFrame().Size.Width+0.5 {
		t.Fatalf("edit format example overflows info panel: code=%+v info=%+v", frame, formatInfo.WindowFrame())
	}
	if got := app.Find("id:mcp-path-name").Text; got != "p1" {
		t.Fatalf("edit name = %q", got)
	}
	// Editing submits UpdateMcpPath without configType.
	app.Clear("id:mcp-path-name")
	app.Type("id:mcp-path-name", "p1-renamed")
	app.Press("id:mcp-path-submit")
	waitGone(t, app, "id:mcp-path-dialog")
	if api.count("UpdateMcpPath") != 1 {
		t.Fatalf("UpdateMcpPath calls = %d", api.count("UpdateMcpPath"))
	}
	updArgs := api.args("UpdateMcpPath")
	if len(updArgs) != 4 || updArgs[0] != "p1" || updArgs[1] != "p1-renamed" || updArgs[2] != "/tmp/p1.json" || updArgs[3] != "mcpServers" {
		t.Fatalf("UpdateMcpPath args = %#v", updArgs)
	}
	app.Press("id:mcp-path-card-edit-p1")
	waitExists(t, app, "id:mcp-path-dialog")
	app.Press("id:mcp-path-delete")
	waitGone(t, app, "id:mcp-path-dialog")
	waitExists(t, app, "id:mcp-path-delete-dialog")
	waitExists(t, app, "text:删除 MCP 路径: p1")
	waitExists(t, app, "text:/删除只移除这条 MCP 路径登记，不会删除任何工具配置文件里的 MCP 条目/")
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:mcp-path-delete-dialog")
	if api.count("DeleteMcpPath") != 1 {
		t.Fatalf("DeleteMcpPath calls = %d", api.count("DeleteMcpPath"))
	}
	delArgs := api.args("DeleteMcpPath")
	if len(delArgs) != 1 || delArgs[0] != "p1" {
		t.Fatalf("DeleteMcpPath args = %#v", delArgs)
	}
	// 删除配置解析不了的路径同样只删登记。
	app.Press("id:mcp-path-card-edit-p2")
	waitExists(t, app, "id:mcp-path-dialog")
	app.Press("id:mcp-path-delete")
	waitExists(t, app, "id:mcp-path-delete-dialog")
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:mcp-path-delete-dialog")
	if api.count("DeleteMcpPath") != 2 || api.args("DeleteMcpPath")[0] != "p2" {
		t.Fatalf("DeleteMcpPath args = %#v", api.args("DeleteMcpPath"))
	}
}

func TestMCP10MCPMatrixSyncPreviewConfirmExecuteAndPureRefresh(t *testing.T) {
	state := emptyState()
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
		{Name: "sse-srv", Transport: domain.TransportSSE, URL: new("https://example.com/sse"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
		{Name: "gamma", Transport: domain.TransportHTTP, URL: new("https://gamma.example.com"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	state.Document.Config.McpPaths = []domain.McpPathView{
		{ID: "p1", Name: "p1", ConfigPath: "/tmp/p1.json", ConfigPrefix: "mcpServers", PrefixRequired: true, MCPFormatDescription: "通用 JSON"},
		{ID: "p2", Name: "p2", ConfigPath: "/tmp/p2.json", ConfigPrefix: "mcpServers", PrefixRequired: true, SSEUnsupported: true, MCPFormatDescription: "pi 配置"},
	}
	state.Inspection.Mcps = []domain.McpInspection{
		{Name: "alpha", Paths: []domain.McpPathStateInspection{{PathID: "p1", State: domain.PathStatePresent, Detail: "alpha 已存在"}, {PathID: "p2", State: domain.PathStateMissing, Detail: "alpha 缺失"}}},
		{Name: "sse-srv", Paths: []domain.McpPathStateInspection{{PathID: "p1", State: domain.PathStateMissing, Detail: "sse 缺失"}, {PathID: "p2", State: domain.PathStatePresent, Detail: "sse 存在但不可写"}}},
		{Name: "gamma", Paths: []domain.McpPathStateInspection{{PathID: "p1", State: domain.PathStateError, Detail: "读取目标配置失败：磁盘坏"}, {PathID: "p2", State: domain.PathStateMissing, Detail: "gamma 缺失"}}},
	}
	api := newFakeAPI(state)
	previewCalls := 0
	api.onPreviewMcpSync = func(input domain.McpSyncInput) (*domain.McpSyncPreview, error) {
		previewCalls++
		if previewCalls == 3 {
			return &domain.McpSyncPreview{Items: []domain.McpSyncPreviewItem{}, FailedCreates: []domain.McpSyncPreviewItem{}, Warnings: []string{}}, nil
		}
		return &domain.McpSyncPreview{
			Items: []domain.McpSyncPreviewItem{
				{ServerName: "alpha", PathID: "p2", Action: domain.McpSyncActionCreate, Detail: "条目不存在，将新建。", Content: new("{\"alpha\":true}"), Format: new("json")},
				{ServerName: "sse-srv", PathID: "p2", Action: domain.McpSyncActionRemove, Detail: "条目已存在，将移除。"},
			},
			FailedCreates: []domain.McpSyncPreviewItem{
				{ServerName: "sse-srv", PathID: "p1", Action: domain.McpSyncActionCreate, Detail: "无法序列化条目"},
			},
			Warnings: []string{"预演警告：跳过坏路径"},
		}, nil
	}
	syncCalls := 0
	api.onSyncMcpsToPaths = func(input domain.McpSyncInput) (*domain.McpSyncResult, error) {
		syncCalls++
		if syncCalls == 2 {
			return &domain.McpSyncResult{Applied: []domain.McpSyncItem{}, Removed: []domain.McpSyncItem{}, Failed: []domain.McpSyncItem{}, Warnings: []string{"执行警告：某格跳过"}}, nil
		}
		return &domain.McpSyncResult{
			Applied:  []domain.McpSyncItem{{ServerName: "alpha", PathID: "p1", Detail: "已写入 /tmp/p1.json"}},
			Failed:   []domain.McpSyncItem{{ServerName: "alpha", PathID: "p2", Detail: "写入失败：权限不足"}},
			Warnings: []string{"执行警告：一列被跳过"},
		}, nil
	}
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-sync-open")
	app.Press("id:mcp-sync-open")
	waitExists(t, app, "id:mcp-sync-dialog")
	waitExists(t, app, "text:同步 MCP 服务到 MCP 路径")
	waitExists(t, app, "id:mcp-sync-matrix")
	// 可选单元格的巡检详情作为复选框提示展示。
	app.Hover("id:mcp-sync-check-alpha-p1")
	app.Advance(550 * time.Millisecond)
	waitExists(t, app, "id:mcp-sync-cell-detail-bubble-alpha-p1")
	waitExists(t, app, "text:alpha 已存在")
	app.HoverOut()
	app.Advance(200 * time.Millisecond)
	// Disabled cells: error cell and SSE+unsupported cell.
	if !app.Exists("id:mcp-sync-blocked-gamma-p1") || !app.Exists("id:mcp-sync-blocked-sse-srv-p2") {
		t.Fatal("blocked cells should render disabled marker")
	}
	if app.Exists("id:mcp-sync-check-gamma-p1") || app.Exists("id:mcp-sync-check-sse-srv-p2") {
		t.Fatal("blocked cells must not have checkbox")
	}
	// Default checked: only present + selectable = alpha->p1.
	waitExists(t, app, "text:已勾选 1 格")
	// Toggle alpha row fills p1,p2 -> count 2.
	app.Press("id:mcp-sync-row-toggle-alpha")
	waitExists(t, app, "text:已勾选 2 格")
	// Toggle p1 column: alpha p1 and sse-srv p1 both selected -> count 3.
	app.Press("id:mcp-sync-col-toggle-p1")
	waitExists(t, app, "text:已勾选 3 格")
	// All toggle first fills the remaining selectable cell, then clears all.
	app.Press("id:mcp-sync-all-toggle")
	waitExists(t, app, "text:已勾选 4 格")
	app.Press("id:mcp-sync-all-toggle")
	waitExists(t, app, "text:已勾选 0 格")
	// Select desired cells: alpha p1, alpha p2, sse-srv p1.
	app.Press("id:mcp-sync-check-alpha-p1")
	app.Press("id:mcp-sync-check-alpha-p2")
	app.Press("id:mcp-sync-check-sse-srv-p1")
	waitExists(t, app, "text:已勾选 3 格")
	app.Press("id:mcp-sync-start")
	waitExists(t, app, "id:mcp-sync-confirm-dialog")
	waitExists(t, app, "text:确认同步")
	waitExists(t, app, "text:将写入 1 项")
	waitExists(t, app, "text:将移除 1 项")
	waitExists(t, app, "text:无法写入 1 项（已跳过）")
	waitExists(t, app, "text:无法序列化条目")
	waitExists(t, app, "text:预演警告：跳过坏路径")
	previewArgs := api.args("PreviewMcpSync")
	input := previewArgs[0].(domain.McpSyncInput)
	if len(input.Cells) != 3 || input.Cells[0].ServerName != "alpha" || input.Cells[0].PathID != "p1" || input.Cells[1].PathID != "p2" || input.Cells[2].ServerName != "sse-srv" {
		t.Fatalf("preview cells = %+v", input.Cells)
	}
	app.Press("text:写入内容")
	waitExists(t, app, "text:{\"alpha\":true}")
	// Cancel confirm keeps sync dialog & checked selection, no execution.
	app.Press("id:dialog-cancel")
	waitGone(t, app, "id:mcp-sync-confirm-dialog")
	if app.Exists("id:mcp-sync-dialog") == false || api.count("SyncMcpsToPaths") != 0 {
		t.Fatal("cancel must keep sync dialog and skip execution")
	}
	waitExists(t, app, "text:已勾选 3 格")
	// Retry confirm; execute excludes failedCreates cell from pending.
	app.Press("id:mcp-sync-start")
	waitExists(t, app, "id:mcp-sync-confirm-dialog")
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:mcp-sync-confirm-dialog")
	if !app.Exists("id:mcp-sync-dialog") {
		t.Fatal("sync dialog should stay open after execution")
	}
	if api.count("SyncMcpsToPaths") != 1 {
		t.Fatalf("SyncMcpsToPaths calls = %d", api.count("SyncMcpsToPaths"))
	}
	syncArgs := api.args("SyncMcpsToPaths")[0].(domain.McpSyncInput)
	if len(syncArgs.Cells) != 2 || syncArgs.Cells[0].ServerName != "alpha" || syncArgs.Cells[1].ServerName != "alpha" {
		t.Fatalf("executable cells = %+v", syncArgs.Cells)
	}
	// Failures go to an in-app error notification; no per-cell markers or footer result slot.
	waitExists(t, app, "id:mcp-sync-error")
	if !app.Exists("id:mcp-sync-error >> text:sse-srv → p1：无法序列化条目") ||
		!app.Exists("id:mcp-sync-error >> text:alpha → p2：写入失败：权限不足") {
		t.Fatal("per-cell failure details missing from notification")
	}
	if app.Exists("id:mcp-sync-cell-outcome-sse-srv-p1") || app.Exists("id:mcp-sync-cell-outcome-alpha-p2") {
		t.Fatal("per-cell outcome markers must be removed")
	}
	if app.Exists("id:mcp-sync-result") {
		t.Fatal("sync footer result slot must be removed")
	}
	waitExists(t, app, "id:mcp-sync-warning")
	if !app.Exists("id:mcp-sync-warning >> text:预演警告：跳过坏路径") ||
		!app.Exists("id:mcp-sync-warning >> text:执行警告：一列被跳过") {
		t.Fatal("preview and execution warnings must merge into the warning notification")
	}
	// Checked selection not reset after sync.
	waitExists(t, app, "text:已勾选 3 格")
	// Pure refresh/empty items executes directly without confirm.
	app.Press("id:mcp-sync-start")
	waitGone(t, app, "id:mcp-sync-confirm-dialog")
	app.WaitUntil(3*time.Second, func() bool { return api.count("SyncMcpsToPaths") == 2 })
	if app.Exists("id:mcp-sync-dialog") == false {
		t.Fatal("sync dialog should stay open after direct execution")
	}
	waitExists(t, app, "id:mcp-sync-warning >> text:执行警告：某格跳过")
	// Execution failure in confirm dialog keeps confirm open and reports through notification.
	previewCalls = -10
	api.onPreviewMcpSync = func(input domain.McpSyncInput) (*domain.McpSyncPreview, error) {
		return &domain.McpSyncPreview{Items: []domain.McpSyncPreviewItem{{ServerName: "alpha", PathID: "p2", Action: domain.McpSyncActionCreate, Detail: "将新建"}}, FailedCreates: []domain.McpSyncPreviewItem{}, Warnings: []string{}}, nil
	}
	api.onSyncMcpsToPaths = func(input domain.McpSyncInput) (*domain.McpSyncResult, error) {
		return nil, errString("同步命令失败")
	}
	app.Press("id:mcp-sync-start")
	waitExists(t, app, "id:mcp-sync-confirm-dialog")
	app.Press("id:dialog-confirm")
	waitExists(t, app, "id:mcp-sync-error >> text:同步命令失败")
	if !app.Exists("id:mcp-sync-confirm-dialog") {
		t.Fatal("execution failure must keep confirm open")
	}
	if app.Exists("id:mcp-sync-confirm-dialog >> id:mcp-sync-error") || app.Exists("id:mcp-sync-confirm-dialog-error") {
		t.Fatal("execution error must not use a confirm-dialog error slot")
	}
	app.Press("id:dialog-cancel")
	waitGone(t, app, "id:mcp-sync-confirm-dialog")
}

func TestSKILLS16SourceAssociatedPreviewUpdateAndRemoval(t *testing.T) {
	state := emptyState()
	recent := testClockBase.Add(-time.Hour).UnixMilli()
	state.SkillSourcesLastFetchedAt = &recent
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "git", ID: "s1", Repo: "https://github.com/acme/skills.git", Ref: new("main"), Label: "repo · main", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: new(1)},
	}
	api := newFakeAPI(state)
	api.onPreviewSourceAssociatedUpdate = func(sourceID string) (*domain.SourceAssociatedUpdatePreview, error) {
		return &domain.SourceAssociatedUpdatePreview{
			Warnings: []string{"来源警告1"},
			Paths: []domain.SourceAssociatedUpdatePath{
				{PathID: "codex", Dir: "/codex", AddCount: 1, RemoveCount: 1, RefreshCount: 0},
				{PathID: "brokenpath", Dir: "/broken", AddCount: 0, RemoveCount: 0, RefreshCount: 1},
				{PathID: "conflict", Dir: "/conflict", SkipReason: domain.SourceAssociatedSkipConflict, Conflicts: []domain.SourceSyncConflict{{SkillName: "gamma", PathID: "conflict", ExistingKind: "目录", Detail: "同名目录"}}},
				{PathID: "alias", Dir: "/alias", SkipReason: domain.SourceAssociatedSkipAlias},
			},
		}, nil
	}
	api.onPreviewSourceAssociatedRemoval = func(sourceID string) (*domain.SourceAssociatedRemovalPreview, error) {
		return &domain.SourceAssociatedRemovalPreview{
			Warnings: []string{"移除警告1"},
			Paths: []domain.SourceAssociatedRemovalPath{
				{PathID: "codex", Dir: "/codex", Links: []domain.SkillSyncItem{{SkillName: "old", PathID: "codex", SourcePath: "/sources/s1/old", DestinationPath: "/codex/old"}}},
				{PathID: "remove-only", Dir: "/remove-only", Links: []domain.SkillSyncItem{{SkillName: "tail", PathID: "remove-only", SourcePath: "/sources/s1/tail", DestinationPath: "/remove-only/tail"}}},
			},
		}, nil
	}
	api.onGetPathContent = func(pathName string) (*domain.SkillPathContent, error) {
		return &domain.SkillPathContent{Name: pathName, Links: []domain.SkillLinkAssociation{
			{SkillName: "old", DestinationPath: "/codex/old", SourcePath: "/sources/s1/old", MatchedSourceIDs: []string{"s1"}, State: domain.LinkStateSourceMissed},
			{SkillName: "other", DestinationPath: "/codex/other", SourcePath: "/sources/s2/other", MatchedSourceIDs: []string{"s2"}, State: domain.LinkStateLinked},
		}}, nil
	}
	api.onUpdateSourceAssociated = func(sourceID string) ([]domain.SkillDistributionReceipt, error) {
		return []domain.SkillDistributionReceipt{
			{PathID: "codex", SourceID: "s1", Status: domain.SkillDistributionApplied,
				Removed: []domain.SkillSyncItem{{SkillName: "old"}},
				Applied: []domain.SkillSyncItem{{SkillName: "a"}, {SkillName: "b"}}},
			{PathID: "brokenpath", SourceID: "s1", Status: domain.SkillDistributionFailed, Reason: "磁盘满"},
		}, nil
	}
	removeCalls := []string{}
	api.onRemoveSourceSync = func(sourceID string, pathNames []string) (*domain.SourceSyncResult, error) {
		removeCalls = append(removeCalls, pathNames...)
		return &domain.SourceSyncResult{Removed: []domain.SkillSyncItem{}}, nil
	}
	app := startSkillsView(t, api)
	openGitSourcesTab(t, app)
	waitExists(t, app, "id:source-manage-0")
	app.Press("id:source-manage-0")
	waitExists(t, app, "id:source-associated-dialog")
	waitExists(t, app, "text:更新已关联路径: repo · main")
	if api.count("PreviewSourceAssociatedUpdate") != 1 || api.count("PreviewSourceAssociatedRemoval") != 1 {
		t.Fatalf("dual previews not loaded in parallel: %d / %d", api.count("PreviewSourceAssociatedUpdate"), api.count("PreviewSourceAssociatedRemoval"))
	}
	if api.count("RefreshGitSkillSource") != 0 || api.count("SyncSkillSources") != 0 {
		t.Fatal("管理关联打开不得拉取任何来源")
	}
	waitExists(t, app, "text:将更新 2 条，跳过 2 条")
	waitExists(t, app, "text:关联路径 5 条")
	waitExists(t, app, "text:移除 1 个链接")
	waitExists(t, app, "text:冲突跳过")
	waitExists(t, app, "text:别名跳过")
	waitExists(t, app, "id:source-associated-warning")
	if !app.Exists("id:source-associated-warning >> text:来源警告1") ||
		!app.Exists("id:source-associated-warning >> text:移除警告1") {
		t.Fatal("preview warnings must be rendered as a notification")
	}
	if app.Exists("id:source-associated-dialog >> text:来源警告1") {
		t.Fatal("warnings must not occupy a slot inside the dialog")
	}
	app.Press("id:source-associated-warning-close")
	waitGone(t, app, "id:source-associated-warning")
	// Exactly 2 rows should be applicable -> start update (2).
	waitExists(t, app, "text:开始更新 (2)")
	// Expand codex row, filtered links only for source s1.
	app.Press("id:source-associated-row-codex")
	waitExists(t, app, "id:source-associated-row-link")
	assertAlignedX(t, "source associated expanded row",
		app.Find("id:source-associated-row-link"),
		app.Find("id:source-associated-row-title-codex"))
	app.WaitUntil(2*time.Second, func() bool { return api.count("GetSkillPathContent") == 1 })
	if app.Exists("text:other") {
		t.Fatal("other source link should be filtered out")
	}
	waitExists(t, app, "text:old")
	// Source update runs once; failures go to an error notification and no row outcome slots remain.
	app.Press("id:source-associated-update")
	waitExists(t, app, "id:source-associated-update-error")
	if !app.Exists("id:source-associated-update-error >> text:brokenpath：更新失败：磁盘满") {
		t.Fatal("source update failure notification missing")
	}
	if app.Exists("id:source-associated-row-outcome") || app.Exists("text:已更新") {
		t.Fatal("success outcome slot must be removed")
	}
	if api.count("UpdateSourceAssociated") != 1 || api.args("UpdateSourceAssociated")[0] != "s1" {
		t.Fatalf("UpdateSourceAssociated calls/args = %d %#v", api.count("UpdateSourceAssociated"), api.args("UpdateSourceAssociated"))
	}
	// Background re-read after mutation called previews again (update + removal) and workspace state.
	app.WaitUntil(2*time.Second, func() bool {
		return api.count("PreviewSourceAssociatedUpdate") >= 2 && api.count("PreviewSourceAssociatedRemoval") >= 2
	})
	app.Settle()
	if app.Exists("id:source-associated-warning") {
		t.Fatal("unchanged background re-read must not re-show a dismissed warning")
	}
	// Confirm removal dialog levels: row path remove.
	app.Press("id:source-associated-row-remove-codex")
	waitExists(t, app, "text:移除路径关联: codex")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("text:/将移除该路径上指向本来源的 1 个目录链接。只删链接，真实目录和普通文件不会被删除。/")
	})
	app.Press("id:dialog-cancel")
	waitGone(t, app, "id:source-associated-removal-confirm")
	// Single skill removal inside expanded row.
	app.Press("id:source-associated-link-remove-old")
	waitExists(t, app, "text:移除链接: old")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("text:/将删除「/codex/old」的目录链接。单路径移除不是永久排除，「开始更新」仍会按来源规则装回。/")
	})
	app.Press("id:dialog-cancel")
	waitGone(t, app, "id:source-associated-removal-confirm")
	// Remove all: sequential RemoveSourceSync per path with removeLinks.
	app.Press("id:source-associated-remove-all")
	waitExists(t, app, "text:全部移除")
	waitExists(t, app, "text:/将从 2 条技能路径移除该来源的全部 2 个目录链接。只删链接，来源目录、真实目录和普通文件不会被删除。/")
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:source-associated-removal-confirm")
	if len(removeCalls) != 2 || removeCalls[0] != "codex" || removeCalls[1] != "remove-only" {
		t.Fatalf("RemoveSourceSync path calls = %#v", removeCalls)
	}
}

func TestSKILLS16SourceAssociatedNoPullAndDegraded(t *testing.T) {
	// 预演只读本地缓存：不自动拉取，也没有强制刷新/取消拉取入口。
	state := emptyState()
	recent := testClockBase.Add(-time.Hour).UnixMilli()
	state.SkillSourcesLastFetchedAt = &recent
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "git", ID: "s1", Repo: "https://github.com/acme/skills.git", Label: "repo · main", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: new(1)},
	}
	api := newFakeAPI(state)
	api.onPreviewSourceAssociatedUpdate = func(sourceID string) (*domain.SourceAssociatedUpdatePreview, error) {
		return &domain.SourceAssociatedUpdatePreview{Paths: []domain.SourceAssociatedUpdatePath{{PathID: "codex", Dir: "/codex", AddCount: 1}}}, nil
	}
	api.onPreviewSourceAssociatedRemoval = func(sourceID string) (*domain.SourceAssociatedRemovalPreview, error) {
		return &domain.SourceAssociatedRemovalPreview{Paths: []domain.SourceAssociatedRemovalPath{{PathID: "codex", Links: []domain.SkillSyncItem{{SkillName: "old"}}}}}, nil
	}
	app := startSkillsView(t, api)
	openGitSourcesTab(t, app)
	waitExists(t, app, "id:source-manage-0")
	app.Press("id:source-manage-0")
	waitExists(t, app, "id:source-associated-dialog")
	waitExists(t, app, "text:将更新 1 条，跳过 0 条")
	if api.count("RefreshGitSkillSource") != 0 || api.count("SyncSkillSources") != 0 {
		t.Fatalf("管理关联不得主动拉取：refresh=%d global=%d", api.count("RefreshGitSkillSource"), api.count("SyncSkillSources"))
	}
	if app.Exists("id:source-associated-force-refresh") || app.Exists("id:source-associated-cancel-fetch") {
		t.Fatal("管理关联弹窗不应再有拉取相关按钮")
	}
	app.Press("id:source-associated-close")
	waitGone(t, app, "id:source-associated-dialog")

	// Degraded: update preview fails, removal-only available.
	api2 := newFakeAPI(state)
	api2.onPreviewSourceAssociatedUpdate = func(sourceID string) (*domain.SourceAssociatedUpdatePreview, error) {
		return nil, errString("目录被删")
	}
	api2.onPreviewSourceAssociatedRemoval = func(sourceID string) (*domain.SourceAssociatedRemovalPreview, error) {
		return &domain.SourceAssociatedRemovalPreview{Paths: []domain.SourceAssociatedRemovalPath{{PathID: "codex", Links: []domain.SkillSyncItem{{SkillName: "old"}}}}}, nil
	}
	app2 := startSkillsView(t, api2)
	openGitSourcesTab(t, app2)
	waitExists(t, app2, "id:source-manage-0")
	app2.Press("id:source-manage-0")
	waitExists(t, app2, "id:source-associated-dialog")
	waitExists(t, app2, "text:无法发现来源内容：目录被删 已降级为仅可移除，更新动作不可用。")
	if app2.Exists("id:source-associated-update") || app2.Exists("id:source-associated-force-refresh") {
		t.Fatal("degraded dialog must hide update and force refresh")
	}
	waitExists(t, app2, "text:将移除 1 个链接，涉及 1 条路径")
	waitExists(t, app2, "text:移除 1 个链接")
}

func TestSKILLS16SourceAssociatedWarningsFollowDataAndClose(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "git", ID: "s1", Repo: "https://github.com/acme/skills.git", Ref: new("main"), Label: "repo · main", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: new(1)},
	}
	api := newFakeAPI(state)
	var mu sync.Mutex
	warnings := []string{"来源警告A"}
	api.onPreviewSourceAssociatedUpdate = func(sourceID string) (*domain.SourceAssociatedUpdatePreview, error) {
		mu.Lock()
		ws := append([]string{}, warnings...)
		mu.Unlock()
		return &domain.SourceAssociatedUpdatePreview{
			Warnings: ws,
			Paths:    []domain.SourceAssociatedUpdatePath{{PathID: "codex", Dir: "/codex", AddCount: 1}},
		}, nil
	}
	api.onPreviewSourceAssociatedRemoval = func(sourceID string) (*domain.SourceAssociatedRemovalPreview, error) {
		return &domain.SourceAssociatedRemovalPreview{Paths: []domain.SourceAssociatedRemovalPath{}}, nil
	}
	api.onUpdateSourceAssociated = func(sourceID string) ([]domain.SkillDistributionReceipt, error) {
		return []domain.SkillDistributionReceipt{{PathID: "codex", SourceID: "s1", Status: domain.SkillDistributionApplied, Applied: []domain.SkillSyncItem{{SkillName: "a"}}}}, nil
	}
	app := startSkillsView(t, api)
	openGitSourcesTab(t, app)
	waitExists(t, app, "id:source-manage-0")
	app.Press("id:source-manage-0")
	waitExists(t, app, "id:source-associated-warning >> text:来源警告A")
	app.Press("id:source-associated-close")
	waitGone(t, app, "id:source-associated-dialog")
	waitGone(t, app, "id:source-associated-warning")

	// 重新打开；更新后后台重读得到空 warnings，旧通知自动关闭。
	app.Press("id:source-manage-0")
	waitExists(t, app, "id:source-associated-warning >> text:来源警告A")
	mu.Lock()
	warnings = nil
	mu.Unlock()
	app.Press("id:source-associated-update")
	waitGone(t, app, "id:source-associated-warning")
}

func TestMCP12PreviewWarningDismissedOnEmptyAndClose(t *testing.T) {
	state := emptyState()
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	state.Document.Config.McpPaths = []domain.McpPathView{
		{ID: "p1", Name: "p1", ConfigPath: "/tmp/p1.json", ConfigPrefix: "mcpServers", PrefixRequired: true, MCPFormatDescription: "通用 JSON"},
	}
	state.Inspection.Mcps = []domain.McpInspection{
		{Name: "alpha", Paths: []domain.McpPathStateInspection{{PathID: "p1", State: domain.PathStatePresent, Detail: "alpha 已存在"}}},
	}
	api := newFakeAPI(state)
	var mu sync.Mutex
	warnings := []string{"预演警告A"}
	api.onPreviewMcpSync = func(input domain.McpSyncInput) (*domain.McpSyncPreview, error) {
		mu.Lock()
		ws := append([]string{}, warnings...)
		mu.Unlock()
		return &domain.McpSyncPreview{Items: []domain.McpSyncPreviewItem{}, FailedCreates: []domain.McpSyncPreviewItem{}, Warnings: ws}, nil
	}
	api.onSyncMcpsToPaths = func(input domain.McpSyncInput) (*domain.McpSyncResult, error) {
		return &domain.McpSyncResult{Applied: []domain.McpSyncItem{}, Removed: []domain.McpSyncItem{}, Failed: []domain.McpSyncItem{}, Warnings: []string{}}, nil
	}
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-sync-open")
	app.Press("id:mcp-sync-open")
	waitExists(t, app, "id:mcp-sync-dialog")
	app.Press("id:mcp-sync-start")
	waitExists(t, app, "id:mcp-sync-warning >> text:预演警告A")
	app.WaitUntil(2*time.Second, func() bool { return app.Enabled("id:mcp-sync-start") })
	app.Press("id:mcp-sync-close")
	waitGone(t, app, "id:mcp-sync-dialog")
	waitGone(t, app, "id:mcp-sync-warning")

	// 新预览为空 warnings 时，旧的预演警告通知关闭。
	app.Press("id:mcp-sync-open")
	waitExists(t, app, "id:mcp-sync-dialog")
	app.Press("id:mcp-sync-start")
	waitExists(t, app, "id:mcp-sync-warning >> text:预演警告A")
	app.WaitUntil(2*time.Second, func() bool { return app.Enabled("id:mcp-sync-start") })
	mu.Lock()
	warnings = nil
	mu.Unlock()
	app.Press("id:mcp-sync-start")
	waitGone(t, app, "id:mcp-sync-warning")
	app.Press("id:mcp-sync-close")
	waitGone(t, app, "id:mcp-sync-dialog")
}

type fakeDialogPort struct{}

func (fakeDialogPort) PickFolder(domain.DialogOptions) (string, bool) { return "", false }
func (fakeDialogPort) PickFile(domain.DialogOptions) (string, bool)   { return "", false }

func TestMCP13RealServiceMatrixSyncWritesAndRemovesConfig(t *testing.T) {
	root := t.TempDir()
	store := domain.NewWorkspaceConfigStoreAt(root)
	configPath := filepath.Join(root, "claude.json")
	yaml := "mcp_paths:\n  claude:\n    config_path: " + configPath + "\n    config_prefix: mcpServers\n    config_type: common\nmcps:\n- name: alpha\n  transport: stdio\n  command: node\n  args:\n  - server.js\n"
	if err := os.WriteFile(store.ConfigPath(), []byte(yaml), 0o666); err != nil {
		t.Fatalf("write config: %v", err)
	}
	svc := domain.NewWorkspaceService(store, &domain.SkillDiscoveryState{}, fakeDialogPort{})
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		notifier := shared.NewNotifier(cx)
		return workspaceTestRoot(notifier, McpView(cx, svc, notifier))
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	waitExists(t, app, "id:mcp-panel")
	waitExists(t, app, "id:mcp-sync-open")
	app.Press("id:mcp-sync-open")
	waitExists(t, app, "id:mcp-sync-matrix")
	waitExists(t, app, "text:已勾选 0 格")
	app.Press("id:mcp-sync-check-alpha-claude")
	waitExists(t, app, "text:已勾选 1 格")
	app.Press("id:mcp-sync-start")
	waitExists(t, app, "id:mcp-sync-confirm-dialog")
	waitExists(t, app, "text:将写入 1 项")
	waitExists(t, app, "text:写入内容")
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:mcp-sync-confirm-dialog")
	app.WaitUntil(3*time.Second, func() bool { return app.Enabled("id:mcp-sync-start") })
	app.WaitUntil(3*time.Second, func() bool {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return false
		}
		text := string(data)
		return containsString(text, `"alpha"`) && containsString(text, `"node"`) && containsString(text, `"server.js"`)
	})
	if !app.Exists("id:mcp-sync-dialog") {
		t.Fatal("sync dialog must stay open after real sync")
	}
	// Uncheck cell and remove through preview confirmation.
	app.Press("id:mcp-sync-check-alpha-claude")
	waitExists(t, app, "text:已勾选 0 格")
	app.Press("id:mcp-sync-start")
	waitExists(t, app, "id:mcp-sync-confirm-dialog")
	waitExists(t, app, "text:将移除 1 项")
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:mcp-sync-confirm-dialog")
	app.WaitUntil(3*time.Second, func() bool {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return false
		}
		return !containsString(string(data), `"alpha"`)
	})
	// After reload, inspection is missing again; cell is selectable and unchecked.
	app.WaitUntil(3*time.Second, func() bool { return app.Enabled("id:mcp-sync-start") })
	if !app.Exists("id:mcp-sync-check-alpha-claude") {
		t.Fatal("matrix should still show selectable cell")
	}
}

func TestSKILLS03OverviewErrorAliasReadOnly(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/sources/s1", Label: "来源一", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: new(1)},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "alias", Name: "alias", Dir: "/alias-skills"}}
	target := "/real/skills"
	owner := "owner"
	state.Inspection.SkillPaths = []domain.SkillPathInspection{{ID: "alias", Name: "alias", DirExists: true, DirState: domain.SkillPathDirAlias, DirStateDetail: "目录是软链接。", DirLink: &domain.SkillDirLinkView{LinkedPathID: &owner, LinkTarget: target}}}
	api := newFakeAPI(state)
	// 摘要随工作区状态返回（2026-12-25 单次扫描）：首次读取扫描失败只带原因，
	// 刷新后带出完整摘要。
	api.onGetWorkspaceState = func(call int) (*domain.WorkspaceState, error) {
		if call == 1 {
			failed := *state
			failed.SkillPathOverviewErr = "读取技能路径目录失败：/alias-skills"
			return &failed, nil
		}
		recovered := *state
		recovered.SkillPathOverviews = []domain.SkillPathOverview{{ID: "alias", Name: "alias", Dir: "/alias-skills", DirExists: true, LinkedPathID: &owner, DirLinkTarget: &target, InstalledCount: 0, PendingCleanupCount: 0, ExternalCount: 0}}
		return &recovered, nil
	}
	api.onGetPathContent = func(pathName string) (*domain.SkillPathContent, error) {
		return &domain.SkillPathContent{Name: pathName, Dir: "/alias-skills", DirExists: true, LinkedPathID: &owner, DirLinkTarget: &target, Links: []domain.SkillLinkAssociation{
			{SkillName: "alpha", DestinationPath: "/alias-skills/alpha", SourcePath: "/sources/s1/alpha", MatchedSourceIDs: []string{"s1"}, State: domain.LinkStateLinked},
		}}, nil
	}
	api.onGetSyncSkillOptions = func(sourceID string) (*domain.SyncSkillOptionsResult, error) {
		return &domain.SyncSkillOptionsResult{Skills: []domain.SyncSkillOption{{Name: "alpha", RelativePath: "alpha", Matched: true}}}, nil
	}
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skill-path-overview-error")
	app.Press("id:skills-refresh")
	waitGone(t, app, "id:skill-path-overview-error")
	waitExists(t, app, "text:落点 /real/skills（归属于技能路径 owner）")
	if !app.Exists("text:查看技能") {
		t.Fatal("alias path action should be 查看技能")
	}
	app.Press("id:skill-path-manage-0")
	waitExists(t, app, "id:skill-manage-dialog")
	waitExists(t, app, "text:该技能路径的目录是软链接，内容由链接另一端负责（归属于技能路径 owner）。这里只读展示，请到所有者路径管理。")
	if app.Exists("id:skill-manage-load-s1") || app.Exists("id:skill-manage-refresh-s1") || app.Exists("id:skill-manage-section-action-s1") ||
		app.Exists("text:加载技能") || app.Exists("text:刷新技能") {
		t.Fatal("source rows must not render load/refresh actions; expanding loads automatically")
	}
	if app.Enabled("id:skill-manage-apply") {
		t.Fatal("alias dialog apply must be disabled")
	}
	app.Press("id:skill-manage-section-header-s1")
	waitExists(t, app, "text:/sources\\/s1\\/alpha/")
	if api.count("GetSyncSkillOptions") != 0 {
		t.Fatal("alias path must not load skills")
	}
	if app.Exists("id:skill-manage-unloaded-remove-alpha") {
		t.Fatal("alias path must not offer remove")
	}
	app.Type("id:skill-manage-search", "zzz")
	waitExists(t, app, "text:没有匹配的技能。")
	if app.Exists("text:/sources\\/s1\\/alpha/") {
		t.Fatal("alias path must filter existing link rows by search")
	}
	app.Clear("id:skill-manage-search")
	waitExists(t, app, "text:/sources\\/s1\\/alpha/")
}

func TestSKILLS03PathTableMergesExternalAndPendingCounts(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillPaths = []domain.SkillPathView{
		{ID: "codex", Name: "codex", Dir: "/codex/skills"},
		{ID: "alias", Name: "alias", Dir: "/alias/skills"},
	}
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/sources/s1", Label: "来源一", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}},
	}
	state.SkillPathOverviews = []domain.SkillPathOverview{
		{ID: "codex", Name: "codex", Dir: "/codex/skills", InstalledCount: 3, ExternalCount: 0, PendingCleanupCount: 0},
		{ID: "alias", Name: "alias", Dir: "/alias/skills", InstalledCount: 0, ExternalCount: 4, PendingCleanupCount: 2},
	}
	api := newFakeAPI(state)
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skill-path-external-pending-codex")
	overflow := app.Find("id:skill-path-external-pending-codex")
	if overflow.Props.Label != "外部/非受管 0 个技能，待清理 0 项" ||
		app.Find("id:skill-path-external-codex").Text != "0" ||
		app.Find("id:skill-path-pending-codex").Text != "0" ||
		app.Find("id:skill-path-overflow-slash-codex").Text != "/" {
		t.Fatalf("zero counts must render 0/0: label=%q", overflow.Props.Label)
	}
}

func TestSKILLS12SourceSectionLoadErrorAndRetry(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "s1", RootPath: "/sources/s1", Label: "来源一", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}},
	}
	state.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "codex", Name: "codex", Dir: "/codex"}}
	api := newFakeAPI(state)
	api.onGetPathContent = func(pathName string) (*domain.SkillPathContent, error) {
		return &domain.SkillPathContent{Name: pathName, Dir: "/codex", Links: []domain.SkillLinkAssociation{}}, nil
	}
	optionsCalls := 0
	api.onGetSyncSkillOptions = func(sourceID string) (*domain.SyncSkillOptionsResult, error) {
		optionsCalls++
		if optionsCalls == 1 {
			return nil, errString("来源读不了")
		}
		return &domain.SyncSkillOptionsResult{Skills: []domain.SyncSkillOption{{Name: "alpha", RelativePath: "alpha", Matched: true}}}, nil
	}
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skill-path-manage-0")
	app.WaitUntil(3*time.Second, func() bool { return app.Enabled("id:skill-path-manage-0") })
	app.Press("id:skill-path-manage-0")
	waitExists(t, app, "id:skill-manage-dialog")
	dialogID := app.Find("id:skill-manage-dialog").ID
	app.Press("id:skill-manage-section-header-s1")
	waitExists(t, app, "text:来源读不了")
	if app.Find("id:skill-manage-dialog").ID != dialogID {
		t.Fatal("expanding a source section must not remount the manage dialog")
	}
	waitExists(t, app, "text:重试")
	app.Press("id:skill-manage-retry-s1")
	waitExists(t, app, "id:skill-manage-skill-s1-alpha")
	if app.Find("id:skill-manage-dialog").ID != dialogID {
		t.Fatal("loading source skills must not remount the manage dialog")
	}
	if api.count("GetSyncSkillOptions") != 2 {
		t.Fatalf("GetSkillSyncOptions calls = %d", api.count("GetSyncSkillOptions"))
	}
}

func TestWS05ActionLockAndBackgroundReload(t *testing.T) {
	api := newFakeAPI(emptyState())
	api.onGetSkillPathPresets = func() ([]domain.SkillPathPreset, error) { return nil, nil }
	entered := make(chan struct{})
	release := make(chan struct{})
	api.onCreateSkillPath = func(name, dir, agent string) (*domain.WorkspacePathMutationResult, error) {
		close(entered)
		<-release
		return &domain.WorkspacePathMutationResult{PathID: name}, nil
	}
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skills-paths-table-header")
	initialLoads := api.count("GetWorkspaceState")
	app.Press("id:skills-add-path")
	waitExists(t, app, "id:skill-path-dialog")
	app.Type("id:skill-path-name", "mine")
	app.Type("id:skill-path-dir", "/tmp/mine")
	app.Press("id:skill-path-submit")
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not start")
	}
	// Page lock disables the page refresh while the action runs.
	if app.Enabled("id:skills-refresh") {
		t.Fatal("refresh should be disabled while action runs")
	}
	close(release)
	waitGone(t, app, "id:skill-path-dialog")
	app.WaitUntil(3*time.Second, func() bool { return api.count("GetWorkspaceState") > initialLoads })
	app.WaitUntil(3*time.Second, func() bool { return app.Enabled("id:skills-refresh") })
	if app.Exists("id:skills-loading") {
		t.Fatal("background reload must not show page loading")
	}
}

func TestMCPPathMCPColumnShowsOnlyExistingEntries(t *testing.T) {
	state := emptyState()
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
		{Name: "beta", Transport: domain.TransportHTTP, URL: new("https://beta.example.com"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	state.Document.Config.McpPaths = []domain.McpPathView{
		{ID: "p1", Name: "p1", ConfigPath: "/tmp/p1.json", ConfigPrefix: "mcpServers", PrefixRequired: true},
		{ID: "p2", Name: "p2", ConfigPath: "/tmp/p2.json", ConfigPrefix: "mcpServers", PrefixRequired: true},
	}
	state.Inspection.McpPaths = []domain.McpPathInspection{
		{PathID: "p1", State: domain.PathStatePresent, Entries: []domain.McpPathEntryInspection{
			{Name: "alpha", Managed: true, Detail: "目标配置里已经存在同名条目。"},
			{Name: "manual-sse", Managed: false, Detail: "该条目不在 Reins 登记里，非受管。"},
		}},
		{PathID: "p2", State: domain.PathStateError, Detail: "读取目标配置失败：磁盘坏", Entries: []domain.McpPathEntryInspection{}},
	}
	api := newFakeAPI(state)
	app := startMcpView(t, api)
	waitExists(t, app, "id:mcp-path-mcp-0")
	// p1 只展示已存在的条目：alpha 受管、manual-sse 非受管；未写入的 beta 不展示。
	waitExists(t, app, "id:mcp-path-entries-0")
	waitExists(t, app, "id:mcp-state-alpha-p1")
	waitExists(t, app, "id:mcp-state-unmanaged-manual-sse-p1")
	if app.Exists("id:mcp-state-beta-p1") {
		t.Fatal("missing/unassociated servers must not render in the MCP column")
	}
	if app.Exists("text:已关联") || app.Exists("text:非受管") || app.Exists("text:未关联") {
		t.Fatal("MCP column must convey groups by color only, without text labels")
	}
	// p2 读取失败只显示读取失败，不显示条目。
	waitExists(t, app, "id:mcp-path-failed-1")
	if app.Exists("id:mcp-path-entries-1") {
		t.Fatal("failed path must not render entry pills")
	}
	// 服务表不再显示 MCP 路径列。
	openMcpServers(t, app)
	waitExists(t, app, "id:mcp-servers-table-header")
	if app.Exists("text:MCP 路径") {
		t.Fatal("MCP servers table must not keep the MCP 路径 column")
	}
	if app.Exists("id:mcp-state-alpha-p1") {
		t.Fatal("inspection pills belong to the path table only")
	}
}
