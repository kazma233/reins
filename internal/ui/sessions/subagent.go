package sessions

import (
	"encoding/json"
	"strings"

	"reins/internal/session"
)

type subagentUsage struct {
	Input         float64
	Output        float64
	CacheRead     float64
	CacheWrite    float64
	ContextTokens float64
	Turns         float64
	Cost          float64
}

type subagentRun struct {
	Agent          *string
	AgentSource    *string
	Task           *string
	Model          *string
	StopReason     *string
	ExitCode       *float64
	Stderr         *string
	ErrorMessage   *string
	Usage          *subagentUsage
	NestedMessages []session.SessionMessage
}

type subagentRunPayload struct {
	Runs []subagentRun
}

func stringField(record map[string]any, key string) *string {
	value, ok := record[key]
	if !ok {
		return nil
	}
	text, ok := value.(string)
	if !ok {
		return nil
	}
	return &text
}

func parseSubagentUsage(value any) *subagentUsage {
	record, ok := asRecord(value)
	if !ok {
		return nil
	}
	usage := &subagentUsage{}
	if n, ok := numberValue(record["input"]); ok {
		usage.Input = n
	}
	if n, ok := numberValue(record["output"]); ok {
		usage.Output = n
	}
	if n, ok := numberValue(record["cacheRead"]); ok {
		usage.CacheRead = n
	}
	if n, ok := numberValue(record["cacheWrite"]); ok {
		usage.CacheWrite = n
	}
	if n, ok := numberValue(record["contextTokens"]); ok {
		usage.ContextTokens = n
	}
	if n, ok := numberValue(record["turns"]); ok {
		usage.Turns = n
	}
	if cost, ok := record["cost"]; ok {
		if n, ok := numberValue(cost); ok {
			usage.Cost = n
		} else if costRecord, ok := asRecord(cost); ok {
			if n, ok := numberValue(costRecord["total"]); ok {
				usage.Cost = n
			}
		}
	}
	return usage
}

func parseNestedMessages(value any) []session.SessionMessage {
	out := []session.SessionMessage{}
	for _, raw := range asSlice(value) {
		switch item := raw.(type) {
		case session.SessionMessage:
			out = append(out, normalizeSessionMessage(item))
		case map[string]any:
			encoded, err := json.Marshal(item)
			if err != nil {
				continue
			}
			var message session.SessionMessage
			if err := json.Unmarshal(encoded, &message); err != nil {
				continue
			}
			out = append(out, normalizeSessionMessage(message))
		}
	}
	return out
}

func normalizeSessionMessage(message session.SessionMessage) session.SessionMessage {
	if message.Blocks == nil {
		message.Blocks = []session.ContentBlock{}
	}
	return message
}

// parseSubagentRunPayload 解析 Pi 子代理扩展 payload；非法 run 逐项丢弃，空结果不生成入口行。
func parseSubagentRunPayload(payload any) *subagentRunPayload {
	record, ok := asRecord(payload)
	if !ok {
		return nil
	}
	rawRuns, exists := record["runs"]
	if !exists {
		return nil
	}
	items := asSlice(rawRuns)
	if len(items) == 0 {
		return nil
	}
	runs := make([]subagentRun, 0, len(items))
	for _, raw := range items {
		runRecord, ok := asRecord(raw)
		if !ok {
			continue
		}
		run := subagentRun{
			Agent:          stringField(runRecord, "agent"),
			AgentSource:    stringField(runRecord, "agentSource"),
			Task:           stringField(runRecord, "task"),
			Model:          stringField(runRecord, "model"),
			StopReason:     stringField(runRecord, "stopReason"),
			Stderr:         stringField(runRecord, "stderr"),
			ErrorMessage:   stringField(runRecord, "errorMessage"),
			Usage:          parseSubagentUsage(runRecord["usage"]),
			NestedMessages: parseNestedMessages(runRecord["nestedMessages"]),
		}
		if exit := runRecord["exitCode"]; exit != nil {
			if n, ok := numberValue(exit); ok {
				run.ExitCode = &n
			}
		}
		runs = append(runs, run)
	}
	if len(runs) == 0 {
		return nil
	}
	return &subagentRunPayload{Runs: runs}
}

func (r subagentRun) agentLabel() string {
	if r.Agent != nil {
		return *r.Agent
	}
	return "子代理"
}

func isFailedSubagentRun(run subagentRun) bool {
	if run.StopReason != nil && *run.StopReason == "error" {
		return true
	}
	return run.ExitCode != nil && *run.ExitCode != 0
}

func (r subagentRun) taskTitle() *string {
	if r.Task == nil || strings.TrimSpace(*r.Task) == "" {
		return nil
	}
	title := firstLine(*r.Task, 60)
	if title == "" {
		return nil
	}
	return &title
}

func (r subagentRun) usageChips() []usageChip {
	usage := r.Usage
	if usage == nil {
		return nil
	}
	var chips []usageChip
	if usage.Input != 0 {
		chips = append(chips, usageChip{Label: "输入", Value: formatTokenCount(usage.Input)})
	}
	if usage.Output != 0 {
		chips = append(chips, usageChip{Label: "输出", Value: formatTokenCount(usage.Output)})
	}
	if usage.CacheRead != 0 {
		chips = append(chips, usageChip{Label: "缓存读", Value: formatTokenCount(usage.CacheRead)})
	}
	if usage.Turns != 0 {
		chips = append(chips, usageChip{Label: "轮次", Value: formatFloat(usage.Turns)})
	}
	if usage.ContextTokens != 0 {
		chips = append(chips, usageChip{Label: "上下文", Value: formatTokenCount(usage.ContextTokens)})
	}
	if usage.Cost != 0 {
		chips = append(chips, usageChip{Label: "成本", Value: "$" + formatFixed(usage.Cost, 4)})
	}
	return chips
}

type usageChip struct {
	Label string
	Value string
}
