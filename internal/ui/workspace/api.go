package workspace

import (
	domain "reins/internal/workspace"
)

// mcpPayload is the UI-side submit shape; the domain service accepts loose
// arguments, the adapter maps back into it.
type mcpPayload struct {
	Name      string
	Transport domain.McpTransport
	Homepage  *string
	Command   *string
	Args      []string
	Env       map[string]string
	URL       *string
	Headers   map[string]string
	Timeout   *uint64
}

// API is the neutral adapter boundary around *domain.WorkspaceService. Every
// load and write goes through it so views can be driven by a fake in tests.
type API interface {
	GetWorkspaceState() (*domain.WorkspaceState, error)
	GetSkillPathPresets() ([]domain.SkillPathPreset, error)
	GetMcpPathPresets() ([]domain.McpPathPreset, error)
	GetMcpFormatInfos() ([]domain.McpFormatInfo, error)
	GetProjectPathPresets(projectDir string) ([]domain.ProjectPathPreset, error)
	SyncDetectedSkillPaths() (*domain.DetectedPathSyncResult, error)
	SyncDetectedMcpPaths() (*domain.DetectedPathSyncResult, error)

	SelectLocalSkillSourceDirectory(current *string) (*domain.WorkspaceSelection, error)
	SelectSkillBatchImportFile() (*domain.SkillBatchImportFile, error)
	SelectSkillPathDirectory(current *string) (*domain.WorkspaceSelection, error)
	SelectProjectDirectory(current *string) (*domain.WorkspaceSelection, error)
	SelectMcpPathConfigFile(current *string) (*domain.WorkspaceSelection, error)

	DiscoverGitSkills(repo string, ref *string, refresh bool) (*domain.SkillDiscoveryResultView, error)
	DiscoverLocalSkills(sourcePath string) (*domain.SkillDiscoveryResultView, error)
	FilterDiscoveredSkills(discoveryID string, namePatterns, pathPatterns []string) (*domain.SkillDiscoveryResultView, error)
	ImportDiscoveredSkills(discoveryID string, description *string, namePatterns, pathPatterns []string) (*domain.SkillDiscoveryResultView, error)
	ImportBatchGitSkills(input domain.BatchGitSkillImportInput) (*domain.BatchGitSkillImportResult, error)

	CreateSkillPath(name, dir string) (*domain.WorkspacePathMutationResult, error)
	UpdateSkillPath(currentName, name, dir string) (*domain.WorkspacePathMutationResult, error)
	DeleteSkillPath(name string) (*domain.WorkspacePathMutationResult, error)
	GetSkillPathContent(pathName string) (*domain.SkillPathContent, error)
	RemoveSkillPathEntry(pathName, entryName string, kind domain.SkillPathEntryKind) (*domain.SkillSyncItem, error)

	CreateMcpPath(name, configPath, configType, configPrefix string) (*domain.WorkspacePathMutationResult, error)
	UpdateMcpPath(currentName, name, configPath, configPrefix string) (*domain.WorkspacePathMutationResult, error)
	DeleteMcpPath(name string, cleanup bool) (*domain.WorkspacePathMutationResult, error)
	PreviewMcpPathCleanup(name string) (*domain.McpPathCleanupPreview, error)

	CreateWorkspaceMCP(payload mcpPayload) (*domain.WorkspaceMcpMutationResult, error)
	UpdateWorkspaceMCP(originalName string, payload mcpPayload) (*domain.WorkspaceMcpMutationResult, error)
	DeleteWorkspaceMCP(serverName string) (*domain.WorkspaceMcpMutationResult, error)
	PreviewMcpSync(input domain.McpSyncInput) (*domain.McpSyncPreview, error)
	SyncMcpsToPaths(input domain.McpSyncInput) (*domain.McpSyncResult, error)

	UpdateSkillSource(input domain.SkillSourceMutationInput) (*domain.WorkspaceState, error)
	DeleteSkillSource(sourceID string) (*domain.WorkspaceState, error)

	GetSyncSkillOptions(sourceID string) (*domain.SyncSkillOptionsResult, error)
	PreviewSkillPathChanges(input domain.SkillPathChangeInput) (*domain.SkillPathChangePreview, error)
	ApplySkillPathChanges(input domain.SkillPathChangeInput, overwriteSourceIDs []string) ([]domain.SkillDistributionReceipt, error)

	PreviewSourceAssociatedUpdate(sourceID string) (*domain.SourceAssociatedUpdatePreview, error)
	PreviewSourceAssociatedRemoval(sourceID string) (*domain.SourceAssociatedRemovalPreview, error)
	UpdateSourceAssociated(sourceID string) ([]domain.SkillDistributionReceipt, error)
	RemoveSourceSync(sourceID string, pathNames []string) (*domain.SourceSyncResult, error)
	SyncSkillSources(force bool) (*domain.SkillSourceSyncResult, error)
	RefreshGitSkillSource(sourceID string) error
}

type serviceAPI struct{ svc *domain.WorkspaceService }

func (a *serviceAPI) GetWorkspaceState() (*domain.WorkspaceState, error) {
	return a.svc.GetWorkspaceState()
}

func (a *serviceAPI) GetSkillPathPresets() ([]domain.SkillPathPreset, error) {
	return a.svc.GetSkillPathPresets(), nil
}

func (a *serviceAPI) GetMcpPathPresets() ([]domain.McpPathPreset, error) {
	return a.svc.GetMcpPathPresets()
}

func (a *serviceAPI) GetMcpFormatInfos() ([]domain.McpFormatInfo, error) {
	return a.svc.GetMcpFormatInfos(), nil
}

func (a *serviceAPI) GetProjectPathPresets(projectDir string) ([]domain.ProjectPathPreset, error) {
	return a.svc.GetProjectPathPresets(projectDir)
}

func (a *serviceAPI) SyncDetectedSkillPaths() (*domain.DetectedPathSyncResult, error) {
	return a.svc.SyncDetectedSkillPaths()
}

func (a *serviceAPI) SyncDetectedMcpPaths() (*domain.DetectedPathSyncResult, error) {
	return a.svc.SyncDetectedMcpPaths()
}

func (a *serviceAPI) SelectLocalSkillSourceDirectory(current *string) (*domain.WorkspaceSelection, error) {
	return a.svc.SelectLocalSkillSourceDirectory(current)
}

func (a *serviceAPI) SelectSkillBatchImportFile() (*domain.SkillBatchImportFile, error) {
	return a.svc.SelectSkillBatchImportFile()
}

func (a *serviceAPI) SelectSkillPathDirectory(current *string) (*domain.WorkspaceSelection, error) {
	return a.svc.SelectSkillPathDirectory(current)
}

func (a *serviceAPI) SelectProjectDirectory(current *string) (*domain.WorkspaceSelection, error) {
	return a.svc.SelectProjectDirectory(current)
}

func (a *serviceAPI) SelectMcpPathConfigFile(current *string) (*domain.WorkspaceSelection, error) {
	return a.svc.SelectMcpPathConfigFile(current)
}

func (a *serviceAPI) DiscoverGitSkills(repo string, ref *string, refresh bool) (*domain.SkillDiscoveryResultView, error) {
	return a.svc.DiscoverGitSkills(repo, ref, refresh)
}

func (a *serviceAPI) DiscoverLocalSkills(sourcePath string) (*domain.SkillDiscoveryResultView, error) {
	return a.svc.DiscoverLocalSkills(sourcePath)
}

func (a *serviceAPI) FilterDiscoveredSkills(discoveryID string, namePatterns, pathPatterns []string) (*domain.SkillDiscoveryResultView, error) {
	return a.svc.FilterDiscoveredSkills(discoveryID, namePatterns, pathPatterns)
}

func (a *serviceAPI) ImportDiscoveredSkills(discoveryID string, description *string, namePatterns, pathPatterns []string) (*domain.SkillDiscoveryResultView, error) {
	return a.svc.ImportDiscoveredSkills(discoveryID, description, namePatterns, pathPatterns)
}

func (a *serviceAPI) ImportBatchGitSkills(input domain.BatchGitSkillImportInput) (*domain.BatchGitSkillImportResult, error) {
	return a.svc.ImportBatchGitSkills(input)
}

func (a *serviceAPI) CreateSkillPath(name, dir string) (*domain.WorkspacePathMutationResult, error) {
	return a.svc.CreateSkillPath(name, dir)
}

func (a *serviceAPI) UpdateSkillPath(currentName, name, dir string) (*domain.WorkspacePathMutationResult, error) {
	return a.svc.UpdateSkillPath(currentName, name, dir)
}

func (a *serviceAPI) DeleteSkillPath(name string) (*domain.WorkspacePathMutationResult, error) {
	return a.svc.DeleteSkillPath(name)
}

func (a *serviceAPI) GetSkillPathContent(pathName string) (*domain.SkillPathContent, error) {
	return a.svc.GetSkillPathContent(pathName)
}

func (a *serviceAPI) RemoveSkillPathEntry(pathName, entryName string, kind domain.SkillPathEntryKind) (*domain.SkillSyncItem, error) {
	return a.svc.RemoveSkillPathEntry(pathName, entryName, kind)
}

func (a *serviceAPI) CreateMcpPath(name, configPath, configType, configPrefix string) (*domain.WorkspacePathMutationResult, error) {
	return a.svc.CreateMcpPath(name, configPath, configType, configPrefix)
}

func (a *serviceAPI) UpdateMcpPath(currentName, name, configPath, configPrefix string) (*domain.WorkspacePathMutationResult, error) {
	return a.svc.UpdateMcpPath(currentName, name, configPath, configPrefix)
}

func (a *serviceAPI) DeleteMcpPath(name string, cleanup bool) (*domain.WorkspacePathMutationResult, error) {
	return a.svc.DeleteMcpPath(name, cleanup)
}

func (a *serviceAPI) PreviewMcpPathCleanup(name string) (*domain.McpPathCleanupPreview, error) {
	return a.svc.PreviewMcpPathCleanup(name)
}

func (a *serviceAPI) CreateWorkspaceMCP(payload mcpPayload) (*domain.WorkspaceMcpMutationResult, error) {
	return a.svc.CreateWorkspaceMCP(
		payload.Name, string(payload.Transport), payload.Homepage, payload.Command,
		payload.Args, payload.Env, payload.URL, payload.Headers, payload.Timeout,
	)
}

func (a *serviceAPI) UpdateWorkspaceMCP(originalName string, payload mcpPayload) (*domain.WorkspaceMcpMutationResult, error) {
	return a.svc.UpdateWorkspaceMCP(
		originalName, payload.Name, string(payload.Transport), payload.Homepage, payload.Command,
		payload.Args, payload.Env, payload.URL, payload.Headers, payload.Timeout,
	)
}

func (a *serviceAPI) DeleteWorkspaceMCP(serverName string) (*domain.WorkspaceMcpMutationResult, error) {
	return a.svc.DeleteWorkspaceMCP(serverName)
}

func (a *serviceAPI) PreviewMcpSync(input domain.McpSyncInput) (*domain.McpSyncPreview, error) {
	return a.svc.PreviewMcpSync(input)
}

func (a *serviceAPI) SyncMcpsToPaths(input domain.McpSyncInput) (*domain.McpSyncResult, error) {
	return a.svc.SyncMcpsToPaths(input)
}

func (a *serviceAPI) UpdateSkillSource(input domain.SkillSourceMutationInput) (*domain.WorkspaceState, error) {
	return a.svc.UpdateSkillSource(input)
}

func (a *serviceAPI) DeleteSkillSource(sourceID string) (*domain.WorkspaceState, error) {
	return a.svc.DeleteSkillSource(sourceID)
}

func (a *serviceAPI) GetSyncSkillOptions(sourceID string) (*domain.SyncSkillOptionsResult, error) {
	return a.svc.GetSyncSkillOptions(sourceID)
}

func (a *serviceAPI) PreviewSkillPathChanges(input domain.SkillPathChangeInput) (*domain.SkillPathChangePreview, error) {
	return a.svc.PreviewSkillPathChanges(input)
}

func (a *serviceAPI) ApplySkillPathChanges(input domain.SkillPathChangeInput, overwriteSourceIDs []string) ([]domain.SkillDistributionReceipt, error) {
	return a.svc.ApplySkillPathChanges(input, overwriteSourceIDs)
}

func (a *serviceAPI) PreviewSourceAssociatedUpdate(sourceID string) (*domain.SourceAssociatedUpdatePreview, error) {
	return a.svc.PreviewSourceAssociatedUpdate(sourceID)
}

func (a *serviceAPI) PreviewSourceAssociatedRemoval(sourceID string) (*domain.SourceAssociatedRemovalPreview, error) {
	return a.svc.PreviewSourceAssociatedRemoval(sourceID)
}

func (a *serviceAPI) UpdateSourceAssociated(sourceID string) ([]domain.SkillDistributionReceipt, error) {
	return a.svc.UpdateSourceAssociated(sourceID)
}

func (a *serviceAPI) RemoveSourceSync(sourceID string, pathNames []string) (*domain.SourceSyncResult, error) {
	return a.svc.RemoveSourceSync(sourceID, pathNames)
}

func (a *serviceAPI) SyncSkillSources(force bool) (*domain.SkillSourceSyncResult, error) {
	return a.svc.SyncSkillSources(force)
}

func (a *serviceAPI) RefreshGitSkillSource(sourceID string) error {
	return a.svc.RefreshGitSkillSource(sourceID)
}
