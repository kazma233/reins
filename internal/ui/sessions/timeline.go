package sessions

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"reins/internal/session"
)

type timelineKind string

const (
	kindText           timelineKind = "text"
	kindTool           timelineKind = "tool"
	kindSubagent       timelineKind = "subagent"
	kindSubagentGroup  timelineKind = "subagent-group"
	kindCollapsedBlock timelineKind = "collapsed-block"
	kindMessageError   timelineKind = "message-error"
	kindImage          timelineKind = "image"
	kindProcessGroup   timelineKind = "process-group"
)

const toolRowResultSeparator = "\n\n─── 结果 ───\n\n"

type timelineItem struct {
	Kind       timelineKind
	Key        string
	Role       string
	Message    session.SessionMessage
	Blocks     []session.ContentBlock
	ToolName   string
	Label      string
	Summary    string
	DetailText string
	Status     string
	Text       string
	Markdown   bool
	BodyText   *string
	Reference  string
	Payload    any
	SessionID  string
	Items      []timelineItem
	Run        *subagentRun
	Title      *string
}

var conversationTextKinds = map[string]bool{
	"text": true, "input_text": true, "output_text": true,
}
var toolCallKinds = map[string]bool{
	"tool_use": true, "function_call": true,
}
var toolResultKinds = map[string]bool{
	"tool_result": true, "function_call_output": true,
}
var collapsedBlockLabels = map[string]string{
	"context_injection":    "上下文",
	"local_command":        "命令",
	"local_command_output": "命令输出",
	"system_prompt":        "系统提示",
}

func isMarkdownBlock(kind string) bool { return conversationTextKinds[kind] }

func isProcessItem(item timelineItem) bool {
	return item.Kind == kindTool || item.Kind == kindCollapsedBlock || item.Kind == kindMessageError
}

func groupProcessItems(items []timelineItem) []timelineItem {
	grouped := make([]timelineItem, 0, len(items))
	run := make([]timelineItem, 0)
	flush := func() {
		switch len(run) {
		case 0:
		case 1:
			grouped = append(grouped, run[0])
		default:
			grouped = append(grouped, timelineItem{
				Kind:  kindProcessGroup,
				Key:   run[0].Key + ":process",
				Items: append([]timelineItem(nil), run...),
			})
		}
		run = run[:0]
	}
	for _, item := range items {
		if isProcessItem(item) {
			run = append(run, item)
			continue
		}
		flush()
		grouped = append(grouped, item)
	}
	flush()
	return grouped
}

var toolSummaryPatterns = []struct {
	re       *regexp.Regexp
	category string
}{
	{regexp.MustCompile(`(?i)^(edit|write|apply|str_replace|save)$`), "修改"},
	{regexp.MustCompile(`(?i)^(read|view|cat|grep|search|rg|find|ls|list|glob|tree|web|websearch|search_web|fetch|browser)$`), "查询"},
	{regexp.MustCompile(`(?i)^(bash|shell|terminal|exec|command)$`), "命令"},
}

func toolSummaryCategory(toolName string) string {
	for _, entry := range toolSummaryPatterns {
		if entry.re.MatchString(toolName) {
			return entry.category
		}
	}
	return "工具调用"
}

func summaryLabelOf(item timelineItem) string {
	switch item.Kind {
	case kindTool:
		return toolSummaryCategory(item.ToolName)
	case kindCollapsedBlock:
		if item.Label == "思考" {
			return "思考"
		}
		return "其他"
	case kindMessageError:
		return "错误"
	default:
		return ""
	}
}

func processGroupSummary(items []timelineItem) string {
	counts := map[string]int{}
	for _, item := range items {
		if label := summaryLabelOf(item); label != "" {
			counts[label]++
		}
	}
	order := []string{"修改", "查询", "命令", "工具调用", "思考", "其他", "错误"}
	parts := make([]string, 0, len(order))
	for _, label := range order {
		if counts[label] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", label, counts[label]))
		}
	}
	return strings.Join(parts, " · ")
}

func collapsedBodyText(kind, text string) *string {
	if kind != "system_prompt" || strings.HasPrefix(text, "##") || !strings.Contains(text, "\n") {
		return nil
	}
	index := strings.IndexByte(text, '\n')
	body := text[index+1:]
	body = strings.TrimLeft(body, "\n")
	if body == "" {
		return nil
	}
	return &body
}

func firstLineDefault(text string) string { return firstLine(text, 80) }

var argumentObjectKeys = []string{
	"command", "file_path", "path", "filename", "url", "query", "pattern", "description", "prompt",
}

func argumentObject(args any) *string {
	if text, ok := args.(string); ok {
		var parsed any
		if err := json.Unmarshal([]byte(text), &parsed); err == nil {
			return argumentObject(parsed)
		}
		result := firstLineDefault(text)
		return &result
	}
	record, ok := asRecord(args)
	if !ok {
		return nil
	}
	for _, key := range argumentObjectKeys {
		if value, exists := record[key]; exists {
			if text, ok := value.(string); ok && strings.TrimSpace(text) != "" {
				result := firstLineDefault(text)
				return &result
			}
		}
	}
	encoded, err := jsonString(args, "")
	if err != nil {
		encoded = fmt.Sprint(args)
	}
	result := firstLineDefault(encoded)
	return &result
}

func argumentTextFromBlock(block session.ContentBlock) *string {
	payload, ok := asRecord(block.Payload)
	if !ok {
		return nil
	}
	if value, exists := payload["arguments"]; exists && value != nil {
		return argumentObject(value)
	}
	if value, exists := payload["input"]; exists && value != nil {
		return argumentObject(value)
	}
	return nil
}

func blockTextValue(block session.ContentBlock) (string, bool) {
	if block.Text == nil {
		return "", false
	}
	return *block.Text, true
}

func blockToolName(block session.ContentBlock, fallback string) string {
	if block.ToolName == nil {
		return fallback
	}
	return *block.ToolName
}

func callInputText(block session.ContentBlock) string {
	if block.Text != nil && *block.Text != "" {
		return *block.Text
	}
	payload, ok := asRecord(block.Payload)
	if !ok {
		return ""
	}
	for _, key := range []string{"arguments", "input", "state"} {
		if value, exists := payload[key]; exists && value != nil {
			if text, ok := stringifyValue(value); ok {
				return text
			}
		}
	}
	return ""
}

func resultOutputText(block session.ContentBlock) (string, bool) {
	if block.Text != nil && *block.Text != "" {
		return *block.Text, true
	}
	payload, ok := asRecord(block.Payload)
	if !ok {
		return "", false
	}
	var chosen any
	found := false
	if value, exists := payload["output"]; exists && value != nil {
		chosen, found = value, true
	}
	if !found {
		if state, ok := asRecord(payload["state"]); ok {
			if value, exists := state["output"]; exists && value != nil {
				chosen, found = value, true
			}
		}
	}
	if !found {
		if value, exists := payload["content"]; exists && value != nil {
			chosen, found = value, true
		}
	}
	if !found {
		return "", false
	}
	return stringifyValue(chosen)
}

func resultIsError(block session.ContentBlock) bool {
	if block.IsError != nil && *block.IsError {
		return true
	}
	payload, ok := asRecord(block.Payload)
	if !ok {
		return false
	}
	value, ok := payload["is_error"].(bool)
	return ok && value
}

var toolVerbPatterns = []struct {
	re   *regexp.Regexp
	verb string
}{
	{regexp.MustCompile(`(?i)^(read|view|cat)$`), "已读取"},
	{regexp.MustCompile(`(?i)^(bash|shell|terminal|exec|command)$`), "运行命令"},
	{regexp.MustCompile(`(?i)^(edit|write|apply|str_replace|save)$`), "已编辑"},
	{regexp.MustCompile(`(?i)^(grep|search|rg|find)$`), "已搜索"},
	{regexp.MustCompile(`(?i)^(ls|list|glob|tree)$`), "已列出"},
	{regexp.MustCompile(`(?i)^(web|websearch|search_web|fetch|browser)$`), "已检索网页"},
	{regexp.MustCompile(`(?i)^(todo|todowrite|plan)$`), "更新计划"},
	{regexp.MustCompile(`(?i)^(subagent|task|agent)$`), "子代理"},
}

func toolVerb(toolName string) string {
	for _, entry := range toolVerbPatterns {
		if entry.re.MatchString(toolName) {
			return entry.verb
		}
	}
	return toolName
}

func makeToolRow(message session.SessionMessage, blockIndex int, block session.ContentBlock, toolName string) timelineItem {
	summary := ""
	if parsed := argumentTextFromBlock(block); parsed != nil {
		summary = *parsed
	}
	return timelineItem{
		Kind:       kindTool,
		Key:        fmt.Sprintf("%s:%d", message.ID, blockIndex),
		ToolName:   toolName,
		Label:      toolVerb(toolName),
		Summary:    summary,
		DetailText: callInputText(block),
		Status:     "no-result",
	}
}

func applyResultToRow(row *timelineItem, block session.ContentBlock) {
	output, _ := resultOutputText(block)
	row.Status = "ok"
	if resultIsError(block) {
		row.Status = "error"
	}
	parts := make([]string, 0, 2)
	if row.DetailText != "" {
		parts = append(parts, row.DetailText)
	}
	if output != "" {
		parts = append(parts, output)
	}
	row.DetailText = strings.Join(parts, toolRowResultSeparator)
}

func blocksOf(message session.SessionMessage) []session.ContentBlock {
	if message.Blocks == nil {
		return nil
	}
	return message.Blocks
}

type markerDetails struct {
	label     string
	sessionID string
}

func markerInfo(message session.SessionMessage) (markerDetails, bool) {
	for _, block := range blocksOf(message) {
		payload, ok := asRecord(block.Payload)
		if !ok {
			continue
		}
		kind, ok := payload["type"].(string)
		if !ok || kind != "subagent_started" {
			continue
		}
		sessionID := ""
		if value, ok := payload["session_id"].(string); ok {
			sessionID = value
		} else if message.SessionID != nil {
			sessionID = *message.SessionID
		}
		if sessionID == "" {
			continue
		}
		label := "子代理会话"
		if title, ok := payload["title"].(string); ok && strings.TrimSpace(title) != "" {
			label = title
		}
		return markerDetails{label: label, sessionID: sessionID}, true
	}
	return markerDetails{}, false
}

func buildTimelineItems(messages []session.SessionMessage) []timelineItem {
	subagentCallIDs := map[string]bool{}
	for _, message := range messages {
		for _, block := range blocksOf(message) {
			if block.Kind == "subagent_run" && block.ToolCallID != nil && *block.ToolCallID != "" {
				subagentCallIDs[*block.ToolCallID] = true
			}
		}
	}

	markers := map[string]markerDetails{}
	for _, message := range messages {
		if marker, ok := markerInfo(message); ok {
			markers[message.ID] = marker
		}
	}
	childSessionIDs := map[string]bool{}
	for _, marker := range markers {
		childSessionIDs[marker.sessionID] = true
	}
	buckets := map[string][]session.SessionMessage{}
	mainFlow := make([]session.SessionMessage, 0, len(messages))
	for _, message := range messages {
		if _, ok := markers[message.ID]; ok {
			mainFlow = append(mainFlow, message)
			continue
		}
		if message.SessionID != nil && childSessionIDs[*message.SessionID] {
			bucket := buckets[*message.SessionID]
			bucket = append(bucket, message)
			buckets[*message.SessionID] = bucket
			continue
		}
		mainFlow = append(mainFlow, message)
	}

	items := make([]timelineItem, 0)
	pendingCalls := map[string]int{}
	for _, message := range mainFlow {
		if marker, ok := markers[message.ID]; ok {
			bucket := buckets[marker.sessionID]
			inner := make([]timelineItem, 0)
			bucketPending := map[string]int{}
			for _, bucketMessage := range bucket {
				processMessage(bucketMessage, &inner, subagentCallIDs, bucketPending)
			}
			items = append(items, timelineItem{
				Kind:      kindSubagentGroup,
				Key:       message.ID + ":group",
				Label:     marker.label,
				SessionID: marker.sessionID,
				Items:     inner,
			})
			continue
		}
		processMessage(message, &items, subagentCallIDs, pendingCalls)
	}
	return items
}

func processMessage(message session.SessionMessage, items *[]timelineItem, subagentCallIDs map[string]bool, pendingCalls map[string]int) {
	blocks := blocksOf(message)
	hasSubagent := false
	for _, block := range blocks {
		if block.Kind == "subagent_run" {
			hasSubagent = true
			break
		}
	}
	if hasSubagent {
		pushSubagentEntry(items, message)
		return
	}
	if _, ok := markerInfo(message); ok {
		return
	}

	var textBlocks []session.ContentBlock
	flushText := func() {
		if len(textBlocks) == 0 {
			return
		}
		role := "other"
		switch message.Role {
		case "user":
			role = "user"
		case "assistant":
			role = "assistant"
		}
		*items = append(*items, timelineItem{
			Kind:    kindText,
			Key:     fmt.Sprintf("%s:text-%d", message.ID, len(*items)),
			Role:    role,
			Message: message,
			Blocks:  append([]session.ContentBlock(nil), textBlocks...),
		})
		textBlocks = nil
	}

	for blockIndex, block := range blocks {
		if conversationTextKinds[block.Kind] {
			textBlocks = append(textBlocks, block)
			continue
		}
		if block.Kind == "thinking" {
			flushText()
			if block.Text != nil && *block.Text != "" {
				*items = append(*items, timelineItem{
					Kind:     kindCollapsedBlock,
					Key:      fmt.Sprintf("%s:%d", message.ID, blockIndex),
					Text:     *block.Text,
					Label:    "思考",
					Markdown: true,
				})
			}
			continue
		}
		if toolCallKinds[block.Kind] {
			flushText()
			toolName := blockToolName(block, "tool")
			callID := ""
			if block.ToolCallID != nil {
				callID = *block.ToolCallID
			}
			if callID != "" && subagentCallIDs[callID] {
				continue
			}
			row := makeToolRow(message, blockIndex, block, toolName)
			*items = append(*items, row)
			if callID != "" {
				pendingCalls[callID] = len(*items) - 1
			}
			continue
		}
		if toolResultKinds[block.Kind] {
			flushText()
			callID := ""
			if block.ToolCallID != nil {
				callID = *block.ToolCallID
			}
			index, found := 0, false
			if callID != "" {
				index, found = pendingCalls[callID]
			}
			if found && index >= 0 && index < len(*items) {
				applyResultToRow(&(*items)[index], block)
				delete(pendingCalls, callID)
			} else {
				toolName := blockToolName(block, "tool")
				status := "ok"
				if resultIsError(block) {
					status = "error"
				}
				detail, _ := resultOutputText(block)
				*items = append(*items, timelineItem{
					Kind:       kindTool,
					Key:        fmt.Sprintf("%s:%d", message.ID, blockIndex),
					ToolName:   toolName,
					Label:      toolVerb(toolName),
					Summary:    "",
					DetailText: detail,
					Status:     status,
				})
			}
			continue
		}
		if block.Kind == "image" {
			reference := ""
			if block.Text != nil {
				reference = strings.TrimSpace(*block.Text)
			}
			if reference != "" {
				flushText()
				*items = append(*items, timelineItem{
					Kind:      kindImage,
					Key:       fmt.Sprintf("%s:%d", message.ID, blockIndex),
					Reference: reference,
					Payload:   block.Payload,
				})
				continue
			}
		}
		if block.Kind == "message_error" {
			errorText := ""
			if block.Text != nil {
				errorText = strings.TrimSpace(*block.Text)
			}
			if errorText != "" {
				flushText()
				detail, _ := stringifyValue(block.Payload)
				*items = append(*items, timelineItem{
					Kind:       kindMessageError,
					Key:        fmt.Sprintf("%s:%d", message.ID, blockIndex),
					Text:       errorText,
					DetailText: detail,
				})
				continue
			}
		}

		flushText()
		var text string
		if block.Text != nil {
			text = *block.Text
		} else if payloadText, ok := stringifyValue(block.Payload); ok {
			text = payloadText
		}
		if text != "" {
			label := block.Kind
			if mapped, ok := collapsedBlockLabels[block.Kind]; ok {
				label = mapped
			}
			*items = append(*items, timelineItem{
				Kind:     kindCollapsedBlock,
				Key:      fmt.Sprintf("%s:%d", message.ID, blockIndex),
				Text:     text,
				Label:    label,
				Markdown: false,
				BodyText: collapsedBodyText(block.Kind, text),
			})
		}
	}
	flushText()
}

func pushSubagentEntry(items *[]timelineItem, message session.SessionMessage) {
	filteredIndex := 0
	for _, block := range blocksOf(message) {
		if block.Kind != "subagent_run" {
			continue
		}
		index := filteredIndex
		filteredIndex++
		payload := parseSubagentRunPayload(block.Payload)
		if payload == nil {
			continue
		}
		for runIndex := range payload.Runs {
			run := payload.Runs[runIndex]
			status := "ok"
			if isFailedSubagentRun(run) {
				status = "error"
			}
			copiedRun := run
			*items = append(*items, timelineItem{
				Kind:   kindSubagent,
				Key:    fmt.Sprintf("%s:subagent-%d-%d", message.ID, index, runIndex),
				Label:  run.agentLabel(),
				Status: status,
				Title:  run.taskTitle(),
				Run:    &copiedRun,
			})
		}
	}
}

func itemSearchText(item timelineItem) string {
	parts := []string{item.Key}
	switch item.Kind {
	case kindText:
		parts = append(parts, item.Role)
		for _, block := range item.Blocks {
			if block.Text != nil {
				parts = append(parts, *block.Text)
			} else {
				parts = append(parts, "")
			}
		}
	case kindTool:
		parts = append(parts, item.ToolName, item.Label, item.Summary, item.DetailText)
	case kindCollapsedBlock:
		parts = append(parts, item.Text)
	case kindMessageError:
		parts = append(parts, item.Text, item.DetailText)
	case kindImage:
		parts = append(parts, item.Reference)
	case kindSubagent:
		parts = append(parts, item.Label)
		if item.Title != nil {
			parts = append(parts, *item.Title)
		} else {
			parts = append(parts, "")
		}
		if item.Run != nil {
			if item.Run.Task != nil {
				parts = append(parts, *item.Run.Task)
			} else {
				parts = append(parts, "")
			}
			if item.Run.Stderr != nil {
				parts = append(parts, *item.Run.Stderr)
			} else {
				parts = append(parts, "")
			}
			if item.Run.ErrorMessage != nil {
				parts = append(parts, *item.Run.ErrorMessage)
			} else {
				parts = append(parts, "")
			}
			conclusionBlocks := []string{}
			if len(item.Run.NestedMessages) > 0 {
				last := item.Run.NestedMessages[len(item.Run.NestedMessages)-1]
				for _, block := range blocksOf(last) {
					if block.Text != nil {
						conclusionBlocks = append(conclusionBlocks, *block.Text)
					} else {
						conclusionBlocks = append(conclusionBlocks, "")
					}
				}
			}
			parts = append(parts, strings.Join(conclusionBlocks, "\n"))
		}
	case kindSubagentGroup:
		parts = append(parts, item.Label)
		for _, child := range item.Items {
			parts = append(parts, itemSearchText(child))
		}
	case kindProcessGroup:
		for _, child := range item.Items {
			parts = append(parts, itemSearchText(child))
		}
	}
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if normalized := normalizeFilterValue(part); normalized != "" {
			out = append(out, normalized)
		}
	}
	return strings.Join(out, "\n")
}

func formatFloat(value float64) string {
	if value == float64(int64(value)) {
		return strconv.FormatInt(int64(value), 10)
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func formatFixed(value float64, places int) string {
	return strconv.FormatFloat(value, 'f', places, 64)
}

func formatTokenCount(value float64) string {
	return formatTokenCountValue(value)
}
