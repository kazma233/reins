# 按 NSGo 技能对齐项目结构：官方主窗口模式与文件粒度

- 日期：2027-01-01
- 状态：已完成（2027-01-01，终验通过；真实启动验证 2027-01-02 补验通过，见「三轮检查」）
- 来源：用户要求按本机 NSGo 技能（`.agents/skills/nsgo`，`references/authoring.md` §Files and packages）调整项目结构

## 背景

NSGo 技能的 authoring 参考对文件组织的要求：一个组件一个文件并以组件命名；多个组件共用的东西单独成文件；复杂组件独立成包；数据文件放 `resources/`、经 `cx.ReadAsset` 读取。对照 Reins 现状的分析结论：仓库骨架已符合技能约定（入口形态、组件模型、分层红线、测试入口均一致），需要调整的是文件粒度、入口模式细节、一处命名碰撞，以及一处文档与实现的矛盾（自绘标题栏，见决策 2）。更正：该结论当时漏看了 shipping 参考的 Layout 表——应用壳位置原先与技能 Layout 表不一致（`Root`/`App` 应在根目录 main 包，当时仍在 `internal/ui/app`），本次同日第二小轮已对齐，见决策 6。

## 决策

### 1. 入口改为官方主窗口模式

- `main.go` 改为 `nsgo.Run(App, MainWindowOptions()...)`；删除 `OpenMainWindow`。
- 根目录 `window.go` 新增：
  - `MainWindowOptions() []nsgo.Option`：`nsgo.WindowSize(1200, 800)`、`nsgo.WindowTitleBar(core.TitleBarHidden, 40)`、`nsgo.WindowConstraints(Min 1200×800)`；
  - `App(app *core.Scope)`：以 `nsgo.SetMainView(app, func(cx) { return Root(cx, nil) })` 挂主视图，`DefaultDeps`（picker 端口等依赖）在主视图 scope 构建——不能绑 app scope：NSGo v0.8.0 在 `nsgo.Run(App)` 下 Windows/Linux 后端以 `Hidden: app != nil` 创建隐藏的 backend root 窗口作 app surface，app scope 发起的 picker 对话框会以隐藏窗口为 owner，Windows/Linux 上失去对主窗口的模态、macOS 从 sheet 变浮动面板（见「二次检查」A1）。
- 可观察契约不变：主窗口标题 `Reins`（系统标题由 `nsgo.yaml` name 提供）、内容 1200×800、最小 1200×800、系统标题栏隐藏 + 40pt 自绘标题栏（`app-titlebar`）。
- 收益：与 NSGo `template/desktop` 官方模板一致，主窗口语义归位——nsgotest 的 `Surfaces()[0]` 即主 surface、`-target` 步骤作用于主窗口；后续可接 `desktop.SetMainWindowFrame` 持久化窗口位置（本次不做）。
- 代价/证明缺口：`nsgo.Run` 选项在 headless nsgotest 下不可读——headless 下 `nsgotest.start` 自建 `RootOptions{Windows: …}`，`nsgo.Run` 的选项进入的是 `backend.Options`，headless 路径根本读不到（`nsgotest.SurfaceConfig` 字段本身完整，只是主窗口记录里 `TitleBar/Constraints` 为零值、`Width/Height` 来自 `nsgotest.Size`），`TestSHELL01StartInSkillsMode` 改为断言主 surface 与自绘标题栏几何；尺寸/最小约束/`TitleBarHidden` 以 `MainWindowOptions` 声明为准，无 headless 断言。

### 2. 自绘标题栏补记

2026-12 起主窗口即以 `TitleBarHidden` + 40pt 自绘标题栏运行（`docs/features/app-shell.md` 与 `docs/context/bdd-app-shell.md` 已按可观察行为记录），但此前无决策记录；`docs/architecture.md` §4.1「不配置自定义无边框标题栏」是过期表述，与实现矛盾，本次一并修正。

### 3. 文件粒度（技能规则落地）

约束：纯文件移动、零行为变化；不改变任何包的对外 API。

- `internal/ui/shared/controls.go` 按组件拆为：`badge.go` / `field.go`（含 `LabeledInput`）/ `secret_input.go` / `field_error.go` / `load_error.go` / `info_tip.go` / `tip_icon_button.go` / `busy_button.go`。
- `internal/ui/workspace/ui_helpers.go` 拆为：`table.go` / `choice_chip.go` / `activity_border.go`（marquee 动画边框组件）/ `confirm_footer.go` / `layout.go`（包内布局与小展示 helper，不与 `internal/ui/shared` 合并）；单调用方的 `previewListStyle` 移入 `skill_preview.go`、`disclosureBodyIndent` 移入 `source_associated_dialog.go`、`pathCountText` 移入 `skills_panel.go`；`skill_manage_dialog.go` 分出 `skill_manage_apply.go`（canApply/apply/conflict）与 `skill_manage_remove.go`（remove 确认）。
- `internal/ui/providers`：`dialogs_extra.go` 拆为 `fetch_models_dialog.go` / `manual_model_dialog.go` / `models_dev_dialog.go`；`apply_dialogs.go` 拆为 `apply_target_dialog.go` / `apply_dialog.go` / `sync_dialog.go` / `reasoning_hint.go` / `apply_notes.go`；`controller.go`（1788 行）拆为 `controller.go`（结构体、状态装配、`runProvidersAction`）+ `signals.go` / `edit_form.go` / `edit.go` / `fetch_models.go` / `manual_model.go` / `models_dev.go` / `apply.go` / `sync.go` / `tools.go` / `remove.go` / `list_filter.go`；`model.go`（1342 行）拆为 `target.go` / `reasoning_levels.go` / `apply_model.go` / `sync_model.go` / `tool_default.go` / `provider_form.go` / `fetched_models.go`。

### 4. 不拆 `internal/ui/workspace` 子包

Skills 与 MCP 两页共用 `workspaceVM` 类型（skills 侧 18 处、mcp 侧 17 处引用）及 `runAction`/`scopedAction`/`actionOptions`/`projectComposer*`/`fieldErrors` 等动作机制，运行时各自实例、不共享状态。拆子包需要大批量导出 VM 内部成员，是为分包而污染 API，故否决。`docs/architecture.md` 原表述本就允许按文件拆 skills/mcp；包本身已是「复杂组件独立成包」，落地为包内文件按 `skill_*`/`mcp_*` 前缀分组。

### 5. 命名

- `internal/ui/providers` 的控制器类型 `workspace` 与 `internal/ui/workspace`（Skills/MCP 界面包）、`internal/workspace`（业务域）三者撞名，控制器类型改为 `pane`；接收者变量名不动，避免大范围文本替换风险。
- `internal/workspace/link_unix.go` 的构建约束是 `!windows` 而非 `unix`，文件名改为与约束一致。

### 6. 应用壳搬到根 main 包（同日第二小轮）

- 动机：NSGo 技能 `references/shipping.md` 的 Layout 表规定应用壳放根目录 `package main`——`app.go`（或 `main.go`）承载 `Root`/`App`，`main` 调 `nsgo.Run`。决策 1 落地时应用壳仍在 `internal/ui/app`，与该表不一致；本轮把应用壳整体搬到仓库根目录。
- `internal/ui/` 下的 feature 包不是技能要求，是 Reins 自己的分层：feature 两两禁止依赖、`internal/ui/shared` 不依赖 feature 等红线靠 Go 包边界强制；这与技能「应用导入的包放在同一模块」不冲突，故保留。
- 落地：`internal/ui/app` 删除，文件搬为根目录 `main.go`（仅 `main`：`logger.Init` + `nsgo.Run(App, MainWindowOptions()...)`）、`window.go`（窗口契约常量 + `MainWindowOptions` + `App`）、`shell.go`（`Mode`/`appState`/`Root`/自绘标题栏/模式栏/主内容区）、`deps.go`（`Deps`/`DefaultDeps` 组合根）、`about.go`（关于页）、`dialog_port.go`（NSGo picker 适配 `workspace.DialogPort`）；测试为 `app_test.go`/`shell_test.go`/`dialog_port_test.go`/`system_proxy_test.go`。纯移动：`app.go` 拆 `shell.go`/`deps.go`/`about.go` 仅把包文档改写为中文文件注释（3 行英文 → 2 行中文）；`dialog_port.go` 与 `app_test.go`/`dialog_port_test.go`/`system_proxy_test.go` 在搬包时仅改 package 子句（`dialog_port_test.go` 之后另做了 helper 抽取与新增测试，见二次检查）；`window.go`/`shell_test.go` 的内容变更属决策 1，搬包时同样只多改 package 子句。
- 路由规则不变，主体改名：根 `main` 包是唯一知道全部 feature 的包；依赖方向为根包依赖 feature，feature 不依赖根包（也无法依赖 main 包）。
- 被否决的替代方案：把 feature 包摊平进 main 包会丢包级隔离（两两禁止依赖等红线无法再靠编译器强制）；按功能归组为 `internal/<feature>/ui` 需重写全部分层红线，且会让业务域与 NSGo 界面代码同树，违背「业务域纯 Go 不导入 NSGo」的既有边界。

## 保持不变（显式）

- 无 `locales/` 目录与生成函数：对 NSGo 本地化约定的显式偏差，见 [2026-12-23 决策](2026-12-23-nsgo-native-ui.md)。
- 业务域内 `go:embed` 数据文件（`internal/providers/codex_prompt.md`、`internal/agents/icons/*.svg`）不迁移到 `resources/`：业务域不导入 NSGo，`cx.ReadAsset` 不可用；技能的 `resources/` 约定只适用于界面层组件。
- `core.Dynamic` 的使用不在本轮范围。
- `internal/ui/sessions/styles.go` 与 `usage/styles.go` 各自的 `mediumCaption` 语义不同（一个是 caption 字型 Style，一个保留原字型加等宽数字），不是重复实现，不合并。

## 卫生

`.gitignore` 删除 4 条 Visual Studio 残留（`*.suo`/`*.ntvs*`/`*.njsproj`/`*.sln`），保留 `*.sw?`（vim 交换文件通配，与 Vue 无关，原把它算作 Vue 残留并删除属口径错误，二次检查纠正后恢复）；空目录 `bin/`、`build/` 已删。

## 影响面

- `main.go`、根目录 `window.go`/`shell.go`/`deps.go`/`about.go`/`dialog_port.go` 与 `app_test.go`/`shell_test.go`/`dialog_port_test.go`/`system_proxy_test.go`：主窗口入口模式（决策 1）、`TestSHELL01StartInSkillsMode` 改断言主 surface 与自绘标题栏几何，以及应用壳搬到根 main 包（决策 6）；`internal/ui/app` 已删除。`dialog_port_test.go` 另做 helper 抽取，并新增 `TestNSGODialogPortBoundToMainViewScopeDeliversPicks`（自 `TestNSGODialogPortBoundToAppScopeDeliversPicks` 改名）与 `TestNSGODialogPortReportsCancelledPick`（见二次检查）。
- `internal/ui/shared`、`internal/ui/workspace`、`internal/ui/providers`：文件粒度（决策 3）与控制器类型命名（决策 5）。
- `internal/workspace`：`link_unix.go` 文件名（决策 5）。
- `.gitignore`：卫生清理。
- `internal/ui/providers`、`internal/providers` 的测试文件：runbook §3 文件命名规则落到测试侧，`flows_extra_test.go` 与 `providers_misc_test.go` 按内容拆分（评审处置，见三轮检查）。
- 文档：`docs/architecture.md`（含 §2.2 文案常量表述修正：原文「可放各域的 `copy.go` 或 shared」与实现不符——仓库从无 `copy*.go`，改为「放各域文件内常量区，无 copy.go 约定」）、`docs/runbooks/nsgo-development.md`（§3 文件组织清单为本次新增，并同步同一表述）、`docs/features/app-shell.md`、`docs/features/providers.md`、`docs/context/nsgo-parity-matrix.md`；`AGENTS.md`/`GLOSSARY.md` 的界面层与路由措辞（决策 6）。

## 验证结果（2027-01-01，Windows x64，NSGo v0.8.0）

- `gofmt -l .` 为空。
- `go tool nsgo check -target macos,windows,linux`：6 个 vet 变体（macos_arm64/x64、windows_x64/arm64、linux_x64/arm64）全部通过。
- `go tool nsgo test`：**887 passed / 11 failed / 7 skipped**；11 个失败与本轮改动前基线逐名一致（全在业务域 `internal/providers`、`internal/workspace`，Windows 环境问题：5 个 git 浅克隆在临时目录写 keep-file 失败 `cannot write keep file` / `invalid index-pack output`，其余为 DSH profile 目录发现与路径的 Windows 行为差异）。名单：`TestCodexApplyWritesCatalogBeforeConfig`、`TestDshProfilesDiscoveryReadErrorExposed`、`TestListProfileDirectoriesFilters`、`TestSyncDetectedMcpPathsAddsOnlyExistingGlobalConfigFiles`、`TestDshMcpPathPresetsPerProfile`、`TestShallowCloneRefreshCreatesShallowCacheAndForceReplaces`、`TestSyncSkillSourcesDue12HoursAndFailureRefreshesGlobalTime`、`TestSyncSkillSourcesPartialFailureAndForceGlobal`、`TestRefreshGitSkillSourceOnlyUpdatesItselfAndNotGlobalTime`、`TestDiscoverGitSkillsRefreshFlagControlsFetchAndGlobalTime`、`TestEmptyMcpPathConfigFallsBackToBuiltinDefaultsByName`。
- 界面层包全绿：app 13、shared 36、workspace 85、providers 83。
- `go tool nsgo test -target windows -run "TestSHELL01|TestSHELLCustomTitleBar|TestRailModesSwitch" ./internal/ui/app`（真实 Windows 窗口；决策 6 之前执行，该路径已随决策 6 消失，现为根包 `.`）：`TestSHELL01StartInSkillsMode`、`TestRailModesSwitchAndAboutSelected` 通过；`TestSHELLCustomTitleBarReservesPlatformControls` 失败属预期——该用例用 `Environment.TitleBar` 模拟 macOS 红绿灯位置，`-target` 下 NSGo 不 pin 该字段，是面向 `-target macos` 的断言，本轮未改、与入口改动无关。
- 纯移动证明：对 shared（318 行）、workspace（9916 行）、providers（5427 行，HEAD 侧套用改名后）做归一化逐行比对，diff 全部为空。
- 真实启动探针（构建后启动读窗口样式/标题/最小约束）：2027-01-01 未执行成功——用户自己的 Reins 实例正在运行，NSGo 单实例把第二个启动交给已运行实例后退出；当时 `MainWindowOptions()` 三条 Run 选项的运行时效果只有「三目标编译 + 官方模板同形 + `-target windows` 真实窗口测试证明 `App` + `SetMainView` 能在真实窗口打开主视图」三类间接证据，没有直接断言。**已于 2027-01-02 补验通过**：关闭运行中的实例后重新构建并真实启动，用 Win32 读取主窗口 + 截图核对标题、最小约束与自绘标题栏，证据见「三轮检查（2027-01-02）」。
- `core.App().Name` 在 headless 测试二进制里为空（NSGo 只给 build/dev 注入 identity ldflags），SHELL-01 没有窗口标题断言。
- 决策 6（应用壳搬到根 main 包，同日第二小轮）验证：`gofmt -l .` 空；`go tool nsgo check -target macos,windows,linux` 6 个 vet 变体全过；`go tool nsgo test` **887 passed / 11 failed / 7 skipped**，11 个失败与改动前基线逐名一致（全在业务域，Windows 环境问题）；`go tool nsgo test -target windows -run "TestSHELL01|TestRailModesSwitch" -timeout 120s -v .` 在真实 Windows 窗口 2/2 通过。

## 二次检查（2027-01-01）

独立审查对本决策全轮次的复核发现与处置；代码修正由并行改动落地，文档同步在此记录。

### 发现

- A1（最重要）：`App` 在 app scope 构造 `DefaultDeps` 使 picker 端口绑定 app scope，是行为回归——NSGo v0.8.0 在 `nsgo.Run(App)` 下 Windows/Linux 后端以 `Hidden: app != nil` 创建隐藏的 backend root 窗口作 app surface（`internal/backend/run_windows.go:19`、`windows.go:60` 注释 "keeps the backend's root window off the screen as the app's own surface"），`core/window.go:842` 的 `SetMainView` 用 `openWindow` 另开可见主窗口；app scope 发起的 picker 请求由隐藏窗口处理、对话框 owner 是隐藏窗口：Windows/Linux 上系统对话框不再对主窗口模态，macOS 从 sheet 变浮动面板。改动前端口绑在可见窗口内容 scope。
- A2：决策 6「`window.go`/`shell_test.go` 只多改了 package 子句」不实——两者在决策 1 那一步已被重写（`window.go` 删 `OpenMainWindow`、新增 `MainWindowOptions`+`App`；`shell_test.go` 重写 `TestSHELL01StartInSkillsMode`），搬包时才只多改 package 子句，决策 6 已按此修正。
- A3：「主窗口 `SurfaceConfig` 只暴露 ID/Kind/Main」不实——`nsgotest.SurfaceConfig` 字段完整（`nsgotest/surface_records.go:21-49`）；headless 读不到 Run 选项的真实原因是 `nsgotest.start` 自建 `RootOptions{Windows: …}`（`nsgotest.go:1076-1079,1151`），`nsgo.Run` 的选项进入 `backend.Options`、headless 路径读不到，决策 1 已改为该因果表述。
- B1：runbook §4 的 `nsgotest.Environment{OS: …, Idiom: …}` 是语法错误，正确写法是函数调用 `nsgotest.Environment(core.Environment{…})`。
- B2：`docs/architecture.md` §2.4 的 `nsgo.SetMainView(app, Root)` 简化写法与修复后的 `App` 不一致。
- B3：验证结果保留了决策 6 之前针对 `./internal/ui/app` 路径的命令记录，该路径已随决策 6 消失，已加限定。
- B4：`.gitignore` 删除的 `*.sw?` 是 vim 交换文件通配、与 Vue 无关，不应删（正在恢复）；「卫生」段与本矩阵对应行的口径已改为「删除 4 条 Visual Studio 残留，保留 `*.sw?`」。
- B5：`dialog_port_test.go` 的取消分支此前无断言。

### 处置

- A1：picker 端口改回主视图 scope 绑定——`App` 改为 `nsgo.SetMainView(app, func(cx) { return Root(cx, nil) })`，`DefaultDeps` 在主视图 scope 构建，与改动前等价；`TestNSGODialogPortBoundToAppScopeDeliversPicks` 改名为 `TestNSGODialogPortBoundToMainViewScopeDeliversPicks`（接线：`StartApp` + `SetMainView` 视图函数里 `NewDialogPort(cx)`），并新增 `TestNSGODialogPortReportsCancelledPick`（fake 返回空 → `folder-cancelled`/`file-cancelled`），后者同时覆盖 B5。
- A2/A3/B1/B2/B3/B4：本文档、`docs/context/nsgo-parity-matrix.md`、`docs/runbooks/nsgo-development.md`、`docs/architecture.md` 的对应表述修正；`.gitignore` 恢复 `*.sw?`（并行改动）。

### 独立审查确认项（复核成立）

纯移动声称经独立归一化比对全部成立；关窗退出语义新旧一致（默认 `ShutdownOnLastWindowClose`）；`nsgo.WindowSize`/`WindowTitleBar`/`WindowConstraints` 经 `core.SetMainView` 的 `openWindow(opts)` 作用于可见主窗口；主窗口标题三平台均来自 `core.App().Name`（`nsgo.yaml` name），与旧常量 `WindowTitle` 当前一致、改名需同步两处；AGENTS.md/GLOSSARY.md/architecture.md/runbook/features/矩阵提到的路径全部存在；无 CRLF/BOM、无杂物文件。

### 修复前复验（修复实施前的一次复验，Windows x64）

- `gofmt -l .` 为空；`go tool nsgo check -target macos,windows,linux` 6 个 vet 变体全部通过。
- `go tool nsgo test` 全量 **889 passed / 10 failed / 7 skipped**（比上一轮多 1 个新测试；基线失败 `TestSyncSkillSourcesPartialFailureAndForceGlobal` 该次转绿，属 git 临时目录环境抖动，无新增失败）。
- `go tool nsgo test -target windows` 下 `TestSHELL01StartInSkillsMode` 与 picker 接线测试通过。

- 修复后终验（2027-01-01，Windows x64，NSGo v0.8.0）：`gofmt -l .` 为空；`go tool nsgo check -target macos,windows,linux` 6 个 vet 变体全部通过；`go tool nsgo test` **889 passed / 11 failed / 7 skipped**——11 个失败与改动前基线逐名一致（无新增；此前一次复验中转绿的 `TestSyncSkillSourcesPartialFailureAndForceGlobal` 本次再次失败，确认为环境抖动），通过的 889 = 基线 887 + 本轮新增 2 个测试（`TestNSGODialogPortBoundToMainViewScopeDeliversPicks`、`TestNSGODialogPortReportsCancelledPick`）；`go tool nsgo test -target windows -run "TestSHELL01|TestNSGODialogPort" -timeout 120s -v .` 在真实 Windows 窗口 5/5 通过（4 个 picker 端口用例 + SHELL-01）。

## 三轮检查（2027-01-02）

对前两轮遗留项的收口：补齐真实启动验证、删除零调用方代码、诊断并处置 Windows 基线 11 个失败。代码修正与本节同步落地。

### 真实启动验证（关闭「验证结果」的证明缺口）

- 前置：用户关闭运行中的 Reins 实例（2027-01-01 探针未成功的原因正是 NSGo 单实例把第二个启动交给已运行实例后退出），`go tool nsgo build -target windows_x64 -installers=false` 重新构建，真实启动 `dist/Reins-0.3.0-windows_x64/Reins.exe`，用 Win32 读取主窗口并截图核对。
- 证据：
  - 标题 `Reins`（来自 `nsgo.yaml` name）；
  - 初始外框 1216×809（= 1200×800 内容 + 不可见的 resize 边框）；
  - `SetWindowPos` 尝试缩到 600×400 后窗口保持 1216×809（最小约束 1200×800 生效）；
  - 截图确认系统标题栏隐藏、顶部为应用自绘 40pt 标题栏（品牌 `Reins` 在左、Windows 原生最小化/最大化/关闭按钮在右）、左侧模式栏、默认选中 Skills 页。
- 排障提示：Win32 `WS_CAPTION` 样式位仍为 True——NSGo 保留该位以留下原生窗口按钮，样式位不能证明标题栏是否可见，必须靠截图（已记入 runbook §4）。
- 至此 `MainWindowOptions()` 三条 Run 选项（`WindowSize`/`WindowConstraints`/`WindowTitleBar`）均有真实窗口直接证据，可观察契约与决策 1 的声明一致。

### 零调用方代码删除

- `internal/ui/workspace/layout.go`：`truncatingCaptionStyle`（var 块内）、`boundedBadge`（函数）；`internal/ui/providers/target.go`：`entryStatusLabels`（map）。
- 删前核实：条目状态标签「已应用/配置有偏差/外部配置」的显示逻辑在各处内联判断（`list_filter.go`、`apply_target_dialog.go`、`tool_drawer.go`），该 map 未被任何代码读取，删除不影响功能。
- 删除后 `internal/ui` check 通过，workspace + providers 共 168 个测试全绿。

### Windows 基线 11 个失败：三个根因与处置

独立诊断 agent 只读诊断、验收方复核；根因细节与数字见 [Windows 测试套件排障记录](../context/2026-11-22-windows-test-suite-green.md) §6。

| 根因 | 性质 | 测试数 | 处置 |
| --- | --- | --- | --- |
| A. `nsgo test` 临时根长，git 浅克隆的 keep 文件路径达 260–267 字符（本机 git 2.56.1 未设 `core.longpaths`，259 过、260 起失败） | 环境 | 5 | 不改代码，只记文档（用户决定） |
| B. `support.ListProfileDirectories` 在 Windows 把「路径是文件」的 NotExist 类错误吞成空 | 产品 bug | 3 | 已修：NotExist 分支 `os.Stat` 复核确实不存在才返回空（`internal/support/profiles.go`） |
| C. 夹具移植 bug：拼接语义、Hermes 默认目录、TOML 序列化形态 | 测试 | 3 | 已修，生产行为正确 |

- A（均在 `internal/workspace`）：`TestShallowCloneRefreshCreatesShallowCacheAndForceReplaces`、`TestSyncSkillSourcesDue12HoursAndFailureRefreshesGlobalTime`、`TestSyncSkillSourcesPartialFailureAndForceGlobal`、`TestRefreshGitSkillSourceOnlyUpdatesItselfAndNotGlobalTime`、`TestDiscoverGitSkillsRefreshFlagControlsFetchAndGlobalTime`。生产 app 目录下 keep 路径约 150–165 字符，不受影响；`TestSyncSkillSourcesPartialFailureAndForceGlobal` 恰在 260 边界、约六成失败（前两轮复验中该用例时而转绿即此抖动）。
- B：`TestListProfileDirectoriesFilters`、`TestDshProfilesDiscoveryReadErrorExposed`、`TestDshMcpPathPresetsPerProfile`。
- C：`TestEmptyMcpPathConfigFallsBackToBuiltinDefaultsByName`（`internal/workspace/workspace_test.go`）、`TestSyncDetectedMcpPathsAddsOnlyExistingGlobalConfigFiles`（`internal/workspace/detected_paths_test.go`）、`TestCodexApplyWritesCatalogBeforeConfig`（`internal/providers/providers_codex_test.go`）。
- 处置结果：B、C 共 6 个测试修复后转绿；A 5 个在本机默认环境仍会失败，两种解法（`GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.longpaths GIT_CONFIG_VALUE_0=true`，或短 `GOTMPDIR` 如 `D:\t`）均实测有效、本机均未采用。
- 用户决定：A 只记文档，不改代码。
- 影响文件：`internal/support/profiles.go`（B）；`internal/workspace/workspace_test.go`、`internal/workspace/detected_paths_test.go`、`internal/providers/providers_codex_test.go`（C）；`internal/ui/workspace/layout.go`、`internal/ui/providers/target.go`（零调用方删除）。文档：排障记录 §6、runbook §1/§4、矩阵第三十一轮。

### 终验

- 终验（2027-01-02，Windows x64，NSGo v0.8.0）：`gofmt -l .` 为空；`go tool nsgo check -target macos,windows,linux` 6 个 vet 变体全部通过；`go tool nsgo test` **896 passed / 4 failed / 7 skipped**，无新增失败。基线 11 个失败中 6 个已修复转绿（B 3 个 + C 3 个）；`TestSyncSkillSourcesPartialFailureAndForceGlobal` 属 A 类 MAX_PATH 环境项、按随机后缀位数抖动（约六成失败），本次恰好通过；剩余 4 个失败全部是 A 类环境项：`TestDiscoverGitSkillsRefreshFlagControlsFetchAndGlobalTime`、`TestRefreshGitSkillSourceOnlyUpdatesItselfAndNotGlobalTime`、`TestShallowCloneRefreshCreatesShallowCacheAndForceReplaces`、`TestSyncSkillSourcesDue12HoursAndFailureRefreshesGlobalTime`。

### 错误文案优化（审查 S3 处置，2027-01-02）

独立审查对本节复核提出 profile 目录读取失败的文案可读性问题：Windows 上「路径是文件」的系统原话是「找不到路径」，用户会误以为路径丢了。已处置：

- `internal/support/profiles.go`：`ListProfileDirectories` 在 `os.ReadDir` 失败后用 `os.Stat` 复核——路径确实不存在返回空；路径存在但不是目录返回新导出的 `support.ErrNotDirectory`（文案「该路径不是目录（请检查是否被同名文件占用）」）；其余读取错误原样返回。
- 两个调用方错误文案由 `读取 <工具> profile 目录失败：<DisplayPath>` 改为 `读取 <工具> profile 目录失败：<DisplayPath>：<原因>`（`%w` 包装，`errors.Is(err, support.ErrNotDirectory)` 可判）：`internal/workspace/profile_paths.go`（工具名取 `spec.Label`，如「读取 DeepSeek Harness profile 目录失败」）与 `internal/providers/app_dsh.go`（「读取 dsh profile 目录失败」）。
- 测试：`internal/support/profiles_test.go` 的「普通文件」段改断言 `errors.Is(err, ErrNotDirectory)`；`internal/providers/providers_dsh_profiles_test.go` 与 `internal/workspace/dsh_profile_mcp_test.go` 在原有前缀断言外追加「含“不是目录”」与 `errors.Is`。
- 验证（2027-01-02，Windows x64）：TDD 红→绿——先只改三个测试文件时编译失败（哨兵尚未定义），补上零行为的 `ErrNotDirectory` 声明后拿到真实行为红（`ListProfileDirectories` 返回系统原话 `The system cannot find the path specified`，两个调用方文案不含「不是目录」），实现后 3/3 通过；`gofmt -l .` 为空；`go tool nsgo check -target macos,windows,linux` 6 个 vet 变体通过；`go tool nsgo test ./internal/support ./internal/providers` 195 passed；`go tool nsgo test -run "TestDsh|TestMCP21|TestSyncDetectedMcpPaths" ./internal/workspace` 18 passed；全量 **895 passed / 5 failed / 7 skipped**，5 个失败全部是 A 类 MAX_PATH 环境项（抖动用例 `TestSyncSkillSourcesPartialFailureAndForceGlobal` 本次落在失败侧），无新增失败。
- 文案约定已同步 `docs/features/workspace-mcp.md` §4.4 与 `docs/features/providers.md` §7（DSH profile 维度）。

### 评审处置（2027-01-02，两轴代码评审）

以本文档为规格、以 `AGENTS.md`/runbook/NSGo 技能为标准做两轴评审：规格轴无缺失、无实现错误；两轴合计 7 项 P3（无 P0–P2），处置如下，均不改用户可观察行为。

- 注释：`main.go` 包注释由英文改中文（与决策 6 对 `shell.go` 的处理一致）；`window.go` `WindowTitle` 补注释说明与 `nsgo.yaml` name 的联动义务（系统标题来自 nsgo.yaml，常量只喂自绘标题栏）。
- 文档先行门禁补件：`ErrNotDirectory` 错误文案契约同步到 BDD——`docs/context/bdd-providers.md` PROV-01 失败分支注明显示域入口错误原话、PROV-22 Given/Then 补「profiles 路径被同名普通文件占用」与整次报错文案；`docs/context/bdd-workspace-mcp.md` MCP-05 预设加载与 MCP-20 同步检测补错误原话格式。矩阵 PROV-22 测试列补 `TestDshProfilesDiscoveryReadErrorExposed`；「影响面」补记 `copy.go` 表述修正。
- 命名规则落到测试文件（runbook §3 禁 `extra`/`misc` 文件名，此前只清了源文件）：
  - `internal/ui/providers/flows_extra_test.go` 拆为 `flows_edit_test.go`（PROV-02/03）、`flows_fetch_models_test.go`（PROV-06）、`flows_models_dev_test.go`（PROV-08 与唯一调用它的 `startCapturedProvidersApp`）；`TestPROV10AdditiveHintsAndSyncPreviewRetry` 并入 `flows_apply_test.go`（其余 PROV-10 用例所在）。
  - `internal/providers/providers_misc_test.go`（24 个测试）拆为 `providers_app_state_test.go`（能力表/默认思考等级回读/定点反显一致性/漂移与协议门控）、`providers_entry_policy_test.go`（注册键前缀、平台删除门控）、`providers_preview_test.go`（预览原文与 `previewFileBySuffix`/`renderAllPreviews`）、`providers_toml_lossless_test.go`（7 个 TOML 无损编辑用例）、`providers_external_entries_test.go`（8 个外部条目用例）；`assertStringSlice` 移入共享夹具 `isolated_test.go`。
  - 纯移动证明：拆分前后归一化逐行比对，界面包除 package/import/空行外 diff 为空；域包另只差旧文件头与两条分节横幅（删）及 5 个新文件头注释（增）；测试函数数前后一致（5 + 1、24）。
- 大文件记入架构评审 backlog（`docs/context/2026-10-12-architecture-review-backlog.md` 第 11 项）：`skill_manage_dialog.go` 1366 行、`mcp_path_dialog.go` 951、`source_associated_dialog.go` 892、`skills_panel.go` 869；NSGo 规则无行数上限，本轮不拆。
- 验证（2027-01-02，Windows x64，NSGo v0.8.0）：`gofmt -l .` 为空；`go tool nsgo check` 通过；`go tool nsgo test` 全量 **896 passed / 4 failed / 7 skipped**，与三轮检查终验逐名一致——4 个失败均为 A 类 MAX_PATH 环境项（`TestShallowCloneRefreshCreatesShallowCacheAndForceReplaces`、`TestSyncSkillSourcesDue12HoursAndFailureRefreshesGlobalTime`、`TestRefreshGitSkillSourceOnlyUpdatesItselfAndNotGlobalTime`、`TestDiscoverGitSkillsRefreshFlagControlsFetchAndGlobalTime`），无新增失败；拆分涉及的 `internal/providers`、`internal/ui/providers` 与根包均重新执行。

## 发现但未处理

以下两项在 2027-01-01 结构轮中只记录未修（零行为变化的结构轮不夹带清理），已在后续轮次处置，见各条附注：

- 零调用方代码（grep 复核后确认）：`internal/ui/workspace/layout.go` 的 `truncatingCaptionStyle` 与 `boundedBadge`；`internal/ui/providers/target.go` 的 `entryStatusLabels`。——已于 2027-01-02 删除，见「三轮检查」。
- 本机 Windows 基线 11 个域内失败：与本轮无关、与本轮前基线逐名一致，名单见上文「验证结果」。——已于 2027-01-02 诊断并处置：B、C 共 6 个已修，A 5 个为 MAX_PATH 环境项只记文档（见「三轮检查」与排障记录 §6）；「验证结果」当时归因的「Windows 环境问题」只对 A 成立，B 是产品 bug、C 是夹具移植 bug。

## 非目标

- 不拆 `internal/ui/workspace` 子包（决策 4 否决）。
- 不改窗口可观察契约（标题/尺寸/最小约束/自绘标题栏均不变）。
- 不接 `desktop.SetMainWindowFrame` 持久化窗口位置。
- 不处理 `core.Dynamic` 的使用；不合并 sessions/usage 的 `mediumCaption`。
- 零行为变化：2027-01-01 的结构轮只调结构与命名，不改任何用户可观察行为；三轮检查（2027-01-02）对 `ListProfileDirectories` Windows 吞错的修复是独立的产品 bug 修复，不在此承诺内（见「三轮检查」）。
