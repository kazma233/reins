# Skills 来源统一改为入口检查的全局浅克隆拉取

- 日期：2026-12-29
- 状态：生效中
- 取代：[来源 git 拉取支持协作式取消](2026-11-03-skill-source-fetch-cancellation.md)（取消能力与按需拉取全部移除）；并修订 [路径优先同步](2026-12-04-skill-path-first-sync.md) 与 [技能分发的预演与执行收为后端分发计划](2026-12-12-skill-distribution-plan.md) 中「24 小时读取前自动刷新」「预演后后台拉取」的旧口径

## 背景

此前 git 来源的刷新散落在各条使用路径上：路径侧展开来源、管理关联预演/更新、来源编辑预览等都可能触发或要求拉取，并带 24 小时缓存新鲜度、取消槽与「强制刷新」控件。结果是同一条来源在多个弹窗里各自判断新鲜度、互相抢拉取，使用路径不再能只读本地缓存。

用户指定：所有 git 来源只在进入 Skills 顶层页时做一次全局检查，并在来源子页提供显式的全局/单来源更新入口；其余使用路径一律只读本地缓存。

## 结论

### 1. 进入 Skills 顶层页检查全局 12 小时时间

- 全局上次拉取时间保存在 `<appDir>/git/reins-last-fetch`（内容 `skills`，mtime 即时间），由 `GetWorkspaceState` 以 `skillSourcesLastFetchedAt` 返回。
- 进入 Skills 顶层页（不是 MCP 顶层页）首次加载 workspace state 成功后，若配置存在 git 来源且从未拉取、距上次达到 12 小时或系统时间回退，则后台调用 `SyncSkillSources(force=false)`。同一页面会话只检查一次。
- `SyncSkillSourcesInner` 对所有 git 来源按配置顺序逐个浅克隆；单个来源失败继续其余来源；无论部分失败还是全部失败都刷新全局时间标记（失败来源保留旧缓存）。没有 git 来源时返回 `refreshed=false` 且不写标记。
- 所有 git 浅克隆与缓存清理在 `WorkspaceService` 内串行：全局 `SyncSkillSources`、`DiscoverGitSkills(refresh=true)`、`ImportBatchGitSkills`、涉及 git 来源的 `DeleteSkillSource(s)` / `UpdateSkillSource` 走 `skillSyncMu`，`force=false` 在锁内重新检查是否到期，重复的自动检查不重复拉取；单来源 `RefreshGitSkillSource` 不占 `skillSyncMu`，缓存替换/删除按仓库缓存目录分别加锁，同一仓库串行、不同来源互不阻塞。本地来源不接触 git 缓存，其更新/删除不参与该锁，全局拉取期间仍可正常编辑、保存与删除。

### 2. 浅克隆替换缓存

- 每个 git 来源按要求 ref 执行 `git clone --depth 1 [--branch <ref>]` 到缓存父目录下的临时目录；成功后先写来源标记 `<cache>/.git/reins-last-fetch`（内容 ref，mtime 为来源拉取时间），再把旧缓存移到备份目录、把临时目录换到缓存路径，最后删除备份。
- 克隆或标记写入失败时清理临时目录并保留旧缓存；替换阶段失败时尽力把备份换回缓存。
- 单来源 `RefreshGitSkillSource(sourceID)` 只浅克隆该来源，不更新全局时间标记，不影响其他来源。

### 3. 全局按钮与单来源按钮

- 技能来源子页页头右侧放全局次按钮「全部拉取」（`skills-sync-sources`，调用 `SyncSkillSources(force=true)`；busy 时「拉取中...」）与全局上次拉取时间文本（`skills-sources-last-fetched`，「上次拉取：<时间/尚未拉取>」）。
- 每个 git 来源行操作列放「更新」按钮（`source-force-update-N`，仅该来源；busy 时只显示转圈，不显示忙碌文案、不额外预留宽度）。失败后按钮转警告色（警告色文字 + 边框）并用 Tooltip 显示错误原因；重试成功清除该来源错误。local 来源没有更新按钮。
- 全局拉取期间只禁用 Git 来源管理操作：Git 来源编辑（标题按钮/整行点击）、Git 来源删除（编辑弹窗与问题条目删除按钮/确认按钮）、全部更新按钮；本地来源仍可正常编辑、保存与删除。单来源更新期间只禁用该来源自身的编辑/删除确认/更新按钮，其他 Git 来源与本地来源的操作不受影响；管理关联及其「开始更新」、新增来源、导出 JSON、刷新等不被拉取锁定。
- 拉取完成后恢复操作并给出汇总通知：全部成功发 3 秒成功通知；存在失败时发常驻警告通知（成功数/失败数按启动时的来源数快照计算，与逐来源错误行）；命令级错误发常驻错误通知，下一次非错误返回（含 `refreshed=false`）清掉旧命令级错误。
- 来源被删除/改名后，重读状态时清掉已不存在来源的旧错误，避免首页警告边框无对应行可展示。

### 4. 失败状态作用域与首页边框

- 全局/单来源失败状态与拉取忙碌态挂在 Skills 顶层页的 `workspaceVM`：首页 ↔ 技能来源子页切换保留；离开 Skills 顶层页（切到其他模式或重新进入）随 VM 销毁清空；自动检查的 12 小时到期判断使用 `cx.Now()`（可测试时钟）。
- 首页「管理来源」按钮是外层状态入口：后台拉取中画四边五颜六色彩虹 conic 渐变虚线跑马灯边框（固定装饰色契约，不随主题变化；连续彩色线条按圆角矩形周长分段绘制，颜色相位沿周长匀速滚动，reduced motion 时静态彩虹边框）；拉取结束仍有错误时画警告色实线边框；正常无边框装饰。Canvas 装饰不接收指针事件，不影响按钮点击与焦点；动画相位在面板 scope 只创建一次，Dynamic 重算不重建动画。

### 5. 其余使用路径只读本地缓存

- 以下路径只读本地缓存，不检查新鲜度、不 fetch/clone、不提供取消或强制刷新：
  - 路径侧「管理技能」`GetSyncSkillOptions`；
  - 来源侧「管理关联」`PreviewSourceAssociatedUpdate`/`PreviewSourceAssociatedRemoval`/`UpdateSourceAssociated`；
  - 来源编辑弹窗预览 `DiscoverGitSkills(..., refresh=false)`。
- 新增加 Git 来源时拉取一次保证缓存存在：导入弹窗扫描调用 `DiscoverGitSkills(..., refresh=true)`；批量导入 `ImportBatchGitSkills` 对每个来源浅克隆。编辑来源预览仍传 `refresh=false`。
- 删除 `CancelSkillSourceFetch`、`SkillSourceFetchCancelState`、`SkillSourceCacheState`、`SkillSourceRefreshResult`、`SourceAssociatedUpdatePreview.CacheState` 以及全部 `source-associated-pull` / 取消拉取 UI 与测试；管理关联预演失败而移除预演成功仍按既有降级为仅可移除处理。

## 明确不做

- 不提供取消拉取/取消全局拉取入口；网络中途离开页面只丢弃结果，不中断后台命令。
- 不把全局拉取阻塞在页面加载上；自动检查完全后台执行。
- 不改变「分发执行只扫本地缓存、不拉取」的原则。

## 影响面

- `internal/workspace`：`skills.go` 新增浅克隆替换、全局标记与 `SyncSkillSources`、`RefreshGitSkillSource`；`DiscoverGitSkills` 增加 `refresh` 参数；删除刷新取消槽、旧 24 小时缓存新鲜度与 `updateGitCache`；`source_associated.go` 只读本地缓存；`service.go` 增删命令面；`types.go` 新增 `SkillSourcesLastFetchedAt`、`SkillSourceSyncResult/Failure` 并删除旧缓存/刷新/取消类型。
- `internal/ui/workspace`：`state.go` 增加全局/单来源忙碌态与来源错误状态、自动检查与汇总通知；`skills_panel.go` 增加来源子页页头全局拉取/时间、来源行更新与警告态、首页管理来源边框；`ui_helpers.go` 增加 Canvas 活动边框；`source_associated_dialog.go` / `skill_manage_dialog.go` 删除拉取/取消/新鲜度状态与按钮；`skill_preview.go` / 导入/编辑弹窗区分 refresh 标志。
- `internal/ui/app`：`WorkspaceService` 构造不再传取消状态。
- 文档：`docs/features/workspace-skills.md`、`docs/context/bdd-workspace-skills.md`、`docs/context/nsgo-parity-matrix.md`、`GLOSSARY.md`、存储/架构与反馈示例同步。

## 测试

- 域：`TestShallowCloneRefreshCreatesShallowCacheAndForceReplaces`、`TestShallowCloneUsesRequestedRef`、`TestSyncSkillSourcesDue12HoursAndFailureRefreshesGlobalTime`、`TestSyncSkillSourcesPartialFailureAndForceGlobal`、`TestRefreshGitSkillSourceOnlyUpdatesItselfAndNotGlobalTime`、`TestSkillSourcesRefreshRespects12HourInterval`、`TestSkillSourcesGlobalMarkerTimestamp`、`TestDiscoverGitSkillsRefreshFlagControlsFetchAndGlobalTime`、`TestGetSyncSkillOptionsReadsLocalCacheOnly`、`TestImportBatchGitSkillsClonesOnceIntoCache`、`TestSourceUpdateExecutionDoesNotFetch`、`TestSourceAssociatedPreviewReadsLocalCacheOnly`。
- UI：`TestSKILLS20SkillsEntryAutoSyncDueAndHomeMarquee`、`TestSKILLS20SkillSyncSkippedWhenNotDueOrNoGitOrMcp`、`TestSKILLS20GlobalSyncLocksSourceManagementFailureAndPersistence`、`TestSKILLS20SyncFailureStateClearsAfterLeavingTopLevelTab`、`TestSKILLS20PerSourceForceUpdateIsolationAndErrorRetry`；既有 `TestSKILLS16SourceAssociatedNoPullAndDegraded` 守护管理关联无拉取/无刷新按钮。
