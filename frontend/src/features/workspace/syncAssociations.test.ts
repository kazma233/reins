import { describe, expect, it } from "vitest";
import {
  SkillDistributionStatus,
  SkillLinkState,
  SourceAssociatedSkipReason,
  type SkillDistributionReceipt,
  type SkillSyncItem,
  type SourceSyncConflict,
} from "./types";
import {
  appliedDistribution,
  distributionFailure,
  distributionReceipt,
  skillLinkStateInfo,
} from "./syncAssociations";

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

  it("builds the row-level result summary for an applied unit, omitting zero counts", () => {
    expect(appliedDistribution(makeUnit({ removed: [item, item], applied: [item] }))).toEqual({
      removed: 2,
      applied: 1,
      summary: "移除 2 个旧链接 · 写入/刷新 1 个链接",
    });
    expect(appliedDistribution(makeUnit({ removed: [], applied: [item] }))).toEqual({
      removed: 0,
      applied: 1,
      summary: "写入/刷新 1 个链接",
    });
    expect(appliedDistribution(makeUnit({ removed: [item], applied: [] }))).toEqual({
      removed: 1,
      applied: 0,
      summary: "移除 1 个旧链接",
    });
    expect(appliedDistribution(makeUnit({ removed: null, applied: null }))).toEqual({
      removed: 0,
      applied: 0,
      summary: "没有链接变化",
    });
  });

  it("only reports applied units as row-level success", () => {
    expect(
      appliedDistribution(
        makeUnit({ status: SkillDistributionStatus.SkillDistributionSkipped, reason: "落点已有其它内容，未更新。" }),
      ),
    ).toBeNull();
    expect(
      appliedDistribution(
        makeUnit({ status: SkillDistributionStatus.SkillDistributionFailed, reason: "磁盘已满" }),
      ),
    ).toBeNull();
  });

  it("returns row-level failure labels and text for non-applied units", () => {
    expect(
      distributionFailure(makeUnit({}), { skipped: "已跳过", failed: "应用失败" }),
    ).toBeNull();
    expect(
      distributionFailure(
        makeUnit({
          status: SkillDistributionStatus.SkillDistributionSkipped,
          reason: "落点已有其它内容，未更新。",
        }),
        { skipped: "已跳过", failed: "应用失败" },
      ),
    ).toEqual({
      label: "已跳过",
      text: "落点已有其它内容，未更新。",
    });
    expect(
      distributionFailure(
        makeUnit({ status: SkillDistributionStatus.SkillDistributionFailed, reason: "磁盘已满" }),
        { skipped: "已跳过", failed: "应用失败" },
      ),
    ).toEqual({
      label: "应用失败",
      text: "磁盘已满",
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
});
