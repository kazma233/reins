# syncAssociations.ts 接口收缩到生产真实入口

- 日期：2026-12-12
- 状态：生效中
- 来源：2026-12-11 架构评审第 12 号候选（接口比实现宽：多数导出只被测试调用）
- 前置：[技能分发改为路径优先](2026-12-04-skill-path-first-sync.md)（来源侧旧弹窗已删除，本记录清理其遗留展示函数）；[技能分发的预演与执行收为后端分发计划](2026-12-12-skill-distribution-plan.md)（回执文案仍在此模块拼装）

## 背景

评审时的口径是「10 个导出只有 4 个有人用」。卡 1（分发计划收后端）又删了 `syncApplyReceipt`、新增 `distributionReceipt`，现状是 12 个导出、5 个有生产调用方（`skillLinkStateInfo`、`SyncReceipt`、`distributionReceipt`、`syncRemoveReceipt`、`settleReceipt`）。其余六个函数（`skillLinkSourceLabel`、`buildSkillLinkSourceLabels`、`hasUnmanagedSkillLinks`、`hasCurrentSourceSkillLinks`、`skillLinkSourcePath`、`pendingSkillLinkCleanupCount`）的调用方只有测试自己——它们是 2026-12-04 删除的来源侧旧弹窗（`SourceSyncDialog` / `useSourceSync`）时代的展示与统计遗留；报告列出的另三个零引用类型（`SkillSourceFilter` 等）已在此前的变动中消失。

模块接口看起来比真实的大一倍：新读者要读完 12 个导出才能确认哪半是活的，测试守着六个没有生产调用方的函数，覆盖信号是假的。

## 结论

- `syncAssociations.ts` 只保留生产真实入口：`skillLinkStateInfo`（含回执文案映射表）、`SyncReceipt`、`distributionReceipt`、`syncRemoveReceipt`、`settleReceipt`。
- 删除上述六个死函数与只被 `buildSkillLinkSourceLabels` 使用的私有 `gitOwnerRepo`；`SkillLinkStateInfo` 类型退为模块内部（`skillLinkStateInfo` 的返回类型仍需要它）。
- `skillPathManage.test.ts` 已覆盖的 `pendingCleanup` 语义（已排除 / 源已缺失算待清理）不因删除丢失：`skillLinkStateInfo` 的用例按状态断言该字段。
- 展示层日后需要「来源标签 / 相对路径展示」时，从消费方现场重建，不提前在本模块预留。

## 明确不做

- 不合并两个弹窗（路径侧 / 来源侧）的回执收集循环；`settleReceipt` 仍是来源侧移除流程的在用入口。
- 不为保留函数新增测试；现存「分发回执」四条用例已覆盖它们的可观察行为。

## 影响面

- 前端 workspace 域：`syncAssociations.ts` 删六个导出与一个私有函数、一个类型退为内部；`syncAssociations.test.ts` 删除对应五条用例与 `makeLink` 夹具。
- 纯前端删除，无 Go、bindings 变化。
