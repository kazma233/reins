# NSGo 开发、文档先行与本地安装 runbook

- 状态：生效中（NSGo 原生 Go UI 已落地；旧 Wails/Vue 前端与旧打包目录已于 2026-12-24 清理）
- 适用：[NSGo 原生 UI 重写决策](../decisions/2026-12-23-nsgo-native-ui.md) 的实现与后续维护；[SVG 应用图标决策](../decisions/2027-01-02-svg-app-icon.md)
- 工具链要求：Go ≥ 1.27.5（`go.mod` 固定 NSGo 版本并通过 `tool` 声明 nsgo 命令）；macOS 需要 Xcode；Linux 运行需要 GTK 4.14+、Pango、Cairo；Windows 只需要 Go 构建。

## 1. 命令速查

本仓库通过 `go.mod` 的 `tool` 行固定 NSGo 版本，不在本机全局安装时一律用 `go tool nsgo ...`：

```sh
go tool nsgo version                 # 当前固定版本
go tool nsgo doctor                  # 本机可构建/运行哪些目标、缺什么
go tool nsgo dev                     # 本机原生热重载（保存即重建/重启，窗口状态保留在会话内）
go tool nsgo dev -target web         # 可选：浏览器预览（不用于交付）
go tool nsgo check                   # vet 当前主机平台
go tool nsgo check -target macos,windows,linux   # 跨平台 vet（改动平台相关代码/发布前必跑）
go tool nsgo test                    # 无窗口 headless 全量测试
go tool nsgo test ./internal/...     # 仅业务域测试（业务域不依赖 NSGo 时也可按需）
go tool nsgo test -run TestSESS      # 过滤测试
go tool nsgo test -target macos -offscreen   # 原生窗口离屏测试（原生输入/picker/滚动相关）
go tool nsgo test -target macos      # 真实原生窗口测试
go tool nsgo build -target macos_arm64 -installers=false    # 本机平台构建（无安装器）
go tool nsgo build -target windows_x64 -installers=false
go tool nsgo build -target linux_x64 -installers=false
go tool nsgo mcp                     # 配合 nsgo dev -automation 让编码 agent 驱动界面（非截图门禁）
```

说明：

- `nsgo check` / `nsgo test` / `nsgo build` 的完整校验（含插件/平台标签）不要用裸 `go vet` / `go build` 代替；`gofmt -w` 仍用于格式化。
- 未经 `go tool nsgo` 构建的二进制（例如裸 `go build`）没有 `nsgo.yaml` 注入的版本信息；本地构建统一走 `go tool nsgo build`。
- 版本升级按 NSGo skill：一次一个小版本，先读固定版本源码（`go list -m -f '{{.Dir}}' github.com/nsgo-dev/nsgo`）与 release notes 的 Breaking，再 `go fix ./...`；不按 main 分支未发布文档写代码。
- NSGo 面向 LLM 的文档入口：<https://nsgo.dev/llms.txt>（写 NSGo 代码/升级前先看；与固定版本源码或 release notes 冲突时以 `go.mod` 固定版本源码为准）。
- `go tool nsgo dev -debug`（PATH 有 `dlv`）可接 Delve；`-devtools`/`-panel` 看 Elements/State/Profiler/Causal；`-trace`/`-highlight`/`-layout`/`-fps` 排布局/更新；`NSGO_LOG=debug` 调 NSGo 诊断输出。业务域日志仍写 `<config_dir>/reins/logs/app.log`。
- Windows 提示：`nsgo test` 的临时根较长（`%LOCALAPPDATA%\nsgo\test\nsgo-test-<hash>\...`），`internal/workspace` 里 5 个 git 浅克隆测试（`TestShallowCloneRefreshCreatesShallowCacheAndForceReplaces`、`TestSyncSkillSourcesDue12HoursAndFailureRefreshesGlobalTime`、`TestSyncSkillSourcesPartialFailureAndForceGlobal`、`TestRefreshGitSkillSourceOnlyUpdatesItselfAndNotGlobalTime`、`TestDiscoverGitSkillsRefreshFlagControlsFetchAndGlobalTime`）会因 git keep 文件路径 ≥260 触发 MAX_PATH 失败（`cannot write keep file` / `invalid index-pack output`；其中一个恰在 260 边界、随临时目录名抖动），属环境限制不是回归；需要本机全绿时设 `GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.longpaths GIT_CONFIG_VALUE_0=true` 或短 `GOTMPDIR`（如 `D:\t`）。根因与数字见 [Windows 测试套件排障记录](../context/2026-11-22-windows-test-suite-green.md) §6。

## 2. 文档先行流程（每个功能域的硬门禁）

功能不遗漏是本轮唯一硬要求；UI 可完全重设计，不要求与旧界面像素一致，也不要求截图。

每个功能域（app shell / shared ui / sessions / usage / workspace pages / workspace skills / workspace MCP / providers）按以下顺序推进：

1. **功能盘点**：读对应旧 Vue/TS 文件和 `internal/*` 域代码、旧决策与旧测试，逐项登记到 `docs/context/nsgo-parity-matrix.md`（功能 ID、旧入口、行为/约束、新 UI 入口、BDD 场景、测试名、状态）。
2. **功能说明**：在 `docs/features/<domain>.md` 写清：目标/边界、用户流程、每个状态（加载/空/错/禁用/部分成功）、字段校验与错误文案契约、异步/取消/竞态、域入口调用表、持久化影响、键盘/无障碍要求、BDD 索引、旧代码参考。UI 只描述采用的 NSGo 控件与交互意图，不强求旧布局。
3. **BDD**：在 `docs/context/bdd-<domain>.md` 写 Given/When/Then 场景，编号如 `SESS-01`、`WS-07`、`PROV-12`；每条写清可观察结果、前置夹具、选择器（`id:`/`role:`/`label:` 对应控件 `TestID`/`Role`/`Label`）、错误/部分成功/取消分支与对应测试名（`nsgotest` 测试命名如 `TestSESS01...`）。不写视觉外观断言。
4. **红测试**：先写 `nsgotest`/Go 单元测试骨架并确认失败（或由用户明确证据缺口）。旧 vitest 文件的去向已在同一功能域矩阵逐条登记（旧前端已于 2026-12-24 删除）。
5. **实现**：按 §3 NSGo 风格实现（先共享主题/控件/控制器，再组件与流程）。
6. **转绿与回写**：跑测试通过；更新 `docs/architecture.md` 代码地图、功能文档的 as-built 细节、矩阵状态；把新产生的偏差写入决策记录或对应功能文档。
7. **功能域完成定义**：功能文档 + BDD + 矩阵条目全关闭；`gofmt -w`；`go tool nsgo check`（如涉平台则加 `-target macos,windows,linux`）；`go tool nsgo test`（涉原生 picker/输入/滚动时加 `-target macos -offscreen`/`macos`）；旧前端对应文件去向已在矩阵标记完毕。

## 3. NSGo 风格检查清单（实现/评审）

**文件组织**

- 一个组件一个文件并以组件命名（如 `iconbutton.go`）；多个组件共用的东西单独成文件并按内容命名；禁止 `helper(s)`/`extra`/`misc`/`util`/`common` 这类杂物文件名。
- 复杂组件独立成包；`internal/ui/workspace` 因 Skills/MCP 两页共用 `workspaceVM` 与动作机制而不拆子包，包内按 `skill_*`/`mcp_*` 前缀分组，见 [2027-01-01 决策](../decisions/2027-01-01-nsgo-skill-structure-alignment.md)。
- 结构调整（文件拆分/移动）前后用「归一化逐行比对」证明纯移动：两侧内容归一排序后逐行 diff 为空才算完成。

**组件与状态**

- 组件是 `func(cx *core.Scope) core.Node` 或实现 `Render(*core.Scope) core.Node` 的类型；只运行一次；动态值放 `ContentFunc`/`StyleFunc`/`ClassFunc`/`Disabled`/`When`/`Count`/`Row` 等响应闭包；不提前读信号存局部变量。
- 状态用 `core.NewSignal`/`NewMemo`/`NewCollection`/`NewSelector`/`NewHistory`/`NewPersisted`/`NewLinkedSignal`/`Watch`；选中等高频状态用信号，不重建整页以免丢焦点/滚动。
- `core.Show`/`core.Dynamic`/`core.Each`/`core.List` 控制结构；列表 `Row` 可复用，`row.Index()` 必须在响应闭包内读；`Key` 用稳定业务键；大列表用 `List` + `OnLoadMore`。
- 跨模式保留的状态挂 root/app scope（目前只有 usage 筛选偏好）；页面状态挂各自模式分支 scope，离开即销毁、重进重新加载；需要释放的用 `cx.Cleanup`/`cx.AfterFunc`。
- `NewDialogPort` 必须绑可见主窗口的 scope（主视图 scope），不能绑 app scope——Windows/Linux 下 NSGo 以隐藏的 backend root 窗口作 app surface，绑 app scope 会让对话框以隐藏 root 窗口为 owner、失去对主窗口的模态（见 [2027-01-01 决策](../decisions/2027-01-01-nsgo-skill-structure-alignment.md)「二次检查」）。

**线程与异步**

- 仅 engine goroutine 能读写 signal/memo/scope/ref；事件处理器不阻塞；阻塞操作起 worker goroutine，engine 上先 `GetUntracked()` + `cx.Context()`，结果经 `cx.Post` 回写，scope 已销毁则跳过；取消用 `ctx.Err()`/`context.Canceled`。
- 竞态/分页/防抖/加载耗时用共享 Go 控制器；测试用 `cx.Now()`/`cx.WallTime()`/`app.Advance`/`app.WaitFor`。

**控件与样式**

- 优先 `ui`，再 `base`，最后 `core`；不重造 Button/Input/Select/Checkbox/Dialog/Popover/Tooltip/List/Scroll/Spinner 等已存在控件（先用 `go list -m -f '{{.Dir}}' github.com/nsgo-dev/nsgo` 看该版本 `ui`/`base`/`examples/gallery`）。
- 不写 CSS 文件、CSS 变量、内联样式字符串、DOM 测量；静态用 `core.Style`/Tailwind 类，动态用 `StyleFunc`/状态样式（Hover/Active/Selected/Disabled）。
- 语义颜色从 `core.Color*`/`ui.Color*` 语义令牌或 `ui.ColorsOf(cx)`/`ui.TintsOf(cx)`/`cx.ResolveColor` 取，不在组件写死 hex；当前直接使用 NSGo 系统默认主题，不维护自定义 palette 或自定义颜色 token 名（只保留 NSGo 语义 token；用量图表的来源数据色除外）。
- 弹窗/下拉/多选/提示用 NSGo 内置机制；不写 z-index 叠放、焦点陷阱、滚动锁、Teleport、DOM 定位计算。
- 图标用 `icons/lucide`，不硬编码 `fill`/`stroke` hex；图标按钮必须有 `Label`；状态用颜色/透明度/轮廓/填充表达。`better-ui` 细节（同心圆角、阴影/结构边线、图片 1px 描边、hover 仅悬停设备、浮层内滚动不透传、图标线宽随字重）作为实现打磨清单。
- 关键控件设置 `TestID`、`Role`、`Label` 供 BDD 稳定选择；不要靠坐标/样式像素断言功能。

**文案与无障碍**

- 不做 i18n：无 `locales/` 目录与生成函数；应用文案放各域文件内常量区（中文），无 copy.go 约定，业务域中文错误文案原样显示；NSGo 内置组件文案随 NSGo 自带语言包。
- 表单错误、加载/空/禁用/部分成功状态按 `docs/features/shared-ui.md`（页面状态优先、应用内通知兜底，见 2026-12-27 决策）与旧 `inline-feedback` 中仍保留的字段/加载错误口径实现；关键图标按钮/弹窗/输入有可访问名称；键盘可完成关键流程（Tab 顺序、Esc、Enter/Return、列表方向键/激活、图表 Left/Right/Home/End）。

## 4. 测试写法（NSGo）

- 根包 `app_test.go` 的 `TestMain` 调用 `nsgotest.Main`（或 `MainFunc` 包 setup/teardown）；`app := nsgotest.Start(t, Root)` / `StartApp(t, App, ...)`；按文本/角色/标签/testID 查找、点击、输入、按键、滚动、等待；需要跨窗口时用 `app.Surface`。
- 无窗口默认用手机 idiom；桌面布局测试传 `nsgotest.Idiom(core.IdiomDesktop)`；需要精确窗口大小用 `nsgotest.Size(1200, 800)`。
- 应用壳测试用 `nsgotest.StartApp(t, App, nsgotest.Size(1200, 800), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))`，用 `app.Surfaces()[0].Config().Main` 断言主 surface；`nsgo.Run` 选项（窗口尺寸/最小约束/标题栏）在 headless 下不可读，以根目录 `window.go` 的 `MainWindowOptions` 声明为准。
- picker 用 `app.PickFiles`/`app.DirectoryPicks` 等 fake，不弹系统面板；剪贴板、链接/打开请求等用 nsgotest 提供的检查面；对话框/菜单用 `Alerts`/`ChoosePopup` 或视图树选择器（按该版本 nsgotest API 确认）。
- 时间：`cx.Now()`/`cx.WallTime()` 驱动逻辑，测试 `app.Advance`/`FastForward`/`WaitFor` 等待后台；不要在组件里用 `time.Now()` 做展示/防抖。
- 图片/Canvas：`app.Find(...).Drawing` 检查绘制操作，`nsgotest.Render` 比对像素需容忍平台差异；不把截图作为功能验收门禁。
- 原生目标测试先 headless 绿，再用 `-target macos -offscreen` 或其真实窗口跑 picker/输入/滚动/对话框等需要系统行为的用例；平台相关代码改动同时 `check -target macos,windows,linux`。
- Windows 本机可用 `go tool nsgo test -target windows . -run <Name> -timeout 120s -v` 跑真实窗口测试（应用壳 SHELL-01 与模式栏切换已验证）；注意 `TestSHELLCustomTitleBarReservesPlatformControls` 是面向 `-target macos` 的断言（用 `Environment.TitleBar` 模拟 macOS 红绿灯位置，`-target` 下 NSGo 不 pin 该字段），在 `-target windows` 下失败属预期，不代表改动引入回归。
- 真实启动验证（核对 `MainWindowOptions` 在真实窗口的效果，nsgotest 之外）：先关闭正在运行的 Reins——NSGo 单实例会把新启动交给已运行实例后退出，探针读到的不是新构建的窗口；判断系统标题栏是否隐藏不能看 Win32 `WS_CAPTION` 样式位（NSGo 保留该位以留下原生最小化/最大化/关闭按钮，样式位为 True 不代表标题栏可见），要靠截图；最小约束用 `SetWindowPos` 缩窗后读回外框尺寸核对（外框 = 内容尺寸 + 不可见的 resize 边框，1200×800 内容实测外框 1216×809）。实例见 [2027-01-01 决策](../decisions/2027-01-01-nsgo-skill-structure-alignment.md)「三轮检查」。
- 业务域测试保留在 `internal/*`，界面层测试在根包与 `internal/ui/*`；文档/测试 ID/BDD 名称保持一致。
- Windows 业务域夹具纪律（根因见 [Windows 测试套件排障记录](../context/2026-11-22-windows-test-suite-green.md) §4、§6）：
  - 路径断言对齐生产的拼接语义：生产用 `support.JoinManifestRelative`（逐段清洗为平台分隔符）时期望不能写 workspace `joinPath`（保留内嵌 `/`），Windows 上两者形态不同；按平台分叉的默认目录（如 Hermes：POSIX `~/.hermes`、Windows `<home>\AppData\Local\hermes`）夹具要用 `hermesHomeDefaultDir()` 这类按 GOOS 取值的 helper，不要硬编码 Unix 路径。
  - TOML 内容断言用 `support.DecodeTOMLMap` 解码后比值，不要假定字符串转义形态（go-toml 实际写出的是字面量字符串 `'C:\…'`，反斜杠不转义，不是 `\\` 转义的基本字符串）。

## 5. 本地构建与安装（不打包分发）

`nsgo.yaml` 关键项（目标）：

```yaml
name: Reins
id: me.kazma.reins
version: 0.3.0
# copyright: ...
appearance: 不设（跟随系统）
icon:
  svg: assets/Icon.svg                 # macOS 形态：留边 squircle，见下方图标说明
  windows: assets/IconWindows.svg      # 近满幅 squircle
  linux: assets/IconLinux.svg          # 近满幅 squircle
build:
  output: dist
  installers: false
  targets: [macos_arm64, macos_x64, windows_x64, linux_x64]
```

- 不写 `sign:` 公证/商店/更新器配置；使用 `nsgo.yaml`（`build.installers: false`）与 `Taskfile.yaml`，不保留旧安装器/平台打包任务配置。
- 应用图标：`assets/` 下只有 SVG 源，由 NSGo 纯 Go 栅格化——macOS 的 `.icns` 由 NSGo 从 `assets/Icon.svg`（824/1024 留边 squircle）生成，不经 `actool`、不需要 Xcode；Windows `.ico` 与 Linux `<id>.png` 分别取 `assets/IconWindows.svg` / `assets/IconLinux.svg`（近满幅 squircle，Windows/Linux 不做系统遮罩也不留边）。不要往 `assets/` 放 `AppIcon.icns`/`AppIcon.icon`/`Icon.png`：自动发现里它们优先于 SVG，会把旧图或 `actool` 路径悄悄带回来（macOS 26+ 对经 `actool` 的预渲染位图会叠浅色底板出现白边）。SVG 只能用 `image/svg` 资产白名单内的特性（路径/基本形状、渐变、`transform`、`<use>`、`clipPath`），filter/mask/text 会直接报错；改图后用 `image/svg.Rasterize` 出预览即构建效果。见 [SVG 应用图标决策](../decisions/2027-01-02-svg-app-icon.md)。
- 第一次构建先跑 `go tool nsgo build -target macos_<arch> -installers=false`（或对应本机目标）确认 `dist/` 下 `.app`/exe/二进制实际路径，再把 Taskfile 安装路径钉死。
- `task build`（参考 `zhimareview/Taskfile.yaml` 形态；Go 的 `amd64` 对应 NSGo target 的 `x64`）：
  - darwin：`target=$(go env GOARCH); [ "$target" = amd64 ] && target=x64; go tool nsgo build -target macos_${target} -installers=false`
  - windows：同上映射后 `go tool nsgo build -target windows_${target} -installers=false`
  - linux：同上映射后 `go tool nsgo build -target linux_${target} -installers=false`
- `task install`：
  - **darwin**：复制构建的 `.app` 到 `~/Applications/Reins.app`；如 `SIGN_IDENTITY` 非空（本机钥匙串 codesign 身份），`codesign --force --sign "$SIGN_IDENTITY"` 重签——稳定签名身份用于保留本地网络/TCC 授权（聚合提供商可能是局域网本地服务）；不设置时保留 `task build` 的 `-sign -` ad-hoc 签名（NSGo 0.8 起 `nsgo build` 不带 `-sign` 时 macOS 产物保持未签名，Taskfile 已显式传 `-sign -`）。
  - **linux**：复制二进制到 `~/.local/bin/reins`；NSGo 构建时写在二进制同目录的 `<id>.png`（512px，由 `IconLinux.svg` 栅格化）→ `~/.local/share/icons/hicolor/512x512/apps/me.kazma.reins.png`；生成 `~/.local/share/applications/me.kazma.reins.desktop`（Name/Exec/Icon/Categories）；有 `update-desktop-database`/`gtk-update-icon-cache` 则刷新。
  - **windows**：`scripts/install-windows.ps1` 复制构建的 `reins.exe` 到 `%LOCALAPPDATA%\Programs\Reins`，创建 Start Menu 快捷方式；`scripts/uninstall-windows.ps1` 清理；不使用安装器、不写注册表卸载项、不做 machine 级安装。
- `task uninstall`：删除上述安装副本/快捷方式/desktop/icon；**保留应用数据**（`Application Support/reins`、`~/.reins/*` 缓存与 `config.yaml`/`providers.yaml` 不动）。
- `.gitignore`：`/dist/`、`.nsgo/`、`.task/`、本地 agent 状态、日志、编辑器/系统文件；不忽略 `assets/` 下的应用图标。
- 参考 `zhimareview` 只借工程形态（Taskfile、本地安装脚本、theme 令牌文件、`docs/architecture.md`/`docs/context/bdd-*.md` 文档组织、无安装器构建）；它是 MyGo 项目，不复制其 API（`mygo.json`、`ui.NewTester`、`ui.Current` 等）。

## 6. 旧 Wails/Vue 清理记录（2026-12-24 已完成）

- 已删除：`frontend/` 整树（含 bindings、组件、TS/CSS/vitest/pnpm 配置）、`build/` 旧打包树、`Taskfile.yml`/`Taskfile.install.yml`、`appinfo.go`/`appinfo_test.go`、旧 `dialog.go` 的 Wails 适配器与旧 `agent-labels.ts` 生成测试；`go.mod`/`go.sum` 无 Wails/前端工具链依赖；相关业务代码注释已去除 Wails 表述。
- 保留/新增：`nsgo.yaml`、`Taskfile.yaml`、`scripts/*.ps1`、`assets/*`、`internal/ui/**`、`docs/architecture.md`、`docs/features/**`、`docs/context/bdd-*.md`、`docs/context/nsgo-parity-matrix.md`、`docs/runbooks/nsgo-development.md`。
- 历史文档：`docs/decisions/2026-11-19-go-wails3-migration.md` 标记被取代；`docs/archive/2026-11-19-wails3-wayland-compat-pending.md` 归档；历史决策/归档仅作背景，不再链接已删除前端文件作为实现依据。
- 验收记录：`gofmt -w .`；`go tool nsgo check -target macos,windows,linux`；`go tool nsgo test`；`go tool nsgo build -target macos_arm64 -installers=false` 通过；`rg -n -i "wails|@wailsio|frontend/bindings|node_modules|vite" --glob '!docs/**' --glob '!DESIGN.md' --glob '!Ref.md'` 无实现残留；`docs/context/nsgo-parity-matrix.md` 功能条目全部 `已覆盖`/`明确移出`，§2–§6 旧清单标记为随旧前端清理删除。
- 删除门禁记录（2026-12-24 复核）：实际删除时矩阵测试名仍有漂移、§8 若干口径未固定，不能追溯宣称删除前门禁已完整满足；随后评审已补齐相关行为/测试并把矩阵 §1 的测试列回写为仓库内真实存在的 Go 函数名（§8 逐项标注已解决项与 NSGo FileName 能力边界，§9 记录删除时序偏差）。

## 7. 术语维护（2026-12-31）

- 除明确否定（如「无前端构建链 / 无前端工程」）与历史描述外，现行代码注释与现行文档统一用「界面 / 界面层」「业务域 / 域 / 域入口」，不用 Wails/Vue 时代的「前端 / 后端」指代当前两层；`AGENTS.md` 与 `GLOSSARY.md` 持有词条与退役说明。
- 历史决策与归档保留原词，并在 `GLOSSARY.md`、`docs/architecture.md`、`docs/features/README.md` 加注「仅作历史背景」；`docs/decisions/` 2026-12-23 之后的现行口径记录已同步改用新词。
- 特例保留：上游字段名 `api_backend`（Grok 配置契约）、`frontend-design` 技能名、`backend` 局部变量/标识符；`docs/context/nsgo-parity-matrix.md` §2–§6 的旧文件清单保留历史原词并标注 `已删除（旧前端清理）`。
- 验证：`gofmt -w .`、`go tool nsgo check`、`go tool nsgo test`（902 passed / 0 failed / 5 skipped）。
