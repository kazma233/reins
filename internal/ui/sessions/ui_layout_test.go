package sessions

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/session"
)

func TestSESSListHeaderActionsFitWindow(t *testing.T) {
	api := immediateFakeAPI()
	app, _ := startSessionsApp(t, api)
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	app.Find("id:page-header")
	headerFrame := app.Find("id:page-header").WindowFrame()
	ids := []string{
		"sessions-source-select",
		"sessions-search",
		"sessions-sort",
		"sessions-refresh",
	}
	prevRight := headerFrame.Origin.X
	for _, id := range ids {
		frame := app.Find("id:" + id).WindowFrame()
		if frame.Size.Width <= 0 || frame.Size.Height <= 0 {
			t.Fatalf("%s has empty frame %+v", id, frame)
		}
		if frame.Origin.X < headerFrame.Origin.X-0.5 || frame.Origin.Y < headerFrame.Origin.Y-0.5 ||
			frame.Origin.X+frame.Size.Width > headerFrame.Origin.X+headerFrame.Size.Width+0.5 ||
			frame.Origin.Y+frame.Size.Height > headerFrame.Origin.Y+headerFrame.Size.Height+0.5 {
			t.Fatalf("%s frame %+v outside header %+v", id, frame, headerFrame)
		}
		if frame.Origin.X < prevRight-0.5 {
			t.Fatalf("%s overlaps previous header action: x=%v prevRight=%v", id, frame.Origin.X, prevRight)
		}
		prevRight = frame.Origin.X + frame.Size.Width
	}
}

func TestSESSLongCardContentStaysInsideCard(t *testing.T) {
	updated := int64(1700000000000)
	longTitle := strings.Repeat("LongSessionTitle", 12)
	longModel := "very-long-model-name-for-overflow-" + strings.Repeat("x", 180)
	summary := session.SessionSummary{
		SourceApp:       session.SourceCodex,
		SourceSessionID: "long",
		Title:           longTitle,
		TranscriptPath:  "/tmp/long.jsonl",
		UpdatedAt:       &updated,
		Models:          []session.SessionModel{{Provider: "provider", Model: longModel}},
		TokenUsage:      &session.SessionTokenUsage{InputTokens: 110, OutputTokens: 20, CacheReadTokens: 1200, CacheWriteTokens: 40},
	}
	api := immediateFakeAPI()
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		return pageOf([]session.SessionSummary{summary}, offset, limit, 1, nil, false, nil), nil
	}
	app, _ := startSessionsApp(t, api)
	app.WaitFor("id:session-card-codex:long", 2*time.Second)
	card := app.Find("id:session-card-codex:long")
	cardFrame := card.WindowFrame()
	if cardFrame.Size.Width <= 0 || cardFrame.Size.Width > 1200.5 || cardFrame.Origin.X < -0.5 ||
		cardFrame.Origin.X+cardFrame.Size.Width > 1200.5 {
		t.Fatalf("card frame %+v outside window width", cardFrame)
	}
	title := app.Find("text:" + longTitle)
	if title.MaxLines != 4 {
		t.Fatalf("long title MaxLines = %d, want 4", title.MaxLines)
	}
	model := app.Find("id:session-card-codex:long >> text:" + longModel)
	if model.MaxLines != 1 {
		t.Fatalf("model badge MaxLines = %d, want 1", model.MaxLines)
	}
	for _, view := range []*nsgotest.View{title, model} {
		frame := view.WindowFrame()
		if frame.Origin.X < cardFrame.Origin.X-0.5 ||
			frame.Origin.X+frame.Size.Width > cardFrame.Origin.X+cardFrame.Size.Width+0.5 {
			t.Fatalf("text frame %+v overflows card frame %+v", frame, cardFrame)
		}
	}
}

func TestSESSEmptyStateCentersInContentArea(t *testing.T) {
	api := immediateFakeAPI()
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		return pageOf(nil, offset, limit, 0, nil, false, nil), nil
	}
	app, _ := startSessionsApp(t, api)
	waitForText(t, app, "该来源下暂无会话。")
	page := app.Find("id:sessions-list-page").WindowFrame()
	header := app.Find("id:page-header").WindowFrame()
	host := app.Find("id:sessions-list-empty").WindowFrame()
	text := app.Find("id:sessions-list-empty >> text:该来源下暂无会话。").WindowFrame()
	if host.Origin.Y < header.Origin.Y+header.Size.Height-0.5 || host.Size.Height < page.Size.Height-header.Size.Height-60 {
		t.Fatalf("empty state must fill the content area below the header: page=%+v header=%+v empty=%+v", page, header, host)
	}
	hostCenterX := host.Origin.X + host.Size.Width/2
	hostCenterY := host.Origin.Y + host.Size.Height/2
	textCenterX := text.Origin.X + text.Size.Width/2
	textCenterY := text.Origin.Y + text.Size.Height/2
	if math.Abs(float64(textCenterX-hostCenterX)) > 2 || math.Abs(float64(textCenterY-hostCenterY)) > 2 {
		t.Fatalf("empty state text must be centered vertically and horizontally: host=%+v text=%+v", host, text)
	}
}

func TestSESSLongDetailFieldsStayInsideOverviewCard(t *testing.T) {
	longTitle := strings.Repeat("LongDetailTitle", 10)
	longCwd := "/very/long/workspace/" + strings.Repeat("segment/", 40)
	longTranscript := "/tmp/" + strings.Repeat("transcript-", 80) + ".jsonl"
	longModel := "provider/" + strings.Repeat("model", 80)
	summary := testSummary(session.SourceCodex, "long", longTitle)
	summary.TranscriptPath = longTranscript
	summary.Cwd = &longCwd
	summary.Models = []session.SessionModel{{Provider: "provider", Model: strings.Repeat("model", 80)}}
	api := immediateFakeAPI()
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		return pageOf([]session.SessionSummary{summary}, offset, limit, 1, nil, false, nil), nil
	}
	api.overview = func(source, sessionID string) (session.SessionOverview, error) {
		return session.SessionOverview{
			Summary:     summary,
			SourcePaths: []string{longTranscript},
			Agents:      []session.SessionAgent{{SessionID: "long", Label: "Root", IsRoot: true}},
		}, nil
	}
	api.messages = func(source, sessionID string) ([]session.SessionMessage, error) {
		return []session.SessionMessage{}, nil
	}
	app, _ := startSessionsApp(t, api)
	app.WaitFor("id:session-card-codex:long", 2*time.Second)
	app.Press("id:session-card-codex:long")
	app.WaitFor("id:sessions-overview-card", 2*time.Second)
	app.WaitUntil(2*time.Second, func() bool { return !app.Exists("id:sessions-detail-loading") })
	cardFrame := app.Find("id:sessions-overview-card").WindowFrame()
	if cardFrame.Size.Width <= 0 || cardFrame.Origin.X < -0.5 ||
		cardFrame.Origin.X+cardFrame.Size.Width > 1200.5 {
		t.Fatalf("overview card frame %+v outside window width", cardFrame)
	}
	headerFrame := app.Find("id:page-header").WindowFrame()
	if app.Exists("id:sessions-detail-bar") {
		t.Fatal("session detail must use the unified page header instead of a separate back bar")
	}
	backFrame := app.Find("id:sessions-back").WindowFrame()
	titleFrame := app.Find("id:session-detail-title").WindowFrame()
	idFrame := app.Find("id:session-detail-session-id").WindowFrame()
	for _, frame := range []core.Bounds{backFrame, titleFrame, idFrame} {
		if frame.Origin.Y < headerFrame.Origin.Y-0.5 || frame.Origin.Y+frame.Size.Height > headerFrame.Origin.Y+headerFrame.Size.Height+0.5 {
			t.Fatalf("detail header content %+v outside unified header %+v", frame, headerFrame)
		}
	}
	if backFrame.Origin.X > titleFrame.Origin.X {
		t.Fatalf("back button must sit before the detail title: back=%+v title=%+v", backFrame, titleFrame)
	}
	views := []*nsgotest.View{
		app.Find("id:session-detail-title"),
		app.Find("id:session-detail-session-id"),
		app.Find("text:" + longCwd),
		app.Find("text:" + longModel),
	}
	for _, view := range views {
		frame := view.WindowFrame()
		if frame.Origin.X < -0.5 ||
			frame.Origin.X+frame.Size.Width > 1200.5 {
			t.Fatalf("detail field frame %+v overflows window", frame)
		}
	}
	app.Find("id:sessions-overview-card").WindowFrame()
	transcript := app.Find("id:sessions-transcript-path")
	if transcript == nil || transcript.MaxLines != 1 || transcript.Text != longTranscript {
		t.Fatalf("transcript path should stay one ellipsized line carrying the full value: %+v", transcript)
	}
	if frame := transcript.WindowFrame(); frame.Origin.X < cardFrame.Origin.X-0.5 ||
		frame.Origin.X+frame.Size.Width > cardFrame.Origin.X+cardFrame.Size.Width+0.5 {
		t.Fatalf("transcript path frame %+v overflows overview card %+v", frame, cardFrame)
	}
}

func TestSESSProcessRowsSurfacesAndNesting(t *testing.T) {
	messages := []session.SessionMessage{
		testMessage("m1", "user", testBlock("text", withText("Intro"))),
		testMessage("m2", "assistant", testBlock("thinking", withText("Think standalone"))),
		testMessage("m3", "assistant", testBlock("output_text", withText("Middle"))),
		testMessage("m4", "assistant", testBlock("tool_use", withTool("read", "c1"), withPayload(map[string]any{"input": map[string]any{"file_path": "/tmp/a.go"}}))),
		testMessage("m5", "assistant", testBlock("output_text", withText("After tool"))),
		testMessage("m6", "assistant",
			testBlock("tool_use", withTool("bash", "c2"), withPayload(map[string]any{"arguments": map[string]any{"command": "ls src"}})),
			testBlock("tool_use", withTool("read", "c3"), withPayload(map[string]any{"input": map[string]any{"file_path": "/tmp/b.go"}})),
		),
		testMessage("m7", "assistant", testBlock("output_text", withText("End"))),
	}
	app, _, _ := startTimelineSession(t, messages, []session.SessionEvent{})
	thinking := app.WaitFor("id:timeline-collapsed-m2:0", 2*time.Second)
	tool := app.WaitFor("id:timeline-tool-m4:0", 2*time.Second)
	group := app.WaitFor("id:timeline-process-m6:0:process", 2*time.Second)

	// 过程/思考/工具行使同一种内嵌底色，和卡片表面区分；过程组头另有描边。
	if thinking.Style.Background == 0 || thinking.Style.Background != tool.Style.Background || thinking.Style.Background != group.Style.Background {
		t.Fatalf("leaf and process rows must share a visible inset background: thinking=%v tool=%v group=%v",
			thinking.Style.Background, tool.Style.Background, group.Style.Background)
	}
	if thinking.Style.BorderWidth != 0 || tool.Style.BorderWidth != 0 || group.Style.BorderWidth != 1 {
		t.Fatalf("only the process group header should carry a border: thinking=%v tool=%v group=%v",
			thinking.Style.BorderWidth, tool.Style.BorderWidth, group.Style.BorderWidth)
	}
	// 所有顶层行都从时间线内容左缘起铺满宽度，底色块面才和正文左边对齐。
	flowFrame := app.Find("id:sessions-message-flow").WindowFrame()
	for id, view := range map[string]*nsgotest.View{
		"timeline-collapsed-m2:0":       thinking,
		"timeline-tool-m4:0":            tool,
		"timeline-process-m6:0:process": group,
	} {
		frame := view.WindowFrame()
		if math.Abs(float64(frame.Origin.X-flowFrame.Origin.X)) > 0.5 ||
			math.Abs(float64((frame.Origin.X+frame.Size.Width)-(flowFrame.Origin.X+flowFrame.Size.Width))) > 0.5 {
			t.Fatalf("%s must span the timeline content width: row=%+v flow=%+v", id, frame, flowFrame)
		}
	}

	// 展开过程组：左侧竖线 + 缩进把子行标成从属，子行仍保持底色。
	app.Press("id:timeline-process-m6:0:process")
	body := app.WaitFor("id:timeline-process-body-m6:0:process", 2*time.Second)
	child := app.WaitFor("id:timeline-tool-m6:0", 2*time.Second)
	groupFrame := app.Find("id:timeline-process-m6:0:process").WindowFrame()
	bodyFrame := body.WindowFrame()
	childFrame := child.WindowFrame()
	if bodyFrame.Origin.X <= groupFrame.Origin.X+8 {
		t.Fatalf("expanded process body must be indented under the header: body=%+v header=%+v", bodyFrame, groupFrame)
	}
	if childFrame.Origin.X <= groupFrame.Origin.X+20 {
		t.Fatalf("process child rows must be indented past the guide line: child=%+v header=%+v", childFrame, groupFrame)
	}
	if child.Style.Background == 0 || child.Style.Background != thinking.Style.Background {
		t.Fatalf("nested process child must keep the inset row background: %v", child.Style.Background)
	}
	if body.Style.Borders.Left != 2 && body.Style.BorderWidth != 2 {
		t.Fatalf("expanded process body needs a left guide line: style=%+v", body.Style)
	}
	// 展开后组头保留强调描边，仍只有一个描边层级。
	if expanded := app.Find("id:timeline-process-m6:0:process"); expanded.Style.BorderWidth != 1 {
		t.Fatalf("expanded process header border width = %v", expanded.Style.BorderWidth)
	}
}

func TestSESSOverviewHasNoNestedCardSurface(t *testing.T) {
	summary := testSummary(session.SourceCodex, "alpha", "Alpha Session")
	api := immediateFakeAPI()
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		return pageOf([]session.SessionSummary{summary}, offset, limit, 1, nil, false, nil), nil
	}
	api.overview = func(source, sessionID string) (session.SessionOverview, error) {
		return richOverview(summary), nil
	}
	api.messages = func(source, sessionID string) ([]session.SessionMessage, error) {
		return []session.SessionMessage{testMessage("m1", "assistant", testBlock("output_text", withText("你好")))}, nil
	}
	api.events = func(source, sessionID string) ([]session.SessionEvent, error) { return []session.SessionEvent{}, nil }
	app, _ := startSessionsApp(t, api)
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	app.Press("id:session-card-codex:alpha")
	app.WaitFor("id:sessions-overview-card", 2*time.Second)
	app.WaitFor("id:session-detail-title", 2*time.Second)

	root := app.Find("id:sessions-overview-card")
	if root.Style.BorderWidth == 0 || root.Style.CornerRadius != ui.RadiusCard {
		t.Fatalf("overview card surface invalid: style=%+v", root.Style)
	}
	var walk func(v *nsgotest.View)
	walk = func(v *nsgotest.View) {
		for _, child := range v.Children {
			// 整卡 body 不再包一层带圆角和填底的 Inset/Card（卡片套卡片）。
			if child != root && child.Style.Background != 0 && child.Style.CornerRadius > 0 {
				t.Fatalf("overview card contains a nested rounded surface: id=%q style=%+v frame=%+v",
					child.Props.TestID, child.Style, child.WindowFrame())
			}
			walk(child)
		}
	}
	walk(root)
}

func TestSESSLongTimelineRowStaysInsideTimelineCard(t *testing.T) {
	longArg := strings.Repeat("very-long-command-argument ", 120)
	summary := testSummary(session.SourceCodex, "long", "Long Timeline")
	api := immediateFakeAPI()
	api.list = func(source string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
		return pageOf([]session.SessionSummary{summary}, offset, limit, 1, nil, false, nil), nil
	}
	api.overview = func(source, sessionID string) (session.SessionOverview, error) {
		return timelineOverview(summary), nil
	}
	api.messages = func(source, sessionID string) ([]session.SessionMessage, error) {
		return []session.SessionMessage{
			testMessage("m1", "assistant", testBlock("tool_use", withTool("bash", "c1"), withPayload(map[string]any{
				"arguments": map[string]any{"command": longArg},
			}))),
		}, nil
	}
	api.events = func(source, sessionID string) ([]session.SessionEvent, error) {
		return []session.SessionEvent{}, nil
	}
	app, _ := startSessionsApp(t, api)
	app.WaitFor("id:session-card-codex:long", 2*time.Second)
	app.Press("id:session-card-codex:long")
	app.WaitFor("id:sessions-timeline-card", 2*time.Second)
	app.WaitFor("id:timeline-tool-m1:0", 2*time.Second)
	cardFrame := app.Find("id:sessions-timeline-card").WindowFrame()
	for _, view := range []*nsgotest.View{
		app.Find("id:timeline-tool-m1:0"),
		app.Find("id:timeline-tool-wrap-m1:0 >> text:/very-long-command-argument/"),
	} {
		if frame := view.WindowFrame(); frame.Origin.X < cardFrame.Origin.X-0.5 ||
			frame.Origin.X+frame.Size.Width > cardFrame.Origin.X+cardFrame.Size.Width+0.5 {
			t.Fatalf("timeline row frame %+v overflows timeline card %+v", frame, cardFrame)
		}
	}
}
