// service.go：workspace 域的进程内入口（命令面覆盖技能路径/MCP 路径/MCP 注册
// 等散装模型）。职责：诊断日志、来源拉取串行化、散参 → 域内 Input 的
// 组装；核心行为全部在 *Inner 与共享的 BuildSync* 里。错误经 error 返回，文案
// 由 inner 保证与既有契约逐字一致。
package workspace

import (
	"fmt"
	"sync"

	"reins/internal/agents"
	"reins/internal/logger"
	"reins/internal/support"
)

// WorkspaceService：工作区分发域的进程内入口。运行时状态（配置 store、
// 发现快照缓存）与对话框端口都由应用层（main）注入；git 浅克隆刷新经
// skillSyncMu 串行，避免缓存替换相互踩踏。本地来源不接触 git 缓存，其
// 更新/删除不参与该锁，拉取期间仍可正常编辑。
type WorkspaceService struct {
	store       *WorkspaceConfigStore
	discovery   *SkillDiscoveryState
	skillSyncMu sync.Mutex
	dialog      DialogPort
}

// NewWorkspaceService 构造入口；dialog 由 NSGo 原生 picker 适配器实现。
func NewWorkspaceService(
	store *WorkspaceConfigStore,
	discovery *SkillDiscoveryState,
	dialog DialogPort,
) *WorkspaceService {
	return &WorkspaceService{
		store:     store,
		discovery: discovery,
		dialog:    dialog,
	}
}

// env 对齐 Rust 命令层的 environment()：每次调用读进程环境，环境视图不缓存
// 在 service 上（用户改了重定向变量后下一命令即生效）。
func (s *WorkspaceService) env() *support.Environment {
	return support.FromEnv(agents.Redirects())
}

// GetSkillPathPresets 对齐 get_skill_path_presets。
func (s *WorkspaceService) GetSkillPathPresets() []SkillPathPreset {
	return GetSkillPathPresetsInner(s.env())
}

// GetMcpPathPresets 对齐 get_mcp_path_presets；profile 目录读取失败返回错误。
func (s *WorkspaceService) GetMcpPathPresets() ([]McpPathPreset, error) {
	return GetMcpPathPresetsInner(s.env())
}

// GetProjectPathPresets 对齐 get_project_path_presets（2026-12-02 新增：
// 创建弹窗按项目根目录拼接项目内路径；不是项目级分发）。
func (s *WorkspaceService) GetProjectPathPresets(projectDir string) ([]ProjectPathPreset, error) {
	return GetProjectPathPresetsInner(projectDir)
}

// GetMcpFormatInfos 对齐 get_mcp_format_infos。
func (s *WorkspaceService) GetMcpFormatInfos() []McpFormatInfo {
	return GetMcpFormatInfosInner()
}

// GetWorkspaceState 对齐 get_workspace_state。
func (s *WorkspaceService) GetWorkspaceState() (*WorkspaceState, error) {
	return WorkspaceStateInner(s.store)
}

// SyncDetectedSkillPaths：同步磁盘上已存在的全局技能目录（仅按钮触发）。
func (s *WorkspaceService) SyncDetectedSkillPaths() (*DetectedPathSyncResult, error) {
	logger.Info("sync_detected_skill_paths")
	return SyncDetectedSkillPathsInner(s.store)
}

// SyncDetectedMcpPaths：同步磁盘上已存在的全局 MCP 配置文件（仅按钮触发）。
func (s *WorkspaceService) SyncDetectedMcpPaths() (*DetectedPathSyncResult, error) {
	logger.Info("sync_detected_mcp_paths")
	return SyncDetectedMcpPathsInner(s.store)
}

// SelectLocalSkillSourceDirectory 对齐 select_local_skill_source_directory。
func (s *WorkspaceService) SelectLocalSkillSourceDirectory(sourcePath *string) (*WorkspaceSelection, error) {
	return SelectLocalSkillSourceDirectoryInner(s.dialog, sourcePath)
}

// SelectSkillBatchImportFile 对齐 select_skill_batch_import_file。
func (s *WorkspaceService) SelectSkillBatchImportFile() (*SkillBatchImportFile, error) {
	return SelectSkillBatchImportFileInner(s.dialog)
}

// SelectSkillPathDirectory 对齐 select_skill_path_directory。
func (s *WorkspaceService) SelectSkillPathDirectory(currentPath *string) (*WorkspaceSelection, error) {
	return SelectSkillPathDirectoryInner(s.dialog, currentPath)
}

// SelectProjectDirectory 对齐 select_project_directory（2026-12-02 新增：
// 技能/MCP 路径创建弹窗的项目根目录选择器）。
func (s *WorkspaceService) SelectProjectDirectory(currentPath *string) (*WorkspaceSelection, error) {
	return SelectProjectDirectoryInner(s.dialog, currentPath)
}

// SelectMcpPathConfigFile 对齐 select_mcp_path_config_file。
func (s *WorkspaceService) SelectMcpPathConfigFile(currentPath *string) (*WorkspaceSelection, error) {
	return SelectMcpPathConfigFileInner(s.dialog, currentPath)
}

// PreviewMcpSync：聚合预演 MCP 矩阵同步（2026-11-28 新增，无 Rust 对应命令；
// 逐路径 apply/remove/preview 命令已随矩阵同步删除，见决策记录
// 2026-11-28-mcp-matrix-sync.md 第 5 条）。
func (s *WorkspaceService) PreviewMcpSync(input McpSyncInput) (*McpSyncPreview, error) {
	return PreviewMcpSyncInner(s.store, input)
}

// SyncMcpsToPaths：矩阵同步（2026-11-28 新增，无 Rust 对应命令）。
func (s *WorkspaceService) SyncMcpsToPaths(input McpSyncInput) (*McpSyncResult, error) {
	logger.Info(fmt.Sprintf("sync_mcps_to_paths cells=%d", len(input.Cells)))
	return SyncMcpsToPathsInner(s.store, input)
}

// DiscoverGitSkills 对齐 discover_git_skills：refresh=true（新增来源扫描）
// 浅克隆到持久缓存再扫描；refresh=false（编辑来源预览）只读现有缓存。
// 浅克隆与全局/单来源拉取共用 skillSyncMu，避免替换同一缓存目录时互相踩踏。
func (s *WorkspaceService) DiscoverGitSkills(repo string, reference *string, refresh bool) (*SkillDiscoveryResultView, error) {
	if refresh {
		s.skillSyncMu.Lock()
		defer s.skillSyncMu.Unlock()
	}
	return DiscoverGitSkillsInner(s.store, s.discovery, repo, reference, refresh)
}

// DiscoverLocalSkills 对齐 discover_local_skills。
func (s *WorkspaceService) DiscoverLocalSkills(sourcePath string) (*SkillDiscoveryResultView, error) {
	return DiscoverLocalSkillsInner(s.discovery, sourcePath)
}

// FilterDiscoveredSkills 对齐 filter_discovered_skills；patterns nil = 不过滤。
func (s *WorkspaceService) FilterDiscoveredSkills(
	discoveryID string,
	includeNamePatterns []string,
	includePathPatterns []string,
) (*SkillDiscoveryResultView, error) {
	return FilterDiscoveredSkillsInner(s.discovery, discoveryID, includeNamePatterns, includePathPatterns)
}

// ImportDiscoveredSkills 对齐 import_discovered_skills。
func (s *WorkspaceService) ImportDiscoveredSkills(
	discoveryID string,
	description *string,
	includeNamePatterns []string,
	includePathPatterns []string,
) (*SkillDiscoveryResultView, error) {
	return ImportDiscoveredSkillsInner(s.store, s.discovery, discoveryID, description, includeNamePatterns, includePathPatterns)
}

// ImportBatchGitSkills 对齐 import_batch_git_skills。每个来源浅克隆与拉取共用
// skillSyncMu 串行。
func (s *WorkspaceService) ImportBatchGitSkills(input BatchGitSkillImportInput) (*BatchGitSkillImportResult, error) {
	s.skillSyncMu.Lock()
	defer s.skillSyncMu.Unlock()
	return ImportBatchGitSkillsInner(s.store, input)
}

// CreateSkillPath 对齐 create_skill_path；agent 为项目内快捷拼接选定的
// 工具规范键（空串=未绑定，名称由用户填写）。
func (s *WorkspaceService) CreateSkillPath(name string, dir string, agent string) (*WorkspacePathMutationResult, error) {
	logger.Info(fmt.Sprintf("create_skill_path name=%s agent=%s", name, agent))
	return CreateSkillPathInner(s.store, RawSkillPathInput{Name: name, Dir: dir, Agent: agent})
}

// UpdateSkillPath 对齐 update_skill_path。
func (s *WorkspaceService) UpdateSkillPath(currentName string, name string, dir string) (*WorkspacePathMutationResult, error) {
	logger.Info(fmt.Sprintf("update_skill_path current_name=%s name=%s", currentName, name))
	return UpdateSkillPathInner(s.store, currentName, RawSkillPathInput{Name: name, Dir: dir})
}

// DeleteSkillPath 对齐 delete_skill_path。
func (s *WorkspaceService) DeleteSkillPath(name string) (*WorkspacePathMutationResult, error) {
	logger.Info(fmt.Sprintf("delete_skill_path name=%s", name))
	return DeleteSkillPathInner(s.store, name)
}

// CreateMcpPath 对齐 create_mcp_path；agent 语义同 CreateSkillPath。
func (s *WorkspaceService) CreateMcpPath(name string, configPath string, configType string, configPrefix string, agent string) (*WorkspacePathMutationResult, error) {
	logger.Info(fmt.Sprintf("create_mcp_path name=%s config_type=%s agent=%s", name, configType, agent))
	return CreateMcpPathInner(s.store, RawMcpPathInput{
		Name:         name,
		ConfigPath:   configPath,
		ConfigType:   configType,
		ConfigPrefix: configPrefix,
		Agent:        agent,
	})
}

// UpdateMcpPath 对齐 update_mcp_path：config_type 保留存量值（客户端不传）。
func (s *WorkspaceService) UpdateMcpPath(currentName string, name string, configPath string, configPrefix string) (*WorkspacePathMutationResult, error) {
	logger.Info(fmt.Sprintf("update_mcp_path current_name=%s name=%s", currentName, name))
	return UpdateMcpPathInner(s.store, currentName, RawMcpPathInput{
		Name:         name,
		ConfigPath:   configPath,
		ConfigPrefix: configPrefix,
	})
}

// DeleteMcpPath：只删除 MCP 路径登记，不主动删除任何工具配置文件里的条目。
func (s *WorkspaceService) DeleteMcpPath(name string) (*WorkspacePathMutationResult, error) {
	logger.Info(fmt.Sprintf("delete_mcp_path name=%s", name))
	return DeleteMcpPathInner(s.store, name)
}

// CreateWorkspaceMCP 对齐 create_workspace_mcp：created_at 由命令层填
// currentTimestampMs（Rust commands.rs 的 current_timestamp_ms 调用点在同一
// 层）；系统时钟早于 Unix 纪元时归零。
func (s *WorkspaceService) CreateWorkspaceMCP(
	name string,
	transport string,
	homepage *string,
	command *string,
	args []string,
	env map[string]string,
	url *string,
	headers map[string]string,
	timeout *uint64,
) (*WorkspaceMcpMutationResult, error) {
	parsedTransport, err := parseMcpTransport(transport)
	if err != nil {
		return nil, err
	}
	logger.Info(fmt.Sprintf("create_workspace_mcp name=%s transport=%s", name, debugTransport(parsedTransport)))
	createdAt := currentTimestampMs()
	return CreateWorkspaceMCPInner(s.store, RawMcpConfig{
		Name:      name,
		Transport: parsedTransport,
		CreatedAt: &createdAt,
		Homepage:  homepage,
		Command:   command,
		Args:      args,
		Env:       env,
		URL:       url,
		Headers:   headers,
		Timeout:   timeout,
	})
}

// UpdateWorkspaceMCP 对齐 update_workspace_mcp：更新不携带 created_at；
// 改名时由域入口在锁内一次完成登记更新与已装路径重写（apply 新名 + remove
// 旧名），界面不再串行逐路径调用。
func (s *WorkspaceService) UpdateWorkspaceMCP(
	serverName string,
	name string,
	transport string,
	homepage *string,
	command *string,
	args []string,
	env map[string]string,
	url *string,
	headers map[string]string,
	timeout *uint64,
) (*WorkspaceMcpMutationResult, error) {
	parsedTransport, err := parseMcpTransport(transport)
	if err != nil {
		return nil, err
	}
	logger.Info(fmt.Sprintf("update_workspace_mcp server_name=%s name=%s transport=%s", serverName, name, debugTransport(parsedTransport)))
	return UpdateWorkspaceMCPInner(s.store, serverName, RawMcpConfig{
		Name:      name,
		Transport: parsedTransport,
		Homepage:  homepage,
		Command:   command,
		Args:      args,
		Env:       env,
		URL:       url,
		Headers:   headers,
		Timeout:   timeout,
	})
}

// DeleteWorkspaceMCP 对齐 delete_workspace_mcp。
func (s *WorkspaceService) DeleteWorkspaceMCP(serverName string) (*WorkspaceMcpMutationResult, error) {
	logger.Info(fmt.Sprintf("delete_workspace_mcp server_name=%s", serverName))
	return DeleteWorkspaceMCPInner(s.store, serverName)
}

// skillSourceNeedsGitSyncLock：只有 git 来源的更新/删除才需要与浅克隆
// 互斥；本地来源只改 config 与技能路径链接，不应被全局拉取阻塞。
// 读取原始配置判断来源类型；读不出来或来源缺失时保守地按 git 处理。
func (s *WorkspaceService) skillSourceNeedsGitSyncLock(sourceID string) bool {
	rawContent, err := s.store.ReadRaw()
	if err != nil {
		return true
	}
	var raw RawManagerConfig
	if err := unmarshalRawManagerConfig(rawContent, &raw); err != nil {
		return true
	}
	found := false
	for _, source := range raw.SkillSources {
		if source.ID != sourceID {
			continue
		}
		found = true
		if source.Source.Type == rawSourceKindGit {
			return true
		}
	}
	return !found
}

// DeleteSkillSource 对齐 delete_skill_source。
func (s *WorkspaceService) DeleteSkillSource(sourceID string) (*WorkspaceState, error) {
	logger.Info(fmt.Sprintf("delete_skill_source source_id=%s", sourceID))
	if s.skillSourceNeedsGitSyncLock(sourceID) {
		s.skillSyncMu.Lock()
		defer s.skillSyncMu.Unlock()
	}
	return DeleteSkillSourceInner(s.store, sourceID)
}

// DeleteSkillSources 对齐 delete_skill_sources。
func (s *WorkspaceService) DeleteSkillSources(sourceIDs []string) error {
	logger.Info(fmt.Sprintf("delete_skill_sources count=%d", len(sourceIDs)))
	s.skillSyncMu.Lock()
	defer s.skillSyncMu.Unlock()
	return DeleteSkillSourcesInner(s.store, sourceIDs)
}

// GetSkillPathContent：单条技能路径的管理弹窗内容（链接 + 外部技能）。
func (s *WorkspaceService) GetSkillPathContent(pathName string) (*SkillPathContent, error) {
	return BuildSkillPathContent(s.store, pathName)
}

// RemoveSkillPathEntry：移除一条目录链接或外部技能目录；别名路径拒绝。
func (s *WorkspaceService) RemoveSkillPathEntry(pathName string, entryName string, kind SkillPathEntryKind) (*SkillSyncItem, error) {
	logger.Info(fmt.Sprintf("remove_skill_path_entry path=%s entry=%s kind=%s", pathName, entryName, kind))
	return RemoveSkillPathEntryInner(s.store, pathName, entryName, kind)
}

// PreviewSourceAssociatedUpdate：preview_source_associated_update。来源侧
// 「管理关联」的只读预演：只读本地缓存、不拉取。
func (s *WorkspaceService) PreviewSourceAssociatedUpdate(sourceID string) (*SourceAssociatedUpdatePreview, error) {
	return PreviewSourceAssociatedUpdateInner(s.store, sourceID)
}

// PreviewSourceAssociatedRemoval：来源侧「从已关联路径移除」只读预演。
func (s *WorkspaceService) PreviewSourceAssociatedRemoval(sourceID string) (*SourceAssociatedRemovalPreview, error) {
	return PreviewSourceAssociatedRemovalInner(s.store, sourceID)
}

// GetSyncSkillOptions 对齐 get_sync_skill_options：只读本地缓存，不拉取。
func (s *WorkspaceService) GetSyncSkillOptions(sourceID string) (*SyncSkillOptionsResult, error) {
	return BuildSyncSkillOptions(s.store, sourceID)
}

// UpdateSourceAssociated：update_source_associated。来源侧「更新已关联路径」
// 的执行，一次返回逐路径回执。只扫描本地缓存/目录、不拉取
// （2026-12-12 新增，见决策记录 2026-12-12-skill-distribution-plan.md）。
func (s *WorkspaceService) UpdateSourceAssociated(sourceID string) ([]SkillDistributionReceipt, error) {
	return UpdateSourceAssociatedInner(s.store, sourceID)
}

// PreviewSkillPathChanges：preview_skill_path_changes。路径侧「管理技能」
// 应用更改前的预演，逐来源给出冲突，供界面一次性聚合确认。
func (s *WorkspaceService) PreviewSkillPathChanges(input SkillPathChangeInput) (*SkillPathChangePreview, error) {
	return PreviewSkillPathChangesInner(s.store, input)
}

// ApplySkillPathChanges：apply_skill_path_changes。路径侧「管理技能」应用
// 更改的执行，一次返回逐来源回执；overwriteSourceIDs 是用户在聚合确认里
// 同意覆盖的来源。
func (s *WorkspaceService) ApplySkillPathChanges(input SkillPathChangeInput, overwriteSourceIDs []string) ([]SkillDistributionReceipt, error) {
	return ApplySkillPathChangesInner(s.store, input, overwriteSourceIDs)
}

// RemoveSourceSync 对齐 remove_source_sync。
func (s *WorkspaceService) RemoveSourceSync(sourceID string, pathNames []string) (*SourceSyncResult, error) {
	return RemoveSourceSyncInner(s.store, sourceID, pathNames)
}

// SyncSkillSources 全局拉取：force=false 时按 12 小时刷新时间判断，force=true
// 强制执行；所有 git 来源逐个浅克隆。经 skillSyncMu 串行，重入的自动检查
// 在锁内重新判断是否到期，不会重复拉取。
func (s *WorkspaceService) SyncSkillSources(force bool) (*SkillSourceSyncResult, error) {
	s.skillSyncMu.Lock()
	defer s.skillSyncMu.Unlock()
	return SyncSkillSourcesInner(s.store, force)
}

// RefreshGitSkillSource 单个来源强制浅克隆更新（不改变全局拉取时间）。
// 只占用该仓库缓存锁（见 shallowCloneGitRepo），不占全局 skillSyncMu，
// 因此不影响其他 git 来源的编辑、删除与更新。
func (s *WorkspaceService) RefreshGitSkillSource(sourceID string) error {
	return RefreshGitSkillSourceInner(s.store, sourceID)
}

// UpdateSkillSource 对齐 update_skill_source。git 来源改 ref 会改变缓存
// 归属，与浅克隆互斥；本地来源更新只写配置，不被 git 拉取阻塞。
func (s *WorkspaceService) UpdateSkillSource(input SkillSourceMutationInput) (*WorkspaceState, error) {
	if s.skillSourceNeedsGitSyncLock(input.SourceID) {
		s.skillSyncMu.Lock()
		defer s.skillSyncMu.Unlock()
	}
	return UpdateSkillSourceInner(s.store, input)
}
