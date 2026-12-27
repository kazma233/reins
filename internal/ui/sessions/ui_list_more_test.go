package sessions

import (
	"errors"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/session"
	"reins/internal/ui/shared"
)

func readState[T any](t *testing.T, app *nsgotest.App, st *State, fn func(*State) T) T {
	t.Helper()
	ch := make(chan T, 1)
	app.Post(func() { ch <- fn(st) })
	app.Settle()
	select {
	case value := <-ch:
		return value
	case <-time.After(2 * time.Second):
		t.Fatal("state read timed out")
		var zero T
		return zero
	}
}

func TestSESS05RefreshTakeoverAndSourceFallback(t *testing.T) {
	t.Run("refresh takes over list and reloads detail", func(t *testing.T) {
		refreshGate := newGate()
		api := immediateFakeAPI()
		initialCalls := 0
		api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
			initialCalls++
			items := []session.SessionSummary{
				testSummary(session.SourceCodex, "alpha", "Alpha Session"),
				testSummary(session.SourceCodex, "beta", "Beta Session"),
			}
			return pageOf(items, offset, limit, len(items), nil, false, nil), nil
		}
		api.refresh = func(source string, offset, limit int, query string, reverse bool) (session.SessionRefreshResult, error) {
			refreshGate.wait()
			items := []session.SessionSummary{testSummary(session.SourceCodex, "alpha", "Refreshed Alpha")}
			page := pageOf(items, offset, limit, len(items), nil, false, nil)
			return session.SessionRefreshResult{SelectedSource: nil, Sources: testSources(), Page: page}, nil
		}
		app, st := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		app.WaitFor("id:sessions-detail-page", 2*time.Second)
		app.WaitUntil(2*time.Second, func() bool { return api.countMethod("GetSessionOverview") == 1 })
		app.Press("id:sessions-back")
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)

		idleRefreshWidth := app.Find("id:sessions-refresh").WindowFrame().Size.Width
		app.Press("id:sessions-refresh")
		app.WaitFor("id:sessions-refresh", 2*time.Second)
		if app.Enabled("id:sessions-refresh") {
			t.Fatal("refresh button should be disabled while refreshing")
		}
		if !containsText(app, "刷新") {
			t.Fatalf("refresh button text changed: %v", app.Texts())
		}
		app.WaitUntil(2*time.Second, func() bool {
			return app.Find("id:sessions-refresh").Props.Busy && containsText(app, "刷新中")
		})
		if got := app.Find("id:sessions-refresh").WindowFrame().Size.Width; got != idleRefreshWidth {
			t.Fatalf("busy refresh width = %v, want %v kept", got, idleRefreshWidth)
		}
		app.WaitUntil(2*time.Second, func() bool {
			return api.countMethod("GetSessionOverview") >= 2
		})
		call, _ := api.lastCall("RefreshSessions")
		if call.Source != allSources || call.Offset != 0 || call.Limit != 20 || call.Query != "" || call.Reverse {
			t.Fatalf("refresh call = %+v", call)
		}
		refreshGate.release()
		waitForText(t, app, "Refreshed Alpha")
		app.WaitForGone("id:session-card-codex:beta", 2*time.Second)
		app.WaitUntil(2*time.Second, func() bool {
			return app.Enabled("id:sessions-refresh") && !app.Find("id:sessions-refresh").Props.Busy
		})
		if initialCalls != 1 || api.countMethod("ListSessions") != 1 {
			t.Fatalf("refresh should commit without extra list call: initial=%d list=%d", initialCalls, api.countMethod("ListSessions"))
		}
		if got := readState(t, app, st, func(st *State) bool { return st.refreshing.Get() }); got {
			t.Fatal("refreshing should be false")
		}
	})

	t.Run("refresh source fallback switches source and discards page", func(t *testing.T) {
		api := immediateFakeAPI()
		codexResults := []session.SessionSummary{testSummary(session.SourceCodex, "fallback", "Codex Refresh Fallback")}
		listSources := []string{}
		api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
			listSources = append(listSources, source)
			switch source {
			case allSources:
				items := []session.SessionSummary{testSummary(session.SourceCodex, "alpha", "Alpha Session")}
				return pageOf(items, offset, limit, len(items), nil, false, nil), nil
			case string(session.SourceCodex):
				return pageOf(codexResults, offset, limit, len(codexResults), nil, false, nil), nil
			default:
				return pageOf(nil, offset, limit, 0, nil, false, nil), nil
			}
		}
		api.refresh = func(source string, offset, limit int, query string, reverse bool) (session.SessionRefreshResult, error) {
			selected := session.SourceCodex
			sources := testSources()
			sources[0].SessionCount = 2
			page := pageOf([]session.SessionSummary{testSummary(session.SourceCodex, "wrong", "Should Not Commit")}, offset, limit, 1, nil, false, &selected)
			return session.SessionRefreshResult{SelectedSource: &selected, Sources: sources, Page: page}, nil
		}
		app, st := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		app.WaitFor("id:sessions-detail-page", 2*time.Second)
		app.WaitUntil(2*time.Second, func() bool { return api.countMethod("GetSessionOverview") == 1 })
		app.Press("id:sessions-back")
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)

		app.Press("id:sessions-refresh")
		app.WaitUntil(2*time.Second, func() bool {
			return len(listSources) >= 2 && listSources[len(listSources)-1] == string(session.SourceCodex)
		})
		waitForText(t, app, "Codex Refresh Fallback")
		if app.Exists("text:Should Not Commit") {
			t.Fatal("fallback refresh page should not be committed")
		}
		app.WaitUntil(2*time.Second, func() bool {
			return app.Enabled("id:sessions-refresh")
		})
		if got := readState(t, app, st, func(st *State) string { return st.selectedSource.Get() }); got != string(session.SourceCodex) {
			t.Fatalf("selected source = %q", got)
		}
		if got := readState(t, app, st, func(st *State) string { return st.selectedKey.Get() }); got != "" {
			t.Fatalf("selected key after fallback = %q", got)
		}
		if got := readState(t, app, st, func(st *State) *session.SessionOverview { return st.overview.Get() }); got != nil {
			t.Fatalf("overview after fallback = %+v", got)
		}
		if !containsText(app, "Codex · 2") {
			t.Fatalf("updated source option missing: %v", app.Texts())
		}
		// The new source replace has its own loading state; wait for it to finish.
		app.WaitUntil(2*time.Second, func() bool {
			return app.Enabled("id:sessions-refresh") && !app.Find("id:sessions-refresh").Props.Busy
		})
	})

	t.Run("refresh failure shows list error and keeps rows", func(t *testing.T) {
		api := immediateFakeAPI()
		api.refresh = func(source string, offset, limit int, query string, reverse bool) (session.SessionRefreshResult, error) {
			return session.SessionRefreshResult{}, errors.New("")
		}
		app, _ := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:sessions-refresh")
		waitForText(t, app, "刷新会话失败。")
		app.WaitFor("id:sessions-list-error", 2*time.Second)
		if !app.Exists("id:session-card-codex:alpha") {
			t.Fatal("refresh failure should keep existing rows")
		}
		app.WaitUntil(2*time.Second, func() bool { return app.Enabled("id:sessions-refresh") })
		// Retrying the list error reloads through ListSessions.
		app.Press("id:sessions-list-error-retry")
		app.WaitUntil(2*time.Second, func() bool {
			return app.Exists("id:session-card-codex:alpha") && !app.Exists("id:sessions-list-error")
		})
	})

	t.Run("stale refresh does not overwrite newer list", func(t *testing.T) {
		refreshGate := newGate()
		api := immediateFakeAPI()
		api.refresh = func(source string, offset, limit int, query string, reverse bool) (session.SessionRefreshResult, error) {
			refreshGate.wait()
			return session.SessionRefreshResult{}, errors.New("stale refresh error")
		}
		app, st := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:sessions-refresh")
		app.WaitUntil(2*time.Second, func() bool {
			return app.Find("id:sessions-refresh").Props.Busy && containsText(app, "刷新中")
		})
		// A sort reload takes over the list while the refresh is in flight.
		app.Press("id:sessions-sort")
		app.WaitUntil(2*time.Second, func() bool {
			return api.countMethod("ListSessions") >= 2
		})
		refreshGate.release()
		app.WaitUntil(2*time.Second, func() bool {
			return !readState(t, app, st, func(st *State) bool { return st.refreshing.Get() })
		})
		if app.Exists("id:sessions-list-error") {
			t.Fatal("stale refresh error should be ignored")
		}
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		if got := readState(t, app, st, func(st *State) string { return st.listError.Get() }); got != "" {
			t.Fatalf("listError = %q", got)
		}
	})
}

func TestSESS06SessionCardMeta(t *testing.T) {
	updated := int64(1700000000000)
	zero := int64(0)
	card1 := session.SessionSummary{
		SourceApp:       session.SourceCodex,
		SourceSessionID: "full",
		Title:           "Full Card Title",
		TranscriptPath:  "/tmp/full.jsonl",
		UpdatedAt:       &updated,
		Models:          []session.SessionModel{{Provider: "custom", Model: "m1"}},
		TokenUsage:      &session.SessionTokenUsage{InputTokens: 110, OutputTokens: 20, CacheReadTokens: 1200, CacheWriteTokens: 40},
		Archived:        true,
		Compressed:      true,
	}
	card2 := session.SessionSummary{
		SourceApp:       session.SourceClaudeCode,
		SourceSessionID: "multi",
		Title:           "Multi Model Card",
		TranscriptPath:  "/tmp/multi.jsonl",
		UpdatedAt:       nil,
		Models:          []session.SessionModel{{Provider: "custom", Model: "m1"}, {Model: "m2"}},
		TokenUsage:      &session.SessionTokenUsage{OutputTokens: 5},
	}
	card3 := session.SessionSummary{
		SourceApp:       session.SourceCodex,
		SourceSessionID: "zero",
		Title:           "Zero Time Card",
		TranscriptPath:  "/tmp/zero.jsonl",
		UpdatedAt:       &zero,
		Models:          []session.SessionModel{},
	}
	api := immediateFakeAPI()
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		items := []session.SessionSummary{card1, card2, card3}
		return pageOf(items, offset, limit, len(items), nil, false, nil), nil
	}
	app, _ := startSessionsApp(t, api)
	app.WaitFor("id:session-card-codex:full", 2*time.Second)
	title := app.Find("text:Full Card Title")
	if title.MaxLines != 4 {
		t.Fatalf("card title MaxLines = %d, want 4", title.MaxLines)
	}
	wants := []string{
		"Full Card Title", "Multi Model Card", "Zero Time Card",
		"Codex", "Claude Code", "m1", "m1 +1",
		"已归档", "已压缩", "⛁ 1.4k (91.6%)", "⛁ 5 (—)", "未知",
		shared.FormatTimestampValue(updated),
	}
	for _, want := range wants {
		if !containsText(app, want) {
			t.Errorf("card texts missing %q: %v", want, app.Texts())
		}
	}
	if app.Exists("id:session-card-codex:full >> text:custom/m1") {
		t.Fatal("card model badge should omit provider")
	}

	// Selected list row has a distinct active style and stays selected across back.
	alpha := app.Find("id:session-card-codex:full")
	other := app.Find("id:session-card-codex:zero")
	if alpha.Style.BorderWidth != 0 || alpha.Style.CornerRadius != 0 || alpha.Style.Borders.Bottom != 1 {
		t.Fatalf("session row must be a flat list row with a hairline bottom border: style=%+v", alpha.Style)
	}
	if alpha.Props.Description != "" {
		t.Fatalf("session card should not expose a tooltip description: %q", alpha.Props.Description)
	}
	titleMatches := len(app.Query("text:Full Card Title"))
	app.Hover("id:session-card-codex:full")
	app.Advance(time.Second)
	if got := len(app.Query("text:Full Card Title")); got != titleMatches {
		t.Fatalf("hovering session card should not show a tooltip: title matches %d -> %d", titleMatches, got)
	}
	baseBackground := alpha.Style.Background
	app.Press("id:session-card-codex:full")
	app.WaitFor("id:sessions-detail-page", 2*time.Second)
	app.Press("id:sessions-back")
	app.WaitFor("id:session-card-codex:full", 2*time.Second)
	active := app.Find("id:session-card-codex:full")
	if active.Style.Background == baseBackground || active.Style.Background == other.Style.Background {
		t.Fatalf("selected card active style not applied: base=%v active=%v other=%v", baseBackground, active.Style.Background, other.Style.Background)
	}

	// Single-source view hides the source product name on cards.
	if !app.Exists("id:session-card-codex:full >> text:Codex") {
		t.Fatal("merged view should show source on card")
	}
	chooseSource(t, app, 1)
	app.WaitUntil(2*time.Second, func() bool {
		return app.Enabled("id:sessions-refresh") && !app.Find("id:sessions-refresh").Props.Busy
	})
	if app.Exists("id:session-card-codex:full >> text:Codex") {
		t.Fatal("single-source card should not repeat source name")
	}
}
