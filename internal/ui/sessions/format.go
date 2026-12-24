package sessions

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	"reins/internal/agents"
	"reins/internal/session"
	"reins/internal/ui/shared"
)

const (
	allSources             = "all"
	sessionPageSize        = 20
	sessionQueryDebounce   = 200 * time.Millisecond
	timelineFilterDebounce = 300 * time.Millisecond
	loadElapsedTick        = 100 * time.Millisecond
)

func formatTokenCountValue(value float64) string {
	return shared.FormatTokenCount(value)
}

func sessionIdentityKey(app session.SourceApp, id string) string {
	return string(app) + ":" + id
}

func formatSourceAppName(app session.SourceApp) string {
	if spec := agents.SpecBySourceApp(app); spec != nil && spec.Label != "" {
		return spec.Label
	}
	return string(app)
}

func formatSessionModel(model session.SessionModel) string {
	if model.Provider != "" {
		return model.Provider + "/" + model.Model
	}
	return model.Model
}

func formatSessionModels(models []session.SessionModel) string {
	parts := make([]string, 0, len(models))
	for _, model := range models {
		parts = append(parts, formatSessionModel(model))
	}
	return strings.Join(parts, "、")
}

// sessionModelsBadge 返回卡片紧凑角标；无模型返回空串。
func sessionModelsBadge(models []session.SessionModel) string {
	if len(models) == 0 {
		return ""
	}
	primary := models[0].Model
	if len(models) > 1 {
		return fmt.Sprintf("%s +%d", primary, len(models)-1)
	}
	return primary
}

func tokenUsageOf(usage *session.SessionTokenUsage) shared.TokenUsage {
	if usage == nil {
		return shared.TokenUsage{}
	}
	return shared.TokenUsage{
		InputTokens:      usage.InputTokens,
		OutputTokens:     usage.OutputTokens,
		CacheReadTokens:  usage.CacheReadTokens,
		CacheWriteTokens: usage.CacheWriteTokens,
	}
}

func formatSessionUsage(usage *session.SessionTokenUsage) string {
	if usage == nil {
		return ""
	}
	return shared.FormatSessionUsage(tokenUsageOf(usage))
}

func cacheHitRateText(usage *session.SessionTokenUsage) string {
	rate, ok := shared.CacheHitRate(tokenUsageOf(usage))
	return shared.FormatCacheHitRate(rate, ok)
}

func resolveSelectedSummary(sessions []session.SessionSummary, overview *session.SessionOverview, selectedKey string) *session.SessionSummary {
	if selectedKey == "" {
		return nil
	}
	for i := range sessions {
		if sessionIdentityKey(sessions[i].SourceApp, sessions[i].SourceSessionID) == selectedKey {
			copied := sessions[i]
			return &copied
		}
	}
	if overview != nil && sessionIdentityKey(overview.Summary.SourceApp, overview.Summary.SourceSessionID) == selectedKey {
		copied := overview.Summary
		return &copied
	}
	return nil
}

func canLoadDetail(summary *session.SessionSummary, selectedSource string) bool {
	if summary == nil {
		return false
	}
	if selectedSource == allSources {
		return true
	}
	return string(summary.SourceApp) == selectedSource
}

func placeholderOverview(summary session.SessionSummary) session.SessionOverview {
	return session.SessionOverview{
		Summary:      summary,
		SourcePaths:  []string{summary.TranscriptPath},
		MessageCount: nil,
		EventCount:   nil,
		Agents:       []session.SessionAgent{},
	}
}

func optionalStringOrUnknown(value *string) string {
	if value == nil || *value == "" {
		return "未知"
	}
	return *value
}

func nonNilSummaries(items []session.SessionSummary) []session.SessionSummary {
	if items == nil {
		return []session.SessionSummary{}
	}
	return items
}

func appendSessionSummaries(existing, incoming []session.SessionSummary) []session.SessionSummary {
	seen := make(map[string]int, len(existing)+len(incoming))
	out := make([]session.SessionSummary, 0, len(existing)+len(incoming))
	for _, item := range existing {
		key := sessionIdentityKey(item.SourceApp, item.SourceSessionID)
		seen[key] = len(out)
		out = append(out, item)
	}
	for _, item := range incoming {
		key := sessionIdentityKey(item.SourceApp, item.SourceSessionID)
		if at, ok := seen[key]; ok {
			// 同身份覆盖但不挪位，保持分页追加顺序稳定。
			out[at] = item
			continue
		}
		seen[key] = len(out)
		out = append(out, item)
	}
	return out
}

func copyStatuses(items []session.SourceStatus) []session.SourceStatus {
	if items == nil {
		return []session.SourceStatus{}
	}
	out := make([]session.SourceStatus, len(items))
	copy(out, items)
	return out
}

func asRecord(value any) (map[string]any, bool) {
	if m, ok := value.(map[string]any); ok && m != nil {
		return m, true
	}
	return nil, false
}

func asSlice(value any) []any {
	if value == nil {
		return nil
	}
	if list, ok := value.([]any); ok {
		return list
	}
	rv := reflect.ValueOf(value)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil
	}
	out := make([]any, rv.Len())
	for i := range rv.Len() {
		out[i] = rv.Index(i).Interface()
	}
	return out
}

func numberValue(value any) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int8:
		return float64(v), true
	case int16:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint8:
		return float64(v), true
	case uint16:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint64:
		return float64(v), true
	case json.Number:
		n, err := v.Float64()
		return n, err == nil
	default:
		return 0, false
	}
}

func jsonString(value any, indent string) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if indent != "" {
		enc.SetIndent("", indent)
	}
	if err := enc.Encode(value); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

// stringifyValue 对齐 JSON.stringify(value, null, 2)：字符串原样，nil 视为缺失，其余输出缩进 JSON。
func stringifyValue(value any) (string, bool) {
	if value == nil {
		return "", false
	}
	if text, ok := value.(string); ok {
		return text, true
	}
	if text, err := jsonString(value, "  "); err == nil {
		return text, true
	}
	return fmt.Sprint(value), true
}

func formatPayloadText(value any) string {
	text, _ := stringifyValue(value)
	return text
}

func renderPayload(value any) string {
	if value == nil {
		return ""
	}
	if text, err := jsonString(value, "  "); err == nil {
		return text
	}
	return fmt.Sprint(value)
}

func firstLine(text string, maxLength int) string {
	line := ""
	for _, part := range strings.Split(text, "\n") {
		if strings.TrimSpace(part) != "" {
			line = strings.TrimSpace(part)
			break
		}
	}
	if line == "" {
		return ""
	}
	if utf8.RuneCountInString(line) > maxLength {
		runes := []rune(line)
		return string(runes[:maxLength]) + "…"
	}
	return line
}

func normalizeFilterValue(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func buildSearchText(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if normalized := normalizeFilterValue(part); normalized != "" {
			out = append(out, normalized)
		}
	}
	return strings.Join(out, "\n")
}

func isSubagentLifecycleEvent(kind string) bool {
	switch kind {
	case "subagent_started", "subagent_spawned", "subagent_closed", "subagent_notification":
		return true
	default:
		return false
	}
}

func sessionIdFromPayload(value any) (string, bool) {
	record, ok := asRecord(value)
	if !ok {
		return "", false
	}
	id, ok := record["session_id"].(string)
	return id, ok
}

func eventSessionId(event session.SessionEvent) (string, bool) {
	if event.SessionID != nil {
		return *event.SessionID, true
	}
	return sessionIdFromPayload(event.Payload)
}

func eventStableKey(event session.SessionEvent) string {
	if id, ok := eventSessionId(event); ok {
		return id + ":" + event.ID
	}
	return "root:" + event.ID
}

type preparedEvent struct {
	key            string
	event          session.SessionEvent
	agentSessionID *string
	isLifecycle    bool
	payloadText    string
	searchText     string
}

func prepareTimelineEvent(event session.SessionEvent) preparedEvent {
	payloadText := renderPayload(event.Payload)
	var agentSessionID *string
	sessionIDPart := ""
	if id, ok := eventSessionId(event); ok {
		copied := id
		agentSessionID = &copied
		sessionIDPart = id
	}
	columnSessionID := ""
	if event.SessionID != nil {
		columnSessionID = *event.SessionID
	}
	return preparedEvent{
		key:            eventStableKey(event),
		event:          event,
		agentSessionID: agentSessionID,
		isLifecycle:    isSubagentLifecycleEvent(event.Kind),
		payloadText:    payloadText,
		searchText: buildSearchText(
			event.ID,
			event.Kind,
			event.Summary,
			columnSessionID,
			sessionIDPart,
			payloadText,
		),
	}
}

func shortSessionPrefix(sessionID string) string {
	runes := []rune(sessionID)
	if len(runes) <= 8 {
		return sessionID
	}
	return string(runes[:8])
}

func agentLabel(sessionID string, agents []session.SessionAgent) string {
	for _, agent := range agents {
		if agent.SessionID == sessionID {
			return agent.Label
		}
	}
	return "Agent " + shortSessionPrefix(sessionID)
}

func agentDisplayLabel(sessionID string, agents []session.SessionAgent) string {
	var match *session.SessionAgent
	for i := range agents {
		if agents[i].SessionID == sessionID {
			match = &agents[i]
			break
		}
	}
	if match == nil || match.IsRoot {
		return agentLabel(sessionID, agents)
	}
	duplicates := 0
	for _, agent := range agents {
		if agent.Label == match.Label {
			duplicates++
		}
	}
	if duplicates <= 1 {
		return match.Label
	}
	return match.Label + " · " + shortSessionPrefix(sessionID)
}

func shouldShowEventAgentChip(agentSessionID *string, rootSessionID string) bool {
	return agentSessionID != nil && *agentSessionID != rootSessionID
}

func formatVisibleMessageLabel(visibleCount, totalCount int, timelineFilter string) string {
	if timelineFilter != "" {
		return fmt.Sprintf("匹配 %d / %d 条消息", visibleCount, totalCount)
	}
	return fmt.Sprintf("已显示 %d 条消息", visibleCount)
}

func formatVisibleEventLabel(filteredCount int, timelineFilter string) string {
	if timelineFilter != "" {
		return fmt.Sprintf("匹配 %d 条记录", filteredCount)
	}
	return fmt.Sprintf("已显示 %d 条记录", filteredCount)
}

func emptyMessageText(timelineFilter string) string {
	if timelineFilter != "" {
		return fmt.Sprintf("没有匹配“%s”的消息。", timelineFilter)
	}
	return "当前暂无消息。"
}

func emptyEventText(timelineFilter string) string {
	if timelineFilter != "" {
		return fmt.Sprintf("没有匹配“%s”的记录。", timelineFilter)
	}
	return "当前暂无记录。"
}
