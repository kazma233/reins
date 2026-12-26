package workspace

import (
	"bytes"
	"encoding/json"
	"strings"

	domain "reins/internal/workspace"
)

const invalidProjectRootMessage = "项目根目录需为绝对路径或以 ~/ 开头。"

type fieldErrors map[string]string

func configProblemsOf(doc *domain.WorkspaceConfigDocument) []domain.ConfigProblem {
	if doc == nil {
		return nil
	}
	return doc.Validation.Problems
}

func problemsInKind(problems []domain.ConfigProblem, kind domain.ConfigEntryKind) []domain.ConfigProblem {
	out := make([]domain.ConfigProblem, 0)
	for _, problem := range problems {
		if problem.Kind == kind {
			out = append(out, problem)
		}
	}
	return out
}

func canDeleteConfigProblem(problem domain.ConfigProblem) bool {
	return problem.Kind != "" && strings.TrimSpace(problem.ID) != ""
}

func parseCommaSeparatedList(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func joinCommaList(values []string) string {
	return strings.Join(values, ", ")
}

func buildSkillPathErrors(name, dir string) fieldErrors {
	errors := fieldErrors{}
	if strings.TrimSpace(name) == "" {
		errors["name"] = "请填写条目名。"
	}
	if strings.TrimSpace(dir) == "" {
		errors["dir"] = "请填写技能目录，或先选一个预设。"
	}
	return errors
}

func buildMcpPathErrors(originalName *string, name, configPath, configType, configPrefix string, prefixRequired bool) fieldErrors {
	errors := fieldErrors{}
	if strings.TrimSpace(name) == "" {
		errors["name"] = "请填写条目名。"
	}
	if strings.TrimSpace(configPath) == "" {
		errors["configPath"] = "请填写 MCP 配置文件路径，或先选一个预设。"
	}
	if originalName == nil && strings.TrimSpace(configType) == "" {
		errors["configType"] = "请选择 MCP 配置格式。"
	}
	if prefixRequired && strings.TrimSpace(configPrefix) == "" {
		errors["configPrefix"] = "请填写 configPrefix。"
	}
	return errors
}

func uniquePathName(base string, existing []string) string {
	name := strings.TrimSpace(base)
	if name == "" {
		return ""
	}
	used := map[string]bool{}
	for _, item := range existing {
		used[strings.TrimSpace(item)] = true
	}
	if !used[name] {
		return name
	}
	for index := 2; ; index++ {
		candidate := name + " (" + itoa(index) + ")"
		if !used[candidate] {
			return candidate
		}
	}
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	var buf [24]byte
	i := len(buf)
	for value > 0 {
		i--
		buf[i] = byte('0' + value%10)
		value /= 10
	}
	return string(buf[i:])
}

func formatMcpTransport(transport domain.McpTransport) string {
	switch transport {
	case domain.TransportStdio:
		return "本地命令（stdio）"
	case domain.TransportHTTP:
		return "HTTP"
	case domain.TransportSSE:
		return "SSE"
	default:
		return string(transport)
	}
}

func isValidProjectRoot(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return true
	}
	if strings.HasPrefix(trimmed, "~/") || strings.HasPrefix(trimmed, "/") {
		return true
	}
	if len(trimmed) >= 3 && isASCIIAlpha(trimmed[0]) && trimmed[1] == ':' && (trimmed[2] == '\\' || trimmed[2] == '/') {
		return true
	}
	return strings.HasPrefix(trimmed, `\\`) && len(trimmed) > 2 && trimmed[2] != '\\'
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

type batchExportEntry struct {
	Repo                string   `json:"repo"`
	Ref                 string   `json:"ref"`
	Description         string   `json:"description,omitempty"`
	IncludeNamePatterns []string `json:"include_name_patterns,omitempty"`
	IncludePathPatterns []string `json:"include_path_patterns,omitempty"`
}

// buildSkillSourcesBatchJSON mirrors the batch import schema: git sources
// only, blank ref defaults to main, blank description / empty pattern lists
// are omitted, two-space pretty output with snake_case keys.
func buildSkillSourcesBatchJSON(sources []domain.SkillSourceConfigView) (string, bool) {
	entries := make([]batchExportEntry, 0, len(sources))
	for _, source := range sources {
		if source.Type != "git" {
			continue
		}
		ref := "main"
		if source.Ref != nil && strings.TrimSpace(*source.Ref) != "" {
			ref = strings.TrimSpace(*source.Ref)
		}
		entry := batchExportEntry{Repo: source.Repo, Ref: ref}
		if source.Description != nil {
			if desc := strings.TrimSpace(*source.Description); desc != "" {
				entry.Description = desc
			}
		}
		if len(source.IncludeNamePatterns) > 0 {
			entry.IncludeNamePatterns = source.IncludeNamePatterns
		}
		if len(source.IncludePathPatterns) > 0 {
			entry.IncludePathPatterns = source.IncludePathPatterns
		}
		entries = append(entries, entry)
	}
	if len(entries) == 0 {
		return "", false
	}
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(entries); err != nil {
		return "", false
	}
	return strings.TrimSuffix(buf.String(), "\n"), true
}

type dirStateTone int

const (
	dirToneNeutral dirStateTone = iota
	dirToneWarning
	dirToneInfo
	dirToneDanger
)

func skillPathDirStateTone(state domain.SkillPathDirState) dirStateTone {
	switch state {
	case domain.SkillPathDirMissing:
		return dirToneWarning
	case domain.SkillPathDirAlias:
		return dirToneInfo
	case domain.SkillPathDirBrokenLink, domain.SkillPathDirNotDirectory, domain.SkillPathDirInaccessible, domain.SkillPathDirUnreadable:
		return dirToneDanger
	default:
		return dirToneNeutral
	}
}

type skillDirLinkView struct {
	Place        string
	LinkedPathID string
	Exists       bool
	State        domain.SkillPathDirState
	Detail       string
}

func buildSkillDirLinkMap(inspection *domain.WorkspaceInspection) map[string]skillDirLinkView {
	result := map[string]skillDirLinkView{}
	if inspection == nil {
		return result
	}
	for _, path := range inspection.SkillPaths {
		place := ""
		linkedPathID := ""
		if path.DirLink != nil {
			place = path.DirLink.LinkTarget
			if path.DirLink.LinkedPathID != nil {
				linkedPathID = *path.DirLink.LinkedPathID
			}
		}
		result[path.Name] = skillDirLinkView{
			Place:        place,
			LinkedPathID: linkedPathID,
			Exists:       path.DirExists,
			State:        path.DirState,
			Detail:       path.DirStateDetail,
		}
	}
	return result
}

func skillPathDisplayTitle(source domain.SkillSourceConfigView) string {
	if source.Description != nil {
		if desc := strings.TrimSpace(*source.Description); desc != "" {
			return desc
		}
	}
	return source.Label
}

// skillSourceRowLabel 是来源表格里显示的名称/副标题：git 来源的后端 label
// 带「· 分支」后缀，分支已经在独立列展示，这里去掉以免重复。
func skillSourceRowLabel(source domain.SkillSourceConfigView) string {
	if source.Type == "git" && strings.TrimSpace(source.Repo) != "" {
		return source.Repo
	}
	return source.Label
}

// skillSourceRowTitle 在无描述时使用去掉分支后缀的 label。
func skillSourceRowTitle(source domain.SkillSourceConfigView) string {
	if source.Description != nil {
		if desc := strings.TrimSpace(*source.Description); desc != "" {
			return desc
		}
	}
	return skillSourceRowLabel(source)
}

func sourceRefLabel(source domain.SkillSourceConfigView) string {
	if source.Ref == nil || strings.TrimSpace(*source.Ref) == "" {
		return "main"
	}
	return strings.TrimSpace(*source.Ref)
}

func mcpSummary(mcp domain.McpConfigView) string {
	if mcp.Transport == domain.TransportStdio {
		parts := make([]string, 0, len(mcp.Args)+1)
		if mcp.Command != nil {
			parts = append(parts, strings.TrimSpace(*mcp.Command))
		}
		for _, arg := range mcp.Args {
			if trimmed := strings.TrimSpace(arg); trimmed != "" {
				parts = append(parts, trimmed)
			}
		}
		summary := strings.TrimSpace(strings.Join(parts, " "))
		if summary != "" {
			return summary
		}
		return "stdio"
	}
	if mcp.URL != nil && strings.TrimSpace(*mcp.URL) != "" {
		return strings.TrimSpace(*mcp.URL)
	}
	if mcp.Transport == domain.TransportSSE {
		return "sse"
	}
	return "http"
}

func mcpPathTooltip(path domain.McpPathView) string {
	title := path.ConfigPath
	if strings.TrimSpace(path.ConfigPrefix) != "" {
		title += "\n前缀：" + path.ConfigPrefix
	}
	if path.MCPFormatDescription != "" {
		title += "\n" + path.MCPFormatDescription
	}
	return title
}
