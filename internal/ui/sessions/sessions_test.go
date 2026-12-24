package sessions

import (
	"strings"
	"testing"

	"reins/internal/session"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) {
	nsgotest.Main(m)
}

func strPtr(value string) *string { return &value }
func boolPtr(value bool) *bool    { return &value }
func int64Ptr(value int64) *int64 { return &value }
func intPtr(value int) *int       { return &value }

func testMessage(id, role string, blocks ...session.ContentBlock) session.SessionMessage {
	return session.SessionMessage{
		ID:        id,
		Role:      role,
		Timestamp: int64Ptr(1),
		SessionID: strPtr("root"),
		Blocks:    blocks,
	}
}

func testBlock(kind string, opts ...func(*session.ContentBlock)) session.ContentBlock {
	block := session.ContentBlock{Kind: kind, Payload: nil}
	for _, opt := range opts {
		opt(&block)
	}
	return block
}

func withText(text string) func(*session.ContentBlock) {
	return func(block *session.ContentBlock) { block.Text = strPtr(text) }
}

func withTool(name, callID string) func(*session.ContentBlock) {
	return func(block *session.ContentBlock) {
		if name != "" {
			block.ToolName = strPtr(name)
		}
		if callID != "" {
			block.ToolCallID = strPtr(callID)
		}
	}
}

func withPayload(payload any) func(*session.ContentBlock) {
	return func(block *session.ContentBlock) { block.Payload = payload }
}

func withIsError(value bool) func(*session.ContentBlock) {
	return func(block *session.ContentBlock) { block.IsError = boolPtr(value) }
}

func itemsOfKind(items []timelineItem, kind timelineKind) []timelineItem {
	var out []timelineItem
	for _, item := range items {
		if item.Kind == kind {
			out = append(out, item)
		}
	}
	return out
}

func TestSESS11TimelineGroupingRules(t *testing.T) {
	t.Run("pairs separate call and result messages", func(t *testing.T) {
		items := buildTimelineItems([]session.SessionMessage{
			testMessage("m1", "user", testBlock("text", withText("帮我查"))),
			testMessage("m2", "assistant",
				testBlock("thinking", withText("先看目录")),
				testBlock("tool_use", withTool("bash", "call-1"), withPayload(map[string]any{
					"type": "toolCall", "id": "call-1", "name": "bash", "arguments": map[string]any{"command": "ls -la"},
				})),
			),
			testMessage("m3", "toolResult",
				testBlock("tool_result", withText("total 0"), withTool("bash", "call-1"), withIsError(false)),
			),
			testMessage("m4", "assistant", testBlock("output_text", withText("目录是空的"))),
		})
		tools := itemsOfKind(items, kindTool)
		if len(tools) != 1 {
			t.Fatalf("tools = %d, want 1", len(tools))
		}
		tool := tools[0]
		if tool.Label != "运行命令" || tool.Summary != "ls -la" || tool.Status != "ok" {
			t.Fatalf("tool = %+v", tool)
		}
		if !strings.Contains(tool.DetailText, "ls -la") || !strings.Contains(tool.DetailText, "total 0") ||
			!strings.Contains(tool.DetailText, toolRowResultSeparator) {
			t.Fatalf("detailText = %q", tool.DetailText)
		}
		if got := len(itemsOfKind(items, kindText)); got != 2 {
			t.Fatalf("texts = %d, want 2", got)
		}
		thinking := itemsOfKind(items, kindCollapsedBlock)
		if len(thinking) != 1 || thinking[0].Label != "思考" || !thinking[0].Markdown {
			t.Fatalf("thinking = %+v", thinking)
		}
	})

	t.Run("pairs claude results on user messages with error flag", func(t *testing.T) {
		items := buildTimelineItems([]session.SessionMessage{
			testMessage("c1", "assistant", testBlock("tool_use", withTool("Read", "tu_1"), withPayload(map[string]any{
				"type": "tool_use", "id": "tu_1", "name": "Read", "input": map[string]any{"file_path": "/tmp/a.py"},
			}))),
			testMessage("c2", "user", testBlock("tool_result", withText("file content"), withTool("", "tu_1"), withPayload(map[string]any{
				"type": "tool_result", "tool_use_id": "tu_1", "is_error": true,
			}))),
		})
		tools := itemsOfKind(items, kindTool)
		if len(tools) != 1 {
			t.Fatalf("tools = %d", len(tools))
		}
		if tools[0].Label != "已读取" || tools[0].Summary != "/tmp/a.py" || tools[0].Status != "error" {
			t.Fatalf("tool = %+v", tools[0])
		}
		if len(itemsOfKind(items, kindText)) != 0 {
			t.Fatalf("unexpected user text from tool result")
		}
	})

	t.Run("merges opencode call and output in one message", func(t *testing.T) {
		items := buildTimelineItems([]session.SessionMessage{
			testMessage("o1", "assistant",
				testBlock("function_call", withText("args"), withTool("bash", "oc_1"), withPayload(map[string]any{
					"type": "tool", "tool": "bash", "callID": "oc_1", "input": map[string]any{"command": "pwd"},
				})),
				testBlock("function_call_output", withText("/home"), withTool("bash", "oc_1"), withPayload(map[string]any{
					"type": "tool", "tool": "bash", "callID": "oc_1", "output": "/home",
				})),
			),
		})
		tools := itemsOfKind(items, kindTool)
		if len(tools) != 1 || tools[0].Status != "ok" || !strings.Contains(tools[0].DetailText, "/home") {
			t.Fatalf("tools = %+v", tools)
		}
	})

	t.Run("orphan result and unmatched call", func(t *testing.T) {
		orphan := buildTimelineItems([]session.SessionMessage{
			testMessage("x1", "tool", testBlock("function_call_output", withText("done"), withPayload(map[string]any{
				"type": "function_call_output", "call_id": "call_9", "output": "done",
			}))),
		})
		rows := itemsOfKind(orphan, kindTool)
		if len(rows) != 1 || rows[0].Status != "ok" || rows[0].ToolName != "tool" {
			t.Fatalf("orphan = %+v", rows)
		}
		unmatched := buildTimelineItems([]session.SessionMessage{
			testMessage("x2", "tool", testBlock("function_call", withTool("bash", "call_10"), withPayload(map[string]any{
				"type": "function_call", "name": "bash", "call_id": "call_10", "arguments": `{"command":"rm -rf /"}`,
			}))),
		})
		rows = itemsOfKind(unmatched, kindTool)
		if len(rows) != 1 || rows[0].Status != "no-result" || rows[0].Label != "运行命令" || rows[0].Summary != "rm -rf /" {
			t.Fatalf("unmatched = %+v", rows)
		}
	})

	t.Run("subagent run entries suppress tool rows", func(t *testing.T) {
		items := buildTimelineItems([]session.SessionMessage{
			testMessage("s1", "assistant", testBlock("tool_use", withTool("subagent", "call-sub"), withPayload(map[string]any{
				"type": "toolCall", "id": "call-sub", "name": "subagent", "arguments": map[string]any{"agent": "scout"},
			}))),
			testMessage("s2", "toolResult", testBlock("subagent_run", withText("报告"), withTool("subagent", "call-sub"), withPayload(map[string]any{
				"mode": "single",
				"runs": []any{map[string]any{
					"agent": "scout", "agentSource": "project", "task": "梳理代码库\n第二步",
					"exitCode": 0, "stopReason": "stop", "nestedMessages": []any{},
				}},
			}))),
		})
		if len(itemsOfKind(items, kindTool)) != 0 {
			t.Fatalf("subagent call row not suppressed")
		}
		entries := itemsOfKind(items, kindSubagent)
		if len(entries) != 1 || entries[0].Label != "scout" || entries[0].Status != "ok" || entries[0].Title == nil || *entries[0].Title != "梳理代码库" {
			t.Fatalf("entries = %+v", entries)
		}
	})

	t.Run("parallel subagent runs keep unique keys and statuses", func(t *testing.T) {
		runs := make([]any, 0, 6)
		for i := range 6 {
			task := "只读研究任务 " + string(rune('0'+i))
			exit := 0
			if i == 3 {
				exit = 1
			}
			runs = append(runs, map[string]any{
				"agent": "research", "task": task, "exitCode": exit, "nestedMessages": []any{},
			})
		}
		items := buildTimelineItems([]session.SessionMessage{
			testMessage("s1", "toolResult", testBlock("subagent_run", withText("Parallel: 5/6 succeeded"), withTool("subagent", "call-sub"), withPayload(map[string]any{"runs": runs}))),
		})
		entries := itemsOfKind(items, kindSubagent)
		if len(entries) != 6 {
			t.Fatalf("entries = %d, want 6", len(entries))
		}
		keys := map[string]bool{}
		for i, entry := range entries {
			if keys[entry.Key] {
				t.Fatalf("duplicate key %q", entry.Key)
			}
			keys[entry.Key] = true
			if entry.Title == nil || *entry.Title != "只读研究任务 "+string(rune('0'+i)) {
				t.Fatalf("entry %d title = %v", i, entry.Title)
			}
			want := "ok"
			if i == 3 {
				want = "error"
			}
			if entry.Status != want {
				t.Fatalf("entry %d status = %q, want %q", i, entry.Status, want)
			}
		}
	})

	t.Run("non-zero exit code marks failure", func(t *testing.T) {
		entryFor := func(run map[string]any) timelineItem {
			items := buildTimelineItems([]session.SessionMessage{
				testMessage("s1", "toolResult", testBlock("subagent_run", withText("报告"), withTool("subagent", "call-sub"), withPayload(map[string]any{
					"mode": "single", "runs": []any{run},
				}))),
			})
			return itemsOfKind(items, kindSubagent)[0]
		}
		if got := entryFor(map[string]any{"agent": "general", "task": "评审变更", "exitCode": 1, "stderr": `Unknown agent: "general".`, "nestedMessages": []any{}}); got.Status != "error" {
			t.Fatalf("exit 1 status = %q", got.Status)
		}
		if got := entryFor(map[string]any{"agent": "scout", "exitCode": 127, "nestedMessages": []any{}}); got.Status != "error" {
			t.Fatalf("exit 127 status = %q", got.Status)
		}
		if got := entryFor(map[string]any{"agent": "scout", "nestedMessages": []any{}}); got.Status != "ok" {
			t.Fatalf("missing exit status = %q", got.Status)
		}
		if got := entryFor(map[string]any{"agent": "scout", "exitCode": 0, "stopReason": "error", "nestedMessages": []any{}}); got.Status != "error" {
			t.Fatalf("stopReason error status = %q", got.Status)
		}
	})

	t.Run("nested subagent stream expands every row", func(t *testing.T) {
		nested := []any{
			map[string]any{"id": "e-r0-m0", "role": "user", "sessionId": "root", "blocks": []any{
				map[string]any{"kind": "text", "text": "树理代码库"},
			}},
			map[string]any{"id": "e-r0-m1", "role": "assistant", "sessionId": "root", "blocks": []any{
				map[string]any{"kind": "thinking", "text": "先列目录"},
				map[string]any{"kind": "tool_use", "toolName": "bash", "toolCallId": "n1", "payload": map[string]any{"arguments": map[string]any{"command": "ls src"}}},
				map[string]any{"kind": "tool_use", "toolName": "bash", "toolCallId": "n2", "payload": map[string]any{"arguments": map[string]any{"command": "wc -l src/*"}}},
			}},
			map[string]any{"id": "e-r0-m2", "role": "toolResult", "blocks": []any{
				map[string]any{"kind": "tool_result", "text": "api.ts", "toolCallId": "n1"},
			}},
			map[string]any{"id": "e-r0-m3", "role": "toolResult", "blocks": []any{
				map[string]any{"kind": "tool_result", "text": "120 total", "toolCallId": "n2"},
			}},
			map[string]any{"id": "e-r0-m4", "role": "assistant", "sessionId": "root", "blocks": []any{
				map[string]any{"kind": "output_text", "text": "结论"},
			}},
		}
		items := buildTimelineItems([]session.SessionMessage{
			testMessage("s1", "toolResult", testBlock("subagent_run", withPayload(map[string]any{
				"runs": []any{map[string]any{"agent": "scout", "task": "t", "nestedMessages": nested}},
			}))),
		})
		entry := itemsOfKind(items, kindSubagent)[0]
		nestedItems := buildTimelineItems(entry.Run.NestedMessages)
		gotKinds := make([]timelineKind, 0, len(nestedItems))
		for _, item := range nestedItems {
			gotKinds = append(gotKinds, item.Kind)
		}
		want := []timelineKind{kindText, kindCollapsedBlock, kindTool, kindTool, kindText}
		if len(gotKinds) != len(want) {
			t.Fatalf("kinds = %v, want %v", gotKinds, want)
		}
		for i := range want {
			if gotKinds[i] != want[i] {
				t.Fatalf("kinds = %v, want %v", gotKinds, want)
			}
		}
		tools := itemsOfKind(nestedItems, kindTool)
		if tools[1].Label != "运行命令" || tools[1].Summary != "wc -l src/*" || !strings.Contains(tools[1].DetailText, "120 total") {
			t.Fatalf("second tool = %+v", tools[1])
		}
	})

	t.Run("family marker groups child sessions", func(t *testing.T) {
		rootMsg := testMessage("r1", "user", testBlock("text", withText("去做调研")))
		marker := testMessage("mk1", "assistant", testBlock("output_text",
			withText("Sub-agent session: research\nchild-1"),
			withPayload(map[string]any{"type": "subagent_started", "session_id": "child-1", "title": "Research best practices"}),
		))
		marker.SessionID = strPtr("child-1")
		childTool := testMessage("ch0", "assistant", testBlock("tool_use", withTool("WebFetch", "w1"), withPayload(map[string]any{
			"name": "WebFetch", "id": "w1", "input": map[string]any{"url": "https://example.com"},
		})))
		childTool.SessionID = strPtr("child-1")
		childMsg := testMessage("ch1", "assistant", testBlock("output_text", withText("调研结论")))
		childMsg.SessionID = strPtr("child-1")
		items := buildTimelineItems([]session.SessionMessage{rootMsg, marker, childTool, childMsg})
		if len(items) != 2 || items[0].Kind != kindText || items[1].Kind != kindSubagentGroup {
			t.Fatalf("items kinds = %v", items)
		}
		group := items[1]
		if group.Label != "Research best practices" || group.SessionID != "child-1" {
			t.Fatalf("group = %+v", group)
		}
		if len(group.Items) != 2 || group.Items[0].Kind != kindTool || group.Items[1].Kind != kindText {
			t.Fatalf("group inner = %+v", group.Items)
		}
		if !strings.Contains(itemSearchText(group), "调研结论") {
			t.Fatalf("group search text missing child text: %q", itemSearchText(group))
		}
	})

	t.Run("marker missing session id skipped and default title", func(t *testing.T) {
		markerNoID := testMessage("mk0", "assistant", testBlock("output_text", withPayload(map[string]any{"type": "subagent_started", "title": "x"})))
		markerNoID.SessionID = nil
		markerDefault := testMessage("mk1", "assistant", testBlock("output_text", withPayload(map[string]any{"type": "subagent_started", "session_id": "child-2"})))
		items := buildTimelineItems([]session.SessionMessage{markerNoID, markerDefault})
		groups := itemsOfKind(items, kindSubagentGroup)
		if len(groups) != 1 || groups[0].Label != "子代理会话" || groups[0].SessionID != "child-2" {
			t.Fatalf("groups = %+v", groups)
		}
	})

	t.Run("collapsed blocks labels and system prompt body", func(t *testing.T) {
		items := buildTimelineItems([]session.SessionMessage{
			testMessage("s1", "system", testBlock("system_prompt", withText("共 3 部分：工作目录、开场白、规则\n\n## preamble\nYou are an expert coding assistant."))),
			testMessage("s2", "system", testBlock("system_prompt", withText("## 本次加入的工具\n- webfetch: 抓取网页"))),
			testMessage("c1", "user", testBlock("context_injection", withText("# AGENTS.md instructions for /tmp/workspace\n\n<environment_context>…"))),
			testMessage("lc1", "user", testBlock("local_command", withText("/exit")), testBlock("local_command_output", withText("See ya!"))),
			testMessage("unknown", "assistant", testBlock("custom_block", withText("raw"))),
		})
		collapsed := itemsOfKind(items, kindCollapsedBlock)
		if len(collapsed) != 6 {
			t.Fatalf("collapsed = %d, want 6", len(collapsed))
		}
		if collapsed[0].Label != "系统提示" || collapsed[0].BodyText == nil || *collapsed[0].BodyText != "## preamble\nYou are an expert coding assistant." {
			t.Fatalf("system prompt = %+v", collapsed[0])
		}
		if collapsed[1].BodyText != nil {
			t.Fatalf("system prompt without summary line should not trim: %+v", collapsed[1])
		}
		if collapsed[2].Label != "上下文" || !strings.Contains(itemSearchText(collapsed[2]), "agents.md instructions") {
			t.Fatalf("context = %+v", collapsed[2])
		}
		if collapsed[3].Label != "命令" || collapsed[4].Label != "命令输出" {
			t.Fatalf("local commands = %+v", collapsed[3:5])
		}
		if collapsed[0].Markdown || collapsed[2].Markdown {
			t.Fatalf("collapsed misc blocks should not use markdown")
		}
		if collapsed[5].Label != "custom_block" || collapsed[5].Text != "raw" {
			t.Fatalf("unknown block = %+v", collapsed[5])
		}
	})

	t.Run("message error with empty and non-empty text", func(t *testing.T) {
		items := buildTimelineItems([]session.SessionMessage{
			testMessage("e1", "assistant", testBlock("message_error",
				withText("This operation was aborted"),
				withIsError(true),
				withPayload(map[string]any{"role": "assistant", "model": "deepseek-flash"}),
			)),
			testMessage("e2", "assistant", testBlock("message_error", withText("   "), withPayload(map[string]any{"role": "assistant"}))),
		})
		errors := itemsOfKind(items, kindMessageError)
		if len(errors) != 1 || errors[0].Text != "This operation was aborted" || !strings.Contains(errors[0].DetailText, "deepseek-flash") {
			t.Fatalf("errors = %+v", errors)
		}
		collapsed := itemsOfKind(items, kindCollapsedBlock)
		if len(collapsed) != 1 || collapsed[0].Label != "message_error" {
			t.Fatalf("empty message_error should fall through to collapsed block: %+v", collapsed)
		}
	})

	t.Run("images inline and empty fallback", func(t *testing.T) {
		items := buildTimelineItems([]session.SessionMessage{
			testMessage("i1", "user",
				testBlock("image", withText("data:image/png;base64,iVBORw0KGgo="), withPayload(map[string]any{"type": "input_image", "image_url": "data:image/png;base64,iVBORw0KGgo="})),
				testBlock("image", withPayload(map[string]any{"weird": true})),
			),
		})
		images := itemsOfKind(items, kindImage)
		if len(images) != 1 || images[0].Reference != "data:image/png;base64,iVBORw0KGgo=" {
			t.Fatalf("images = %+v", images)
		}
		collapsed := itemsOfKind(items, kindCollapsedBlock)
		if len(collapsed) != 1 || collapsed[0].Label != "image" || !strings.Contains(collapsed[0].Text, "weird") {
			t.Fatalf("collapsed = %+v", collapsed)
		}
	})

	t.Run("thinking with empty text dropped", func(t *testing.T) {
		items := buildTimelineItems([]session.SessionMessage{
			testMessage("t1", "assistant", testBlock("thinking", withText("")), testBlock("thinking")),
		})
		if len(items) != 0 {
			t.Fatalf("items = %+v", items)
		}
	})

	t.Run("invalid subagent payload drops entry and suppresses other blocks", func(t *testing.T) {
		items := buildTimelineItems([]session.SessionMessage{
			testMessage("s1", "toolResult",
				testBlock("text", withText("other")),
				testBlock("subagent_run", withPayload(map[string]any{"runs": []any{}})),
				testBlock("subagent_run", withPayload(nil)),
			),
		})
		if len(items) != 0 {
			t.Fatalf("items = %+v, want none", items)
		}
	})
}

func TestToolVerbAndArgumentExtraction(t *testing.T) {
	cases := map[string]string{
		"read": "已读取", "View": "已读取", "cat": "已读取",
		"bash": "运行命令", "SHELL": "运行命令", "terminal": "运行命令", "exec": "运行命令", "command": "运行命令",
		"edit": "已编辑", "write": "已编辑", "apply": "已编辑", "str_replace": "已编辑", "save": "已编辑",
		"grep": "已搜索", "search": "已搜索", "rg": "已搜索", "find": "已搜索",
		"ls": "已列出", "list": "已列出", "glob": "已列出", "tree": "已列出",
		"web": "已检索网页", "websearch": "已检索网页", "search_web": "已检索网页", "fetch": "已检索网页", "browser": "已检索网页",
		"todo": "更新计划", "todowrite": "更新计划", "plan": "更新计划",
		"subagent": "子代理", "task": "子代理", "agent": "子代理",
		"custom": "custom",
	}
	for name, want := range cases {
		if got := toolVerb(name); got != want {
			t.Errorf("toolVerb(%q) = %q, want %q", name, got, want)
		}
	}

	block := func(payload any) session.ContentBlock {
		return session.ContentBlock{Kind: "tool_use", Payload: payload}
	}
	if got := argumentTextFromBlock(block(map[string]any{"arguments": map[string]any{"file_path": "/tmp/a.go"}})); got == nil || *got != "/tmp/a.go" {
		t.Errorf("file_path summary = %v", got)
	}
	if got := argumentTextFromBlock(block(map[string]any{"arguments": `{"command":"echo hi"}`})); got == nil || *got != "echo hi" {
		t.Errorf("json string summary = %v", got)
	}
	if got := argumentTextFromBlock(block(map[string]any{"input": "not json\nsecond line"})); got == nil || *got != "not json" {
		t.Errorf("bad json summary = %v", got)
	}
	if got := argumentTextFromBlock(block(map[string]any{"arguments": map[string]any{"other": "x"}})); got == nil || *got != `{"other":"x"}` {
		t.Errorf("fallback json summary = %v", got)
	}
	long := strings.Repeat("a", 90)
	if got := argumentTextFromBlock(block(map[string]any{"arguments": map[string]any{"prompt": long}})); got == nil || len([]rune(*got)) != 81 || !strings.HasSuffix(*got, "…") {
		t.Errorf("truncated summary = %v", got)
	}
	if got := argumentTextFromBlock(block("not a record")); got != nil {
		t.Errorf("non-record payload summary = %v", got)
	}
	if got := callInputText(session.ContentBlock{Kind: "tool_use", Text: strPtr("text wins"), Payload: map[string]any{"input": "x"}}); got != "text wins" {
		t.Errorf("callInputText text = %q", got)
	}
	if got := callInputText(block(map[string]any{"arguments": map[string]any{"command": "ls"}})); !strings.Contains(got, `"command": "ls"`) {
		t.Errorf("callInputText arguments = %q", got)
	}
	if got := callInputText(block(map[string]any{"input": "raw"})); got != "raw" {
		t.Errorf("callInputText input = %q", got)
	}
	if got := callInputText(block(map[string]any{"state": map[string]any{"a": 1}})); !strings.Contains(got, `"a": 1`) {
		t.Errorf("callInputText state = %q", got)
	}
	if got, _ := resultOutputText(session.ContentBlock{Kind: "tool_result", Text: strPtr("text")}); got != "text" {
		t.Errorf("resultOutputText text = %q", got)
	}
	if got, _ := resultOutputText(block(map[string]any{"output": "out"})); got != "out" {
		t.Errorf("resultOutputText output = %q", got)
	}
	if got, _ := resultOutputText(block(map[string]any{"state": map[string]any{"output": "state-out"}})); got != "state-out" {
		t.Errorf("resultOutputText state.output = %q", got)
	}
	if got, _ := resultOutputText(block(map[string]any{"content": "content"})); got != "content" {
		t.Errorf("resultOutputText content = %q", got)
	}
}

func TestGroupProcessItemsAndSummary(t *testing.T) {
	tool := func(key, name string) timelineItem {
		return timelineItem{Kind: kindTool, Key: key, ToolName: name, Label: name, Summary: "ls", Status: "ok"}
	}
	thinking := func(key string) timelineItem {
		return timelineItem{Kind: kindCollapsedBlock, Key: key, Text: "先看目录", Label: "思考", Markdown: true}
	}
	misc := func(key string) timelineItem {
		return timelineItem{Kind: kindCollapsedBlock, Key: key, Text: "杂项", Label: "上下文"}
	}
	errRow := func(key string) timelineItem {
		return timelineItem{Kind: kindMessageError, Key: key, Text: "aborted", DetailText: "stopReason=error"}
	}
	text := func(key, role string) timelineItem {
		return timelineItem{Kind: kindText, Key: key, Role: role}
	}
	items := groupProcessItems([]timelineItem{
		text("t1", "user"), tool("a", "tool"), thinking("b"), tool("c", "tool"), text("t2", "assistant"), tool("d", "tool"),
	})
	if len(items) != 4 || items[1].Kind != kindProcessGroup || items[1].Key != "a:process" || len(items[1].Items) != 3 {
		t.Fatalf("grouped = %+v", items)
	}
	if items[3].Kind != kindTool || items[3].Key != "d" {
		t.Fatalf("single process item should stay bare: %+v", items[3])
	}
	image := timelineItem{Kind: kindImage, Key: "img", Reference: "data:image/png;base64,AA"}
	subagent := timelineItem{Kind: kindSubagent, Key: "sa", Label: "子代理", Status: "ok"}
	mixed := groupProcessItems([]timelineItem{tool("a", "bash"), image, tool("b", "bash"), subagent, tool("c", "bash")})
	if len(mixed) != 5 || mixed[0].Key != "a" || mixed[2].Key != "b" || mixed[4].Key != "c" {
		t.Fatalf("boundaries = %+v", mixed)
	}
	if got := processGroupSummary([]timelineItem{
		tool("a", "edit"), tool("b", "write"), tool("c", "read"), tool("d", "grep"),
		tool("e", "bash"), misc("f"), errRow("g"),
	}); got != "修改 2 · 查询 2 · 命令 1 · 其他 1 · 错误 1" {
		t.Fatalf("summary = %q", got)
	}
	if got := processGroupSummary([]timelineItem{tool("a", "tool"), tool("b", "tool"), thinking("c")}); got != "工具调用 2 · 思考 1" {
		t.Fatalf("summary = %q", got)
	}
	if got := processGroupSummary([]timelineItem{tool("a", "tool")}); got != "工具调用 1" {
		t.Fatalf("summary = %q", got)
	}
}

func TestItemSearchTextRules(t *testing.T) {
	tool := timelineItem{Kind: kindTool, Key: "tool-key", ToolName: "bash", Label: "运行命令", Summary: "npm test", DetailText: "ALL TESTS PASSED", Status: "ok"}
	search := itemSearchText(tool)
	for _, part := range []string{"tool-key", "bash", "运行命令", "npm test", "all tests passed"} {
		if !strings.Contains(search, part) {
			t.Errorf("tool search missing %q: %q", part, search)
		}
	}
	collapsed := timelineItem{Kind: kindCollapsedBlock, Key: "c1", Text: "agent content", Label: "思考"}
	if got := itemSearchText(collapsed); strings.Contains(got, "思考") || !strings.Contains(got, "agent content") || !strings.Contains(got, "c1") {
		t.Errorf("collapsed search = %q", got)
	}
	image := timelineItem{Kind: kindImage, Key: "img", Reference: "data:image/png;base64,AA", Payload: map[string]any{"secret": "payload"}}
	if got := itemSearchText(image); strings.Contains(got, "secret") || !strings.Contains(got, "data:image/png") {
		t.Errorf("image search = %q", got)
	}
	errRow := timelineItem{Kind: kindMessageError, Key: "e", Text: "aborted", DetailText: "stopReason=error"}
	if got := itemSearchText(errRow); !strings.Contains(got, "aborted") || !strings.Contains(got, "stopreason=error") {
		t.Errorf("message error search = %q", got)
	}
	runTask := "核对物业类型字段"
	runErr := "OpenAI API error (503)"
	run := &subagentRun{
		Task:         &runTask,
		ErrorMessage: &runErr,
		NestedMessages: []session.SessionMessage{
			{ID: "n1", Role: "assistant", Blocks: []session.ContentBlock{{Kind: "output_text", Text: strPtr("最终结论段落")}}},
		},
	}
	sub := timelineItem{Kind: kindSubagent, Key: "s", Label: "scout", Run: run}
	text := itemSearchText(sub)
	for _, part := range []string{"核对物业类型字段", "openai api error (503)", "最终结论段落"} {
		if !strings.Contains(text, part) {
			t.Errorf("subagent search missing %q: %q", part, text)
		}
	}
}

func TestPrepareMarkdownAndRawHTML(t *testing.T) {
	if got := prepareMarkdown("一\n二"); got != "一  \n二" {
		t.Fatalf("single newline = %q", got)
	}
	if got := prepareMarkdown("一\n\n二"); got != "一\n\n二" {
		t.Fatalf("blank line should stay = %q", got)
	}
	fenced := "```\na\nb\n```"
	if got := prepareMarkdown(fenced); got != fenced {
		t.Fatalf("fenced code changed = %q", got)
	}
	if got := prepareMarkdown("| a |\n| - |"); strings.Contains(got, "  \n") {
		t.Fatalf("table changed = %q", got)
	}
	if got := prepareMarkdown("- item\n- item2"); strings.Contains(got, "  \n") {
		t.Fatalf("list changed = %q", got)
	}
}

func TestSessionHelpersFormatting(t *testing.T) {
	models := []session.SessionModel{
		session.NewSessionModel("reins-custom-gateway", "deepseek-flash"),
		session.NewSessionModel("account:bigmodel", "GLM-5.3"),
		session.NewSessionModel("", "grok-4.5"),
	}
	if got := formatSessionModels(models); got != "reins-custom-gateway/deepseek-flash、account:bigmodel/GLM-5.3、grok-4.5" {
		t.Fatalf("models = %q", got)
	}
	if got := sessionModelsBadge(nil); got != "" {
		t.Fatalf("empty badge = %q", got)
	}
	if got := sessionModelsBadge([]session.SessionModel{{Model: "gpt-5.6-terra"}}); got != "gpt-5.6-terra" {
		t.Fatalf("single badge = %q", got)
	}
	if got := sessionModelsBadge([]session.SessionModel{{Model: "gpt-5.6-terra", Provider: "custom"}, {Model: "gpt-5.5"}}); got != "gpt-5.6-terra +1" {
		t.Fatalf("multi badge = %q", got)
	}
	usage := &session.SessionTokenUsage{InputTokens: 110, OutputTokens: 20, CacheReadTokens: 1200, CacheWriteTokens: 40}
	if got := formatSessionUsage(usage); got != "⛁ 1.4k (91.6%)" {
		t.Fatalf("usage = %q", got)
	}
	if got := formatSessionUsage(&session.SessionTokenUsage{InputTokens: 100, OutputTokens: 20}); got != "⛁ 120 (0%)" {
		t.Fatalf("usage no cache = %q", got)
	}
	if got := formatSessionUsage(&session.SessionTokenUsage{OutputTokens: 5}); got != "⛁ 5 (—)" {
		t.Fatalf("usage no prompt = %q", got)
	}
	if got := cacheHitRateText(&session.SessionTokenUsage{InputTokens: 4, CacheReadTokens: 996}); got != "99.6%" {
		t.Fatalf("rate 99.6 = %q", got)
	}
	for _, app := range []session.SourceApp{
		session.SourceCodex, session.SourceClaudeCode, session.SourceOpenCode, session.SourcePi,
		session.SourceGrokBuild, session.SourceZcode, session.SourceDsh,
	} {
		label := formatSourceAppName(app)
		if label == "" || label == string(app) {
			t.Errorf("source %q label = %q", app, label)
		}
	}
	if got := formatSourceAppName(session.SourceClaudeCode); got != "Claude Code" {
		t.Errorf("claude label = %q", got)
	}
	if got := formatSourceAppName(session.SourceDsh); got != "DeepSeek Harness" {
		t.Errorf("dsh label = %q", got)
	}
}

func TestSessionSelectionHelpers(t *testing.T) {
	codexA := session.SessionSummary{SourceApp: session.SourceCodex, SourceSessionID: "a", TranscriptPath: "/tmp/a.jsonl"}
	claudeB := session.SessionSummary{SourceApp: session.SourceClaudeCode, SourceSessionID: "b", TranscriptPath: "/tmp/b.jsonl"}
	overviewB := placeholderOverview(claudeB)
	if resolveSelectedSummary([]session.SessionSummary{codexA}, nil, "") != nil {
		t.Fatal("empty key should resolve nil")
	}
	if got := resolveSelectedSummary([]session.SessionSummary{codexA, claudeB}, nil, "codex:a"); got == nil || got.SourceSessionID != "a" {
		t.Fatalf("visible resolution = %+v", got)
	}
	if got := resolveSelectedSummary(nil, &overviewB, "claude_code:b"); got == nil || got.SourceSessionID != "b" {
		t.Fatalf("retained resolution = %+v", got)
	}
	if got := resolveSelectedSummary(nil, &overviewB, "codex:a"); got != nil {
		t.Fatalf("mismatched retained = %+v", got)
	}
	if canLoadDetail(nil, allSources) {
		t.Fatal("nil summary should reject")
	}
	if !canLoadDetail(&claudeB, allSources) {
		t.Fatal("all view should load by own source")
	}
	if !canLoadDetail(&codexA, string(session.SourceCodex)) || canLoadDetail(&claudeB, string(session.SourceCodex)) {
		t.Fatal("single source view mismatch check failed")
	}
	placeholder := placeholderOverview(codexA)
	if placeholder.Summary.SourceSessionID != "a" || len(placeholder.SourcePaths) != 1 || placeholder.SourcePaths[0] != "/tmp/a.jsonl" || placeholder.MessageCount != nil || placeholder.EventCount != nil || len(placeholder.Agents) != 0 {
		t.Fatalf("placeholder = %+v", placeholder)
	}
}

func TestAppendSessionSummariesDedup(t *testing.T) {
	a := session.SessionSummary{SourceApp: session.SourceCodex, SourceSessionID: "a", Title: "a"}
	a2 := a
	a2.Title = "refreshed"
	b := session.SessionSummary{SourceApp: session.SourceCodex, SourceSessionID: "b", Title: "b"}
	out := appendSessionSummaries([]session.SessionSummary{a}, []session.SessionSummary{a2, b})
	if len(out) != 2 || out[0].Title != "refreshed" || out[1].SourceSessionID != "b" {
		t.Fatalf("append = %+v", out)
	}
}

func TestSubagentPayloadParsing(t *testing.T) {
	payload := map[string]any{"runs": []any{map[string]any{
		"agent": "scout", "agentSource": "project", "task": "梳理代码库", "exitCode": 0,
		"usage": map[string]any{"input": 636783, "turns": 18},
		"nestedMessages": []any{
			map[string]any{"id": "m0", "role": "user", "blocks": []any{}},
			map[string]any{"id": "m1", "role": "assistant", "blocks": []any{}},
		},
	}}}
	parsed := parseSubagentRunPayload(payload)
	if parsed == nil || len(parsed.Runs) != 1 || parsed.Runs[0].Agent == nil || *parsed.Runs[0].Agent != "scout" {
		t.Fatalf("parsed = %+v", parsed)
	}
	if parsed.Runs[0].Usage == nil || parsed.Runs[0].Usage.Turns != 18 {
		t.Fatalf("usage = %+v", parsed.Runs[0].Usage)
	}
	if len(parsed.Runs[0].NestedMessages) != 2 {
		t.Fatalf("nested = %d", len(parsed.Runs[0].NestedMessages))
	}
	failedCases := []struct {
		run  subagentRun
		want bool
	}{
		{subagentRun{}, false},
		{subagentRun{ExitCode: floatPtr(0)}, false},
		{subagentRun{ExitCode: floatPtr(1)}, true},
		{subagentRun{ExitCode: floatPtr(127)}, true},
		{subagentRun{ExitCode: floatPtr(0), StopReason: strPtr("error")}, true},
	}
	for i, tc := range failedCases {
		if got := isFailedSubagentRun(tc.run); got != tc.want {
			t.Errorf("case %d failed = %v, want %v", i, got, tc.want)
		}
	}
	for _, bad := range []any{nil, map[string]any{}, map[string]any{"runs": []any{}}, map[string]any{"runs": []any{1, "x"}}} {
		if got := parseSubagentRunPayload(bad); got != nil {
			t.Errorf("expected nil for %#v, got %+v", bad, got)
		}
	}
	// Non-record run entries are filtered; a mixed list keeps valid ones.
	mixed := parseSubagentRunPayload(map[string]any{"runs": []any{1, map[string]any{"agent": "solo"}}})
	if mixed == nil || len(mixed.Runs) != 1 || mixed.Runs[0].Agent == nil || *mixed.Runs[0].Agent != "solo" {
		t.Fatalf("mixed = %+v", mixed)
	}
}

func floatPtr(v float64) *float64 { return &v }

func TestEventHelpers(t *testing.T) {
	base := session.SessionEvent{ID: "evt-1", Kind: "tool_run", Summary: "ran a tool", Payload: nil}
	if got := prepareTimelineEvent(base).key; got != "root:evt-1" {
		t.Fatalf("key = %q", got)
	}
	withSession := base
	withSession.SessionID = strPtr("child-1")
	if got := prepareTimelineEvent(withSession).key; got != "child-1:evt-1" {
		t.Fatalf("session key = %q", got)
	}
	withPayload := base
	withPayload.Payload = map[string]any{"session_id": "from-payload"}
	prepped := prepareTimelineEvent(withPayload)
	if prepped.agentSessionID == nil || *prepped.agentSessionID != "from-payload" {
		t.Fatalf("agentSessionId = %v", prepped.agentSessionID)
	}
	lifecycle := base
	lifecycle.Kind = "subagent_started"
	prepped = prepareTimelineEvent(lifecycle)
	if !prepped.isLifecycle || !strings.Contains(prepped.searchText, "subagent_started") || !strings.Contains(prepped.searchText, "ran a tool") {
		t.Fatalf("lifecycle prep = %+v", prepped)
	}
	if prepared := prepareTimelineEvent(base); prepared.isLifecycle {
		t.Fatal("tool_run should not be lifecycle")
	}
	for _, kind := range []string{"subagent_started", "subagent_spawned", "subagent_closed", "subagent_notification"} {
		if !isSubagentLifecycleEvent(kind) {
			t.Errorf("%q should be lifecycle", kind)
		}
	}
	if isSubagentLifecycleEvent("message") {
		t.Fatal("message should not be lifecycle")
	}
	if id, ok := sessionIdFromPayload(map[string]any{"session_id": "s1"}); !ok || id != "s1" {
		t.Errorf("session_id string = %q %v", id, ok)
	}
	if _, ok := sessionIdFromPayload(map[string]any{"session_id": 42}); ok {
		t.Error("numeric session_id should reject")
	}
	if _, ok := sessionIdFromPayload(map[string]any{"other": "s1"}); ok {
		t.Error("missing session_id should reject")
	}
	if _, ok := sessionIdFromPayload(nil); ok {
		t.Error("nil payload should reject")
	}
}

func TestAgentDisplayLabels(t *testing.T) {
	agent := func(id, label string, isRoot bool) session.SessionAgent {
		return session.SessionAgent{SessionID: id, Label: label, IsRoot: isRoot}
	}
	agentsRoot := []session.SessionAgent{agent("root", "主 Agent", true)}
	if got := agentDisplayLabel("root", agentsRoot); got != "主 Agent" {
		t.Errorf("root label = %q", got)
	}
	if got := agentDisplayLabel("unknown", nil); got != "Agent unknown" {
		t.Errorf("fallback label = %q", got)
	}
	rootCoordinator := []session.SessionAgent{agent("root-1", "Coordinator", true), agent("sub-1", "Coordinator", false)}
	if got := agentDisplayLabel("root-1", rootCoordinator); got != "Coordinator" {
		t.Errorf("root label regardless of text = %q", got)
	}
	dupes := []session.SessionAgent{agent("aaa1", "Explore", false), agent("bbb2", "Explore", false)}
	if got := agentDisplayLabel("aaa1", dupes); got != "Explore · aaa1" {
		t.Errorf("duplicate label = %q", got)
	}
	unique := []session.SessionAgent{agent("aaa1", "Explore", false), agent("bbb2", "Plan", false)}
	if got := agentDisplayLabel("aaa1", unique); got != "Explore" {
		t.Errorf("unique label = %q", got)
	}
	if shouldShowEventAgentChip(nil, "root") {
		t.Error("nil agent chip should hide")
	}
	if shouldShowEventAgentChip(strPtr("root"), "root") {
		t.Error("root agent chip should hide")
	}
	if !shouldShowEventAgentChip(strPtr("child"), "root") {
		t.Error("child agent chip should show")
	}
	if got := formatVisibleMessageLabel(2, 5, "x"); got != "匹配 2 / 5 条消息" {
		t.Errorf("message label = %q", got)
	}
	if got := formatVisibleMessageLabel(2, 5, ""); got != "已显示 2 条消息" {
		t.Errorf("message label = %q", got)
	}
	if got := formatVisibleEventLabel(3, "q"); got != "匹配 3 条记录" {
		t.Errorf("event label = %q", got)
	}
	if got := formatVisibleEventLabel(3, ""); got != "已显示 3 条记录" {
		t.Errorf("event label = %q", got)
	}
	if got := emptyMessageText("foo"); got != "没有匹配“foo”的消息。" {
		t.Errorf("empty message = %q", got)
	}
	if got := emptyMessageText(""); got != "当前暂无消息。" {
		t.Errorf("empty message = %q", got)
	}
	if got := emptyEventText("bar"); got != "没有匹配“bar”的记录。" {
		t.Errorf("empty event = %q", got)
	}
	if got := emptyEventText(""); got != "当前暂无记录。" {
		t.Errorf("empty event = %q", got)
	}
}

func TestURLAndPayloadHelpers(t *testing.T) {
	if got := renderPayload(nil); got != "" {
		t.Errorf("nil payload = %q", got)
	}
	if got := renderPayload(map[string]any{"a": 1}); got != "{\n  \"a\": 1\n}" {
		t.Errorf("payload = %q", got)
	}
	if got := formatPayloadText("plain"); got != "plain" {
		t.Errorf("string payload = %q", got)
	}
	if got := formatPayloadText(nil); got != "" {
		t.Errorf("nil payload text = %q", got)
	}
	if got := renderPayload("<tag>"); !strings.Contains(got, "<tag>") {
		t.Errorf("payload escaping = %q", got)
	}
	if got := normalizeFilterValue("  Foo BAR  "); got != "foo bar" {
		t.Errorf("normalize = %q", got)
	}
	if got := buildSearchText(" A ", "", "b"); got != "a\nb" {
		t.Errorf("search text = %q", got)
	}
}
