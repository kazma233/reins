// mcp_prefill.go：既有目标配置条目 → canonical 预填配置的反读。格式知识
// 按 writer 分派，避免巡检与 UI 重复解析各工具字段口径；反读为 best-effort，
// 无法识别时返回 nil（条目仍作为未受管控候选展示，点击只填名称）。
package workspace

import (
	"encoding/json"
	"math"
	"strings"

	"reins/internal/support"
)

func newMcpEntryPrefill(transport McpTransport) *McpEntryPrefill {
	return &McpEntryPrefill{
		Transport: transport,
		Args:      []string{},
		Env:       map[string]string{},
		Headers:   map[string]string{},
	}
}

func decodeCommonPrefill(configPath string, raw any) *McpEntryPrefill {
	object, ok := support.AsObject(raw)
	if !ok {
		return nil
	}
	format, err := detectMCPFileFormat(configPath)
	if err != nil {
		return nil
	}
	transport, ok := mcpTransportFromEntry(object)
	if !ok {
		transport = inferEntryTransport(object)
	}
	prefill := newMcpEntryPrefill(transport)
	switch transport {
	case TransportStdio:
		if command, ok := stringField(object, "command"); ok {
			value := command
			prefill.Command = &value
		}
		prefill.Args = stringListField(object, "args")
		prefill.Env = stringMapField(object, "env")
	default:
		if url, ok := stringField(object, "url"); ok {
			value := url
			prefill.URL = &value
		}
		headersKey := "headers"
		if format == mcpFormatTOML {
			headersKey = "http_headers"
		}
		prefill.Headers = stringMapField(object, headersKey)
	}
	if format == mcpFormatTOML {
		if value, ok := object["tool_timeout_sec"]; ok {
			prefill.Timeout = millisecondsFromSeconds(value)
		}
	}
	return prefill
}

func decodeGrokPrefill(raw any) *McpEntryPrefill {
	object, ok := support.AsObject(raw)
	if !ok {
		return nil
	}
	transport, ok := mcpTransportFromEntry(object)
	if !ok {
		transport = inferEntryTransport(object)
	}
	prefill := newMcpEntryPrefill(transport)
	switch transport {
	case TransportStdio:
		if command, ok := stringField(object, "command"); ok {
			value := command
			prefill.Command = &value
		}
		prefill.Args = stringListField(object, "args")
		prefill.Env = stringMapField(object, "env")
	default:
		if url, ok := stringField(object, "url"); ok {
			value := url
			prefill.URL = &value
		}
		prefill.Headers = stringMapField(object, "headers")
	}
	if value, ok := object["tool_timeout_sec"]; ok {
		prefill.Timeout = millisecondsFromSeconds(value)
	}
	return prefill
}

func decodeOpenCodePrefill(raw any) *McpEntryPrefill {
	object, ok := support.AsObject(raw)
	if !ok {
		return nil
	}
	transport, ok := mcpTransportFromEntry(object)
	if !ok {
		transport = inferEntryTransport(object)
	}
	prefill := newMcpEntryPrefill(transport)
	switch transport {
	case TransportStdio:
		command, args := decodeOpenCodeCommand(object["command"])
		if command != "" {
			value := command
			prefill.Command = &value
		}
		prefill.Args = args
		prefill.Env = stringMapField(object, "environment")
	default:
		if url, ok := stringField(object, "url"); ok {
			value := url
			prefill.URL = &value
		}
		prefill.Headers = stringMapField(object, "headers")
	}
	if value, ok := object["timeout"]; ok {
		prefill.Timeout = timeoutMilliseconds(value)
	}
	return prefill
}

func decodeDshPrefill(raw any) *McpEntryPrefill {
	object, ok := support.AsObject(raw)
	if !ok {
		return nil
	}
	transport := TransportStdio
	if transportText, ok := stringField(object, "transport"); ok {
		switch strings.ToLower(strings.TrimSpace(transportText)) {
		case "stdio":
			transport = TransportStdio
		case "sse":
			transport = TransportSSE
		case "streamable-http", "streamable_http", "http":
			transport = TransportHTTP
		default:
			transport = inferEntryTransport(object)
		}
	} else {
		transport = inferEntryTransport(object)
	}
	prefill := newMcpEntryPrefill(transport)
	switch transport {
	case TransportStdio:
		if command, ok := stringField(object, "command"); ok {
			value := command
			prefill.Command = &value
		}
		prefill.Args = stringListField(object, "args")
		prefill.Env = stringMapField(object, "env")
	default:
		if url, ok := stringField(object, "url"); ok {
			value := url
			prefill.URL = &value
		}
		prefill.Headers = stringMapField(object, "headers")
	}
	if value, ok := object["toolCallTimeoutMs"]; ok {
		prefill.Timeout = timeoutMilliseconds(value)
	}
	return prefill
}

// mcpTransportFromEntry：显式 type/transport 口径归一；无显式值时返回 false。
func mcpTransportFromEntry(object map[string]any) (McpTransport, bool) {
	value, ok := stringField(object, "type")
	if !ok {
		value, ok = stringField(object, "transport")
	}
	if !ok {
		return "", false
	}
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "stdio", "local":
		return TransportStdio, true
	case "http", "remote", "streamable-http", "streamable_http":
		return TransportHTTP, true
	case "sse":
		return TransportSSE, true
	}
	return "", false
}

func inferEntryTransport(object map[string]any) McpTransport {
	if url, ok := stringField(object, "url"); ok && strings.TrimSpace(url) != "" {
		return TransportHTTP
	}
	return TransportStdio
}

func decodeOpenCodeCommand(value any) (string, []string) {
	switch command := value.(type) {
	case []string:
		if len(command) == 0 {
			return "", []string{}
		}
		return command[0], append([]string{}, command[1:]...)
	case []any:
		parts := make([]string, 0, len(command))
		for _, item := range command {
			if part, ok := support.AsString(item); ok {
				parts = append(parts, part)
			}
		}
		if len(parts) == 0 {
			return "", []string{}
		}
		return parts[0], append([]string{}, parts[1:]...)
	case string:
		return command, []string{}
	}
	return "", []string{}
}

func stringField(object map[string]any, key string) (string, bool) {
	value, ok := object[key]
	if !ok {
		return "", false
	}
	return support.AsString(value)
}

func stringListField(object map[string]any, key string) []string {
	value, ok := object[key]
	if !ok {
		return []string{}
	}
	switch list := value.(type) {
	case []string:
		return append([]string{}, list...)
	case []any:
		out := make([]string, 0, len(list))
		for _, item := range list {
			if part, ok := support.AsString(item); ok {
				out = append(out, part)
			}
		}
		return out
	}
	return []string{}
}

func stringMapField(object map[string]any, key string) map[string]string {
	value, ok := object[key]
	if !ok {
		return map[string]string{}
	}
	out := map[string]string{}
	switch entries := value.(type) {
	case map[string]string:
		for key, item := range entries {
			out[key] = item
		}
	case map[string]any:
		for key, item := range entries {
			if text, ok := support.AsString(item); ok {
				out[key] = text
			}
		}
	}
	return out
}

func numberField(value any) (float64, bool) {
	switch number := value.(type) {
	case json.Number:
		parsed, err := number.Float64()
		return parsed, err == nil
	case int:
		return float64(number), true
	case int64:
		return float64(number), true
	case uint64:
		return float64(number), true
	case float64:
		return number, true
	case float32:
		return float64(number), true
	}
	return 0, false
}

func timeoutMilliseconds(value any) *uint64 {
	seconds, ok := numberField(value)
	if !ok || math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 0 || math.Trunc(seconds) != seconds {
		return nil
	}
	if seconds > float64(^uint64(0)) {
		return nil
	}
	milliseconds := uint64(seconds)
	return &milliseconds
}

func millisecondsFromSeconds(value any) *uint64 {
	seconds, ok := numberField(value)
	if !ok || math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 0 {
		return nil
	}
	milliseconds := math.Round(seconds * 1000)
	if milliseconds < 0 || milliseconds > float64(^uint64(0)) {
		return nil
	}
	result := uint64(milliseconds)
	return &result
}
