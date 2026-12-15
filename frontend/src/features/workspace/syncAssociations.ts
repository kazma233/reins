import {
  SkillDistributionStatus,
  SkillLinkState,
  type SkillDistributionReceipt,
  type SkillLinkAssociation,
} from "./types";

type SkillLinkStateInfo = {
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

// 分发命令的回执：一句话文案加成败。路径侧按来源拼这条文案；来源侧用它的
// 失败说明回写对应路径行。
export type SyncReceipt = {
  text: string;
  failed: boolean;
};

// 分发计划的单元回执：applied 是成功；skipped / failed 都是「没执行成」，按
// 失败呈现，原因取后端那一句，冲突明细跟在后面。
export function distributionReceipt(receipt: SkillDistributionReceipt): SyncReceipt {
  if (receipt.status === SkillDistributionStatus.SkillDistributionApplied) {
    const { removed, applied } = distributionCounts(receipt);
    return {
      text: `移除 ${removed} 个旧链接，写入/刷新 ${applied} 个链接。`,
      failed: false,
    };
  }
  const conflicts = (receipt.conflicts ?? []).map(
    (conflict) => `${conflict.skillName}（${conflict.detail}）`,
  );
  const text =
    conflicts.length > 0 ? `${receipt.reason}冲突：${conflicts.join("、")}。` : receipt.reason;
  return { text, failed: true };
}

function distributionCounts(receipt: SkillDistributionReceipt): { removed: number; applied: number } {
  return {
    removed: (receipt.removed ?? []).length,
    applied: (receipt.applied ?? []).length,
  };
}

export type AppliedDistribution = {
  removed: number;
  applied: number;
  summary: string;
};

export type DistributionFailure = {
  label: string;
  text: string;
};

// 来源侧更新成功的行内结果：结果挂在对应路径行上。
export function appliedDistribution(
  receipt: SkillDistributionReceipt,
): AppliedDistribution | null {
  if (receipt.status !== SkillDistributionStatus.SkillDistributionApplied) return null;
  const counts = distributionCounts(receipt);
  const parts: string[] = [];
  if (counts.removed > 0) parts.push(`移除 ${counts.removed} 个旧链接`);
  if (counts.applied > 0) parts.push(`写入/刷新 ${counts.applied} 个链接`);
  return {
    ...counts,
    summary: parts.length > 0 ? parts.join(" · ") : "没有链接变化",
  };
}

// 分发计划里没执行成的单元：按状态给标签，原因文案沿用回执拼法，供对应
// 条目行直接展示；成功单元返回 null，由界面自身状态表达。
export function distributionFailure(
  receipt: SkillDistributionReceipt,
  labels: { skipped: string; failed: string },
): DistributionFailure | null {
  if (receipt.status === SkillDistributionStatus.SkillDistributionApplied) return null;
  return {
    label:
      receipt.status === SkillDistributionStatus.SkillDistributionSkipped
        ? labels.skipped
        : labels.failed,
    text: distributionReceipt(receipt).text,
  };
}
