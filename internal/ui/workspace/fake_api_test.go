package workspace

import (
	"sync"

	domain "reins/internal/workspace"
)

type fakeWorkspaceAPI struct {
	mu       sync.Mutex
	calls    map[string]int
	callArgs map[string][][]any

	onGetWorkspaceState func(call int) (*domain.WorkspaceState, error)
	state               *domain.WorkspaceState

	onGetSkillPathPresets    func() ([]domain.SkillPathPreset, error)
	onGetMcpPathPresets      func() ([]domain.McpPathPreset, error)
	onGetMcpFormatInfos      func() ([]domain.McpFormatInfo, error)
	onGetProjectPresets      func(dir string) ([]domain.ProjectPathPreset, error)
	onSyncDetectedSkillPaths func() (*domain.DetectedPathSyncResult, error)
	onSyncDetectedMcpPaths   func() (*domain.DetectedPathSyncResult, error)

	onSelectLocalSkillSourceDirectory func(current *string) (*domain.WorkspaceSelection, error)
	onSelectSkillBatchImportFile      func() (*domain.SkillBatchImportFile, error)
	onSelectSkillPathDirectory        func(current *string) (*domain.WorkspaceSelection, error)
	onSelectProjectDirectory          func(current *string) (*domain.WorkspaceSelection, error)
	onSelectMcpPathConfigFile         func(current *string) (*domain.WorkspaceSelection, error)

	onDiscoverGitSkills      func(repo string, ref *string, refresh bool) (*domain.SkillDiscoveryResultView, error)
	onDiscoverLocalSkills    func(path string) (*domain.SkillDiscoveryResultView, error)
	onFilterDiscoveredSkills func(id string, name, path []string) (*domain.SkillDiscoveryResultView, error)
	onImportDiscoveredSkills func(id string, description *string, name, path []string) (*domain.SkillDiscoveryResultView, error)
	onImportBatchGitSkills   func(input domain.BatchGitSkillImportInput) (*domain.BatchGitSkillImportResult, error)

	onCreateSkillPath func(name, dir string) (*domain.WorkspacePathMutationResult, error)
	onUpdateSkillPath func(current, name, dir string) (*domain.WorkspacePathMutationResult, error)
	onDeleteSkillPath func(name string) (*domain.WorkspacePathMutationResult, error)
	onGetPathContent  func(pathName string) (*domain.SkillPathContent, error)
	onRemovePathEntry func(pathName, entryName string, kind domain.SkillPathEntryKind) (*domain.SkillSyncItem, error)

	onCreateMcpPath      func(name, configPath, configType, prefix string) (*domain.WorkspacePathMutationResult, error)
	onUpdateMcpPath      func(current, name, configPath, prefix string) (*domain.WorkspacePathMutationResult, error)
	onDeleteMcpPath      func(name string, cleanup bool) (*domain.WorkspacePathMutationResult, error)
	onPreviewMcpCleanup  func(name string) (*domain.McpPathCleanupPreview, error)
	onCreateWorkspaceMCP func(payload mcpPayload) (*domain.WorkspaceMcpMutationResult, error)
	onUpdateWorkspaceMCP func(original string, payload mcpPayload) (*domain.WorkspaceMcpMutationResult, error)
	onDeleteWorkspaceMCP func(name string) (*domain.WorkspaceMcpMutationResult, error)
	onPreviewMcpSync     func(input domain.McpSyncInput) (*domain.McpSyncPreview, error)
	onSyncMcpsToPaths    func(input domain.McpSyncInput) (*domain.McpSyncResult, error)

	onUpdateSkillSource func(input domain.SkillSourceMutationInput) (*domain.WorkspaceState, error)
	onDeleteSkillSource func(id string) (*domain.WorkspaceState, error)

	onGetSyncSkillOptions            func(sourceID string) (*domain.SyncSkillOptionsResult, error)
	onPreviewSkillPathChanges        func(input domain.SkillPathChangeInput) (*domain.SkillPathChangePreview, error)
	onApplySkillPathChanges          func(input domain.SkillPathChangeInput, overwrite []string) ([]domain.SkillDistributionReceipt, error)
	onPreviewSourceAssociatedUpdate  func(sourceID string) (*domain.SourceAssociatedUpdatePreview, error)
	onPreviewSourceAssociatedRemoval func(sourceID string) (*domain.SourceAssociatedRemovalPreview, error)
	onUpdateSourceAssociated         func(sourceID string) ([]domain.SkillDistributionReceipt, error)
	onRemoveSourceSync               func(sourceID string, pathNames []string) (*domain.SourceSyncResult, error)
	onSyncSkillSources               func(force bool) (*domain.SkillSourceSyncResult, error)
	onRefreshGitSkillSource          func(sourceID string) error
}

func newFakeAPI(state *domain.WorkspaceState) *fakeWorkspaceAPI {
	return &fakeWorkspaceAPI{calls: map[string]int{}, callArgs: map[string][][]any{}, state: state}
}

func (f *fakeWorkspaceAPI) record(name string, args ...any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls[name]++
	f.callArgs[name] = append(f.callArgs[name], append([]any(nil), args...))
}

func (f *fakeWorkspaceAPI) count(name string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[name]
}

func (f *fakeWorkspaceAPI) args(name string) []any {
	f.mu.Lock()
	defer f.mu.Unlock()
	list := f.callArgs[name]
	if len(list) == 0 {
		return nil
	}
	return append([]any(nil), list[len(list)-1]...)
}

func (f *fakeWorkspaceAPI) setState(state *domain.WorkspaceState) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.state = state
}

func (f *fakeWorkspaceAPI) GetWorkspaceState() (*domain.WorkspaceState, error) {
	f.mu.Lock()
	call := f.calls["GetWorkspaceState"] + 1
	fn := f.onGetWorkspaceState
	state := f.state
	f.mu.Unlock()
	f.record("GetWorkspaceState")
	if fn != nil {
		return fn(call)
	}
	if state == nil {
		return &domain.WorkspaceState{}, nil
	}
	return state, nil
}

func (f *fakeWorkspaceAPI) GetSkillPathPresets() ([]domain.SkillPathPreset, error) {
	f.record("GetSkillPathPresets")
	if f.onGetSkillPathPresets != nil {
		return f.onGetSkillPathPresets()
	}
	return nil, nil
}
func (f *fakeWorkspaceAPI) GetMcpPathPresets() ([]domain.McpPathPreset, error) {
	f.record("GetMcpPathPresets")
	if f.onGetMcpPathPresets != nil {
		return f.onGetMcpPathPresets()
	}
	return nil, nil
}
func (f *fakeWorkspaceAPI) GetMcpFormatInfos() ([]domain.McpFormatInfo, error) {
	f.record("GetMcpFormatInfos")
	if f.onGetMcpFormatInfos != nil {
		return f.onGetMcpFormatInfos()
	}
	return nil, nil
}
func (f *fakeWorkspaceAPI) GetProjectPathPresets(projectDir string) ([]domain.ProjectPathPreset, error) {
	f.record("GetProjectPathPresets", projectDir)
	if f.onGetProjectPresets != nil {
		return f.onGetProjectPresets(projectDir)
	}
	return nil, nil
}
func (f *fakeWorkspaceAPI) SyncDetectedSkillPaths() (*domain.DetectedPathSyncResult, error) {
	f.record("SyncDetectedSkillPaths")
	if f.onSyncDetectedSkillPaths != nil {
		return f.onSyncDetectedSkillPaths()
	}
	return &domain.DetectedPathSyncResult{}, nil
}
func (f *fakeWorkspaceAPI) SyncDetectedMcpPaths() (*domain.DetectedPathSyncResult, error) {
	f.record("SyncDetectedMcpPaths")
	if f.onSyncDetectedMcpPaths != nil {
		return f.onSyncDetectedMcpPaths()
	}
	return &domain.DetectedPathSyncResult{}, nil
}
func (f *fakeWorkspaceAPI) SelectLocalSkillSourceDirectory(current *string) (*domain.WorkspaceSelection, error) {
	f.record("SelectLocalSkillSourceDirectory", current)
	if f.onSelectLocalSkillSourceDirectory != nil {
		return f.onSelectLocalSkillSourceDirectory(current)
	}
	return nil, nil
}
func (f *fakeWorkspaceAPI) SelectSkillBatchImportFile() (*domain.SkillBatchImportFile, error) {
	f.record("SelectSkillBatchImportFile")
	if f.onSelectSkillBatchImportFile != nil {
		return f.onSelectSkillBatchImportFile()
	}
	return nil, nil
}
func (f *fakeWorkspaceAPI) SelectSkillPathDirectory(current *string) (*domain.WorkspaceSelection, error) {
	f.record("SelectSkillPathDirectory", current)
	if f.onSelectSkillPathDirectory != nil {
		return f.onSelectSkillPathDirectory(current)
	}
	return nil, nil
}
func (f *fakeWorkspaceAPI) SelectProjectDirectory(current *string) (*domain.WorkspaceSelection, error) {
	f.record("SelectProjectDirectory", current)
	if f.onSelectProjectDirectory != nil {
		return f.onSelectProjectDirectory(current)
	}
	return nil, nil
}
func (f *fakeWorkspaceAPI) SelectMcpPathConfigFile(current *string) (*domain.WorkspaceSelection, error) {
	f.record("SelectMcpPathConfigFile", current)
	if f.onSelectMcpPathConfigFile != nil {
		return f.onSelectMcpPathConfigFile(current)
	}
	return nil, nil
}
func (f *fakeWorkspaceAPI) DiscoverGitSkills(repo string, ref *string, refresh bool) (*domain.SkillDiscoveryResultView, error) {
	f.record("DiscoverGitSkills", repo, ref, refresh)
	if f.onDiscoverGitSkills != nil {
		return f.onDiscoverGitSkills(repo, ref, refresh)
	}
	return nil, nil
}
func (f *fakeWorkspaceAPI) DiscoverLocalSkills(path string) (*domain.SkillDiscoveryResultView, error) {
	f.record("DiscoverLocalSkills", path)
	if f.onDiscoverLocalSkills != nil {
		return f.onDiscoverLocalSkills(path)
	}
	return nil, nil
}
func (f *fakeWorkspaceAPI) FilterDiscoveredSkills(id string, namePatterns, pathPatterns []string) (*domain.SkillDiscoveryResultView, error) {
	f.record("FilterDiscoveredSkills", id, namePatterns, pathPatterns)
	if f.onFilterDiscoveredSkills != nil {
		return f.onFilterDiscoveredSkills(id, namePatterns, pathPatterns)
	}
	return nil, nil
}
func (f *fakeWorkspaceAPI) ImportDiscoveredSkills(id string, description *string, namePatterns, pathPatterns []string) (*domain.SkillDiscoveryResultView, error) {
	f.record("ImportDiscoveredSkills", id, description, namePatterns, pathPatterns)
	if f.onImportDiscoveredSkills != nil {
		return f.onImportDiscoveredSkills(id, description, namePatterns, pathPatterns)
	}
	return &domain.SkillDiscoveryResultView{DiscoveryID: id}, nil
}
func (f *fakeWorkspaceAPI) ImportBatchGitSkills(input domain.BatchGitSkillImportInput) (*domain.BatchGitSkillImportResult, error) {
	f.record("ImportBatchGitSkills", input)
	if f.onImportBatchGitSkills != nil {
		return f.onImportBatchGitSkills(input)
	}
	return &domain.BatchGitSkillImportResult{}, nil
}
func (f *fakeWorkspaceAPI) CreateSkillPath(name, dir string) (*domain.WorkspacePathMutationResult, error) {
	f.record("CreateSkillPath", name, dir)
	if f.onCreateSkillPath != nil {
		return f.onCreateSkillPath(name, dir)
	}
	return &domain.WorkspacePathMutationResult{PathID: name}, nil
}
func (f *fakeWorkspaceAPI) UpdateSkillPath(currentName, name, dir string) (*domain.WorkspacePathMutationResult, error) {
	f.record("UpdateSkillPath", currentName, name, dir)
	if f.onUpdateSkillPath != nil {
		return f.onUpdateSkillPath(currentName, name, dir)
	}
	return &domain.WorkspacePathMutationResult{PathID: name}, nil
}
func (f *fakeWorkspaceAPI) DeleteSkillPath(name string) (*domain.WorkspacePathMutationResult, error) {
	f.record("DeleteSkillPath", name)
	if f.onDeleteSkillPath != nil {
		return f.onDeleteSkillPath(name)
	}
	return &domain.WorkspacePathMutationResult{PathID: name}, nil
}
func (f *fakeWorkspaceAPI) GetSkillPathContent(pathName string) (*domain.SkillPathContent, error) {
	f.record("GetSkillPathContent", pathName)
	if f.onGetPathContent != nil {
		return f.onGetPathContent(pathName)
	}
	return &domain.SkillPathContent{Name: pathName, Links: []domain.SkillLinkAssociation{}, ExternalSkills: []domain.ExternalSkillView{}}, nil
}
func (f *fakeWorkspaceAPI) RemoveSkillPathEntry(pathName, entryName string, kind domain.SkillPathEntryKind) (*domain.SkillSyncItem, error) {
	f.record("RemoveSkillPathEntry", pathName, entryName, kind)
	if f.onRemovePathEntry != nil {
		return f.onRemovePathEntry(pathName, entryName, kind)
	}
	return &domain.SkillSyncItem{SkillName: entryName, PathID: pathName}, nil
}
func (f *fakeWorkspaceAPI) CreateMcpPath(name, configPath, configType, prefix string) (*domain.WorkspacePathMutationResult, error) {
	f.record("CreateMcpPath", name, configPath, configType, prefix)
	if f.onCreateMcpPath != nil {
		return f.onCreateMcpPath(name, configPath, configType, prefix)
	}
	return &domain.WorkspacePathMutationResult{PathID: name}, nil
}
func (f *fakeWorkspaceAPI) UpdateMcpPath(currentName, name, configPath, prefix string) (*domain.WorkspacePathMutationResult, error) {
	f.record("UpdateMcpPath", currentName, name, configPath, prefix)
	if f.onUpdateMcpPath != nil {
		return f.onUpdateMcpPath(currentName, name, configPath, prefix)
	}
	return &domain.WorkspacePathMutationResult{PathID: name}, nil
}
func (f *fakeWorkspaceAPI) DeleteMcpPath(name string, cleanup bool) (*domain.WorkspacePathMutationResult, error) {
	f.record("DeleteMcpPath", name, cleanup)
	if f.onDeleteMcpPath != nil {
		return f.onDeleteMcpPath(name, cleanup)
	}
	return &domain.WorkspacePathMutationResult{PathID: name}, nil
}
func (f *fakeWorkspaceAPI) PreviewMcpPathCleanup(name string) (*domain.McpPathCleanupPreview, error) {
	f.record("PreviewMcpPathCleanup", name)
	if f.onPreviewMcpCleanup != nil {
		return f.onPreviewMcpCleanup(name)
	}
	return &domain.McpPathCleanupPreview{ServerNames: []string{}}, nil
}
func (f *fakeWorkspaceAPI) CreateWorkspaceMCP(payload mcpPayload) (*domain.WorkspaceMcpMutationResult, error) {
	f.record("CreateWorkspaceMCP", payload)
	if f.onCreateWorkspaceMCP != nil {
		return f.onCreateWorkspaceMCP(payload)
	}
	return &domain.WorkspaceMcpMutationResult{ServerName: payload.Name}, nil
}
func (f *fakeWorkspaceAPI) UpdateWorkspaceMCP(originalName string, payload mcpPayload) (*domain.WorkspaceMcpMutationResult, error) {
	f.record("UpdateWorkspaceMCP", originalName, payload)
	if f.onUpdateWorkspaceMCP != nil {
		return f.onUpdateWorkspaceMCP(originalName, payload)
	}
	return &domain.WorkspaceMcpMutationResult{ServerName: payload.Name}, nil
}
func (f *fakeWorkspaceAPI) DeleteWorkspaceMCP(serverName string) (*domain.WorkspaceMcpMutationResult, error) {
	f.record("DeleteWorkspaceMCP", serverName)
	if f.onDeleteWorkspaceMCP != nil {
		return f.onDeleteWorkspaceMCP(serverName)
	}
	return &domain.WorkspaceMcpMutationResult{ServerName: serverName}, nil
}
func (f *fakeWorkspaceAPI) PreviewMcpSync(input domain.McpSyncInput) (*domain.McpSyncPreview, error) {
	f.record("PreviewMcpSync", input)
	if f.onPreviewMcpSync != nil {
		return f.onPreviewMcpSync(input)
	}
	return &domain.McpSyncPreview{Items: []domain.McpSyncPreviewItem{}, FailedCreates: []domain.McpSyncPreviewItem{}, Warnings: []string{}}, nil
}
func (f *fakeWorkspaceAPI) SyncMcpsToPaths(input domain.McpSyncInput) (*domain.McpSyncResult, error) {
	f.record("SyncMcpsToPaths", input)
	if f.onSyncMcpsToPaths != nil {
		return f.onSyncMcpsToPaths(input)
	}
	return &domain.McpSyncResult{Applied: []domain.McpSyncItem{}, Removed: []domain.McpSyncItem{}, Failed: []domain.McpSyncItem{}, Warnings: []string{}}, nil
}
func (f *fakeWorkspaceAPI) UpdateSkillSource(input domain.SkillSourceMutationInput) (*domain.WorkspaceState, error) {
	f.record("UpdateSkillSource", input)
	if f.onUpdateSkillSource != nil {
		return f.onUpdateSkillSource(input)
	}
	return f.state, nil
}
func (f *fakeWorkspaceAPI) DeleteSkillSource(sourceID string) (*domain.WorkspaceState, error) {
	f.record("DeleteSkillSource", sourceID)
	if f.onDeleteSkillSource != nil {
		return f.onDeleteSkillSource(sourceID)
	}
	return f.state, nil
}
func (f *fakeWorkspaceAPI) GetSyncSkillOptions(sourceID string) (*domain.SyncSkillOptionsResult, error) {
	f.record("GetSyncSkillOptions", sourceID)
	if f.onGetSyncSkillOptions != nil {
		return f.onGetSyncSkillOptions(sourceID)
	}
	return &domain.SyncSkillOptionsResult{Skills: []domain.SyncSkillOption{}}, nil
}
func (f *fakeWorkspaceAPI) PreviewSkillPathChanges(input domain.SkillPathChangeInput) (*domain.SkillPathChangePreview, error) {
	f.record("PreviewSkillPathChanges", input)
	if f.onPreviewSkillPathChanges != nil {
		return f.onPreviewSkillPathChanges(input)
	}
	return &domain.SkillPathChangePreview{Sources: []domain.SkillPathChangeSource{}}, nil
}
func (f *fakeWorkspaceAPI) ApplySkillPathChanges(input domain.SkillPathChangeInput, overwrite []string) ([]domain.SkillDistributionReceipt, error) {
	f.record("ApplySkillPathChanges", input, overwrite)
	if f.onApplySkillPathChanges != nil {
		return f.onApplySkillPathChanges(input, overwrite)
	}
	return nil, nil
}
func (f *fakeWorkspaceAPI) PreviewSourceAssociatedUpdate(sourceID string) (*domain.SourceAssociatedUpdatePreview, error) {
	f.record("PreviewSourceAssociatedUpdate", sourceID)
	if f.onPreviewSourceAssociatedUpdate != nil {
		return f.onPreviewSourceAssociatedUpdate(sourceID)
	}
	return &domain.SourceAssociatedUpdatePreview{Paths: []domain.SourceAssociatedUpdatePath{}, Warnings: []string{}}, nil
}
func (f *fakeWorkspaceAPI) PreviewSourceAssociatedRemoval(sourceID string) (*domain.SourceAssociatedRemovalPreview, error) {
	f.record("PreviewSourceAssociatedRemoval", sourceID)
	if f.onPreviewSourceAssociatedRemoval != nil {
		return f.onPreviewSourceAssociatedRemoval(sourceID)
	}
	return &domain.SourceAssociatedRemovalPreview{Paths: []domain.SourceAssociatedRemovalPath{}, Warnings: []string{}}, nil
}
func (f *fakeWorkspaceAPI) UpdateSourceAssociated(sourceID string) ([]domain.SkillDistributionReceipt, error) {
	f.record("UpdateSourceAssociated", sourceID)
	if f.onUpdateSourceAssociated != nil {
		return f.onUpdateSourceAssociated(sourceID)
	}
	return []domain.SkillDistributionReceipt{}, nil
}
func (f *fakeWorkspaceAPI) RemoveSourceSync(sourceID string, pathNames []string) (*domain.SourceSyncResult, error) {
	f.record("RemoveSourceSync", sourceID, pathNames)
	if f.onRemoveSourceSync != nil {
		return f.onRemoveSourceSync(sourceID, pathNames)
	}
	return &domain.SourceSyncResult{Removed: []domain.SkillSyncItem{}}, nil
}
func (f *fakeWorkspaceAPI) SyncSkillSources(force bool) (*domain.SkillSourceSyncResult, error) {
	f.record("SyncSkillSources", force)
	if f.onSyncSkillSources != nil {
		return f.onSyncSkillSources(force)
	}
	return &domain.SkillSourceSyncResult{Refreshed: false, Failed: []domain.SkillSourceSyncFailure{}}, nil
}

func (f *fakeWorkspaceAPI) RefreshGitSkillSource(sourceID string) error {
	f.record("RefreshGitSkillSource", sourceID)
	if f.onRefreshGitSkillSource != nil {
		return f.onRefreshGitSkillSource(sourceID)
	}
	return nil
}
