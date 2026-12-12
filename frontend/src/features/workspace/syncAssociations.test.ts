import { describe, expect, it } from "vitest";
import {
  SkillDistributionStatus,
  SkillLinkState,
  SourceAssociatedSkipReason,
  type SkillDistributionReceipt,
  type SkillSyncItem,
  type SourceSyncConflict,
  type SourceSyncResult,
} from "./types";
import {
  distributionReceipt,
  settleReceipt,
  skillLinkStateInfo,
  syncRemoveReceipt,
} from "./syncAssociations";

function makeResult(removed: SourceSyncResult["removed"] = null): SourceSyncResult {
  return { removed };
}

describe("skill link association presentation", () => {
  it("labels every scanned link state", () => {
    expect(skillLinkStateInfo(SkillLinkState.LinkStateLinked)).toMatchObject({ label: "已装", pendingCleanup: false });
    expect(skillLinkStateInfo(SkillLinkState.LinkStateExcluded)).toMatchObject({ label: "已排除", pendingCleanup: true });
    expect(skillLinkStateInfo(SkillLinkState.LinkStateSourceMissed)).toMatchObject({
      label: "源已缺失",
      pendingCleanup: true,
    });
    expect(skillLinkStateInfo(SkillLinkState.LinkStateUnmanaged)).toMatchObject({
      label: "非受管链接",
      pendingCleanup: false,
    });
  });
});

describe("distribution receipts", () => {
  function makeUnit(overrides: Partial<SkillDistributionReceipt>): SkillDistributionReceipt {
    return {
      pathId: "codex",
      sourceId: "src",
      status: SkillDistributionStatus.SkillDistributionApplied,
      skipReason: SourceAssociatedSkipReason.$zero,
      conflicts: [],
      removed: [],
      applied: [],
      reason: "",
      ...overrides,
    };
  }

  // 回执只数条目个数，不读条目内容。
  const item: SkillSyncItem = {
    skillName: "alpha",
    pathId: "codex",
    sourcePath: "/source/alpha",
    destinationPath: "/codex/alpha",
    action: "apply",
    detail: "",
  };

  it("summarizes an applied unit by item counts, reading absent arrays as empty", () => {
    expect(distributionReceipt(makeUnit({ removed: [item, item], applied: [item] }))).toEqual({
      text: "移除 2 个旧链接，写入/刷新 1 个链接。",
      failed: false,
    });
    expect(distributionReceipt(makeUnit({ removed: null, applied: null }))).toEqual({
      text: "移除 0 个旧链接，写入/刷新 0 个链接。",
      failed: false,
    });
  });

  it("reports skipped and failed units as not applied, with the backend reason", () => {
    const gamma: SourceSyncConflict = {
      skillName: "gamma",
      pathId: "codex",
      sourcePath: "/source/gamma",
      destinationPath: "/codex/gamma",
      existingKind: "目录",
      detail: "当前是同名目录",
    };
    expect(
      distributionReceipt(
        makeUnit({
          status: SkillDistributionStatus.SkillDistributionSkipped,
          skipReason: SourceAssociatedSkipReason.SourceAssociatedSkipConflict,
          reason: "落点已有其它内容，未更新。",
          conflicts: [gamma],
        }),
      ),
    ).toEqual({ text: "落点已有其它内容，未更新。冲突：gamma（当前是同名目录）。", failed: true });
    expect(
      distributionReceipt(
        makeUnit({ status: SkillDistributionStatus.SkillDistributionFailed, reason: "磁盘已满" }),
      ),
    ).toEqual({ text: "磁盘已满", failed: true });
  });

  it("summarizes removal by link count", () => {
    expect(syncRemoveReceipt(makeResult([item, item]))).toEqual({ text: "移除 2 个链接。", failed: false });
  });

  it("turns a rejected command into a failed receipt instead of throwing", async () => {
    await expect(settleReceipt(async () => makeResult([item]), syncRemoveReceipt, "移除失败。")).resolves.toEqual({
      text: "移除 1 个链接。",
      failed: false,
    });
    await expect(
      settleReceipt(async () => {
        throw new Error("盘上没有这条链接");
      }, syncRemoveReceipt, "移除失败。"),
    ).resolves.toEqual({ text: "盘上没有这条链接", failed: true });
    // 拒绝原因里没有任何信息时才用兜底文案。
    await expect(
      settleReceipt(() => Promise.reject(), syncRemoveReceipt, "移除失败。"),
    ).resolves.toEqual({ text: "移除失败。", failed: true });
  });
});
