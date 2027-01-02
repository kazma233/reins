package workspace

import (
	"fmt"
	"strings"

	"reins/internal/agents"
	"reins/internal/support"
)

// profileMcpCandidate：拥有 profile 维度的工具（当前只有 DSH）的一条
// profile 级 MCP 路径候选。MCP 路径表仍以每条路径为独立目标，不新增
// profile 配置字段；候选名携带 profile 名以示区分。
type profileMcpCandidate struct {
	Name       string
	ConfigPath string
}

// profileMcpPathName：DSH profile 路径条目的展示名，与 providers 目标名
// 保持同一 `产品名 · profile` 格式。
func profileMcpPathName(spec *agents.AgentSpec, profile string) string {
	return agents.TargetLabel(spec.Label, profile)
}

// profileMcpCandidates：按 agents 清单声明的 profile 布局发现实际存在的
// profile，生成各自 cordis patch 路径候选。目录枚举/隐藏与 node_modules
// 跳过口径由 support 统一持有；无可用 profile 目录时为空，Reins 不创建或
// 假设 profile；读取目录失败向上暴露。
func profileMcpCandidates(spec *agents.AgentSpec, env *support.Environment) ([]profileMcpCandidate, error) {
	layout := spec.Global.Profiles
	if layout == nil {
		return nil, nil
	}
	root, ok := spec.Global.Root.Resolve(env)
	if !ok || strings.TrimSpace(root) == "" {
		return nil, nil
	}
	profilesRoot := joinPath(root, layout.Dir)
	profiles, err := support.ListProfileDirectories(profilesRoot)
	if err != nil {
		return nil, fmt.Errorf("读取 %s profile 目录失败：%s：%w", spec.Label, support.DisplayPath(profilesRoot), err)
	}
	if len(profiles) == 0 {
		return nil, nil
	}
	candidates := make([]profileMcpCandidate, 0, len(profiles))
	for _, profile := range profiles {
		resolved := support.JoinManifestRelative(root, layout.Dir+"/"+profile+"/"+layout.PatchFile)
		candidates = append(candidates, profileMcpCandidate{
			Name:       profileMcpPathName(spec, profile),
			ConfigPath: resolved,
		})
	}
	return candidates, nil
}
