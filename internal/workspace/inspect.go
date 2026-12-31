// inspect.go：盘上现状巡检（对齐 inspect.rs）：解析 config 后逐技能路径查
// 落点存在性与链接归属，逐 MCP 查各 MCP 路径的条目在场状态。inspection 是
// 只读视图，不改任何文件。
package workspace

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sort"

	"reins/internal/agents"
	"reins/internal/support"
)

// mcpEntryCacheKey：MCP 条目读取的缓存键：同一份配置文件 + 同一 writer 语义
// 在一次 inspection 里只读一次。
type mcpEntryCacheKey struct {
	pathID     string
	configPath string
	prefix     string
	configType agents.McpConfigType
}

type mcpEntryCacheValue struct {
	entries map[string]any
	err     error
}

// inspectAppStateDocument：inspect_app_state_document 的平移。巡检覆盖解析
// 得了的条目；问题条目没有巡检（它已作为问题列在配置文档里）。
func inspectAppStateDocument(rawContent string, configPath string, env *support.Environment) (*WorkspaceInspection, error) {
	document, err := openConfigDocument(rawContent, configPath, env)
	if err != nil {
		return nil, err
	}
	config := document.Config()

	// 落点归属只查一次：技能路径巡检与「管理技能」弹窗的路径内容都从这张表取。
	links, err := config.skillDirLinks()
	if err != nil {
		return nil, err
	}
	// 目录是软链接的技能路径不参与分发（判定在寻址层），这里把「为什么不参与」
	// 一并说清楚：面板已按行标注，warnings 让启动与其它消费方也能看到。
	warnings := make([]string, 0)
	for i := range links {
		if links[i].link.IsAlias() {
			label := links[i].name
			if links[i].path != nil && links[i].path.Name != "" {
				label = links[i].path.Name
			}
			warnings = append(warnings, fmt.Sprintf(
				"%s 的目录是软链接，内容由链接另一端负责，不参与技能分发。",
				label))
		}
	}

	skillPaths := make([]SkillPathInspection, 0, len(config.SkillPaths))
	for _, name := range sortedKeys(config.SkillPaths) {
		path := config.SkillPaths[name]
		var link SkillDirLink
		if entry, linked := linkOf(links, name); linked {
			link = entry.link
		}
		state, detail := inspectSkillPathDir(path.Dir, link)
		inspection := SkillPathInspection{
			ID:             name,
			Name:           path.Name,
			DirExists:      pathExistsFollow(path.Dir),
			DirState:       state,
			DirStateDetail: detail,
			DirLink:        nil,
		}
		if link.IsLink {
			inspection.DirLink = link.View()
		}
		skillPaths = append(skillPaths, inspection)
	}

	entryCache := map[mcpEntryCacheKey]mcpEntryCacheValue{}
	mcps := make([]McpInspection, 0, len(config.Mcps))
	for _, mcp := range config.Mcps {
		inspection, err := inspectMCP(mcp, config, entryCache)
		if err != nil {
			return nil, err
		}
		mcps = append(mcps, *inspection)
	}

	mcpPaths := make([]McpPathInspection, 0, len(config.McpPaths))
	for _, name := range sortedKeys(config.McpPaths) {
		mcpPaths = append(mcpPaths, inspectMCPPathEntries(config.McpPaths[name], name, config, entryCache))
	}

	return &WorkspaceInspection{
		ConfigPath: support.DisplayPath(configPath),
		SkillPaths: skillPaths,
		Mcps:       mcps,
		McpPaths:   mcpPaths,
		Warnings:   warnings,
	}, nil
}

// inspectMCPPathEntries：一条 MCP 路径配置文件里实际存在的条目。登记的
// server 按 writer 认领键命中即受管（managed），其余条目只读展示为非受管
// （unmanaged）；缺失的登记 server 不列出。读取失败整条路径记 error。
func inspectMCPPathEntries(
	path *ResolvedMcpPath,
	name string,
	config *ResolvedManagerConfig,
	entryCache map[mcpEntryCacheKey]mcpEntryCacheValue,
) McpPathInspection {
	existing, err := readExistingMCPEntriesCached(entryCache, path, path.ConfigPath)
	if err != nil {
		return McpPathInspection{
			PathID:  name,
			State:   PathStateError,
			Detail:  fmt.Sprintf("读取目标配置失败：%v", err),
			Entries: []McpPathEntryInspection{},
		}
	}
	writer := mcpFormatWriterFor(path.MCPConfigType)
	managedByKey := map[string]string{}
	for _, mcp := range config.Mcps {
		key := writer.entryKeyFor(mcp.Name)
		if _, exists := managedByKey[key]; !exists {
			managedByKey[key] = mcp.Name
		}
	}
	keys := make([]string, 0, len(existing))
	for key := range existing {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	entries := make([]McpPathEntryInspection, 0, len(keys))
	for _, key := range keys {
		if serverName, managed := managedByKey[key]; managed {
			entries = append(entries, McpPathEntryInspection{
				Name:    serverName,
				Managed: true,
				Detail:  "目标配置里已经存在同名条目。",
			})
			continue
		}
		entries = append(entries, McpPathEntryInspection{
			Name:    key,
			Managed: false,
			Detail:  "该条目不在 Reins 登记里，非受管。",
			Prefill: mcpFormatWriterFor(path.MCPConfigType).prefillEntry(path.ConfigPath, existing[key]),
		})
	}
	return McpPathInspection{
		PathID:  name,
		State:   PathStatePresent,
		Detail:  "目标配置读取成功。",
		Entries: entries,
	}
}

// linkOf：按条目名取链接归属（skillDirLinks 一次遍历的查找封装）。
func linkOf(links []skillDirLinkEntry, name string) (*skillDirLinkEntry, bool) {
	for i := range links {
		if links[i].name == name {
			return &links[i], links[i].link.IsLink
		}
	}
	return nil, false
}

// inspectMCP：一个 MCP 在全部 MCP 路径上的在场状态。一次遍历全部路径，
// 条目名即寻址键。
func inspectMCP(mcp *ResolvedMcpConfig, config *ResolvedManagerConfig, entryCache map[mcpEntryCacheKey]mcpEntryCacheValue) (*McpInspection, error) {
	paths := make([]McpPathStateInspection, 0, len(config.McpPaths))
	for _, name := range sortedKeys(config.McpPaths) {
		inspection, err := inspectMCPPath(mcp, config.McpPaths[name], name, entryCache)
		if err != nil {
			return nil, err
		}
		paths = append(paths, *inspection)
	}
	return &McpInspection{Name: mcp.Name, Paths: paths}, nil
}

// inspectMCPPath：单条 MCP 路径的条目在场状态。落点状态只有「有没有找到同名
// 条目」两态：路径与 MCP 条目都没有启停开关，配置在盘上就是生效的。
func inspectMCPPath(
	mcp *ResolvedMcpConfig,
	path *ResolvedMcpPath,
	name string,
	entryCache map[mcpEntryCacheKey]mcpEntryCacheValue,
) (*McpPathStateInspection, error) {
	var state McpPathState
	var detail string

	existing, err := readExistingMCPEntriesCached(entryCache, path, path.ConfigPath)
	if err != nil {
		state = PathStateError
		detail = fmt.Sprintf("读取目标配置失败：%v", err)
	} else {
		// 条目 key 的归类由各 config type 的 writer 声明（dsh 为清洗后
		// 的 serverName，其余与 Reins 的 mcp name 一致）。
		lookupName := mcpFormatWriterFor(path.MCPConfigType).entryKeyFor(mcp.Name)
		if _, exists := existing[lookupName]; exists {
			state = PathStatePresent
			detail = "目标配置里已经存在同名条目。"
		} else {
			state = PathStateMissing
			detail = "目标配置里还没有同名条目。"
		}
	}

	return &McpPathStateInspection{
		PathID: name,
		State:  state,
		Detail: detail,
	}, nil
}

// readExistingMCPEntriesCached：同键重复读走缓存；错误同样缓存（一次
// inspection 里同一份坏文件只报一次读取成本）。
func readExistingMCPEntriesCached(
	entryCache map[mcpEntryCacheKey]mcpEntryCacheValue,
	path *ResolvedMcpPath,
	configPath string,
) (map[string]any, error) {
	key := mcpEntryCacheKey{
		pathID:     path.ID,
		configPath: configPath,
		prefix:     path.MCPConfigPrefix,
		configType: path.MCPConfigType,
	}
	if cached, ok := entryCache[key]; ok {
		return cached.entries, cached.err
	}
	entries, err := ReadExistingMCPEntries(path, configPath)
	entryCache[key] = mcpEntryCacheValue{entries: entries, err: err}
	return entries, err
}

// pathExistsFollow：存在性判断跟随符号链接（Rust Path::exists 的口径：断链
// 的落点报「不存在」，界面中性提示）。
func pathExistsFollow(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// inspectSkillPathDir：技能路径目录的状态机。存在性布尔无法区分「尚未创建」
// 「路径写错」「断链」「不是目录」「无权限」「目录不可读」，这里一次给出
// 状态与可读说明，界面只做颜色和 tooltip 映射。
func inspectSkillPathDir(path string, link SkillDirLink) (SkillPathDirState, string) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			if link.IsLink {
				return SkillPathDirBrokenLink, fmt.Sprintf(
					"目录是软链接，但链接目标不存在：%s。", support.DisplayPath(link.LinkTarget))
			}
			return SkillPathDirMissing, "目录尚未创建；应用时会自动创建。若路径写错，请编辑技能路径。"
		}
		if link.IsLink {
			return SkillPathDirInaccessible, fmt.Sprintf(
				"无法访问软链接目标（%s）：%v。", support.DisplayPath(link.LinkTarget), err)
		}
		return SkillPathDirInaccessible, fmt.Sprintf("无法访问目录：%v。", err)
	}

	if !info.IsDir() {
		if link.IsLink {
			return SkillPathDirNotDirectory, fmt.Sprintf(
				"软链接目标不是目录：%s。", support.DisplayPath(link.LinkTarget))
		}
		return SkillPathDirNotDirectory, "路径存在，但不是目录。"
	}

	if err := probeDirectoryReadable(path); err != nil {
		if link.IsLink {
			return SkillPathDirUnreadable, fmt.Sprintf(
				"软链接目标目录存在，但无法读取内容：%v。", err)
		}
		return SkillPathDirUnreadable, fmt.Sprintf("目录存在，但无法读取内容：%v。", err)
	}

	if link.IsLink {
		return SkillPathDirAlias, fmt.Sprintf(
			"目录是软链接，内容由 %s 负责。", support.DisplayPath(link.LinkTarget))
	}
	return SkillPathDirReady, "目录存在，可正常访问。"
}

// probeDirectoryReadable：只尝试打开并读一个目录项，不整目录扫描；权限不足
// 或 I/O 错误在这里暴露，空目录的 io.EOF 是正常结果。
func probeDirectoryReadable(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	if _, err := dir.Readdirnames(1); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}
