# 应用壳与关于页（app shell）

- 功能域：`app` + 关于页
- 历史参考（旧 Wails/Vue 前端已于 2026-12-24 删除，仅作背景）：`frontend/src/App.vue`、`frontend/src/app/app-mode.ts`、`frontend/src/app/components/AppModeRail.vue`、`frontend/src/app/components/AboutWorkspace.vue`、`frontend/src/app/api.ts`、`appinfo.go`、`frontend/src/main.ts`、`frontend/src/styles.css`
- BDD：[bdd-app-shell](../context/bdd-app-shell.md)
- 设计参考：[ui-design-language](../context/ui-design-language.md)（允许完全重设计布局/样式，以下为功能契约）

## 1. 目标与边界

应用是单窗口桌面工具，启动后直接进入主界面。负责：

- 一个 1200×800（最小 1200×800）的主窗口，标题 `Reins`，关闭主窗口退出应用（单实例聚焦已有窗口）。
- 主窗口隐藏系统标题栏，顶部使用 40pt 自绘标题栏（`app-titlebar`，整条可拖动窗口，品牌 `Reins` 位于其中）；保留各平台原生窗口按钮：macOS 红绿灯、Windows/Linux 的关闭/最小化/最大化按钮仍由 NSGo 系统层绘制。
- 左侧功能模式栏：**Skills**（skills）、**MCP**（mcp）、**模型配置**（providers）、**历史会话**（sessions）、**会话统计**（usage）五个平级模式；底部固定**关于**入口。
- 应用启动时默认选中「Skills」模式（与旧实现默认进入 workspace 的 skills 面板一致；调整默认模式需更新本文件与 BDD）。
- 模式切换只显示当前模式的页面（不保留多个页面同时可见）；所有模式（含历史会话）离开即卸载并销毁页面状态，返回时重新进入/重载（Skills、MCP、模型配置、历史会话、会话统计、关于）。历史会话页内部在列表↔详情切换时保留列表视图与滚动位置（见 sessions）。Skills 与 MCP 是平级顶层页，不再有「配置与分发」包装页与页内 tab。
- 关于页展示版本号、工具产品名列表、应用说明、强制清空会话缓存的入口与确认流程；布局为单列纯文字排版（不使用任何卡片、信息井或徽标外壳），按「本地缓存」「应用信息」两段自上而下用字号/字重/颜色与段距组织，内容铺满可用页面宽度（不限制最大宽度），最小 1200×800 内不溢出。
- 深浅色跟随系统，无手动切换开关；所有页面共用同一主题/设计令牌（见 shared-ui）。

不做：多窗口、托盘、系统菜单、全局快捷键、菜单/命令面板、引导页、自动更新、分发打包安装器、i18n/语言切换。

## 2. 应用窗口与生命周期

| 项 | 功能要求 | 旧实现/说明 |
|---|---|---|
| 初始尺寸 | 内容 1200×800，最小 1200×800；窗口可调整但不得小于最小尺寸 | NSGo 用 `nsgo.WindowSize(1200,800)` + `WindowConstraints{MinWidth:1200, MinHeight:800}` |
| 标题 | 窗口标题 `Reins` | `nsgo.yaml name`（旧 `WebviewWindowOptions.Title`） |
| 启动 | 初始化文件日志（`logger.Init`）并记录应用启动；构造域运行时状态后打开主窗口 | `main.go` 现有状态：`SessionIndexState`、`WorkspaceConfigStore`、`SkillDiscoveryState`、`ProviderConfigStore` |
| 关闭 | 关闭主窗口即退出应用；无后台驻留/托盘 | 旧 `Mac.ApplicationShouldTerminateAfterLastWindowClosed: true`；NSGo 单窗口默认行为需验证 |
| 单实例 | 重复启动聚焦/激活已有窗口，不启动第二个进程（NSGo 默认单实例通道）；不提供多开 | NSGo 默认单实例行为 |
| 恢复状态 | 重启后不保留上次模式/页面筛选；会话页内部状态只在同一进程内切模式期间保留 | 旧实现切换模式保留 session workspace，其它页重建 |
| 尺寸/标题栏 | 隐藏系统标题栏，使用 40pt 自绘标题栏（`app-titlebar`，`Desktop.WindowDrag` 可拖动，品牌 `Reins` 在标题栏）；保留平台原生窗口按钮（macOS 红绿灯、Windows/Linux 系统最小化/最大化/关闭按钮）；窗口契约由根 `main` 包 `window.go` 的 `MainWindowOptions` 声明（`nsgo.WindowTitleBar(core.TitleBarHidden, 40)`），标题栏内容用 `desktop.TitleBar(cx)` 与 `core.Insets(cx)` 避让按钮区与安全区 | 旧界面使用系统标题栏；NSGo 隐藏标题栏时仍保留原生窗口按钮 |
| WebView/前端资源 | 不再有内嵌前端资源、本地 HTTP 资源服务或 WebView | NSGo 原生视图 |

## 3. 模式栏（AppModeRail）

### 3.1 入口与显示顺序

从上到下主功能区固定顺序：

1. **Skills**（id `skills`，标签「Skills」，图标语义：sparkles，Lucide `sparkles`）
2. **MCP**（id `mcp`，标签「MCP」，图标语义：连接插头/plug，Lucide `plug`）
3. **模型配置**（id `providers`，标签「模型配置」，图标语义：芯片/cpu，旧用 Lucide `cpu`）
4. **历史会话**（id `sessions`，标签「历史会话」，图标语义：历史时钟/会话，Lucide `history`/`message-square`）
5. **会话统计**（id `usage`，标签「会话统计」，图标语义：趋势曲线，旧用 Lucide `trending-up`）

底部固定（与主功能区视觉上分开）：

6. **关于**（id `about`，标签「关于」，图标语义：信息 info，旧用 Lucide `info`）

- 图标语义沿用以上 Lucide 图标（重设计可换同语义图标，但需保持可辨识）；图标与标签共同表达模式，不只用颜色。
- 当前模式按钮为选中态；关于是信息入口但进入关于页后也有选中态（旧实现 `mode === 'about'` 加 `is-active` 与 `aria-current=true`）。
- 选中态使用设计语言中的淡蓝 tint/描边，不用实心蓝铺满（见设计文档）；hover/active 可重设计但需有焦点可见性。
- 模式栏具有无障碍名称（旧 `aria-label="功能切换"`）；每个模式按钮可被键盘/屏幕阅读器识别与激活（Enter/Space），当前项暴露选中/current 语义；图标对屏幕阅读器隐藏（`aria-hidden`），由可见文字承担名称。
- 底部关于按钮固定贴底，不随主模式列表滚动/移动；窗口 1200×800 下全部可见。

### 3.2 模式切换行为

- 点击任一模式按钮立即切换主内容区到对应工作区；模式按钮选中态同步切换。
- 再次点击当前模式不产生重置/重载（旧实现 `changeAppMode` 仍赋值同一模式，Vue 不重建；NSGo 侧同值写入应不触发重置）。
- 切到 Skills/MCP/模型配置/历史会话/会话统计/关于时，进入该页面触发现有加载行为（Skills/MCP 各自读工作区配置/巡检、模型配置读提供商状态、历史会话读来源/列表、会话统计读用量统计、关于读版本号）；从其他模式再回来会重新加载（所有页面在进入时挂载、离开时卸载并销毁页面状态）。
- 历史会话页内部：进入会话详情时列表视图保持挂载并用 `VisibilityHidden` 隐藏（不触发 `DisplayNone` 布局裁剪与滚动偏移重置），返回列表保留列表滚动位置与行视图；离开历史会话模式则销毁页面状态，重进重建并重新加载。
- 加载在途时切换模式：离开后原页面 scope/状态销毁（或请求结果丢弃），不得把旧结果写回新页面；再进入重新发起加载。全局无跨模式请求缓存共享（除业务域内置缓存）。
- 切换不退出应用；关闭主窗口才退出。

## 4. 关于页（About）

### 4.1 展示内容

进入关于页后展示：

- 标题「关于 Reins」。
- 版本号：从 NSGo 应用身份读取 `core.App().Version`（来自 `nsgo.yaml` 的 `version`，当前目标值 `0.3.0`）。读取中/未知时展示占位（旧实现失败显示「未知」，失败不阻塞页面打开）。
- 应用说明文本（语义：本地桌面工具，浏览各 AI 编码工具历史会话、分发 Skills/MCP、管理聚合提供商模型配置并一键应用；可重写文案但不得丢失功能定位）；版本号与说明同在「应用信息」文字段，版本以「版本 <值>」纯文本展示。
- 当前支持的工具产品名列表：来自 `internal/agents` 的 AgentSpec 清单，按清单顺序用 ` / ` 连接（旧实现 `AGENT_IDS.map(id => AGENT_LABELS[id])`；示例当前包含 Codex、Claude Code、OpenCode、Pi、Grok Build、ZCode、DSH、Hermes 等已注册工具）。不得在界面/UI 再维护第二份产品名列表；新增工具自动出现。
- 清缓存区说明：会话列表与会话统计依赖本地缓存加速；怀疑缓存结果不对时可强制清空；下次加载会全量重建，转录多时需等待。
- 「强制清空缓存」按钮（次按钮样式）。

### 4.2 强制清空会话缓存流程

- 点击「强制清空缓存」打开确认弹窗（与 shared-ui ConfirmDialog 同一功能契约）：
  - 标题「强制清空会话缓存？」；eyebrow/类别「缓存清空」；
  - 说明：会清空各来源的目录、摘要与用量缓存，原始会话文件不受影响；下次加载将全量重建，耗时随会话总量增长；
  - 操作：取消（关闭弹窗）+ 确认（执行清空）；
  - 弹窗可 Esc/点击遮罩/关闭按钮关闭；执行中（loading）关闭按钮、取消/确认禁用，且关闭请求被忽略（不能中途关窗）；
  - 取消/关闭不执行清空，不改变状态。
- 确认调用 `session.ClearSessionCaches`（`SessionService.ClearSessionCaches` 语义：连同持久层清空全套会话目录/摘要/用量缓存，下次按需重建；原文件不受影响），UI 显示执行中状态（确认按钮文案处于“清空中...”语义并禁用，loading）。
- 成功：关闭弹窗；发应用内普通成功通知 `about-clear-notice`（文案「缓存已清空，下次加载会话时将全量重建。」，展示 3 秒后自动消失）；页面内不预留成功反馈槽位。
- 失败：弹窗保持打开、确认按钮恢复可重试，取消可关闭；错误通过应用内错误通知 `about-clear-error` 展示（常驻直到手动关闭），弹窗内不预留错误位；不显示成功通知。
- 弹窗关闭/重开不携带旧错误槽位（错误通知按自身生命周期手动关闭）；成功关闭后页面无残留状态。
- 不自动清空缓存、不自动重试；清空不弹二次确认（确认弹窗本身即确认）。
- 清空缓存发生在关于页；会话页/统计页下次加载重新读数据。清空操作进行时离开关于页？旧实现 About 卸载使请求回调不再影响视图（但请求仍由域入口完成）；NSGo 侧需要避免写已销毁 scope 信号（请求结果丢弃，不阻断域操作）。重新进入关于页不继续显示页面内成功提示。

## 5. 错误、空态与加载态

- 关于页版本读取失败不显示整页错误，只展示占位「未知」（或重设计后的等价未知占位），页面其余部分可用。
- 清缓存失败通过应用内错误通知 `about-clear-error` 展示（手动关闭），成功通过 `about-clear-notice` 通知 3 秒自动消失；页面/弹窗不预留临时结果位。
- 模式切换不产生全局错误；各模式页面各自维护加载/错误态（见对应功能文档）；应用内通知浮层挂在根视图，不参与页面布局。
- 关于页工具列表无加载态（同步从 `internal/agents` 读取）。

## 6. 无障碍与键盘

- 模式栏按钮：可 Tab 聚焦，Enter/Space 激活，当前项可被读屏识别（选中/current 状态）；按钮/图标有可访问名称。
- 关于页：按钮/弹窗遵循 shared-ui 的对话框焦点行为（打开时焦点入弹窗、关闭后回触发按钮、Esc 关闭栈顶、Tab 焦点不逃逸）；确认弹窗标题与说明被读屏朗读。
- 清缓存区说明文字与按钮可直接阅读；操作结果错误/成功由应用内通知承载（错误常驻手动关闭、成功 3 秒自动消失），通知文本可读并提供关闭按钮（遵循 NSGo 无障碍 API）。

## 7. 域入口调用与持久化影响

| 动作 | 调用（旧） | NSGo 目标 | 影响 |
|---|---|---|---|
| 读取版本 | `AppInfoService.Version()` | `core.App().Version`（无需调用） | 无 I/O；值来自 `nsgo.yaml` 构建注入 |
| 清空会话缓存 | `SessionService.ClearSessionCaches()` | 直接调用 `internal/session` 域入口 | 删除/清空 `~/.reins/session-summary-cache_v5.db`、`session-rows-cache_v1.db`、`usage-day-cache_v3.db` 对应缓存数据（按域实现，不改文件名/位置）；不删除任何会话原文件 |
| 工具名列表 | `AGENT_IDS`/`AGENT_LABELS`（旧生成 TS） | `internal/agents` 的 AgentSpec 清单 | 只读静态表 |

## 8. 测试与验收

- BDD：[bdd-app-shell](../context/bdd-app-shell.md) 场景 SHELL-01…SHELL-09。
- 需要 `nsgotest` 覆盖：启动默认 Skills 模式、点击切换六个入口/选中态与无障碍当前项（Skills/MCP 顶层页切换互斥挂载）、重复点击不重建、所有页面（含历史会话）离开重进重载且离开时在途请求丢弃、历史会话列表↔详情保持列表滚动与行视图、关于页版本/工具名展示、清缓存确认弹窗取消/确认/加载中禁关/失败走应用内通知可重试/成功关闭并发 3 秒通知、确认弹窗 Esc/焦点/遮罩行为。
- 版本单一来源：`nsgo.yaml version` 与 `core.App().Version`；删除旧 `appinfo.go` 常量及多文件版本守卫（矩阵登记旧 `appinfo_test.go`）。
- 旧前端测试（已随 2026-12-24 清理删除）与 `internal/agents` 的生成一致性守卫退役，由 AgentSpec 清单直接断言兜底；旧 `appinfo.go`/`appinfo_test.go` 标记明确移出。

## 9. 旧界面差异与重设计自由

- 模式栏样式、图标容器、选中态、关于页排版、清缓存区块布局均可完全重构；不要求保留旧 CSS 数值/圆角/尺寸，主题令牌必须使用 `ui-design-language.md` 的口径。
- 弹窗可改用 NSGo `ui.AlertDialog`/`ui.Dialog` 或统一共享封装；确认/取消/错误/加载语义、双向按钮文案语义（确认清空、取消、清空中）不得丢失。
- 不新增自动更新、设置页、语言切换、主题手动开关、快捷键等未要求功能；默认进入 Skills 顶层页；所有模式（含历史会话）离开即销毁页面状态、重进重载；如需调整须记录在功能文档/决策并新增 BDD 场景。
