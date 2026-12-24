package sessions

import (
	"errors"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/session"
)

func piSubagentMessages() []session.SessionMessage {
	nested := []session.SessionMessage{
		testMessage("n-msg-1", "user", testBlock("text", withText("Nested ask"))),
		testMessage("n-msg-2", "assistant",
			testBlock("thinking", withText("Nested thinking")),
			testBlock("tool_use", withTool("bash", "n1"), withPayload(map[string]any{"arguments": map[string]any{"command": "nested ls"}})),
		),
		testMessage("n-msg-3", "toolResult", testBlock("tool_result", withTool("bash", "n1"), withText("Nested output"))),
		testMessage("n-msg-4", "assistant", testBlock("output_text", withText("Nested conclusion"))),
	}
	runs := []any{
		map[string]any{
			"agent": "scout", "agentSource": "project", "task": "Scout task\nsecond line",
			"exitCode": 0, "stopReason": "stop", "model": "gpt-x",
			"usage": map[string]any{
				"input": 636783, "output": 0, "cacheRead": 100, "cacheWrite": 50,
				"turns": 18, "contextTokens": 2000, "cost": 0.1234,
			},
			"nestedMessages": nested,
		},
		map[string]any{
			"agent": "general", "task": "Failing task", "exitCode": 1, "stopReason": "stop",
			"stderr": `Unknown agent: "general".`, "errorMessage": "Provider failed",
			"nestedMessages": []session.SessionMessage{},
		},
	}
	return []session.SessionMessage{
		testMessage("m1", "assistant", testBlock("tool_use", withTool("subagent", "call-sub"), withPayload(map[string]any{
			"arguments": map[string]any{"agent": "scout"},
		}))),
		testMessage("m2", "toolResult", testBlock("subagent_run", withText("报告"), withTool("subagent", "call-sub"), withPayload(map[string]any{"runs": runs}))),
	}
}

func TestSESS13PiSubagentEntryAndDialog(t *testing.T) {
	api := immediateFakeAPI()
	summary := testSummary(session.SourceCodex, "alpha", "Alpha Session")
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		return pageOf([]session.SessionSummary{summary}, offset, limit, 1, nil, false, nil), nil
	}
	api.overview = func(source, sessionID string) (session.SessionOverview, error) {
		return timelineOverview(summary), nil
	}
	api.messages = func(source, sessionID string) ([]session.SessionMessage, error) {
		return piSubagentMessages(), nil
	}
	api.events = func(source, sessionID string) ([]session.SessionEvent, error) {
		return []session.SessionEvent{}, nil
	}
	app, _ := startSessionsApp(t, api)
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	app.Press("id:session-card-codex:alpha")
	waitForText(t, app, "已显示 2 条消息")
	waitForText(t, app, "Scout task")
	waitForText(t, app, "Failing task")
	waitForText(t, app, "完成")
	waitForText(t, app, "失败")
	// The subagent tool call row is suppressed.
	if containsText(app, "子代理") && app.Exists("id:timeline-tool-m1:0") {
		t.Fatal("subagent tool call row should be suppressed")
	}
	messagesCalls := api.countMethod("GetSessionMessages")

	app.Press("id:timeline-subagent-m2:subagent-0-0")
	app.WaitFor("id:sessions-subagent-process-dialog", 2*time.Second)
	if scroll := app.WaitFor("id:sessions-subagent-process-body-scroll", 2*time.Second); scroll.Kind != nsgotest.KindScroll {
		t.Fatalf("process dialog body kind = %v, want scroll", scroll.Kind)
	}
	waitForText(t, app, "子代理过程 · scout（4 条消息）")
	for _, want := range []string{
		"scout", "完成", "模型", "gpt-x", "Scout task\nsecond line",
		"输入", "636.8k", "缓存读", "100", "轮次", "18", "上下文", "2.0k", "成本", "$0.1234",
		"Nested ask", "Nested thinking", "运行命令", "Nested conclusion",
	} {
		if !containsText(app, want) {
			t.Errorf("scout dialog missing %q: %v", want, app.Texts())
		}
	}
	if app.Exists(`text:"过程"`) {
		t.Fatalf("subagent flow should not group process items: %v", app.Texts())
	}
	if api.countMethod("GetSessionAgentMessages") != 0 {
		t.Fatal("pi subagent dialog should be local, no backend agent request")
	}
	if api.countMethod("GetSessionMessages") != messagesCalls {
		t.Fatal("opening dialog should not refetch session messages")
	}
	// Nested flow rows expand independently and reset on close/reopen.
	app.Press("id:timeline-tool-n-msg-2:1")
	waitForText(t, app, "Nested output")
	app.Press("id:sessions-subagent-process-close")
	app.WaitForGone("id:sessions-subagent-process-dialog", 2*time.Second)
	if containsText(app, "Nested output") {
		t.Fatalf("dialog content remained after close: %v", app.Texts())
	}
	app.Press("id:timeline-subagent-m2:subagent-0-0")
	app.WaitFor("id:sessions-subagent-process-dialog", 2*time.Second)
	if containsText(app, "Nested output") {
		t.Fatalf("nested expansion should reset on reopen: %v", app.Texts())
	}
	app.Press("id:sessions-subagent-process-close")
	app.WaitForGone("id:sessions-subagent-process-dialog", 2*time.Second)

	app.Press("id:timeline-subagent-m2:subagent-0-1")
	app.WaitFor("id:sessions-subagent-process-dialog", 2*time.Second)
	for _, want := range []string{
		"子代理过程 · general（0 条消息）", "失败", "退出码 1",
		"Provider failed", `Unknown agent: "general".`, "该运行没有留下过程消息。",
	} {
		if !containsText(app, want) {
			t.Errorf("general dialog missing %q: %v", want, app.Texts())
		}
	}
	app.Key("Escape")
	app.WaitForGone("id:sessions-subagent-process-dialog", 2*time.Second)
}

func familyMessages() []session.SessionMessage {
	marker := testMessage("m1", "assistant", testBlock("output_text",
		withText("Sub-agent session: Research\nchild-1"),
		withPayload(map[string]any{"type": "subagent_started", "session_id": "child-1", "title": "Research"}),
	))
	marker.SessionID = strPtr("child-1")
	child := testMessage("m2", "assistant",
		testBlock("tool_use", withTool("Read", "f1"), withPayload(map[string]any{"input": map[string]any{"file_path": "/tmp/child.go"}})),
		testBlock("tool_use", withTool("Read", "f2"), withPayload(map[string]any{"input": map[string]any{"file_path": "/tmp/child2.go"}})),
		testBlock("output_text", withText("Child conclusion")),
	)
	child.SessionID = strPtr("child-1")
	return []session.SessionMessage{
		testMessage("m0", "user", testBlock("text", withText("Root ask"))),
		marker,
		child,
	}
}

func familyOverview(summary session.SessionSummary) session.SessionOverview {
	return session.SessionOverview{
		Summary:     summary,
		SourcePaths: []string{summary.TranscriptPath},
		Agents: []session.SessionAgent{
			{SessionID: summary.SourceSessionID, Label: "主 Agent", IsRoot: true},
			{SessionID: "child-1", Label: "Explore"},
			{SessionID: "child-2", Label: "Explore"},
			{SessionID: "child-3", Label: "Planner"},
		},
	}
}

func agentMessagesFor(childSessionID string, title string) []session.SessionMessage {
	marker := testMessage("gm-"+childSessionID, "assistant", testBlock("output_text",
		withText("Sub-agent session: "+title+"\n"+childSessionID),
		withPayload(map[string]any{"type": "subagent_started", "session_id": childSessionID, "title": title}),
	))
	marker.SessionID = strPtr(childSessionID)
	child := testMessage("gc-"+childSessionID, "assistant",
		testBlock("tool_use", withTool("Read", "x1"), withPayload(map[string]any{"input": map[string]any{"file_path": "/tmp/x1.go"}})),
		testBlock("tool_use", withTool("Read", "x2"), withPayload(map[string]any{"input": map[string]any{"file_path": "/tmp/x2.go"}})),
		testBlock("output_text", withText("Child conclusion "+childSessionID)),
	)
	child.SessionID = strPtr(childSessionID)
	return []session.SessionMessage{marker, child}
}

func TestSESS14FamilySubagentTabsAndDialog(t *testing.T) {
	summary := testSummary(session.SourceCodex, "alpha", "Alpha Session")
	buildFake := func() *fakeAPI {
		api := immediateFakeAPI()
		api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
			return pageOf([]session.SessionSummary{summary}, offset, limit, 1, nil, false, nil), nil
		}
		api.overview = func(source, sessionID string) (session.SessionOverview, error) {
			return familyOverview(summary), nil
		}
		api.messages = func(source, sessionID string) ([]session.SessionMessage, error) {
			return familyMessages(), nil
		}
		api.events = func(source, sessionID string) ([]session.SessionEvent, error) {
			return []session.SessionEvent{}, nil
		}
		api.agentMsgs = func(source, sessionID, agentSessionID string) ([]session.SessionMessage, error) {
			if agentSessionID == "child-2" {
				marker := testMessage("empty-marker", "assistant", testBlock("output_text", withPayload(map[string]any{"type": "subagent_started", "session_id": "child-2", "title": "Explore"})))
				return []session.SessionMessage{marker}, nil
			}
			return agentMessagesFor(agentSessionID, "Explore"), nil
		}
		return api
	}

	t.Run("tabs disambiguate and dialog loads full agent messages", func(t *testing.T) {
		api := buildFake()
		gate := newGate()
		baseAgentMsgs := api.agentMsgs
		api.agentMsgs = func(source, sessionID, agentSessionID string) ([]session.SessionMessage, error) {
			if agentSessionID == "child-1" {
				gate.wait()
			}
			return baseAgentMsgs(source, sessionID, agentSessionID)
		}
		app, _ := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		waitForText(t, app, "Root ask")
		waitForText(t, app, "Research")
		app.WaitFor("id:sessions-agent-tabs", 2*time.Second)
		for _, label := range []string{"Explore · child-1", "Explore · child-2", "Planner"} {
			if !containsText(app, label) {
				t.Errorf("agent tab %q missing: %v", label, app.Texts())
			}
		}
		if app.Exists("text:主 Agent") {
			t.Fatal("root agent should not show a tab")
		}

		// Opening from a tab uses the raw agent label and shows loading.
		app.Press("id:sessions-agent-tab-child-1")
		app.WaitFor("id:sessions-subagent-group-dialog", 2*time.Second)
		if scroll := app.WaitFor("id:sessions-subagent-group-body-scroll", 2*time.Second); scroll.Kind != nsgotest.KindScroll {
			t.Fatalf("family dialog body kind = %v, want scroll", scroll.Kind)
		}
		waitForText(t, app, "正在加载子代理内容...")
		waitForText(t, app, "子代理 · Explore")
		if containsText(app, "子代理 · Explore · child-1") {
			t.Fatal("dialog title must use raw agent label")
		}
		call, _ := api.lastCall("GetSessionAgentMessages")
		if call.SessionID != "alpha" || call.AgentSessionID != "child-1" {
			t.Fatalf("agent messages call = %+v", call)
		}
		gate.release()
		waitForText(t, app, "3 条消息")
		for _, want := range []string{"已读取", "/tmp/x1.go", "/tmp/x2.go", "Child conclusion child-1"} {
			if !containsText(app, want) {
				t.Errorf("flow missing %q: %v", want, app.Texts())
			}
		}
		if containsText(app, "过程") {
			t.Fatalf("subagent flow should not group tools: %v", app.Texts())
		}
		app.Press("id:sessions-subagent-dialog-close")
		app.WaitForGone("id:sessions-subagent-group-dialog", 2*time.Second)

		// Empty agent result shows count 0 and empty message.
		app.Press("id:sessions-agent-tab-child-2")
		app.WaitFor("id:sessions-subagent-group-dialog", 2*time.Second)
		waitForText(t, app, "0 条消息")
		waitForText(t, app, "该子代理暂无内容。")
		app.Press("id:sessions-subagent-dialog-close")
		app.WaitForGone("id:sessions-subagent-group-dialog", 2*time.Second)

		// Marker group entry shares the same dialog.
		app.Press("id:timeline-subagent-group-m1:group")
		app.WaitFor("id:sessions-subagent-group-dialog", 2*time.Second)
		waitForText(t, app, "子代理 · Research")
		waitForText(t, app, "3 条消息")
		call, _ = api.lastCall("GetSessionAgentMessages")
		if call.AgentSessionID != "child-1" {
			t.Fatalf("marker dialog agent call = %+v", call)
		}
	})

	t.Run("error fallback close reopen retry", func(t *testing.T) {
		api := buildFake()
		calls := 0
		api.agentMsgs = func(source, sessionID, agentSessionID string) ([]session.SessionMessage, error) {
			calls++
			if calls == 1 {
				return nil, errors.New("")
			}
			return agentMessagesFor(agentSessionID, "Explore"), nil
		}
		app, _ := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		waitForText(t, app, "Root ask")
		app.Press("id:sessions-agent-tab-child-1")
		waitForText(t, app, "加载子代理内容失败。")
		if app.Exists("id:sessions-subagent-error-retry") {
			t.Fatal("family dialog should not offer inline retry")
		}
		app.Press("id:sessions-subagent-dialog-close")
		app.WaitForGone("id:sessions-subagent-group-dialog", 2*time.Second)
		app.Press("id:sessions-agent-tab-child-1")
		waitForText(t, app, "3 条消息")
		if calls != 2 {
			t.Fatalf("agent message calls = %d, want 2", calls)
		}
	})

	t.Run("closing while loading drops late response", func(t *testing.T) {
		api := buildFake()
		gate := newGate()
		base := api.agentMsgs
		api.agentMsgs = func(source, sessionID, agentSessionID string) ([]session.SessionMessage, error) {
			gate.wait()
			return base(source, sessionID, agentSessionID)
		}
		app, st := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		waitForText(t, app, "Root ask")
		app.Press("id:sessions-agent-tab-child-1")
		waitForText(t, app, "正在加载子代理内容...")
		app.Press("id:sessions-subagent-dialog-close")
		app.WaitForGone("id:sessions-subagent-group-dialog", 2*time.Second)
		gate.release()
		app.Settle()
		app.WaitUntil(2*time.Second, func() bool {
			return readState(t, app, st, func(st *State) bool {
				return st.subagentPanel.Get() == nil && !st.subagentLoading.Get() && len(st.subagentItems.Get()) == 0
			})
		})
		if app.Exists("id:sessions-subagent-group-dialog") {
			t.Fatal("late response reopened dialog")
		}
	})

	t.Run("fast switching latest wins", func(t *testing.T) {
		api := buildFake()
		gate1, gate2 := newGate(), newGate()
		api.agentMsgs = func(source, sessionID, agentSessionID string) ([]session.SessionMessage, error) {
			if agentSessionID == "child-1" {
				gate1.wait()
				return agentMessagesFor("child-1", "Explore"), nil
			}
			gate2.wait()
			return agentMessagesFor("child-2", "Second Agent"), nil
		}
		app, st := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		waitForText(t, app, "Root ask")
		app.Press("id:sessions-agent-tab-child-1")
		waitForText(t, app, "正在加载子代理内容...")
		app.Post(func() { st.openSubagentDialog("child-2", "Second Agent") })
		app.Settle()
		waitForText(t, app, "子代理 · Second Agent")
		gate1.release()
		app.Settle()
		gate2.release()
		waitForText(t, app, "Child conclusion child-2")
		if containsText(app, "Child conclusion child-1") {
			t.Fatalf("stale agent response overwrote newer dialog: %v", app.Texts())
		}
	})

	t.Run("overview change closes dialog and tab switch keeps filter", func(t *testing.T) {
		api := buildFake()
		app, st := startSessionsApp(t, api, nsgotest.ManualFrames())
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		waitForText(t, app, "Root ask")
		app.Press("id:sessions-timeline-tab-events")
		app.WaitFor("id:sessions-event-timeline", 2*time.Second)
		app.Type("id:sessions-timeline-filter", "keep-me")
		app.Advance(300 * time.Millisecond)
		app.Press("id:sessions-agent-tab-child-1")
		app.WaitFor("id:sessions-subagent-group-dialog", 2*time.Second)
		waitForText(t, app, "3 条消息")
		if !app.Exists("id:sessions-event-timeline") {
			t.Fatal("agent tab click should not switch timeline tab")
		}
		if got := app.Find("id:sessions-timeline-filter").Text; got != "keep-me" {
			t.Fatalf("agent tab click changed filter = %q", got)
		}
		// Overview change closes the dialog automatically.
		app.Post(func() { st.loadDetail() })
		app.Settle()
		app.Advance(200 * time.Millisecond)
		app.WaitForGone("id:sessions-subagent-group-dialog", 2*time.Second)
		app.WaitUntil(2*time.Second, func() bool {
			return readState(t, app, st, func(st *State) bool { return st.subagentPanel.Get() == nil })
		})
	})
}
