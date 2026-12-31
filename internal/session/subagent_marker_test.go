// subagent_marker_test.go：跨端分组契约（payload.type="subagent_started"，
// 界面时间线分组 buildTimelineItems 据此分组）的形状守卫。三个生产点收成
// subagentMarker 一处构造后，契约由这里的直测钉住，不再靠界面注释约定。
package session

import "testing"

func TestSubagentMarkerContract(t *testing.T) {
	timestamp := int64(1234)
	m := subagentMarker{
		messageID: "msg-1",
		eventID:   "evt-1",
		sessionID: "child-1",
		title:     "Explore",
		timestamp: &timestamp,
		extras:    map[string]any{"transcript_path": "/p"},
	}

	message := m.message()
	if message.ID != "msg-1" || message.Role != "assistant" || message.Timestamp == nil || *message.Timestamp != 1234 {
		t.Fatalf("message 外壳：%+v", message)
	}
	if message.SessionID == nil || *message.SessionID != "child-1" {
		t.Fatalf("message SessionID：%+v", message.SessionID)
	}
	if len(message.Blocks) != 1 || message.Blocks[0].Kind != "output_text" {
		t.Fatalf("message block：%+v", message.Blocks)
	}
	if kind, _ := jsonString(message.Blocks[0].Payload, "type"); kind != "subagent_started" {
		t.Fatalf("message payload.type 应为分组契约键：%+v", message.Blocks[0].Payload)
	}
	if path, _ := jsonString(message.Blocks[0].Payload, "transcript_path"); path != "/p" {
		t.Fatalf("extras 应并入 message payload：%+v", message.Blocks[0].Payload)
	}
	if title, _ := jsonString(message.Blocks[0].Payload, "title"); title != "Explore" {
		t.Fatalf("message payload.title：%+v", message.Blocks[0].Payload)
	}

	event := m.event()
	if event.ID != "evt-1" || event.Kind != "subagent_started" || event.Timestamp == nil || *event.Timestamp != 1234 {
		t.Fatalf("event 外壳：%+v", event)
	}
	if event.Summary != "Sub-agent session started: Explore" {
		t.Fatalf("event summary：%q", event.Summary)
	}
	// event payload 不带 type：三家现状一致，界面按 kind 分组事件。
	eventPayload, ok := event.Payload.(map[string]any)
	if !ok {
		t.Fatalf("event payload 应是对象：%+v", event.Payload)
	}
	if _, has := eventPayload["type"]; has {
		t.Fatalf("event payload 不该带 type：%+v", eventPayload)
	}
	if path, _ := jsonString(eventPayload, "transcript_path"); path != "/p" {
		t.Fatalf("extras 应并入 event payload：%+v", eventPayload)
	}
}

func TestSubagentMarkerDefaultMessageText(t *testing.T) {
	timestamp := int64(1)
	m := subagentMarker{messageID: "m", sessionID: "child", title: "T", timestamp: &timestamp}
	if text := *m.message().Blocks[0].Text; text != "Sub-agent session: T\nchild" {
		t.Fatalf("缺省文案：%q", text)
	}

	m.messageText = "T"
	if text := *m.message().Blocks[0].Text; text != "T" {
		t.Fatalf("显式文案应覆盖缺省：%q", text)
	}
}
