package workspace

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

func syncTestSource(id, description string, fetchedAt *int64, associated int) domain.SkillSourceConfigView {
	return domain.SkillSourceConfigView{
		Type: "git", ID: id, Repo: "https://github.com/acme/" + id + ".git", Ref: new("main"),
		Description: new(description), Label: description + " · main",
		IncludeNamePatterns: []string{}, IncludePathPatterns: []string{},
		LastFetchedAt: fetchedAt, AssociatedPathCount: new(associated),
	}
}

func stateWithGlobalSync(state *domain.WorkspaceState, fetchedAt int64) *domain.WorkspaceState {
	copied := *state
	document := *state.Document
	config := *state.Document.Config
	config.SkillSources = append([]domain.SkillSourceConfigView(nil), state.Document.Config.SkillSources...)
	document.Config = &config
	copied.Document = &document
	copied.SkillSourcesLastFetchedAt = &fetchedAt
	return &copied
}

// 进入 Skills 顶层页时按全局拉取时间检查：从未拉取或满 12 小时后台触发全局
// 拉取；首页「管理来源」按钮在拉取中显示四边跑马灯边框，完成后恢复并给出汇总通知。
func TestSKILLS20SkillsEntryAutoSyncDueAndHomeMarquee(t *testing.T) {
	old := testClockBase.Add(-24 * time.Hour).UnixMilli()
	newTs := testClockBase.UnixMilli()
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		syncTestSource("s1", "来源一", &old, 1),
		syncTestSource("s2", "来源二", &old, 1),
	}
	api := newFakeAPI(state)
	started := make(chan struct{})
	release := make(chan struct{})
	var startOnce sync.Once
	api.onSyncSkillSources = func(force bool) (*domain.SkillSourceSyncResult, error) {
		startOnce.Do(func() { close(started) })
		<-release
		api.setState(stateWithGlobalSync(state, newTs))
		return &domain.SkillSourceSyncResult{
			Refreshed: true, FetchedAt: &newTs, Failed: []domain.SkillSourceSyncFailure{},
		}, nil
	}
	app := startSkillsView(t, api)
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("进入 Skills 顶层页应自动触发全局拉取")
	}
	if args := api.args("SyncSkillSources"); len(args) != 1 || args[0] != false {
		t.Fatalf("自动拉取应传 force=false：%#v", args)
	}
	waitExists(t, app, "id:skills-open-sources-border-marquee")
	if !app.Enabled("id:skills-open-sources") {
		t.Fatal("拉取中不应禁用首页「管理来源」入口")
	}
	if app.Exists("id:skills-open-sources-border-warning") {
		t.Fatal("拉取中不应同时显示警告边框")
	}
	// 跑马灯确实在动：彩色虚线的绘制几何随帧推进（颜色与位置都变化）。
	marqueeSignature := func() string {
		canvas := app.Find("id:skills-open-sources-border-marquee")
		var b strings.Builder
		for i := range canvas.Drawing.Ops {
			op := &canvas.Drawing.Ops[i]
			fmt.Fprintf(&b, "%d:%x:%v;", op.Kind, uint64(op.Color), op.W)
		}
		return b.String()
	}
	first := marqueeSignature()
	app.Advance(200 * time.Millisecond)
	second := marqueeSignature()
	if first == second {
		t.Fatalf("跑马灯应滚动：绘制未变化")
	}

	close(release)
	waitExists(t, app, "id:skills-sources-sync")
	waitExists(t, app, "id:skills-sources-sync >> text:Skills 源更新完成：成功更新 2 个来源。")
	waitGone(t, app, "id:skills-open-sources-border-marquee")
	app.WaitUntil(2*time.Second, func() bool {
		return !app.Exists("id:skills-open-sources-border-marquee") && !app.Exists("id:skills-open-sources-border-warning")
	})
	if api.count("SyncSkillSources") != 1 {
		t.Fatalf("自动拉取只应触发一次：%d", api.count("SyncSkillSources"))
	}

	// 来源子页页头右侧有全局拉取按钮与全局上次拉取时间。
	openGitSourcesTab(t, app)
	waitExists(t, app, "id:skills-sync-sources")
	if !app.Exists("id:skills-sync-sources >> text:全部拉取") {
		t.Fatal("全局拉取按钮文案应为「全部拉取」")
	}
	waitExists(t, app, "id:skills-sources-last-fetched")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Find("id:skills-sources-last-fetched").Text == "上次拉取："+shared.FormatTimestampValue(newTs)
	})
	if !app.Enabled("id:skills-sync-sources") {
		t.Fatal("全局拉取完成后按钮应恢复可点")
	}
	waitExists(t, app, "id:source-force-update-0")
	waitExists(t, app, "id:source-force-update-1")
	// 后台 reload 已完成一次（初始加载 + 同步完成后读取状态）。
	app.WaitUntil(2*time.Second, func() bool { return api.count("GetWorkspaceState") >= 2 })
	if api.count("GetWorkspaceState") < 2 {
		t.Fatalf("同步完成后应后台重读 workspace state：%d", api.count("GetWorkspaceState"))
	}
}

// 未到期、没有 git 来源或进入 MCP 顶层页时都不触发 Skills 来源自动拉取。
func TestSKILLS20SkillSyncSkippedWhenNotDueOrNoGitOrMcp(t *testing.T) {
	recent := testClockBase.Add(-2 * time.Hour).UnixMilli()
	notDue := emptyState()
	notDue.SkillSourcesLastFetchedAt = &recent
	notDue.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		syncTestSource("s1", "来源一", &recent, 1),
	}
	api := newFakeAPI(notDue)
	app := startSkillsView(t, api)
	waitExists(t, app, "id:skills-paths-table-header")
	app.Settle()
	if api.count("SyncSkillSources") != 0 {
		t.Fatalf("12 小时内不应自动拉取：%d", api.count("SyncSkillSources"))
	}

	localOnly := emptyState()
	localOnly.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		{Type: "local", ID: "local", RootPath: "/local/skills", Label: "/local/skills", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}},
	}
	apiLocal := newFakeAPI(localOnly)
	appLocal := startSkillsView(t, apiLocal)
	openGitSourcesTab(t, appLocal)
	if apiLocal.count("SyncSkillSources") != 0 {
		t.Fatalf("没有 git 来源不应触发全局拉取：%d", apiLocal.count("SyncSkillSources"))
	}
	if appLocal.Enabled("id:skills-sync-sources") {
		t.Fatal("没有 git 来源时全局拉取按钮应禁用")
	}

	stale := emptyState()
	stale.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		syncTestSource("s1", "来源一", nil, 1),
	}
	apiMcp := newFakeAPI(stale)
	appMcp := startMcpView(t, apiMcp)
	waitExists(t, appMcp, "id:mcp-paths-table-header")
	appMcp.Settle()
	if apiMcp.count("SyncSkillSources") != 0 {
		t.Fatalf("进入 MCP 顶层页不应自动拉取 Skills 来源：%d", apiMcp.count("SyncSkillSources"))
	}
}

// 全局拉取（手动 force）期间只禁用来源管理操作（编辑/删除/强制更新），
// 管理关联与它的应用按钮、新增来源、导出 JSON 仍可用；部分失败时失败来源
// 的强制更新按钮转警告态并带错误 Tooltip，状态在首页↔来源子页之间保留。
func TestSKILLS20GlobalSyncLocksSourceManagementFailureAndPersistence(t *testing.T) {
	recent := testClockBase.Add(-time.Hour).UnixMilli()
	newTs := testClockBase.UnixMilli()
	state := emptyState()
	state.SkillSourcesLastFetchedAt = &recent
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		syncTestSource("s1", "来源一", &recent, 1),
		syncTestSource("s2", "来源二", &recent, 1),
		{Type: "local", ID: "local", RootPath: "/local/skills", Label: "本地来源", IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: new(0)},
	}
	api := newFakeAPI(state)
	api.onPreviewSourceAssociatedUpdate = func(sourceID string) (*domain.SourceAssociatedUpdatePreview, error) {
		return &domain.SourceAssociatedUpdatePreview{Paths: []domain.SourceAssociatedUpdatePath{{PathID: "codex", Dir: "/codex", AddCount: 1}}, Warnings: []string{}}, nil
	}
	api.onPreviewSourceAssociatedRemoval = func(sourceID string) (*domain.SourceAssociatedRemovalPreview, error) {
		return &domain.SourceAssociatedRemovalPreview{Paths: []domain.SourceAssociatedRemovalPath{}, Warnings: []string{}}, nil
	}
	started := make(chan struct{})
	release := make(chan struct{})
	var startOnce sync.Once
	api.onSyncSkillSources = func(force bool) (*domain.SkillSourceSyncResult, error) {
		startOnce.Do(func() { close(started) })
		<-release
		api.setState(stateWithGlobalSync(state, newTs))
		return &domain.SkillSourceSyncResult{
			Refreshed: true, FetchedAt: &newTs,
			Failed: []domain.SkillSourceSyncFailure{{SourceID: "s2", Error: "拉取 s2 失败"}},
		}, nil
	}
	app := startSkillsView(t, api)
	openGitSourcesTab(t, app)
	waitExists(t, app, "id:skills-sources-last-fetched")
	if got := app.Find("id:skills-sources-last-fetched").Text; got != "上次拉取："+shared.FormatTimestampValue(recent) {
		t.Fatalf("初始全局上次拉取时间 = %q", got)
	}
	app.Press("id:skills-sync-sources")
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("手动全局拉取未开始")
	}
	if !app.Exists("id:skills-sync-sources >> text:拉取中...") {
		t.Fatal("全局按钮拉取中应显示忙碌文案")
	}
	if api.count("SyncSkillSources") != 1 || api.args("SyncSkillSources")[0] != true {
		t.Fatalf("手动全局拉取应传 force=true：%#v", api.args("SyncSkillSources"))
	}
	// 来源管理操作全部禁用。
	if app.Enabled("id:source-card-edit-0") || app.Enabled("id:source-force-update-0") || app.Enabled("id:source-force-update-1") {
		t.Fatal("拉取中来源编辑与强制更新按钮应禁用")
	}
	// 其他操作不被拉取锁定。
	if !app.Enabled("id:source-manage-0") || !app.Enabled("id:skills-add-source") || !app.Enabled("id:skills-export-json") {
		t.Fatal("拉取中不应禁用管理关联、新增来源或导出 JSON")
	}
	app.Press("id:source-card-0")
	if app.Exists("id:source-edit-dialog") {
		t.Fatal("拉取中点击整行也不应打开来源编辑")
	}
	if api.count("RefreshGitSkillSource") != 0 {
		t.Fatal("拉取中不应发起单来源更新")
	}

	// 管理关联与「开始更新」应用按钮不被拉取禁用。
	app.Press("id:source-manage-0")
	waitExists(t, app, "id:source-associated-dialog")
	waitExists(t, app, "text:将更新 1 条，跳过 0 条")
	if !app.Enabled("id:source-associated-update") {
		t.Fatal("全局拉取中不应禁用管理关联弹窗的开始更新")
	}
	app.Press("id:source-associated-close")
	waitGone(t, app, "id:source-associated-dialog")

	// 返回首页：拉取中首页「管理来源」按钮显示跑马灯边框。
	backToSkillsHome(t, app)
	waitExists(t, app, "id:skills-open-sources-border-marquee")

	close(release)
	// 部分失败汇总警告通知常驻（超过 3 秒仍保留）。
	waitExists(t, app, "id:skills-sources-sync >> text:/Skills 源更新完成：成功 1 个，失败 1 个。/")
	waitExists(t, app, "id:skills-sources-sync >> text:/来源二：拉取 s2 失败/")
	app.Advance(4 * time.Second)
	if !app.Exists("id:skills-sources-sync") {
		t.Fatal("失败汇总警告通知应常驻")
	}
	app.WaitUntil(2*time.Second, func() bool {
		return !app.Exists("id:skills-open-sources-border-marquee") && app.Exists("id:skills-open-sources-border-warning")
	})

	// 首页↔来源子页切换保留失败状态；来源子页显示新的全局时间，失败来源按钮
	// 转警告态，hover 显示错误原因；其余操作恢复可用。
	openGitSourcesTab(t, app)
	app.WaitUntil(2*time.Second, func() bool {
		return app.Find("id:skills-sources-last-fetched").Text == "上次拉取："+shared.FormatTimestampValue(newTs)
	})
	if !app.Enabled("id:skills-sync-sources") || !app.Enabled("id:source-force-update-0") || !app.Enabled("id:source-force-update-1") {
		t.Fatal("拉取完成后来源管理操作应恢复可用")
	}
	if !app.Enabled("id:source-card-edit-0") {
		t.Fatal("拉取完成后编辑应恢复可用")
	}
	waitExists(t, app, "id:source-force-update-border-1-warning")
	if app.Exists("id:source-force-update-border-0-warning") {
		t.Fatal("成功来源的强制更新按钮不应是警告态")
	}
	if app.Exists("id:source-force-update-2") {
		t.Fatal("local 来源不应有强制更新按钮")
	}
	app.Hover("id:source-force-update-1")
	app.Advance(550 * time.Millisecond)
	waitExists(t, app, "id:source-force-update-error-1")
	waitExists(t, app, "id:source-force-update-error-1 >> text:拉取 s2 失败")
	app.HoverOut()
	// 再回首页仍保持警告边框，再进来源子页警告按钮仍在。
	backToSkillsHome(t, app)
	waitExists(t, app, "id:skills-open-sources-border-warning")
	openGitSourcesTab(t, app)
	waitExists(t, app, "id:source-force-update-border-1-warning")
}

// 自动全局拉取失败后首页「管理来源」显示警告边框；切到其他顶层页再回来，
// 新的 Skills 页面会话清空失败状态；全局时间已刷新，不重复自动拉取。
func TestSKILLS20SyncFailureStateClearsAfterLeavingTopLevelTab(t *testing.T) {
	old := testClockBase.Add(-24 * time.Hour).UnixMilli()
	newTs := testClockBase.UnixMilli()
	state := emptyState()
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		syncTestSource("s1", "来源一", &old, 1),
	}
	api := newFakeAPI(state)
	api.onSyncSkillSources = func(force bool) (*domain.SkillSourceSyncResult, error) {
		api.setState(stateWithGlobalSync(state, newTs))
		return &domain.SkillSourceSyncResult{
			Refreshed: true, FetchedAt: &newTs,
			Failed: []domain.SkillSourceSyncFailure{{SourceID: "s1", Error: "远端不可达"}},
		}, nil
	}
	app, switchTo := startWorkspaceModes(t, api, "skills")
	waitExists(t, app, "id:skills-open-sources-border-warning")
	waitExists(t, app, "id:skills-sources-sync")
	app.Press("id:skills-sources-sync-close")
	waitGone(t, app, "id:skills-sources-sync")
	if api.count("SyncSkillSources") != 1 || api.args("SyncSkillSources")[0] != false {
		t.Fatalf("首次进入自动拉取：calls=%d args=%#v", api.count("SyncSkillSources"), api.args("SyncSkillSources"))
	}

	switchTo("mcp")
	waitExists(t, app, "id:mcp-page")
	switchTo("skills")
	waitExists(t, app, "id:skills-paths-table-header")
	app.Settle()
	if app.Exists("id:skills-open-sources-border-warning") || app.Exists("id:skills-open-sources-border-marquee") {
		t.Fatal("切换顶层 tab 后应清空 Skills 来源失败状态")
	}
	openGitSourcesTab(t, app)
	if app.Exists("id:source-force-update-border-0-warning") {
		t.Fatal("重新进入 Skills 后来源强制更新按钮不应保留旧警告态")
	}
	if api.count("SyncSkillSources") != 1 {
		t.Fatalf("全局时间已刷新，重新进入不应再次自动拉取：%d", api.count("SyncSkillSources"))
	}
}

// 单来源「强制更新」只更新该来源，不改全局上次拉取时间、不触发全局拉取；
// 失败后该按钮转警告态并可 hover 看原因，重试成功清掉警告。
func TestSKILLS20PerSourceForceUpdateIsolationAndErrorRetry(t *testing.T) {
	globalTs := testClockBase.Add(-time.Hour).UnixMilli()
	state := emptyState()
	state.SkillSourcesLastFetchedAt = &globalTs
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		syncTestSource("s1", "来源一", &globalTs, 1),
		syncTestSource("s2", "来源二", &globalTs, 1),
	}
	api := newFakeAPI(state)
	started := make(chan struct{})
	release := make(chan struct{})
	var startOnce sync.Once
	api.onRefreshGitSkillSource = func(sourceID string) error {
		startOnce.Do(func() { close(started) })
		<-release
		return nil
	}
	app := startSkillsView(t, api)
	openGitSourcesTab(t, app)
	waitExists(t, app, "id:source-force-update-0")
	waitExists(t, app, "id:skills-sources-last-fetched")
	initialFetchedText := app.Find("id:skills-sources-last-fetched").Text
	initialStateLoads := api.count("GetWorkspaceState")

	app.Press("id:source-force-update-0")
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("单来源强制更新未开始")
	}
	if got := api.args("RefreshGitSkillSource"); len(got) != 1 || got[0] != "s1" {
		t.Fatalf("强制更新参数 = %#v", got)
	}
	if api.count("SyncSkillSources") != 0 {
		t.Fatal("单来源强制更新不能触发全局拉取")
	}
	if app.Enabled("id:skills-sync-sources") || app.Enabled("id:source-force-update-0") || app.Enabled("id:source-card-edit-0") {
		t.Fatal("单来源更新中应禁用全局拉取与该来源自身的编辑/更新")
	}
	if !app.Enabled("id:source-force-update-1") || !app.Enabled("id:source-card-edit-1") {
		t.Fatal("单来源更新中其他 Git 来源的操作不应受影响")
	}
	if !app.Enabled("id:source-manage-0") || !app.Enabled("id:skills-add-source") || !app.Enabled("id:skills-export-json") {
		t.Fatal("单来源更新中不应禁用管理关联、新增来源或导出 JSON")
	}
	if got := app.Find("id:skills-sources-last-fetched").Text; got != initialFetchedText {
		t.Fatalf("单来源更新不应改变全局时间：%q -> %q", initialFetchedText, got)
	}

	close(release)
	waitExists(t, app, "id:skills-source-refresh >> text:来源「来源一」已更新。")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Enabled("id:skills-sync-sources") && app.Enabled("id:source-force-update-1")
	})
	app.WaitUntil(2*time.Second, func() bool { return api.count("GetWorkspaceState") > initialStateLoads })
	if api.count("GetWorkspaceState") <= initialStateLoads {
		t.Fatal("单来源更新成功后应后台重读 workspace state")
	}
	if got := app.Find("id:skills-sources-last-fetched").Text; got != initialFetchedText {
		t.Fatalf("单来源更新完成后全局时间仍不应变化：%q", got)
	}
	if api.count("SyncSkillSources") != 0 {
		t.Fatal("单来源强制更新全程不应触发全局拉取")
	}
	if app.Exists("id:skills-open-sources-border-warning") {
		t.Fatal("成功的单来源更新不应产生警告边框")
	}

	// 失败：按钮警告态 + hover 原因，首页也显示警告边框；重试成功清空。
	api.onRefreshGitSkillSource = func(sourceID string) error {
		return errString("网络断了")
	}
	app.Press("id:source-force-update-1")
	waitExists(t, app, "id:skills-source-refresh >> text:/来源「来源二」更新失败：网络断了/")
	waitExists(t, app, "id:source-force-update-border-1-warning")
	if app.Enabled("id:source-force-update-1") == false {
		t.Fatal("失败后强制更新按钮应可重试")
	}
	app.Hover("id:source-force-update-1")
	app.Advance(550 * time.Millisecond)
	waitExists(t, app, "id:source-force-update-error-1 >> text:网络断了")
	app.HoverOut()

	backToSkillsHome(t, app)
	waitExists(t, app, "id:skills-open-sources-border-warning")
	openGitSourcesTab(t, app)
	api.onRefreshGitSkillSource = func(sourceID string) error { return nil }
	app.Press("id:source-force-update-1")
	waitExists(t, app, "id:skills-source-refresh >> text:来源「来源二」已更新。")
	waitGone(t, app, "id:source-force-update-border-1-warning")
	if got := app.Find("id:skills-sources-last-fetched").Text; got != initialFetchedText {
		t.Fatalf("重试成功后全局时间仍不应变化：%q", got)
	}
	backToSkillsHome(t, app)
	app.WaitUntil(2*time.Second, func() bool { return !app.Exists("id:skills-open-sources-border-warning") })
}

// 全局 Git 拉取期间本地来源不受影响：仍可打开编辑、保存与删除确认。
func TestSKILLS20LocalSourceEditableDuringGitSync(t *testing.T) {
	recent := testClockBase.Add(-time.Hour).UnixMilli()
	state := emptyState()
	state.SkillSourcesLastFetchedAt = &recent
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		syncTestSource("s1", "来源一", &recent, 1),
		{
			Type: "local", ID: "local", RootPath: "/local/skills", Label: "/local/skills",
			Description:         new("本地来源"),
			IncludeNamePatterns: []string{}, IncludePathPatterns: []string{}, AssociatedPathCount: new(1),
		},
	}
	api := newFakeAPI(state)
	api.onDiscoverLocalSkills = func(path string) (*domain.SkillDiscoveryResultView, error) {
		return &domain.SkillDiscoveryResultView{
			DiscoveryID: "d-local", Repo: path, IncludeNamePatterns: []string{}, IncludePathPatterns: []string{},
			Skills: []domain.DiscoveredSkill{}, ExcludedSkills: []domain.DiscoveredSkill{},
		}, nil
	}
	started := make(chan struct{})
	release := make(chan struct{})
	var startOnce, releaseOnce sync.Once
	releasePull := func() { releaseOnce.Do(func() { close(release) }) }
	defer releasePull()
	api.onSyncSkillSources = func(force bool) (*domain.SkillSourceSyncResult, error) {
		startOnce.Do(func() { close(started) })
		<-release
		return &domain.SkillSourceSyncResult{Refreshed: true, FetchedAt: &recent, Failed: []domain.SkillSourceSyncFailure{}}, nil
	}
	app := startSkillsView(t, api)
	openGitSourcesTab(t, app)
	waitExists(t, app, "id:skills-sync-sources")
	app.Press("id:skills-sync-sources")
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("全局拉取未开始")
	}
	if app.Enabled("id:source-card-edit-0") {
		t.Fatal("Git 拉取中 Git 来源编辑应禁用")
	}

	openLocalSourcesTab(t, app)
	waitExists(t, app, "id:source-card-edit-0")
	if !app.Enabled("id:source-card-edit-0") {
		t.Fatal("Git 拉取中本地来源仍应可编辑")
	}
	app.Press("id:source-card-edit-0")
	waitExists(t, app, "id:source-edit-dialog")
	if !app.Exists("id:source-edit-submit >> text:保存") || app.Exists("id:source-edit-submit >> text:保存并同步") {
		t.Fatal("来源编辑主按钮应写「保存」")
	}
	if !app.Enabled("id:source-edit-description") || !app.Enabled("id:source-edit-submit") || !app.Enabled("id:source-edit-delete") {
		t.Fatal("Git 拉取中本地来源编辑弹窗字段与操作应可用")
	}
	app.Clear("id:source-edit-description")
	app.Type("id:source-edit-description", "新的本地来源")
	app.Press("id:source-edit-submit")
	waitGone(t, app, "id:source-edit-dialog")
	updateArgs := api.args("UpdateSkillSource")
	if len(updateArgs) != 1 {
		t.Fatalf("UpdateSkillSource args = %#v", updateArgs)
	}
	input, ok := updateArgs[0].(domain.SkillSourceMutationInput)
	if !ok || input.SourceID != "local" || input.Description == nil || *input.Description != "新的本地来源" {
		t.Fatalf("UpdateSkillSource input = %#v", updateArgs[0])
	}

	// 本地来源删除确认同样不被 Git 拉取禁用。
	app.Press("id:source-card-edit-0")
	waitExists(t, app, "id:source-edit-dialog")
	app.Press("id:source-edit-delete")
	waitExists(t, app, "id:source-delete-dialog")
	if !app.Enabled("id:dialog-confirm") || !app.Enabled("id:dialog-cancel") {
		t.Fatal("Git 拉取中本地来源删除确认按钮应可用")
	}
	app.Press("id:dialog-cancel")
	waitGone(t, app, "id:source-delete-dialog")

	releasePull()
	waitExists(t, app, "id:skills-sources-sync >> text:Skills 源更新完成：成功更新 1 个来源。")
}

// 单来源「更新」只锁定该来源自身；其他 Git 来源仍可编辑、删除确认与发起更新，
// 按钮文案为「更新」。
func TestSKILLS20PerSourceUpdateDoesNotLockOtherGitSources(t *testing.T) {
	recent := testClockBase.Add(-time.Hour).UnixMilli()
	state := emptyState()
	state.SkillSourcesLastFetchedAt = &recent
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		syncTestSource("s1", "来源一", &recent, 1),
		syncTestSource("s2", "来源二", &recent, 1),
	}
	api := newFakeAPI(state)
	api.onDiscoverGitSkills = func(repo string, ref *string, refresh bool) (*domain.SkillDiscoveryResultView, error) {
		return &domain.SkillDiscoveryResultView{
			DiscoveryID: "d-git", Repo: repo, Ref: ref, IncludeNamePatterns: []string{}, IncludePathPatterns: []string{},
			Skills: []domain.DiscoveredSkill{}, ExcludedSkills: []domain.DiscoveredSkill{},
		}, nil
	}
	started := make(chan struct{})
	release := make(chan struct{})
	var startOnce, releaseOnce sync.Once
	releasePull := func() { releaseOnce.Do(func() { close(release) }) }
	defer releasePull()
	api.onRefreshGitSkillSource = func(sourceID string) error {
		if sourceID == "s1" {
			startOnce.Do(func() { close(started) })
			<-release
		}
		return nil
	}
	app := startSkillsView(t, api)
	openGitSourcesTab(t, app)
	waitExists(t, app, "id:source-force-update-0")
	if !app.Exists("id:source-force-update-0 >> text:更新") || app.Exists("id:source-force-update-0 >> text:强制更新") {
		t.Fatal("来源行更新按钮文案应为「更新」")
	}
	app.Press("id:source-force-update-0")
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("单来源更新未开始")
	}
	if app.Enabled("id:source-force-update-0") || app.Enabled("id:source-card-edit-0") {
		t.Fatal("正在更新的来源自身应禁用编辑与更新")
	}
	if app.Exists("id:source-force-update-0 >> text:更新中...") {
		t.Fatal("更新按钮 busy 时只显示转圈，不显示忙碌文案")
	}
	if !app.Enabled("id:source-force-update-1") || !app.Enabled("id:source-card-edit-1") {
		t.Fatal("单来源更新中其他 Git 来源的操作不应受影响")
	}

	// 其他 Git 来源可正常打开编辑弹窗，字段与删除确认可用。
	app.Press("id:source-card-edit-1")
	waitExists(t, app, "id:source-edit-dialog")
	if !app.Enabled("id:source-edit-description") || !app.Enabled("id:source-edit-submit") {
		t.Fatal("其他 Git 来源的编辑字段应可用")
	}
	app.Press("id:source-edit-delete")
	waitExists(t, app, "id:source-delete-dialog")
	if !app.Enabled("id:dialog-confirm") || !app.Enabled("id:dialog-cancel") {
		t.Fatal("其他 Git 来源的删除确认应可用")
	}
	app.Press("id:dialog-cancel")
	waitGone(t, app, "id:source-delete-dialog")

	// 其他 Git 来源可独立发起更新。
	app.Press("id:source-force-update-1")
	waitExists(t, app, "id:skills-source-refresh >> text:来源「来源二」已更新。")
	got := api.args("RefreshGitSkillSource")
	if len(got) != 1 || got[0] != "s2" {
		t.Fatalf("其他来源更新参数 = %#v", got)
	}

	releasePull()
	waitExists(t, app, "id:skills-source-refresh >> text:来源「来源一」已更新。")
}

// 命令级错误：常驻错误通知 + 首页警告边框；随后一次非错误返回（含未刷新）
// 清掉命令级错误，不残留警告边框。
func TestSKILLS20CommandErrorNotificationAndClear(t *testing.T) {
	recent := testClockBase.Add(-time.Hour).UnixMilli()
	state := emptyState()
	state.SkillSourcesLastFetchedAt = &recent
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		syncTestSource("s1", "来源一", &recent, 1),
	}
	api := newFakeAPI(state)
	api.onSyncSkillSources = func(force bool) (*domain.SkillSourceSyncResult, error) {
		return nil, errString("磁盘只读")
	}
	app := startSkillsView(t, api)
	openGitSourcesTab(t, app)
	app.Press("id:skills-sync-sources")
	waitExists(t, app, "id:skills-sources-sync-error >> text:磁盘只读")
	app.Advance(4 * time.Second)
	if !app.Exists("id:skills-sources-sync-error") {
		t.Fatal("命令级错误通知应常驻")
	}
	backToSkillsHome(t, app)
	waitExists(t, app, "id:skills-open-sources-border-warning")

	// 下一次调用未刷新（未到期/并发已被刷新）也清掉旧命令错误。
	api.onSyncSkillSources = func(force bool) (*domain.SkillSourceSyncResult, error) {
		return &domain.SkillSourceSyncResult{Refreshed: false, FetchedAt: &recent, Failed: []domain.SkillSourceSyncFailure{}}, nil
	}
	openGitSourcesTab(t, app)
	app.Press("id:skills-sync-sources")
	app.WaitUntil(2*time.Second, func() bool { return app.Enabled("id:skills-sync-sources") })
	backToSkillsHome(t, app)
	waitGone(t, app, "id:skills-open-sources-border-warning")
}

// 全部失败：成功 0 / 失败 N 汇总警告 + 每个来源警告态；随后全局成功清除所有
// 来源警告。
func TestSKILLS20AllFailedSummaryAndSuccessClearsSourceErrors(t *testing.T) {
	recent := testClockBase.Add(-time.Hour).UnixMilli()
	newTs := testClockBase.UnixMilli()
	state := emptyState()
	state.SkillSourcesLastFetchedAt = &recent
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		syncTestSource("s1", "来源一", &recent, 1),
		syncTestSource("s2", "来源二", &recent, 1),
	}
	api := newFakeAPI(state)
	api.onSyncSkillSources = func(force bool) (*domain.SkillSourceSyncResult, error) {
		api.setState(stateWithGlobalSync(state, newTs))
		return &domain.SkillSourceSyncResult{
			Refreshed: true, FetchedAt: &newTs,
			Failed: []domain.SkillSourceSyncFailure{
				{SourceID: "s1", Error: "拉取 s1 失败"},
				{SourceID: "s2", Error: "拉取 s2 失败"},
			},
		}, nil
	}
	app := startSkillsView(t, api)
	openGitSourcesTab(t, app)
	app.Press("id:skills-sync-sources")
	waitExists(t, app, "id:skills-sources-sync >> text:/成功 0 个，失败 2 个/")
	waitExists(t, app, "id:source-force-update-border-0-warning")
	waitExists(t, app, "id:source-force-update-border-1-warning")

	api.onSyncSkillSources = func(force bool) (*domain.SkillSourceSyncResult, error) {
		return &domain.SkillSourceSyncResult{Refreshed: true, FetchedAt: &newTs, Failed: []domain.SkillSourceSyncFailure{}}, nil
	}
	app.Press("id:skills-sync-sources")
	waitExists(t, app, "id:skills-sources-sync >> text:Skills 源更新完成：成功更新 2 个来源。")
	waitGone(t, app, "id:source-force-update-border-0-warning")
	waitGone(t, app, "id:source-force-update-border-1-warning")
}

// 拉取中新增来源时，汇总成功数按启动时的来源快照计算，不把新来源算进成功数。
func TestSKILLS20SummaryCountsStartSnapshotWhenSourceAddedMidSync(t *testing.T) {
	recent := testClockBase.Add(-time.Hour).UnixMilli()
	newTs := testClockBase.UnixMilli()
	state := emptyState()
	state.SkillSourcesLastFetchedAt = &recent
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		syncTestSource("s1", "来源一", &recent, 1),
	}
	api := newFakeAPI(state)
	started := make(chan struct{})
	release := make(chan struct{})
	var startOnce sync.Once
	api.onSyncSkillSources = func(force bool) (*domain.SkillSourceSyncResult, error) {
		startOnce.Do(func() { close(started) })
		<-release
		return &domain.SkillSourceSyncResult{Refreshed: true, FetchedAt: &newTs, Failed: []domain.SkillSourceSyncFailure{}}, nil
	}
	app := startSkillsView(t, api)
	openGitSourcesTab(t, app)
	app.Press("id:skills-sync-sources")
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("全局拉取未开始")
	}
	// 拉取中新增一个来源（reload 带回新配置）。
	added := stateWithGlobalSync(state, recent)
	config := *added.Document.Config
	config.SkillSources = append(append([]domain.SkillSourceConfigView(nil), config.SkillSources...), syncTestSource("s2", "来源二", &recent, 1))
	added.Document = &domain.WorkspaceConfigDocument{ConfigPath: added.Document.ConfigPath, Exists: true, Config: &config, Validation: added.Document.Validation}
	api.setState(added)
	close(release)
	waitExists(t, app, "id:skills-sources-sync >> text:Skills 源更新完成：成功更新 1 个来源。")
}

// 失败来源被删除后，旧来源错误随配置重读清掉，首页不再保留警告边框。
func TestSKILLS20DeletedFailedSourceClearsStaleError(t *testing.T) {
	recent := testClockBase.Add(-time.Hour).UnixMilli()
	newTs := testClockBase.UnixMilli()
	state := emptyState()
	state.SkillSourcesLastFetchedAt = &recent
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		syncTestSource("s1", "来源一", &recent, 1),
		syncTestSource("s2", "来源二", &recent, 1),
	}
	api := newFakeAPI(state)
	api.onSyncSkillSources = func(force bool) (*domain.SkillSourceSyncResult, error) {
		api.setState(stateWithGlobalSync(state, newTs))
		return &domain.SkillSourceSyncResult{
			Refreshed: true, FetchedAt: &newTs,
			Failed: []domain.SkillSourceSyncFailure{{SourceID: "s2", Error: "拉取 s2 失败"}},
		}, nil
	}
	app := startSkillsView(t, api)
	openGitSourcesTab(t, app)
	app.Press("id:skills-sync-sources")
	waitExists(t, app, "id:source-force-update-border-1-warning")

	// 删除失败来源 s2，重读后只剩 s1。
	api.onDeleteSkillSource = func(id string) (*domain.WorkspaceState, error) {
		next := stateWithGlobalSync(state, newTs)
		config := *next.Document.Config
		config.SkillSources = []domain.SkillSourceConfigView{syncTestSource("s1", "来源一", &recent, 1)}
		next.Document = &domain.WorkspaceConfigDocument{ConfigPath: next.Document.ConfigPath, Exists: true, Config: &config, Validation: next.Document.Validation}
		api.setState(next)
		return next, nil
	}
	app.Press("id:source-card-edit-1")
	waitExists(t, app, "id:source-edit-dialog")
	app.Press("id:source-edit-delete")
	waitExists(t, app, "id:source-delete-dialog")
	app.Press("id:dialog-confirm")
	waitGone(t, app, "id:source-delete-dialog")
	waitGone(t, app, "id:source-force-update-border-1-warning")
	backToSkillsHome(t, app)
	waitGone(t, app, "id:skills-open-sources-border-warning")
}

// reduced motion：拉取中仍显示静态虚线边框，不启动动画，按钮仍可点击。
func TestSKILLS20MarqueeReducedMotionStaticAndClickable(t *testing.T) {
	recent := testClockBase.Add(-time.Hour).UnixMilli()
	state := emptyState()
	state.SkillSourcesLastFetchedAt = &recent
	state.Document.Config.SkillSources = []domain.SkillSourceConfigView{
		syncTestSource("s1", "来源一", &recent, 1),
	}
	api := newFakeAPI(state)
	started := make(chan struct{})
	release := make(chan struct{})
	var startOnce sync.Once
	api.onSyncSkillSources = func(force bool) (*domain.SkillSourceSyncResult, error) {
		startOnce.Do(func() { close(started) })
		<-release
		return &domain.SkillSourceSyncResult{Refreshed: true, FetchedAt: new(int64), Failed: []domain.SkillSourceSyncFailure{}}, nil
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		notifier := shared.NewNotifier(cx)
		return workspaceTestRoot(notifier, NewSkillsViewWithAPI(cx, api, notifier))
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, ReduceMotion: true}))
	openGitSourcesTab(t, app)
	app.Press("id:skills-sync-sources")
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("全局拉取未开始")
	}
	backToSkillsHome(t, app)
	waitExists(t, app, "id:skills-open-sources-border-marquee")
	canvas := app.Find("id:skills-open-sources-border-marquee")
	if canvas.Drawing == nil {
		t.Fatal("静态虚线边框应绘制 Canvas")
	}
	if len(canvas.Drawing.Slots) != 0 {
		t.Fatalf("reduced motion 不应绑定动画参数：%+v", canvas.Drawing.Slots)
	}
	sawStroke := false
	for i := range canvas.Drawing.Ops {
		if canvas.Drawing.Ops[i].Kind == core.DrawStroke {
			sawStroke = true
		}
	}
	if !sawStroke {
		t.Fatalf("reduced motion 仍应画彩虹虚线：ops=%d", len(canvas.Drawing.Ops))
	}
	// Canvas 不接收指针事件，按钮仍可点击进入来源子页。
	app.Press("id:skills-open-sources")
	waitExists(t, app, "id:skills-sources-table-header")
	close(release)
}
