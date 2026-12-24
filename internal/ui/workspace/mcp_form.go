package workspace

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	domain "reins/internal/workspace"
)

type mcpFormState struct {
	OriginalName *string
	Name         string
	Transport    domain.McpTransport
	CreatedAt    *int64
	Homepage     string
	Command      string
	Args         string
	Env          string
	URL          string
	Headers      string
	Timeout      string
	Errors       fieldErrors
}

func emptyMcpForm() mcpFormState {
	return mcpFormState{Transport: domain.TransportStdio, Errors: fieldErrors{}}
}

func formatKeyValueText(values map[string]string) string {
	if len(values) == 0 {
		return ""
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, key+"="+values[key])
	}
	return strings.Join(lines, "\n")
}

func formFromMcp(mcp domain.McpConfigView) mcpFormState {
	original := mcp.Name
	form := mcpFormState{
		OriginalName: &original,
		Name:         mcp.Name,
		Transport:    mcp.Transport,
		CreatedAt:    mcp.CreatedAt,
		Args:         strings.Join(mcp.Args, "\n"),
		Env:          formatKeyValueText(mcp.Env),
		Headers:      formatKeyValueText(mcp.Headers),
		Errors:       fieldErrors{},
	}
	if mcp.Homepage != nil {
		form.Homepage = *mcp.Homepage
	}
	if mcp.Command != nil {
		form.Command = *mcp.Command
	}
	if mcp.URL != nil {
		form.URL = *mcp.URL
	}
	if mcp.Timeout != nil {
		form.Timeout = strconv.FormatUint(*mcp.Timeout, 10)
	}
	return form
}

func parseKeyValueText(value string) (map[string]string, error) {
	result := map[string]string{}
	for _, rawLine := range strings.Split(value, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		separator := strings.IndexByte(line, '=')
		if separator <= 0 {
			return nil, fmt.Errorf("格式错误: %s", line)
		}
		key := strings.TrimSpace(line[:separator])
		if key == "" {
			return nil, fmt.Errorf("格式错误: %s", line)
		}
		result[key] = strings.TrimSpace(line[separator+1:])
	}
	return result, nil
}

func parseLineList(value string) []string {
	out := []string{}
	for _, rawLine := range strings.Split(value, "\n") {
		if line := strings.TrimSpace(rawLine); line != "" {
			out = append(out, line)
		}
	}
	return out
}

func keyValueError(value, label string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	for _, rawLine := range strings.Split(value, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if strings.IndexByte(line, '=') <= 0 {
			return fmt.Sprintf("%s 第「%s」行缺少 “=”，每行需要写成 KEY=VALUE。", label, line)
		}
	}
	return ""
}

// parseTimeoutText accepts integer milliseconds only, matching the Go wire
// field *uint64; decimals/scientific notation would pass the old UI but be
// rejected by the domain.
func parseTimeoutText(value string) (*uint64, bool) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, true
	}
	if strings.HasPrefix(trimmed, "-") {
		return nil, false
	}
	if strings.HasPrefix(trimmed, "+") {
		trimmed = trimmed[1:]
	}
	if trimmed == "" {
		return nil, false
	}
	for _, r := range trimmed {
		if r < '0' || r > '9' {
			return nil, false
		}
	}
	parsed, err := strconv.ParseUint(trimmed, 10, 64)
	if err != nil {
		return nil, false
	}
	return &parsed, true
}

func isMcpNameValid(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			continue
		}
		return false
	}
	return true
}

func buildMcpErrors(form mcpFormState) fieldErrors {
	errors := fieldErrors{}
	name := strings.TrimSpace(form.Name)
	if name == "" {
		errors["name"] = "请填写 MCP 名称。"
	} else if (form.OriginalName == nil || name != *form.OriginalName) && !isMcpNameValid(name) {
		errors["name"] = "MCP 名称只能包含字母、数字、- 和 _。"
	}
	if form.Transport == domain.TransportStdio && strings.TrimSpace(form.Command) == "" {
		errors["command"] = "stdio 模式需要填写 command。"
	}
	if form.Transport != domain.TransportStdio && strings.TrimSpace(form.URL) == "" {
		errors["url"] = "远程模式需要填写 MCP 链接。"
	}
	if _, ok := parseTimeoutText(form.Timeout); !ok {
		errors["timeout"] = "timeout 需要是大于等于 0 的数字。"
	}
	if form.Transport == domain.TransportStdio {
		if msg := keyValueError(form.Env, "Env"); msg != "" {
			errors["env"] = msg
		}
	} else {
		if msg := keyValueError(form.Headers, "Headers"); msg != "" {
			errors["headers"] = msg
		}
	}
	return errors
}

func buildMcpPayload(form mcpFormState) (mcpPayload, fieldErrors) {
	errors := buildMcpErrors(form)
	if len(errors) > 0 {
		return mcpPayload{}, errors
	}
	timeout, _ := parseTimeoutText(form.Timeout)
	name := strings.TrimSpace(form.Name)
	homepage := strings.TrimSpace(form.Homepage)
	var homepagePtr *string
	if homepage != "" {
		homepagePtr = &homepage
	}
	payload := mcpPayload{
		Name:      name,
		Transport: form.Transport,
		Homepage:  homepagePtr,
		Args:      []string{},
		Env:       map[string]string{},
		Headers:   map[string]string{},
		Timeout:   timeout,
	}
	if form.Transport == domain.TransportStdio {
		command := strings.TrimSpace(form.Command)
		payload.Command = &command
		payload.Args = parseLineList(form.Args)
		env, _ := parseKeyValueText(form.Env)
		payload.Env = env
	} else {
		url := strings.TrimSpace(form.URL)
		payload.URL = &url
		headers, _ := parseKeyValueText(form.Headers)
		payload.Headers = headers
	}
	return payload, fieldErrors{}
}
