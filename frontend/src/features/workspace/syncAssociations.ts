import { extractErrorMessage } from "@shared/lib/errors";
import {
  SkillLinkState,
  type SkillLinkAssociation,
  type SkillSourceConfigView,
  type SourceSyncResult,
} from "./types";

export type SkillLinkStateInfo = {
  label: string;
  tone: "linked" | "cleanup" | "unmanaged";
  pendingCleanup: boolean;
};

// $zero 是 bindings 枚举的 Go 零值占位，wire 上不会有意出现；映射为中性降级值。
const STATE_INFO: Record<SkillLinkAssociation["state"], SkillLinkStateInfo> = {
  [SkillLinkState.LinkStateLinked]: { label: "已装", tone: "linked", pendingCleanup: false },
  [SkillLinkState.LinkStateExcluded]: { label: "已排除", tone: "cleanup", pendingCleanup: true },
  [SkillLinkState.LinkStateSourceMissed]: { label: "源已缺失", tone: "cleanup", pendingCleanup: true },
  [SkillLinkState.LinkStateUnmanaged]: { label: "非受管链接", tone: "unmanaged", pendingCleanup: false },
  [SkillLinkState.$zero]: { label: "", tone: "unmanaged", pendingCleanup: false },
};

export function skillLinkStateInfo(state: SkillLinkAssociation["state"]): SkillLinkStateInfo {
  return STATE_INFO[state];
}

export function skillLinkSourceLabel(
  link: SkillLinkAssociation,
  currentSourceId?: string,
  sourceLabels: Record<string, string> = {},
): string {
  const matchedSourceIds = link.matchedSourceIds ?? [];
  if (matchedSourceIds.length === 0) return "";

  const getSourceLabel = (sourceId: string) => sourceLabels[sourceId] ?? sourceId;

  if (currentSourceId && matchedSourceIds.includes(currentSourceId)) {
    const otherSourceIds = matchedSourceIds.filter((sourceId) => sourceId !== currentSourceId);
    if (otherSourceIds.length === 0) {
      return "";
    }
    return `当前来源 · ${otherSourceIds.map(getSourceLabel).join("、")}`;
  }

  return matchedSourceIds.map(getSourceLabel).join("、");
}

function gitOwnerRepo(repo: string): string {
  const normalized = repo
    .trim()
    .replace(/[\\/]+$/, "")
    .replace(/\.git$/i, "");
  const parts = normalized.split(/[\\/:]/).filter(Boolean);
  return parts.length >= 2 ? `${parts[parts.length - 2]}/${parts[parts.length - 1]}` : normalized;
}

export function buildSkillLinkSourceLabels(
  sources: SkillSourceConfigView[],
): Record<string, string> {
  return Object.fromEntries(
    sources.map((source) => [source.id, source.type === "git" ? gitOwnerRepo(source.repo ?? "") : source.label]),
  );
}

export function hasUnmanagedSkillLinks(links: SkillLinkAssociation[]): boolean {
  return links.some((link) => link.state === SkillLinkState.LinkStateUnmanaged);
}

export function hasCurrentSourceSkillLinks(
  links: SkillLinkAssociation[],
  currentSourceId?: string,
): boolean {
  return Boolean(
    currentSourceId && links.some((link) => (link.matchedSourceIds ?? []).includes(currentSourceId)),
  );
}

// 展示链接的源路径:按当前来源取后端统一下发的相对路径(与安装面同一套
// Windows/大小写口径),查不到(非归属来源、未指定)退回绝对路径。
export function skillLinkSourcePath(
  link: SkillLinkAssociation,
  currentSourceId?: string,
): string {
  if (!currentSourceId) return link.sourcePath;
  return (
    (link.sourceRelatives ?? []).find((relative) => relative.sourceId === currentSourceId)
      ?.relativePath ?? link.sourcePath
  );
}

export function pendingSkillLinkCleanupCount(links: SkillLinkAssociation[]): number {
  return links.filter((link) => skillLinkStateInfo(link.state).pendingCleanup).length;
}

// 同步类命令的回执：一句话文案加成败。路径侧按来源、来源侧按路径逐条执行，
// 回执形态相同，文案只在这里拼一次。
export type SyncReceipt = {
  text: string;
  failed: boolean;
};

// 命令自带 warnings 说明部分落点没按预期处理，按失败呈现而不是报成功。
export function syncApplyReceipt(result: SourceSyncResult): SyncReceipt {
  const warnings = result.warnings ?? [];
  if (warnings.length > 0) return { text: warnings.join("；"), failed: true };
  return {
    text: `移除 ${(result.removed ?? []).length} 个旧链接，写入/刷新 ${(result.applied ?? []).length} 个链接。`,
    failed: false,
  };
}

export function syncRemoveReceipt(result: SourceSyncResult): SyncReceipt {
  return { text: `移除 ${(result.removed ?? []).length} 个链接。`, failed: false };
}

// 批量入口逐条执行时，单条失败不能中断其余条目：把「执行、成功取文案、失败
// 取错误」收在一处，调用方只管把回执记下来。
export async function settleReceipt(
  action: () => Promise<SourceSyncResult>,
  summarize: (result: SourceSyncResult) => SyncReceipt,
  failure: string,
): Promise<SyncReceipt> {
  try {
    return summarize(await action());
  } catch (error) {
    return { text: extractErrorMessage(error, failure), failed: true };
  }
}
