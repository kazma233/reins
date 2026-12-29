package usage

import (
	"errors"
	"math"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/session"
)

type fakeUsageAPI struct {
	mu      sync.Mutex
	calls   int
	handler func(call int) (session.UsageStats, error)
}

func (f *fakeUsageAPI) GetUsageStats() (session.UsageStats, error) {
	f.mu.Lock()
	f.calls++
	call := f.calls
	handler := f.handler
	f.mu.Unlock()
	if handler == nil {
		return session.UsageStats{}, nil
	}
	return handler(call)
}

func (f *fakeUsageAPI) Calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func (f *fakeUsageAPI) SetHandler(handler func(call int) (session.UsageStats, error)) {
	f.mu.Lock()
	f.handler = handler
	f.mu.Unlock()
}

func testEnvs() []nsgotest.Option {
	return []nsgotest.Option{
		nsgotest.Size(1200, 800),
		nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}),
		nsgotest.WallTime(time.Date(2026, 9, 7, 12, 0, 0, 0, time.Local)),
	}
}

func usageOf(input, output, read, write uint64) session.SessionTokenUsage {
	return session.SessionTokenUsage{
		InputTokens:      input,
		OutputTokens:     output,
		CacheReadTokens:  read,
		CacheWriteTokens: write,
	}
}

func fixtureStats() session.UsageStats {
	codex := session.UsageSourceStats{
		SourceApp: session.SourceCodex,
		Days: []session.UsageDayPoint{
			{Day: "2026-09-05", Usage: usageOf(10, 2, 0, 0)},
			{Day: "2026-09-06", Usage: usageOf(20, 4, 0, 0)},
			{Day: "2026-09-07", Usage: usageOf(30, 6, 0, 0)},
		},
		TodayHours: []session.UsageHourPoint{
			{Hour: 9, Usage: usageOf(12, 3, 0, 0)},
			{Hour: 14, Usage: usageOf(8, 2, 0, 0)},
		},
		ModelDays: []session.UsageModelDayPoint{
			{Model: "gpt-5.3", Day: "2026-09-05", Usage: usageOf(6, 1, 0, 0)},
			{Model: "gpt-5.3", Day: "2026-09-06", Usage: usageOf(12, 2, 0, 0)},
			{Model: "gpt-5.3", Day: "2026-09-07", Usage: usageOf(18, 3, 0, 0)},
		},
		ModelTodayHours: []session.UsageModelHourPoint{
			{Model: "gpt-5.3", Hour: 9, Usage: usageOf(6, 1, 0, 0)},
			{Model: "gpt-5.3", Hour: 14, Usage: usageOf(4, 1, 0, 0)},
		},
	}
	claude := session.UsageSourceStats{
		SourceApp: session.SourceClaudeCode,
		Days: []session.UsageDayPoint{
			{Day: "2026-09-07", Usage: usageOf(20, 0, 0, 0)},
		},
		TodayHours: []session.UsageHourPoint{
			{Hour: 10, Usage: usageOf(7, 1, 0, 0)},
		},
		ModelDays: []session.UsageModelDayPoint{
			{Model: "gpt-5.3", Day: "2026-09-07", Usage: usageOf(16, 0, 0, 0)},
		},
		ModelTodayHours: []session.UsageModelHourPoint{
			{Model: "gpt-5.3", Hour: 10, Usage: usageOf(7, 1, 0, 0)},
		},
	}
	pi := session.UsageSourceStats{
		SourceApp: session.SourcePi,
		Days: []session.UsageDayPoint{
			{Day: "2026-09-06", Usage: usageOf(5, 5, 0, 0)},
		},
	}
	return session.UsageStats{Sources: []session.UsageSourceStats{codex, claude, pi}}
}

func fixtureUpdated() session.UsageStats {
	stats := fixtureStats()
	stats.Sources[0].Days[2].Usage = usageOf(180, 6, 0, 0)
	stats.Sources[0].TodayHours[0].Usage = usageOf(180, 3, 0, 0)
	stats.Sources[0].ModelDays[2].Usage = usageOf(180, 3, 0, 0)
	stats.Sources[0].ModelTodayHours[0].Usage = usageOf(180, 3, 0, 0)
	return stats
}

func startUsage(t *testing.T, api API, prefs *Prefs) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return NewViewWithAPI(cx, api, prefs)
	}, testEnvs()...)
}

func exactText(app *nsgotest.App, want string) bool {
	return slices.Contains(app.Texts(), want)
}

func requiresText(t *testing.T, app *nsgotest.App, want string) {
	t.Helper()
	if !exactText(app, want) {
		t.Fatalf("missing text %q in %q", want, app.Texts())
	}
}

func waitSignal(t *testing.T, ch <-chan struct{}, label string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", label)
	}
}

func TestUSAGE01RefreshErrorAndRetry(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	started2 := make(chan struct{}, 1)
	release2 := make(chan struct{})
	var callsMu sync.Mutex
	api := &fakeUsageAPI{}
	api.SetHandler(func(call int) (session.UsageStats, error) {
		callsMu.Lock()
		defer callsMu.Unlock()
		switch call {
		case 1:
			started <- struct{}{}
			<-release
			return fixtureStats(), nil
		case 2:
			started2 <- struct{}{}
			<-release2
			return session.UsageStats{}, errors.New("统计接口挂了")
		default:
			return fixtureUpdated(), nil
		}
	})
	prefs := NewPrefs()
	app := startUsage(t, api, prefs)

	waitSignal(t, started, "first request")
	if !app.Exists("id:usage-loading") {
		t.Fatal("first load block missing")
	}
	requiresText(t, app, "正在扫描各 agent 的会话用量,首次扫描大体积转录需要一点时间…")
	if app.Exists("id:usage-loading-elapsed") {
		t.Fatal("loading elapsed text must be removed")
	}
	if app.Enabled("id:usage-refresh") {
		t.Fatal("refresh enabled while loading")
	}
	refresh := app.Find("id:usage-refresh")
	if !refresh.Props.Busy || refresh.Props.Label != "刷新中" {
		t.Fatalf("refresh busy=%v label=%q", refresh.Props.Busy, refresh.Props.Label)
	}
	if !app.Exists("id:usage-loading-progress") {
		t.Fatal("progress bar missing")
	}

	app.Advance(250 * time.Millisecond)
	if app.Exists("id:usage-loading-elapsed") {
		t.Fatal("loading elapsed element must not exist")
	}

	close(release)
	app.WaitFor("id:usage-metrics", 2*time.Second)
	app.WaitForGone("id:usage-loading", 2*time.Second)
	if api.Calls() != 1 {
		t.Fatalf("calls after initial load=%d want 1", api.Calls())
	}
	requiresText(t, app, "今日总消耗")
	requiresText(t, app, "33")
	refresh = app.Find("id:usage-refresh")
	if refresh.Props.Busy || refresh.Props.Label != "刷新" || !app.Enabled("id:usage-refresh") {
		t.Fatalf("idle refresh busy=%v label=%q enabled=%v", refresh.Props.Busy, refresh.Props.Label, app.Enabled("id:usage-refresh"))
	}
	idleRefreshWidth := refresh.WindowFrame().Size.Width

	app.Press("id:usage-refresh")
	waitSignal(t, started2, "refresh request")
	busyRefresh := app.Find("id:usage-refresh")
	if !busyRefresh.Props.Busy || app.Enabled("id:usage-refresh") {
		t.Fatal("refresh not busy while loading")
	}
	if got := busyRefresh.WindowFrame().Size.Width; got != idleRefreshWidth {
		t.Fatalf("busy refresh width = %v, want %v kept", got, idleRefreshWidth)
	}
	if !app.Exists("id:usage-metrics") || !exactText(app, "33") {
		t.Fatal("old stats were not retained during refresh")
	}
	close(release2)
	app.WaitFor("text:统计接口挂了", 2*time.Second)
	if api.Calls() != 2 {
		t.Fatalf("calls after refresh failure=%d want 2", api.Calls())
	}
	if !app.Exists("id:usage-metrics") || !exactText(app, "33") || !app.Exists("id:usage-chart") {
		t.Fatal("old stats were not retained after refresh failure")
	}
	if !app.Exists("id:usage-error-retry") {
		t.Fatal("retry button missing")
	}
	if !app.Exists("id:usage-error") {
		t.Fatal("error bar missing")
	}

	app.Press("id:usage-error-retry")
	app.WaitUntil(2*time.Second, func() bool { return exactText(app, "201") })
	if api.Calls() != 3 {
		t.Fatalf("calls after retry=%d want 3", api.Calls())
	}
	if app.Exists("id:usage-error") {
		t.Fatal("error bar remained after successful retry")
	}
	if !app.Exists("id:usage-chart") {
		t.Fatal("chart missing after retry")
	}
}

func TestUSAGE01ErrorFallbackNoPeriod(t *testing.T) {
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) {
		return session.UsageStats{}, errors.New("")
	})
	app := startUsage(t, api, NewPrefs())
	app.WaitFor("id:usage-error", 2*time.Second)
	text := app.Find("text:用量数据加载失败").Text
	if text != "用量数据加载失败" {
		t.Fatalf("fallback error text=%q", text)
	}
	if app.Exists("id:usage-metrics") || app.Exists("id:usage-chart") {
		t.Fatal("metrics or chart rendered without stats")
	}
	if !app.Exists("id:usage-empty") {
		t.Fatal("empty page state missing after failure without stats")
	}
}

func TestUSAGE01ReentryPreservesPrefsAndReloads(t *testing.T) {
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) { return fixtureStats(), nil })
	prefs := NewPrefs()

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		shown := core.NewSignal(cx, true)
		return core.View{
			TestID: "usage-host",
			Style:  core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
			Children: []core.Node{
				core.View{
					TestID: "mode-toggle",
					Role:   core.RoleButton,
					Label:  "切换页面",
					OnPress: func(core.PressEvent) {
						shown.Set(!shown.GetUntracked())
					},
					Style: core.Style{Height: core.Pt(28), Padding: core.Symmetric(0, 10), AlignItems: core.AlignCenter},
					Children: []core.Node{
						core.Text{Content: "切换页面"},
					},
				},
				core.Dynamic(func(cx *core.Scope) core.Node {
					if shown.Get() {
						return NewViewWithAPI(cx, api, prefs)
					}
					return core.View{TestID: "away-view", Children: []core.Node{core.Text{Content: "已离开"}}}
				}),
			},
		}
	}, testEnvs()...)

	app.WaitFor("id:usage-metrics", 2*time.Second)
	app.Press("id:usage-window-7")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:usage-window-7").Props.Selected })
	if prefs.WindowDays != 7 {
		t.Fatalf("window prefs=%d", prefs.WindowDays)
	}
	app.Press("id:usage-source-select")
	app.Press("role:option Codex · 71%")
	if prefs.Source != "codex" || prefs.Model != AllModels {
		t.Fatalf("source prefs=%+v", prefs)
	}
	app.Press("id:usage-model-select")
	app.Press("role:option gpt-5.3 · 100%")
	if prefs.Model != "gpt-5.3" {
		t.Fatalf("model prefs=%+v", prefs)
	}
	app.WaitFor("id:usage-chart-meta", 2*time.Second)
	requiresText(t, app, "仅统计模型 gpt-5.3")
	requiresText(t, app, "42")

	started := make(chan struct{}, 1)
	release := make(chan struct{})
	api.SetHandler(func(call int) (session.UsageStats, error) {
		if call == 1 {
			return fixtureStats(), nil
		}
		started <- struct{}{}
		<-release
		return fixtureUpdated(), nil
	})

	app.Press("id:mode-toggle")
	app.WaitFor("id:away-view", 2*time.Second)
	app.WaitForGone("id:usage-metrics", 2*time.Second)
	app.Press("id:mode-toggle")
	waitSignal(t, started, "reentry load request")
	if !app.Exists("id:usage-loading") {
		t.Fatal("reentry did not rebuild local loading state")
	}
	if app.Exists("id:usage-metrics") {
		t.Fatal("reentry reused old stats before reload")
	}
	close(release)
	app.WaitFor("id:usage-metrics", 2*time.Second)
	if api.Calls() != 2 {
		t.Fatalf("calls after reentry=%d want 2", api.Calls())
	}
	if prefs.WindowDays != 7 || prefs.Source != "codex" || prefs.Model != "gpt-5.3" {
		t.Fatalf("prefs lost across reentry: %+v", prefs)
	}
	if !app.Find("id:usage-window-7").Props.Selected {
		t.Fatal("window preference was not restored")
	}
	requiresText(t, app, "204")
	requiresText(t, app, "仅统计模型 gpt-5.3")
}

func TestUSAGE01ReentryDiscardsInFlightLoad(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	api := &fakeUsageAPI{}
	api.SetHandler(func(call int) (session.UsageStats, error) {
		if call == 1 {
			started <- struct{}{}
			<-release
			return fixtureStats(), nil
		}
		return fixtureStats(), nil
	})
	prefs := NewPrefs()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		shown := core.NewSignal(cx, true)
		return core.View{
			Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
			Children: []core.Node{
				core.View{TestID: "mode-toggle", Role: core.RoleButton, Label: "切换页面", OnPress: func(core.PressEvent) {
					shown.Set(!shown.GetUntracked())
				}, Style: core.Style{Height: core.Pt(28)}, Children: []core.Node{core.Text{Content: "切换页面"}}},
				core.Dynamic(func(cx *core.Scope) core.Node {
					if shown.Get() {
						return NewViewWithAPI(cx, api, prefs)
					}
					return core.Text{Content: "已离开"}
				}),
			},
		}
	}, testEnvs()...)

	waitSignal(t, started, "initial request")
	if !app.Exists("id:usage-loading") {
		t.Fatal("loading block missing")
	}
	app.Press("id:mode-toggle")
	app.WaitForGone("id:usage-loading", 2*time.Second)
	close(release)
	app.Press("id:mode-toggle")
	app.WaitFor("id:usage-metrics", 2*time.Second)
	if api.Calls() != 2 {
		t.Fatalf("calls after reentry=%d want 2", api.Calls())
	}
}

// 模型下拉支持搜索过滤（Searchable）：输入关键字只保留匹配选项，无匹配显示空态文案。
func TestUSAGE03ModelSelectSearchable(t *testing.T) {
	stats := fixtureStats()
	stats.Sources[0].ModelTodayHours = append(stats.Sources[0].ModelTodayHours,
		session.UsageModelHourPoint{Model: "claude-sonnet-4", Hour: 11, Usage: usageOf(8, 1, 0, 0)})
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) { return stats, nil })
	prefs := NewPrefs()
	app := startUsage(t, api, prefs)
	app.WaitFor("id:usage-metrics", 2*time.Second)

	app.Press("id:usage-model-select")
	app.WaitFor("role:textbox", time.Second)
	app.Type("role:textbox", "claude")
	app.WaitUntil(time.Second, func() bool {
		return app.Exists("role:option /claude-sonnet-4/") && !app.Exists("role:option /gpt-5.3/")
	})
	app.Press("role:option /claude-sonnet-4/")
	if prefs.Model != "claude-sonnet-4" {
		t.Fatalf("searched model selection prefs=%+v", prefs)
	}

	app.Press("id:usage-model-select")
	app.WaitFor("role:textbox", time.Second)
	app.Type("role:textbox", "zzz")
	app.WaitUntil(time.Second, func() bool { return app.Exists("text:没有匹配的模型。") })
	if app.Exists("role:option /claude-sonnet-4/") {
		t.Fatal("search query should hide non-matching model options")
	}
	app.Key("Escape")
	app.Settle()
}

func TestUSAGE03FiltersFallbackAndClearFilters(t *testing.T) {
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) { return fixtureStats(), nil })
	prefs := NewPrefs()
	app := startUsage(t, api, prefs)
	app.WaitFor("id:usage-metrics", 2*time.Second)

	app.Press("id:usage-window-7")
	app.WaitUntil(2*time.Second, func() bool { return app.Find("id:usage-window-7").Props.Selected })
	if api.Calls() != 1 {
		t.Fatalf("window switch triggered API calls=%d", api.Calls())
	}
	for _, label := range []string{"Codex · 71%", "Claude Code · 20%", "Pi · 10%"} {
		app.Press("id:usage-source-select")
		if !app.Exists("role:option " + label) {
			t.Fatalf("source option %q missing", label)
		}
		if label != "Pi · 10%" {
			// Close the popup by choosing the first option for labels we only inspect.
			app.Press("role:option 全部")
			if prefs.Model != AllModels {
				t.Fatalf("closing picker changed model: %+v", prefs)
			}
		} else {
			app.Press("role:option Pi · 10%")
		}
	}
	if prefs.Source != "pi" || prefs.Model != AllModels {
		t.Fatalf("source selected prefs=%+v", prefs)
	}
	app.Press("id:usage-source-select")
	app.Press("role:option 全部")
	if prefs.Source != AllSources || prefs.Model != AllModels {
		t.Fatalf("back to all prefs=%+v", prefs)
	}

	// Select a model under all sources.
	app.Press("id:usage-model-select")
	app.Press("role:option gpt-5.3 · 100%")
	if prefs.Model != "gpt-5.3" || prefs.Source != AllSources {
		t.Fatalf("model selected prefs=%+v", prefs)
	}
	requiresText(t, app, "58")
	app.WaitFor("id:usage-chart-meta", 2*time.Second)
	requiresText(t, app, "仅统计模型 gpt-5.3")

	// Source change from all to codex clears the selected model.
	app.Press("id:usage-source-select")
	app.Press("role:option Codex · 71%")
	if prefs.Source != "codex" || prefs.Model != AllModels {
		t.Fatalf("source change reset prefs=%+v", prefs)
	}
	app.WaitForGone("id:usage-chart-meta", 2*time.Second)
	requiresText(t, app, "72")
	app.Press("id:usage-model-select")
	app.Press("role:option gpt-5.3 · 100%")
	if prefs.Source != "codex" || prefs.Model != "gpt-5.3" {
		t.Fatalf("codex model prefs=%+v", prefs)
	}
	requiresText(t, app, "42")
	app.Press("id:usage-source-select")
	app.Press("role:option 全部")
	if prefs.Source != AllSources || prefs.Model != AllModels {
		t.Fatalf("source change to all reset prefs=%+v", prefs)
	}
	app.WaitForGone("id:usage-chart-meta", 2*time.Second)
	requiresText(t, app, "102")

	// Model vanishes while the source stays valid.
	app.Press("id:usage-source-select")
	app.Press("role:option Codex · 71%")
	app.Press("id:usage-model-select")
	app.Press("role:option gpt-5.3 · 100%")
	if prefs.Model != "gpt-5.3" {
		t.Fatalf("prepare model prefs=%+v", prefs)
	}
	noModels := fixtureStats()
	noModels.Sources[0].ModelDays = nil
	noModels.Sources[0].ModelTodayHours = nil
	api.SetHandler(func(int) (session.UsageStats, error) { return noModels, nil })
	app.Press("id:usage-refresh")
	app.WaitUntil(2*time.Second, func() bool {
		return !app.Exists("id:usage-chart-meta") && exactText(app, "72")
	})
	if prefs.Source != "codex" || prefs.Model != AllModels {
		t.Fatalf("model fallback prefs=%+v", prefs)
	}

	// Source vanishes: falls back to all and clears the model.
	app.Press("id:usage-model-select")
	app.Press("role:option 全部")
	app.Press("id:usage-source-select")
	app.Press("role:option Codex · 71%")
	if prefs.Source != "codex" {
		t.Fatalf("prepare source prefs=%+v", prefs)
	}
	onlyPi := fixtureStats()
	onlyPi.Sources = onlyPi.Sources[2:]
	api.SetHandler(func(int) (session.UsageStats, error) { return onlyPi, nil })
	app.Press("id:usage-refresh")
	app.WaitUntil(2*time.Second, func() bool { return exactText(app, "10") })
	if prefs.Source != AllSources || prefs.Model != AllModels {
		t.Fatalf("source fallback prefs=%+v", prefs)
	}
	app.Press("id:usage-source-select")
	if !app.Exists("role:option Pi · 100%") {
		t.Fatal("remaining source option missing after fallback")
	}
	app.Key("escape")
}

func TestUSAGE02WindowsAndMetricsCards(t *testing.T) {
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) { return fixtureStats(), nil })
	prefs := NewPrefs()
	app := startUsage(t, api, prefs)
	app.WaitFor("id:usage-metrics", 2*time.Second)

	if !app.Find("id:usage-window-1").Props.Selected {
		t.Fatal("today window is not selected by default")
	}
	if !app.Exists("label:选择 Agent 工具") || !app.Exists("label:选择模型") || !app.Exists("label:时间窗口") {
		t.Fatalf("toolbar accessible labels missing: %+v", app.Texts())
	}
	requiresText(t, app, "今日总消耗")
	requiresText(t, app, "33")
	if app.Exists("id:usage-metric-daily") {
		t.Fatal("daily average card rendered in today mode")
	}
	if !app.Exists("id:usage-metric-cache-rate") {
		t.Fatal("cache hit rate card missing")
	}
	requiresText(t, app, "缓存读 / (输入 + 缓存读)")
	if !exactText(app, "各 Agent 每小时消耗") {
		t.Fatalf("today chart title missing: %q", app.Texts())
	}

	windows := []struct {
		id    string
		label string
	}{
		{"usage-window-7", "7 天总消耗"},
		{"usage-window-30", "30 天总消耗"},
		{"usage-window-90", "90 天总消耗"},
		{"usage-window-0", "累计总消耗"},
	}
	for _, tc := range windows {
		app.Press("id:" + tc.id)
		app.WaitUntil(2*time.Second, func() bool { return app.Find("id:" + tc.id).Props.Selected })
		requiresText(t, app, tc.label)
		requiresText(t, app, "日均消耗")
		requiresText(t, app, "按 3 个自然日平均")
		requiresText(t, app, "102")
		requiresText(t, app, "34")
		if !exactText(app, "各 Agent 每日消耗") {
			t.Fatalf("window chart title missing at %s: %q", tc.id, app.Texts())
		}
		if api.Calls() != 1 {
			t.Fatalf("window switch %s called API %d times", tc.id, api.Calls())
		}
	}
}

func TestUSAGE04MetricsCompositionAndHitRate(t *testing.T) {
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) { return fixtureStats(), nil })
	app := startUsage(t, api, NewPrefs())
	app.WaitFor("id:usage-metrics", 2*time.Second)

	if got := app.Find("id:usage-composition").Props.Label; got != "输入 27，输出 6，缓存读 0，缓存写 0" {
		t.Fatalf("composition aria=%q", got)
	}
	for _, text := range []string{"输入", "输出", "缓存读", "缓存写", "27", "6", "0"} {
		requiresText(t, app, text)
	}
	if got := app.Find("id:usage-metric-cache-rate-value").Text; got != "0%" {
		t.Fatalf("cache rate=%q", got)
	}

	// Zero prompt side renders an em dash.
	onlyOutput := session.UsageStats{Sources: []session.UsageSourceStats{
		{
			SourceApp: session.SourcePi,
			TodayHours: []session.UsageHourPoint{
				{Hour: 1, Usage: usageOf(0, 5, 0, 0)},
			},
		},
	}}
	api.SetHandler(func(int) (session.UsageStats, error) { return onlyOutput, nil })
	app.Press("id:usage-refresh")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Find("id:usage-metric-cache-rate-value").Text == "—"
	})
	if got := app.Find("id:usage-metric-total-value").Text; got != "5" {
		t.Fatalf("only-output total=%q", got)
	}

	// Composition shares and labels for non-zero all four buckets.
	full := session.UsageStats{Sources: []session.UsageSourceStats{
		{
			SourceApp: session.SourceCodex,
			TodayHours: []session.UsageHourPoint{
				{Hour: 2, Usage: usageOf(100, 20, 300, 50)},
			},
		},
	}}
	api.SetHandler(func(int) (session.UsageStats, error) { return full, nil })
	app.Press("id:usage-refresh")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Find("id:usage-composition").Props.Label == "输入 100，输出 20，缓存读 300，缓存写 50"
	})
	if got := app.Find("id:usage-metric-cache-rate-value").Text; got != "75%" {
		t.Fatalf("cache rate=%q want 75%%", got)
	}
}

func TestUSAGE05ChartDrawingRulesAndTheme(t *testing.T) {
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) { return fixtureStats(), nil })
	app := startUsage(t, api, NewPrefs())
	app.WaitFor("id:usage-chart", 2*time.Second)

	canvas := app.Find("id:usage-chart")
	if canvas.Drawing == nil {
		t.Fatal("chart canvas has no recorded drawing")
	}
	interactive := app.Find("id:usage-chart-interactive")
	if got := interactive.Props.Label; got != "各 Agent 每小时 token 消耗折线图；聚焦后可用左右方向键查看具体时间点" {
		t.Fatalf("hour aria label=%q", got)
	}
	if interactive.Props.Role != core.RoleImage {
		t.Fatalf("chart role=%v", interactive.Props.Role)
	}

	texts := drawingTexts(canvas)
	for _, label := range []string{"0", "5", "10", "15", "20", "24"} {
		if !slices.Contains(texts, label) {
			t.Fatalf("hour drawing missing label %q in %v", label, texts)
		}
	}
	// Two sources have data today; both have line strokes.
	if got := countColorStrokes(canvas, sourceCoreColor(sourceColor(session.SourceCodex))); got == 0 {
		t.Fatal("codex stroke missing")
	}
	if got := countColorStrokes(canvas, sourceCoreColor(sourceColor(session.SourceClaudeCode))); got == 0 {
		t.Fatal("claude stroke missing")
	}

	// Day window: y labels 0/12.5/25/37.5/50 and x labels MM-DD.
	app.Press("id:usage-window-7")
	app.WaitUntil(2*time.Second, func() bool {
		canvas = app.Find("id:usage-chart")
		return canvas != nil && slices.Contains(drawingTexts(canvas), "09-05")
	})
	canvas = app.Find("id:usage-chart")
	interactive = app.Find("id:usage-chart-interactive")
	if got := interactive.Props.Label; got != "各 Agent 每日 token 消耗折线图；聚焦后可用左右方向键查看具体时间点" {
		t.Fatalf("day aria label=%q", got)
	}
	texts = drawingTexts(canvas)
	for _, label := range []string{"0", "12.5", "25", "37.5", "50", "09-05", "09-06", "09-07"} {
		if !slices.Contains(texts, label) {
			t.Fatalf("day drawing missing label %q in %v", label, texts)
		}
	}
	if lines := dayStrokeGeometry(canvas); len(lines) == 0 {
		t.Fatal("no day polyline found")
	} else {
		for _, line := range lines {
			inner := math.Max(320, float64(canvas.Bounds().Size.Width)) - 76
			if line.firstX != 60 || math.Abs(line.lastX-(60+inner)) > 0.5 {
				t.Fatalf("day line endpoints=(%v,%v) inner=%v", line.firstX, line.lastX, inner)
			}
		}
	}

	// Narrowing the window thins hour tick labels by factors of 24.
	app.Press("id:usage-window-1")
	app.WaitUntil(2*time.Second, func() bool { return exactText(app, "各 Agent 每小时消耗") })
	app.Resize(600, 800)
	app.WaitUntil(2*time.Second, func() bool {
		texts = drawingTexts(app.Find("id:usage-chart"))
		return slices.Contains(texts, "24") && !slices.Contains(texts, "1") && slices.Contains(texts, "2")
	})

	// Theme change redraws the canvas with the dark palette.
	app.Resize(1200, 800)
	app.WaitUntil(2*time.Second, func() bool {
		canvas = app.Find("id:usage-chart")
		return slices.Contains(drawingTexts(canvas), "24")
	})
	lightGrid := firstStrokeColor(app.Find("id:usage-chart"))
	app.SetEnvironment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, Dark: true})
	app.Settle()
	darkCanvas := app.Find("id:usage-chart")
	darkGrid := firstStrokeColor(darkCanvas)
	if lightGrid == darkGrid {
		t.Fatalf("grid color did not follow theme: %v", lightGrid)
	}
}

type strokeLine struct {
	firstX, lastX float64
}

func drawingTexts(v *nsgotest.View) []string {
	texts := make([]string, 0)
	if v == nil || v.Drawing == nil {
		return texts
	}
	for i := range v.Ops {
		op := &v.Ops[i]
		if op.Kind == core.DrawFillText {
			texts = append(texts, v.Drawing.OpText(op))
		}
	}
	return texts
}

func countColorStrokes(v *nsgotest.View, color core.Color) int {
	count := 0
	for _, op := range v.Ops {
		if op.Kind == core.DrawStrokeColor && op.Color == color {
			count++
		}
		if op.Kind == core.DrawStroke {
			// strokes using the current color are counted via the color ops above
		}
	}
	return count
}

func firstStrokeColor(v *nsgotest.View) core.Color {
	var current core.Color
	for _, op := range v.Ops {
		if op.Kind == core.DrawStrokeColor {
			current = op.Color
		}
		if op.Kind == core.DrawStroke {
			return current
		}
	}
	return 0
}

func dayStrokeGeometry(v *nsgotest.View) []strokeLine {
	var out []strokeLine
	var current []float64
	strokeColor := core.Color(0)
	for _, op := range v.Ops {
		switch op.Kind {
		case core.DrawStrokeColor:
			strokeColor = op.Color
		case core.DrawBeginPath:
			current = nil
		case core.DrawMoveTo:
			current = []float64{float64(op.X)}
		case core.DrawLineTo:
			if len(current) == 0 {
				current = []float64{float64(op.X)}
			} else {
				current = append(current, float64(op.X))
			}
		case core.DrawStroke:
			if strokeColor == sourceCoreColor(sourceColor(session.SourceCodex)) ||
				strokeColor == sourceCoreColor(sourceColor(session.SourceClaudeCode)) ||
				strokeColor == sourceCoreColor(sourceColor(session.SourcePi)) {
				if len(current) >= 2 {
					out = append(out, strokeLine{firstX: current[0], lastX: current[len(current)-1]})
				}
			}
			current = nil
		}
	}
	return out
}

func subtreeTexts(v *nsgotest.View) []string {
	out := make([]string, 0)
	var walk func(*nsgotest.View)
	walk = func(node *nsgotest.View) {
		if node == nil {
			return
		}
		if node.Kind == nsgotest.KindText {
			out = append(out, node.Text)
		}
		for _, child := range node.Children {
			walk(child)
		}
	}
	walk(v)
	return out
}

func TestUSAGE06ChartPointerHoverTooltip(t *testing.T) {
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) { return fixtureStats(), nil })
	app := startUsage(t, api, NewPrefs())
	app.WaitFor("id:usage-chart", 2*time.Second)

	plot := app.Find("id:usage-chart-plot")
	plotWidth := float64(plot.Bounds().Size.Width)
	inner := chartInnerWidth(chartViewWidth(plotWidth))
	left := float64(chartPadLeft)

	// Hour mode uses interval membership and a 24-hour axis.
	app.HoverAt("id:usage-chart", core.Point{X: core.Points(left + inner*0.5), Y: 120})
	tooltip := app.Find("id:usage-chart-tooltip")
	texts := subtreeTexts(tooltip)
	if texts[0] != "12:00–13:00" {
		t.Fatalf("hour midpoint tooltip title=%q texts=%v", texts[0], texts)
	}
	if !slices.Contains(texts, "无消耗") || slices.Contains(texts, "合计") {
		t.Fatalf("zero usage tooltip=%v", texts)
	}

	// Bucket 10 = 10:00–11:00 has Claude Code usage today.
	app.HoverAt("id:usage-chart", core.Point{X: core.Points(left + inner*10.5/24), Y: 120})
	tooltip = app.Find("id:usage-chart-tooltip")
	texts = subtreeTexts(tooltip)
	if texts[0] != "10:00–11:00" {
		t.Fatalf("hour bucket 10 title=%q texts=%v", texts[0], texts)
	}
	if !slices.Contains(texts, "Claude Code") || !slices.Contains(texts, "合计") || !slices.Contains(texts, "8") {
		t.Fatalf("bucket 10 tooltip=%v", texts)
	}
	if idxClaude, idxTotal := slices.Index(texts, "Claude Code"), slices.Index(texts, "合计"); idxClaude < 0 || idxTotal < 0 || idxClaude > idxTotal {
		t.Fatalf("tooltip row order=%v", texts)
	}

	// Tooltips stay inside the plot container at both edges.
	app.HoverAt("id:usage-chart", core.Point{X: core.Points(left), Y: 120})
	app.WaitUntil(2*time.Second, func() bool { return app.Exists("id:usage-chart-tooltip") })
	assertTooltipInside(t, app)
	if title := subtreeTexts(app.Find("id:usage-chart-tooltip"))[0]; title != "00:00–1:00" {
		t.Fatalf("left edge hour title=%q", title)
	}
	app.HoverAt("id:usage-chart", core.Point{X: core.Points(left + inner), Y: 120})
	app.WaitUntil(2*time.Second, func() bool { return app.Exists("id:usage-chart-tooltip") })
	assertTooltipInside(t, app)
	if title := subtreeTexts(app.Find("id:usage-chart-tooltip"))[0]; title != "23:00–24:00" {
		t.Fatalf("right edge hour title=%q", title)
	}

	app.HoverOut()
	app.WaitForGone("id:usage-chart-tooltip", 2*time.Second)

	// Day mode uses nearest point rounding.
	app.Press("id:usage-window-7")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Find("id:usage-chart-interactive").Props.Label == chartAriaLabel(false)
	})
	plotWidth = float64(app.Find("id:usage-chart-plot").Bounds().Size.Width)
	inner = chartInnerWidth(chartViewWidth(plotWidth))
	app.HoverAt("id:usage-chart", core.Point{X: core.Points(left + inner*0.5), Y: 120})
	tooltip = app.Find("id:usage-chart-tooltip")
	texts = subtreeTexts(tooltip)
	if texts[0] != "2026-09-06" {
		t.Fatalf("day midpoint tooltip=%v", texts)
	}
	if !slices.Contains(texts, "Codex") || !slices.Contains(texts, "24") ||
		!slices.Contains(texts, "Pi") || !slices.Contains(texts, "10") ||
		!slices.Contains(texts, "合计") || !slices.Contains(texts, "34") {
		t.Fatalf("day midpoint rows=%v", texts)
	}
	if slices.Index(texts, "Codex") > slices.Index(texts, "Pi") {
		t.Fatalf("day midpoint rows not descending: %v", texts)
	}
	app.HoverAt("id:usage-chart", core.Point{X: core.Points(left + inner), Y: 120})
	tooltip = app.Find("id:usage-chart-tooltip")
	texts = subtreeTexts(tooltip)
	if texts[0] != "2026-09-07" {
		t.Fatalf("day right tooltip title=%q", texts[0])
	}
	if !slices.Contains(texts, "Codex") || !slices.Contains(texts, "36") ||
		!slices.Contains(texts, "Claude Code") || !slices.Contains(texts, "20") ||
		!slices.Contains(texts, "合计") || !slices.Contains(texts, "56") {
		t.Fatalf("day right tooltip=%v", texts)
	}
	if slices.Index(texts, "Codex") > slices.Index(texts, "Claude Code") {
		t.Fatalf("day tooltip rows not descending: %v", texts)
	}
	assertTooltipInside(t, app)
}

func assertTooltipInside(t *testing.T, app *nsgotest.App) {
	t.Helper()
	tooltipView := app.Find("id:usage-chart-tooltip")
	tooltip := tooltipView.WindowFrame()
	layout := tooltipView.Bounds()
	plotView := app.Find("id:usage-chart-plot")
	plot := plotView.WindowFrame()
	if tooltip.Origin.X < plot.Origin.X-0.5 || tooltip.Origin.X+tooltip.Size.Width > plot.Origin.X+plot.Size.Width+0.5 {
		t.Fatalf("tooltip frame %+v (layout %+v) outside plot %+v", tooltip, layout, plot)
	}
	if layout.Origin.X < plot.Origin.X-0.5 || layout.Origin.X+layout.Size.Width > plot.Origin.X+plot.Size.Width+0.5 {
		t.Fatalf("tooltip layout %+v outside plot %+v", layout, plot)
	}
}

func TestUSAGE07ChartKeyboardAndAccessibility(t *testing.T) {
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) { return fixtureStats(), nil })
	app := startUsage(t, api, NewPrefs())
	app.WaitFor("id:usage-chart", 2*time.Second)

	app.Press("id:usage-window-7")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Find("id:usage-chart-interactive").Props.Label == "各 Agent 每日 token 消耗折线图；聚焦后可用左右方向键查看具体时间点"
	})
	chart := app.Find("id:usage-chart-interactive")
	if chart.Props.Role != core.RoleImage || chart.Props.Label != "各 Agent 每日 token 消耗折线图；聚焦后可用左右方向键查看具体时间点" {
		t.Fatalf("chart a11y role=%v label=%q", chart.Props.Role, chart.Props.Label)
	}
	if !chart.Props.Focusable || chart.Props.Accessible != core.AccessibleYes {
		t.Fatalf("chart focusable=%v accessible=%v", chart.Props.Focusable, chart.Props.Accessible)
	}

	app.Focus("id:usage-chart")
	if !app.Find("id:usage-chart-interactive").Focused {
		t.Fatal("focus did not reach the chart wrapper")
	}
	tooltip := app.Find("id:usage-chart-tooltip")
	if tooltip.Props.Role != core.RoleStatus || tooltip.Props.LiveRegion != core.LiveRegionPolite || tooltip.Props.PointerEvents != core.PointerEventsNone {
		t.Fatalf("tooltip a11y props role=%v live=%v pointer=%v", tooltip.Props.Role, tooltip.Props.LiveRegion, tooltip.Props.PointerEvents)
	}
	if title := subtreeTexts(tooltip)[0]; title != "2026-09-07" {
		t.Fatalf("focus initial title=%q", title)
	}

	steps := []struct {
		key   string
		title string
	}{
		{"left", "2026-09-06"},
		{"left", "2026-09-05"},
		{"left", "2026-09-05"},
		{"right", "2026-09-06"},
		{"home", "2026-09-05"},
		{"end", "2026-09-07"},
	}
	for _, step := range steps {
		app.Key(step.key)
		tooltip = app.Find("id:usage-chart-tooltip")
		if got := subtreeTexts(tooltip)[0]; got != step.title {
			t.Fatalf("after %s title=%q want %q", step.key, got, step.title)
		}
	}

	app.Key("escape")
	app.WaitForGone("id:usage-chart-tooltip", 2*time.Second)
	app.Key("left")
	tooltip = app.Find("id:usage-chart-tooltip")
	if got := subtreeTexts(tooltip)[0]; got != "2026-09-06" {
		t.Fatalf("arrow without hover title=%q", got)
	}

	app.Focus("id:usage-refresh")
	app.WaitForGone("id:usage-chart-tooltip", 2*time.Second)

	// Axis change clears hover state.
	app.Focus("id:usage-chart")
	app.WaitFor("id:usage-chart-tooltip", 2*time.Second)
	app.Press("id:usage-window-1")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Find("id:usage-chart-interactive").Props.Label == "各 Agent 每小时 token 消耗折线图；聚焦后可用左右方向键查看具体时间点"
	})
	app.WaitForGone("id:usage-chart-tooltip", 2*time.Second)
	app.Focus("id:usage-chart")
	app.WaitFor("id:usage-chart-tooltip", 2*time.Second)
	if title := subtreeTexts(app.Find("id:usage-chart-tooltip"))[0]; title != "23:00–24:00" {
		t.Fatalf("today focus last title=%q", title)
	}
}

func TestUSAGE05SinglePointChartAndZeroSources(t *testing.T) {
	stats := session.UsageStats{Sources: []session.UsageSourceStats{
		{
			SourceApp: session.SourceCodex,
			Days:      []session.UsageDayPoint{{Day: "2026-09-07", Usage: usageOf(10, 0, 0, 0)}},
		},
		{
			SourceApp: session.SourceClaudeCode,
			Days:      []session.UsageDayPoint{{Day: "2026-09-07", Usage: usageOf(20, 0, 0, 0)}},
		},
		{
			SourceApp: session.SourcePi,
			Days:      []session.UsageDayPoint{{Day: "2026-09-07", Usage: usageOf(0, 0, 0, 0)}},
		},
	}}
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) { return stats, nil })
	app := startUsage(t, api, NewPrefs())
	app.WaitFor("id:usage-metrics", 2*time.Second)
	app.Press("id:usage-window-0")
	app.WaitUntil(2*time.Second, func() bool {
		return app.Exists("id:usage-chart") && slices.Contains(drawingTexts(app.Find("id:usage-chart")), "09-07")
	})
	canvas := app.Find("id:usage-chart")
	arcs := filledArcs(canvas, 3.5)
	if len(arcs) != 2 {
		t.Fatalf("single point dots=%d want 2 (zero source omitted): %+v", len(arcs), arcs)
	}
	plotWidth := float64(app.Find("id:usage-chart-plot").Bounds().Size.Width)
	inner := chartInnerWidth(chartViewWidth(plotWidth))
	for _, arc := range arcs {
		if math.Abs(arc.x-(60+inner/2)) > 0.5 {
			t.Fatalf("single point arc x=%v want %v", arc.x, 60+inner/2)
		}
	}
	if got := countColorStrokes(canvas, sourceCoreColor(sourceColor(session.SourceCodex))); got != 0 {
		t.Fatalf("single point axis drew a line stroke for codex: %d", got)
	}

	app.Focus("id:usage-chart")
	app.WaitFor("id:usage-chart-tooltip", 2*time.Second)
	if title := subtreeTexts(app.Find("id:usage-chart-tooltip"))[0]; title != "2026-09-07" {
		t.Fatalf("single point hover title=%q", title)
	}
	if got := len(filledArcs(app.Find("id:usage-chart"), 3.5)); got != 2 {
		t.Fatalf("hover duplicated single point dots: %d", got)
	}
}

type filledArc struct{ x, y, r float64 }

func filledArcs(v *nsgotest.View, radius float64) []filledArc {
	var out []filledArc
	for _, op := range v.Ops {
		if op.Kind == core.DrawArc && math.Abs(float64(op.R())-radius) < 0.01 {
			out = append(out, filledArc{x: float64(op.X), y: float64(op.Y), r: float64(op.R())})
		}
	}
	return out
}

func TestUSAGE08EmptyStatesAndClearFilters(t *testing.T) {
	// Stats exist, but the current window has no usage.
	oldOnly := session.UsageStats{Sources: []session.UsageSourceStats{
		{
			SourceApp: session.SourceCodex,
			Days:      []session.UsageDayPoint{{Day: "2026-08-01", Usage: usageOf(10, 0, 0, 0)}},
		},
	}}
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) { return oldOnly, nil })
	app := startUsage(t, api, NewPrefs())
	app.WaitFor("id:usage-metrics", 2*time.Second)
	if !app.Exists("id:usage-chart-empty") {
		t.Fatal("empty chart window state missing")
	}
	requiresText(t, app, "暂无用量数据")
	if app.Exists("id:usage-chart") {
		t.Fatal("chart rendered for a window with no usage")
	}
	if app.Exists("id:usage-clear-filters") {
		t.Fatal("clear filters shown when there is no usage at all")
	}
	if got := app.Find("id:usage-metric-cache-rate-value").Text; got != "—" {
		t.Fatalf("zero prompt hit rate=%q", got)
	}
	app.Press("id:usage-window-0")
	app.WaitUntil(2*time.Second, func() bool { return app.Exists("id:usage-chart") })
	if exactText(app, "累计总消耗") == false {
		t.Fatal("all window total label missing")
	}
	app.Press("id:usage-window-1")
	app.WaitFor("id:usage-chart-empty", 2*time.Second)

	// Active filters with no points in the chart: synthetic model slice outside
	// the hour axis (defensive branch, backend emits 0..23).
	defensive := session.UsageStats{Sources: []session.UsageSourceStats{
		{
			SourceApp:       session.SourceCodex,
			TodayHours:      []session.UsageHourPoint{{Hour: 9, Usage: usageOf(10, 0, 0, 0)}},
			ModelTodayHours: []session.UsageModelHourPoint{{Model: "gpt-5.3", Hour: 99, Usage: usageOf(5, 0, 0, 0)}},
		},
	}}
	api.SetHandler(func(int) (session.UsageStats, error) { return defensive, nil })
	prefs := NewPrefs()
	app2 := startUsage(t, api, prefs)
	app2.WaitFor("id:usage-metrics", 2*time.Second)
	app2.Press("id:usage-source-select")
	app2.Press("role:option Codex · 100%")
	app2.Press("id:usage-model-select")
	app2.Press("role:option gpt-5.3 · 100%")
	if prefs.Source != "codex" || prefs.Model != "gpt-5.3" {
		t.Fatalf("defensive prefs=%+v", prefs)
	}
	app2.WaitFor("id:usage-filtered-empty", 2*time.Second)
	requiresText(t, app2, "当前筛选条件下没有消耗数据")
	if !app2.Exists("id:usage-clear-filters") {
		t.Fatal("clear filters missing with active filters")
	}
	app2.Press("id:usage-clear-filters")
	app2.WaitUntil(2*time.Second, func() bool { return app2.Exists("id:usage-chart") })
	if prefs.Source != AllSources || prefs.Model != AllModels {
		t.Fatalf("clear filters prefs=%+v", prefs)
	}
	if app2.Exists("id:usage-filtered-empty") {
		t.Fatal("filtered empty state remained after clear filters")
	}
}

func TestUSAGE10ViewWrapperNilServiceFallsBack(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View(cx, nil, nil)
	}, testEnvs()...)
	app.WaitFor("id:usage-error", 2*time.Second)
	if got := app.Find("text:用量数据加载失败").Text; got != "用量数据加载失败" {
		t.Fatalf("fallback text=%q", got)
	}
	if !app.Exists("id:usage-empty") {
		t.Fatal("empty state missing")
	}
}
