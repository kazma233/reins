// subagent_marker.go：子代理 marker 的跨端外壳构造（前端 timeline-group 按
// payload.type="subagent_started" 分组）。读取器引擎、pi、grokbuild 三个
// 生产点都是它的适配器——基底 payload、缺省文案与 event 形状只此一处，
// 方言差异（id 方案、extras、入口行文案）由调用方声明。
package session

import "fmt"

type subagentMarker struct {
	messageID string
	eventID   string
	sessionID string
	title     string
	timestamp *int64
	// extras：各家方言字段（transcript_path、parent_session_id 等），并入
	// 两份 payload。
	extras any
	// messageText：入口行文案。零值 = 引擎与 pi 的标准两行文案；grokbuild
	// 的单行标题文案由它显式给出。
	messageText string
}

func (m subagentMarker) message() SessionMessage {
	payload := map[string]any{
		"type":       "subagent_started",
		"session_id": m.sessionID,
		"title":      m.title,
	}
	mergePayload(payload, m.extras)

	text := m.messageText
	if text == "" {
		text = fmt.Sprintf("Sub-agent session: %s\n%s", m.title, m.sessionID)
	}
	return SessionMessage{
		ID:        m.messageID,
		Role:      "assistant",
		Timestamp: m.timestamp,
		Blocks:    []ContentBlock{{Kind: "output_text", Text: &text, Payload: payload}},
		SessionID: someStr(m.sessionID),
	}
}

func (m subagentMarker) event() SessionEvent {
	payload := map[string]any{
		"session_id": m.sessionID,
		"title":      m.title,
	}
	mergePayload(payload, m.extras)

	return SessionEvent{
		ID:        m.eventID,
		Kind:      "subagent_started",
		Timestamp: m.timestamp,
		Summary:   fmt.Sprintf("Sub-agent session started: %s", m.title),
		Payload:   payload,
		SessionID: someStr(m.sessionID),
	}
}
