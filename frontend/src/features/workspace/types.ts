// workspace 域契约类型的唯一来源是 wails bindings（frontend/bindings/）；
// 本文件 re-export bindings 模型，并保留纯前端类型。枚举按值导出，成员比较
// 处用 `McpTransport.TransportStdio` 这类成员引用。

export type {
  BatchGitSkillImportInput,
  BatchGitSkillImportItemResult,
  BatchGitSkillImportResult,
  ConfigProblem,
  DiscoveredSkill,
  ExternalSkillView,
  McpConfigView,
  McpFormatExample,
  McpInspection,
  McpPathCleanupPreview,
  McpPathPreset,
  McpFormatInfo,
  McpPathStateInspection,
  McpPathView,
  McpSyncCell,
  McpSyncInput,
  McpSyncItem,
  McpSyncPreview,
  McpSyncPreviewItem,
  McpSyncResult,
  ProjectPathPreset,
  SkillBatchImportFile,
  SkillDiscoveryResultView,
  SkillDirLinkView,
  SkillDistributionReceipt,
  SkillLinkAssociation,
  SkillPathChangeInput,
  SkillPathChangePreview,
  SkillPathChangeSelection,
  SkillPathChangeSource,
  SkillPathContent,
  SkillPathInspection,
  SkillPathOverview,
  SkillPathPreset,
  SkillPathView,
  SkillSourceConfigView,
  SkillSourceMutationInput,
  SkillSourceRefreshResult,
  SkillSourceRelative,
  SkillSyncItem,
  SourceAssociatedRemovalPath,
  SourceAssociatedRemovalPreview,
  SourceAssociatedUpdatePath,
  SourceAssociatedUpdatePreview,
  SourceSyncConflict,
  SourceSyncResult,
  SyncSkillOption,
  SyncSkillOptionsResult,
  ValidationReport,
  WorkspaceConfigDocument,
  WorkspaceConfigView,
  WorkspaceInspection,
  WorkspaceMcpMutationResult,
  WorkspacePathMutationResult,
  WorkspaceSelection,
  WorkspaceState,
} from "@bindings/reins/internal/workspace/models";

export {
  ConfigEntryKind,
  McpPathState,
  McpSyncAction,
  McpTransport,
  SkillDistributionStatus,
  SkillLinkState,
  SkillPathDirState,
  SkillPathEntryKind,
  SkillSourceCacheState,
  SourceAssociatedSkipReason,
} from "@bindings/reins/internal/workspace/models";

import type { SkillDiscoveryResultView } from "@bindings/reins/internal/workspace/models";

// Frontend-facing alias: the backend names this SkillDiscoveryResultView.
export type SkillDiscoveryResult = SkillDiscoveryResultView;

export type WorkspaceTab = "skills" | "mcp";

export type SkillSourceKind = "git" | "local";

// 创建弹窗里项目内路径的 agent 选项：path 只用于 hover 预览，点击后由
// 后端预填值回填表单。
export type ProjectPathAgentOption = {
  agentKey: string;
  label: string;
  path: string;
};
