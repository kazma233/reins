// paths_crud.go：技能路径/MCP 路径的 config.yaml CRUD（含删除清理预演）、
// 内置 per-agent 路径 defaults 与创建预设（从 agents 清单派生）。
package workspace

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"reins/internal/agents"
	"reins/internal/support"
)

// ErrPathAlreadyExists：路径重复错误哨兵（UI 据此走警告通知）；对外文案由
// PathAlreadyExistsError 原样保留。
var ErrPathAlreadyExists = errors.New("路径已存在")

// PathAlreadyExistsError 携带面向用户的重复文案，并可被 errors.Is 识别。
type PathAlreadyExistsError struct {
	Message string
}

func (e PathAlreadyExistsError) Error() string { return e.Message }

func (e PathAlreadyExistsError) Unwrap() error { return ErrPathAlreadyExists }

func pathExistsError(format string, args ...any) error {
	return PathAlreadyExistsError{Message: fmt.Sprintf(format, args...)}
}

// ---------------------------------------------------------------------------
// 技能路径 CRUD
// ---------------------------------------------------------------------------

func CreateSkillPathInner(store *WorkspaceConfigStore, input RawSkillPathInput) (*WorkspacePathMutationResult, error) {
	var result *WorkspacePathMutationResult
	err := store.Locked(func(lock *ConfigLock) error {
		document, err := lock.Document()
		if err != nil {
			return err
		}
		rawConfig := document.Raw()
		dir, agent, err := normalizeRawSkillPathInput(input)
		if err != nil {
			return err
		}
		name, err := resolveSkillPathName(input.Name, dir, agent)
		if err != nil {
			return err
		}
		config := document.Config()
		if err := ensureSkillPathUnique(config, lock.ConfigPath(), "", name, dir, agent); err != nil {
			return err
		}
		// 存储键被占用时附加工具后缀（未绑定条目附加「未绑定」）；展示名不变。
		key := uniquePathStorageKey(name, agent, func(candidate string) bool {
			_, exists := rawConfig.SkillPaths[candidate]
			return exists
		})
		entry := &RawSkillPathConfig{Dir: dir, Agent: agent}
		if agent == "" && key != name {
			entry.Name = name
		}
		rawConfig.SkillPaths[key] = entry

		if err := document.Commit(); err != nil {
			return err
		}
		return mutationResult(lock, key, &result)
	})
	return result, err
}

func UpdateSkillPathInner(store *WorkspaceConfigStore, currentName string, input RawSkillPathInput) (*WorkspacePathMutationResult, error) {
	current, err := normalizePathName(currentName)
	if err != nil {
		return nil, err
	}

	var result *WorkspacePathMutationResult
	err = store.Locked(func(lock *ConfigLock) error {
		document, err := lock.Document()
		if err != nil {
			return err
		}
		rawConfig := document.Raw()
		stored, exists := rawConfig.SkillPaths[current]
		if !exists {
			return pathUnavailable(current)
		}
		// 绑定工具的路径整条不可修改（名称取自项目目录，删除后重建）。
		if normalizePathAgent(stored.Agent) != "" {
			return errors.New("已绑定工具的技能路径不可修改，请删除后重新创建。")
		}
		dir, _, err := normalizeRawSkillPathInput(input)
		if err != nil {
			return err
		}
		name, err := normalizePathName(input.Name)
		if err != nil {
			return err
		}
		config := document.Config()
		if err := ensureSkillPathUnique(config, lock.ConfigPath(), current, name, dir, ""); err != nil {
			return err
		}
		// 展示名未变时保留原存储键（未绑定条目可能因同名冲突带后缀）；
		// 改名时按当前 raw 键占用情况重新分配，避免撞上同名绑定条目的裸键。
		storedName := current
		if existing := config.SkillPaths[current]; existing != nil {
			storedName = existing.Name
		}
		key := current
		if name != storedName {
			key = uniquePathStorageKey(name, "", func(candidate string) bool {
				_, exists := rawConfig.SkillPaths[candidate]
				return exists && candidate != current
			})
		}
		entry := &RawSkillPathConfig{Dir: dir}
		if key != name {
			entry.Name = name
		}
		delete(rawConfig.SkillPaths, current)
		rawConfig.SkillPaths[key] = entry

		if err := document.Commit(); err != nil {
			return err
		}
		return mutationResult(lock, key, &result)
	})
	return result, err
}

// DeleteSkillPathInner：删除技能路径登记。只删登记，不动盘上内容：受管
// 链接与外部技能目录原样保留（决策记录
// 2026-12-11-skill-path-delete-keeps-content.md）。是否成立、删哪条只看
// 登记，不先解析：问题条目自己也删得掉。
func DeleteSkillPathInner(store *WorkspaceConfigStore, name string) (*WorkspacePathMutationResult, error) {
	var result *WorkspacePathMutationResult
	err := store.Locked(func(lock *ConfigLock) error {
		document, err := lock.Document()
		if err != nil {
			return err
		}
		if _, exists := document.Raw().SkillPaths[name]; !exists {
			return pathUnavailable(name)
		}
		delete(document.Raw().SkillPaths, name)

		if err := document.Commit(); err != nil {
			return err
		}
		return mutationResult(lock, name, &result)
	})
	return result, err
}

// ---------------------------------------------------------------------------
// MCP 路径 CRUD
// ---------------------------------------------------------------------------

func CreateMcpPathInner(store *WorkspaceConfigStore, input RawMcpPathInput) (*WorkspacePathMutationResult, error) {
	var result *WorkspacePathMutationResult
	err := store.Locked(func(lock *ConfigLock) error {
		document, err := lock.Document()
		if err != nil {
			return err
		}
		rawConfig := document.Raw()
		path, err := normalizeRawMcpPathInput(input, nil, lock.Env())
		if err != nil {
			return err
		}
		name, err := resolveMcpPathName(input.Name, path, path.Agent)
		if err != nil {
			return err
		}
		config := document.Config()
		if err := ensureMcpPathUnique(config, lock.ConfigPath(), "", name, path); err != nil {
			return err
		}
		key := uniquePathStorageKey(name, path.Agent, func(candidate string) bool {
			_, exists := rawConfig.McpPaths[candidate]
			return exists
		})
		if path.Agent == "" && key != name {
			path.Name = name
		}
		rawConfig.McpPaths[key] = path

		if err := document.Commit(); err != nil {
			return err
		}
		return mutationResult(lock, key, &result)
	})
	return result, err
}

func UpdateMcpPathInner(store *WorkspaceConfigStore, currentName string, input RawMcpPathInput) (*WorkspacePathMutationResult, error) {
	current, err := normalizePathName(currentName)
	if err != nil {
		return nil, err
	}

	var result *WorkspacePathMutationResult
	err = store.Locked(func(lock *ConfigLock) error {
		document, err := lock.Document()
		if err != nil {
			return err
		}
		rawConfig := document.Raw()
		stored, exists := rawConfig.McpPaths[current]
		if !exists {
			return mcpPathUnavailable(current)
		}
		// 绑定工具的 MCP 路径整条不可修改。
		if normalizePathAgent(stored.Agent) != "" {
			return errors.New("已绑定工具的 MCP 路径不可修改，请删除后重新创建。")
		}
		// config_type 是创建时选定的格式知识，更新保留存量值（客户端不传）。
		path, err := normalizeRawMcpPathInput(input, stored.ConfigType, lock.Env())
		if err != nil {
			return err
		}
		path.Agent = ""
		name, err := normalizePathName(input.Name)
		if err != nil {
			return err
		}
		config := document.Config()
		if err := ensureMcpPathUnique(config, lock.ConfigPath(), current, name, path); err != nil {
			return err
		}
		// 展示名未变时保留原存储键；改名时按 raw 键占用情况重新分配。
		storedName := current
		if existing := config.McpPaths[current]; existing != nil {
			storedName = existing.Name
		}
		key := current
		if name != storedName {
			key = uniquePathStorageKey(name, "", func(candidate string) bool {
				_, exists := rawConfig.McpPaths[candidate]
				return exists && candidate != current
			})
		}
		path.Name = ""
		if key != name {
			path.Name = name
		}
		delete(rawConfig.McpPaths, current)
		rawConfig.McpPaths[key] = path

		if err := document.Commit(); err != nil {
			return err
		}
		return mutationResult(lock, key, &result)
	})
	return result, err
}

// DeleteMcpPathInner：删除 MCP 路径登记。只删登记，不主动删除任何工具配置
// 文件里的 MCP 条目；解析不了的条目也可删。
func DeleteMcpPathInner(store *WorkspaceConfigStore, name string) (*WorkspacePathMutationResult, error) {
	var result *WorkspacePathMutationResult
	err := store.Locked(func(lock *ConfigLock) error {
		document, err := lock.Document()
		if err != nil {
			return err
		}
		if _, exists := document.Raw().McpPaths[name]; !exists {
			return mcpPathUnavailable(name)
		}
		delete(document.Raw().McpPaths, name)

		if err := document.Commit(); err != nil {
			return err
		}
		return mutationResult(lock, name, &result)
	})
	return result, err
}

// ---------------------------------------------------------------------------
// 入参归一与成对校验
// ---------------------------------------------------------------------------

// normalizeRawSkillPathInput：技能路径入参的归一：目录 trim 非空、工具规范键
// trim；条目名由调用方按绑定状态处理（未绑定用输入名，绑定从目录推导）。
func normalizeRawSkillPathInput(input RawSkillPathInput) (dir, agent string, err error) {
	dir = strings.TrimSpace(input.Dir)
	if dir == "" {
		return "", "", errors.New("技能路径的目录不能为空。")
	}
	return dir, normalizePathAgent(input.Agent), nil
}

// normalizePathAgent：工具规范键 trim 后为空表示未绑定。
func normalizePathAgent(value string) string {
	return strings.TrimSpace(value)
}

var errEmptyPathFolderName = errors.New("路径目录名不能为空。")

// splitPathSegments：把路径按 / 与 \\ 切成非空段（用于项目布局后缀匹配）。
func splitPathSegments(path string) []string {
	normalized := strings.ReplaceAll(strings.TrimSpace(path), "\\", "/")
	parts := strings.Split(normalized, "/")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

// projectFolderName：绑定工具的路径名称 = 项目根目录的文件夹名：路径去掉
// 该工具项目布局后缀（逐段大小写不敏感）后的最后一段。后缀不匹配或没有
// 上级目录时返回空串，由调用方报错（errEmptyPathFolderName）。
func projectFolderName(path string, layout string) string {
	pathSegments := splitPathSegments(path)
	layoutSegments := splitPathSegments(layout)
	if len(layoutSegments) == 0 || len(pathSegments) <= len(layoutSegments) {
		return ""
	}
	offset := len(pathSegments) - len(layoutSegments)
	for i := range layoutSegments {
		if !strings.EqualFold(pathSegments[offset+i], layoutSegments[i]) {
			return ""
		}
	}
	return pathSegments[offset-1]
}

// skillPathFolderName：绑定工具的技能路径名（项目根目录文件夹名）。
func skillPathFolderName(dir, agent string) string {
	spec := agents.SpecByKey(agent)
	if spec == nil || spec.Project == nil || spec.Project.SkillDir == "" {
		return ""
	}
	return projectFolderName(dir, spec.Project.SkillDir)
}

// mcpPathFolderName：绑定工具的 MCP 路径名（项目根目录文件夹名）。
func mcpPathFolderName(configPath, agent string) string {
	spec := agents.SpecByKey(agent)
	if spec == nil || spec.Project == nil || spec.Project.McpConfigPath == "" {
		return ""
	}
	return projectFolderName(configPath, spec.Project.McpConfigPath)
}

// resolveSkillPathName：绑定工具的条目名由项目根目录文件夹名决定；未绑定时
// 用用户填写的名字。
func resolveSkillPathName(inputName, dir, agent string) (string, error) {
	if agent == "" {
		return normalizePathName(inputName)
	}
	name := skillPathFolderName(dir, agent)
	if name == "" {
		return "", errEmptyPathFolderName
	}
	return name, nil
}

// uniquePathStorageKey：条目存储键。键未被占用时就是名字；被占用时绑定
// 工具附加「 · 工具」、未绑定附加「 · 未绑定」，再冲突追加序号。保证新建
// 永不覆盖既有条目（含同名不同工具或问题条目）。
func uniquePathStorageKey(name, agent string, taken func(string) bool) string {
	if !taken(name) {
		return name
	}
	suffix := agent
	if suffix == "" {
		suffix = "未绑定"
	}
	base := name + " · " + suffix
	if !taken(base) {
		return base
	}
	for index := 2; ; index++ {
		candidate := base + " " + strconv.Itoa(index)
		if !taken(candidate) {
			return candidate
		}
	}
}

// ensureSkillPathUnique：重复判定 = 同 (名称, 工具) 已存在，或同一工具内
// 目录路径已被占用；不同工具允许同名同目录。
func ensureSkillPathUnique(
	config *ResolvedManagerConfig,
	configPath string,
	skipID string,
	name string,
	dir string,
	agent string,
) error {
	expanded, err := expandPath(dir, filepath.Dir(configPath))
	if err != nil {
		return err
	}
	dirKey := normalizeOwnDir(expanded)
	for _, id := range sortedKeys(config.SkillPaths) {
		if id == skipID {
			continue
		}
		path := config.SkillPaths[id]
		if path.Name == name && path.Agent == agent {
			return pathExistsError("技能路径已存在：%s", name)
		}
		// 同一目录允许被不同工具各登记一条；同一工具内目录唯一。
		if path.Agent == agent && normalizeOwnDir(path.Dir) == dirKey {
			return pathExistsError("技能路径目录已存在：%s", support.DisplayPath(expanded))
		}
	}
	return nil
}

// ensureMcpPathUnique：MCP 路径重复判定与技能路径同规则：(名称, 工具) 唯一
// 且配置文件路径唯一。
func ensureMcpPathUnique(
	config *ResolvedManagerConfig,
	configPath string,
	skipID string,
	name string,
	path *RawMcpPathConfig,
) error {
	expanded, err := expandPath(strings.TrimSpace(configPathOrEmpty(path)), filepath.Dir(configPath))
	if err != nil {
		return err
	}
	pathKey := support.PathKey(expanded)
	agent := normalizePathAgent(path.Agent)
	for _, id := range sortedKeys(config.McpPaths) {
		if id == skipID {
			continue
		}
		existing := config.McpPaths[id]
		if existing.Name == name && existing.Agent == agent {
			return pathExistsError("MCP 路径已存在：%s", name)
		}
		// 同一配置文件允许被不同工具各登记一条；同一工具内路径唯一。
		if existing.Agent == agent && support.PathKey(existing.ConfigPath) == pathKey {
			return pathExistsError("MCP 路径配置文件已存在：%s", support.DisplayPath(expanded))
		}
	}
	return nil
}

// boundPathDisplayName：绑定工具的条目展示名为项目目录文件夹名；未绑定条目
// 优先用落盘的展示名（存储键带后缀时），否则展示名即存储键。
func boundPathDisplayName(id, storedName, agent, folderName string) string {
	if normalizePathAgent(agent) == "" {
		if storedName != "" {
			return storedName
		}
		return id
	}
	if folderName != "" {
		return folderName
	}
	return id
}

// skillPathDisplayName：技能路径展示名。
func skillPathDisplayName(id, storedName, dir, agent string) string {
	return boundPathDisplayName(id, storedName, agent, skillPathFolderName(dir, agent))
}

// mcpPathDisplayName：MCP 路径展示名。
func mcpPathDisplayName(id, storedName, configPath, agent string) string {
	return boundPathDisplayName(id, storedName, agent, mcpPathFolderName(configPath, agent))
}

// resolveMcpPathName：MCP 路径侧与技能路径同规则：绑定工具时名称取项目
// 根目录文件夹名。
func resolveMcpPathName(inputName string, path *RawMcpPathConfig, agent string) (string, error) {
	if normalizePathAgent(agent) == "" || path == nil || path.ConfigPath == nil {
		return normalizePathName(inputName)
	}
	name := mcpPathFolderName(*path.ConfigPath, agent)
	if name == "" {
		return "", errEmptyPathFolderName
	}
	return name, nil
}

// configPathOrEmpty：归一后的 MCP 路径配置文件（恒非 nil）。
func configPathOrEmpty(path *RawMcpPathConfig) string {
	if path == nil || path.ConfigPath == nil {
		return ""
	}
	return *path.ConfigPath
}

// normalizeRawMcpPathInput：MCP 路径入参的归一与成对校验。
//
// persistedConfigType：落盘的 config_type：create 传 nil（客户端必传、
// 入参层校验），update 传存量原值——config_type 是创建时选定的格式知识，
// 更新保留。configPrefix 缺省时按条目名回落内置 defaults（与解析侧同
// 口径，迁移条目与预设同名时成立）。
func normalizeRawMcpPathInput(
	input RawMcpPathInput,
	persistedConfigType *agents.McpConfigType,
	env *support.Environment,
) (*RawMcpPathConfig, error) {
	agent := normalizePathAgent(input.Agent)
	name := strings.TrimSpace(input.Name)
	if agent == "" {
		var err error
		name, err = normalizePathName(input.Name)
		if err != nil {
			return nil, err
		}
	}
	configPath := strings.TrimSpace(input.ConfigPath)
	if configPath == "" {
		return nil, fmt.Errorf("MCP 路径 %s 的 config_path 不能为空。", name)
	}

	// 有效 config_type：存量值优先，其次按名字回落内置 defaults，最后回落
	// common（自定义名字的缺省格式）。
	configType := agents.McpConfigCommon
	switch {
	case persistedConfigType != nil:
		configType = *persistedConfigType
	case input.ConfigType != "":
		parsed, err := parseMcpConfigType(strings.TrimSpace(input.ConfigType))
		if err != nil {
			return nil, err
		}
		configType = parsed
	}

	prefix := strings.TrimSpace(input.ConfigPrefix)
	if prefix == "" {
		defaults, err := builtinMcpPathDefaultsMap(env)
		if err != nil {
			return nil, err
		}
		if item, ok := defaults[name]; ok {
			prefix = item.ConfigPrefix
		}
	}

	// MCP 配置文件和 configPrefix 必须成对出现：只有前缀没有路径无处可写
	// （路径已必填），只有路径没有前缀无法定位写入节点。dsh/hermes 按
	// 文件结构定位条目（writer 声明 prefix 不必填），允许空 prefix。
	if prefix == "" && mcpFormatWriterFor(configType).prefixRequired() {
		return nil, fmt.Errorf("MCP 路径 %s 的 config_prefix 不能为空。", name)
	}

	var configTypeCopy *agents.McpConfigType
	if persistedConfigType != nil {
		copied := *persistedConfigType
		configTypeCopy = &copied
	} else {
		copied := configType
		configTypeCopy = &copied
	}
	var prefixCopy *string
	if prefix != "" {
		copied := prefix
		prefixCopy = &copied
	}
	pathCopy := configPath

	return &RawMcpPathConfig{
		ConfigPath:   &pathCopy,
		ConfigPrefix: prefixCopy,
		ConfigType:   configTypeCopy,
		Agent:        agent,
	}, nil
}

// normalizePathName：条目名 trim 后非空（用户可见命名，不做字符集限制；
// YAML 键的转义由序列化器负责）。
func normalizePathName(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", errors.New("路径条目名不能为空。")
	}
	return trimmed, nil
}

func mcpPathUnavailable(name string) error {
	return fmt.Errorf("MCP 路径不存在：%s", name)
}

// mutationResult：CRUD 成功回执的统一组装（updatedPaths = config.yaml）。
func mutationResult(lock *ConfigLock, name string, result **WorkspacePathMutationResult) error {
	path := support.DisplayPath(lock.ConfigPath())
	*result = &WorkspacePathMutationResult{
		PathID:       name,
		UpdatedPaths: []string{path},
	}
	return nil
}

// ---------------------------------------------------------------------------
// Defaults 与预设（从 agents 清单派生）
// ---------------------------------------------------------------------------

// SkillPathDefaults：一个内置工具的技能路径 defaults。
type SkillPathDefaults struct {
	Name string
	Dir  string
}

// McpPathDefaults：一个内置工具的 MCP 路径 defaults。
type McpPathDefaults struct {
	Name         string
	ConfigPath   string
	ConfigPrefix string
	ConfigType   agents.McpConfigType
}

// GetSkillPathPresetsInner：技能路径创建弹窗一次下发的内置工具预设（与
// defaults 同源、按 AgentSpecs 清单顺序）。条目名预填产品名（用户可改）；
// 根目录解析失败（无 HOME）的预设不下发——空目录预设只会制造必填校验噪音。
func GetSkillPathPresetsInner(env *support.Environment) []SkillPathPreset {
	defaults := builtinSkillPathDefaultsMap(env)
	presets := make([]SkillPathPreset, 0, len(agents.AgentSpecs))
	for i := range agents.AgentSpecs {
		spec := &agents.AgentSpecs[i]
		item, ok := defaults[spec.Key]
		if !ok || item.Dir == "" {
			continue
		}
		presets = append(presets, SkillPathPreset{
			AgentKey: spec.Key,
			Name:     spec.Label,
			Dir:      support.DisplayPath(item.Dir),
		})
	}
	return presets
}

// GetMcpPathPresetsInner：MCP 路径创建弹窗一次下发的内置工具预设；解析
// 失败的预设同样不下发；profile 目录读取失败向上暴露。
func GetMcpPathPresetsInner(env *support.Environment) ([]McpPathPreset, error) {
	defaults, err := builtinMcpPathDefaultsMap(env)
	if err != nil {
		return nil, err
	}
	presets := make([]McpPathPreset, 0, len(agents.AgentSpecs))
	for i := range agents.AgentSpecs {
		spec := &agents.AgentSpecs[i]
		if spec.Global.Profiles != nil {
			// profile 维度工具（dsh）每个发现的 profile 一条独立预设。
			candidates, err := profileMcpCandidates(spec, env)
			if err != nil {
				return nil, err
			}
			for _, candidate := range candidates {
				if candidate.ConfigPath == "" {
					continue
				}
				presets = append(presets, McpPathPreset{
					AgentKey:          spec.Key,
					Name:              candidate.Name,
					ConfigPath:        support.DisplayPath(candidate.ConfigPath),
					ConfigPrefix:      spec.Mcp.Prefix,
					ConfigType:        string(spec.Mcp.ConfigType),
					FormatDescription: mcpFormatWriterFor(spec.Mcp.ConfigType).description(),
				})
			}
			continue
		}
		item, ok := defaults[spec.Key]
		if !ok || item.ConfigPath == "" {
			continue
		}
		presets = append(presets, McpPathPreset{
			AgentKey:          spec.Key,
			Name:              spec.Label,
			ConfigPath:        support.DisplayPath(item.ConfigPath),
			ConfigPrefix:      item.ConfigPrefix,
			ConfigType:        string(item.ConfigType),
			FormatDescription: mcpFormatWriterFor(item.ConfigType).description(),
		})
	}
	return presets, nil
}

// GetMcpFormatInfosInner：全部 MCP 配置格式的说明与写入形态示例，按清单
// 首次出现顺序去重下发。示例与真实写入走同一条构造路径
// （writer.shapeExamples），前缀取该格式在清单里首个工具的约定值。
func GetMcpFormatInfosInner() []McpFormatInfo {
	seen := map[agents.McpConfigType]bool{}
	infos := make([]McpFormatInfo, 0, len(agents.AgentSpecs))
	for i := range agents.AgentSpecs {
		spec := &agents.AgentSpecs[i]
		if seen[spec.Mcp.ConfigType] {
			continue
		}
		seen[spec.Mcp.ConfigType] = true
		writer := mcpFormatWriterFor(spec.Mcp.ConfigType)
		examples := make([]McpFormatExample, 0)
		if shaped, err := writer.shapeExamples(spec.Mcp.Prefix, "my-server"); err == nil {
			for _, example := range shaped {
				examples = append(examples, McpFormatExample{Label: example.label, Body: example.body})
			}
		}
		infos = append(infos, McpFormatInfo{
			ConfigType:     string(spec.Mcp.ConfigType),
			Description:    writer.description(),
			FormatExamples: examples,
			PrefixRequired: writer.prefixRequired(),
		})
	}
	return infos
}

// builtinSkillPathDefaults：技能路径 defaults 从 agents 清单派生：目录 =
// 环境解析出的 GlobalRoot + spec 的相对布局；根目录解析失败（无 HOME）时
// dir 落空串（解析回落与预设过滤共用同一张表），与逐条手写时代的口径一致。
func builtinSkillPathDefaults(env *support.Environment) []SkillPathDefaults {
	defaults := make([]SkillPathDefaults, 0, len(agents.AgentSpecs))
	for i := range agents.AgentSpecs {
		spec := &agents.AgentSpecs[i]
		item := SkillPathDefaults{Name: spec.Key, Dir: ""}
		if resolved, ok := spec.Global.Root.ResolvePath(env, spec.Global.SkillDir); ok {
			item.Dir = resolved
		}
		defaults = append(defaults, item)
	}
	return defaults
}

func builtinSkillPathDefaultsMap(env *support.Environment) map[string]SkillPathDefaults {
	items := builtinSkillPathDefaults(env)
	byName := make(map[string]SkillPathDefaults, len(items))
	for _, item := range items {
		byName[item.Name] = item
	}
	return byName
}

// builtinMcpPathDefaults：MCP 路径 defaults 从 agents 清单派生；无 MCP 配置
// 入口的工具不进表。解析失败（无 HOME）的条目 ConfigPath 落空串——解析回落
// 的前缀/类型豁免（dsh 空前缀合法）仍需要这张表，预设层再按空值过滤。
// profile 目录读取失败向上暴露。
func builtinMcpPathDefaults(env *support.Environment) ([]McpPathDefaults, error) {
	defaults := make([]McpPathDefaults, 0, len(agents.AgentSpecs))
	for i := range agents.AgentSpecs {
		spec := &agents.AgentSpecs[i]
		if spec.Global.McpConfigPath != "" {
			item := McpPathDefaults{
				Name:         spec.Key,
				ConfigPath:   "",
				ConfigPrefix: spec.Mcp.Prefix,
				ConfigType:   spec.Mcp.ConfigType,
			}
			if resolved, ok := spec.Global.Root.ResolvePath(env, spec.Global.McpConfigPath); ok {
				item.ConfigPath = resolved
			}
			defaults = append(defaults, item)
		}
		// 旧全局键（如 dsh）继续保留作已有配置的解析兜底；profile 条目另按
		// 各自展示名回落 profile patch 路径与格式，与新预设/检测命名同源。
		candidates, err := profileMcpCandidates(spec, env)
		if err != nil {
			return nil, err
		}
		for _, candidate := range candidates {
			defaults = append(defaults, McpPathDefaults{
				Name:         candidate.Name,
				ConfigPath:   candidate.ConfigPath,
				ConfigPrefix: spec.Mcp.Prefix,
				ConfigType:   spec.Mcp.ConfigType,
			})
		}
	}
	return defaults, nil
}

func builtinMcpPathDefaultsMap(env *support.Environment) (map[string]McpPathDefaults, error) {
	items, err := builtinMcpPathDefaults(env)
	if err != nil {
		return nil, err
	}
	byName := make(map[string]McpPathDefaults, len(items))
	for _, item := range items {
		byName[item.Name] = item
	}
	return byName, nil
}
