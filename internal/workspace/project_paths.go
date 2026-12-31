// project_paths.go：技能/MCP 路径创建弹窗的“项目根目录 + agent”快捷拼接。
// 项目布局只是 AgentSpec 的静态知识，这里只做路径拼装与预填值下发，不建立
// 项目注册表，也不恢复项目级寻址/分发（见决策记录 2026-12-02-project-path-composer.md）。
package workspace

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"reins/internal/agents"
	"reins/internal/support"
)

// GetProjectPathPresetsInner：给定项目根目录，按清单顺序下发所有带项目布局
// 的工具的预填值。FolderName 是绑定工具后固定的条目名（项目根目录文件夹名）。
func GetProjectPathPresetsInner(projectDir string) ([]ProjectPathPreset, error) {
	root, err := resolveProjectRoot(projectDir)
	if err != nil {
		return nil, err
	}
	projectName := projectGroupName(root)

	presets := make([]ProjectPathPreset, 0, len(agents.AgentSpecs))
	for i := range agents.AgentSpecs {
		spec := &agents.AgentSpecs[i]
		if spec.Project == nil {
			continue
		}

		skillDir := ""
		if strings.TrimSpace(spec.Project.SkillDir) != "" {
			skillDir = support.DisplayPath(support.JoinManifestRelative(root, spec.Project.SkillDir))
		}
		mcpConfigPath := ""
		if strings.TrimSpace(spec.Project.McpConfigPath) != "" {
			mcpConfigPath = support.DisplayPath(support.JoinManifestRelative(root, spec.Project.McpConfigPath))
		}
		if skillDir == "" && mcpConfigPath == "" {
			continue
		}

		presets = append(presets, ProjectPathPreset{
			AgentKey:        spec.Key,
			Label:           spec.Label,
			SuggestedName:   fmt.Sprintf("%s · %s", projectName, spec.Label),
			FolderName:      projectName,
			SkillDir:        skillDir,
			McpConfigPath:   mcpConfigPath,
			McpConfigPrefix: spec.Mcp.Prefix,
			McpConfigType:   string(spec.Mcp.ConfigType),
		})
	}
	return presets, nil
}

// resolveProjectRoot：项目根目录必须是绝对路径（选择器返回的形态）或
// `~/` 开头。相对路径会跟随进程 cwd，桌面应用里不可预测，直接拒绝。
func resolveProjectRoot(projectDir string) (string, error) {
	trimmed := strings.TrimSpace(projectDir)
	if trimmed == "" {
		return "", errors.New("项目根目录不能为空。")
	}
	if !filepath.IsAbs(trimmed) && !strings.HasPrefix(trimmed, "~/") {
		return "", errors.New("项目根目录需为绝对路径或以 ~/ 开头。")
	}
	return expandPath(trimmed, "")
}

// projectGroupName：建议条目名的项目分组前缀，取项目目录名；根目录等
// 取不到名字的形态回落固定文案，避免空名前缀。
func projectGroupName(root string) string {
	base := filepath.Base(filepath.Clean(root))
	if base == "." || base == string(filepath.Separator) || base == "" {
		return "项目"
	}
	return base
}
