# NSGo 原生 UI 重写功能覆盖矩阵

本文件是 Reins 从 Wails + Vue 3 重写为 NSGo 原生 Go UI 时**功能不遗漏的唯一清单**。任何实现改动前先在此定位条目并完成文档先行门禁（见 [nsgo-development](../runbooks/nsgo-development.md)）。功能规格见 [docs/features/README.md](../features/README.md)，场景见 [docs/context/bdd-*.md](bdd-app-shell.md)，架构与边界见 [docs/architecture.md](../architecture.md) 与 [决策记录](../decisions/2026-12-23-nsgo-native-ui.md)。

## 0. 状态图例与使用规则

| 状态 | 含义 |
|---|---|
| `已覆盖` | NSGo UI 实现 + 对应 BDD/Go 测试已通过，旧入口已删除或不再可达；必须同时更新测试名与证据 |
| `明确移出` | 不再提供的能力/实现物；必须写明替代或移除理由、对应决策，不得静默遗漏 |
| `已删除（旧前端清理）` | 旧 Wails/Vue 文件、测试或样式已随 `frontend/`/`build/` 删除（2026-12-24）；仅保留在 §2–§6 作为历史去向记录 |

> 删除时序记录（2026-12-24）：旧 `frontend/` 与 `build/` 已实际删除；删除当时矩阵仍存在测试名与实际 Go 函数漂移、§8 若干协议/口径未书面固定的问题，不能追溯声称删除前门禁已完全满足。随后评审已补齐/修复相关行为并把 §1 的测试列回写为仓库内真实存在的测试函数名；本矩阵现在区分「实际测试证据」与「历史门禁执行偏差」。

规则：

- 实现顺序按门禁：功能说明 + BDD + 本矩阵条目 → 失败测试 → 实现 → 测试通过 → 更新规格与矩阵状态。
- 旧 Wails/Vue `frontend/` 与 `build/` 已于 2026-12-24 移除；不得让 `internal/*` 业务域依赖 NSGo，或 UI feature 包互相依赖。
- 旧功能数量基线：`frontend/src` 199 个文件（71 `.vue` / 101 `.ts`（含 41 个 `*.test.ts`）/ 27 `.css`，含 18 个 `*Dialog`/抽屉类组件、38 个 composable 文件）；旧导出方法 63 个（session 9、workspace 42、providers 11、AppInfo 1）。清点日期 2026-12-23。
- 自动化验证口径：NSGo `go tool nsgo test` + Go 域测试；不做安装器分发打包（本地 `task build`/`task install` 仍保留）；旧 `frontend` 及其测试已随旧前端清理删除。
- **状态阅读说明**：§1 的场景条目反映已实现 UI 与测试证据；§2–§6 的旧 Vue 组件、TS/CSS、测试清单与旧导出方法清单保留作历史去向记录，其中旧文件/测试状态为 `已删除（旧前端清理）`，能力条目 `保留` 表示已迁移到 Go 域入口。

## 1. 功能条目覆盖矩阵（121 个场景 ID）

### 1.1 应用壳（SHELL，9 项）

对应：[features/app-shell.md](../features/app-shell.md) / [bdd-app-shell.md](bdd-app-shell.md)。旧入口：`frontend/src/App.vue`、`app/app-mode.ts`、`app/components/AppModeRail.vue`、`AboutWorkspace.vue`、`app/api.ts`。

| ID | 功能约束摘要 | 新 UI 目标（`internal/ui/...`） | 实际测试 | 状态 |
|---|---|---|---|---|
| SHELL-01 | 启动进入 Skills 模式（标题 Reins、1200×800、最小同尺寸、自绘标题栏并保留平台窗口按钮） | 根 `main` 包根 scope + `nsgo.Run(App, MainWindowOptions()...)` + `nsgo.SetMainView` | `TestSHELL01StartInSkillsMode`、`TestSHELLCustomTitleBarReservesPlatformControls` | 已覆盖（`nsgo.Run` 窗口选项运行时效果无 headless 直接断言，缺口见第三十轮验证结果） |
| SHELL-02 | 模式栏六项（Skills/MCP/模型配置/历史会话/会话统计/关于）切换、选中态、键盘可达 | `app` 模式导航 | `TestRailModesSwitchAndAboutSelected` | 已覆盖 |
| SHELL-03 | 历史会话离开模式销毁、重进重载；页面内列表↔详情保留列表滚动与行视图、同会话详情滚动恢复 | `sessions` 页面 scope 状态控制器、`app` 切页编排 | `TestSESS15ScrollAndStatePreservation`、`TestSESS15ListScrollResetsOnReplace`、`TestSESS18LazyEntryAndLeaveInvalidatesInFlightList`、`TestRailModesSwitchAndAboutSelected` | 已覆盖 |
| SHELL-04 | 其他模式切离后重进重建（筛选偏好除外） | `app` 页面生命周期 | `TestRailModesSwitchAndAboutSelected`、`TestWS08WorkspaceLeaveDiscardsInFlight`、`TestUSAGE01ReentryPreservesPrefsAndReloads`、`TestUSAGE01ReentryDiscardsInFlightLoad` | 已覆盖 |
| SHELL-05 | 关于页版本（`core.App().Version`）与工具清单/链接 | `app` 关于页 | `TestSHELL05AboutVersionAndAgents` | 已覆盖 |
| SHELL-06 | 清空缓存确认后成功（clear 调用 + 关闭弹窗 + 3 秒成功通知，页面不预留成功槽位） | `app` 关于页 + `session.ClearSessionCaches` 入口 + `shared.Notifier` | `TestSHELL06ClearCachesConfirmSuccess` | 已覆盖 |
| SHELL-07 | 取消清空缓存不调用、弹窗可关闭 | `shared` ConfirmDialog + 关于页 | `TestSHELL07ClearCachesCancelDoesNotCall` | 已覆盖 |
| SHELL-08 | 清空缓存失败弹窗保持可重试、错误走应用内通知 `about-clear-error`（常驻手动关闭、不预留错误位） | 关于页 + `shared.Notifier` | `TestSHELL08ClearCachesFailureStaysInDialog` | 已覆盖 |
| SHELL-09 | 清空中 loading 禁止关闭/重复提交 | 关于页 busy 状态 | `TestSHELL09ClearCachesBusyBlocksClose` | 已覆盖 |

### 1.2 共享 UI（UI，12 项 + 控制器单测）

对应：[features/shared-ui.md](../features/shared-ui.md) / [bdd-shared-ui.md](bdd-shared-ui.md)。旧入口：`frontend/src/shared/**`（14 组件 + 12 模块）与公共样式；新目标：`internal/ui/shared`（不依赖任何 feature）。共享组件层见 `docs/context/ui-design-language.md`「自定义组件层与视觉层级」：`PageHeader`/`Card`/`SectionCard`/`Panel`/`Section`/`Inset`/`Dialog`/`Field`/`SecretInput`/`LoadErrorBox`/`ResultBadge`/`InfoTip`/`Notifier`，原生控件用 NSGo `ui`/`base`；视觉层级改版不改 121 个场景行为契约。

| ID | 功能约束摘要 | 新 UI 目标 | 实际测试 | 状态 |
|---|---|---|---|---|
| UI-01 | 对话框焦点陷阱、自动聚焦、关闭恢复焦点 | `shared` Dialog（自定义 shell + `base.Dialog`） | `TestUI01DialogFocusTrapAndRestore` | 已覆盖 |
| UI-02 | 嵌套弹窗按打开顺序叠放、Esc 只关栈顶 | `shared` DialogHost/栈 | `TestPROV09NestedDialogsEscapeCloseOrder`、`TestDialogBusyBlocksCloseAndEscape` | 已覆盖 |
| UI-03 | 遮罩按下/抬起均在外才关；closeDisabled/dismissible 语义；弹窗打开期间 busy/内容/窗口变化不重挂不重播入场动画 | `shared` Dialog | `TestUI03DialogBackdropAndBusyDismiss`、`TestUI03DialogStableMountAcrossBusyAndWindowChanges` | 已覆盖 |
| UI-04 | ConfirmDialog 取消/确认/loading（操作错误由调用方走应用内通知，弹窗不预留错误位） | `shared` ConfirmDialog | `TestConfirmDialogFlow` | 已覆盖 |
| UI-05 | Tooltip 悬停/聚焦/移入、翻面与视口 clamp、Esc 优先级 | `shared` Tooltip（自绘可移入气泡 + NSGo 核心 hint hooks） | `TestUI05TooltipHoverFocusAndEscPriority` | 已覆盖 |
| UI-06 | InfoTip 静态说明不触发父卡片点击 | `shared` InfoTip | `TestUI06InfoTipDoesNotTriggerCard` | 已覆盖 |
| UI-07 | Input/SecretInput 字段错误联动、显示/隐藏密钥（`MaskedFunc` 原地切换不重建输入框） | `shared` Input/SecretInput | `TestFieldLabelErrorAndHidden`、`TestSecretInputToggleKeepsField`、`TestPROV04ProviderMetadataAndSecretInput`、`TestPROV05ModelDirectoryCollapsedSummaryTristateAndSave` | 已覆盖 |
| UI-08 | Select/MultiSelect 选项、搜索、清空、Esc/焦点 | `shared.MultiSelect` + NSGo `ui.Select` | `TestUI08SelectAndMultiSelectBehavior` | 已覆盖 |
| UI-09 | Checkbox 与三态全选（indeterminate 行为，flush 后同步） | `shared` Checkbox/SelectAll | `TestUI09CheckboxIndeterminate` | 已覆盖 |
| UI-10 | ResultBadge / LoadError / FieldError 可访问性 | `shared` 状态组件 | `TestResultBadgeAccessibilityAndTooltip`、`TestFieldLabelErrorAndHidden`、`TestPROV14ToolDrawerEmptyStateAndLoadErrors` | 已覆盖 |
| UI-11 | 滚动容器内浮层定位与边界夹取 | `shared` Overlay（Select/Popover/Tooltip） | `TestUI11PopoversInScrollableContainers` | 已覆盖 |
| UI-12 | 应用内通知 Notifier：错误/警告常驻手动关闭、普通通知 3 秒自动消失、同 ID 替换并重新计时、Success、关闭按钮名称/alert 语义、Esc 与 Dismiss、右下浮层不参与布局、根视图唯一浮层、Topmost 始终盖在 Modal 之上、最大宽 520pt、正文高度上限 220pt 超出滚动 | `shared.Notifier`（NSGo `base/toast` Manager/Stack/Toast + Topmost Overlay） | `TestUI12InAppNotifierLifecycleAndAccessibility`、`TestUI12InAppNotifierStaysAboveModal`、`TestUI12InAppNotifierSameIDReplacementSuccessEscAndDismiss`、`TestUI12InAppNotifierLongDescriptionWraps`、`TestRootMountsSingleNotifierOverlay` | 已覆盖 |
| 逻辑 | latest-wins/error/format/elapsed/paged/infinite-scroll 控制器迁 Go 单测 | `internal/ui/shared` 控制器（`LatestWins`/`PagedMachine`/`LoadElapsed`/`Debouncer`/`Guard`/error/format） | `TestLatestWinsControllerRules`、`TestPagedListControllerRules`、`TestLoadElapsedControllerRules`、`TestDebouncerResetsAndCancels`、`TestFormatTokenCount`、`TestFormatTimestampUnknownAndLocal`、`TestExtractErrorMessageFallback` | 已覆盖 |

### 1.3 历史会话（SESS，18 项）

对应：[features/sessions.md](../features/sessions.md) / [bdd-sessions.md](bdd-sessions.md)。旧入口：`frontend/src/features/sessions/**`（17 `.vue`、15 非测 `.ts`、13 测试）、`internal/session/service.go`（9 方法）。

| ID | 功能约束摘要 | 新 UI 目标（建议视图/控制器） | 实际测试 | 状态 |
|---|---|---|---|---|
| SESS-01 | 进入探测来源、加载态（无“已用时”）、失败仍加载列表、来源选项 disabled、来源下拉/列表行/详情来源字段工具图标 | `sessions` 列表页/探测状态机 | `TestSESS01DetectSourcesAndLoadStates` | 已覆盖 |
| SESS-02 | 同源 no-op 保留；换源清空列表/选中/overview；筛选不清选中回退 | `sessions` store/source 状态 | `TestSESS02SourceSwitchAndSameSourceNoop` | 已覆盖 |
| SESS-03 | 列表分页 20、防抖搜索、追加去重不挪位、滚动加载/自动补拉/错误阻塞/页脚 | `sessions` 列表页 + paged 控制器 | `TestSESS03PagedListAppendDedupAndScrollLoad` | 已覆盖 |
| SESS-04 | 搜索 200ms 防抖、reverse 切换触发 replace、文案 aria 随态 | 列表页工具栏 | `TestSESS04SearchDebounceAndSortToggle` | 已覆盖 |
| SESS-05 | 刷新 takeover 作废旧请求、来源回退不提交 page、detail 联动重载、失败落 listError | 列表页刷新控制器 | `TestSESS05RefreshTakeoverAndSourceFallback` | 已覆盖 |
| SESS-06 | 卡片 meta 顺序/模型角标/归档压缩/token 展示/选中态/页脚四态 | 列表卡片 | `TestSESS06SessionCardMeta` | 已覆盖 |
| SESS-07 | 详情占位/骨架/加载覆盖/错误整块重试/无选中空态/返回列表保留选中/统一页头返回按钮与无独立返回栏 | 详情页/详情加载器 | `TestSESS07SESS08DetailLoadPlaceholderErrorRetryAndFields`、`TestSESSLongDetailFieldsStayInsideOverviewCard` | 已覆盖 |
| SESS-08 | 概览字段与缺省「未知」、token 精确千分位、agent tabs 规则、概览卡无嵌套卡片表面 | 详情概览 | `TestSESS07SESS08DetailLoadPlaceholderErrorRetryAndFields`、`TestSESS08OverviewDefaultsAndAgentTabs`、`TestSESSOverviewHasNoNestedCardSurface` | 已覆盖 |
| SESS-09 | 消息/raw tab、共享 filter 300ms 防抖、不分组过滤、计数/空态、错误、overview 变化重置 | 时间线壳 | `TestSESS09TimelineTabsFilterDebounceAndCounts` | 已覆盖 |
| SESS-10 | 消息各类项渲染/展开交互、时间线行底色与过程组竖线缩进、Markdown GFM+原始 HTML 转义、外链 image 本地策略 | 消息时间线组件 | `TestSESS10MessageTimelineRowsAndMarkdown`、`TestSESSProcessRowsSurfacesAndNesting` | 已覆盖 |
| SESS-11 | 完整分组规则：工具配对/孤儿、子代理 run、family bucket、折叠、process group、搜索文本 | `sessions` 时间线模型（Go 纯函数） | `TestSESS11TimelineGroupingRules`（子测拆全量） | 已覆盖 |
| SESS-12 | Raw 事件卡片、lifecycle 标识、agent chip、payload pre、key/搜索/计数 | 事件时间线 | `TestSESS12RawEventTimeline` | 已覆盖 |
| SESS-13 | Pi 内嵌子代理入口与过程弹窗、用量 chips 规则、嵌套消息渲染 | 子代理过程弹窗 | `TestSESS13PiSubagentEntryAndDialog` | 已覆盖 |
| SESS-14 | Family agent tabs 消歧、按需取消息分组、latest-wins、错误/空/关闭作废 | 子代理服务弹窗 | `TestSESS14FamilySubagentTabsAndDialog` | 已覆盖 |
| SESS-15 | 页面内列表↔详情保持列表挂载与滚动、同会话详情滚动恢复、切会话回顶；离开模式销毁重进重载 | `sessions` 页面 scope + 保持挂载的列表视图 + 滚动状态 | `TestSESS15ScrollAndStatePreservation`、`TestSESS15ListScrollResetsOnReplace`、`TestSESS18LazyEntryAndLeaveInvalidatesInFlightList` | 已覆盖 |
| SESS-16 | paged 控制器门控/takeover/过期丢弃/reset/错误分区/resultKey 断言 | `internal/ui/shared` 控制器 | `TestPagedListControllerRules` | 已覆盖 |
| SESS-17 | 无会话删除入口；旧删除能力不复活 | 全会话页面审计断言 | `TestSESS17NoSessionDeletion` | 已覆盖 |
| SESS-18 | 加载耗时控制器行为（100ms/1 位小数/停止定格/重新激活归零/清理）；生产界面不再展示“已用时” | 共享 elapsed 控制器 | `TestLoadElapsedControllerRules` | 已覆盖 |

### 1.4 会话统计（USAGE，10 项）

对应：[features/usage.md](../features/usage.md) / [bdd-usage.md](bdd-usage.md)。旧入口：`frontend/src/features/usage/**`（3 `.vue`、4 非测 `.ts`、2 测试）+ sessions token 展示 + `GetUsageStats`。

| ID | 功能约束摘要 | 新 UI 目标 | 实际测试 | 状态 |
|---|---|---|---|---|
| USAGE-01 | 首次加载/刷新/错误保留旧数据/重试/筛选偏好跨页保留/进入重拉（首次加载无“已用时”） | `usage` 页面控制器 | `TestUSAGE01RefreshErrorAndRetry`、`TestUSAGE01ErrorFallbackNoPeriod`、`TestUSAGE01ReentryPreservesPrefsAndReloads`、`TestUSAGE01ReentryDiscardsInFlightLoad` | 已覆盖 |
| USAGE-02 | 窗口 1/7/30/90/0、轴补天裁剪、今日 24 小时、shiftDay | `usage` 模型（Go 纯函数） | `TestUSAGE02TimeWindowsAndAxis` | 已覆盖 |
| USAGE-03 | 来源/模型选项口径、占比分母、联动回落、clearFilters；模型下拉 `Searchable` 搜索过滤与空态；来源下拉与趋势图图例的来源工具图标 | `usage` 筛选控制器 + 模型下拉 | `TestUSAGE03ModelSummariesAndFiltering`、`TestUSAGE03ControllerPrefsAndFallbackRules`、`TestUSAGE03FiltersFallbackAndClearFilters`、`TestUSAGE03ModelSelectSearchable` | 已覆盖 |
| USAGE-04 | 四项总量/构成、日均卡、命中率、零数据、今日隐藏日均 | 指标卡视图 | `TestUSAGE04MetricsCompositionAndHitRate`、`TestUSAGE05And09MetricsCompositionCeil` | 已覆盖 |
| USAGE-05 | 趋势图几何/坐标/网格/刻度抽稀/单点/全零过滤/主题重绘 | Canvas 图表视图 | `TestUSAGE05ChartGeometryAndTicks`、`TestUSAGE05ChartDrawingRulesAndTheme`、`TestUSAGE05SinglePointChartAndZeroSources`、`TestUSAGE05And09MetricsCompositionCeil` | 已覆盖 |
| USAGE-06 | 鼠标 day/hour 索引规则、十字线/圆点、tooltip 内容/clamp/无消耗 | 图表交互 | `TestUSAGE06ChartPointerHoverTooltip` | 已覆盖 |
| USAGE-07 | 图表可聚焦、方向键/Home/End/Esc、aria 描述与 live | 图表可访问性视图 | `TestUSAGE07ChartKeyboardAndAccessibility` | 已覆盖 |
| USAGE-08 | 窗口无数据/筛选无数据/清除筛选三态及无 stats 空态 | 页面空态区 | `TestUSAGE08EmptyStatesAndClearFilters` | 已覆盖 |
| USAGE-09 | 原 `usage/model.test.ts` 33 断言 + `useUsageState` 全部迁 Go 单测/控制器 | `usage` 模型控制器 | `TestUSAGE09WindowAndTodaySources`、`TestUSAGE09SourceSeriesAndSummaries`、`TestUSAGE09SourceColorsAndChartDerivation` | 已覆盖 |
| USAGE-10 | `GetUsageStats` 缓存/时区/来源 fail-fast/版本号不变等域契约保留 | `internal/session` 域测试 + UI 入口测试 | `TestUsageStatsInnerAggregatesAvailableSourcesAndSurvivesCacheHits`、`TestUsageStatsInnerReportsTodayHoursAndTodaySessions`、`TestFullScopeUsageSplitsCacheReadAndMergesReasoning`、`TestUSAGE10ViewWrapperNilServiceFallsBack` | 已覆盖 |

### 1.5 Skills 与 MCP 顶层页公共约束（WS，9 项）

对应：[features/workspace.md](../features/workspace.md) / [bdd-workspace.md](bdd-workspace.md)。旧入口：`Workspace.vue`、`useWorkspaceState/Action`、`ConfigProblemCard`、`configProblems.ts`、`WorkspaceService` 公共状态。

| ID | 功能约束摘要 | 新 UI 目标（`internal/ui/workspace`） | 实际测试 | 状态 |
|---|---|---|---|---|
| WS-01 | Skills/MCP 两个顶层页各自首载（inspection/config、独立加载）、无包装壳/tab | `skills-page`/`mcp-page` 顶层页根与状态 | `TestWS01WorkspaceSkillsAndMcpToplevelBootstrap` | 已覆盖 |
| WS-02 | Skills 与 MCP 顶层页互斥挂载、独立页面状态、无 workspace shell/tab | 顶层页生命周期 | `TestWS02WorkspaceToplevelPagesIsolated` | 已覆盖 |
| WS-03 | 整页加载失败原位错误 + 重试、后台重读成功清错 | 页级状态/错误槽 | `TestWS03WorkspaceLoadFailureRetry` | 已覆盖 |
| WS-04 | 页头刷新重挂当前页面板并重新前台加载、防重入、runningAction 禁用 | 页级刷新编排 | `TestWS04WorkspaceRefreshResetsPage` | 已覆盖 |
| WS-05 | 动作锁 pageLock/pageLock=false/scoped、先重读后回调、错误落点（表单/加载原位、操作结果通知）、不预留结果位 | 页级动作控制器 | `TestWS05ActionLockAndBackgroundReload` 及子页面流程测试 | 已覆盖 |
| WS-06 | 文档/来源/路径/MCP 问题卡按列展示、不可删规则、$zero 顶部 | 公共问题渲染 + 子页面 | `TestWS06WS07ConfigProblemsPlacementAndDeleteBranches` | 已覆盖 |
| WS-07 | 问题条目删除确认文案/调用/失败走应用内通知且弹窗可重试、问题来源 duplicate 标记 | 各页删除确认 + `shared.Notifier` | `TestWS06WS07ConfigProblemsPlacementAndDeleteBranches`、`TestSKILLS09SourceEditDuplicateDeleteAndRefClear`、`TestMCP03MCPCreateRenameAndDeleteFlows` | 已覆盖 |
| WS-08 | 离开 Skills/MCP 顶层页作废在途、返回重建重载、丢弃守卫 | 顶层页 scope 生命周期 | `TestWS08WorkspaceLeaveDiscardsInFlight` | 已覆盖 |
| WS-09 | 环境重定向由域入口解析、路径返回 DisplayPath；UI 不拼 HOME | 域入口/env 适配测试 | `TestSkillPathPresetsCoverAllAgentsWithEnvResolvedPaths`、`TestMcpPathPresetsCarryFormatKnowledge`、`TestPiMcpPathPresetFollowsPiCodingAgentDir`、`TestGrokbuildMcpPathPresetFollowsGrokHome` | 已覆盖 |

### 1.6 Skills 顶层页（SKILLS，20 项）

对应：[features/workspace-skills.md](../features/workspace-skills.md) / [bdd-workspace-skills.md](bdd-workspace-skills.md)。旧入口：`SkillsPanel.vue`、9 个 dialog、`skillPathManage.ts`、`syncAssociations.ts`、`useSkill*`、`useSourceAssociatedPreview` 等。

| ID | 功能约束摘要 | 新 UI 目标 | 实际测试 | 状态 |
|---|---|---|---|---|
| SKILLS-01 | 首页技能路径表 / 来源子页导航、本地 / Git 分类同页切换（独立列模板与空态、问题来源按不存在处理）、Git 分类表头全局拉取/上次拉取/导出 JSON、动作分配、来源搜索/导出集合、统一返回按钮、表头列对齐无卡片行、进入返回不重读、刷新保持子页 | Skills 面板 | `TestWorkspaceToplevelPagesTablesFitWindow`、`TestSKILLS01SourceTabsFilterCountsAndEmptyStates`、`TestWorkspaceTableRowsStackAndKeepActionsInside`、`TestSKILLS09SourceEditDeleteAndExport`、`TestSKILLS07ImportDialogModesAndDebounce`、`TestWS01WorkspaceSkillsAndMcpToplevelBootstrap`、`TestSKILLS20SkillsEntryAutoSyncDueAndHomeMarquee` | 已覆盖 |
| SKILLS-02 | 来源表标题/描述/分支拉取/patterns、标题与副标题左对齐、编辑入口、管理关联禁用与提示、git 来源更新按钮及警告态/Tooltip、表格式行对齐、标题按钮不叠加二次高亮 | 来源表 | `TestSKILLS09SourceEditDeleteAndExport`、`TestWorkspaceToplevelPagesTablesFitWindow`、`TestWorkspaceTableRowsStackAndKeepActionsInside`、`TestWorkspaceListTitlesAvoidNestedHoverHighlight`、`TestSKILLS20PerSourceForceUpdateIsolationAndErrorRetry` | 已覆盖 |
| SKILLS-03 | 路径表计数（已装独立列、外部/待清理合并为 0/0 形式、可访问名）/别名按钮/目录七态/摘要扫描失败只表头提示、标题按钮不叠加二次高亮 | 路径表 + state 摘要字段（2026-12-25 起随 GetWorkspaceState 返回） | `TestSKILLS03OverviewErrorAliasReadOnly`、`TestSKILLS03PathTableMergesExternalAndPendingCounts`、`TestSKILLS11SkillPathManageApplyConflictAndRemoval`、`TestInspectSkillPathDirStates`、`TestWorkspaceListTitlesAvoidNestedHoverHighlight` | 已覆盖 |
| SKILLS-04 | 路径创建/编辑表单校验、下方工具选择器（全局/项目级两态）、预设加载失败走通知、全局工具回填不绑定、选择目录失败走通知、编辑绑定只读、提交重读 | 路径创建弹窗 | `TestSKILLS04SkillPathCreateEditValidationAndDelete`、`TestSkillPathGlobalToolSelectionWithoutBindingAgent`、`TestSkillPathToolPickerGlobalAndProjectModes`、`TestPathDialogLoadAndPickErrorsGoToNotifier`、`TestPathSaveNonDuplicateErrorUsesErrorNotification`、`TestUnboundPathWithBoundNameGetsUniqueStorageKey`、`TestPathKeysWithSurroundingWhitespaceBecomeProblems` | 已覆盖 |
| SKILLS-05 | 快捷填充：下方工具按钮在上、项目目录控制器在下切换全局/项目级；全局回填不绑定可编辑；项目级绑定 `agent`、名称锁定、不支持工具置灰 hover 提示；全局选中不支持项目级工具时项目目录禁用（双向互斥）；清除项目目录恢复全局；加载/选择失败走通知 | 工具选择器 + 共享项目路径 composer（workspace） | `TestSkillPathToolPickerGlobalAndProjectModes`、`TestMcpPathToolPickerGlobalAndProjectModes`、`TestSkillPathProjectToolSelectionBindsAgentAndLocksName`、`TestMcpPathDshProfilesAndUnsupportedProjectTools`、`TestMcpPathHermesGlobalDisablesProjectDirectory`、`TestPathProjectMissingToolGoesToNotifier`、`TestProjectPathPresetsComposeFromProjectRoot`、`TestProjectPathPresetsRejectRelativeRoot`、`TestPathDialogLoadAndPickErrorsGoToNotifier` | 已覆盖 |
| SKILLS-06 | 删除技能路径只删登记保留内容、无清理预演、问题条目可删、失败走 `skill-path-delete-error` 通知且弹窗可重试 | 路径删除确认 + `shared.Notifier` | `TestSKILLS04SkillPathCreateEditValidationAndDelete`、`TestWS06WS07ConfigProblemsPlacementAndDeleteBranches`、`TestDeleteSkillPathInnerKeepsManagedLinksAndForeignContent`、`TestDeleteSkillPathRemovesInvalidEntry` | 已覆盖 |
| SKILLS-07 | 导入弹窗三形态、扫描（Git 扫描 refresh=true 浅克隆一次留下缓存）/本地/批量 JSON（批量每个来源浅克隆一次）、300ms 重筛、确认条件、批量成功关闭并由列表表达、失败项汇总 `skill-import-error` 通知（无结果列表）、目录/文件选择失败走通知 | 来源导入弹窗 + `shared.Notifier` | `TestSKILLS07ImportDialogModesAndDebounce`、`TestDiscoverGitSkillsRefreshFlagControlsFetchAndGlobalTime`、`TestImportBatchGitSkillsClonesOnceIntoCache`、`TestSkillImportPickerErrorsGoToNotifier` | 已覆盖 |
| SKILLS-08 | 预览管线 discover/filter/令牌/文本比对/300ms/成功失败旧列表保留 | 共享预览控制器 | `TestSKILLS07ImportDialogModesAndDebounce`、`TestSKILLS09SourceEditDeleteAndExport`、`TestSKILLS09SourceEditDuplicateDeleteAndRefClear` | 已覆盖 |
| SKILLS-09 | 来源编辑自动预览只读本地缓存（refresh=false，不拉取）/保存不改盘/清空 ref 语义/删除来源三分支文案与先清盘后提交 | 来源编辑/删除弹窗 | `TestSKILLS09SourceEditDeleteAndExport`、`TestSKILLS09SourceEditDuplicateDeleteAndRefClear`、`TestUpdateSkillSourceRefClearAndLocalRefIgnore`、`TestDiscoverGitSkillsRefreshFlagControlsFetchAndGlobalTime` | 已覆盖 |
| SKILLS-10 | 导出 JSON schema、仅 git/可见、空 description/pattern 省略、剪贴板 1.5s 反馈 | 导出弹窗 | `TestSKILLS09SourceEditDeleteAndExport`、`TestBuildSkillSourcesBatchJSON` | 已覆盖 |
| SKILLS-11 | 路径管理内容加载 latest-wins、别名只读、空态、搜索框与顶栏提示同行、搜索自动加载未加载来源并过滤全部条目 | 技能路径管理弹窗 | `TestSKILLS11SkillPathManageApplyConflictAndRemoval`、`TestSkillManageSearchMergesHintRowAndAutoLoadsSources`、`TestSkillManageSearchFiltersAllEntries`、`TestSKILLS03OverviewErrorAliasReadOnly` | 已覆盖 |
| SKILLS-12 | 来源区块单槽加载队列（只读本地缓存、无取消拉取）、错误/重试/dirty 禁刷新/状态 tooltip/展开 body 与标题左缘对齐/展开与加载不重挂弹窗、搜索时未加载链接列表过滤 | 路径管理弹窗来源区 | `TestSKILLS12SourceSectionLoadErrorAndRetry`、`TestSKILLS11SkillPathManageApplyConflictAndRemoval`、`TestSkillManageSearchFiltersAllEntries`、`TestGetSyncSkillOptionsReadsLocalCacheOnly` | 已覆盖 |
| SKILLS-13 | 默认勾选/相对路径对应/全选三态/搜索（自动加载、过滤全部条目）/待清理/保留 excluded/dirty 与提交范围/技能行长描述不挤压勾选与徽标；组头（全选+项数+hairline）与统一条目行（长路径不顶出动作）、正常态弱化状态点；来源行不预留应用失败结果位 | 路径管理模型 | `TestSkillPathManageRules`、`TestSKILLS11SkillPathManageApplyConflictAndRemoval`、`TestSkillManageSearchMergesHintRowAndAutoLoadsSources`、`TestSkillManageSearchFiltersAllEntries`、`TestSkillManageLongDescriptionKeepsRowInsideDialog`、`TestSkillManageSectionStatusAndEntryRowsStayCompact` | 已覆盖 |
| SKILLS-14 | 应用预演→冲突聚合确认→执行 overwrite 范围→逐来源回执/失败与跳过汇总 `skill-manage-apply-error` 通知/脏态保持/先重读 | 路径管理应用编排 + `shared.Notifier` | `TestSKILLS11SkillPathManageApplyConflictAndRemoval`、`TestPathChangesPreviewAggregatesConflictsPerSource`、`TestPathChangesApplyRespectsOverwriteConfirmation` | 已覆盖 |
| SKILLS-15 | 链接/外部技能移除、外部技能二道确认（不同确认文案）、操作错误走 `skill-manage-remove-error` 通知且弹窗可重试、域入口校验 | 路径移除确认 + `shared.Notifier` | `TestSKILLS11SkillPathManageApplyConflictAndRemoval`、`TestRemoveSkillPathEntryRemovesLinkAndExternalSkill`、`TestRemoveExternalSkillRejectsNestedConfiguredPath` | 已覆盖 |
| SKILLS-16 | 来源管理双预演只读本地缓存、降级仅可移除、无 cacheState/自动拉取/取消/强制刷新、后台刷新预演失败/双预演 warnings 跟随数据状态且同文本后台重读不重复触发、令牌丢弃 | 来源关联预览控制器 + `shared.Notifier` | `TestSKILLS16SourceAssociatedPreviewUpdateAndRemoval`、`TestSKILLS16SourceAssociatedNoPullAndDegraded`、`TestSKILLS16SourceAssociatedWarningsFollowDataAndClose`、`TestSKILLS16RemoveAllExcludesSkippedRows`、`TestSourceAssociatedPreviewReadsLocalCacheOnly`、`TestSourceUpdateExecutionDoesNotFetch` | 已覆盖 |
| SKILLS-17 | 来源开始更新逐路径回执/失败与跳过汇总 `source-associated-update-error` 通知、行展开懒加载与标题左缘对齐、全部/路径/单技能三层移除（失败汇总 `source-associated-remove-error`） | 来源关联弹窗 + `shared.Notifier` | `TestSKILLS16SourceAssociatedPreviewUpdateAndRemoval`、`TestSKILLS16RemoveAllExcludesSkippedRows`、`TestSourceUpdateExecutionDoesNotFetch` | 已覆盖 |
| SKILLS-18 | 问题条目/只读权限/严格解析原文、所有 Skills 错误文案契约 | 域测试 + UI 错误落点 | `TestSKILLS09SourceEditDeleteAndExport`、`TestWS06WS07ConfigProblemsPlacementAndDeleteBranches`、`TestConfigProblemsRules`、`TestSKILLS03OverviewErrorAliasReadOnly`、`TestSKILLSPathSaveErrorGoesToNotifier`、`TestPathSaveNonDuplicateErrorUsesErrorNotification`、`TestBoundSkillPathEditDialogIsReadOnly`、`TestBoundMcpPathEditDialogIsReadOnly`、`TestDuplicateDisplayNamesDifferentAgentsCoexist` | 已覆盖 |
| SKILLS-19 | 同步已存在路径按钮：检测磁盘上存在的全局技能目录自动补登记、同名/同路径去重、仅按钮触发、失败走 `skills-sync-detected-error` 通知 | Skills 首页动作 + workspace 自动识别 | `TestSKILLS19SyncDetectedPathButton`、`TestSyncDetectedSkillPathsAddsOnlyExistingGlobalDirs`、`TestWorkspaceToplevelPagesTablesFitWindow` | 已覆盖 |
| SKILLS-20 | 进入 Skills 顶层页按全局 12 小时时间后台浅克隆全局拉取（部分/全部失败也刷新全局时间、失败保留旧缓存）；来源子页页头「全部拉取」+ 全局上次拉取时间；来源行「更新」仅更新自身不改全局时间；全局拉取锁定全部 Git 来源，单来源更新只锁定该来源自身，其他 Git 来源与本地来源不受影响；首页「管理来源」跑马灯/警告边框；失败按钮警告态+Tooltip；汇总通知；失败状态当前页会话保留、切顶层 tab 清空；其他使用路径只读本地缓存 | Skills 页 VM + 来源子页/来源行 + 首页活动边框 + `WorkspaceService` 浅克隆 | `TestSKILLS20SkillsEntryAutoSyncDueAndHomeMarquee`、`TestSKILLS20SkillSyncSkippedWhenNotDueOrNoGitOrMcp`、`TestSKILLS20GlobalSyncLocksSourceManagementFailureAndPersistence`、`TestSKILLS20SyncFailureStateClearsAfterLeavingTopLevelTab`、`TestSKILLS20PerSourceForceUpdateIsolationAndErrorRetry`、`TestSKILLS20CommandErrorNotificationAndClear`、`TestSKILLS20AllFailedSummaryAndSuccessClearsSourceErrors`、`TestSKILLS20SummaryCountsStartSnapshotWhenSourceAddedMidSync`、`TestSKILLS20DeletedFailedSourceClearsStaleError`、`TestSKILLS20MarqueeReducedMotionStaticAndClickable`、`TestSKILLS20LocalSourceEditableDuringGitSync`、`TestSKILLS20PerSourceUpdateDoesNotLockOtherGitSources`、`TestWorkspaceServiceLocalSourceMutationsSkipGitSyncLock`、`TestWorkspaceServiceRefreshGitSourceDoesNotHoldGlobalSyncLock`、`TestShallowCloneRefreshCreatesShallowCacheAndForceReplaces`、`TestShallowCloneUsesRequestedRef`、`TestSyncSkillSourcesDue12HoursAndFailureRefreshesGlobalTime`、`TestSyncSkillSourcesPartialFailureAndForceGlobal`、`TestRefreshGitSkillSourceOnlyUpdatesItselfAndNotGlobalTime`、`TestSkillSourcesRefreshRespects12HourInterval`、`TestSkillSourcesGlobalMarkerTimestamp`、`TestDiscoverGitSkillsRefreshFlagControlsFetchAndGlobalTime`、`TestGetSyncSkillOptionsReadsLocalCacheOnly`、`TestImportBatchGitSkillsClonesOnceIntoCache`、`TestWorkspaceStateSkillSourcesLastFetchedAtWireShape` | 已覆盖 |

### 1.7 MCP 顶层页（MCP，21 项）

对应：[features/workspace-mcp.md](../features/workspace-mcp.md) / [bdd-workspace-mcp.md](bdd-workspace-mcp.md)。旧入口：`McpPanel.vue`、`McpCard.vue`、`McpCreate/McpPathCreate/McpSyncDialog`、`useMcp*`、`mcpForm.ts`、`mcpSync.ts`。

| ID | 功能约束摘要 | 新 UI 目标 | 实际测试 | 状态 |
|---|---|---|---|---|
| MCP-01 | MCP 首页路径表（含 MCP 条目 pill，颜色区分受管/非受管）/ MCP 服务子页导航、动作分配、统一返回按钮、表头列对齐无卡片行、标题按钮不叠加二次高亮、摘要、问题行、同步弹窗 | MCP 顶层页 | `TestWS01WorkspaceSkillsAndMcpToplevelBootstrap`、`TestWorkspaceToplevelPagesTablesFitWindow`、`TestWorkspaceTableRowsStackAndKeepActionsInside`、`TestWorkspaceTablesLongContentStaysInsideRows`、`TestMCPSyncMatrixHeadersClampLongNames`、`TestMCPPathMCPColumnShowsOnlyExistingEntries`、`TestInspectionMCPPathListsManagedAndUnmanagedEntries`、`TestInspectionMCPPathRecordsReadError`、`TestWorkspaceListTitlesAvoidNestedHoverHighlight` | 已覆盖 |
| MCP-02 | 服务表单字段/一次算全字段错误/KEY=VALUE 解析/transport payload/回填 | MCP 服务弹窗 + Go 校验 | `TestMcpFormValidationParsingAndPayload` | 已覆盖 |
| MCP-03 | 服务创建/保存、改名已装确认、改名失败走 `mcp-rename-error` 通知且弹窗可重试（表单错误原位）、关两窗、先重读后回调 | 服务弹窗编排 + `shared.Notifier` | `TestMCP03MCPCreateRenameAndDeleteFlows` | 已覆盖 |
| MCP-04 | 服务删除确认 duplicate 文案、先盘面清理后提交登记、问题条目可删、失败走 `mcp-delete-error` 通知且登记保留 | 服务删除确认 + `shared.Notifier` | `TestMCP03MCPCreateRenameAndDeleteFlows`、`TestWS06WS07ConfigProblemsPlacementAndDeleteBranches` | 已覆盖 |
| MCP-05 | 路径表单校验、下方工具选择器（工具在上项目目录在下、全局/项目级两态、双向互斥）、DSH profile 下拉/无 profile 禁用提示、预设/格式加载失败与选择配置失败走通知、切换格式前缀规则、configPrefix 位于配置格式/MCP 配置格式上方、配置格式选项留原位而说明/示例预览移至最底部、编辑不传 configType | 路径弹窗 + Go 校验 | `TestMCP05MCPPathCreateFormatsComposerAndDelete`、`TestMCP05PrefixRequiredFallbackWhenFormatInfosUnavailable`、`TestMcpPathToolPickerGlobalAndProjectModes`、`TestMcpPathDshProfilesAndUnsupportedProjectTools`、`TestMcpPathDshWithoutProfilesIsDisabledWithTooltip`、`TestPathDialogLoadAndPickErrorsGoToNotifier` 、`TestMcpPathHermesGlobalDisablesProjectDirectory`、`TestPathProjectMissingToolGoesToNotifier` | 已覆盖 |
| MCP-06 | 项目内路径 composer MCP 侧回填 configPath/configType/configPrefix，创建绑定后可改选工具、编辑绑定只读、DSH profile 独立预设 | 项目路径 composer（workspace） | `TestMCP05MCPPathCreateFormatsComposerAndDelete`、`TestMcpPathToolPickerGlobalAndProjectModes`、`TestMCP21DshProfilePathPresetsAndRows`、`TestProjectPathPresetsComposeFromProjectRoot` | 已覆盖 |
| MCP-07 | MCP 路径创建/更新、失败走应用内通知可重试、成功后台重读关闭、重名错误透传、编辑绑定条目只读 | 路径弹窗编排 | `TestMCP05MCPPathCreateFormatsComposerAndDelete`、`TestMCPPathSaveErrorGoesToNotifier`、`TestBoundMcpPathEditDialogIsReadOnly` 、`TestPathSaveNonDuplicateErrorUsesErrorNotification`、`TestUnboundPathWithBoundNameGetsUniqueStorageKey` | 已覆盖 |
| MCP-08 | 删除路径只删登记、不删任何工具配置文件里的 MCP 条目、固定确认文案、问题路径可删、删除失败走 `mcp-path-delete-error` 通知且弹窗可重试 | 路径删除确认 + `shared.Notifier` | `TestMCP05MCPPathCreateFormatsComposerAndDelete`、`TestWS06WS07ConfigProblemsPlacementAndDeleteBranches`、`TestDeleteMcpPathDoesNotTouchToolConfig`、`TestDeleteMcpPathAllowsUnresolvableEntry` | 已覆盖 |
| MCP-09 | 路径/格式预设接口展示（AgentSpecs 顺序、Hermes 归一、dsh 空前缀、SSE 判断） | 预设/格式 UI + 域入口 | `TestMCP05MCPPathCreateFormatsComposerAndDelete`、`TestMcpPathPresetsCarryFormatKnowledge`、`TestMcpFormatInfosCarryPrefixRequirement`、`TestMcpPathViewCarriesPrefixRequirement`、`TestMcpPathViewFlagsSSEUnsupportedByConfigFile` | 已覆盖 |
| MCP-10 | 同步弹窗打开重置/空态/矩阵渲染/默认纯刷新/可选禁用/计数/按钮条件 | 矩阵同步弹窗 | `TestMCP10MCPMatrixSyncPreviewConfirmExecuteAndPureRefresh` 、`TestMcpMatrixKeysPathsByStorageID`、`TestMCPSyncMatrixUsesStorageKeyForDuplicateDisplayNames` | 已覆盖 |
| MCP-11 | 矩阵单元格/行/列/全选规则、只作用可选格、不可变集合、busy 禁用 | 矩阵选择控制器 | `TestMcpMatrixRules`、`TestMcpMatrixKeysPathsByStorageID`、`TestMCP10MCPMatrixSyncPreviewConfirmExecuteAndPureRefresh` | 已覆盖 |
| MCP-12 | 预演清单 create/remove、failedCreates 剔除、纯刷新/无变化直执、预演 warnings 走 `mcp-sync-warning` 通知（不静默丢弃；为空/取消关闭时清理预演警告） | 同步预演确认 + `shared.Notifier` | `TestMCP10MCPMatrixSyncPreviewConfirmExecuteAndPureRefresh`、`TestMCP12PreviewWarningDismissedOnEmptyAndClose` | 已覆盖 |
| MCP-13 | 执行串行原子写、逐格失败/构造失败汇总 `mcp-sync-error` 通知（不写格子）、成功刷矩阵、warnings 合并走 `mcp-sync-warning` 通知（结果 warnings 关闭弹窗后保留）、失败走通知且确认保持可重试 | 同步执行编排 + `shared.Notifier` | `TestMCP10MCPMatrixSyncPreviewConfirmExecuteAndPureRefresh`、`TestMCP13RealServiceMatrixSyncWritesAndRemovesConfig`、`TestMcpSyncPreviewAndExecuteShareCellActions`、`TestMcpSyncCollectsFailuresWithoutInterrupting` | 已覆盖 |
| MCP-14 | 取消不执行、busy 禁关、同步后保持弹窗与勾选、空勾选收敛语义 | 同步弹窗状态 | `TestMCP10MCPMatrixSyncPreviewConfirmExecuteAndPureRefresh` | 已覆盖 |
| MCP-15 | 扩展名判格式、common JSON/TOML/YAML writer/解析/原子写边界、TOML 无损编辑保留注释/键序/空行、数组表元素级同步、新建表（含空表）追加在最近父表之后、BOM 保留与非法 TOML 不写盘 | `internal/workspace` MCP writer 测试 + UI 入口 | `TestCommonJSONRoundtripPreservesUnrelatedConfig`、`TestCommonTOMLRoundtripUsesSecondFloats`、`TestMcpTOMLApplyPreservesCommentsAndSyncsKeys`、`TestMcpTOMLApplyAppendsNewTableAfterParentSubtree`、`TestMcpTOMLApplyIsByteIdempotent`、`TestMcpTOMLRemovePreservesOtherComments`、`TestMcpTOMLPreservesUTF8BOM`、`TestMcpTOMLMalformedConfigReportsContractWithoutWriting`、`TestCommonYAMLApplySurgicallyEditsConfigAndPreservesContent`、`TestWriterConstraintDeclarations`、`TestDetectMCPFileFormatRejectsUnrecognizedExtensions`、`TestReadEmptyExistingMCPConfigReturnsEmpty` | 已覆盖 |
| MCP-16 | OpenCode $schema 修正、Grok 整秒、DSH Cordis patch 手术、SSE 防呆/巡检 | 域 writer/巡检测试 | `TestOpencodeMcpEntryWritesTransportAndTimeoutWithoutEnabled`、`TestGrokbuildTimeoutRejectsFractionalSecondsWithoutChangingCodex`、`TestDshMcpPathPresetAndPrefixRelaxation`、`TestMcpPathViewFlagsSSEUnsupportedByConfigFile` | 已覆盖 |
| MCP-17 | 严格解析整份拒绝 vs 逐条问题、`enabled` 废弃、错误文案原文契约 | 域测试 + 问题卡 UI | `TestConfigDocumentListsProblemEntryAndKeepsTheRest`、`TestStrictReadsStillRejectInvalidEntries`、`TestUnknownEnumeratedValueMakesDocumentUnreadable`、`TestGrokbuildRejectsJSONAndMalformedConfigWithoutWriting`、`TestWS06WS07ConfigProblemsPlacementAndDeleteBranches` | 已覆盖 |
| MCP-18 | 共享工作区锁/重读/应用内通知（无临时结果位）/弹窗栈/不重复实现 writer 规则 | workspace 共享 + 各 MCP 面板 + `shared.Notifier` | `TestWS05ActionLockAndBackgroundReload`、`TestWS08WorkspaceLeaveDiscardsInFlight`、`TestWorkspaceDialogsFitWindowAndMatrixScrolls`、`TestMCP10MCPMatrixSyncPreviewConfirmExecuteAndPureRefresh` | 已覆盖 |
| MCP-19 | 新增服务弹窗未受管控 MCP 快捷回填：巡检条目 writer 反读 prefill、候选去重排序、点击回填并清错、编辑态隐藏 | MCP 服务弹窗 + workspace inspection/writers + UI 逻辑 | `TestMCP19UnmanagedMcpQuickFill`、`TestMcpUnmanagedCandidateRules`、`TestMcpEntryPrefillDecodeCommonFormats`、`TestMcpEntryPrefillDecodeOpenCodeGrokDsh`、`TestInspectionMCPPathListsManagedAndUnmanagedEntries` | 已覆盖 |
| MCP-20 | 同步已存在路径按钮：检测磁盘上存在的全局 MCP 配置文件自动补登记、同名/同路径去重、仅按钮触发、失败走 `mcp-sync-detected-error` 通知 | MCP 首页动作 + workspace 自动识别 | `TestMCP20SyncDetectedPathButton`、`TestSyncDetectedMcpPathsAddsOnlyExistingGlobalConfigFiles`、`TestWorkspaceToplevelPagesTablesFitWindow` | 已覆盖 |
| MCP-21 | DSH profile 独立 MCP 路径：按 `$DSH_HOME/profiles` 发现每个 profile 生成预设/检测独立 `mcp_paths` 条目（`DeepSeek Harness · <profile>` → `profiles/<profile>/cordis.patch.yml`，隐藏/`node_modules`/缺失跳过，无可用目录不生成 DSH 预设/目标（不合成 desktop、不创建 profile），旧全局登记保留）；路径表/同步矩阵按 profile 独立列分别同步；UI 预设按钮分别回填 profile 名称与路径 | `internal/agents` profile 布局 + `internal/support` 目录枚举 + `internal/workspace` 预设/检测 + MCP 路径弹窗/矩阵 | `TestListProfileDirectoriesFilters`、`TestDshMcpPathPresetsPerProfile`、`TestDshProfileMcpPathsIndependentSync`、`TestDshMcpPathPresetAndPrefixRelaxation`、`TestSyncDetectedMcpPathsAddsOnlyExistingGlobalConfigFiles`、`TestSyncDetectedMcpPathsKeepsLegacyDshGlobalAndAddsProfiles`、`TestSyncDetectedMcpPathsIgnoresDshGlobalWithoutProfiles`、`TestMCP21DshProfilePathPresetsAndRows` | 已覆盖 |

### 1.8 模型配置（PROV，22 项）

对应：[features/providers.md](../features/providers.md) / [bdd-providers.md](bdd-providers.md)。旧入口：`frontend/src/features/providers/**`（13 `.vue`、5 非测 `.ts`、2 测试）与 `internal/providers/service.go`（11 方法）。

| ID | 功能约束摘要 | 新 UI 目标 | 实际测试 | 状态 |
|---|---|---|---|---|
| PROV-01 | 页面加载/搜索/空态/表格式列表行字段/chips/同步按钮显示与禁用/列对齐/列表行无临时结果徽标/标题按钮不叠加二次高亮 | providers 面板 | `TestPROV01PanelLoadSearchAndCards`、`TestPROV01ProviderTableRowsAlignColumns`、`TestPROV11SyncModelsDialogPreviewPartialFailureNotification`、`TestPROVProviderTitleAvoidsNestedHoverHighlight` | 已覆盖 |
| PROV-02 | 卡片编辑入口、删除确认、域入口错误透传、runningAction 守卫、标题按钮仅保留焦点环 | 卡片 + 删除确认 | `TestPROV02CardEditDeleteConfirmAndDomainError`、`TestPROVProviderTitleAvoidsNestedHoverHighlight` | 已覆盖 |
| PROV-03 | 新增两步（step1 元数据落库→step2 模型目录）、关闭不回滚、模型必填 | 提供商编辑弹窗 | `TestPROV03CreateProviderTwoSteps` | 已覆盖 |
| PROV-04 | 元数据字段、ID 归一化、secret 输入遮蔽/显示/清空删 Key、显隐切换原地更新不重建输入框、输出侧不做脱敏 | 编辑弹窗元数据区 | `TestPROV04ProviderMetadataAndSecretInput`、`TestSecretInputToggleKeepsField` | 已覆盖 |
| PROV-05 | 模型目录行折叠摘要、行尾自动补全/移除、三态图像/推理联动、移除无确认、空列表、数字输入框可空、展开编辑器与标题左缘对齐 | 模型目录编辑器 | `TestPROV05ModelDirectoryCollapsedSummaryTristateAndSave`、`TestPROV05ModelRowToggleKeyboard` | 已覆盖 |
| PROV-06 | 拉取模型弹窗自动请求当前表单值（应用层注入 HTTP client 跟随系统代理）、去重合并确认、空列表、失败逐跳 attempts 原文明细 | 拉取模型弹窗 + `internal/providers` catalog | `TestPROV06FetchModelsSuccessDuplicatesAndAttempts`、`TestPROV06FetchEmptyListAndValidationError`、`TestPROV06FetchValidationErrorOnlyLoadErrorWithoutAttempts`、`TestProvidersServiceInjectedHTTPClientUsedForCatalogRequests`、`TestDefaultDepsProviderHTTPClientFollowsSystemProxy` | 已覆盖 |
| PROV-07 | 手工新增模型弹窗校验/重复确认/models.dev 空白补全 | 模型弹窗 | `TestPROV07ManualModelDialogDuplicateAndMeta` | 已覆盖 |
| PROV-08 | models.dev 唯一/多候选/未找到/错误重试/迟到丢弃/删行不回填（域内拉取经注入 client 跟随系统代理） | models.dev 补全弹窗 + `internal/providers` catalog | `TestPROV08ModelsDevCompletionDialog`、`TestProvidersServiceInjectedHTTPClientUsedForCatalogRequests`、`TestDefaultDepsProviderHTTPClientFollowsSystemProxy` | 已覆盖 |
| PROV-09 | 应用目标弹窗列表（协议不支持目标过滤不展示、每个目标行 Checkbox 内工具名前显示工具图标、DSH profile 独立行与仅含 profile 名的 tag）、阻断、替换提示、勾选计数、嵌套层级 | 应用目标弹窗 | `TestPROV09ApplyTargetDialogBlockersNestingAndBatchMode`、`TestPROV09ApplyTargetEmptyStateWhenNoCompatibleTools`、`TestPROV09NestedDialogsEscapeCloseOrder`、`TestProviderApplyTargets` | 已覆盖 |
| PROV-10 | 单目标应用初始选择（含 target profile）/默认顺延/逐模型默认思考等级内联在模型行后与默认最高档/不支持目标隐藏/自动应用保留其他条目的现有默认模型与默认思考等级/最新预览/确认参数/先单卡刷新再关/应用失败走 `provider-apply-error` 通知且弹窗保持可重试/预览失败 LoadError 原位/预览 warnings 跟随预览数据并合并确认结果 warnings/TOML 无损编辑保留注释与键序、保留共享表头与旧式数组表元素注释、新建表追加在最近父表之后、BOM 保留、非法 TOML 不写盘 | 单工具应用弹窗 + `shared.Notifier` | `TestPROV10SingleApplySelectionPreviewApplyAndErrors`、`TestPROV10PerModelReasoningSettingsAndUnsupportedIgnored`、`TestPerModelReasoningOptionsAndDefaults`、`TestPROV10ApplyPreviewWarningsFollowPreviewState`、`TestPROV10SingleApplyPreviewFailureApplyFailureAndLatestWins`、`TestPROV10AdditiveHintsAndSyncPreviewRetry`、`TestProviderTOMLPreservesCommentsAndAppendsAfterParent`、`TestProviderTOMLStaleKeyRemovalAndIdempotence`、`TestGrokTOMLReconcilesLegacyReasoningEffortsArrayTables`、`TestGrokTOMLRemoveKeepsSharedModelTableHeader`、`TestProviderTOMLInvalidConfigReportsContractWithoutWriting`、`TestProviderTOMLPreservesUTF8BOM`、`TestProviderTOMLPreservesLocalDateValue`、`TestDshPreviewShowsRawCredentialsWithoutSpuriousDiff`、`TestAdditiveAdaptersPreserveDefaultModelOnAutoApply`、`TestOpencodePreserveDefaultModelUsesEffectiveDefaultAcrossFiles`、`TestPerModelDefaultReasoningApplyAndInspect`、`TestPerModelReasoningIgnoredForUnsupportedTools`、`TestClaudeModelSettingsMergePreservesOtherFields`、`TestClaudeModelSettingsClearsEmptyLevelAndEntry`、`TestPiRemoveCleansModelThinkingLevelsPrefix` | 已覆盖 |
| PROV-11 | 同步候选/跳过/初始选择（DSH 各 profile 独立目标与标签）/同步弹窗顶部目标 chip（agent icon + 目标名，不在顶部文字罗列）/写入语义与逐模型思考等级提示合并为模型列表下方唯一 `provider-sync-hint`（无顶部说明条；无预览操作提示行；applyNotes 不放顶部而显示在变更预览对应 agent 名后 `diff-apply-note-{targetKey}`）/逐工具预览/逐模型默认思考等级内联在模型行后/同步弹窗改模型等级重新预览/自动同步保留其他条目的现有默认模型与默认思考等级、无默认或移除默认时才写首项/串行部分成功保持弹窗并走错误通知且刷新预览/结果 warnings 合并通知/全部成功关窗且列表无结果徽标 | 同步模型弹窗 + `shared.Notifier` | `TestPROV11SyncModelsDialogPreviewPartialFailureNotification`、`TestPROV11AllBlockedButtonAndSuccessClosesWithoutResultBadge`、`TestAdditiveAdaptersPreserveDefaultModelOnAutoApply`、`TestProviderSyncInput`、`TestProviderSyncInputModelReasoningLevels`、`TestPROV10PerModelReasoningSettingsAndUnsupportedIgnored` | 已覆盖 |
| PROV-12 | 批量应用 apply 语义、目标 chip（icon + 名称）、合并到列表下方 `provider-sync-hint` 的说明（无顶部说明条）、成功关窗无行徽标、部分失败弹窗保持并走错误通知可重试、目标保留 | 同步弹窗 apply 模式 + `shared.Notifier` | `TestPROV12BatchApplyModeAndTargetRemains` | 已覆盖 |
| PROV-13 | 界面与域阻断/加载错误原位、默认思考等级不兼容（含逐模型 map 归一化、Grok 菜单降档、非推理默认模型保留已有默认档）降档/跳过走警告通知不阻断、能力/确认阶段 mutation warnings 合并后走通知不阻断 | 应用/同步弹窗 + `shared.Notifier` | `TestPROV13ApplyBlockersAndEmptyCatalog`、`TestApplyBlockers`、`TestProtocolCompatible`、`TestPROV10SingleApplySelectionPreviewApplyAndErrors`、`TestPROV10SingleApplyPreviewFailureApplyFailureAndLatestWins`、`TestPROV11SyncModelsDialogPreviewPartialFailureNotification`、`TestCodexOffReasoningLevelWarnsAndSkipsDefaultLevel`、`TestCodexUnsupportedPerModelReasoningLevelWarnsAndSkips`、`TestGrokWarnsDefaultLevelOutsideModelMenu`、`TestGrokSkipsDefaultLevelWhenNoLowerMenuLevel`、`TestGrokWarnsDefaultLevelForNonReasoningModel`、`TestGrokPerModelDefaultLevelDowngradedToMenu`、`TestGrokPerModelNonReasoningDefaultWarnsAndPreservesExistingLevel`、`TestZcodeUnsupportedDefaultLevelWarnsNotBlocks` | 已覆盖 |
| PROV-14 | 工具配置抽屉打开/搜索（含 profile）/筛选/空态/focusTarget 首帧定位/本地错误重试/关闭重置；每个工具分段头工具名前显示对应工具图标（`tool-agent-icon-{targetKey}`） | 工具配置抽屉 | `TestPROV14ToolConfigDrawerSearchFilterFocusAndHelp`、`TestPROV14ToolDrawerEmptyStateAndLoadErrors`、`TestPROV14FocusAppScrollsIntoView` | 已覆盖 |
| PROV-15 | 工具配置条目表（目标 key 区分 DSH profile）、重新应用/移除/删除 external 三类操作与确认（携带 profile，失败通知、弹窗可重试） | 抽屉条目操作 + `shared.Notifier` | `TestPROV15ToolEntryActionsReapplyRemoveExternalAndFailureStays` | 已覆盖 |
| PROV-16 | 工具默认模型（`Searchable` 搜索过滤与空态）/默认思考等级选项口径（DSH 按 profile 卡片与通知 ID）（思考等级跟当前默认模型匹配、不支持档位禁用、越界当前值追加禁用项显示）、已配置供应商模型列如实显示每模型思考等级（不融合全局）、显式切换默认覆盖现有默认（`preserveDefaultModel=false`）、写回仅目标条目、失败与 warnings 走应用内通知（`provider-tool-default-error-<app>`/`provider-tool-default-warnings-<app>`，常驻手动关闭） | 抽屉默认设置控件 + `shared.Notifier` | `TestPROV16ToolDefaultsModelAndReasoning`、`TestPROV16ToolDefaultModelSelectSearchable`、`TestPROV16ToolDefaultReasoningWarningNotification`、`TestPROV16ToolDefaultReasoningOptionsFollowDefaultModel`、`TestPROV16ToolDefaultReasoningKeepsUnsupportedCurrentOption`、`TestToolLevelOptions`、`TestToolEntryModelsText`、`TestModelReasoningLevelsDisplayDoesNotMergeGlobal`、`TestAdditiveAdaptersPreserveDefaultModelOnAutoApply` | 已覆盖 |
| PROV-17 | NSGo diff 组件（默认行号/gutter/折叠未变行/词级高亮）/按 `(app, profile)` 分组/文件直接全铺开（无文件级收起展开、无外层缩进、静态路径 header）/原文直接展示（不脱敏）/FitContent 外层唯一纵向滚动/错误重试；能力警告走应用内通知而非 diff 内 | Diff 预览组件 + `shared.Notifier` | `TestPROV17DiffPreviewNSGoViewAndRawContent`、`TestPROV10SingleApplySelectionPreviewApplyAndErrors`、`TestPROV11SyncModelsDialogPreviewPartialFailureNotification` | 已覆盖 |
| PROV-18 | ModelSelectionList 搜索/计数/全选/清空/disabled/顺序归一/关闭销毁状态 | 共享模型选择列表 | `TestPROV18ModelSelectionListSearchSelectClearDisabledAndLoading` | 已覆盖 |
| PROV-19 | useProvidersAction/State：reloadApp/reload 时机、失败仍 onSuccess、错误兜底、单卡刷新 | providers 控制器单测 | `TestPROV19ActionWrapperReloadAppOnlySingleCard`、`TestPROV19ActionWrapperReloadAppFailureKeepsOldCardAndStillCallsOnSuccess`、`TestPROV19ActionWrapperReloadWholeStateBeforeOnSuccess`、`TestPROV19ActionWrapperReloadFailureStillCallsOnSuccessAndNoReloadDeclaration`、`TestPROV19ActionWrapperErrorHandling`、`TestPROV19StateControllerSingleCardReloadAndLoading` | 已覆盖 |
| PROV-20 | 原 model.test.ts 全部规则逐条迁 Go 表驱动：兼容/阻断/三态/归一/选择/推理/同步/校验/标签镜像 | `internal/ui/providers` 模型 + Go 测试 | `TestProtocolCompatible`、`TestReasoningLevelOptions`、`TestReasoningEffortWriteAndMapping`、`TestUnwrittenModelFieldsText`、`TestApplyBlockers`、`TestTriStateCapabilityValues`、`TestNormalizeProviderIdInput`、`TestEntriesForProviderAndAppliedApps`、`TestProviderApplyTargets`、`TestReapplyProvider`、`TestInitialApplySelection`、`TestReasoningLevelChoices`、`TestToolLevelOptions`、`TestHasModelId`、`TestMergeFetchedModels`、`TestProviderApplyInput`、`TestProviderSyncApps`、`TestInitialSyncSelection`、`TestProviderSyncInput`、`TestProviderSyncTargets`、`TestProviderSyncResultText`、`TestAppLabelsMirrorAgents`、`TestValidateProviderForm`、`TestFormToInput`、`TestDefaultModelInSelection`、`TestToolDefaultInputs`、`TestModelRowTristateAndChips`、`TestDescribeAttemptFormats`、`TestFormatTokens`、`TestApplyModelsDevMetaOnlyFillsBlanks`、`TestProtocolOptionsOrder` | 已覆盖 |
| PROV-21 | Codex 模型目录反读与配置路径：Reins 自有 `reins-models.json` 读回 modelIds、非自有指针/缺失回退默认模型、目录损坏暴露读取错误 | `internal/providers` Codex 适配器 + `ConfigPaths` | `TestCodexInspectReadsReinsCatalogModelIDs`、`TestCodexInspectDedupesCatalogModelIDs`、`TestCodexInspectIgnoresNonReinsCatalogPointer`、`TestCodexInspectReportsBrokenReinsCatalog`、`TestCodexConfigPathsIncludeCatalog` | 已覆盖 |
| PROV-22 | DSH profile 独立目标条目：按 `$DSH_HOME/profiles` 发现并展开（忽略隐藏/`node_modules`、无可用目录不生成 DSH 目标、不创建 profile、profile 路径存在但不是目录时整次报 `读取 dsh profile 目录失败：<DisplayPath>：该路径不是目录（请检查是否被同名文件占用）` 而非吞成无 profile）、`(app, profile)` 隔离应用/预览/反显/移除、共享凭据最后引用才清理、非 DSH 空 profile 校验；UI provider chip（仅文本含 profile，不带图标）/目标行/工具抽屉卡片/默认设置/条目/同步/diff 独立目标与仅含 profile 名的 profile tag（不带图标；应用目标行 Checkbox 内与工具抽屉卡片头工具名前显示对应工具图标）、TestID 目标 key、输入与刷新携带 profile | `internal/providers` DSH/commands/service + `internal/ui/providers` target/tag/controller/dialog/drawer | `TestDshProfilesDiscoveryFiltering`、`TestDshProfilesDiscoveryReadErrorExposed`、`TestDshProfilesIsolateApplyPreviewAndState`、`TestDshProfilesShareCredentialsAndRemoveOnlyWhenUnreferenced`、`TestDshProfileValidationAndNonDshRejects`、`TestDshProfilesInvalidEachProfileLoadErrorIsolation`、`TestDshProfilesExternalRemovalIsScoped`、`TestDshProfilesPreviewCleansGlobalLegacyWithoutWriting`、`TestPROV22DshProfileTargetsApplySyncAndDrawer`、`TestPROV22DshProfileModelRules` | 已覆盖 |
## 2. 旧 Vue 组件清单（71 个，含 18 个 dialog 类组件）

标记：`[D]` = 位于 `components/dialogs/` 的弹窗/抽屉组件，共 18 个；`[R]` = 面板内可复用行/卡组件。目标列给出 NSGo 视图/组件归属包；实现可重新设计布局与拆分，但不得丢失对应 BDD 覆盖的行为。

### 2.1 app（3）

| 旧文件（`frontend/src/`） | 目标（`internal/ui/...`）与去向 | 覆盖 | 状态 |
|---|---|---|---|
| `App.vue` | `app` 根视图/模式切换与根 scope | SHELL-01/02/03/04 | 已删除（旧前端清理） |
| `app/components/AppModeRail.vue` | `app` 模式栏 | SHELL-02 | 已删除（旧前端清理） |
| `app/components/AboutWorkspace.vue` | `app` 关于页（展示/清缓存） | SHELL-05/06/07/08/09 | 已删除（旧前端清理） |

### 2.2 shared（14，保留为 `internal/ui/shared` 组件）

| 旧文件（`frontend/src/shared/ui/`） | 目标/行为 | 覆盖 | 状态 |
|---|---|---|---|
| `AppCard.vue` | 共享卡片容器（点击/标题按钮可访问） | UI-06/10 + 各卡片 | 已删除（旧前端清理） |
| `AppCheckbox.vue` | 语义复选框 | UI-09 | 已删除（旧前端清理） |
| `AppFieldError.vue` | 字段错误呈现 | UI-07/10 | 已删除（旧前端清理） |
| `AppInfoTip.vue` | 静态说明图标，不触发父级 | UI-06 | 已删除（旧前端清理） |
| `AppInput.vue` | 输入框基础样式/错误关联 | UI-07 | 已删除（旧前端清理） |
| `AppLoadError.vue` | 原位加载错误 + 重试 + busy | UI-10 + 各页面 | 已删除（旧前端清理） |
| `AppMultiSelect.vue` | 多选下拉 | UI-08 | 已删除（旧前端清理） |
| `AppPageHeader.vue` | 页面页头/actions 插槽 | UI-10 + 各页 | 已删除（旧前端清理） |
| `AppResultBadge.vue` | 状态 pill/徽标（tone 语义） | UI-10 | 已删除（旧前端清理） |
| `AppSecretInput.vue` | 密钥遮蔽/显隐切换 | UI-07 + PROV-04 | 已删除（旧前端清理） |
| `AppSelect.vue` | 单选下拉 | UI-08 | 已删除（旧前端清理） |
| `AppTooltip.vue` | 浮层 tooltip（翻面/夹取） | UI-05/11 | 已删除（旧前端清理） |
| `ConfirmDialog.vue` | 确认弹窗语义 | UI-04 + 各确认流程 | 已删除（旧前端清理） |
| `DialogShell.vue` | 对话框栈/焦点/滚动锁/遮罩/Esc | UI-01/02/03 + 全部弹窗 | 已删除（旧前端清理） |

> 新共享组件层映射（2026-12-23 自定义组件层恢复；旧文件已于 2026-12-24 随 frontend/ 删除）：`AppCard` → `shared.Card`（内容卡）/`shared.SectionCard`（header/body/footer 三段色带卡）/`shared.Panel`（列头色带 + 填充滚动容器），另有 `shared.Section` 组织页内分组、`shared.Inset` 作为卡内下沉信息井；`AppPageHeader` → `shared.PageHeader`；`AppCheckbox` → `ui.Checkbox`；`AppFieldError` → `shared.FieldError/FieldErrorFunc`；`AppInfoTip` → `shared.InfoTip/InfoTipFunc`；`AppInput` → `shared.Field` 封装 `ui.Input`；`AppLoadError` → `shared.LoadErrorBox`；`AppMultiSelect` → `shared.MultiSelect`（`ui.Popover` + `ui.Checkbox` 封装）；`AppSelect` → NSGo `ui.Select`；`AppResultBadge` → `shared.Badge`/`shared.ResultBadge`；`AppSecretInput` → `shared.SecretInput`；`AppTooltip` → `shared.Tooltip`（自绘可移入气泡 + NSGo 核心 hint hooks，替换各域 `ui.Tooltip`）；`ConfirmDialog` → `shared.ConfirmDialog`；`DialogShell` → `shared.Dialog`（基于 NSGo `base.Dialog` 模态层的自定义三段式外壳）/`DialogBody`。`shared` 控制器新增 `LatestWins`/`PagedMachine`/`LoadElapsed`/`Debouncer`（sessions/usage 等已改用）与已有 `Guard`/error/format；应用内通知由 `shared.Notifier` 统一承载（根视图唯一通知浮层）。各域自定义行/卡（SourceRow/PathStatusRow/McpCard/ProviderDiffPreview 等）由对应 feature 包使用上述共享层实现，交互契约不变。

### 2.3 sessions（17）

| 旧文件（`frontend/src/features/sessions/components/` 除注明） | 目标（`internal/ui/sessions/...`）与行为 | 覆盖 | 状态 |
|---|---|---|---|
| `SessionWorkspace.vue` | 会话根视图：列表/详情切换 + 状态保留 | SESS-01/07/15、SHELL-03 | 已删除（旧前端清理） |
| `SourceSwitcher.vue` | 来源下拉（全部/来源计数/disabled） | SESS-01/02 | 已删除（旧前端清理） |
| `SessionList.vue`（实际 `components/SessionList.vue`） | 列表页工具栏/卡片/分页/滚动 | SESS-03/04/05/06 | 已删除（旧前端清理） |
| `SessionDetail.vue` | 详情概览/返回/agent tabs/时间线壳 | SESS-07/08/09/14 | 已删除（旧前端清理） |
| `MessageTimeline.vue` | 消息时间线分发项渲染 | SESS-09/10/11 | 已删除（旧前端清理） |
| `EventTimeline.vue` | Raw 事件卡片列表 | SESS-12 | 已删除（旧前端清理） |
| `MessageBlockContent.vue` | Markdown/纯文本块渲染（原始 HTML 转义） | SESS-10 | 已删除（旧前端清理） |
| `ToolRow.vue` | 工具行默认收起/展开详情 | SESS-10/11 | 已删除（旧前端清理） |
| `CollapsedBlockRow.vue` | 折叠块/思考 Markdown 展开 | SESS-10/11 | 已删除（旧前端清理） |
| `MessageErrorRow.vue` | 消息错误行 | SESS-10/11 | 已删除（旧前端清理） |
| `ImageRow.vue` | data:image 内联 / 外链引用行仅展开 payload | SESS-10 | 已删除（旧前端清理） |
| `ProcessGroupRow.vue` | 过程分组行嵌套子行 | SESS-10/11 | 已删除（旧前端清理） |
| `SubagentEntryRow.vue` | Pi 子代理入口行 | SESS-13 | 已删除（旧前端清理） |
| `SubagentFlow.vue` | 只读子代理消息流（不分组/不嵌套子代理） | SESS-13/14 | 已删除（旧前端清理） |
| `SubagentProcessDialog.vue` | Pi 子代理过程弹窗 `[D]`（旧在 components 根，非 dialogs 目录） | SESS-13 | 已删除（旧前端清理） |
| `SubagentGroupRow.vue` | family marker 子代理入口行 | SESS-14 | 已删除（旧前端清理） |
| `SubagentGroupDialog.vue` | family 子代理加载弹窗（按需取后端消息） | SESS-14 | 已删除（旧前端清理） |

### 2.4 usage（3）

| 旧文件（`frontend/src/features/usage/components/`） | 目标（`internal/ui/usage/...`） | 覆盖 | 状态 |
|---|---|---|---|
| `UsageWorkspace.vue`（位于 features/usage 根） | 统计页根视图/筛选/空态/错误 | USAGE-01..04、08 | 已删除（旧前端清理） |
| `UsageMetricsRow.vue` | 指标卡与构成条 | USAGE-04 | 已删除（旧前端清理） |
| `UsageTrendChart.vue` | Canvas 趋势图/图例/tooltip/键盘可访问性 | USAGE-05/06/07 | 已删除（旧前端清理） |

### 2.5 workspace（21，含 9 个 dialog 类组件）

| 旧文件（`frontend/src/features/workspace/`） | 目标（`internal/ui/workspace/...`）与行为 | 覆盖 | 状态 |
|---|---|---|---|
| `Workspace.vue` | 旧配置与分发壳（页头/双 tab/刷新/状态）；已由 Skills/MCP 双顶层页 + 无外层大卡片/条目小卡片信息架构取代 | WS-01..05/08 | 已删除（旧前端清理） |
| `components/panels/SkillsPanel.vue` | Skills 顶层页动作区/展示区双列小卡片/问题卡/弹窗宿主 | WS-02/06/07、SKILLS-01..18 | 已删除（旧前端清理） |
| `components/panels/McpPanel.vue` | MCP 顶层页动作区/展示区双列小卡片/问题卡/弹窗宿主 | WS-02/06/07、MCP-01..14 | 已删除（旧前端清理） |
| `components/SourceRow.vue` | 来源卡（标题/描述/meta/patterns/管理关联） | SKILLS-02 | 已删除（旧前端清理） |
| `components/ConfigProblemCard.vue` | 配置问题条目卡（删除按钮条件） | WS-06/07、SKILLS-18、MCP-17 | 已删除（旧前端清理） |
| `components/PathStatusRow.vue` | 可折叠路径/来源区块行（状态/动作插槽） | SKILLS-12/14/16/17 | 已删除（旧前端清理） |
| `components/ProjectPathPresets.vue` | 项目内路径 composer（创建路径弹窗共用） | SKILLS-05、MCP-06 | 已删除（旧前端清理） |
| `components/SkillDiscoveryPreview.vue` | 发现预览双列（将导入/被排除） | SKILLS-07/08/09 | 已删除（旧前端清理） |
| `components/SkillOptionRow.vue` | 技能选择行（勾选/状态徽标/描述） | SKILLS-12/13 | 已删除（旧前端清理） |
| `components/SelectAllCheckbox.vue` | 三态全选框（可访问） | UI-09、SKILLS-13 | 已删除（旧前端清理） |
| `components/BatchGitImportResultList.vue` | 批量导入结果列表（汇总/逐项状态） | SKILLS-07 | 已删除（旧前端清理） |
| `components/McpCard.vue` | MCP 服务卡 + 巡检路径 pill | MCP-01/04 | 已删除（旧前端清理） |
| `components/dialogs/SkillImportDialog.vue` `[D]` | 新增来源导入弹窗（git/local/batch） | SKILLS-07/08 | 已删除（旧前端清理） |
| `components/dialogs/SkillSourceEditDialog.vue` `[D]` | 来源编辑/预览/删除入口 | SKILLS-09 | 已删除（旧前端清理） |
| `components/dialogs/SkillSourceExportDialog.vue` `[D]` | 导出批量 JSON + 复制反馈 | SKILLS-10 | 已删除（旧前端清理） |
| `components/dialogs/SkillPathCreateDialog.vue` `[D]` | 技能路径创建/编辑/删除入口 | SKILLS-04/05/06 | 已删除（旧前端清理） |
| `components/dialogs/SkillPathManageDialog.vue` `[D]` | 路径侧管理技能（加载/勾选/预演/应用/移除/冲突） | SKILLS-11..15 | 已删除（旧前端清理） |
| `components/dialogs/SourceAssociatedDialog.vue` `[D]` | 来源侧管理关联（双预演/拉取/降级/更新/三层移除） | SKILLS-16/17 | 已删除（旧前端清理） |
| `components/dialogs/McpCreateDialog.vue` `[D]` | MCP 服务创建/编辑/删除入口 | MCP-02/03/04 | 已删除（旧前端清理） |
| `components/dialogs/McpPathCreateDialog.vue` `[D]` | MCP 路径创建/编辑/删除入口/预设/格式 | MCP-05/06/07/08/09 | 已删除（旧前端清理） |
| `components/dialogs/McpSyncDialog.vue` `[D]` | MCP 矩阵同步/预演确认/逐格结果 | MCP-10..14 | 已删除（旧前端清理） |

### 2.6 providers（13，含 9 个 dialog 类组件）

| 旧文件（`frontend/src/features/providers/`） | 目标（`internal/ui/providers/...`）与行为 | 覆盖 | 状态 |
|---|---|---|---|
| `ProvidersWorkspace.vue` | 模型配置页根视图/弹窗嵌套/抽屉编排 | PROV-01..17/19 | 已删除（旧前端清理） |
| `components/panels/ProvidersPanel.vue` | 提供商列表/搜索/卡片/新增 | PROV-01/02 | 已删除（旧前端清理） |
| `components/ModelSelectionList.vue` | 共享模型选择列表（搜索/全选/计数/disabled） | PROV-18、06/10/11 | 已删除（旧前端清理） |
| `components/ProviderDiffPreview.vue` | Diff 预览左右栏/配对/横向滚动/脱敏 | PROV-17 | 已删除（旧前端清理） |
| `components/dialogs/ProviderEditDialog.vue` `[D]` | 新增两步/编辑/元数据/模型目录/删除 | PROV-02..08 | 已删除（旧前端清理） |
| `components/dialogs/ProviderModelDialog.vue` `[D]` | 手工新增模型 + models.dev 入口 | PROV-07/08 | 已删除（旧前端清理） |
| `components/dialogs/ModelsDevCompleteDialog.vue` `[D]` | models.dev 唯一/多候选/未找到/失败 | PROV-08 | 已删除（旧前端清理） |
| `components/dialogs/ProviderFetchModelsDialog.vue` `[D]` | 拉取模型弹窗 / attempts / 选择 | PROV-06 | 已删除（旧前端清理） |
| `components/dialogs/ProviderApplyTargetDialog.vue` `[D]` | 应用目标选择/阻断/批量入口 | PROV-09 | 已删除（旧前端清理） |
| `components/dialogs/ProviderApplyDialog.vue` `[D]` | 单工具应用/自动预览/默认值与思考等级 | PROV-10 | 已删除（旧前端清理） |
| `components/dialogs/ProviderSyncDialog.vue` `[D]` | 同步模型 / 批量应用（apply）双模式 | PROV-11/12/13 | 已删除（旧前端清理） |
| `components/dialogs/ReasoningLevelsSelect.vue` `[D]` | 思考等级下拉/映射展示 | PROV-10/16/20 | 已删除（旧前端清理） |
| `components/dialogs/ToolConfigDrawer.vue` `[D]` | 工具配置抽屉/搜索筛选/条目表/默认模型与思考等级 | PROV-14/15/16 | 已删除（旧前端清理） |

> 注：`SubagentProcessDialog.vue` 与 `SubagentGroupDialog.vue` 位于 `sessions/components/` 根而非 `dialogs/` 目录，因此 18 个 `[D]` 以 `components/dialogs/` 为准；两者同样是弹窗语义，目标仍使用 `shared` 对话框栈。旧 71 组件计数包含上述全部条目：3 + 14 + 17 + 3 + 21 + 13 = 71。

## 3. 旧 TS 非测试模块清单（60 个）去向

`frontend/src` 共 101 `.ts`，其中 41 个测试（§5 单列），其余 60 个按域归档如下。总原则：`bindings.ts`、业务 `api.ts`、TS `types.ts` 随 Wails 生成物删除；纯规则/控制器迁 Go 测试与 `internal/ui/<feature>` 控制器；业务规则归属域或 Go 模型，不在 UI 重复。

| 域 | 文件（`frontend/src/` 下，逐项） | 去向 | 状态 |
|---|---|---|---|
| 根（2） | `main.ts`、`vite-env.d.ts` | 随 Vite 入口删除 | 已删除（旧前端清理） |
| app（2） | `app/api.ts`、`app/app-mode.ts` | app 模式常量/导航 → `internal/ui/app`；版本 API 改直接 `core.App().Version`，清缓存走 session 域入口 | 已删除（旧前端清理） |
| shared（12） | `shared/lib/agent-labels.ts`、`bindings.ts`、`errors.ts`、`format.ts`、`infinite-scroll.ts`、`join-classes.ts`、`latest-wins.ts`、`popover-position.ts`、`request-guard.ts`、`tooltip-position.ts`、`use-load-elapsed.ts`、`sticky-shadow.ts` | `errors/format/join-classes` → Go 工具；`latest-wins/request-guard/use-load-elapsed/infinite-scroll` → Go 控制器；`popover-position/tooltip-position/sticky-shadow` → NSGo 浮层/视觉（可重设计但保留行为测试）；`agent-labels.ts` 删除，名称由 `internal/agents` 生成测试守；`bindings.ts` 删除 | 已删除（旧前端清理） |
| providers（5） | `providers/api.ts`、`composables/useProviderApplyDialog.ts`、`useProvidersAction.ts`、`useProvidersState.ts`、`model.ts` | api 删除；控制器 → `internal/ui/providers` + Go 测试；`model.ts` 全部规则迁 Go 表驱动（PROV-20） | 已删除（旧前端清理） |
| sessions（15） | `sessions/api.ts`、`composables/createPagedList.ts`、`session-detail-helpers.ts`、`useKeepAliveScroll.ts`、`useProcessRowExpand.ts`、`useSessionTimeline.ts`、`useSessionWorkspaceState.ts`、`session-identity.ts`、`session-models.ts`、`session-selection.ts`、`source-app.ts`、`subagent-payload.ts`、`timeline-group.ts`、`token-usage.ts`、`types.ts` | api/types 删除；分页/时间线/详情/选择/分组/子代理/模型/token 规则迁 Go 单测或 `internal/ui/sessions`；列表↔详情保留列表挂载与滚动、离开模式销毁重进重载（不保留 KeepAlive 机制）；source-app 产品名走 `internal/agents` | 已删除（旧前端清理） |
| usage（4） | `usage/api.ts`、`composables/useUsageState.ts`、`model.ts`、`types.ts` | api/types 删除；`model.ts` 与 useUsageState 迁 Go 表驱动/控制器（USAGE-09），图表与指标视图用 Go 类型 | 已删除（旧前端清理） |
| workspace（20） | `workspace/api.ts`、`composables/useMcpMutations.ts`、`useMcpPathMutations.ts`、`useMcpSync.ts`、`useProjectPathPresets.ts`、`useSkillImport.ts`、`useSkillPathMutations.ts`、`useSkillPreview.ts`、`useSkillSourceEdit.ts`、`useSourceAssociatedPreview.ts`、`useWorkspaceAction.ts`、`useWorkspaceState.ts`、`configProblems.ts`、`mcpForm.ts`、`mcpSync.ts`、`model.ts`、`skillDirLink.ts`、`skillPathManage.ts`、`syncAssociations.ts`、`types.ts` | api/types 删除；工作区状态/动作/预览/预设/技能路径管理/来源关联/问题分类/同步规则 → Go 控制器与纯逻辑单测（对应 SKILLS/MCP/WS 场景）；`mcpForm`/`mcpSync`/`model` 迁 Go 单测；`skillDirLink` 映射 → UI 状态；`syncAssociations` receipt 文案规则迁 Go 单测；MCP 格式/解析规则仍归 `internal/workspace` 域 | 已删除（旧前端清理） |

合计 2 + 2 + 12 + 5 + 15 + 4 + 20 = 60。

## 4. 旧样式文件清单（27 `.css`）去向

全部为 Wails/Vue Web 样式，**不迁移 CSS/DOM 体系**；静态外观改用 NSGo 主题与样式（浅/深色令牌与组件口径见 [ui-design-language.md](ui-design-language.md)、[features/shared-ui.md §1.3](../features/shared-ui.md)、`better-ui` 参考）。旧 CSS 清单留档以便核对布局/状态类（如粘性工具栏、双列独立滚动、侧栏折叠、响应式断点）是否在规格中：

- app（3）：`app/components/about-workspace.css`、`app/components/app-mode-rail.css`、`app/styles/shell.css`
- shared（14）：`shared/ui/app-card.css`、`app-checkbox.css`、`app-field-error.css`、`app-info-tip.css`、`app-input.css`、`app-load-error.css`、`app-multi-select.css`、`app-page-header.css`、`app-result-badge.css`、`app-secret-input.css`、`app-select.css`、`app-tooltip.css`、`confirm-dialog.css`、`dialog-shell.css`
- sessions（4）：`features/sessions/components/session-detail.css`、`session-list.css`、`source-switcher.css`、`styles/workspace.css`
- usage（3）：`features/usage/components/usage-metrics-row.css`、`usage-trend-chart.css`、`features/usage/styles.css`
- workspace（1）：`features/workspace/styles.css`
- providers（1）：`features/providers/styles.css`
- 根（1）：`styles.css`

状态：**明确移出**（CSS 体系由 NSGo 样式替代；旧布局行为中必须保留的滚动/浮层/粘性区域已写入 features 与 BDD，验收不使用 CSS 像素对比）。

## 5. 旧前端测试文件去向（41 个，逐文件）

状态：**已删除（旧前端清理）**（旧测试已于 2026-12-24 随 `frontend/` 删除；断言逐条转到 Go 测试/BDD，不得弱化删减）。

### 5.1 shared（7）

| 旧测试（`frontend/src/shared/lib/`） | 迁移目标 | 对应 BDD | 状态 |
|---|---|---|---|
| `agent-labels.test.ts` | 由 `internal/agents` 导出测试覆盖产品名/来源别名（`agent-labels.ts` 删除） | SHELL-05、SHELL 文档 §7 | 已删除（旧前端清理） |
| `format.test.ts` | Go `TestFormatTokenCount`/`TestFormatTimestampUnknownAndLocal` | UI 逻辑、SESS-06/08 | 已删除（旧前端清理） |
| `infinite-scroll.test.ts` | Go 滚动控制器单测（isNearBottom 阈值/自定义阈值） | SESS-03、UI-11 | 已删除（旧前端清理） |
| `latest-wins.test.ts` | Go `TestLatestWins*`（6 组行为） | UI 逻辑、SHELL/各详情加载 | 已删除（旧前端清理） |
| `popover-position.test.ts` | NSGo 浮层定位测试（可用 Go 布局测试替代但保留翻转/夹取语义） | UI-05/11 | 已删除（旧前端清理） |
| `tooltip-position.test.ts` | NSGo tooltip 定位测试（默认下/上对齐/视口夹取/贴边翻面/超宽回落） | UI-05/11 | 已删除（旧前端清理） |
| `use-load-elapsed.test.ts` | Go `TestLoadElapsed*`（启动/100ms/停格/重启归零/清理）；生产界面不再展示“已用时” | SESS-18（控制器单测） | 已删除（旧前端清理） |

### 5.2 providers（2）

| 旧测试（`frontend/src/features/providers/`） | 迁移目标 | 对应 BDD | 状态 |
|---|---|---|---|
| `model.test.ts`（1084 行） | `TestPROV20ProvidersModelRulesTableTests`（全部规则逐条迁 Go 表驱动，不删弱断言） | PROV-20 + PROV-04..16 集成 | 已删除（旧前端清理） |
| `composables/useProvidersAction.test.ts` | `TestPROV19ProvidersActionAndStateControllers` | PROV-19 | 已删除（旧前端清理） |

### 5.3 sessions（13）

| 旧测试（`frontend/src/features/sessions/`） | 迁移目标 | 对应 BDD | 状态 |
|---|---|---|---|
| `components/MessageBlockContent.test.ts` | Go 渲染/Markdown 安全与 GFM 规则测试 + UI 集成 | SESS-10 | 已删除（旧前端清理） |
| `composables/createPagedList.test.ts`（24） | Go `TestPagedList*`/`TestSESS16PagedListControllerRules` | SESS-03/05/16 | 已删除（旧前端清理） |
| `composables/session-detail-helpers.test.ts` | Go 单测（event key/agentId/lifecycle/agentDisplayLabel） | SESS-12/14 | 已删除（旧前端清理） |
| `composables/useProcessRowExpand.test.ts` | Go 行展开状态单测/UI 交互 | SESS-10 | 已删除（旧前端清理） |
| `composables/useSessionTimeline.test.ts` | Go 时间线加载控制器单测 | SESS-09 | 已删除（旧前端清理） |
| `composables/useSessionWorkspaceState.test.ts` | Go 工作区状态控制器单测 | SESS-02/15 | 已删除（旧前端清理） |
| `session-models.test.ts` | Go 单测 | SESS-06/08 | 已删除（旧前端清理） |
| `session-selection.test.ts` | Go 单测（resolveSelectedSummary/canLoadDetail/placeholderOverview） | SESS-02/07 | 已删除（旧前端清理） |
| `source-app.test.ts` | `internal/agents` 测试 | 来源产品名约束 | 已删除（旧前端清理） |
| `subagent-payload.test.ts` | Go 单测（runs 解析/失败判定） | SESS-11/13 | 已删除（旧前端清理） |
| `timeline-group.test.ts`（23） | Go 单测逐条迁移（配对/孤儿/子代理/嵌套/family/搜索/摘要） | SESS-11 | 已删除（旧前端清理） |
| `token-usage.test.ts` | Go 单测（总量/命中率/floor 99.6 不进位/格式化/占位） | SESS-06/08、USAGE-04 | 已删除（旧前端清理） |
| `model.test.ts`（Grok Build/Pi/DSH 来源标签契约） | `internal/agents` 来源名/别名测试 | 来源注册与命名 | 已删除（旧前端清理） |

### 5.4 usage（2）

| 旧测试（`frontend/src/features/usage/`） | 迁移目标 | 对应 BDD | 状态 |
|---|---|---|---|
| `composables/useUsageState.test.ts` | Go 控制器单测（筛选重置等）+ 跨进入偏好保留 | USAGE-01/03/09 | 已删除（旧前端清理） |
| `model.test.ts`（22 组/33 断言） | `TestUSAGE09UsageModelRulesTableTests` 全量迁移 | USAGE-02/04/09 | 已删除（旧前端清理） |

### 5.5 workspace（17）

| 旧测试（`frontend/src/features/workspace/`） | 迁移目标 | 对应 BDD | 状态 |
|---|---|---|---|
| `composables/useMcpMutations.test.ts` | Go 控制器测试 | MCP-03/04 | 已删除（旧前端清理） |
| `composables/useMcpPathMutations.test.ts` | Go 控制器测试 | MCP-05/08 | 已删除（旧前端清理） |
| `composables/useProjectPathPresets.test.ts` | Go 控制器/校验测试（含 11 组） | SKILLS-05、MCP-06 | 已删除（旧前端清理） |
| `composables/useSkillImport.test.ts` | Go 控制器测试 | SKILLS-07 | 已删除（旧前端清理） |
| `composables/useSkillPathMutations.test.ts` | Go 控制器测试 | SKILLS-04/06 | 已删除（旧前端清理） |
| `composables/useSkillPreview.test.ts` | Go 控制器测试（防抖/令牌/文本比对/失败保留） | SKILLS-08 | 已删除（旧前端清理） |
| `composables/useSkillSourceEdit.test.ts` | Go 控制器测试 | SKILLS-09 | 已删除（旧前端清理） |
| `composables/useSourceAssociatedPreview.test.ts` | Go 控制器测试（11 条） | SKILLS-16 | 已删除（旧前端清理） |
| `composables/useWorkspaceAction.test.ts` | Go 控制器测试 | WS-05 | 已删除（旧前端清理） |
| `composables/useWorkspaceState.test.ts` | Go 控制器测试 | WS-01/03/04 | 已删除（旧前端清理） |
| `configProblems.test.ts` | Go 单测（分类/顺序/canDelete） | WS-06 | 已删除（旧前端清理） |
| `mcpForm.test.ts` | Go 表单纯逻辑测试 | MCP-02/05 | 已删除（旧前端清理） |
| `mcpSync.test.ts` | Go 纯逻辑测试 | MCP-10/11/12/13 | 已删除（旧前端清理） |
| `model.test.ts`（Skills/通用 + MCP 部分） | Go 单测（buildSkillPathErrors/export json/buildMcpPathErrors/formatMcpTransport） | SKILLS-04/10、MCP-05 | 已删除（旧前端清理） |
| `skillDirLink.test.ts` | Go/UI 状态映射测试 | SKILLS-03 | 已删除（旧前端清理） |
| `skillPathManage.test.ts`（13 组） | Go 单测（`TestSkillPathManageRules`） | SKILLS-13 | 已删除（旧前端清理） |
| `syncAssociations.test.ts` | Go 单测（receipt/状态映射） | SKILLS-14/17 | 已删除（旧前端清理） |

> 旧 Vue 组件本身没有组件测试（上述 41 测试均为纯模块/composable）；组件级行为由 BDD 首次覆盖并纳入实现验收。

## 6. 旧后端导出方法清单（63 个）

旧服务壳退场：`internal/{session,workspace,providers}` 域包不导入 NSGo、互不依赖；新增 Go UI 通过各域 DTO/入口调用（不再经 Wails 绑定或 reflection 字符串参数）。下表“保留”均为**业务能力保留**；方法签名改为 Go 类型化，壳层参数解析/枚举错误文案测试迁到新域入口测试。

### 6.1 session（9）

| 旧方法（`SessionService`） | 消费场景 | 新归属/说明 | 状态 |
|---|---|---|---|
| `DetectSources` | 来源列表、探测失败条 | `internal/session` 域（sources 注册表驱动） | 保留（原生选择器） |
| `ClearSessionCaches` | 关于页清缓存（清内存 + summary v5/rows v1/usage-day v3） | 同上；文件名/路径不变 | 保留 |
| `ListSessions` | 分页/搜索/排序/合并视图 | 同上；limit [1,200]、refresh=false 失败自动 retry 一次等语义保留 | 保留 |
| `RefreshSessions` | 列表刷新、来源回退 | 同上；仅内存刷新，不清持久库 | 保留 |
| `GetSessionOverview` | 详情概览 | 同上；必须具体来源，`all` 报 Unsupported | 保留 |
| `GetSessionMessages` | 消息时间线全量 | 同上 | 保留 |
| `GetSessionAgentMessages` | family 子代理按需拉取 | 同上；分组取 group 契约需保留或显式调整 | 保留 |
| `GetSessionEvents` | Raw 事件全量 | 同上 | 保留 |
| `GetUsageStats` | usage 页面数据 | 同上；来源顺序/时区/缓存契约不变 | 保留 |

### 6.2 workspace（42）

分组索引（42 方法，逐项以下表为准）：预设/环境 4（1–4）；状态 1（5）；原生选择器 5（6–10）；MCP 同步 2（11–12）；技能发现/导入 5（13–17）；技能路径 CRUD 3（18–20）；MCP 路径 CRUD 4（21–24，24 清理预演已删除）；MCP 服务 CRUD 3（25–27）；技能来源 CRUD 2（28–29，`DeleteSkillSources` 无 UI 入口但 API 保留）；Skills 路径内容与关联/应用 10（30–39，`GetSyncSkillOptions` 只读本地缓存）；Git 拉取 2（40–41：`RefreshGitSkillSource` 单来源、`SyncSkillSources` 全局）；来源编辑配置 1（42）。合计 4+1+5+2+5+3+4+3+2+10+2+1 = 42。各方法消费功能与域语义说明：预设与格式信息按 `AgentSpecs`/env 解析并由弹窗展示；选择器只锁弹窗、取消返回 null（NSGo 用原生文件选择器封装替换 Wails DialogPort，选择行为与错误文案不变）；`GetWorkspaceState` 走按条目解析并附 inspection 与 `skillSourcesLastFetchedAt`；发现/导入写 config 不建链接（`DiscoverGitSkills` 的 refresh 控制是否浅克隆；snapshot LRU 4、批量 JSON 严格 schema 且每个来源浅克隆一次）；删路径只删登记，删来源先清盘后提交、重复 id 一并删、git cache 无引用才删；路径/来源关联/应用严格执行计划并返回逐单元回执；来源关联双预演与执行只读本地缓存；git 浅克隆经 `skillSyncMu` 串行，全局按 12h 或 force 执行、失败也刷新全局标记，单来源不改全局时间，无取消槽；MCP 路径删除只删登记、MCP 服务删除先清理后提交、改名锁内手术；MCP 同步严格解析、按期望态收敛、逐格回执与 warnings。

| # | 方法 | 功能组 | 状态 |
|---:|---|---|---|
| 1 | `GetSkillPathPresets` | 技能路径预设 | 保留 |
| 2 | `GetMcpPathPresets` | MCP 路径预设 | 保留 |
| 3 | `GetProjectPathPresets` | 项目内路径预设 | 保留 |
| 4 | `GetMcpFormatInfos` | MCP 格式信息 | 保留 |
| 5 | `GetWorkspaceState` | 工作区状态 | 保留 |
| 6 | `SelectLocalSkillSourceDirectory` | 选择本地来源目录 | 保留（原生选择器） |
| 7 | `SelectSkillBatchImportFile` | 选择批量 JSON 文件 | 保留（原生选择器） |
| 8 | `SelectSkillPathDirectory` | 选择技能目录 | 保留（原生选择器） |
| 9 | `SelectProjectDirectory` | 选择项目目录 | 保留（原生选择器） |
| 10 | `SelectMcpPathConfigFile` | 选择 MCP 配置文件 | 保留（原生选择器） |
| 11 | `PreviewMcpSync` | MCP 同步预演 | 保留 |
| 12 | `SyncMcpsToPaths` | MCP 同步执行 | 保留 |
| 13 | `DiscoverGitSkills` | Git 技能发现（`refresh` 控制浅克隆） | 保留 |
| 14 | `DiscoverLocalSkills` | 本地技能发现 | 保留 |
| 15 | `FilterDiscoveredSkills` | 发现结果按 patterns 过滤 | 保留 |
| 16 | `ImportDiscoveredSkills` | 导入发现的技能来源 | 保留 |
| 17 | `ImportBatchGitSkills` | 批量 Git 导入 | 保留 |
| 18 | `CreateSkillPath` | 新增技能路径 | 保留 |
| 19 | `UpdateSkillPath` | 修改技能路径 | 保留 |
| 20 | `DeleteSkillPath` | 删除技能路径（保留盘上内容） | 保留 |
| 21 | `CreateMcpPath` | 新增 MCP 路径 | 保留 |
| 22 | `UpdateMcpPath` | 修改 MCP 路径 | 保留 |
| 23 | `DeleteMcpPath` | 删除 MCP 路径（只删登记，不动工具配置） | 保留 |
| 24 | `PreviewMcpPathCleanup` | MCP 路径清理预演 | 删除（删除路径不再清理配置文件） |
| 25 | `CreateWorkspaceMCP` | 新增 MCP 服务 | 保留 |
| 26 | `UpdateWorkspaceMCP` | 修改/改名并同步已安装路径 | 保留 |
| 27 | `DeleteWorkspaceMCP` | 删除 MCP 服务（先盘面清理） | 保留 |
| 28 | `DeleteSkillSource` | 删除来源（先清理链接/缓存，后提交登记） | 保留 |
| 29 | `DeleteSkillSources` | 批量删除来源（无 UI 入口，API 保留） | 保留 |
| 30 | `GetSkillPathOverview` | 技能路径计数概览 | 已移除（2026-12-25 并入 `GetWorkspaceState` 单次扫描，见决策记录 2026-12-25-workspace-state-single-scan） |
| 31 | `GetSkillPathContent` | 路径内容/链接/外部技能 | 保留 |
| 32 | `RemoveSkillPathEntry` | 移除链接/外部技能 | 保留 |
| 33 | `PreviewSourceAssociatedUpdate` | 来源关联更新预演 | 保留 |
| 34 | `PreviewSourceAssociatedRemoval` | 来源关联移除预演 | 保留 |
| 35 | `GetSyncSkillOptions` | 路径管理按来源取技能（只读本地缓存） | 保留 |
| 36 | `UpdateSourceAssociated` | 来源侧更新已关联路径 | 保留 |
| 37 | `PreviewSkillPathChanges` | 路径侧应用预演 | 保留 |
| 38 | `ApplySkillPathChanges` | 路径侧应用执行 | 保留 |
| 39 | `RemoveSourceSync` | 来源侧移除链接 | 保留 |
| 40 | `RefreshGitSkillSource` | 单来源强制浅克隆更新（不改全局时间） | 保留 |
| 41 | `SyncSkillSources` | 全局拉取（12h 到期或 force 强制；串行浅克隆） | 保留 |
| 42 | `UpdateSkillSource` | 编辑来源配置 | 保留 |

### 6.3 providers（11）

| 旧方法（`ProvidersService`） | 消费功能 | 新归属/约束 | 状态 |
|---|---|---|---|
| `GetProvidersState` | 页面加载/刷新/工具配置抽屉 | `internal/providers` 域；与 `GetProviderAppState` 查询边界保留 | 保留 |
| `GetProviderAppState` | 单目标（app + profile）定点刷新/抽屉 | 同上；不触发整页 loading | 保留 |
| `UpsertProvider` | 新增两步/编辑保存 | 归一化 ID、Key 清空删除等语义保留；明文保存在 providers.yaml/写入内存/目标配置，预览/错误摘要不做脱敏，日志不记 Key | 保留 |
| `SetProviderAppReasoningLevel` | 工具默认思考等级（及默认模型写入相关） | 只在受支持工具显示；默认档不兼容发警告通知（手动关闭）并降档/跳过写入，不阻断 | 保留 |
| `DeleteProvider` | 提供商删除 | Claude 引用拒绝等约束保留 | 保留 |
| `FetchProviderModelsDirect` | 拉取模型（当前表单 protocol/baseUrl/apiKey） | attempts 逐跳/响应摘要原文明细语义保留（不做脱敏） | 保留 |
| `FetchModelsdevCatalog` | models.dev 补全（forceRefresh 参数） | 唯一/多候选/未找到/超时错误语义保留 | 保留 |
| `PreviewProviderApply` | 单工具/同步/批量应用自动预览 | 返回旧/新原文 `{path, exists, oldContent, newContent}` 与 warnings（不脱敏）；默认思考等级不兼容进 warnings 并降档/跳过写入；不落盘 | 保留 |
| `ApplyProviderToApp` | 应用/同步/批量/默认模型切换 | 写前校验；返回 warnings；成功后刷新目标卡片 | 保留 |
| `RemoveProviderFromApp` | 工具配置抽屉移除受管条目（app + profile） | drifted 可移除；清默认模型引用；external 拒绝；DSH 共享凭据仅在无剩余引用时清理 | 保留 |
| `RemoveExternalEntry` | 工具配置抽屉删除外部条目（app + profile） | Claude 外部无删除；失败走应用内通知 `provider-remove-error` | 保留 |

### 6.4 app（1）

| 旧方法（`AppInfoService`） | 新去向 | 状态 |
|---|---|---|
| `Version()`（`appinfo.go` 常量 `"0.3.0"` + 守卫测试） | 删除 `appinfo.go` 与版本常量守卫；统一 `core.App().Version`（构建注入）；关于页只读该值 | 明确移出（被 NSGo 应用元信息替代） |

## 7. 明确移出清单（不进入实现验收）

| 项目 | 理由/替代 | 依据 |
|---|---|---|
| `frontend/` 全部 Vue/TS/CSS/vitest 工程与 `pnpm` 命令 | 已重写为 NSGo 原生 Go UI，并于 2026-12-24 删除旧工程 | [nsgo-native-ui](../decisions/2026-12-23-nsgo-native-ui.md) |
| `frontend/bindings/` 生成物、`shared/lib/bindings.ts`、各域 `api.ts`/`types.ts` TS 副本 | Go UI 直接调用 Go 域类型，不再经 Wails/TS 绑定 | 决策与 [architecture](../architecture.md) |
| Wails 壳层：`main.go` Wails 启动、`dialog.go` Wails DialogPort、Wails service 反射注册、`Taskfile*.yml`、`build/` 打包 | NSGo 窗口/应用生命周期/原生选择器替代 | 决策 §构建与迁移 |
| `appinfo.go` 及版本常量测试 | `core.App().Version` 替代 | 决策 |
| `shared/lib/agent-labels.ts` 及其生成测试的 TS 侧 | 名称唯一来源 `internal/agents`，Go 测试守 | AGENTS.md 设计原则 |
| 18 个 dialog 外壳的 Teleport/DOM z-index/焦点实现与 27 个 CSS | 由 NSGo 对话框栈/主题/布局替代；交互语义保留于 UI/BDD | [shared-ui](../features/shared-ui.md) |
| KeepAlive 机制、Vue composables/ref/Teleport | 由 NSGo 页面 scope 与 Go 控制器替代；会话页列表↔详情保持列表挂载与滚动，离开模式销毁重进重载 | SESS-15/SHELL-03 |
| 会话删除入口与相关 UI/旧命令（`RemoveSession` 等如存在） | 已由决策移除；新 UI 不提供；矩阵 SESS-17 守门 | [移除会话删除决策](../decisions/2026-11-11-remove-session-deletion.md) |
| `enabled` MCP 启停字段/开关 | 明确废弃，不展示不写回；由矩阵同步决定盘上存在 | MCP-17 |
| 分发打包（DMG/setup/deb/Arch/AppImage/rpm）与 machine 级安装、Windows 支持矩阵中的 machine 安装 | 仅本地构建与 per-user 安装，macOS 最低 13.0；不生成安装器 | [nsgo-native-ui](../decisions/2026-12-23-nsgo-native-ui.md)、`build.installers: false` |
| i18n 目录/本地化资源 | 用户明确当前无 i18n 需求：不建 `locales/`，文案用 Go 常量/字面量（NSGo 本地化约定的显式偏差记录） | 决策与 [runbook](../runbooks/nsgo-development.md) |
| 旧前端已过时交互：只看对话开关、消息级模型标注、单条过程包组、旧限宽/像素布局 | 功能残留已在 sessions 规格中注明为漂移，不复活 | [sessions §7](../features/sessions.md) |
| Windows/macOS 打包脚本、旧 Wails 兼容层与 Wayland 兼容待办 | 平台栈已切换；旧待办失效 | 决策、`docs/archive` 口径 |

## 8. 已知缺口、已解决项与能力边界

> 说明：下列旧口径已在 2026-12-24 评审中逐项核对；已关闭项保留测试证据，仍未关闭项明确标注为后续决策/能力边界，不再隐含在「全部已覆盖」声明里。

1. ~~**MCP timeout 整数口径**（MCP-02/05）~~ 已解决：UI 只接受非负整数毫秒（拒绝小数/科学计数/负数，错误 `timeout 需要是大于等于 0 的数字。`），`TestMcpFormValidationParsingAndPayload` 覆盖。
2. ~~**OpenCode 新建文件 `$schema`**（MCP-16）~~ 已解决：OpenCode JSON 默认根注入 `$schema: https://opencode.ai/config.json`，`TestOpencodeMcpEntryWritesTransportAndTimeoutWithoutEnabled` / `TestWriterConstraintDeclarations` 相关 writer 测试覆盖。
3. ~~**MCP 预演 warnings 展示**（MCP-12）~~ 已解决：预演/执行 warnings 合并去重后经应用内警告通知 `mcp-sync-warning` 展示（2026-12-27 反馈清理），`TestMCP10MCPMatrixSyncPreviewConfirmExecuteAndPureRefresh` 覆盖。
4. ~~**MCP 全选三态/空勾选确认**（MCP-11/14）~~ 已解决：行/列/全选使用 checked/indeterminate，空勾选保持收敛语义，`TestMcpMatrixRules`、`TestMCP10MCPMatrixSyncPreviewConfirmExecuteAndPureRefresh` 覆盖。
5. ~~**删除来源 duplicate 统一**（SKILLS-09）~~ 已解决（2026-12-24）：来源编辑弹窗删除与问题卡统一计算 duplicate，`TestSKILLS09SourceEditDuplicateDeleteAndRefClear` 覆盖。
6. ~~**清空 git ref 不生效**（SKILLS-09）~~ 已解决（2026-12-24）：清空即清空分支覆盖（显式空串回写，域入口落盘为 null，后续走默认分支），`TestUpdateSkillSourceRefClearAndLocalRefIgnore` / `TestSKILLS09SourceEditDuplicateDeleteAndRefClear` 覆盖。
7. ~~**来源管理跳过行与全部移除计数**（SKILLS-16/17）~~ 已解决（2026-12-24）：全部移除计数与执行排除 skipped 行，`TestSKILLS16RemoveAllExcludesSkippedRows` 覆盖。
8. ~~**SKILLS-15 确认取消按钮**~~ 已解决：共享确认弹窗提供取消并保留外部技能双确认语义，`TestSKILLS11SkillPathManageApplyConflictAndRemoval` 覆盖。
9. ~~**usage 页 meta 文案**与旧文档不一致（USAGE-01）~~ 已解决：以 [features/usage.md](../features/usage.md) 为唯一当前口径，旧文档仅历史背景，UI 测试 `TestUSAGE01RefreshErrorAndRetry` 等覆盖。
10. **MCP enabled 旧配置**、**问题条目重复名**、**工具配置抽屉外部条目**等旧行为已在规格中记录；实现以规格为准、旧代码仅作参考，后续发现漂移应即时更新文档与测试。
11. **NSGo v0.8.0 文件选择器不支持 FileName 预填**（workspace DialogPort，能力边界而非功能遗漏）：`DialogOptions.FileName` 保留作端口契约，生产适配器忽略（`core.PickFilesOptions` 无该字段）；目录/扩展名过滤与取消语义保留，scope 销毁经 ctx 取消等待，`TestNSGODialogPortBridgesFolderAndFilePickers` / `TestNSGODialogPortReturnsCancelledWhenScopeContextDone` 覆盖。

## 9. 文档链接与验收出口

- 功能规格 9 篇：`docs/features/{README,app-shell,shared-ui,sessions,usage,workspace,workspace-skills,workspace-mcp,providers}.md`。
- BDD 8 篇：`docs/context/bdd-{app-shell,shared-ui,sessions,usage,workspace,workspace-skills,workspace-mcp,providers}.md`（共 121 个场景 ID：SHELL 9 + UI 12 + SESS 18 + USAGE 10 + WS 9 + SKILLS 20 + MCP 21 + PROV 22）。
- 决策：[2026-12-23-nsgo-native-ui.md](../decisions/2026-12-23-nsgo-native-ui.md)、[2026-12-24-skills-mcp-toplevel-information-architecture.md](../decisions/2026-12-24-skills-mcp-toplevel-information-architecture.md)、[2026-12-27-feedback-principles.md](../decisions/2026-12-27-feedback-principles.md)；架构：[architecture.md](../architecture.md)；runbook：[nsgo-development.md](../runbooks/nsgo-development.md)；设计语言：[ui-design-language.md](ui-design-language.md)。
- 当前实现阶段出口（2026-12-24 复核后）：
  - 已实现并通过测试：`internal/ui/{shared,app,sessions,usage,workspace,providers}`；`internal/{session,workspace,providers}` 业务域保留并全量通过；§1 的 121 个场景均映射到仓库内真实存在的 Go 测试函数（见各行测试列），不再引用未落地的建议测试名。
  - 删除门禁记录：旧 Wails/Vue `frontend/` 与旧打包 `build/` 于 2026-12-24 实际删除，删除当时 §8 尚有未固定口径且矩阵测试名存在漂移；本文件不追溯宣称删除前门禁已完整满足，已将流程偏差与后续修复/测试证据如实记录在本节与 §8。§2–§6 旧文件/测试清单状态为 `已删除（旧前端清理）`。
  - 已执行并通过：`gofmt -w`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**735 passed / 0 failed / 5 skipped**）及此前记录的 `go tool nsgo build -target macos_arm64 -installers=false`、`task build`、隔离 HOME 下 `task install`（旧前端删除与当前代码无打包分发变更）。
- 控制器统一收口（2026-12-23）：`internal/ui/shared` 提供 `LatestWins`（单发 latest-wins 状态机：loading/error、过期丢弃、isCurrent 额外丢弃、invalidate）、`PagedMachine`（分页列表状态机，自 sessions 迁入）、`LoadElapsed`（统一加载耗时，sessions/usage 已改用）、`Debouncer`（防抖，sessions 已改用）与 `Guard`/error/format；对应测试 `TestLatestWinsControllerRules`、`TestPagedListControllerRules`、`TestLoadElapsedControllerRules`、`TestDebouncerResetsAndCancels`、`TestFormatTokenCount`、`TestFormatTimestampUnknownAndLocal`、`TestErrorMessageFallback`。usage 加载路径已改用 `LatestWins`。
  - 主题与布局收敛（2026-12-23 两波子代理重构，已验收）：
    1. 主题：删除 `internal/ui/shared/theme.go` 自定义 palette/自定义 token 表及主题测试，删除全部 `SetTheme`；颜色只用 NSGo 语义角色（`ui.ColorsOf`/`ui.TintsOf`/`ui.CardStyle`/`ui.FocusRing`），唯一颜色字面量例外是用量图表的来源固定数据色（`internal/ui/usage/model.go`，8 色）。
    2. 共享基础：`shared/layout.go` 提供 `PageHeader/PageBody/Toolbar/ToolbarRow/Card/SectionCard/Divider/Spacer/Muted/Body/SectionTitle/EmptyState`；`shared/dialog.go` 提供 `Dialog/ConfirmDialog/DialogBody/DialogCloseButton` 与窄/中/宽三档窗口内夹取宽度、busy 禁关；`shared.Field` 统一输入与字段错误。`app` 模式栏改用 `ui.Sidebar`/`ui.SidebarButton`，关于页改用共享卡片/页头。
    3. 四域逐页重构：sessions（37 tests）、usage（24 tests）、workspace（27 tests）、providers（67 tests）全部迁到共享布局/弹窗/字段与 `ui.Type*` 语义排版；移除本地 `appDialog/appConfirm/appField/dialogScrollBody/modalCloseTrailing/infoTip` 等重复 helper；弹窗统一唯一滚动区与 `DialogWidthNarrow/Medium/Wide` 宽度；修复列表/详情长文本撑破卡片、代码块无限增高、工具栏基线错位、工具抽屉固定列挤压、MCP 同步矩阵横向溢出、source-associated 行失败文本横向溢出、列表滚动恢复偏移等布局问题，并新增布局回归测试（`TestUSAGE11LayoutFitsMainPane`、`ui_layout_test.go` 等）。
    4. 第三轮（better-ui 指导，2026-12-23）继续用 NSGo 组件与 shared 布局原语（新增 `shared.Row/RowGap/Wrap/Stack/StackGap/Grid`）替代自绘：`core.Style` 字面量从 695 → 415 → **150**（生产代码；`shared=32, app=12, sessions=36, usage=15, workspace=31, providers=24`），仅剩必要布局/定位/几何约束与语义 token 合并；feature 生产代码中已无 `FontSize`/`LineHeight`/`FontFamily` 数值字号硬编码与颜色 hex（唯一颜色字面量仍是用量图表 8 个来源数据色）。`better-ui` 落地：卡片/弹窗统一 `shared.Card`/`ui.CardStyle`/`shared.Dialog` 去掉冗余嵌套边框阴影，内联 data-URI 图片统一浅/深 10% 黑白 1px 描边，时间线/事件/模型行/工具抽屉去掉嵌套滚动与挤压，图例/指标/网格改为响应式 `shared.Grid`，Session 列表测试补充弹窗滚动区断言；全量测试 **700 passed / 0 failed / 5 skipped**。
    5. 第四轮（2026-12-23 自定义组件层恢复）：对照旧 `AppCard` 三段式恢复共享卡片/分区组件层——`shared/layout.go` 新增 `CardSurfaceStyle`、`SectionCard`（header/body/footer 三段色带：浅色 `Inset`、深色 `Raised`，`Line`/语义 `Border` + 轻微提层阴影，同心圆角外层 12 / 色带 11 / 内层 Inset 8）、`Panel`（列头色带 + 可填充独立滚动 body + footer）、`Section`（页内分组标题/InfoTip/右侧动作）、`Inset/InsetBox`（卡内下沉信息井）；`PageBody` 区块间距 16→24、`Card`/`SectionCard`/`Panel` 卡内间距 12。各页落地：workspace 两列改 `Panel`、条目/问题卡内标题与元信息用 divider 分组；providers 卡片改 `SectionCard`（标题头带、元信息/已应用 body、动作底带）与 `Section` 页区（搜索在右）；usage 工具栏/指标/图表卡改 `Card`/`SectionCard`；sessions 概览/时间线改 `SectionCard`（概览元信息用 `Inset`，时间线控制条在头带）并列表卡接入共享卡面阴影；关于页/工具抽屉/技能管理区/批量导入结果改 `SectionCard` 色带结构。浅/深主题仍只用 NSGo 语义 token，无 hex/自定义 palette；新增 `TestCardPanelAndInsetHaveDistinctBandedHierarchy`。
    6. 第五轮（2026-12-23 自定义模态外壳）：`shared.Dialog` 从 `ui.Dialog` 薄封装升级为直接基于 NSGo `base.Dialog` 的自定义三段式 modal：外框 `Surface` + `ui.RadiusDialog` 16（色带 15 同心圆角）+ 语义边框 + NSGo dialog 阴影；header 色带（eyebrow/标题/关闭或自定义 trailing）、唯一 `DialogBody` 滚动区（说明与内容同区、统一内边距）、footer 色带（动作右对齐），header/footer 用 `headerBand`/`footerBand` 复用卡片语义色带与 hairline；宽度窄/中/宽夹取、body 最大高度、busy 禁关、Esc/遮罩、焦点/叠放与可访问 label/description 仍走 NSGo 模态层。新增 `TestDialogHasCustomBandedHeaderBodyFooter`；UI 子集 **177 passed / 0 failed**（含 shared 15）；全量 **702 passed / 0 failed / 5 skipped**，`go tool nsgo check -target macos,windows,linux` 与 `go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第六轮（2026-12-23 关闭剩余验收缺口）：
    - SHELL-01：`main.go` 改为 `nsgo.Run(app.OpenMainWindow)`，`internal/ui/app/window.go` 显式打开标题 `Reins`、1200×800、最小 1200×800 的主窗口；`TestSHELL01StartInWorkspaceMode` 用 `nsgotest.StartApp` 校验窗口配置与默认配置与分发页。
    - UI-01/03：`shared.Dialog` 补齐初始焦点（`SurfaceTestID` 可聚焦内容壳，尊重内部 AutoFocus）、关闭后焦点恢复触发控件、`BackdropTestID`；新增 `TestUI01DialogFocusTrapAndRestore`、`TestUI03DialogBackdropAndBusyDismiss`（Tab/Shift+Tab 不逃逸、遮罩点击区分弹窗内空白、busy 禁 Esc/遮罩/关闭）。
    - UI-05/06/11：新增自定义 `shared.Tooltip`（核心 hint hooks + 自绘可移入气泡，支持 500ms 悬停/立即聚焦显示、120ms 延迟收起、指针移入保持阅读、宽度限幅换行、贴边翻转/窗口内夹取、点击别处/Esc 关闭、弹窗内 Esc 先关气泡）并替换各域全部 `ui.Tooltip`；新增 `TestUI05TooltipHoverFocusAndEscPriority`、`TestUI06InfoTipDoesNotTriggerCard`、`TestUI11PopoversInScrollableContainers`（滚动容器内 Select/Popover/Tooltip 翻转、限高/窗口内夹取与可交互）。
    - UI 逻辑：将分页机器、加载耗时、防抖迁入 `internal/ui/shared`（`PagedMachine`/`LoadElapsed`/`Debouncer`），新增 `LatestWins` 单发取数控制器并让 usage 加载接入；新增/迁移 `TestPagedListControllerRules`、`TestLoadElapsedControllerRules`、`TestDebouncerResetsAndCancels`、`TestLatestWinsControllerRules`。
    - WS-08：新增 `TestWS08WorkspaceLeaveDiscardsInFlight`，验证在途首载离开后迟到失败不写回、重进重新加载、默认 skills 且无旧错误/旧状态。
    - 全量验收：**711 passed / 0 failed / 5 skipped**（UI 子集 186 passed），`go tool nsgo check -target macos,windows,linux` 与 `go tool nsgo build -target macos_arm64 -installers=false` 通过；§1 的 113 个场景与逻辑行全部 `已覆盖`。
  - 第七轮（2026-12-23 better-ui 视觉打磨与真机截图自检）：
    - 用 `nsgo dev -automation` / `nsgo mcp` 在隔离 HOME（注入示例配置与会话数据）下实际截图核查浅/深两套主题的 workspace、providers、sessions 列表/详情、usage、about 及主要弹窗；据此完成设计收敛。
    - 布局/表面：workspace 两列 `Panel` 内条目由嵌套卡片改为扁平列表行（行间 hairline、条目的主体 hover/focus、无独立卡面/阴影，左缘对齐列头）；`SectionCardProps.Flat` / `shared.FlatCard` 用于弹窗内卡片去除提层阴影；技能发现预览改 `Inset`；自定义 `Tooltip` 浮层阴影改用 NSGo `Menu()` 提层配方；`shared.EmptyStateFill` 让 sessions 列表整页空态垂直/水平居中。
    - 表单/内容：新增 `shared.FormGroup`，MCP 服务弹窗按「基本信息/连接配置/高级」分组并改为短字段双列（名称/主页、Args/Env），路径弹窗、技能导入、来源编辑等表单统一分组；MCP 用户可见文案统一为 `MCP`/`MCP 服务`；workspace/工具抽屉/来源编辑/应用目标/会话详情里的长路径统一等宽单行尾省略 + Tooltip 完整值；usage 图表焦点环改为仅 `FocusVisible` 时显示。
    - 回归测试：新增 `TestFlatCardAndFormGroupHierarchy`、`TestEmptyStateFillCentersInRemainingArea`、`TestWorkspaceFlatPanelRowsGroupedFormsAndLongPaths`、`TestSESSEmptyStateCentersInContentArea` 并更新会话详情长路径断言；全量验收 **715 passed / 0 failed / 5 skipped**，`go tool nsgo check -target macos,windows,linux` 与 `go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第八轮（2026-12-24 行头操作与长内容边界复查）：
    - workspace 两列条目的操作按钮放入条目行头（与标题同行），详情区横跨整行宽度；来源标题最多 2 行尾省略 + Tooltip，模式徽标超长截断 + Tooltip，别名说明最多 2 行 + Tooltip。
    - 工具配置抽屉去掉独立「操作」列：条目改为行头（提供商名/状态徽标/操作按钮组）+ 元信息（注册键/Base URL/notes/协议/模型），长内容单行/多行截断并带完整 Tooltip（同步更新 `features/providers.md` 与 `bdd-providers.md`）。
    - 长内容边界：provider 卡片标题改为最多 2 行尾省略 + Tooltip 的可聚焦标题，ID 单行省略 + Tooltip、Base URL 最多 3 行省略 + Tooltip；MCP 服务卡片标题/摘要最多 2 行 + Tooltip，MCP 路径标题单行 + Tooltip；弹窗标题最多 2 行 + Tooltip；MCP 同步矩阵行列头名称限制在单元格内单行省略 + Tooltip，确认弹窗条目换行截断；`LoadErrorBox` 错误文本可收缩换行，批量导入结果仓库名截断 + Tooltip，技能预览/管理条目长名称与描述截断/换行 + Tooltip。
    - 用隔离 HOME 注入超长来源标题/模式、长 MCP 名称与参数、长提供商名称/URL、长会话标题/模型、长工具条目与多个弹窗逐页截图复查浅/深主题，确认无溢出组件；新增 `TestMCPSyncMatrixHeadersClampLongNames`、`TestPROVLongProviderRowContentStaysInsideRow` 并扩展 workspace 行/标题/操作几何断言；全量验收 **717 passed / 0 failed / 5 skipped**，`go tool nsgo check -target macos,windows,linux` 与 `go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第九轮（2026-12-24 Skills/MCP 顶层化与条目小卡片信息架构）：
    - 应用壳去掉「配置与分发」聚合页与页内 skills/mcp tab：左侧模式栏改为 Skills（`rail-skills`，默认选中）与 MCP（`rail-mcp`）两个顶层入口 + 模型配置/历史会话/会话统计 + 底部关于；`app.mainPane` 直接挂载 `workspace.SkillsView` / `workspace.McpView`，两页各自页面 scope 独立加载工作区状态、刷新重挂面板、离开丢弃在途；移除 `ModeWorkspace`、`workspace-page`、`workspace-tabs`、`workspace-tab-*`、`workspace-refresh` 旧入口（参考实现见 [2026-12-24 决策](../decisions/2026-12-24-skills-mcp-toplevel-information-architecture.md)）。
    - Skills/MCP 页统一为「页头（标题/说明/页头刷新 `skills-refresh`/`mcp-refresh`）→ 独立动作区（工具栏色带 + 底部 hairline，`skills-panel-actions`/`mcp-panel-actions`）→ 展示区（`skills-panel-body`/`mcp-panel-body` 双列 `skills-columns`/`mcp-columns`）」。去掉包住整列的外层 `Panel` 大卡片，列标题直接放在页面背景；每个条目（`source-card-*`/`skill-path-card-*`/`mcp-card-*`/`mcp-path-card-*`）与问题条目都是独立小卡片（CardSurface + Border + RadiusCard + 紧凑内边距，卡片间距分隔）。Skills 条目行头放标题/状态/业务动作（管理关联/管理技能/查看技能），详情区在分隔线下方横跨整行；MCP 卡片的行头与详情区都可点击编辑；问题卡片与条目卡同列排前；长路径/标题/摘要截断与 Tooltip 契约保留。
    - 测试：移除/改写 tabs 断言，新增 `TestWS02WorkspaceToplevelPagesIsolated`、`TestWS04WorkspaceRefreshResetsPage`、`TestWorkspaceItemCardsActionAndDisplayAreas`，重命名 `TestSHELL01StartInSkillsMode`、`TestWS01WorkspaceSkillsAndMcpToplevelBootstrap`、`TestWS05ActionLockAndBackgroundReload`、`TestWorkspaceToplevelPagesFitWindowWithIndependentScrolls`、`TestWorkspaceItemCardsGroupedFormsAndLongPaths`、`TestRailModesSwitchAndAboutSelected` 扩展；`TestWS08WorkspaceLeaveDiscardsInFlight` 覆盖 Skills/MCP 顶层页切换与在途丢弃。
    - 文档同步：`docs/architecture.md`、`docs/features/{app-shell,shared-ui,workspace,workspace-skills,workspace-mcp,README}.md`、`docs/context/{bdd-app-shell,bdd-workspace,bdd-workspace-skills,bdd-workspace-mcp,ui-design-language,nsgo-parity-matrix}.md`、`README.md`、runbook 与决策记录（新增 `docs/decisions/2026-12-24-skills-mcp-toplevel-information-architecture.md`；本文件 §1.5–1.7 与 SHELL-01/02 条目同步）。
    - 真实截图自检：隔离 HOME（长来源标题/长 MCP 名称与 URL/多路径夹具）在浅/深两套主题截图 Skills/MCP 顶层页与技能导入弹窗，确认无外层大卡片、条目小卡片/动作区/展示区/双列滚动/弹窗无溢出。全量验收 **720 passed / 0 failed / 5 skipped**，`gofmt -w .`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第十轮（2026-12-24 Skills/MCP 去掉双顶栏）：
    - 将 Skills/MCP 的搜索、新增、导出/同步与刷新动作从页头下方的独立工具栏色带移入 `shared.PageHeader` 右侧动作区（`skills-panel-actions` / `mcp-panel-actions`），删除 `actionBar` 色带/hairline，页面只保留一条页头底线与一个顶栏；页头左侧保持标题/说明，展示区从页头下方直接开始。
    - 页面由单次动态重建（`vm.resetKey` 驱动）同时重挂页头动作区与面板内容，刷新仍重置搜索/弹窗/同步勾选并重载工作区状态；`ui_helpers.actionBar` 移除，动作区 wrapper 设为不收缩以在 1200×800 固定宽度内保持单行。
    - 布局测试 `TestWorkspaceToplevelPagesFitWindowWithIndependentScrolls` 新增 `assertPageHeaderHoldsActions`：断言 `skills-panel-actions`/`mcp-panel-actions` 与 `skills-refresh`/`mcp-refresh` 都位于 `page-header` 内、展示区紧接页头下方，不存在第二道动作栏。
    - 文档同步：`docs/features/{workspace,workspace-skills,workspace-mcp}.md`、`docs/context/{bdd-workspace,bdd-workspace-skills,bdd-workspace-mcp,ui-design-language,nsgo-parity-matrix}.md`、`docs/decisions/2026-12-24-skills-mcp-toplevel-information-architecture.md`；隔离 HOME 在浅/深主题复查 Skills/MCP 单页头布局无溢出。
    - 验收：`gofmt -w .`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**720 passed / 0 failed / 5 skipped**）、`go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第十一轮（2026-12-24 技能路径纯数字计数、会话过程行块面/返回栏、展开区左对齐统一）：
    - 技能路径卡片：已装数与外部/非受管数恢复为**纯数字**（Success 绿/Danger 红、等宽 14/Semibold、tabular；external=0 隐藏），不再显示字面标签；Tooltip 与可访问名称保留完整语义（`已装 N 个技能` / `外部/非受管 N 个技能`）。
    - 会话详情：返回栏去掉文本中的 `←`（单箭头图标 +「返回会话列表」，可访问名不变）；工具行/思考折叠行/过程组摘要行/图片引用行/子代理入口统一 `Inset` 块面并铺满时间线内容宽，过程组头 `Line` 描边、错误行 `Danger` tint+描边、子代理入口 `Accent` tint+描边、展开行头 `Accent` 描边；过程组展开区左侧 2pt `Line` 竖线 + 10pt 外边距/10pt 左内边距缩进子行并保留子行底色；思考 Markdown 展开正文左右 10pt 内边距。
    - 展开区对齐统一：providers 模型目录展开编辑器与 diff 展开表格左缩进 `listRowTitleIndent=34`（对齐 `ui.ListRow` 行 8 + leading 18 + gap 8 的标题文字左缘，右 8）；workspace 技能管理来源区块 body 与来源关联行展开 body 在卡片/色带 16pt 内边距后补 `disclosureBodyIndent=26`（头按钮 4 + chevron 14 + 间距 8）与标题文字同轴，未匹配子区展开项再缩进 18pt 对齐标签文字。
    - 测试：`TestSKILLS11SkillPathManageApplyConflictAndRemoval` 断言纯数字/无障碍标签与来源区块展开对齐；`TestSKILLS16SourceAssociatedPreviewUpdateAndRemoval` 断言行展开对齐；`TestPROV05ModelDirectoryCollapsedSummaryTristateAndSave` 断言编辑器输入左缘等于标题文字左缘；`TestPROV17DiffPreviewPairingScrollAndSecrets` 断言 diff 表格左缘等于文件名标题左缘；`TestSESS07SESS08DetailLoadPlaceholderErrorRetryAndFields` 断言返回栏单箭头无 `←` 文本；新增 `TestSESSProcessRowsSurfacesAndNesting` 断言行底色/描边/铺满宽度、过程组展开竖线与子行缩进、子行底色。
    - 文档同步：`docs/features/{workspace-skills,sessions,providers}.md`、`docs/context/{bdd-workspace-skills,bdd-sessions,bdd-providers,ui-design-language,nsgo-parity-matrix}.md`；隔离 HOME 浅色主题截图复查技能路径计数、技能管理展开、会话返回/过程展开、提供商模型展开。
    - 验收：`gofmt -w .`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**721 passed / 0 failed / 5 skipped**）、`go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第十二轮（2026-12-24 共享弹窗忙态/内容变化不重挂修复）：
    - 定位「管理技能」展开来源区块时弹窗闪一下的根因：`shared.Dialog` 把 `base.Dialog` 包在 `core.Dynamic` 中并在渲染函数里读取 `busy()`；`core.Dynamic` 在任一追踪信号变化时清空并重挂子树，而 `skillPathManageDialog.busy()` 读取 `sections` 与 loading 信号，因此展开/加载/勾选的每次状态写入都会卸载并重挂模态节点，重播 180ms 入场动画（`dialogStarting`/`dialogPop`）。
    - 共享层修复：`shared.Dialog` 打开期间只挂载一次 `base.Dialog`，不再用 `core.Dynamic` 响应 busy 或窗口；当传入 `Busy` 时把 `NoCloseOnEscape`/`NoCloseOnBackdropPress`/`NoCloseOnSwipe` 固定交给 `OnCancel` 实时判定（非 busy 才转发 `OnOpenChange(false)`），`OnOpenChange` 防御式 live 检查 busy，关闭按钮保持动态 disabled 与 live 守卫；窗口宽度/高度夹取改在 `PopupStyleFunc` 中读取窗口并按样式更新，不重挂节点。
    - 测试：新增 `TestUI03DialogStableMountAcrossBusyAndWindowChanges`（断言 busy 开关、内容更新、窗口 Resize 后弹窗节点 ID 不变且宽度重新夹取）；`TestSKILLS12SourceSectionLoadErrorAndRetry` 断言展开来源与加载技能期间 `skill-manage-dialog` 节点 ID 不变；现有 busy 禁 Esc/遮罩/关闭按钮与焦点/叠放测试继续通过。
    - 文档同步：`docs/features/shared-ui.md`、`docs/context/bdd-shared-ui.md`、`docs/context/nsgo-parity-matrix.md`；验收：`gofmt -w .`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**722 passed / 0 failed / 5 skipped**）、`go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第十三轮（2026-12-24 技能管理弹窗长描述布局修复）：
    - 问题：`renderSkillRow` 把描述作为与 checkbox/badge 同一水平行（`shared.Row`）里的弹性兄弟（`fillStack`）；长描述的巨大固有宽度参与 flex 收缩，把勾选框压到只剩 ~14pt 指示器宽度，名称文本溢出并与状态徽标重叠，描述与整行关系错乱，导致管理技能弹窗视觉乱掉。
    - 修复：技能行改为纵向两段：第一行 `shared.Row(checkbox, badge)`（名称 Tooltip 包装获得 `FlexGrow:1/FlexShrink:1/MinWidth:0`，checkbox 占满剩余宽度、名称单行尾省略 + Tooltip，徽标不压缩）；描述另起一整行，宽度 100% 限宽、`MaxLines:2` 尾省略 + 完整 Tooltip，不再与勾选行争宽。
    - 测试：新增 `TestSkillManageLongDescriptionKeepsRowInsideDialog` 断言超长描述下技能行不超出弹窗、名称不溢出勾选框、checkbox 不被挤压、描述 2 行截断并位于勾选行下方且宽度受约束；现有 workspace 33 项通过。
    - 文档同步：`docs/features/workspace-skills.md`、`docs/context/bdd-workspace-skills.md`、`docs/context/ui-design-language.md`、`docs/context/nsgo-parity-matrix.md`；验收：`gofmt -w .`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**723 passed / 0 failed / 5 skipped**）、`go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第十四轮（2026-12-24 MCP 路径配置格式区域样式区分）：
    - 创建态：配置格式选项从实心蓝 ToggleButton 改为带边框 Inset 面板（`mcp-path-format-panel`）内的自定义单选样式按钮（`RoleButton` + `Pressed`）：未选中 Surface 底 + Line 边框 + 空心点；选中 Accent tint 底 + Accent 边框/文字 + 实心点；面板内 Divider 下显示当前格式说明（正文文本）与示例（label + 独立代码井）。
    - 编辑态：`MCP 配置格式` 区域包进 `mcp-path-format-info` Inset 面板（标题 + 正文说明），每个示例放进独立代码井（Surface 底 + Line 边框 + 圆角 + 等宽可复制代码正文），与普通字段和裸文本明确分层；无描述仍不渲染。
    - 测试：`TestMCP05MCPPathCreateFormatsComposerAndDelete` 扩展断言：创建态格式面板存在/边框、选中项 `Pressed=true` 且与未选中项背景不同、代码井背景区别于面板且不溢出、未选初始状态；编辑态 format info 面板与示例代码井存在、背景区分且不溢出。
    - 文档同步：`docs/features/workspace-mcp.md`、`docs/context/bdd-workspace-mcp.md`、`docs/context/ui-design-language.md`、`docs/context/nsgo-parity-matrix.md`；隔离 HOME 实际截图复查创建空/已选与编辑态格式区域；验收：`gofmt -w .`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**723 passed / 0 failed / 5 skipped**）、`go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第十五轮（2026-12-24 UI 设计语言重写：DESIGN.md + better-ui 取舍）：
    - 分析 `DESIGN.md`（Hugging Face 第三方设计分析）并重写 `docs/context/ui-design-language.md`：吸收「工具先于品牌」、中性表面/冷灰层级、开发者密度、机器值等宽、扁平卡片+hairline+轻微提层、紧凑 chips/表单边框等原则；丢弃营销站专属的 Source Sans Pro/展示级字号/价格 900 字重、主按钮黑+链接蓝等硬编码色、PRO 粉绿黄渐变/halo、hero-night 深色 hero 与企业渐变面板、1280 营销容器/64-80px 大留白、25px hero 圆角与全圆动作胶囊、蓝/琥珀/紫装饰 wash、定价 blueprint 网格、移动/触控营销断点等。
    - better-ui 规则精确落地口径：同心圆角公式、光学对齐、透明 1px border + 透明黑白 alpha 分层阴影环（结构用 hairline，弹窗内 FlatCard 无阴影）、内容图片纯黑白 10% 描边、hover 仅 hover-capable 指针、图标 Lucide currentColor + 轮廓/填充状态对 + 描边随字重 1.5/2/2.5px + 行内 1–1.25em + RTL 仅方向性镜像、浮层 overscroll contain、2px 焦点环、按压 0.96 仅非 ReduceMotion；验证缺口要标 Not verified。
    - 设计规范补充组件/页面配方：NSGo 语义色/Type* 排版表、4pt 间距与 28/32/36 控件、半径 6/8/12/16 与留白规则、单 PageHeader、Skills/MCP 小卡片、Providers 折叠对齐、Sessions 时间线表面/过程竖线、Usage 8 源色例外、Dialog 稳定挂载/busy、Tooltip/Esc、表格矩阵、展开缩进、空态/错误；附落地审计清单。
    - 本轮仅文档重写与取舍分析，不改 UI 代码/行为；既有测试与构建保持 **723 passed / 0 failed / 5 skipped**。
  - 第十六轮（2026-12-24 按新设计语言落地 UI 基础层与控件）：
    - 共享卡片表面：`shared.CardSurfaceStyle` 改为透明 1px border + better-ui 分层透明黑白 alpha 阴影环（浅色 `0 0 0 1 rgba(0,0,0,.06)` + `0 1 2 -1 .06` + `0 2 4 0 .04`；深色单层 `White(0.08)` ring），保结构可读与 forced-colors 边；`FlatCard` 仍保留边框无阴影；Session 列表卡复用共享卡面。
    - 模式栏：由 NSGo Sidebar 默认选中底改为自定义 `railButton`（`id:rail-*` 保持）：未选中透明底/轻 hover；选中 Accent tint 底 + Accent 1px 边框 + Accent 图标/文字 + `Selected` 语义；底部关于同款；保留 Tab/Enter/Space 与可访问名称。
    - 选项控件：新增共享 `workspace.choiceChip` / `choiceGroup`（`RoleButton` + `Pressed`）：选中 Accent tint 底 + Accent 边框/文字 + 实心圆点，未选中 Surface 底 + Line 边框 + 空心圆点 + hover/active/focus/disabled 状态；统一用于 MCP 路径配置格式、MCP 服务传输方式（stdio/http/sse）与技能导入来源形态（Git/本地/批量），替换后两者残留的 `ui.ToggleButton` 实心蓝选中态；移除旧 MCP 格式局部 helper。
    - 测试：`TestRailModesSwitchAndAboutSelected` 断言选中 rail 背景区别于未选中；`TestMCP03MCPCreateRenameAndDeleteFlows` 断言 transport 初始选中/Pressed 与背景区分/切换；`TestSKILLS07ImportDialogModesAndDebounce` 断言导入形态初始选中与背景区分；既有 workspace/app/shared 全量通过。
    - 文档同步与修正：`docs/context/ui-design-language.md` 修正圆角档为 NSGo 实际 token（标记 4 / 控件与 Inset 8 / 卡片 12 / 弹窗 16，全出血带 -1px），补充 choice chip 紧凑形态；`docs/features/{shared-ui,workspace-skills,workspace-mcp}.md`、`docs/context/{bdd-workspace-skills,bdd-workspace-mcp}.md` 同步卡面阴影环、模式栏选中样式与 choice chips；隔离 HOME 截图复查 Skills/模型配置/MCP 弹窗。
    - 验收：`gofmt -w .`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**723 passed / 0 failed / 5 skipped**）、`go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第十七轮（2026-12-24 会话概览去掉卡片套卡片）：
    - 详情概览卡原先在 `SectionCard` body 里再包一层 `InsetBox`，视觉上外卡+内卡重复且显脏；移除内层 `Inset`，header 色带保持标题/ID，body 直接排字段网格、工作目录、模型、Token 消耗、`Divider`、转录文件路径（仍用 `SectionCard` 单一卡面与 16pt padding/12pt gap + hairline 分组）。
    - 文档补充「禁止卡片套卡片」规则（`ui-design-language.md`；整卡 body 不再包第二层带圆角填底表面，`Inset` 只包局部井），同步 `docs/features/sessions.md`、`docs/context/bdd-sessions.md`、矩阵 SESS-08；新增 `TestSESSOverviewHasNoNestedCardSurface` 递归断言概览卡内无第二层带圆角与背景的表面。
    - 验收：`gofmt -w .`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**724 passed / 0 failed / 5 skipped**）、`go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第十八轮（2026-12-24 清理旧 Wails/Vue 前端与旧打包残留）：
    - 删除 `frontend/` 整树（Vue/TS/CSS/vitest/bindings/pnpm 配置）与 `build/` 旧 Wails 打包树；`Taskfile*.yml`、`appinfo.go`/`appinfo_test.go`、旧 `dialog.go`、`agent-labels.ts` 生成测试均已在此之前清理。
    - `.gitignore` 精简为 `/dist/`、`.nsgo/`、`.task/`、本地 agent 状态与编辑器/系统文件，移除 npm/pnpm/yarn/node_modules/Vite/build 遗留规则。
    - 清 `internal/{session,workspace,providers}` 中残留的 Wails service/适配器注释，改为当前进程内域入口/NSGo 原生 picker 表述；`service.go`/`service_test.go` 行为与文案不变。
    - 文档同步：`AGENTS.md`、`README.md`、`docs/architecture.md`、`docs/features/README.md`、`docs/runbooks/nsgo-development.md` 更新为已清理状态；`docs/context/nsgo-parity-matrix.md` 标记旧清单 `已删除（旧前端清理）`；历史决策/归档保留作背景参考。
    - 验收：`gofmt -w .`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**724 passed / 0 failed / 5 skipped**）、`go tool nsgo build -target macos_arm64 -installers=false` 通过；代码/配置中无 Wails/旧前端实现残留。
  - 第十九轮（2026-12-24 修复 macOS 应用图标白边）：
    - 根因：旧 Wails 的 `assets/AppIcon.icon` 承载的是已含透明留边、圆角与外阴影的预渲染 1024 位图；NSGo 走 `actool` 编译 Icon Composer `.icon` 时，系统在 macOS 26+ 将其视为图标层叠加浅色底板，Dock 中出现白边，且与原 `.icns` 直接渲染的效果不同。
    - 修复：用 iconkit 现有能力从 `assets/Icon.png` 打包 `assets/AppIcon.icns`（`iconkit icons assets/Icon.png <dir> --inset 0 --corner-radius 0 --shadow off`，避免二次圆角/阴影），`nsgo.yaml` 的 `icon.apple` 改为 `assets/AppIcon.icns`，删除 `assets/AppIcon.icon`（含重复嵌套目录）；NSGo 对 `.icns` 原样复制进 bundle，不再经过 `actool`。
    - 文档同步：`docs/runbooks/nsgo-development.md` 更新图标配置示例与上述约束，新增 `docs/decisions/2026-12-24-macos-app-icon-icns.md` 记录 `.icns`/`.icon` 取舍，`docs/architecture.md` 与 `docs/features/README.md` 同步资产与状态说明；用真实构建的 bundle 经 `NSWorkspace` 渲染核对图标恢复旧版视觉效果、无白边。
    - 验收：`gofmt -w .`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**724 passed / 0 failed / 5 skipped**）、`go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第二十轮（2026-12-24 会话列表卡片去掉整体 Tooltip）：
    - 移除 `sessionCard` 卡片级 `Tooltip`：会话 item 悬停不再弹出整卡标题提示；标题仍保留 4 行省略，模型角标与归档/压缩 chip 的语义 tooltip 保留。
    - 测试：`TestSESS06SessionCardMeta` 新增断言卡片无 tooltip 描述、悬停 1s 不出现额外标题 tooltip；文档同步 `docs/features/sessions.md`、`docs/context/bdd-sessions.md`。
    - 验收：`gofmt -w .`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**724 passed / 0 failed / 5 skipped**）、`go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第二十一轮（2026-12-24 修复评审中的业务偏差与规范问题）：
    - Providers：新建目标文件 diff 左栏不再误判为「当前文件读取失败」，文件路径 header 加吸顶样式；数字输入改为保留非法原文、字段下方瞬时错误并阻止保存（空串仍写 null）；硬编码 Claude Code 改为 `agents` 清单派生；工具配置 eyebrow/空态文案改为「应用到工具 / 无提供商」。
    - Sessions：首次进入会话页才触发来源探测；离开页面作废在途列表请求（`Enter`/`Leave` + requestKey active 门控），重进时被中断的加载由入口重载；再次点同一会话且 overview 未变化不再清空过滤/滚动/时间线或重拉；修复 Markdown 硬换行判断与嵌入子代理流程 nil State 解引用。
    - Workspace：来源关联「全部移除」计数与执行排除 skipped 行；来源编辑删除统一计算 duplicate，清空 git ref 真实清空分支（域入口落盘为 null、后续走默认分支），local 不传 ref；MCP 同步可选格 detail 绑定到复选框 Tooltip、busy 包含父级 runningAction；创建 MCP 路径 formatInfos 缺失时除 dsh 外仍要求 configPrefix。
    - 共享与壳：`shared.ResultBadge` 补齐 RoleStatus/Label/可聚焦/图标与 Tooltip 语义；DialogPort 捕获 scope context 取消等待并记录 NSGo v0.7.0 无 FileName 预填缺口；Taskfile/README/runbook 修正 Go `amd64` → NSGo `x64` target 映射，Linux 图标安装目录改为真实 128×128；清掉生成文档的 theme.go/SetTheme/旧 nsgo.Run/双动作栏矛盾并同步 providers/skills/MCP 规格与 BDD。
    - 测试：新增/扩展 `TestSESS18LazyEntryAndLeaveInvalidatesInFlightList`、`TestSKILLS09SourceEditDuplicateDeleteAndRefClear`、`TestSKILLS16RemoveAllExcludesSkippedRows`、`TestMCP05PrefixRequiredFallbackWhenFormatInfosUnavailable`、`TestResultBadgeAccessibilityAndTooltip`、`TestNSGODialogPortReturnsCancelledWhenScopeContextDone`、`TestUpdateSkillSourceRefClearAndLocalRefIgnore` 及 diff/数字输入/MCP 单元格提示断言。
    - 验收：`gofmt -w`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**731 passed / 0 failed / 5 skipped**）通过。
  - 第二十二轮（2026-12-24 覆盖矩阵证据回写、MultiSelect 与 providers 文档清理）：
    - `shared.MultiSelect` 落地（options 顺序摘要、summary 回退、Popover + Checkbox 面板、options 顺序归一、disabled 态），并让 providers 思考等级控件改用它；新增 `TestUI08SelectAndMultiSelectBehavior`（同时覆盖 Select 与 MultiSelect）、`TestUI09CheckboxIndeterminate`。
    - Codex 重启提示收口到领域 `CodexRestartHint`/`ApplyNotes`：`EmptyState` 将 `ApplyNotes` 并入 `BehaviorNotes`，providers 应用/同步弹窗只读 `appState.ApplyNotes`；UI 删除本地副本常量并补 `TestAppStatesDeclareUnwrittenModelFields` 断言。
    - `docs/features/providers.md` 清除 Vue/JS 实现细节，按 NSGo 控制器/控件/测试口径重写；同步 `applyNotes`、数字输入、diff 存在性、共享 MultiSelect 与 Providers 测试去向。
    - 覆盖矩阵 §1 的 72 个漂移测试名全部替换为实际仓库内 Go 测试函数（脚本校验 Table 内所有 `Test*` 名称均存在）；§8 逐项核对并标注已解决项与 NSGo FileName 能力边界，§9/§0 补删除时序记录与偏乐观声明更正。
    - 验收：`gofmt -w`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**733 passed / 0 failed / 5 skipped**）。
  - 第二十三轮（2026-12-24 关于页视觉优化）：
    - 关于页由上下堆叠的两张 `SectionCard` 改为 1200×800 内居中的双列布局（左宽右窄 3:2）：应用信息卡头部右侧放版本徽标、支持工具收进 `Inset`；本地缓存卡结果落点改为卡内 `ResultBadge`（不挤页脚按钮），页脚只留「强制清空缓存」；保持全部 TestID、无障碍与清缓存确认/失败/成功语义。
    - 新增 `TestAboutLayoutSideBySideAndNoOverflow` 断言两卡同行并排、左宽右窄、无窗口溢出、工具清单与成功 badge 不溢出缓存卡；文档同步 `ui-design-language.md`、`app-shell.md` 与覆盖矩阵。
    - 验收：`gofmt -w`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**734 passed / 0 failed / 5 skipped**）。
  - 第二十四轮（2026-12-24 工作区小卡片整卡 hover 与技能路径标题行计数布局）：
    - `itemCard` 由行头/详情两块各自 hover 改为整卡单一 press 目标与整卡 hover/active 高亮；标题按钮保留可聚焦按钮语义与 FocusVisible，详情区点击经外层整卡打开编辑，动作按钮仍为独立按压目标不触发编辑。
    - 技能路径卡片把外部技能数从竖排第二行移回标题行，紧挨已装技能数右侧，并将待清理徽标同置标题行。
    - 新增 `TestWorkspaceItemCardsHoverWholeCardAndPressRegions` 断言整卡 hover 与行头/详情按压/动作隔离；`TestSKILLS11SkillPathManageApplyConflictAndRemoval` 断言已装/外部/待清理同一行且外部在已装右侧；文档同步 `shared-ui.md`、`workspace-skills.md`、`workspace-mcp.md`、对应 BDD 与 `ui-design-language.md`。
    - 验收：`gofmt -w`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**735 passed / 0 failed / 5 skipped**）。
  - 第二十五轮（2026-12-24 关于页回归单列纯文字排版）：
    - 移除关于页全部 `SectionCard`/`InsetBox`/版本徽标/成功 `ResultBadge` 外壳，改为铺满可用页面宽度的单列文字排版（不限制最大宽度）：按「本地缓存」（标题 + 说明 + 成功状态文本 + 清缓存按钮，在上）与「应用信息」（标题 + 版本 caption + 功能说明 + 支持工具，在下）用字号/字重/颜色层级与 32pt 段距组织，保留全部确认弹窗/成功/失败/loading 行为。
    - `TestAboutLayoutSideBySideAndNoOverflow` 替换为 `TestAboutLayoutSingleColumnNoCards`：断言两段同一左缘纵向堆叠、段根无背景/边框/圆角、内容铺满可用页面宽度且窗口内不溢出、成功反馈保留 RoleStatus/Label 且不溢出内容列；文档同步 `app-shell.md`、`ui-design-language.md`、对应 BDD 与本矩阵。
    - 验收：`gofmt -w`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**735 passed / 0 failed / 5 skipped**）。
  - 第二十六轮（2026-12-26 Codex 模型目录反读修复，issue #3）：
    - 问题：Codex 应用把多模型写入 `reins-models.json`，但 `CodexAdapter.Inspect` 只把 `config.toml` 的默认 `model` 当 `ModelIDs`，导致工具抽屉模型列/默认模型下拉只剩默认模型，重开应用/同步弹窗只预选默认模型并可能静默裁掉其他已写模型；`ConfigPaths` 也未展示目录文件路径。
    - 修复：`Inspect` 在当前活跃 `reins-` 条目的 `model_catalog_json` 指向 Reins 自有 `$CODEX_HOME/reins-models.json` 时，按目录顺序反读 `models[].slug` 填充 `modelIds`（重复保留首个），默认模型仍取 `config.toml` 的 `model`；指针缺失或指向用户自有目录时沿用默认模型回退；指针仍指向 Reins 目录但文件缺失/空目录/结构非法时返回读取错误进入 `loadError`；`ConfigPaths` 与空态路径清单纳入 `reins-models.json`，Apply/Remove/Inspect 共用 `codexCatalogPath` / `codexOwnsCatalog` 归属口径。
    - 测试：新增 `TestCodexInspectReadsReinsCatalogModelIDs`、`TestCodexInspectDedupesCatalogModelIDs`、`TestCodexInspectIgnoresNonReinsCatalogPointer`、`TestCodexInspectReportsBrokenReinsCatalog`、`TestCodexConfigPathsIncludeCatalog`；本地 `codex-cli 0.180.0` `codex debug models` 复核目录条目可被 Codex 加载（两模型 `visibility=list`）；文档同步 `docs/features/providers.md`、`docs/context/bdd-providers.md`（PROV-21）与本矩阵。
    - 验收：`gofmt -w`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**748 passed / 0 failed / 8 skipped**）通过。
  - 第二十七轮（2026-12-27 变更预览改用 NSGo ui/diff 与移除 Key 输出脱敏）：
    - Diff 预览：域入口 `ProviderFilePreview` 改为旧/新原文 `{path, exists, oldContent, newContent}`，删除 `DiffLine`/`DiffLines`/`splitLines` 与自绘 `sideBySideRows`/cell/column/Tooltip；`diffPreview` 保留应用分组、文件折叠 `ui.ListRow` 与 sticky 路径 header，文件展开区改用 `github.com/nsgo-dev/nsgo/ui/diff` 的 `View`（`FitContent: true`），完整采用 NSGo 默认 split 双栏、行号/gutter、增删 tint、词级高亮、按后缀语法高亮（json/jsonc/toml/yaml）、默认 3 行上下文折叠与英文默认分隔条文案、竖条 indicators、各侧横向滚动；纵向滚动交给弹窗唯一滚动区（不渲染内部 `diff-scroll`）；当轮警告仍由 `previewWarnings` 渲染在变更预览上方（2026-12-27 反馈清理已移除该卡片，改为应用内警告通知）。同步新增 go.mod/go.sum 的 Chroma 传递依赖。
    - 密钥脱敏：删除 `MaskedKey`、`maskSecret`、`computeApply` 的密钥返回与预览替换、`describeBodyHead` 的 secret 参数、`payloadErr.detail` 替换；预览标题改为「变更预览」；拉取模型失败 Attempts detail 直接展示响应体摘要原文；`SecretInput` 编辑表单遮蔽保留；日志仍只记 URL/状态码。
    - 测试：重写 `TestPROV17DiffPreviewNSGoViewAndRawContent`（NSGo 默认双栏/行号/FitContent 无内部滚动/折叠分隔与展开/新文件/原文 Key/文件折叠）、`TestPreviewShowsRawContentAndDoesNotWrite`、`TestPreviewAfterApplyShowsRawOldAndNewContent`、`TestDshPreviewShowsRawCredentialsWithoutSpuriousDiff`、`TestFetchDirectFailureListsAttemptsWithRawDetail`、`TestDescribeAttemptFormats`；同步修正 codex/dsh/misc/UI 夹具与标题断言；文档新增 `docs/decisions/2026-12-26-provider-preview-nsgo-diff.md`、`docs/decisions/2026-12-26-remove-provider-key-masking.md`，同步 `AGENTS.md`、`docs/architecture.md`、`docs/features/{providers,shared-ui}.md`、`docs/context/{bdd-providers,bdd-shared-ui,nsgo-parity-matrix}.md`。
    - 验收：`gofmt -w`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**750 passed / 0 failed / 8 skipped**）通过。
  - 第二十八轮（2026-12-27 反馈原则落地：页面状态优先、应用内通知兜底、清理临时提示）：
    - 新增 `shared.Notifier`（基于 NSGo `base/toast` 自建浮层；错误/警告手动关闭、普通通知 3 秒，`Dismiss(id)`，所有通知按 NSGo 默认 alert 语义，显式注入共享 notifier；2026-12-30 起最大宽 520pt、正文最大高 220pt 滚动），根视图唯一浮层 `app-notifications`，同 ID 替换；同步 `AGENTS.md`、`DESIGN.md`、[2026-12-27 决策](../decisions/2026-12-27-feedback-principles.md)、shared-ui/各功能文档/BDD 与 UI-12 场景；恢复按钮 Busy 保留宽度标准（`shared.BusyButtonMinWidth`）与空态区分。
    - 操作结果错误/警告改走应用内通知：providers（删除/移除/单工具应用/同步与批量应用/警告/工具默认保存与 warnings；确认结果 `ProviderMutationResult.Warnings` 与预览合并去重）、workspace（技能管理应用与移除、来源关联更新/移除/warnings/后台刷新、MCP 同步预演与执行/警告/服务改名/服务删除/路径删除（只删登记）、技能导入失败/来源编辑保存/来源删除/技能路径删除）、about（清缓存错误常驻、成功 3 秒通知）与普通临时通知；确认弹窗删除 `Error` prop 与错误槽；添加/更新保存失败保留原位 `provider-form-error`。
    - 预览/后台重读派生 warnings 跟随数据状态：变空/关闭弹窗时 `Dismiss`，文本未变的后台重读不重复触发。
    - 移除临时结果位/加载条：providers 同步结果徽标与错误槽、workspace `busyPill`、MCP 同步矩阵逐格结果标记与底部结果位、来源关联行 outcome 与 warning/notice 区、技能管理来源行失败结果与 footer 错误、批量导入结果列表、会话列表顶部状态条、所有“已用时”与预览警告卡片/确认错误槽。字段/表单错误、LoadError 与禁用原因原位保留。
    - 测试：新增 `TestUI12InAppNotifierLifecycleAndAccessibility`、`TestUI12InAppNotifierStaysAboveModal`、`TestUI12InAppNotifierSameIDReplacementSuccessEscAndDismiss`、`TestRootMountsSingleNotifierOverlay`、`TestPROV10ApplyPreviewWarningsFollowPreviewState`、`TestSKILLS16SourceAssociatedWarningsFollowDataAndClose`、`TestMCP12PreviewWarningDismissedOnEmptyAndClose`；改/补各 UI 流程与断言（`TestSHELL08ClearCachesFailureStaysInDialog`、`TestUSAGE01RefreshErrorAndRetry`、`TestPROV16ToolDefaultReasoningWarningNotification`、`TestPROV11SyncModelsDialogPreviewPartialFailureNotification`、`TestConfirmDialogFlow` 及 workspace/provider 流程测试）；同步清理旧信号/ID/文案/测试名与文档残留。
    - 验收：`gofmt -w .`、`go tool nsgo check`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**757 passed / 0 failed / 8 skipped**）通过。
  - 第二十九轮（2026-12-29 Skills 来源统一入口检查的全局浅克隆拉取）：
    - 新增 [2026-12-29 决策](../decisions/2026-12-29-skills-source-global-fetch.md)，取代旧拉取取消决策；进入 Skills 顶层页按全局 12 小时时间后台浅克隆全部 git 来源（临时目录克隆、备份换位替换、失败保留旧缓存、全局标记即使部分/全部失败也刷新），MCP 顶层页不触发。
    - 来源子页页头右侧新增「全部拉取」与全局上次拉取时间；git 来源行新增只更新自身的「更新」，失败转警告态并 hover 显示原因；拉取中仅禁用 Git 来源编辑/删除/更新（本地来源不受影响），管理关联/应用/新增来源/导出 JSON 保持可用；首页「管理来源」在拉取中显示四边跑马灯边框、有错误显示警告边框；失败状态保留于 Skills 页 VM，切顶层页清空；汇总通知（成功 3 秒/失败常驻警告）。
    - 其他使用路径只读本地缓存：`GetSyncSkillOptions`、管理关联双预演/执行（无 cacheState、取消拉取、强制刷新）、来源编辑预览（`DiscoverGitSkills(refresh=false)`）；新增来源扫描（refresh=true）与批量导入各浅克隆一次；删除 `CancelSkillSourceFetch`/`SkillSourceFetchCancelState`/`SkillSourceCacheState`/`SkillSourceRefreshResult`/`SourceAssociatedUpdatePreview.CacheState` 及旧取消槽测试。
    - 测试：新增 `TestSKILLS20SkillsEntryAutoSyncDueAndHomeMarquee`、`TestSKILLS20SkillSyncSkippedWhenNotDueOrNoGitOrMcp`、`TestSKILLS20GlobalSyncLocksSourceManagementFailureAndPersistence`、`TestSKILLS20SyncFailureStateClearsAfterLeavingTopLevelTab`、`TestSKILLS20PerSourceForceUpdateIsolationAndErrorRetry`、`TestSKILLS20CommandErrorNotificationAndClear`、`TestSKILLS20AllFailedSummaryAndSuccessClearsSourceErrors`、`TestSKILLS20SummaryCountsStartSnapshotWhenSourceAddedMidSync`、`TestSKILLS20DeletedFailedSourceClearsStaleError`、`TestSKILLS20MarqueeReducedMotionStaticAndClickable`、`TestShallowCloneRefreshCreatesShallowCacheAndForceReplaces`、`TestShallowCloneUsesRequestedRef`、`TestSyncSkillSourcesDue12HoursAndFailureRefreshesGlobalTime`、`TestSyncSkillSourcesPartialFailureAndForceGlobal`、`TestRefreshGitSkillSourceOnlyUpdatesItselfAndNotGlobalTime`、`TestSkillSourcesRefreshRespects12HourInterval`、`TestSkillSourcesGlobalMarkerTimestamp`、`TestDiscoverGitSkillsRefreshFlagControlsFetchAndGlobalTime`、`TestGetSyncSkillOptionsReadsLocalCacheOnly`、`TestImportBatchGitSkillsClonesOnceIntoCache`；`TestSKILLS16SourceAssociatedNoPullAndDegraded` 替换旧取消测试。
    - 文档同步：`docs/features/workspace-skills.md`、`docs/context/bdd-workspace-skills.md`、`docs/context/2026-09-06-skills-sync-logic.md`、`GLOSSARY.md`、`AGENTS.md`、`docs/architecture.md`、存储约束与旧决策修订说明。
    - 验收：`gofmt -w .`、`go tool nsgo check`、`go tool nsgo check -target macos,windows,linux`、`go tool nsgo test`（**862 passed / 0 failed / 5 skipped**）、`go tool nsgo build -target macos_arm64 -installers=false` 通过。
  - 第三十轮（2027-01-01 按 NSGo 技能对齐项目结构，已完成）：
    - 来源：用户要求按本机 NSGo 技能（`.agents/skills/nsgo`，`references/authoring.md` §Files and packages）调整结构；对照分析结论是骨架已符合（入口形态、组件模型、分层红线、测试入口），需调整文件粒度、入口模式细节、一处命名碰撞与一处文档/实现矛盾。决策见 [2027-01-01 决策](../decisions/2027-01-01-nsgo-skill-structure-alignment.md)。
    - 决策 1 · 入口改为官方主窗口模式：`main.go` 改 `nsgo.Run(app.App, app.MainWindowOptions()...)`，`internal/ui/app/window.go` 新增 `MainWindowOptions`（`WindowSize(1200, 800)`、`WindowConstraints(Min 1200×800)`、`WindowTitleBar(core.TitleBarHidden, 40)`）与 `App`（app scope 构造 `DefaultDeps` 后 `nsgo.SetMainView(app, Root)`），删除 `OpenMainWindow`；可观察契约不变（标题 Reins、内容与最小 1200×800、系统标题栏隐藏 + 40pt 自绘标题栏）；`nsgo.Run` 选项 headless 不可读，`TestSHELL01StartInSkillsMode` 改断言主 surface 与自绘标题栏几何，尺寸/约束/标题栏以 `MainWindowOptions` 声明为准；SHELL-01「新 UI 目标」列同步。（2027-01-01 二次检查后改为主视图 scope 绑定，见第三十一轮）
    - 决策 2 · 自绘标题栏补记：2026-12 起主窗口即以 `TitleBarHidden` + 40pt 自绘标题栏运行（app-shell 功能文档与 BDD 已按可观察行为记录），此前无决策记录；`architecture.md` §4.1「不配置自定义无边框标题栏」过期表述本次修正。
    - 决策 3 · 文件粒度（纯文件移动、零行为变化）：`internal/ui/shared/controls.go` 按组件拆为 badge/field（含 `LabeledInput`）/secret_input/field_error/load_error/info_tip/tip_icon_button/busy_button；`internal/ui/workspace/ui_helpers.go` 拆为 table/choice_chip/activity_border/confirm_footer/layout，单调用方的 `previewListStyle`/`disclosureBodyIndent`/`pathCountText` 分别移入 skill_preview/source_associated_dialog/skills_panel，`skill_manage_dialog.go` 分出 skill_manage_apply（canApply/apply/conflict）与 skill_manage_remove（remove 确认）；`internal/ui/providers` 的 `dialogs_extra.go` 拆为 fetch_models_dialog/manual_model_dialog/models_dev_dialog，`apply_dialogs.go` 拆为 apply_target_dialog/apply_dialog/sync_dialog/reasoning_hint/apply_notes，`controller.go` 拆为 controller（结构体、状态装配、`runProvidersAction`）+ signals/edit_form/edit/fetch_models/manual_model/models_dev/apply/sync/tools/remove/list_filter，`model.go` 拆为 target/reasoning_levels/apply_model/sync_model/tool_default/provider_form/fetched_models。
    - 决策 4 · 不拆 `internal/ui/workspace` 子包：Skills 与 MCP 两页共用 `workspaceVM`（skills 侧 18 处、mcp 侧 17 处引用）与 `runAction`/`scopedAction`/`actionOptions`/`projectComposer*`/`fieldErrors` 动作机制，运行时各自实例；拆子包需大批量导出 VM 内部成员，是为分包而污染 API，否决；包内文件按 skill_*/mcp_* 前缀分组，包本身已是「复杂组件独立成包」。
    - 决策 5 · 命名：`internal/ui/providers` 控制器类型 `workspace` 与 `internal/ui/workspace`、`internal/workspace` 撞名，改为 `pane`（接收者变量名不动）；`internal/workspace/link_unix.go` 构建约束是 `!windows` 而非 `unix`，文件名改为与约束一致。
    - 卫生：`.gitignore` 删除 4 条 Visual Studio 残留（`*.suo`/`*.ntvs*`/`*.njsproj`/`*.sln`），保留 `*.sw?`（vim 交换文件通配，与 Vue 无关）。
    - 保持不变（显式）：无 `locales/`（对 NSGo 本地化约定的显式偏差）；业务域内 `go:embed` 数据文件（`providers/codex_prompt.md`、`agents/icons/*.svg`）不用 `resources/`（域不导入 NSGo，`cx.ReadAsset` 不可用）；`core.Dynamic` 的使用不在本轮范围；sessions/usage 各自的 `mediumCaption` 语义不同（caption 字型 Style vs 原字型加等宽数字），不是重复，不合并。
    - 文档同步：`docs/architecture.md`（代码地图、目录树、§2.4 主窗口机制、§4.1 标题栏、§6 测试、§2.2 copy.go 表述）、`docs/runbooks/nsgo-development.md`（copy.go 表述、§4 应用壳测试写法）、`docs/features/app-shell.md`（§2 标题栏机制表述）、`docs/context/nsgo-parity-matrix.md`（SHELL-01 与本条目）。
    - 验证结果（Windows x64，NSGo v0.8.0）：`gofmt -l .` 为空；`go tool nsgo check -target macos,windows,linux` 6 个 vet 变体全部通过；`go tool nsgo test` **887 passed / 11 failed / 7 skipped**，11 个失败与本轮前基线逐名一致（全为业务域 `internal/providers`/`internal/workspace` 的 Windows 环境问题），界面层 app/shared/workspace/providers 全绿（13/36/85/83）；`-target windows` 真实窗口跑 `TestSHELL01StartInSkillsMode` 与 `TestRailModesSwitchAndAboutSelected` 通过（`TestSHELLCustomTitleBarReservesPlatformControls` 为 macOS 目标专用断言，失败属预期）；shared/workspace/providers 拆分经归一化逐行比对证明纯移动。证明缺口：`nsgo.Run` 窗口选项运行时效果无直接断言（本机单实例占用，真实启动探针未执行），见决策记录「验证结果」。
  - 第三十一轮（2027-01-01 应用壳搬到根 main 包，已完成）：
    - 来源：用户追问 `internal/ui/` 目录是否 NSGo 技能要求 → 核对技能 `references/shipping.md` 的 Layout 表（`app.go`/`main.go` 所在 main 包承载 `Root`/`App`，`main` 调 `nsgo.Run`）→ 采纳把应用壳搬到仓库根目录 `package main`；`internal/ui/` 下的 feature 包不是技能要求，是 Reins 自己的分层（feature 两两禁止依赖、`internal/ui/shared` 不依赖 feature 等红线靠 Go 包边界强制），与技能「应用导入的包放在同一模块」不冲突，保留。决策见 [2027-01-01 决策](../decisions/2027-01-01-nsgo-skill-structure-alignment.md) 决策 6。
    - 改动：`internal/ui/app` 整包删除，应用壳搬为根目录 10 个 Go 文件：`main.go`（仅 `main`：`logger.Init` + `nsgo.Run(App, MainWindowOptions()...)`）、`window.go`（窗口契约常量 + `MainWindowOptions` + `App`）、`shell.go`（`Mode`/`appState`/`Root`/自绘标题栏/模式栏/主内容区）、`deps.go`（`Deps`/`DefaultDeps` 组合根）、`about.go`（关于页）、`dialog_port.go`（`workspace.DialogPort` 的 NSGo picker 适配）与 `app_test.go`/`shell_test.go`/`dialog_port_test.go`/`system_proxy_test.go`；纯移动（`app.go` 拆 shell/deps/about 仅包文档改写为中文文件注释；`dialog_port.go` 与 `app_test.go`/`dialog_port_test.go`/`system_proxy_test.go` 在搬包时仅改 package 子句，`dialog_port_test.go` 之后另做了 helper 抽取与新增测试，见下方二次检查；`window.go`/`shell_test.go` 的内容变更属第三十轮决策 1，搬包时同样只多改 package 子句）；路由规则不变、主体改名：根 `main` 包是唯一知道全部 feature 的包，feature 不依赖根包（也无法依赖 main 包）。
    - 文档同步：`AGENTS.md`、`GLOSSARY.md`、`docs/architecture.md`、`docs/runbooks/nsgo-development.md`、`docs/features/app-shell.md`、`docs/features/providers.md`、本矩阵 SHELL-01 行与本条目。
    - 验证（Windows x64，NSGo v0.8.0）：`gofmt -l .` 空；`go tool nsgo check -target macos,windows,linux` 6 个 vet 变体全过；`go tool nsgo test` **887 passed / 11 failed / 7 skipped**（11 个失败与改动前基线逐名一致，全在业务域，Windows 环境问题）；`go tool nsgo test -target windows -run "TestSHELL01|TestRailModesSwitch" -timeout 120s -v .` 在真实 Windows 窗口 2/2 通过。
    - 二次检查：独立审查发现 picker 端口绑 app scope 会使 Windows/Linux 对话框失去对主窗口的模态，已改回主视图 scope（`App` 传 nil）；新增 `TestNSGODialogPortBoundToMainViewScopeDeliversPicks`、`TestNSGODialogPortReportsCancelledPick`。
    - 三轮检查（2027-01-02）：真实启动验证补齐（标题/最小约束/自绘标题栏截图确认）；删除 3 处零调用方代码；修复 `ListProfileDirectories` 的 Windows 吞错（产品 bug）与 3 处夹具；5 个 git 浅克隆测试为 MAX_PATH 环境项，见排障记录 §6；profile 目录读取失败文案附原因（`support.ErrNotDirectory`）。
    - 评审处置（2027-01-02，两轴代码评审，7 项 P3）：`main.go` 包注释改中文、`WindowTitle` 注释补 nsgo.yaml 联动；BDD 补 `ErrNotDirectory` 错误原话（PROV-01/22、MCP-05/20）与 PROV-22 测试列；`extra`/`misc` 测试文件按内容拆分（`flows_extra_test.go` → edit/fetch_models/models_dev，`providers_misc_test.go` → app_state/entry_policy/preview/toml_lossless/external_entries），纯移动经归一化比对证明；4 个大界面文件记入架构评审 backlog。详见决策文档「评审处置」。
  - 第三十二轮（2027-01-02 应用图标改为 SVG 单一源，已完成）：
    - 来源：用户要求生成适合项目、符合 NSGo 约定的应用图标并替换旧图。决策见 [2027-01-02 决策](../decisions/2027-01-02-svg-app-icon.md)。
    - 根因：旧图标为 AI 生成的动漫风预渲染位图（`Icon.png` 自带留边/圆角/阴影），macOS 需在 Mac 上用 iconkit 打包 `.icns`、Linux 另存 128px PNG，三个二进制不可 diff，视觉与原生桌面图标语言脱节；NSGo 自动发现里 `AppIcon.icns`/`Icon.png` 优先于 SVG，旧位图不删则 SVG 永远不生效。
    - 改动：`assets/` 改为只有 SVG——`Icon.svg`（macOS 824/1024 留边 squircle）、`IconWindows.svg`/`IconLinux.svg`（近满幅 squircle，同一图形等比放大），图形为「缰绳汇束」：金/薄荷/珊瑚三根缰绳收束进一个白色环、靛蓝渐变底（多工具 → 一个掌控点，对应产品名）；`nsgo.yaml` 显式 `icon.svg`/`icon.windows`/`icon.linux`、不写 `icon.apple`；删除 `AppIcon.icns`/`Icon.png`/`IconLinux.png`；`Taskfile.yaml` Linux 安装改为从构建输出取 `<id>.png`（512px）。
    - 取代：[2026-12-24 macOS 应用图标决策](../decisions/2026-12-24-macos-app-icon-icns.md) 标记已取代（白边根因分析仍成立，触发它的预渲染位图已不存在）。
    - 文档同步：`AGENTS.md`、`docs/architecture.md`、`docs/runbooks/nsgo-development.md`、本条目。
    - 验证（Windows x64，NSGo v0.8.0）：三个 SVG 均经 `image/svg.Rasterize` 以 1024 与 box 降采样的 512/256/128/64/32/16 栅格通过，三色缰绳 48px 及以上清晰、32px 可区分、16px 并成一个亮斑（已知小尺寸表现）；`gofmt -l .` 对受版本控制的 Go 文件为空；`go tool nsgo check -target macos,windows,linux` 6 个 vet 变体全过（图标路径在加载时 stat 校验）；`go tool nsgo test` **895 passed / 5 failed / 7 skipped**（5 个失败全为 `internal/workspace` git 浅克隆测试，即第三十一轮记录的 MAX_PATH 环境项，本轮未改 Go 代码）；`go tool nsgo build -target windows_x64 -installers=false` 通过，`ExtractAssociatedIcon` 从 `Reins.exe` 取出 32px 图标为彩色缰绳图形。证明缺口：macOS `.icns` 与 Linux `<id>.png` 未在对应平台实机核对（与 Windows 共用同一 `readIcon`→`scaledPNG` 路径，差异只在 `icns()` 封装与写文件）。
