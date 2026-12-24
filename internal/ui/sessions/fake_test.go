package sessions

import (
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/session"
)

type apiCall struct {
	Method         string
	Source         string
	Offset         int
	Limit          int
	Query          string
	Reverse        bool
	Refresh        bool
	SessionID      string
	AgentSessionID string
}

type fakeAPI struct {
	mu        sync.Mutex
	calls     []apiCall
	detect    func() ([]session.SourceStatus, error)
	list      func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error)
	refresh   func(source string, offset, limit int, query string, reverse bool) (session.SessionRefreshResult, error)
	overview  func(source, sessionID string) (session.SessionOverview, error)
	messages  func(source, sessionID string) ([]session.SessionMessage, error)
	events    func(source, sessionID string) ([]session.SessionEvent, error)
	agentMsgs func(source, sessionID, agentSessionID string) ([]session.SessionMessage, error)
}

func (f *fakeAPI) record(call apiCall) {
	f.mu.Lock()
	f.calls = append(f.calls, call)
	f.mu.Unlock()
}

func (f *fakeAPI) Calls() []apiCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]apiCall, len(f.calls))
	copy(out, f.calls)
	return out
}

func (f *fakeAPI) countMethod(method string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, call := range f.calls {
		if call.Method == method {
			n++
		}
	}
	return n
}

func (f *fakeAPI) lastCall(method string) (apiCall, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.calls) - 1; i >= 0; i-- {
		if f.calls[i].Method == method {
			return f.calls[i], true
		}
	}
	return apiCall{}, false
}

func (f *fakeAPI) DetectSources() ([]session.SourceStatus, error) {
	f.record(apiCall{Method: "DetectSources"})
	if f.detect != nil {
		return f.detect()
	}
	return nil, nil
}

func (f *fakeAPI) ListSessions(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
	f.record(apiCall{Method: "ListSessions", Source: source, Offset: offset, Limit: limit, Query: query, Reverse: reverse, Refresh: refresh})
	if f.list != nil {
		return f.list(source, offset, limit, query, reverse, refresh)
	}
	return session.SessionPage{Sessions: []session.SessionSummary{}}, nil
}

func (f *fakeAPI) RefreshSessions(source string, offset, limit int, query string, reverse bool) (session.SessionRefreshResult, error) {
	f.record(apiCall{Method: "RefreshSessions", Source: source, Offset: offset, Limit: limit, Query: query, Reverse: reverse})
	if f.refresh != nil {
		return f.refresh(source, offset, limit, query, reverse)
	}
	return session.SessionRefreshResult{}, nil
}

func (f *fakeAPI) GetSessionOverview(source, sessionID string) (session.SessionOverview, error) {
	f.record(apiCall{Method: "GetSessionOverview", Source: source, SessionID: sessionID})
	if f.overview != nil {
		return f.overview(source, sessionID)
	}
	return session.SessionOverview{}, nil
}

func (f *fakeAPI) GetSessionMessages(source, sessionID string) ([]session.SessionMessage, error) {
	f.record(apiCall{Method: "GetSessionMessages", Source: source, SessionID: sessionID})
	if f.messages != nil {
		return f.messages(source, sessionID)
	}
	return []session.SessionMessage{}, nil
}

func (f *fakeAPI) GetSessionEvents(source, sessionID string) ([]session.SessionEvent, error) {
	f.record(apiCall{Method: "GetSessionEvents", Source: source, SessionID: sessionID})
	if f.events != nil {
		return f.events(source, sessionID)
	}
	return []session.SessionEvent{}, nil
}

func (f *fakeAPI) GetSessionAgentMessages(source, sessionID, agentSessionID string) ([]session.SessionMessage, error) {
	f.record(apiCall{Method: "GetSessionAgentMessages", Source: source, SessionID: sessionID, AgentSessionID: agentSessionID})
	if f.agentMsgs != nil {
		return f.agentMsgs(source, sessionID, agentSessionID)
	}
	return []session.SessionMessage{}, nil
}

var _ API = (*fakeAPI)(nil)

func testSummary(app session.SourceApp, id, title string) session.SessionSummary {
	updated := int64(1700000000000)
	return session.SessionSummary{
		SourceApp:       app,
		SourceSessionID: id,
		Title:           title,
		TranscriptPath:  "/tmp/" + string(app) + "/" + id + ".jsonl",
		UpdatedAt:       &updated,
		Models:          []session.SessionModel{},
	}
}

func testSources() []session.SourceStatus {
	codexRoot := "/tmp/codex"
	claudeRoot := "/tmp/claude"
	return []session.SourceStatus{
		{App: session.SourceCodex, Available: true, RootPath: &codexRoot, SessionCount: 3},
		{App: session.SourceClaudeCode, Available: true, RootPath: &claudeRoot, SessionCount: 2},
		{App: session.SourceOpenCode, Available: false, RootPath: nil, SessionCount: 0},
	}
}

func pageOf(summaries []session.SessionSummary, offset, limit, total int, nextOffset *int, hasMore bool, source *session.SourceApp) session.SessionPage {
	if summaries == nil {
		summaries = []session.SessionSummary{}
	}
	return session.SessionPage{
		SourceApp:  source,
		Sessions:   summaries,
		Offset:     offset,
		Limit:      limit,
		NextOffset: nextOffset,
		TotalCount: total,
		HasMore:    hasMore,
	}
}

func immediateFakeAPI() *fakeAPI {
	alpha := testSummary(session.SourceCodex, "alpha", "Alpha Session")
	beta := testSummary(session.SourceCodex, "beta", "Beta Session")
	f := &fakeAPI{}
	f.detect = func() ([]session.SourceStatus, error) { return testSources(), nil }
	f.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		var items []session.SessionSummary
		switch source {
		case allSources:
			items = []session.SessionSummary{alpha, beta}
		case string(session.SourceCodex):
			items = []session.SessionSummary{alpha, beta}
		case string(session.SourceClaudeCode):
			items = []session.SessionSummary{testSummary(session.SourceClaudeCode, "gamma", "Gamma Session")}
		default:
			items = []session.SessionSummary{}
		}
		return pageOf(items, offset, limit, len(items), nil, false, nil), nil
	}
	f.overview = func(source, sessionID string) (session.SessionOverview, error) {
		summary := alpha
		if sessionID == "beta" {
			summary = beta
		}
		return session.SessionOverview{
			Summary:     summary,
			SourcePaths: []string{summary.TranscriptPath},
			Agents:      []session.SessionAgent{{SessionID: summary.SourceSessionID, Label: "Root", IsRoot: true}},
		}, nil
	}
	f.messages = func(source, sessionID string) ([]session.SessionMessage, error) {
		return []session.SessionMessage{
			testMessage("m1", "user", testBlock("text", withText("你好"))),
			testMessage("m2", "assistant", testBlock("output_text", withText("你好，有什么可以帮你？"))),
		}, nil
	}
	f.events = func(source, sessionID string) ([]session.SessionEvent, error) {
		return []session.SessionEvent{
			{ID: "e1", Kind: "tool_run", Summary: "ran a tool", Payload: map[string]any{"k": "v"}},
		}, nil
	}
	return f
}

func startSessionsApp(t *testing.T, api API, opts ...nsgotest.Option) (*nsgotest.App, *State) {
	t.Helper()
	var st *State
	base := []nsgotest.Option{
		nsgotest.Size(1200, 800),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{OS: core.OSMacOS, Pointer: core.PointerFine, Idiom: core.IdiomDesktop}),
	}
	base = append(base, opts...)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		st = NewStateWithAPI(cx, api)
		return View(cx, st)
	}, base...)
	return app, st
}
