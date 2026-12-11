# 来源 git 拉取支持协作式取消

- 日期：2026-11-03
- 状态：生效中

## 背景

「同步来源」弹窗在 git 来源上的两类操作会发起网络 git 拉取且原先无法中断：

1. 打开弹窗读列表（`get_sync_skill_options` → 缓存过期时 fetch/clone）；
2. 强制拉取（`refresh_git_skill_source`，Force）。

网络慢或不可达时弹窗被 busy 锁死（close-disabled），用户没有任何出路。本地操作（同步/移除/冲突预演的软链接操作）通常毫秒级完成，明确不做取消——取消机制只覆盖网络拉取。

## 机制

- **单槽取消标记**（`state/skill_source_fetch.rs`）：`begin()` 在每次拉取命令开头换新标记并返回 `CancelCheck`，`cancel_skill_source_fetch` command 置位当前标记。UI 由 busy 串行保证同时最多一个网络拉取；被换下的旧拉取自然不可取消，没有在途拉取时 cancel 是无害空操作。
- **子进程边界取消**（`workspace/mod.rs::run_command`）：从 `Command::output()` 改为 spawn + 排空线程读管道（防输出塞满缓冲区死锁）+ 50ms 轮询；先查取消再 `try_wait`，取消时 kill 子进程并以 `Cancelled` 错误返回。stdio 与 `output()` 对齐（stdin 关闭，git 不会停下等凭据输入）。
- **错误识别**：`Cancelled` 是裸错误类型（`support/cancel.rs`），中间层 `?` 透传（含 context 包装后仍可 `is::<Cancelled>()` 识别），只有决定「取消之后怎么办」的层做识别，不做字符串匹配。

## 取消语义

| 场景 | 行为 |
| --- | --- |
| 已有缓存，刷新被取消 | 退回现有缓存（哪怕过期）正常返回数据；marker 不回写（下次仍会重试远端）。本地缓存数据是真实的，只是可能落后。 |
| 首次 clone 被取消（无缓存） | 清理半成品目录（否则残留 `.git` 会让下次把半成品当已有仓库去 fetch），报 `Cancelled`；`refresh_git_skill_source` 捕获后如实返回 `cancelled=true`，不当成功上报。 |
| 拉取刚好在取消瞬间完成 | 按已取消处理且不写 marker——调用方靠它跳过「已拉取」的收尾上报。 |

## UX（用户指定口径）

（2026-12-05 修订，用户指定：旧 `SourceSyncDialog` 已随 [路径优先同步](2026-12-04-skill-path-first-sync.md) 删除，拉取从「打开弹窗即拉取」变成按需拉取，取消口径随之改写。旧口径——拉取在途时关闭按钮保持可点击、点关闭弹二次确认、不做独立的取消拉取按钮——不再适用。）

- 拉取在途时关闭按钮禁用，出路是拉取状态旁的独立「取消拉取」按钮。点击后调用取消命令：已有缓存的 git 来源退回缓存照常给出结果；首次克隆被取消时没有缓存可用，路径侧在该来源区块里显示「已取消拉取」并可重试，来源侧更新弹窗显示「已取消拉取，未执行更新」并可内联重试。
- 不再有点关闭触发的二次确认。
- 本地操作（应用、移除）期间关闭按钮维持禁用，这一条不变。

两个弹窗各自的「拉取在途」：

- `SkillPathManageDialog`（路径侧）：某个来源区块的技能读取在途。同一时刻最多一个区块在拉取，其余已展开的来源排队接续。
- `SourceAssociatedDialog`（来源侧）：git 来源的预演在途（缓存过期时自动拉取）与「强制刷新」按钮的强制拉取（`loading`）。（2026-12-11 修订：弹窗打开不再强制拉取，改走 24 小时自动刷新策略，强制拉取收敛到弹窗内「强制刷新」按钮；同日来源侧两弹窗合并为 `SourceAssociatedDialog` 双模式，取消口径不变。）

## 已知限制

- kill 只终止 git 父进程；`git-remote-https` 等孙进程依赖管道 EOF 自行退出（毫秒级）。未做进程组 kill（需要平台相关代码），当前规模不值得。
- 半成品清理与残留孙进程存在极小的竞态窗口；清理失败会带上下文如实报错，不静默。
- 导入弹窗（`discover_git_skills`）与批量导入同样走 `clone_git_repo_to_cache`，本次传 `CancelCheck::never()` 暂不参与取消；机制就绪后接入只需 `begin()` + UI 入口。

## 关联

- 契约变更记录见 `../archive/2026-05-22-frontend-backend-contracts.md`（已失效，替代见 `2026-11-19-go-wails3-migration.md`；`refresh_git_skill_source` 返回值、新增 `cancel_skill_source_fetch`）。
- 行为测试：`src-tauri/src/tests/workspace_fetch_cancel.rs`。
