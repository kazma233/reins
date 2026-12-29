// detected_paths.go：同步磁盘上真实存在的全局技能目录 / 全局 MCP 配置文件。
// 仅按钮触发；按 agents 清单顺序检测，找不到/类型不符/同名或同路径已登记
// 的跳过；已有条目保留不覆盖，单次扫描一次性提交，空新增不写盘。
package workspace

import (
	"os"
	"strings"

	"reins/internal/agents"
	"reins/internal/support"
)

func detectedPathKey(path string) string {
	return support.PathKey(support.DisplayPath(path))
}

func existingNameKeys(names map[string]bool) map[string]bool {
	normalized := make(map[string]bool, len(names))
	for name := range names {
		normalized[strings.ToLower(strings.TrimSpace(name))] = true
	}
	return normalized
}

func specNameOccupied(existing map[string]bool, spec *agents.AgentSpec) bool {
	return existing[strings.ToLower(strings.TrimSpace(spec.Label))] ||
		existing[strings.ToLower(strings.TrimSpace(spec.Key))]
}

// SyncDetectedSkillPathsInner：按 AgentSpecs 顺序检测磁盘上真实存在的全局
// 技能目录，将未登记的工具按产品名补齐进 config.yaml。
func SyncDetectedSkillPathsInner(store *WorkspaceConfigStore) (*DetectedPathSyncResult, error) {
	var result *DetectedPathSyncResult
	err := store.Locked(func(lock *ConfigLock) error {
		document, err := lock.Document()
		if err != nil {
			return err
		}
		raw := document.Raw()
		if raw.SkillPaths == nil {
			raw.SkillPaths = map[string]*RawSkillPathConfig{}
		}
		config := document.Config()
		env := lock.Env()

		existingNames := map[string]bool{}
		for name := range raw.SkillPaths {
			existingNames[name] = true
		}
		existingNames = existingNameKeys(existingNames)
		existingPaths := map[string]bool{}
		for _, path := range config.SkillPaths {
			existingPaths[detectedPathKey(path.Dir)] = true
		}

		added := make([]string, 0)
		for i := range agents.AgentSpecs {
			spec := &agents.AgentSpecs[i]
			resolved, ok := spec.Global.Root.ResolvePath(env, spec.Global.SkillDir)
			if !ok || strings.TrimSpace(resolved) == "" {
				continue
			}
			info, err := os.Stat(resolved)
			if err != nil || !info.IsDir() {
				continue
			}
			if specNameOccupied(existingNames, spec) {
				continue
			}
			pathKey := detectedPathKey(resolved)
			if existingPaths[pathKey] {
				continue
			}
			raw.SkillPaths[spec.Label] = &RawSkillPathConfig{Dir: support.DisplayPath(resolved)}
			existingNames[strings.ToLower(strings.TrimSpace(spec.Label))] = true
			existingPaths[pathKey] = true
			added = append(added, spec.Label)
		}
		if len(added) == 0 {
			result = &DetectedPathSyncResult{Added: []string{}, UpdatedPaths: []string{}}
			return nil
		}
		if err := document.Commit(); err != nil {
			return err
		}
		result = &DetectedPathSyncResult{
			Added:        added,
			UpdatedPaths: []string{support.DisplayPath(lock.ConfigPath())},
		}
		return nil
	})
	return result, err
}

// SyncDetectedMcpPathsInner：按 AgentSpecs 顺序检测磁盘上真实存在的全局
// MCP 配置文件，将未登记的工具按产品名补齐进 config.yaml；格式与前缀取清单。
func SyncDetectedMcpPathsInner(store *WorkspaceConfigStore) (*DetectedPathSyncResult, error) {
	var result *DetectedPathSyncResult
	err := store.Locked(func(lock *ConfigLock) error {
		document, err := lock.Document()
		if err != nil {
			return err
		}
		raw := document.Raw()
		if raw.McpPaths == nil {
			raw.McpPaths = map[string]*RawMcpPathConfig{}
		}
		config := document.Config()
		env := lock.Env()

		existingNames := map[string]bool{}
		for name := range raw.McpPaths {
			existingNames[name] = true
		}
		existingNames = existingNameKeys(existingNames)
		existingPaths := map[string]bool{}
		for _, path := range config.McpPaths {
			existingPaths[detectedPathKey(path.ConfigPath)] = true
		}

		added := make([]string, 0)
		addCandidate := func(name string, resolved string, spec *agents.AgentSpec) bool {
			if strings.TrimSpace(resolved) == "" {
				return false
			}
			info, err := os.Stat(resolved)
			if err != nil || info.IsDir() {
				return false
			}
			nameKey := strings.ToLower(strings.TrimSpace(name))
			if existingNames[nameKey] {
				return false
			}
			pathKey := detectedPathKey(resolved)
			if existingPaths[pathKey] {
				return false
			}
			configPath := support.DisplayPath(resolved)
			configType := spec.Mcp.ConfigType
			entry := &RawMcpPathConfig{
				ConfigPath: &configPath,
				ConfigType: &configType,
			}
			if prefix := spec.Mcp.Prefix; prefix != "" {
				copied := prefix
				entry.ConfigPrefix = &copied
			}
			raw.McpPaths[name] = entry
			existingNames[nameKey] = true
			existingPaths[pathKey] = true
			added = append(added, name)
			return true
		}
		for i := range agents.AgentSpecs {
			spec := &agents.AgentSpecs[i]
			if spec.Global.Profiles != nil {
				// profile 维度工具（dsh）只检测各 profile 的 patch 文件，不
				// 检测全局 cordis.patch.yml；旧全局登记原样保留、不阻止新增。
				candidates, err := profileMcpCandidates(spec, env)
				if err != nil {
					return err
				}
				for _, candidate := range candidates {
					addCandidate(candidate.Name, candidate.ConfigPath, spec)
				}
				continue
			}
			if spec.Global.McpConfigPath == "" {
				continue
			}
			resolved, ok := spec.Global.Root.ResolvePath(env, spec.Global.McpConfigPath)
			if !ok {
				continue
			}
			if specNameOccupied(existingNames, spec) {
				continue
			}
			addCandidate(spec.Label, resolved, spec)
		}
		if len(added) == 0 {
			result = &DetectedPathSyncResult{Added: []string{}, UpdatedPaths: []string{}}
			return nil
		}
		if err := document.Commit(); err != nil {
			return err
		}
		result = &DetectedPathSyncResult{
			Added:        added,
			UpdatedPaths: []string{support.DisplayPath(lock.ConfigPath())},
		}
		return nil
	})
	return result, err
}
