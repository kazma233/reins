# Reins 目标架构（NSGo 原生 Go UI）

- 状态：生效中（NSGo 原生 Go UI 与业务域均已落地；旧 Wails/Vue 前端和旧打包目录已于 2026-12-24 清理）
- 决策来源：[2026-12-23 NSGo 原生 UI 重写](../docs/decisions/2026-12-23-nsgo-native-ui.md)
- 当前仓库运行在 NSGo 原生 Go UI 上；本文件描述当前结构与约束。现行文档统一用「界面层 / 界面」与「业务域 / 域 / 域入口」描述同进程两层；历史决策与归档里的「前端 / 后端」指已退役的 Wails/Vue 分层，仅作背景。

## 1. 总体结构

```
.
├── main.go                    # NSGo 应用入口：logger.Init、nsgo.Run(App, MainWindowOptions()...)
├── window.go                  # 根 main 包 = 应用壳：MainWindowOptions 窗口契约 + App（对齐 NSGo 技能 Layout 表）
├── shell.go                   # Root、Mode/appState、自绘标题栏、模式栏、主内容区
├── deps.go                    # Deps/DefaultDeps 组合根，在主视图 scope 构建（picker 端口属于可见主窗口）
├── about.go                   # 关于页视图
├── dialog_port.go             # workspace.DialogPort 的 NSGo picker 适配
├── nsgo.yaml                  # 应用身份/版本/图标/桌面目标；build.installers: false
├── assets/                    # 应用图标 SVG 源：Icon.svg（macOS 留边 squircle）、IconWindows.svg / IconLinux.svg（近满幅）；无位图、无分发安装器素材
├── Taskfile.yaml              # dev / build / install / uninstall（本地构建与按用户安装）
├── scripts/                   # install-windows.ps1 / uninstall-windows.ps1（per-user 安装）
├── internal/
│   ├── agents/                # 工具清单 AgentSpec（跨域静态知识唯一来源，保留）
│   ├── session/               # 会话/用量业务域（纯 Go，不依赖 NSGo）
│   ├── workspace/             # Skills/MCP 分发业务域（纯 Go，不依赖 NSGo）
│   ├── providers/             # 模型配置业务域（纯 Go，不依赖 NSGo）
│   ├── support/               # 无业务语义工具（保留）
│   ├── logger/                # 文件日志（保留，写入 support.ConfigDirInApp）
│   ├── testsupport/           # 测试环境隔离夹具（保留）
│   └── ui/                    # NSGo 界面层 feature 包（两两禁止依赖）
│       ├── shared/            # 主题、共享控件、对话框骨架、异步/分页/竞态控制器、格式化与文案常量
│       ├── sessions/          # 历史会话工作区（列表/详情/子代理/事件）
│       ├── usage/             # 会话统计工作区（筛选/指标/趋势图）
│       ├── workspace/         # Skills 与 MCP 两个顶层页（同一包，共用 workspaceVM 类型；文件按 skill_*/mcp_* 前缀分组）
│       └── providers/         # 模型配置工作区与全部弹窗
├── locales/                   # 不创建（无 i18n 需求，显式偏差）
└── docs/
    ├── architecture.md
    ├── features/              # 功能说明（功能不遗漏的规格来源）
    ├── context/               # BDD 场景、功能覆盖矩阵、设计语言、探索记录
    ├── decisions/             # 决策记录
    ├── runbooks/              # 可复用流程
    └── archive/               # 失效文档
```

`internal/ui/workspace` 按文件拆 skills/mcp，不拆子包（[2027-01-01 决策](decisions/2027-01-01-nsgo-skill-structure-alignment.md)，两页共用 workspaceVM 与动作机制）；约束是 UI feature 包之间不得互相依赖。

## 2. 业务域与界面层边界

### 2.1 业务域（保留）

- `internal/session`：来源注册表、会话读取器、目录/摘要/用量缓存、overview/messages/events/agent messages、usage stats、clear caches。对外入口沿用域内函数与 store API，作为进程内调用面。
- `internal/workspace`：config.yaml 文档模型与守门人（`WorkspaceConfigStore`）、按条目解析/问题条目、技能源发现/导入/分发计划/预演/执行、技能路径/MCP 路径 CRUD、MCP 矩阵同步、inspect、DialogPort 端口、git cache。`DialogPort` 保留为端口，生产实现换 NSGo picker 适配器。
- `internal/providers`：providers.yaml 读写、模型目录、models.dev 补全、各工具配置适配器、应用/移除/外部条目删除、预览 diff、远端模型拉取。凭据边界：API Key 明文保存在 providers.yaml、写入内存与目标工具配置，预览与拉取模型错误摘要直接展示真实内容（不做脱敏）；编辑表单 `SecretInput` 仍默认遮蔽输入；日志不记录请求头/响应体或 Key。网络边界：域保持纯 Go 不导入 NSGo，HTTP client 由根 `main` 包 `deps.go` 的 `DefaultDeps` 经 `providers.WithHTTPClient` 注入（生产 Transport 使用 NSGo `systemproxy.ForRequest` 跟随系统代理）。
- 三业务域两两禁止依赖；都只可依赖 `internal/agents`、`internal/support` 等非业务底座；业务域不导入 `github.com/nsgo-dev/nsgo`，保持可用纯 Go 直接跑（`go tool nsgo test ./internal/...` 也可）。
- `internal/agents` 仍是工具静态知识唯一来源：规范键、产品名、跨域 id 映射、全局/项目布局、MCP 前缀/格式/SSE 约束、环境重定向。UI 产品名与工具列表直接读它；不再生成 `agent-labels.ts`。

### 2.2 界面层（新增）

- 根 `main` 包（`shell.go`/`window.go`/`deps.go`/`about.go`/`dialog_port.go`）：应用壳与根 Scope 生命周期。负责：
  - root 组件、1200×800 内容区、左侧模式栏（Skills/MCP/模型配置/历史会话/会话统计/关于）；
  - 当前模式信号、长生命周期状态所有权、关于页（`core.App().Version`、清空会话缓存确认）、启动时状态构造；
  - 直接使用 NSGo 默认主题（不设置固定 appearance，跟随系统），不维护自定义 `core.Theme` palette。
- `internal/ui/shared`：跨域稳定 UI 与工具，不包含业务类型/store/域 API。
  - 主题：直接使用 NSGo 系统默认主题的语义 token（`ui.ColorsOf(cx)`、`ui.TintsOf(cx)`、`cx.Palette()`、`ui.Type*`、`ui.Radius*`、`ui.CardStyle`），不写死颜色 hex（用量图表来源固定数据色除外）；
  - 共享控件/布局：`internal/ui/shared/layout.go`（PageHeader、PageBody、Toolbar/ToolbarRow、Row/RowGap/Wrap/Stack/StackGap/Grid、Card、SectionCard、Divider、Spacer、EmptyState、语义排版文本）与 `internal/ui/shared/dialog.go`（基于 `ui.Dialog` 的 `Dialog` 宽度预设/窗口夹取、`DialogBody` 唯一滚动区、`DialogCloseButton`、`ConfirmDialog`、busy 禁关）以及 `Field`/`SecretInput`/`LoadErrorBox`/`FieldError`/`InfoTip`/`Badge` 等；feature 不再各自复制 dialog/field/layout helper；
  - 共享控制器/工具：latest-wins、paged list、load-elapsed 计时、搜索防抖、错误文案提取、token/日期/数字格式化、剪贴板复制反馈、可复用 tooltip/popover 用法约定；
  - 文案常量放各域文件内常量区，无 copy.go 约定；无 i18n 目录生成物。
- `internal/ui/sessions`、`internal/ui/usage`、`internal/ui/workspace`（含 skills/mcp）、`internal/ui/providers`：各业务域对应的界面功能、弹窗、状态控制器、测试；界面域之间两两禁止依赖；每个域只能：
  - 调用对应业务域与 `internal/agents`、`internal/support`；
  - 引用 `internal/ui/shared` 的稳定入口；
  - 不能直接引用其他业务域的 store/内部状态；跨域静态知识从 `internal/agents` 取；token 用量展示口径仅属于 `internal/ui/shared` 或直接由 distribution 域导出（不允许 feature 间 import）。
- usage 界面是会话统计视图：数据通过 `internal/session.GetUsageStats`（或等价域入口），token 展示口径（consumed/cache hit rate/format）放 shared 以避免 usage→sessions 界面依赖。

### 2.3 域入口与界面适配

- 各域 `service.go` 是进程内域入口，保留参数归一/校验与诊断日志（不生成 TS 绑定；workspace 的 git 浅克隆经服务级互斥串行，无取消槽）：
  - 不生成 TS 绑定；
  - 参数使用域内 Go 类型（枚举用 `ProviderApp`/`ProviderProtocol`/`McpTransport`/`ConfigEntryKind` 等），只为确实来自配置/文件的 wire 串保留解析并保留对应报错测试；
  - 保留诊断日志、参数归一/校验与原有错误文案；
  - 对应 `*_service_test.go` 继续守住入口装配/解析。
- 每个 UI 域有 `api.go` 作为唯一域调用面：组件/控制器不直接触碰 store，只经它调用域入口；便于测试时替换 fake 入口与记录调用。
- 旧 wire-only 约束：JSON tag 只保留给持久化/缓存仍需要的 DTO；只为 TS 绑定存在的 wire 形状断言、`$zero` 枚举占位、camelCase/omitempty 约束清理或改写。

### 2.4 状态所有权与 Scope 生命周期

- `nsgo.Run(App, MainWindowOptions()...)` 打开主窗口：根目录 `window.go` 的 `MainWindowOptions` 声明窗口契约（`nsgo.WindowSize(1200, 800)`、最小 1200×800、`nsgo.WindowTitleBar(core.TitleBarHidden, 40)`，标题 `Reins` 来自 nsgo.yaml name）；`App` 以 `nsgo.SetMainView(app, func(cx) { return Root(cx, nil) })` 挂主视图，`DefaultDeps` 在主视图 scope 构建（picker 端口属于可见主窗口；绑 app scope 会让 Windows/Linux 对话框以隐藏 root 窗口为 owner，见决策记录二次检查）；`Root(cx)` 在主视图 scope 运行。
- 需要跨模式切换保留的状态才放在根/app scope（当前只有 usage 筛选偏好 `usage.Prefs` 与 app 当前模式/关于页等）：
  - 会话（sessions）：不作为跨模式共享状态；页面状态随当前模式分支 scope 生命周期，离开模式即销毁、重进重新加载；页面内进入详情时列表视图保持挂载（隐藏），返回列表保留滚动位置与行视图；
  - Workspace（Skills/MCP）：不作为跨页共享状态；Skills 与 MCP 各自是顶层页，进入时在分支 scope 内挂载配置文档/巡检/动作态/弹窗，离开即销毁，重进重新加载；刷新 = 显式重载并在当前页重新挂载面板以重置局部筛选/弹窗/同步勾选（不依赖 Vue 的 key 重挂）。
  - App：当前模式、关于页加载态、取消/确认弹窗等。
- 组件函数只运行一次；不要将信号值提前读入局部变量再用于静态节点，动态内容用 `…Func`/`When`/`Count`/`Row` 等响应闭包。列表 `Row` 可被复用，索引必须通过 `row.Index()` 在响应闭包中读取。
- 卸载/清理用 `cx.Cleanup`、`cx.AfterFunc` 的 stop、`Scope.Context()` 取消在途请求；事件处理器内不可阻塞，不可在非 engine goroutine 读写 signal/memo/scope/ref（开发/测试会 panic 报警）。

### 2.5 异步、竞态与计时约定

- 入口调用（git/扫描/网络/SQLite/文件）全部同步阻塞，UI 从事件处理函数起 worker goroutine 执行：
  1. engine goroutine 上 `GetUntracked()` 获取输入快照与 `cx.Context()`；
  2. worker 调域入口；
  3. 完成后 `cx.Post(func() { ... })` 回到根/组件 scope 更新信号；scope 已销毁则丢弃；取消用 `context.Canceled`。
- 并发/竞态模式沿用现有语义并由 Go 控制器实现：
  - latest-wins：更新请求序号/取消标记，丢弃过期响应；详情、子代理、技能预览、来源预演等单发加载都使用；
  - paged list：刷新/加载更多/淘汰旧请求；`refresh` 是接管式操作；加载更多失败后停止自动重试直到错误清除或下一次成功；
  - 搜索防抖：会话列表 200ms、详情搜索 300ms（现有值，作为行为契约保留或在新功能文档中明确变更）；用 `cx.AfterFunc` + 取消信号；测试使用 `cx.Now()`/`core.AfterFunc` 与 `app.Advance`；
  - 加载耗时：共享 `LoadElapsed` 控制器保留（开始计时、定期更新已过秒数、结束停止；测试可推进时钟），生产界面不再展示“已用时”；加载态由关联元素、骨架或进度条表达；
  - 长时间动作（skill source git 浅克隆拉取）显示忙碌态并串行执行，不提供取消；其他技能使用路径只读本地缓存。
- 写操作用统一 action controller 表达忙碌/禁用、错误落位、成功后重读；错误处理遵循“页面状态优先、通知兜底”：
  - 字段校验错误在字段下方常驻、随字段变化清空、提交时一次显示全部字段错误；
  - 区域加载失败原位 `LoadError` 带重试；
  - 写成功由界面状态（列表/卡片/弹窗/矩阵/条目变化）表达，不弹提示；
  - 操作结果类错误/警告（同步、应用、删除、导入、更新、清缓存等）与无法归属的临时信息走应用内通知：错误与警告常驻手动关闭，其他通知 3 秒；不在列表行/底部栏/弹窗内预留临时结果位或逐对象结果标记；
  - 加载态优先绑定到触发按钮、关联行/单元格/内容区、骨架或进度条，不放独立状态条或“已用时”；
  - 弹窗内操作完成前不关闭弹窗，失败可重试/取消；结果文案不挤动按钮位置。

## 3. 界面重设计约定（NSGo 风格）

### 3.1 组件模型

- 用 Go 组件构成元素树：`core.View`/`HStack`/`VStack`/`ZStack`/`Box`（Tailwind 静态类）、`core.Text`/`Span`/`Image`/`Icon`/`Canvas`；带状态的控件用 `ui.Button`、`ui.Input`、`ui.Select`、`ui.Checkbox`、`ui.Dialog`/`ui.AlertDialog`、`ui.Popover`、`ui.Tooltip`、`ui.List`/`core.List`、`core.Scroll`、`ui.FormSection` 等；`ui` 不足时用 `base` 或 `core` 原语自建共享组件。
- 受控控件以 getter/setter 绑定信号（`Value: s.Get, OnChange: s.Set`）；会变化的文案/标签用 `TextFunc`/`LabelFunc` 等响应式字段，避免重建控件丢焦点/输入态/滚动位置。
- 弹窗：保留业务上的确认/预演/表单/嵌套流程，但布局与交互可用 NSGo 模态重设计。必须保证：确认前不执行破坏性动作、字段/表单错误与加载错误原位展示、操作结果错误/警告走应用内通知且弹窗保持可重试、嵌套弹窗按实际打开顺序可正确关闭（顶层优先）、Esc 关闭最上层可关闭弹窗、遮罩点击关闭语义与 busy 时禁关、关闭后焦点回到原控件；用 `ui.Dialog`/`ui.AlertDialog`/`base.Dialog` 或薄封装统一实现，不写 z-index/焦点陷阱/滚动锁 DOM hack。
- 下拉与多选：单选用 `ui.Select`；多选/勾选矩阵用 `ui.Popover` + `ui.Checkbox`/列表实现或 `ui.Select` 适用形态；不实现 DOM 坐标测量。工具提示用 `ui.Tooltip`/`ui.IconButton.Label` 或受控 `ui.Popover`，保证悬停可停留与 Esc 先关提示。
- 列表与滚动：`core.List` 用于长列表/矩阵行虚拟化（`Count`/`Key`/`Row`/`OnLoadMore`/`Ref.ScrollToIndex`）；`core.Scroll` 用于详情/表单滚动；滚动位置保留用 `core.Ref` 记录/恢复；滚动容器内边距放在内容上，干滚动条贴边；弹层内滚动不把滚动穿透给背景（NSGo 弹层/滚动行为需验证）。
- 文档与 markdown：消息 Markdown 用 `base/textview`/`ui.TextView` 或等价 NSGo 文档控件，必须保留“原始 HTML 不执行/转义为可见文本、链接经安全 URL 检查后 `cx.OpenURL`、图片本地优先不自动请求外链”的约束；如果 NSGo 默认渲染原始 HTML，需要在传给控件前做等价转义或禁用。
- 图表（usage）：`core.Canvas` 重绘折线/网格/坐标/图例或使用 `base/plot` 若支持全部交互；覆盖视图处理指针移动/离开与键盘 Left/Right/Home/End，tooltip 用绝对定位视图/弹层并限制在窗口内；`Drawing.Node` 暴露可访问性节点；主题切换时使用 `cx.Dark()`/`cx.ResolveColor` 重绘；测试通过 `View.Drawing`/`nsgotest.Render`/交互断言。
- 图片：会话内 `data:image/` 内嵌图片用 `core.Image`（需要时解码 data URI 为字节/像素）；非 data URI 外链只显示引用行与可展开原始报文，不自动发起网络请求。
- 图标：统一 `icons/lucide`；`core.Icon` 继承文本色；用 `ui.IconButton.Label` 给图标按钮无障碍名称；不硬编码 `fill`/`stroke` hex；状态样式（Hover/Active/Disabled/Selected）统一走 NSGo 状态样式。

### 3.2 主题、深浅色与设计令牌

- 当前直接使用 NSGo 默认主题与语义 token（不维护自定义 `core.Theme` palette / 自定义 token 名）：组件优先用 NSGo 0.8 的语义颜色 `core.Color*`/`ui.Color*` 直接写入 `Style`（`core.ColorText`/`core.ColorTextMuted`/`core.ColorDanger`/`ui.ColorInset` 等，无需 `StyleFunc` 即随主题重绘）；`ui.ColorsOf(cx)` 仅用于 `StyleFunc`/`Canvas.Draw`/`Now()` 或 `ui.TintsOf(cx)` 的 tint；`ui.Type*` 排版，`ui.CardStyle`（`core.Style` 值）与 `ui.Radius*` 圆角，跟随系统浅/深色；不使用自定义 palette、自定义颜色 token 名或 per-feature 颜色字面量（唯一例外是用量图表的来源固定数据色）；
  - 早期设计令牌表（`surfaceSoft`/`primaryTint`/`dangerTint` 等）已退役，见 `docs/context/ui-design-language.md` 的当前实现口径；
  - 圆角：sm 6、control/button 8、card 12、dialog 16、pill 100；
  - 字号：11/12/13/14/16/20（加上语义行高）；字体：系统 UI 字体族 + CJK 回退 + 等宽族（需在各平台验证中文与 mono 回退）；
  - 按钮高度：36/32/28；focus ring 2px 语义色。
- 不设置 `appearance` 固定值，NSGo 默认跟随系统；不要在组件里写死 hex，颜色优先用语义 `core.Color*`/`ui.Color*` 直接写入 `Style`，动态/绘制时用 `ui.ColorsOf(cx)`/`ui.TintsOf(cx)`/`cx.Palette()`，卡片/焦点环用 `ui.CardStyle`/`ui.FocusRing(offset)` 获取。深浅色无需手动开关；测试/开发可临时用 `--nsgo-appearance=light|dark` 或 environ 设置验证。
- `better-ui` 技能作为视觉打磨参考（不改变功能契约）：外层圆角 = 内层圆角 + 内边距 + 边框；只有需要高度感时才用阴影/多层 ring 不使用纯装饰边框（结构分隔保留 border）；hover 只在有 hover 能力的指针上生效；弹层内滚动不透传；图片内容有 1px 透明边线（浅色 `oklch(0 0 0 / 0.1)`、深色 `oklch(1 0 0 / 0.1)`）；图标描边粗细随文本字重；图标仅一套（Lucide），轮廓为默认、填充只作激活态；`currentColor` 随状态变化；`border: 1px solid transparent` 配合 shadow ring 的 forced-colors 等价规则在 NSGo 样式层验证。当前不做 RTL，但图标/布局留 `LayoutDirection` 兼容空间。
- 现有 `docs/context/ui-design-language.md` 是品牌设计语言来源，本文与它冲突时以该文档的令牌规则为准并同步更新。

## 4. 平台集成与持久化

### 4.1 平台集成

- 原生窗口/标题/约束：`nsgo.Run` 选项；窗口标题来自 `nsgo.yaml name: Reins`；主窗口以 `nsgo.WindowTitleBar(core.TitleBarHidden, 40)` 打开，系统标题栏隐藏、应用自绘 40pt 标题栏（`app-titlebar`），各平台原生窗口按钮由系统绘制（见 [2027-01-01 决策](decisions/2027-01-01-nsgo-skill-structure-alignment.md) 决策 2）。
- 关于页版本：`core.App().Version`（`nsgo.yaml version` 注入）；开发/测试/打包都由 NSGo 工具注入。
- 文件/目录选择：`workspace.DialogPort` 的 NSGo 适配器：
  - 初始目录 `DialogOptions.Directory` 展开 `~`（旧行为由域内处理）；
  - 文件过滤（扩展名 → picker filters）与 `PickFile` 的 `FileName` 预填：NSGo v0.8.0 `PickFilesOptions` 仍无预填字段，生产适配器忽略并在覆盖矩阵 §8 记录缺口（不静默）；
  - 取消/失败折叠为 `ok=false` 与原 `DialogPort` 语义一致；
  - 端口调用于 worker goroutine，适配器用 `cx.Post` 到 engine goroutine 调用 `PickDirectories`/`PickFiles` 并以 channel 等结果；scope 销毁时取消/丢弃。
- 剪贴板/链接/计时：`cx.SetClipboard(text, core.ClipboardOptions{Sensitive: true})` 用于导出 JSON；`core.CheckLinkURL` + `cx.OpenURL`；`cx.Now`/`cx.WallTime`/`cx.AfterFunc` 用于可测试时间。
- 文件系统/进程/网络仍在业务域内用标准 Go 库完成；无 WebView、无 JS 运行时、无本地 HTTP server。
- Linux 原生平台层依赖 GTK 4.14+/Pango/Cairo（运行开发/目标测试需要）；不涉及 WebKitGTK。

### 4.2 持久化契约（逐字保留）

- 应用数据目录（`support.ConfigDirInApp`）：
  - macOS `~/Library/Application Support/reins/`
  - Linux `~/.config/reins/`（尊重 `XDG_CONFIG_HOME`）
  - Windows `%APPDATA%\reins\`
  - 内含 `config.yaml`、`providers.yaml`、git cache 等。
- `~/.reins/session-summary-cache_v5.db`（summary v5）
- `~/.reins/session-rows-cache_v1.db`
- `~/.reins/usage-day-cache_v3.db`
- git 刷新标记 key `reins-last-fetch`（每来源 `<cache>/.git/` 与全局 `<appDir>/git/`，全局文件内容 `skills`、mtime 为全局上次拉取时间）
- 日志：`<config_dir>/reins/logs/app.log`，行格式 `[unix秒] LEVEL message`，静默失败；`logger.Init/Info/Error` 继续使用。
- 5 个 env redirect（`CODEX_HOME`、`CLAUDE_CONFIG_DIR`、`GROK_HOME`、`PI_CODING_AGENT_DIR`、`DSH_HOME`）及 `HERMES_HOME` 等由 `internal/agents` 持有，经 `support.Environment` 解析；UI 不得另拼路径。
- 不得把应用数据改到 NSGo 的 `cx.DataDir()/ConfigDir()`；不新增迁移/兼容层；旧 `agent-tools` 数据不迁移。

## 5. 构建与本地安装（摘要）

详见 [nsgo-development runbook](runbooks/nsgo-development.md)：

- `nsgo.yaml`：`name: Reins`、`id: me.kazma.reins`、`version: 0.3.0`、`icon` 指向 `assets/`、`build.output: dist`、`build.installers: false`、桌面目标；**不产出任何安装器/更新清单/签名公证配置**。
- `go.mod`：Go 1.27.5+、`require github.com/nsgo-dev/nsgo@<pin>`、`tool github.com/nsgo-dev/nsgo/cmd/nsgo`；无 WebView/前端工具链依赖。
- 图标：`assets/` 只保留 SVG 源，由 NSGo 纯 Go 栅格化到各平台——macOS `.icns` 从 `assets/Icon.svg`（留边 squircle）生成、不经 `actool`；Windows `.ico` / Linux `<id>.png` 取近满幅的 `assets/IconWindows.svg` / `assets/IconLinux.svg`。不保留 `AppIcon.icns`/`.icon`/`Icon.png`，否则自动发现会优先于 SVG；见 [SVG 应用图标决策](decisions/2027-01-02-svg-app-icon.md)。
- 命令：`go tool nsgo dev`、`go tool nsgo check [-target macos,windows,linux]`、`go tool nsgo test`、`go tool nsgo build -target <host> -installers=false`、`task install/uninstall`。
- 本地安装：macOS `~/Applications/Reins.app`（可选 `SIGN_IDENTITY` 重签）；Linux `~/.local/bin/reins` + 图标/desktop；Windows `%LOCALAPPDATA%\Programs\Reins` + Start Menu 快捷方式（PowerShell 脚本），无 machine 级安装。

## 6. 测试与文档约定

- 业务域：保留现有 Go 测试文件的断言与夹具；入口壳测试（service shell）守护域入口装配/解析；wire 测试只保留持久化/缓存仍依赖的 JSON 形状。
- 界面：`nsgotest` 无窗口驱动（`Main`/`MainFunc`、`Start`/`StartApp`、`Find`/`Exists`/`Texts`/`Press`/`Type`/`Key`/`WaitFor`/`WaitForGone`/`WaitUntil`），覆盖 BDD 场景；目标平台测试（`-target macos -offscreen`/`macos`）覆盖原生 picker、输入、滚动、弹窗；`nsgo test -target macos` 首帧视觉/布局可用 `LayoutTree`/`SpanStyle`/`Drawing` 断言（不需要截图）。主窗口 `nsgo.Run` 选项在 headless 下不可读，SHELL-01 断言主 surface 与自绘标题栏几何。
- 旧 41 个 vitest 文件的去向已在 `docs/context/nsgo-parity-matrix.md` 逐项登记（旧前端已于 2026-12-24 删除）：纯逻辑迁 Go 单测、状态机迁 Go 控制器测试、DOM 行为改写 `nsgotest`、删除需理由。
- 文档：功能文档（`docs/features/`）写清流程、状态矩阵、校验/错误、异步/竞态、数据调用、持久化、无障碍/键盘、BDD 索引与历史背景；BDD（`docs/context/bdd-*.md`）按用户可观察结果写场景与选择器/测试名；矩阵按实现与测试证据持续更新。
- 命令：`gofmt -w`；`go tool nsgo check`（跨平台改动 `-target macos,windows,linux`）；`go tool nsgo test`；域测试可用 `go tool nsgo test ./internal/...`。改动写在 `AGENTS.md` 的收尾检查在实现阶段同步更新。

## 7. 既有文档关系

- 历史决策/上下文文档保留作背景参考；其中旧 Vue 路径与构建命令不再作为实现目标，旧前端/打包树已移除。
- 业务边界红线在新栈中的对应（见 §2）：`internal/{session,workspace,providers}` 两两不依赖；`internal/ui/<domain>` 两两不依赖；`internal/ui/shared` 不依赖 feature；`internal/support` 不接收业务 DTO；`internal/agents` 唯一静态清单。
- 设计语言：[docs/context/ui-design-language.md](context/ui-design-language.md)；功能文档索引：[docs/features/README.md](features/README.md)；覆盖矩阵：[docs/context/nsgo-parity-matrix.md](context/nsgo-parity-matrix.md)。
