# 链接解析规范化一次：枚举出口保证，消费方不再重规范化

- 日期：2026-12-25
- 状态：生效中
- 来源：workspace 读取性能分析（见 [2026-12-25-workspace-state-single-scan](2026-12-25-workspace-state-single-scan.md) 背景）的第 3 项优化方向，用户指定执行
- 关联：[2026-12-25-workspace-state-single-scan](2026-12-25-workspace-state-single-scan.md)

## 背景

`readDirectoryLinkTarget`（软链接与 junction 两个分支）成功时产出 canonicalize 后的路径；失败（断链，目标不存在）时回落**未规范化的原拼写**。这一契约缺口迫使每个消费方各自再 `normalizeLinkPath` 一次防身：`classifySkillLink`、`linksIntoSource` 对每条已解析链接重复做一次完整的 `EvalSymlinks`（Windows 上每次 ≈0.4ms；一次全量扫描 218 条链接约白付 90ms，写操作流程同样在付）。

## 结论

1. 「解析出的链接目标已规范化」的保证落在**枚举出口**：`enumerateLinks` 产出 `enumeratedLink.resolved` 前，canonicalize 成功的原样保留；失败（断链回退原拼写）才走 `normalizeLinkPath` 的逐级祖先回退。实现上由 `paths.go` 新增的 `resolveDirectoryLink` 核心给出「目标 + 是否已 canonicalize」，`readDirectoryLinkTarget` 保持「断链回落原拼写」的对外契约不变（既有用例 `TestReadDirectoryLinkTargetKeepsMissingSymlinkTargetOnUnix` 与 junction 等价用例不动）。
2. 消费方删除各自的重复规范化：`classifySkillLink` 不再 `normalizeLinkPath(sourcePath)`，`linksIntoSource` 不再 `normalizeLinkPath(resolved)`。活跃链接（绝大多数）从每条两次 `EvalSymlinks` 降为一次；断链链接的总成本不变（回退规范化从分类点移到枚举点，只做一次）。
3. `skillInstall.linkState` 保留自身的 `normalizeLinkPath`：它的输入有一条 `resolveSymlinkTargetPathNoCanonicalize` 分支（刻意保留原拼写），不能假定已规范化。
4. 来源根与安装面的规范化（`buildSkillLinkSources`、`newSkillInstall`、`normalizeOwnDir`）不在本决策范围：它们按条目/按来源执行，量级不构成热点。
5. 可观察行为除一处外不变：卸载/分发回执里断链链接的 `sourcePath` 拼写由原拼写变为「已存在祖先的规范化拼写 + 缺失段」——与分类、匹配、展示（关联列表的 SourcePath 本就展示规范化值）同一口径，属修正而非漂移。

## 影响

- `enumerateLinks` 是唯一声明「resolved 已规范化」的出口；新增消费方不得再对 `resolved` 做 `normalizeLinkPath`。
- 实测一次全量扫描（218 条活跃链接）省去 218 次 `EvalSymlinks`（≈90ms）；`GetWorkspaceState` 从 ≈0.7s 进一步下降。
