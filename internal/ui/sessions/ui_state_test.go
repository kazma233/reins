package sessions

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/session"
)

type shellHarness struct {
	app  *nsgotest.App
	st   *State
	mode *core.Signal[string]
}

func startSessionsShell(t *testing.T, api API) *shellHarness {
	t.Helper()
	h := &shellHarness{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		h.mode = core.NewSignal(cx, "sessions")
		return core.View{
			TestID: "test-shell",
			Style:  core.Style{FlexGrow: 1, Direction: core.Column, MinHeight: core.Pt(0)},
			Children: []core.Node{
				core.View{
					Style: core.Style{Direction: core.Row, Gap: 8, Padding: core.All(4)},
					Children: []core.Node{
						ui.Button{Text: "other", OnPress: func() { h.mode.Set("other") }, TestID: "test-other"},
						ui.Button{Text: "sessions", OnPress: func() { h.mode.Set("sessions") }, TestID: "test-sessions"},
					},
				},
				core.View{
					Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
					Children: []core.Node{
						core.Dynamic(func(cx *core.Scope) core.Node {
							if h.mode.Get() == "other" {
								return core.Text{Content: "Other page", Style: core.Style{FontSize: 13, FontWeight: ui.Regular, Color: core.ColorText}}
							}
							h.st = NewStateWithAPI(cx, api)
							return View(cx, h.st)
						}),
					},
				},
			},
		}
	},
		nsgotest.Size(1200, 800),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{OS: core.OSMacOS, Pointer: core.PointerFine, Idiom: core.IdiomDesktop}),
	)
	h.app = app
	return h
}

func TestSESS15ScrollAndStatePreservation(t *testing.T) {
	api := immediateFakeAPI()
	items := make([]session.SessionSummary, 0, 20)
	for i := range 20 {
		items = append(items, testSummary(session.SourceCodex, fmt.Sprintf("s%02d", i), fmt.Sprintf("Session %d", i)))
	}
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		return pageOf(items, offset, limit, len(items), nil, false, nil), nil
	}
	var detailMessages []session.SessionMessage
	for i := range 30 {
		role := "user"
		if i%2 == 1 {
			role = "assistant"
		}
		detailMessages = append(detailMessages, testMessage(fmt.Sprintf("m%02d", i), role, testBlock("text", withText(fmt.Sprintf("Message body %d with enough text to occupy a line", i)))))
	}
	api.overview = func(source, sessionID string) (session.SessionOverview, error) {
		summary := testSummary(session.SourceCodex, sessionID, "Session "+sessionID)
		return timelineOverview(summary), nil
	}
	api.messages = func(source, sessionID string) ([]session.SessionMessage, error) {
		return detailMessages, nil
	}
	api.events = func(source, sessionID string) ([]session.SessionEvent, error) {
		return []session.SessionEvent{}, nil
	}
	h := startSessionsShell(t, api)
	app, st := h.app, h.st
	app.WaitFor("id:session-card-codex:s00", 2*time.Second)
	if api.countMethod("DetectSources") != 1 || api.countMethod("ListSessions") != 1 {
		t.Fatalf("initial calls = %+v", api.Calls())
	}

	// Scroll the list, open a session, scroll the detail, and return: the list
	// view stays mounted while the detail is shown, so scroll and rows survive
	// without re-fetching.
	app.Scroll("id:sessions-list", 260)
	app.Settle()
	savedListOffset := app.Find("id:sessions-list").Offset.Y
	if savedListOffset <= 0 {
		t.Fatalf("list did not scroll: offset=%v", savedListOffset)
	}
	app.WaitUntil(2*time.Second, func() bool {
		return readState(t, app, st, func(st *State) float64 { return st.listScrollY }) > 0
	})
	app.Press("id:session-card-codex:s00")
	app.WaitFor("id:sessions-detail-page", 2*time.Second)
	if got := len(app.QueryMounted("id:sessions-list")); got != 1 {
		t.Fatalf("list view must stay mounted while detail is shown: mounted=%d", got)
	}
	if host := app.FindMounted("id:sessions-list-host"); host == nil || !host.Style.Hidden {
		t.Fatalf("list host must be hidden with VisibilityHidden while detail is shown: %+v", host)
	}
	waitForText(t, app, "已显示 30 条消息")
	app.WaitUntil(2*time.Second, func() bool { return !app.Exists("id:sessions-detail-loading") })
	app.Scroll("id:sessions-detail-scroll", 220)
	app.Settle()
	savedDetailOffset := app.Find("id:sessions-detail-scroll").Offset.Y
	if savedDetailOffset <= 0 {
		t.Fatalf("detail did not scroll: offset=%v", savedDetailOffset)
	}
	overviewCalls := api.countMethod("GetSessionOverview")
	messageCalls := api.countMethod("GetSessionMessages")
	// Back to list restores the list scroll and keeps the mounted row views.
	app.Press("id:sessions-back")
	app.WaitFor("id:session-card-codex:s00", 2*time.Second)
	app.Settle()
	listAfterBack := app.Find("id:sessions-list").Offset.Y
	if listAfterBack <= 0 || listAfterBack < savedListOffset-2 || listAfterBack > savedListOffset+2 {
		t.Fatalf("list scroll after back: saved=%v restored=%v", savedListOffset, listAfterBack)
	}
	if api.countMethod("ListSessions") != 1 || api.countMethod("GetSessionOverview") != overviewCalls ||
		api.countMethod("GetSessionMessages") != messageCalls {
		t.Fatalf("detail round trip re-fetched data: %+v", api.Calls())
	}

	// Reopening the same session reuses overview and restores its detail scroll.
	app.Press("id:session-card-codex:s00")
	app.WaitFor("id:sessions-detail-page", 2*time.Second)
	waitForText(t, app, "已显示 30 条消息")
	app.WaitUntil(2*time.Second, func() bool { return !app.Exists("id:sessions-detail-loading") })
	app.Settle()
	restoredDetail := app.Find("id:sessions-detail-scroll").Offset.Y
	if restoredDetail <= 0 || restoredDetail < savedDetailOffset-2 || restoredDetail > savedDetailOffset+2 {
		t.Fatalf("detail scroll not restored: saved=%v restored=%v", savedDetailOffset, restoredDetail)
	}
	if api.countMethod("GetSessionOverview") != overviewCalls || api.countMethod("GetSessionMessages") != messageCalls {
		t.Fatalf("same session reopen re-fetched detail: %+v", api.Calls())
	}

	// Leaving the sessions mode destroys the page state; re-entering starts a
	// fresh page, reloads sources/list, and lands on the list at the top.
	app.Press("id:test-other")
	app.WaitForGone("id:sessions-page", 2*time.Second)
	waitForText(t, app, "Other page")
	app.Press("id:test-sessions")
	app.WaitFor("id:sessions-page", 2*time.Second)
	app.WaitFor("id:session-card-codex:s00", 2*time.Second)
	app.Settle()
	if api.countMethod("DetectSources") != 2 || api.countMethod("ListSessions") != 2 {
		t.Fatalf("re-entry should reload a fresh page: %+v", api.Calls())
	}
	if off := app.Find("id:sessions-list").Offset.Y; off != 0 {
		t.Fatalf("fresh list offset = %v, want 0", off)
	}
	if app.Exists("id:sessions-detail-page") {
		t.Fatal("re-entry must land on the session list, not the previous detail view")
	}

	// Opening another session starts detail at the top rather than applying the
	// previous session's scroll offset.
	app.Press("id:session-card-codex:s01")
	app.WaitFor("id:sessions-detail-page", 2*time.Second)
	waitForText(t, app, "Session s01")
	app.WaitUntil(2*time.Second, func() bool { return !app.Exists("id:sessions-detail-loading") })
	if off := app.Find("id:sessions-detail-scroll").Offset.Y; off != 0 {
		t.Fatalf("new session detail offset = %v, want 0", off)
	}
	// Retained selection highlighted in merged list after going back.
	app.Press("id:sessions-back")
	app.WaitFor("id:session-card-codex:s01", 2*time.Second)
	selected := app.Find("id:session-card-codex:s01")
	other := app.Find("id:session-card-codex:s00")
	if selected.Style.Background == other.Style.Background {
		t.Fatal("retained selected card should remain highlighted after back")
	}
}

func TestSESS18LazyEntryAndLeaveInvalidatesInFlightList(t *testing.T) {
	api := immediateFakeAPI()
	summary := testSummary(session.SourceCodex, "alpha", "Alpha Session")
	listGate := newGate()
	firstStarted := make(chan struct{})
	var listCalls atomic.Int32
	var startOnce sync.Once
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		n := listCalls.Add(1)
		if n == 1 {
			startOnce.Do(func() { close(firstStarted) })
			listGate.wait()
			return session.SessionPage{}, errors.New("过期列表错误")
		}
		return pageOf([]session.SessionSummary{summary}, offset, limit, 1, nil, false, nil), nil
	}
	var mode *core.Signal[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		mode = core.NewSignal(cx, "other")
		return core.View{
			TestID: "lazy-shell",
			Style:  core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
			Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
				if mode.Get() != "sessions" {
					return core.View{TestID: "other-page", Style: ui.FillRest}
				}
				return View(cx, NewStateWithAPI(cx, api))
			})},
		}
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	app.Settle()
	if api.countMethod("DetectSources") != 0 || api.countMethod("ListSessions") != 0 {
		t.Fatalf("state must not fetch before sessions page mount: %+v", api.Calls())
	}
	app.Post(func() { mode.Set("sessions") })
	app.Settle()
	app.WaitFor("id:sessions-page", 2*time.Second)
	select {
	case <-firstStarted:
	case <-time.After(10 * time.Second):
		t.Fatal("first list request did not start")
	}
	if api.countMethod("DetectSources") != 1 {
		t.Fatalf("DetectSources calls = %d", api.countMethod("DetectSources"))
	}
	// 请求在途时离开会话页：迟到结果被丢弃，重新进入新页面重新加载。
	app.Post(func() { mode.Set("other") })
	app.Settle()
	app.WaitFor("id:other-page", 2*time.Second)
	app.WaitForGone("id:sessions-page", 2*time.Second)
	listGate.release()
	app.Settle()
	if app.Exists("id:sessions-list-error") {
		t.Fatal("stale list error leaked after leaving sessions")
	}
	app.Post(func() { mode.Set("sessions") })
	app.Settle()
	app.WaitFor("id:sessions-page", 2*time.Second)
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	if api.countMethod("DetectSources") != 2 || api.countMethod("ListSessions") != 2 {
		t.Fatalf("reentry calls = %+v", api.Calls())
	}
	if app.Exists("id:sessions-list-error") {
		t.Fatal("stale error must not appear after reentry")
	}
}

func TestSESS17NoSessionDeletion(t *testing.T) {
	api := immediateFakeAPI()
	app, _ := startSessionsApp(t, api)
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	checkNoDelete := func() {
		t.Helper()
		for _, text := range app.Texts() {
			if text == "删除" || text == "删除会话" || text == "确认删除" || text == "删除会话？" {
				t.Fatalf("session delete UI appeared: %q", text)
			}
		}
		if app.Exists("id:delete-session") || app.Exists("id:session-delete") {
			t.Fatal("session delete control appeared")
		}
	}
	checkNoDelete()
	app.Press("id:session-card-codex:alpha")
	app.WaitFor("id:sessions-detail-page", 2*time.Second)
	waitForText(t, app, "Alpha Session")
	checkNoDelete()
}

func TestSESS15ListScrollResetsOnReplace(t *testing.T) {
	api := immediateFakeAPI()
	items := make([]session.SessionSummary, 0, 20)
	for i := range 20 {
		items = append(items, testSummary(session.SourceCodex, fmt.Sprintf("s%02d", i), fmt.Sprintf("Session %d", i)))
	}
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		return pageOf(items, offset, limit, len(items), nil, false, nil), nil
	}
	app, st := startSessionsApp(t, api)
	app.WaitFor("id:session-card-codex:s00", 2*time.Second)
	app.Scroll("id:sessions-list", 220)
	app.Settle()
	app.WaitUntil(2*time.Second, func() bool {
		return readState(t, app, st, func(st *State) float64 { return st.listScrollY }) > 0
	})
	app.Press("id:sessions-sort")
	app.WaitUntil(2*time.Second, func() bool {
		return api.countMethod("ListSessions") >= 2 && !app.Find("id:sessions-refresh").Props.Busy
	})
	app.WaitUntil(2*time.Second, func() bool {
		return app.Find("id:sessions-list").Offset.Y == 0
	})
	if got := readState(t, app, st, func(st *State) float64 { return st.listScrollY }); got != 0 {
		t.Fatalf("saved list scroll after replace = %v, want 0", got)
	}
}
