# 技能分发的预演与执行收为后端分发计划

- 日期：2026-12-12
- 状态：生效中
- 来源：2026-12-11 架构评审第 1 号候选（预演在 Go、执行循环在前端弹窗、快照经 wire 回填；界面真实走的回填路径在后端零测试）
- 前置：[技能分发改为路径优先](2026-12-04-skill-path-first-sync.md)——本记录修订其第 2 节的同名判重与第 5 节的执行编排；双入口、冲突处置、部分成功语义不变

## 背景

「预演 → 确认 → 执行 → 回执」被拆在两处：预演与执行原语在 Go，逐路径 / 逐来源的循环、冲突聚合、回执收集在两个弹窗里。由此产生三个问题：

1. 来源更新预演按名字集合算新增 / 移除 / 刷新计数，执行按相对路径集合收敛——两套算术没有共享函数，「看到的就是将要发生的」只靠约定。
2. 预演产出的 `sourceRoot + skills` 快照由前端原样回填给执行命令，后端为信任这份回填另写了校验；全部 Go 测试里没有一条走过这条回填路径。
3. 路径侧的跨来源同名判重只在前端，后端不校验。

## 结论

### 1. 分发计划是预演与执行的唯一计算

- 一次技能分发批量动作的内容在后端算成一份**分发计划**：对哪些「技能路径 × 技能源」收敛到哪个技能集合，以及每一项的预判结果（新增、移除、刷新、冲突、跳过）。术语见 GLOSSARY「分发计划」。
- 预演与执行调用同一个计算：预演把计划呈现出来，执行照计划落盘。来源更新与路径侧「管理技能」各自产出一份计划，不跨 skills / MCP 做泛型引擎。
- 来源更新的期望集合 = 扫描到的 matched 集合；路径侧的期望集合 = 用户在该来源区块的勾选相对路径。

### 2. 无状态，执行不拉取

- 计划不保存在后端，也不经前端回填。执行命令收到入参后重新算一遍计划再落盘。
- 执行阶段只扫描本地目录（本地来源的根目录、git 来源的缓存目录），不 fetch / clone。预演与执行扫描的是同一份本地缓存；`sourceRoot` / `skills` 快照回填与 `validateSyncSnapshotRoot` 随之删除。（2026-12-29 修订：git 缓存不再在预演时按 24 小时策略后台刷新，改为进入 Skills 顶层页全局拉取；见 [Skills 来源统一改为入口检查的全局浅克隆拉取](2026-12-29-skills-source-global-fetch.md)。）
- 来源的本地内容必须可读，否则预演与执行都报错、整份拒绝。扫描对读不到的根目录返回空集合，放行的话计划会把该来源已装的链接全判成净移除——快照时代由快照根目录校验挡住这件事，执行不拉取之后由计划自己挡。本地来源目录被删因此从「预演出一份全净移除的计划」变成报错，落到弹窗既有的「仅可移除」降级态。
- 预演与执行之间的盘面漂移不设重试：执行时新出现冲突的单元，来源侧按跳过回执、路径侧按失败回执，都带原因；用户重新发起即可。

### 3. 命令面

新增：

- `update_source_associated`：来源更新的执行，只收来源 id，一次返回逐路径回执。
- `preview_skill_path_changes`：路径侧预演，收「路径 + 各改动来源的勾选相对路径」，返回冲突与计划校验结果。
- `apply_skill_path_changes`：路径侧执行，收同样的输入再加「哪些来源确认覆盖」，一次返回逐来源回执。
- 回执是分发计划里一个单元（技能路径 × 技能源）一条：`status`（applied / skipped / failed）、没执行成的原因 `reason`、挡住落点的冲突明细、落盘的条目。两条入口共用同一种回执。

保留：

- `preview_source_associated_update`：去掉只服务于回填的 `sourceRoot` 与 `skills` 两个字段。
- `get_sync_skill_options`：去掉 `sourceRoot` 字段。

删除：

- `sync_source_to_paths`、`preview_source_sync_conflicts`。收敛原语（先清掉本来源在该路径上的链接，再按期望集合装回）收为包内私有函数，只被分发计划的执行调用，不留死接口；`SourceSyncInput` 退出 wire。

### 4. 冲突处置不变

- 来源更新：有冲突的路径整条跳过、不询问；别名路径跳过并给 warning。
- 路径侧：点「应用更改」后后端先出计划，有冲突才弹一次聚合确认；取消则全部不执行，确认后只有冲突的来源整段覆盖。

### 5. 同名竞争由计划校验

- 同一份计划里，同一条技能路径上不能有两个单元竞争同一个落点（按技能名大小写不敏感判定，含同来源不同相对路径的同名）。违反则整份计划拒绝，并列出同名的技能与来源，不执行任何单元。
- 两条入口的计划都过这道校验。来源侧原有的「来源内有同名技能，批量更新会按相对路径顺序后者覆盖前者」警告随之取消：来源里出现两个相对路径不同的同名 matched 技能时，预演与执行同样整份拒绝。
- 前端删除本地判重与按钮禁用；点「应用更改」时把后端返回的清单显示在按钮旁，文案不变。代价是失去勾选时的即时提示。
- 路径侧输入里同一来源出现两次（`来源重复`）同样整份拒绝：后一个单元会把前一个刚装好的链接当成「不再要」清掉，两条回执却都报成功。前端每个来源只提交一个区块，碰不到这条；它守的是命令面。

### 6. 整批一次返回，不加锁

- 执行一次跑完整批、一次性返回全部回执；弹窗在执行期间只有忙碌态，回执列表在结束时整体出现。失败的单元不中断其余单元；路径侧失败的来源保持未应用，可单独重试。
- 整批执行不引入新的锁：开始时读一次配置快照，批内串行，链接手术照旧在 store 锁外。

## 明确不做

- 来源侧的三个移除动作（全部 / 按路径 / 按链接）不纳入，仍走 `remove_source_sync` 与 `remove_skill_path_entry`。
- 不为路径侧动作新增术语，仍称「路径侧『管理技能』」。
- 不做服务端计划句柄，不做跨 skills / MCP 的泛型同步引擎。

## 影响面

- `internal/workspace`：新增 `skill_distribution.go`，承载分发计划的单元、同名竞争校验、执行与回执；`source_associated.go` 的预演改由计划呈现，新增来源更新的执行；`SyncSourceToPathsInner` / `PreviewSourceSyncConflictsInner` / `syncSelection` / `sourceSyncSnapshot` / `validateSyncSnapshotRoot` / `syncSkillOptionToDiscovered` 删除；`service.go` 命令面增删；`types.go` DTO 增删。
- 前端 workspace 域：`SourceAssociatedDialog` 与 `SkillPathManageDialog` 的应用循环改为单次调用与回执渲染；`api.ts` 增删 wrapper；`skillPathManage.ts` 删除 `collectDuplicateSkillNames`、新增计划入参组装；`syncAssociations.ts` 删除 `syncApplyReceipt`、新增 `distributionReceipt`。
- `GLOSSARY`：新增「分发计划」。
- `remove_source_sync` 的返回类型 `SourceSyncResult` 收成只含 `removed`：`applied` / `warnings` 只被旧同步原语写过，移除动作一直填空，随原语一起删除。移除动作本身不变。
- [Skills 同步逻辑](../context/2026-09-06-skills-sync-logic.md)：第 3、4.2、4.3、5、5.2、5.5、7 节描述的编排随之改写，与代码同批。
- bindings 面有增删，需重生成。

## 测试

保留不动：安装面 8 条；移除链路 8 条；拉取取消 1 条；前端 `skillPathManage.test.ts` 中与判重无关的用例、`settleReceipt` / `syncRemoveReceipt` 的用例。

搬到新接口（`skill_distribution_test.go`）：

- `TestPreviewSourceAssociatedUpdateSkipsConflictsAndAliases` 并入 `TestSourceUpdateSkipsConflictsAndAliases`，同时断言执行。
- `TestGrokbuildSkillLinkLifecycle` 改经路径侧的预演 + 执行重写，不在私有原语上留副本。

删除：`syncApplyReceipt` 及其用例；`collectDuplicateSkillNames` 及其用例。

新增，都打在分发计划的接口上：

1. 预演计数 = 执行结果：`TestSourceUpdatePreviewCountsMatchExecution`、`TestPathChangesPreviewCountsMatchExecution`（写入数 = 新增 + 刷新，移除数 = 净移除 + 刷新）。
2. 来源更新：冲突与别名路径跳过，其余路径照常：`TestSourceUpdateSkipsConflictsAndAliases`。
3. 来源更新：某路径失败不中断其余路径，回执标失败：`TestSourceUpdateFailedPathDoesNotStopOthers`。
4. 路径侧预演：冲突按来源聚合；同名竞争整份拒绝并列出：`TestPathChangesPreviewAggregatesConflictsPerSource`、`TestPathChangesRejectInvalidPlans`。
5. 路径侧执行：未确认覆盖的来源有冲突则该来源失败、其余照常；确认覆盖的来源整段覆盖：`TestPathChangesApplyRespectsOverwriteConfirmation`。
6. 执行不拉取：git 来源缓存标记过期时仍用现有缓存，`reins-last-fetch` 不被改写：`TestSourceUpdateExecutionDoesNotFetch`。
7. 随实施补上的守卫：来源本地内容不可读时整份拒绝（`TestSourceUpdateRejectsUnreadableSourceContent`）、来源侧同名竞争整份拒绝（`TestSourceUpdateRejectsCompetingSkillNames`）、别名路径拒绝路径侧预演与执行（`TestPathChangesRejectAliasPath`）。

第 3 条的落盘失败无法跨平台稳定复现（只有权限、占用这类来源），单元落盘经包级变量 `convergeSkillPath` 这一个出口，测试用它注入失败；生产代码里它是收敛原语的直接引用。

验收：`gofmt` → `go vet ./...` → `go test ./internal/...` → `pnpm check` → `pnpm test` → `task build`。
