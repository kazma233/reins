# 反馈信息清理：页面状态优先、应用内通知兜底

- 日期：2026-12-27
- 状态：生效中（2026-12-29 修订：普通通知自动消失从 1 秒改为 3 秒；2026-12-30 修订：`shared.Notifier` 改用 NSGo `base/toast` 自建浮层，见 [修订说明](#修订说明)）
- 来源：用户需求（按 DESIGN.md 新增的交互反馈原则清理全应用临时提示）

## 原则

1. **页面已展示操作结果时，不再追加提示**：列表刷新、条目增删、属性变化等持久状态已表达结果的，成功/完成/已同步等文案、徽标与结果句一律去掉。
2. **加载态优先绑定到关联元素**：按钮 Busy、行/卡片/单元格加载占位、骨架、进度条等与内容绑定的加载表现优先；不另开状态条或耗时文字。
3. **无法归属时使用应用内通知**：操作结果类错误与警告使用应用内通知，错误与警告均常驻直到手动关闭；其他无法归属的临时通知展示 3 秒后自动消失。预览/后台重读等派生警告跟随数据状态：预览/数据变空或弹窗关闭时关闭同 ID 通知，文本未变不重复触发；确认阶段域入口返回的 mutation warnings 与预览 warnings 合并去重后发通知。所有通知按 NSGo 默认 alert 语义可被读屏。
4. **不预留临时信息展示位**：界面不再保留结果槽位、底部结果栏、弹窗内固定错误/结果位、逐对象结果标记或批量结果列表。

## 决策范围

- **保留原位**：字段校验错误（FieldError）、表单字段/保存错误（含提供商添加/更新保存失败的 `provider-form-error`）、预览错误、区域加载失败（LoadError + 重试）、阻断/禁用原因。这类信息归属明确且需要用户就地修正或重试。
- **改为应用内通知**：同步/应用/删除/移除/导入/更新/清缓存等操作结果错误与警告、弹窗确认动作失败、工具默认设置保存失败/警告、逐对象/批量失败汇总。错误与警告常驻手动关闭；操作成功等普通临时信息 3 秒后自动消失（如来源更新成功/汇总）。确认成功时域入口返回的 `ProviderMutationResult.Warnings` 与预览 warnings 合并去重后发对应警告通知。
- **移除临时结果位**：提供商列表同步结果徽标、工作区 busyPill、会话列表顶部状态条、所有“已用时”数字、MCP 同步矩阵逐格结果标记与底部结果句、来源关联行结果、技能管理来源行失败结果、批量导入结果列表、关于页清空缓存成功文本。
- **共享实现**：`internal/ui/shared.Notifier` 基于 NSGo `base/toast`（`Manager`/`Stack`/`Toast`）自建通知卡片与浮层，根视图只挂载一个通知浮层（feature 构造显式注入共享 notifier；feature 测试自建并在页面内挂载同构浮层）；错误与警告常驻手动关闭，普通通知使用 `3*time.Second` 自动消失，通知带关闭按钮与可访问名称；`Dismiss(id)` 供数据状态清理派生通知；所有通知为 alert 语义；通知卡片最大宽 520pt、正文最大高 220pt 并可在卡片内滚动；通知浮层为 `Topmost` overlay，始终位于 Modal/弹窗之上；按钮忙碌态通过 `shared.BusyButtonMinWidth` 保留宽度。

## 修订说明

- 2026-12-29：普通通知（`Info`/`Success`）自动消失时间从 1 秒改为 3 秒（`shared.notifyAutoDismiss`），与 Skills 来源拉取成功/汇总通知对齐；错误与警告仍常驻手动关闭。
- 2026-12-30：`shared.Notifier` 从封装 `ui.Toaster`/`ui.Toasts` 改为基于 NSGo `base/toast` 自建卡片与浮层，支持最大宽 520pt、正文最大高 220pt 滚动、Topmost 盖在 Modal 之上；错误/警告常驻、普通通知 3 秒、同 ID 替换重新计时、Esc 关闭最新等语义不变（见 [2026-12-30 决策](2026-12-30-workspace-source-tabs-and-agent-binding.md) §6）。

## 影响面

- `internal/ui/shared`：新增 Notifier 及应用内通知测试；ResultBadge 不再用于生产界面。
- `internal/ui/app`、`providers`、`workspace`：操作结果改通知、移除临时结果位与多余加载文案。
- `internal/ui/sessions`、`usage`：移除“已用时”与列表顶部加载状态条；刷新按钮承担加载 Busy。
- 文档：`AGENTS.md`、`DESIGN.md`、`docs/features/*`、`docs/context/bdd-*.md`、`docs/context/ui-design-language.md`、`docs/architecture.md`、`docs/context/nsgo-parity-matrix.md`、`docs/runbooks/nsgo-development.md`。

## 取代关系

- 取代 [2026-10-08-inline-feedback-over-toast.md](2026-10-08-inline-feedback-over-toast.md) 中“完全无全局通知/结果就地常驻对象槽位”的口径；字段/加载错误保留原位不变。
- 取代 [2026-12-26-reasoning-level-warning-on-apply.md](2026-12-26-reasoning-level-warning-on-apply.md) 中“弹窗/工具卡片内黄色列表就地显示 warnings/错误”的落点口径；降档/跳过与不阻断规则不变。
