// mcp_sse.go：MCP 配置路径的 legacy SSE 兼容性知识。全局落点按 env 解析后
// 的精确路径匹配；项目级落点根目录未知，按清单相对路径做路径组件后缀匹配。
// 两者都从 AgentSpecs 一次构建，避免每条 MCP 路径重复扫描清单。
package workspace

import (
	"path/filepath"
	"strings"

	"reins/internal/agents"
	"reins/internal/support"
)

type sseUnsupportedIndex struct {
	exact           map[string]bool
	projectSuffixes []string
}

func buildSSEUnsupportedIndex(env *support.Environment) sseUnsupportedIndex {
	index := sseUnsupportedIndex{exact: make(map[string]bool)}
	for i := range agents.AgentSpecs {
		spec := &agents.AgentSpecs[i]
		if !spec.Mcp.SSEUnsupported {
			continue
		}
		if spec.Global.McpConfigPath != "" {
			if resolved, ok := spec.Global.Root.ResolvePath(env, spec.Global.McpConfigPath); ok {
				index.exact[strings.ToLower(support.DisplayPath(resolved))] = true
			}
		}
		if spec.Project != nil && spec.Project.McpConfigPath != "" {
			if normalized := normalizePathForMatch(spec.Project.McpConfigPath); normalized != "" {
				index.projectSuffixes = append(index.projectSuffixes, normalized)
			}
		}
	}
	return index
}

func (index sseUnsupportedIndex) matches(configPath string) bool {
	display := support.DisplayPath(configPath)
	if index.exact[strings.ToLower(display)] {
		return true
	}
	normalized := normalizePathForMatch(display)
	for _, suffix := range index.projectSuffixes {
		if normalized == suffix || strings.HasSuffix(normalized, "/"+suffix) {
			return true
		}
	}
	return false
}

func normalizePathForMatch(path string) string {
	return strings.ToLower(filepath.ToSlash(support.DisplayPath(path)))
}
