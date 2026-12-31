# 桌面应用从 Wails v3 + Vue 3 重写为 NSGo 原生 Go UI

- 日期：2026-12-23
- 状态：生效中（NSGo 壳与 UI 已落地；旧前端已清理）
- 来源：用户决策
- 取代：[后端从 Rust/Tauri v2 迁移到 Go/Wails v3](2026-11-19-go-wails3-migration.md)（Wails 壳层与 Vue 前端部分由本文取代，Go 业务域布局继续沿用）

## 结论

桌面应用整体从 Wails v3.1.0 + Vue 3 + TypeScript + Vite 重写为 NSGo（`github.com/nsgo-dev/nsgo`）原生 Go UI。每个平台用系统原生视图绘制（macOS 为 AppKit/Core Text、Windows 为 Direct2D/DirectWrite、Linux 为 GTK 4/Pango/Cairo），不再使用 WebView、Wails service、TS bindings、Vue/Node/pnpm 工具链。

- **功能不遗漏是硬要求**：旧前端与旧后端入口背后的功能、状态、校验、错误语义、边界约束与持久化契约必须逐项迁移，由功能文档、BDD 场景与功能覆盖矩阵 `docs/context/nsgo-parity-matrix.md` 逐项守住。
- **UI 允许完全重构**：不要求像素、布局或组件形态与旧界面一致；重新设计为符合 NSGo 惯用法的界面。唯一的外观约束是使用 Reins 设计语言主题（见 `docs/context/ui-design-language.md`）并支持浅色/深色跟随系统；设计参考 `better-ui` 技能（几何/圆角/描边/图标/悬停等细则）。
- **不做 UI 截图门禁**：本轮文档与验收不要求截取基线图或浅/深色图。
- **不做分发打包**：只保留本地开发构建与按用户安装；不产出 DMG、Windows setup、deb、Arch 包、AppImage、rpm，不做签名/公证/商店/更新器配置。
- **不做 i18n**：不建立 `locales/` 目录与生成函数，界面中文文案直接以 Go 常量/字面量组织；这是对 NSGo skill 本地化约定的显式偏差（见下文）。

## 口径明细

### 1. 平台与工具链

- Go ≥ 1.27.5；`go.mod` 固定 NSGo 版本并声明 `tool github.com/nsgo-dev/nsgo/cmd/nsgo`；默认 `CGO_ENABLED=0`（现有纯 Go 依赖 `modernc.org/sqlite`、`klauspost/compress`、`yaml.v3`、`toml` 等继续可用）。
- macOS 最低支持版本上调为 **13.0**（NSGo 的硬下限；旧 Wails 打包写 12.0）。
- 构建/检查/测试统一走 NSGo 工具：`go tool nsgo dev|check|test|build`（版本由 `go.mod` 固定）；不再安装/依赖全局 `wails3`、Node.js、pnpm、Vite。
- NSGo 仍处早期、API 无稳定承诺：升级按 NSGo skill 的规则读对应版本源码，一次一个小版本并运行 `go fix ./...`。

### 2. 窗口、外观与模式

- 主窗口沿用产品契约：标题 `Reins`，初始与最小内容尺寸 1200×800（`nsgo.WindowSize` + `nsgo.WindowConstraints`），关闭主窗口退出应用；按 NSGo 默认 app ID 单实例通道聚焦已有窗口（不再新增多开语义）。
- 左侧模式栏与页面保持功能；2026-12-24 起将「配置与分发」拆为 **Skills**、**MCP** 两个平级顶层页（见 [Skills/MCP 顶层页信息架构](2026-12-24-skills-mcp-toplevel-information-architecture.md)），模型配置、历史会话、会话统计以及底部关于页保持。
- 会话工作区：离开历史会话模式即销毁页面状态、重进重新加载；页面内进入详情时列表视图保持挂载并保留滚动位置，返回列表不丢滚动与行视图，同会话重开恢复详情滚动；不依赖旧 Vue `KeepAlive`。
- 主题使用 NSGo `core.Theme` 的 light/dark 两套 palette，跟随系统（不设置 `appearance` 固定值）；现有 Reins 设计语言令牌映射进单一 Go 主题定义；Canvas 图表（会话统计）通过主题相关信号/`cx.ResolveColor` 随深浅色重绘。
- 不保留旧界面 DOM/CSS 的精确布局、CSS 变量、WebView 字体栈实现；中文字体回退在 NSGo 主题字体配置与平台验证中重新确认。

### 3. 前端与服务层退场

- 删除 `frontend/`（71 个 Vue、101 个 TS、27 个 CSS、41 个测试文件）、`frontend/bindings/`、`package.json`/lock、Vite/TS 配置与 `@wailsio/runtime`。
- 删除 `go.mod` 的 Wails 依赖，删除 `application.New`/service 注册/`embed frontend/dist`、Wails 窗口创建、`wailsDialogPort`、`ApplicationShouldTerminateAfterLastWindowClosed` 配置与 Wails 特定注释/文案。
- 三域 `service.go` 去 Wails 化：保留域入口职责（调用域内操作、诊断日志、取消槽登记、参数校验），不再保留 Wails service/Promise/wire 协议语义；参数以 Go 类型为主，只有仍被配置/外部输入使用的 wire 字符串解析保留并迁移对应断言。界面与域之间不再有生成的绑定或 TS DTO 类型副本；仅持久化需要的 JSON tag 保留。
- 应用版本号不再由 `AppInfoService.Version()` 常量维护：改用 NSGo 从 `nsgo.yaml` 注入的 `core.App().Version`（About 页读取）。`appinfo.go` 常量、`appinfo_test.go` 对 `build/config.yml`、`package.json`、plist、Windows `info.json`、nfpm、wails manifest 的跨文件版本守卫随旧打包链删除。
- 工具产品名/别名不再生成 `frontend/src/shared/lib/agent-labels.ts`；`internal/agents` 是唯一来源，UI 直接引用；`internal/agents` 的生成一致性测试与 `agent-labels.test.ts` 退役。
- 文件/目录选择适配器 `workspace.DialogPort` 的 Wails 实现替换为 NSGo 原生 picker（`cx.PickDirectories`/`cx.PickFiles`）；域内端口与测试 fake 保留，生产适配器处理 worker goroutine 与 engine goroutine 之间的回调转接。
- 通知类原生能力（复制到剪贴板）改用 `cx.SetClipboard`；链接打开用 `cx.OpenURL`；计时/防抖用 NSGo 计时 API 与可推进测试时钟；不保留浏览器 DOM API。

### 4. 必须固化的 NSGo 写法（禁止 Wails/Vue 风格）

- UI 组件是接收 `*core.Scope` 返回 `core.Node` 的 Go 函数/类型；组件只运行一次，变化全部由 `core.Signal`/`Memo`/`Collection`/`Selector`/`Resource`/`Persisted` 及响应式字段（`ContentFunc`、`StyleFunc`、`ClassFunc`、`Disabled`、`When`、`Count`、`Row` 等）驱动。
- 优先使用 `ui` 组件，其次 `base`，只在 `core` 原语层自建缺失控件；不照搬旧 Vue 的 props/emits/slots/Teleport/KeepAlive/composable/watch 模式；不写 CSS 文件、CSS 变量或 JS 测量布局；弹层位置与关闭/焦点/Esc 交给 NSGo 的 Dialog/Popover/Tooltip/Select/List/Scroll。
- signal、memo、scope、ref 只在 engine goroutine 读写；所有阻塞 I/O/域操作在 worker goroutine 执行，参数用 `GetUntracked()` 快照，完成/失败通过 `cx.Post` 回写；取消用 `Scope.Context()`；避免在事件处理器里阻塞。
- 长生命周期状态挂在 root/app scope；分支卸载不销毁需要在模式切换后保留的状态；列表行在响应式闭包中读取 `row.Index()`；`core.List`/`core.Scroll` 使用 `Ref` 滚动与 `OnLoadMore`，不手工监听 DOM 滚动。
- 主题颜色来自语义令牌与 `core.Theme`，组件内不写死颜色 hex；图标统一用 `icons/lucide`（按当前文本色，不写死 `fill`/`stroke`），状态/描边/圆角等遵循 `better-ui` 技能与 `docs/context/ui-design-language.md`。
- 交互控件设置 `Role`/`Label`/`TestID`；测试使用 `nsgotest` 按用户操作（`Press`、`Type`、`Key`、`Find`、`WaitFor`、picker/screenshot 之外的 fake 等）；组件时间用 `cx.Now()`/`cx.WallTime()` 与可推进时钟；新功能先有功能文档、BDD 场景与覆盖矩阵条目，再写红测试、实现、转绿与回写文档。

### 5. 功能不遗漏的文档先行流程

实施前必须先完成：

1. 本文决策记录；
2. `docs/architecture.md` 目标架构与代码地图；
3. `docs/runbooks/nsgo-development.md`；
4. `docs/features/` 功能说明（app shell、shared UI、sessions、usage、workspace 顶层页、workspace skills、workspace MCP、providers）；
5. `docs/context/bdd-*.md` 对应 BDD 场景；
6. `docs/context/nsgo-parity-matrix.md` 功能覆盖矩阵（旧文件/入口/测试 → 新功能 → BDD → 测试）。

每个功能域实现门禁：功能文档 + BDD + 覆盖矩阵条目完成 → 测试骨架先失败 → NSGo 实现 → 测试通过 → 文档/as-built 与矩阵更新。旧 `frontend/` 与 `build/` 已于 2026-12-24 清理（矩阵功能条目全部关闭）。

### 6. 本地构建与安装（不打包分发）

参考上层目录 `zhimareview` 的工程形态（注意它是 MyGo 项目，只借流程、文档组织与本地安装脚本形态，不搬其 API）。

- `nsgo.yaml`：`name: Reins`、`id: me.kazma.reins`、`version: 0.3.0`、`build.installers: false`、`build.output: dist`、桌面目标、图标素材迁入 `assets/`；不放签名/公证/商店/更新器配置；不配置固定 appearance；不建 `locales/`。
- `Taskfile.yaml`（或沿用 `.yml`）：`dev`、`build`（仅当前平台目标 + `-installers=false`）、`install`、`uninstall`，无 Wails includes 与 `build/` 旧平台任务；`.gitignore` 忽略 `dist/`、`.nsgo/`。
- 安装到当前用户：
  - macOS：构建出的 `.app` 复制到 `~/Applications/Reins.app`；可选 `SIGN_IDENTITY` 重签以稳定本地网络/TCC 授权身份；
  - Linux：二进制到 `~/.local/bin/reins`、图标到 `~/.local/share/icons/hicolor/.../apps/me.kazma.reins.png`、`.desktop` 到 `~/.local/share/applications/`；
  - Windows：PowerShell 脚本复制 exe 到 `%LOCALAPPDATA%\Programs\Reins` 并建开始菜单快捷方式；放弃 machine 级安装与 NSIS。
- 卸载保留应用数据；应用数据目录与全部缓存文件名/刷新标记契约不变（见 `docs/context/2026-09-09-storage-and-dev-constraints.md`）：不得改用 NSGo 的 `cx.ConfigDir()/DataDir()` 覆盖产品路径。

### 7. 明确保留与明确变化

**保留（逐字或逐行为）：**

- 三个业务域包 `internal/session`、`internal/workspace`、`internal/providers` 及其业务规则、错误文案、并发/锁语义、文件写入顺序、取消语义、部分成功语义；
- 所有持久化路径与文件名：`config.yaml`、`providers.yaml`、git cache、`~/.reins/session-summary-cache_v5.db`、`~/.reins/session-rows-cache_v1.db`、`~/.reins/usage-day-cache_v3.db`、`reins-last-fetch`；
- 5 个环境变量重定向与 `internal/agents` 工具清单（含 Hermes 等当前已注册工具）；
- 既有业务域测试所守的行为。

**变化（有意为之）：**

- UI 形态、布局、组件与交互结构可完全重设计；弹窗/下拉/列表/提示/菜单用 NSGo 原生组件语义；不再要求复刻旧按钮位置、CSS 像素或页面像素。
- 窗口视图渲染从系统 WebView 改为原生视图（macOS 13+、Linux GTK4/Pango/Cairo、Windows Direct2D/DirectWrite）；Wails Wayland/WebKitGTK 环境变量 workaround 不再适用，相关待确认文档归档。
- 无分发安装包；Windows 不提供 machine 级安装。
- 无 i18n/locales 目录（显式偏差）；NSGo 内置组件文案走 NSGo 自带语言包，应用自身文案固定中文。
- `AppInfoService`、生成 bindings、前端类型/测试与 Wails 构建脚本退役。

## 影响面与文档索引

- 目标架构与代码地图：[architecture](../architecture.md)
- 开发/构建/测试/文档流程：[nsgo-development runbook](../runbooks/nsgo-development.md)
- 功能说明：[features/README](../features/README.md)
- BDD 场景：[bdd-app-shell](../context/bdd-app-shell.md)、[bdd-shared-ui](../context/bdd-shared-ui.md)、[bdd-sessions](../context/bdd-sessions.md)、[bdd-usage](../context/bdd-usage.md)、[bdd-workspace](../context/bdd-workspace.md)、[bdd-workspace-skills](../context/bdd-workspace-skills.md)、[bdd-workspace-mcp](../context/bdd-workspace-mcp.md)、[bdd-providers](../context/bdd-providers.md)
- 功能覆盖矩阵：[nsgo-parity-matrix](../context/nsgo-parity-matrix.md)
- UI 设计与主题令牌：[ui-design-language](../context/ui-design-language.md)

## 失效文档

- [2026-11-19-go-wails3-migration.md](2026-11-19-go-wails3-migration.md)：Wails/Vue 壳层与 vendored 前端部分失效；Go 业务域迁移、存储与服务边界历史仍可查阅（以本文及新文档为准）。
- `docs/context/2026-11-19-wails3-wayland-compat-pending.md`：随 WebView 退场失效，归档。
- [2026-08-18-dialog-ownership-in-panels.md](2026-08-18-dialog-ownership-in-panels.md)、[2026-12-22-dialog-stack-order.md](2026-12-22-dialog-stack-order.md) 中 Vue/Teleport/CSS z-index 实现描述失效；其业务约束（弹窗归属面板、嵌套弹窗顺序与 Esc 顶层关闭、焦点管理）保留并迁移见 shared-ui 功能文档与 BDD。
- 所有历史决策里的 `frontend/src/...` 路径、`@bindings/...`、`pnpm`、`wails3`、`task dev/build` 命令在 Go 迁移前继续作为历史背景；Go UI 落地后按新文档指向的 `internal/ui/...`、`go tool nsgo ...` 理解。
