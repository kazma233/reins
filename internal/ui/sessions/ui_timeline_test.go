package sessions

import (
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/session"
)

func timelineMessagesFixture() []session.SessionMessage {
	return []session.SessionMessage{
		testMessage("m1", "user", testBlock("text", withText("Question alpha"))),
		testMessage("m2", "assistant",
			testBlock("tool_use", withTool("bash", "c1"), withPayload(map[string]any{"arguments": map[string]any{"command": "ls src"}})),
			testBlock("tool_use", withTool("read", "c2"), withPayload(map[string]any{"input": map[string]any{"file_path": "/tmp/a.go"}})),
		),
		testMessage("m3", "toolResult",
			testBlock("tool_result", withTool("bash", "c1"), withText("src/main.go")),
			testBlock("tool_result", withTool("read", "c2"), withText("package main")),
		),
		testMessage("m4", "assistant", testBlock("output_text", withText("## Heading\n\n| a |\n| - |\n| 1 |\n\n~~strike~~\n\n- [x] done"))),
		testMessage("m5", "user",
			testBlock("context_injection", withText("Injected context text")),
			testBlock("local_command", withText("/exit")),
		),
		testMessage("m6", "user",
			testBlock("image", withText("data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Y9Zfp8AAAAASUVORK5CYII="), withPayload(map[string]any{"image_url": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Y9Zfp8AAAAASUVORK5CYII="})),
			testBlock("image", withText("https://example.com/pic.png"), withPayload(map[string]any{"url": "https://example.com/pic.png"})),
			testBlock("message_error", withText("This operation was aborted"), withPayload(map[string]any{"role": "assistant", "model": "deepseek-flash"})),
		),
	}
}

func timelineEventsFixture() []session.SessionEvent {
	ts := int64(1700000000000)
	child2 := "child-2"
	return []session.SessionEvent{
		{ID: "e1", Kind: "subagent_started", Summary: "Subagent started", Timestamp: &ts, Payload: map[string]any{"session_id": "child-1", "x": 1}},
		{ID: "e2", Kind: "Error run", Summary: "Failed run", Timestamp: nil, Payload: nil},
		{ID: "e3", Kind: "tool_run", Summary: "Ran tool", Timestamp: &ts, SessionID: &child2, Payload: map[string]any{"session_id": "from-payload", "a": "b"}},
	}
}

func timelineOverview(summary session.SessionSummary) session.SessionOverview {
	return session.SessionOverview{
		Summary:     summary,
		SourcePaths: []string{summary.TranscriptPath},
		Agents: []session.SessionAgent{
			{SessionID: summary.SourceSessionID, Label: "Root", IsRoot: true},
			{SessionID: "child-1", Label: "Explore"},
			{SessionID: "child-2", Label: "Planner"},
		},
	}
}

func startTimelineSession(t *testing.T, messages []session.SessionMessage, events []session.SessionEvent, opts ...nsgotest.Option) (*nsgotest.App, *State, *fakeAPI) {
	t.Helper()
	api := immediateFakeAPI()
	summary := testSummary(session.SourceCodex, "alpha", "Alpha Session")
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		items := []session.SessionSummary{summary}
		return pageOf(items, offset, limit, len(items), nil, false, nil), nil
	}
	api.overview = func(source, sessionID string) (session.SessionOverview, error) {
		return timelineOverview(summary), nil
	}
	api.messages = func(source, sessionID string) ([]session.SessionMessage, error) {
		return messages, nil
	}
	api.events = func(source, sessionID string) ([]session.SessionEvent, error) {
		return events, nil
	}
	app, st := startSessionsApp(t, api, opts...)
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	app.Press("id:session-card-codex:alpha")
	app.WaitFor("id:sessions-detail-page", 2*time.Second)
	app.WaitUntil(2*time.Second, func() bool { return !app.Exists("id:sessions-detail-loading") })
	return app, st, api
}

func matchAnyText(app *nsgotest.App, pattern string) bool {
	re := regexp.MustCompile(pattern)
	for _, text := range app.Texts() {
		if re.MatchString(text) {
			return true
		}
	}
	return false
}

func TestSESS09TimelineTabsFilterDebounceAndCounts(t *testing.T) {
	app, _, _ := startTimelineSession(t, timelineMessagesFixture(), timelineEventsFixture(), nsgotest.ManualFrames())
	waitForText(t, app, "已显示 9 条消息")
	if got := app.Find("id:sessions-timeline-filter").Input.Placeholder; got != "按消息内容、工具名、块类型筛选" {
		t.Fatalf("messages filter placeholder = %q", got)
	}
	waitForText(t, app, "查询 1 · 命令 1")
	if containsText(app, "ls src") {
		t.Fatalf("tool rows should be hidden inside collapsed process group: %v", app.Texts())
	}

	app.Type("id:sessions-timeline-filter", "ls src")
	app.Advance(299 * time.Millisecond)
	app.Settle()
	if !app.Exists("id:sessions-messages-count") || !containsText(app, "已显示 9 条消息") {
		t.Fatalf("filter applied before 300ms: %v", app.Texts())
	}
	app.Advance(1 * time.Millisecond)
	app.WaitUntil(2*time.Second, func() bool {
		return matchAnyText(app, `^匹配 1 / 9 条消息$`)
	})
	if containsText(app, "查询 1 · 命令 1") {
		t.Fatalf("filtered view should not group process items: %v", app.Texts())
	}
	if !containsText(app, "运行命令") || !containsText(app, "ls src") {
		t.Fatalf("matching tool row should render directly: %v", app.Texts())
	}

	// Switch to raw tab: the filter is preserved and applied immediately.
	app.Press("id:sessions-timeline-tab-events")
	app.WaitFor("id:sessions-event-timeline", 2*time.Second)
	if got := app.Find("id:sessions-timeline-filter").Input.Placeholder; got != "按记录类型、摘要、载荷筛选" {
		t.Fatalf("raw filter placeholder = %q", got)
	}
	waitForText(t, app, "没有匹配“ls src”的记录。")
	if app.Exists("id:sessions-events-count") {
		t.Fatal("event count should hide with zero filtered events")
	}

	// Clearing filter restores events after the 300ms debounce.
	app.Clear("id:sessions-timeline-filter")
	app.Advance(300 * time.Millisecond)
	waitForText(t, app, "已显示 3 条记录")
	waitForText(t, app, "Subagent started")
	waitForText(t, app, "Failed run")
	waitForText(t, app, "Ran tool")

	// Filter events by payload/session search text.
	app.Type("id:sessions-timeline-filter", "child-1")
	app.Advance(300 * time.Millisecond)
	app.WaitUntil(2*time.Second, func() bool {
		return matchAnyText(app, `^匹配 1 条记录$`)
	})
	if containsText(app, "Failed run") || containsText(app, "Ran tool") {
		t.Fatalf("event filter kept wrong rows: %v", app.Texts())
	}

	// Back to messages tab keeps the same filter and re-evaluates it.
	app.Press("id:sessions-timeline-tab-messages")
	app.WaitFor("id:sessions-message-timeline", 2*time.Second)
	if got := app.Find("id:sessions-timeline-filter").Input.Placeholder; got != "按消息内容、工具名、块类型筛选" {
		t.Fatalf("messages filter placeholder after tab switch = %q", got)
	}
	waitForText(t, app, "没有匹配“child-1”的消息。")
	app.WaitUntil(2*time.Second, func() bool {
		return matchAnyText(app, `^匹配 0 / 9 条消息$`)
	})

	// No match on raw uses the trimmed raw query.
	app.Type("id:sessions-timeline-filter", "zzz")
	app.Press("id:sessions-timeline-tab-events")
	app.Advance(300 * time.Millisecond)
	waitForText(t, app, "没有匹配“child-1zzz”的记录。")

	// Event errors and empty states keep both error and empty/rows visible.
	t.Run("message and event errors are reported separately", func(t *testing.T) {
		api := immediateFakeAPI()
		summary := testSummary(session.SourceCodex, "alpha", "Alpha Session")
		api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
			return pageOf([]session.SessionSummary{summary}, offset, limit, 1, nil, false, nil), nil
		}
		api.overview = func(source, sessionID string) (session.SessionOverview, error) {
			return timelineOverview(summary), nil
		}
		api.messages = func(source, sessionID string) ([]session.SessionMessage, error) {
			return nil, errors.New("")
		}
		api.events = func(source, sessionID string) ([]session.SessionEvent, error) {
			return nil, errors.New("")
		}
		app, _ := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		waitForText(t, app, "加载会话时间线失败。")
		waitForText(t, app, "当前暂无消息。")
		app.Press("id:sessions-timeline-tab-events")
		waitForText(t, app, "加载会话记录失败。")
		waitForText(t, app, "当前暂无记录。")
		messageCalls := api.countMethod("GetSessionMessages")
		eventCalls := api.countMethod("GetSessionEvents")
		app.Advance(500 * time.Millisecond)
		if api.countMethod("GetSessionMessages") != messageCalls || api.countMethod("GetSessionEvents") != eventCalls {
			t.Fatal("timeline errors should not auto-retry")
		}
	})
}

func TestSESS10MessageTimelineRowsAndMarkdown(t *testing.T) {
	app, _, api := startTimelineSession(t, timelineMessagesFixture(), timelineEventsFixture())
	waitForText(t, app, "已显示 9 条消息")
	waitForText(t, app, "Question alpha")
	waitForText(t, app, "This operation was aborted")

	// Text markdown renders GFM tables/task lists/strikethrough and raw text content.
	if !containsText(app, "Heading") || !containsText(app, "strike") || !containsText(app, "done") {
		t.Fatalf("markdown text missing: %v", app.Texts())
	}
	// Images: inline data URI image plus caption; external reference stays collapsed.
	app.WaitFor("id:timeline-image-m6:1", 2*time.Second)
	if containsText(app, `"url": "https://example.com/pic.png"`) {
		t.Fatalf("external image payload rendered before expansion: %v", app.Texts())
	}
	waitForText(t, app, "图片")
	app.Press("id:timeline-image-m6:1")
	waitForText(t, app, `"url": "https://example.com/pic.png"`)
	app.Press("id:timeline-image-m6:1")
	app.WaitUntil(2*time.Second, func() bool { return !containsText(app, `"url": "https://example.com/pic.png"`) })

	// Process groups expand individually; children expand independently.
	app.Press("text:查询 1 · 命令 1")
	waitForText(t, app, "运行命令")
	waitForText(t, app, "已读取")
	if !containsText(app, "ls src") || !containsText(app, "/tmp/a.go") {
		t.Fatalf("tool summaries missing after group expand: %v", app.Texts())
	}
	if containsText(app, "src/main.go") {
		t.Fatalf("tool detail visible before expanding child row: %v", app.Texts())
	}
	app.Press("id:timeline-tool-m2:0")
	waitForText(t, app, "src/main.go")
	// Error row always shows text; expansion reveals payload detail.
	waitForText(t, app, "This operation was aborted")
	if containsText(app, "deepseek-flash") {
		t.Fatalf("error detail should be hidden before expansion: %v", app.Texts())
	}
	app.Press("id:timeline-error-m6:2")
	waitForText(t, app, "deepseek-flash")
	// Collapse group hides children again.
	app.Press("text:查询 1 · 命令 1")
	app.WaitUntil(2*time.Second, func() bool { return !containsText(app, "运行命令") })

	// Context collapsed group expands to raw pre body.
	app.Press("text:其他 2")
	waitForText(t, app, "Injected context text")

	// Filter match expands a tool row without process grouping.
	app.Type("id:sessions-timeline-filter", "package main")
	app.Advance(300 * time.Millisecond)
	waitForText(t, app, "已读取")
	waitForText(t, app, "/tmp/a.go")
	app.WaitUntil(2*time.Second, func() bool { return matchAnyText(app, `^匹配 1 / 9 条消息$`) })
	app.Press("id:timeline-tool-m2:1")
	waitForText(t, app, "package main")

	// 返回列表再点同一会话：overview 未变化，不重取也不清空过滤/时间线状态。
	overviewCalls := api.countMethod("GetSessionOverview")
	messageCalls := api.countMethod("GetSessionMessages")
	app.Press("id:sessions-back")
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	app.Press("id:session-card-codex:alpha")
	app.WaitFor("id:sessions-message-timeline", 2*time.Second)
	app.WaitUntil(2*time.Second, func() bool { return matchAnyText(app, `^匹配 1 / 9 条消息$`) })
	if got := app.Find("id:sessions-timeline-filter").Text; got != "package main" {
		t.Fatalf("same-session reopen must preserve filter, got %q", got)
	}
	if api.countMethod("GetSessionOverview") != overviewCalls || api.countMethod("GetSessionMessages") != messageCalls {
		t.Fatalf("same-session reopen re-fetched: %+v", api.Calls())
	}
	// 清空过滤后恢复完整时间线。
	app.Clear("id:sessions-timeline-filter")
	app.Advance(300 * time.Millisecond)
	waitForText(t, app, "已显示 9 条消息")

	t.Run("collapsed thinking uses markdown and system prompt expands body not summary", func(t *testing.T) {
		summary := testSummary(session.SourceCodex, "alpha", "Alpha Session")
		api := immediateFakeAPI()
		api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
			return pageOf([]session.SessionSummary{summary}, offset, limit, 1, nil, false, nil), nil
		}
		api.overview = func(source, sessionID string) (session.SessionOverview, error) {
			return timelineOverview(summary), nil
		}
		api.messages = func(source, sessionID string) ([]session.SessionMessage, error) {
			return []session.SessionMessage{
				testMessage("m1", "assistant", testBlock("thinking", withText("Thinking **secret**"))),
				testMessage("m2", "system", testBlock("system_prompt", withText("共 3 部分：摘要行\n\n## body\nActual system body"))),
			}, nil
		}
		api.events = func(source, sessionID string) ([]session.SessionEvent, error) {
			return []session.SessionEvent{}, nil
		}
		app, _ := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		waitForText(t, app, "思考 1 · 其他 1")
		app.Press("text:思考 1 · 其他 1")
		waitForText(t, app, "思考")
		waitForText(t, app, "系统提示")
		app.Press("id:timeline-collapsed-m1:0")
		waitForText(t, app, "Thinking secret")
		app.Press("id:timeline-collapsed-m2:0")
		waitForText(t, app, "Actual system body")
		body := app.Find("text:Actual system body").Text
		if strings.Contains(body, "共 3 部分：摘要行") || !strings.HasPrefix(body, "## body") {
			t.Fatalf("system prompt expansion body = %q", body)
		}
	})

	t.Run("image inline data and markdown raw html escaping", func(t *testing.T) {
		summary := testSummary(session.SourceCodex, "alpha", "Alpha Session")
		api := immediateFakeAPI()
		api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
			return pageOf([]session.SessionSummary{summary}, offset, limit, 1, nil, false, nil), nil
		}
		api.overview = func(source, sessionID string) (session.SessionOverview, error) {
			return timelineOverview(summary), nil
		}
		api.messages = func(source, sessionID string) ([]session.SessionMessage, error) {
			return []session.SessionMessage{
				testMessage("m1", "assistant", testBlock("output_text", withText("<b>x</b>\n\n<script>alert(1)</script>"))),
				testMessage("m2", "user", testBlock("image", withText("data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Y9Zfp8AAAAASUVORK5CYII="), withPayload(map[string]any{"image_url": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Y9Zfp8AAAAASUVORK5CYII="}))),
			}, nil
		}
		api.events = func(source, sessionID string) ([]session.SessionEvent, error) { return []session.SessionEvent{}, nil }
		app, _ := startSessionsApp(t, api)
		app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
		app.Press("id:session-card-codex:alpha")
		waitForText(t, app, "<b>x</b>")
		waitForText(t, app, "<script>alert(1)</script>")
		image := app.WaitFor("id:sessions-inline-image-m2:0", 2*time.Second)
		if image.Kind != nsgotest.KindImage || image.Props.Label != "会话中的图片" {
			t.Fatalf("inline image view = kind %v label %q", image.Kind, image.Props.Label)
		}
		if app.Exists(`text:"x"`) {
			t.Fatal("raw html must not produce element text")
		}
	})
}

func TestSESS12RawEventTimeline(t *testing.T) {
	app, _, _ := startTimelineSession(t, timelineMessagesFixture(), timelineEventsFixture())
	waitForText(t, app, "已显示 9 条消息")
	// Bigger UI test window: switch to raw tab.
	app.Press("id:sessions-timeline-tab-events")
	waitForText(t, app, "已显示 3 条记录")
	waitForText(t, app, "Subagent started")
	waitForText(t, app, "Failed run")
	waitForText(t, app, "Ran tool")
	waitForText(t, app, "未知")
	if !containsText(app, "子代理") {
		t.Fatalf("lifecycle badge missing: %v", app.Texts())
	}
	if !containsText(app, "Explore") {
		t.Fatalf("agent chip label missing: %v", app.Texts())
	}
	if containsText(app, "from-payload") && !containsText(app, `"session_id": "from-payload"`) {
		t.Fatalf("payload pre text missing: %v", app.Texts())
	}
	if !containsText(app, `"x": 1`) || !containsText(app, `"a": "b"`) {
		t.Fatalf("payload pre missing: %v", app.Texts())
	}
	// Failed run has null payload: no pre block for it; other events show payload JSON.
	// Kind danger color differs from neutral.
	danger := app.Find("text:Error run").TextStyle
	neutral := app.Find("text:tool_run").TextStyle
	if danger.Color == neutral.Color {
		t.Fatalf("danger kind should use danger color, both %v", danger.Color)
	}

	// Filter applies from payload/session text immediately after debounce.
	app.Type("id:sessions-timeline-filter", "from-payload")
	app.Advance(300 * time.Millisecond)
	waitForText(t, app, "匹配 1 条记录")
	if containsText(app, "Failed run") {
		t.Fatalf("filtered raw events kept nonmatching row: %v", app.Texts())
	}
}
