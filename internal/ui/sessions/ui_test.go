package sessions

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/session"
)

type gate struct {
	ch   chan struct{}
	once sync.Once
}

func newGate() *gate  { return &gate{ch: make(chan struct{})} }
func (g *gate) wait() { <-g.ch }
func (g *gate) release() {
	g.once.Do(func() { close(g.ch) })
}

func containsText(app interface{ Texts() []string }, want string) bool {
	for _, text := range app.Texts() {
		if strings.Contains(text, want) {
			return true
		}
	}
	return false
}

func waitForText(t *testing.T, app interface {
	Texts() []string
	WaitUntil(time.Duration, func() bool)
}, want string) {
	t.Helper()
	app.WaitUntil(2*time.Second, func() bool { return containsText(app, want) })
}

func chooseSource(t *testing.T, app *nsgotest.App, index int) {
	t.Helper()
	app.Press("id:sessions-source-select")
	optionID := fmt.Sprintf("id:sessions-source-select-%d", index)
	app.WaitFor(optionID, 2*time.Second)
	app.Press(optionID)
	app.Settle()
}

func TestSESS01DetectSourcesAndLoadStates(t *testing.T) {
	detectGate := newGate()
	listGate := newGate()
	api := immediateFakeAPI()
	api.detect = func() ([]session.SourceStatus, error) {
		detectGate.wait()
		return testSources(), nil
	}
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		listGate.wait()
		items := []session.SessionSummary{
			testSummary(session.SourceCodex, "alpha", "Alpha Session"),
			testSummary(session.SourceCodex, "beta", "Beta Session"),
		}
		return pageOf(items, offset, limit, len(items), nil, false, nil), nil
	}
	app, _ := startSessionsApp(t, api)

	loading := app.Find("id:sessions-sources-loading")
	if loading.Props.Role != core.RoleStatus || loading.Props.Label != "正在检测会话来源" {
		t.Fatalf("loading a11y = role %v label %q", loading.Props.Role, loading.Props.Label)
	}
	if !containsText(app, "正在扫描历史会话") {
		t.Fatalf("loading texts = %v", app.Texts())
	}
	if containsText(app, "已用时") {
		t.Fatalf("loading elapsed text must be removed: %v", app.Texts())
	}
	if app.Exists("id:sessions-list") || app.Exists("id:sessions-list-empty") {
		t.Fatal("list should not render while detecting sources")
	}
	app.Advance(100 * time.Millisecond)
	if len(api.Calls()) != 1 || api.countMethod("ListSessions") != 0 {
		t.Fatalf("calls while detecting = %+v", api.Calls())
	}

	detectGate.release()
	listGate.release()
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	if app.Exists("id:sessions-sources-loading") {
		t.Fatal("loading state still visible after detect")
	}
	call, _ := api.lastCall("ListSessions")
	if call.Source != allSources || call.Offset != 0 || call.Limit != 20 || call.Query != "" || call.Reverse || call.Refresh {
		t.Fatalf("list call = %+v", call)
	}
	if api.countMethod("DetectSources") != 1 || api.countMethod("ListSessions") != 1 {
		t.Fatalf("calls = %+v", api.Calls())
	}
	if !containsText(app, "全部 · 5") {
		t.Fatalf("source label missing: %v", app.Texts())
	}
	if !containsText(app, "Alpha Session") || !containsText(app, "Beta Session") {
		t.Fatalf("cards missing: %v", app.Texts())
	}

	t.Run("detect failure shows error and still loads list", func(t *testing.T) {
		api := immediateFakeAPI()
		retryGate := newGate()
		detectCalls := 0
		api.detect = func() ([]session.SourceStatus, error) {
			detectCalls++
			if detectCalls == 1 {
				return nil, errors.New("探测失败")
			}
			retryGate.wait()
			return testSources(), nil
		}
		app, _ := startSessionsApp(t, api)
		waitForText(t, app, "探测失败")
		waitForText(t, app, "Alpha Session")
		if api.countMethod("ListSessions") == 0 {
			t.Fatal("list load should still run after detect failure")
		}
		app.Press("id:sessions-source-error-retry")
		waitForText(t, app, "正在扫描历史会话")
		retryGate.release()
		app.WaitUntil(2*time.Second, func() bool { return containsText(app, "全部 · 5") })
		app.WaitUntil(2*time.Second, func() bool { return !app.Exists("id:sessions-source-error") })
		if detectCalls != 2 {
			t.Fatalf("detect calls = %d, want 2", detectCalls)
		}
	})

	t.Run("empty error uses fallback message", func(t *testing.T) {
		api := immediateFakeAPI()
		api.detect = func() ([]session.SourceStatus, error) { return nil, errors.New("") }
		app, _ := startSessionsApp(t, api)
		waitForText(t, app, "加载来源失败。")
	})
}

func TestSESS02SourceSwitchAndSameSourceNoop(t *testing.T) {
	codexGate := newGate()
	api := immediateFakeAPI()
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		switch source {
		case allSources:
			items := []session.SessionSummary{
				testSummary(session.SourceCodex, "alpha", "Alpha Session"),
				testSummary(session.SourceClaudeCode, "gamma", "Gamma Session"),
			}
			return pageOf(items, offset, limit, len(items), nil, false, nil), nil
		case string(session.SourceCodex):
			codexGate.wait()
			items := []session.SessionSummary{testSummary(session.SourceCodex, "alpha", "Alpha Session")}
			return pageOf(items, offset, limit, len(items), nil, false, nil), nil
		default:
			items := []session.SessionSummary{testSummary(session.SourceClaudeCode, "gamma", "Gamma Session")}
			return pageOf(items, offset, limit, len(items), nil, false, nil), nil
		}
	}
	app, st := startSessionsApp(t, api)
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	app.WaitFor("id:session-card-claude_code:gamma", 2*time.Second)
	if api.countMethod("ListSessions") != 1 {
		t.Fatalf("initial list calls = %d", api.countMethod("ListSessions"))
	}

	// Selecting the current source is a no-op.
	chooseSource(t, app, 0)
	if api.countMethod("ListSessions") != 1 {
		t.Fatalf("same-source switch should not request: %d", api.countMethod("ListSessions"))
	}
	if !app.Exists("id:session-card-codex:alpha") || !app.Exists("id:session-card-claude_code:gamma") {
		t.Fatal("same-source switch should keep cards")
	}

	// Open a session to retain selected key and overview, then switch source.
	app.Press("id:session-card-codex:alpha")
	app.WaitFor("id:sessions-detail-page", 2*time.Second)
	app.WaitUntil(2*time.Second, func() bool {
		return st.overview.Get() != nil && st.overview.Get().Summary.SourceApp == session.SourceCodex
	})
	app.Press("id:sessions-back")
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	if ls := app.Query("id:session-card-codex:alpha"); len(ls) != 1 {
		t.Fatalf("card query = %d", len(ls))
	}

	// Same-source no-op still keeps selection.
	beforeCalls := api.countMethod("ListSessions")
	chooseSource(t, app, 0)
	if api.countMethod("ListSessions") != beforeCalls || st.selectedKey.Get() != "codex:alpha" || st.overview.Get() == nil {
		t.Fatalf("same-source no-op lost state: calls=%d key=%q", api.countMethod("ListSessions"), st.selectedKey.Get())
	}

	chooseSource(t, app, 1) // codex
	app.WaitUntil(2*time.Second, func() bool { return st.selectedSource.Get() == string(session.SourceCodex) })
	if st.selectedKey.Get() != "" || st.overview.Get() != nil {
		t.Fatal("source switch should clear selected key and overview")
	}
	if st.sessions.Get() != nil && len(st.sessions.Get()) != 0 {
		t.Fatal("source switch should clear sessions before page arrives")
	}
	if !app.Find("id:sessions-refresh").Props.Busy || !containsText(app, "刷新中") {
		t.Fatalf("associated refresh busy state missing after source switch: %v", app.Texts())
	}
	if app.Exists("id:sessions-list-loading") {
		t.Fatal("list top loading status bar must be removed")
	}
	if app.Enabled("id:sessions-source-select") || app.Enabled("id:sessions-refresh") {
		t.Fatal("source select and refresh should be disabled while loading")
	}
	codexGate.release()
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	call, _ := api.lastCall("ListSessions")
	if call.Source != string(session.SourceCodex) || call.Offset != 0 {
		t.Fatalf("codex list call = %+v", call)
	}
	if app.Exists("id:session-card-claude_code:gamma") {
		t.Fatal("stale all-view card remained after source switch")
	}

	// Same source again is a no-op.
	codexCalls := api.countMethod("ListSessions")
	chooseSource(t, app, 1)
	if api.countMethod("ListSessions") != codexCalls {
		t.Fatalf("re-selecting codex requested again")
	}

	// Selecting all clears and reloads.
	chooseSource(t, app, 0)
	app.WaitFor("id:session-card-claude_code:gamma", 2*time.Second)
	call, _ = api.lastCall("ListSessions")
	if call.Source != allSources {
		t.Fatalf("all list call = %+v", call)
	}
}

func TestSESS03PagedListAppendDedupAndScrollLoad(t *testing.T) {
	var mu sync.Mutex
	listCall := 0
	loadMoreGate := newGate()
	api := immediateFakeAPI()
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		mu.Lock()
		listCall++
		call := listCall
		mu.Unlock()
		items := make([]session.SessionSummary, 0, 20)
		switch call {
		case 1:
			for i := range 20 {
				items = append(items, testSummary(session.SourceCodex, fmt.Sprintf("s%02d", i), fmt.Sprintf("Session %d", i)))
			}
			next := 20
			return pageOf(items, offset, limit, 21, &next, true, nil), nil
		case 2:
			loadMoreGate.wait()
			return session.SessionPage{}, errors.New("加载更多失败")
		default:
			updated := testSummary(session.SourceCodex, "s19", "Updated A19")
			added := testSummary(session.SourceCodex, "s20", "Session 20")
			items = append(items, updated, added)
			return pageOf(items, offset, limit, 21, nil, false, nil), nil
		}
	}
	app, _ := startSessionsApp(t, api)
	app.WaitFor("id:session-card-codex:s00", 2*time.Second)
	waitForText(t, app, "已加载 20 / 21")
	waitForText(t, app, "向下滚动以加载更多")

	app.Scroll("id:sessions-list", 2000)
	app.WaitUntil(2*time.Second, func() bool { return api.countMethod("ListSessions") >= 2 })
	waitForText(t, app, "正在加载更多...")
	if app.Exists("id:sessions-load-more-error") {
		t.Fatal("unexpected load more error while loading")
	}
	loadMoreGate.release()
	waitForText(t, app, "加载更多失败")
	app.Find("id:sessions-load-more-error")
	if call, _ := api.lastCall("ListSessions"); call.Offset != 20 {
		t.Fatalf("append offset = %d, want 20", call.Offset)
	}

	// Error blocks automatic retries until the error is cleared manually.
	callsBefore := api.countMethod("ListSessions")
	app.Scroll("id:sessions-list", -100)
	app.Scroll("id:sessions-list", 200)
	app.Settle()
	if api.countMethod("ListSessions") != callsBefore {
		t.Fatalf("auto load retried while error pending: %d -> %d", callsBefore, api.countMethod("ListSessions"))
	}

	app.Press("id:sessions-load-more-retry")
	app.WaitUntil(2*time.Second, func() bool { return api.countMethod("ListSessions") == 3 })
	waitForText(t, app, "共加载 21 条会话")
	if app.Exists("id:sessions-load-more-error") {
		t.Fatal("load-more error not cleared on manual retry")
	}
	if !containsText(app, "Updated A19") || !containsText(app, "Session 20") {
		t.Fatalf("appended rows missing: %v", app.Texts())
	}
	if containsText(app, "Session 19") {
		t.Fatalf("duplicate identity did not overwrite in place: %v", app.Texts())
	}
	if containsText(app, "已加载") {
		t.Fatalf("footer should be complete state, got %v", app.Texts())
	}

	t.Run("short first page auto fills until hasMore false", func(t *testing.T) {
		var mu sync.Mutex
		pageCalls := 0
		api := immediateFakeAPI()
		api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
			mu.Lock()
			pageCalls++
			call := pageCalls
			mu.Unlock()
			if call == 1 {
				items := []session.SessionSummary{
					testSummary(session.SourceCodex, "a", "A"),
					testSummary(session.SourceCodex, "b", "B"),
				}
				next := 2
				return pageOf(items, offset, limit, 5, &next, true, nil), nil
			}
			if call == 2 {
				items := []session.SessionSummary{
					testSummary(session.SourceCodex, "c", "C"),
					testSummary(session.SourceCodex, "d", "D"),
				}
				next := 4
				return pageOf(items, offset, limit, 5, &next, true, nil), nil
			}
			items := []session.SessionSummary{testSummary(session.SourceCodex, "e", "E")}
			return pageOf(items, offset, limit, 5, nil, false, nil), nil
		}
		app, _ := startSessionsApp(t, api)
		app.WaitUntil(2*time.Second, func() bool { return api.countMethod("ListSessions") >= 3 })
		waitForText(t, app, "共加载 5 条会话")
		for _, id := range []string{"a", "b", "c", "d", "e"} {
			app.WaitFor("id:session-card-codex:"+id, 2*time.Second)
		}
	})

	t.Run("scroll load fires within 240px of the end", func(t *testing.T) {
		api := immediateFakeAPI()
		firstGate := newGate()
		api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
			if offset == 0 {
				items := make([]session.SessionSummary, 0, 20)
				for i := range 20 {
					items = append(items, testSummary(session.SourceCodex, fmt.Sprintf("s%02d", i), fmt.Sprintf("Session %d", i)))
				}
				next := 20
				return pageOf(items, offset, limit, 21, &next, true, nil), nil
			}
			firstGate.wait()
			items := []session.SessionSummary{testSummary(session.SourceCodex, "last", "Last Session")}
			return pageOf(items, offset, limit, 21, nil, false, nil), nil
		}
		app, _ := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:s00", 2*time.Second)
		waitForText(t, app, "向下滚动以加载更多")
		app.Scroll("id:sessions-list", 300)
		app.Settle()
		if api.countMethod("ListSessions") != 1 {
			t.Fatalf("load more fired too early at offset %v", app.Find("id:sessions-list").Offset.Y)
		}
		app.Scroll("id:sessions-list", 500)
		app.WaitUntil(2*time.Second, func() bool { return api.countMethod("ListSessions") >= 2 })
		firstGate.release()
		waitForText(t, app, "Last Session")
	})

	t.Run("empty list states distinguish query", func(t *testing.T) {
		api := immediateFakeAPI()
		api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
			if query == "" {
				return pageOf(nil, offset, limit, 0, nil, false, nil), nil
			}
			return pageOf(nil, offset, limit, 0, nil, false, nil), nil
		}
		app, _ := startSessionsApp(t, api, nsgotest.ManualFrames())
		waitForText(t, app, "该来源下暂无会话。")
		app.Type("id:sessions-search", "zzz")
		app.Advance(200 * time.Millisecond)
		waitForText(t, app, "没有匹配的会话。")
	})

	t.Run("replace error shows list error and retry reloads", func(t *testing.T) {
		api := immediateFakeAPI()
		first := true
		api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
			if first {
				first = false
				return pageOf(nil, offset, limit, 0, nil, false, nil), errors.New("列表失败")
			}
			items := []session.SessionSummary{testSummary(session.SourceCodex, "alpha", "Alpha Session")}
			return pageOf(items, offset, limit, len(items), nil, false, nil), nil
		}
		app, _ := startSessionsApp(t, api)
		waitForText(t, app, "列表失败")
		app.Press("id:sessions-list-error-retry")
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.WaitUntil(2*time.Second, func() bool { return !app.Exists("id:sessions-list-error") })
	})
}

func TestSESS04SearchDebounceAndSortToggle(t *testing.T) {
	var mu sync.Mutex
	listCalls := 0
	queryGate := newGate()
	api := immediateFakeAPI()
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		mu.Lock()
		listCalls++
		call := listCalls
		mu.Unlock()
		if call == 2 {
			queryGate.wait()
		}
		items := []session.SessionSummary{
			testSummary(session.SourceCodex, "alpha", "Alpha Session"),
			testSummary(session.SourceCodex, "beta", "Beta Session"),
		}
		if strings.TrimSpace(query) != "" {
			q := strings.ToLower(strings.TrimSpace(query))
			filtered := make([]session.SessionSummary, 0, len(items))
			for _, item := range items {
				if strings.Contains(strings.ToLower(item.Title), q) || strings.Contains(strings.ToLower(item.SourceSessionID), q) {
					filtered = append(filtered, item)
				}
			}
			items = filtered
		}
		return pageOf(items, offset, limit, len(items), nil, false, nil), nil
	}
	app, st := startSessionsApp(t, api, nsgotest.ManualFrames())
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	app.WaitFor("id:session-card-codex:beta", 2*time.Second)
	if api.countMethod("ListSessions") != 1 {
		t.Fatalf("initial calls = %d", api.countMethod("ListSessions"))
	}

	app.Type("id:sessions-search", "Beta")
	if got := st.sessionQuery.Get(); got != "Beta" {
		t.Fatalf("sessionQuery = %q", got)
	}
	if api.countMethod("ListSessions") != 1 {
		t.Fatal("search request fired before debounce elapsed")
	}
	app.Advance(199 * time.Millisecond)
	app.Settle()
	if api.countMethod("ListSessions") != 1 {
		t.Fatal("search request fired before 200ms")
	}
	app.Advance(1 * time.Millisecond)
	app.WaitUntil(2*time.Second, func() bool { return api.countMethod("ListSessions") == 2 })
	call, _ := api.lastCall("ListSessions")
	if call.Query != "Beta" {
		t.Fatalf("debounced query = %q", call.Query)
	}
	if !app.Find("id:sessions-refresh").Props.Busy || !containsText(app, "刷新中") {
		t.Fatalf("filtering loading busy state missing: %v", app.Texts())
	}
	if app.Exists("id:sessions-list-loading") || containsText(app, "已用时") {
		t.Fatalf("list top status bar and elapsed text must be removed: %v", app.Texts())
	}
	// Old rows remain visible while loading.
	if !app.Exists("id:session-card-codex:alpha") || !app.Exists("id:session-card-codex:beta") {
		t.Fatal("old rows should remain visible during replace load")
	}
	queryGate.release()
	app.WaitForGone("id:session-card-codex:alpha", 2*time.Second)
	app.WaitFor("id:session-card-codex:beta", 2*time.Second)

	// Clearing search restores the unfiltered list after the debounce.
	app.Clear("id:sessions-search")
	app.Advance(200 * time.Millisecond)
	app.WaitUntil(2*time.Second, func() bool { return api.countMethod("ListSessions") == 3 })
	call, _ = api.lastCall("ListSessions")
	if call.Query != "" {
		t.Fatalf("cleared query = %q", call.Query)
	}
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)

	// Sort toggles reverse and changes accessible labeling.
	app.Press("id:sessions-sort")
	app.WaitUntil(2*time.Second, func() bool { return api.countMethod("ListSessions") == 4 })
	call, _ = api.lastCall("ListSessions")
	if !call.Reverse {
		t.Fatal("sort toggle should request reverse=true")
	}
	sortView := app.Find("id:sessions-sort")
	if sortView.Props.Label != "切换为当前排序" {
		t.Fatalf("sort label after toggle = %q", sortView.Props.Label)
	}
	app.Press("id:sessions-sort")
	app.WaitUntil(2*time.Second, func() bool { return api.countMethod("ListSessions") == 5 })
	call, _ = api.lastCall("ListSessions")
	if call.Reverse {
		t.Fatal("second sort toggle should request reverse=false")
	}
	if got := app.Find("id:sessions-sort").Props.Label; got != "切换为反向排序" {
		t.Fatalf("sort label after second toggle = %q", got)
	}
}
