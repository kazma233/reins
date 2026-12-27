# BDD：Skills 与 MCP 顶层页 / 配置文档与问题条目

- 对应功能说明：[features/workspace.md](../features/workspace.md)
- Skills/MCP 详细场景见 [bdd-workspace-skills](bdd-workspace-skills.md)、[bdd-workspace-mcp](bdd-workspace-mcp.md)
- 测试规范同 [bdd-app-shell](bdd-app-shell.md)。域入口可通过 fake/in-memory 工作区实现替换；磁盘配置/路径夹具用临时目录。

## WS-01 进入 Skills / MCP 顶层页首次加载

**Given** 工作区配置与巡检入口返回一份有技能来源、技能路径、MCP 服务、MCP 路径的固定状态；假入口记录调用次数。  
**When** 启动应用（默认进入 Skills 顶层页）。  
**Then** 首次只调用一次读取工作区状态；加载中显示加载态；成功后显示 `id:skills-page`（单一页头左侧标题「Skills」、说明，右侧页头动作区 `id:skills-panel-actions` 只含管理来源，仅一条页头底线；技能路径表头动作区 `id:skills-paths-actions` 含新增技能路径与刷新 `id:skills-refresh`；首页展示区 `id:skills-panel-body` 只含技能路径表 `id:skills-paths-table`）；不显示 MCP 页面内容；不追加成功提示、不预留临时结果位；点击「管理来源」进入来源子页显示技能来源表且不重读工作区状态。  
**When** 切换到 MCP 顶层页（如点击模式栏 `id:rail-mcp` 或等价模式切换）。  
**Then** 挂载 `id:mcp-page`（单一页头左侧标题「MCP」、说明，右侧页头动作区只含管理 MCP 服务；MCP 路径表头动作区 `id:mcp-paths-actions` 含同步、新增 MCP 路径与刷新 `id:mcp-refresh`；首页展示区只含 MCP 路径表 `id:mcp-paths-table`）；Skills 页卸载不可见；MCP 页独立发起一次读取工作区状态；不残留 Skills 的弹窗或搜索词；点击「管理 MCP 服务」进入服务子页显示 MCP 服务表且不重读状态。

## WS-02 Skills 与 MCP 顶层页隔离（无包装壳与 tab）

**Given** 应用可切换 Skills 与 MCP 顶层页；记录读取入口调用次数。  
**When** 在 Skills 页操作后切到 MCP，再切回 Skills。  
**Then** 任何时刻只有一个顶层工作区页面挂载；界面不存在「配置与分发」包装页、`id:workspace-page` 与 `id:workspace-tabs`/`workspace-tab-skills`/`workspace-tab-mcp`；每次进入页面按该页入口重新加载并重新挂载面板局部状态（上一个页面的弹窗/搜索词/MCP 同步勾选不跨页残留）；两页的配置文档与巡检不共享内存状态。

## WS-03 整页加载失败与重试

**Given** 读取工作区状态入口第一次返回错误「读取配置失败：磁盘不可读」/通用错误；第二次返回成功状态。  
**When** 进入 Skills 或 MCP 顶层页加载失败。  
**Then** 展示区顶部（或错误原位）显示错误条（含错误文本）与重试按钮（`id:workspace-load-error-retry`），不显示空白无反馈；新增/动作区入口不被隐藏或按上下文可操作。  
**When** 点击重试且在加载中重复点击。  
**Then** 加载中重试被禁用/忽略不重复发请求；第二次成功后错误条消失并渲染配置卡片；之后再加载失败时有旧数据则保留旧数据并显示错误条（不清空成空白）。

## WS-04 页头刷新语义

**Given** 工作区状态已加载，当前在 Skills 页（或 MCP 页）；页面局部状态已设置（如搜索词/展开/弹窗/同步矩阵勾选）。记录整页读取入口调用。  
**When** 点击当前页刷新按钮（`id:skills-refresh` 或 `id:mcp-refresh`）。  
**Then** 按钮进入刷新中禁用状态；当前页面板局部状态被重置（旧面板 scope/状态销毁，新面板挂载）；整页状态显式重载（加载态可见），成功后新面板展示最新数据；刷新期间按钮禁用，若已有 `runningAction=true` 点击刷新被忽略；完成后再点击恢复可用。  
**And** 后台静默重读（写操作后）不显示整页 loading，也不重置面板局部状态；另一顶层页的刷新互不影响。

## WS-05 写操作动作锁、成功先重读再回调、失败落点

**Given** 使用一个页面级写操作（例如 Skills 来源编辑保存 / MCP 服务创建）与一个 scoped 弹窗操作（例如来源扫描预览）的 fake 入口；整页读取入口有计数器。  
**When** 触发页面级写操作且请求在途。  
**Then** `runningAction` 生效：当前页刷新与其它页面级动作按钮禁用；完成后解除；成功时**先**调用后台重读工作区状态，重读落地后再执行成功回调（例如关闭弹窗/刷新表单），不显示整页 loading。  
**When** 写操作失败（入口返回错误）。  
**Then** 不调用后台重读；字段/表单错误与 LoadError 走调用方指定原位落点；操作结果错误走应用内通知（常驻手动关闭，不在列表/卡片/弹窗内预留结果位）；弹窗保持打开、不预留临时结果位；按钮恢复，可重试。  
**When** 触发 scoped 操作（`pageLock=false`）。  
**Then** 整页 `runningAction` 不变、其他卡片/页头按钮保持可用；仅该弹窗/区块自身 loading 变化，结束后复位；失败按声明的落点（字段/表单/LoadError 原位或操作结果通知）展示。

## WS-06 配置问题条目按类别展示与不可删规则

**Given** 配置文档 `validation.problems` 包含：属于 `skillSource`/`skillPath`/`mcp`/`mcpPath` 且带 id 的问题各一条、带空格/空 id 的问题、以及 `kind=$zero` 的问题；其余条目正常。  
**When** 分别查看 Skills 页面与 MCP 页面（含各自来源/服务子页）。  
**Then** 各带类别的问题条目作为同表紧凑错误行排在所属表格数据行前（技能来源子页/技能路径首页/MCP 服务子页/MCP 路径首页），显示 id 与原因；可解析条目仍正常显示（不清空整页）；无名字的问题只显示原因且无删除按钮；`$zero` 问题不属于任何表：两页展示区顶部各自显示说明原因的错误提示条（提示去改文件），不出现在表格中。  
**And** 只有 `kind != $zero && id.trim() != ""` 的问题条目有删除按钮；当前页 runningAction 时删除按钮禁用；问题行与普通表格式行同表但不成卡。

## WS-07 问题条目的删除与确认文案

**Given** Skills/MCP 各列存在带名字的可删问题条目，后端删除入口 fake 可成功/失败。  
**When** 点击某问题条目的删除按钮。  
**Then** 打开该类条目现有的删除确认弹窗（不新增编辑器/编辑入口）；确认文案如实说明问题类型：
- 解析不了的技能来源删除：写明不会移除任何软链接/只移除登记；
- 解析不了的 MCP 路径删除：写明只移除登记、不会改动任何配置文件，且不执行清理预演；
- 重复 MCP 登记：写明这个名字下的登记不止一条、删除会一并移除；
- 可解析 MCP 路径：确认弹窗按现有清理预演展示将一并移除的条目名（无清理项时说明只移除登记）。  
**When** 取消：不调用删除入口，关弹窗清错误/状态。  
**When** 确认且失败：弹窗保持打开，错误发应用内错误通知（常驻手动关闭），可重试/取消；成功后关闭并重读工作区状态，问题行消失（其余可解析条目与状态最新）。  
**And** 无名字问题无删除按钮，只能改文件（不提供编辑）；删除失败不把问题条目从列表提前移除。

## WS-08 离开顶层页丢弃在途请求与返回重载

**Given** Skills 或 MCP 顶层页首次加载在途或某面板预览在途（fake 阻塞 gate）。  
**When** 切换到其他顶层模式（另一工作区页/模型配置/历史会话等）。  
**Then** 页面 scope 销毁/请求失效：之后 fake 返回的数据不得写入已卸载页面/新页面；不会在下次进入时冒出新状态或重复调用回调。  
**When** 再次进入 Skills 或 MCP 页。  
**Then** 重新发起该页首次加载（workspace state），重新挂载面板；旧页面局部弹窗/搜索词/错误不残留；不追加成功提示、不预留临时结果位（应用内通知按根浮层独立生命周期）。

## WS-09 环境重定向与路径由后端解析

**Given** 设置 `CODEX_HOME`/`HERMES_HOME` 等环境变量到临时目录；配置读取入口返回的预设/巡检路径为解析后的真实路径。  
**When** 进入 Skills 页打开技能路径创建弹窗（或 MCP 页打开 MCP 路径创建弹窗）查看预设。  
**Then** UI 显示后端返回的解析路径，不自行拼接或缓存环境解析结果；环境变化后的下一次域调用即时生效（新预设/巡检结果）；不在 UI 代码里出现 `~/.codex` 等重复路径常量。

## 测试命名建议（仅命名建议，不作为覆盖证据；实际测试函数名以覆盖矩阵 §1 为准）

- `TestWS01WorkspaceSkillsAndMcpToplevelBootstrap`
- `TestWS02WorkspaceToplevelPagesIsolated`
- `TestWS03WorkspaceLoadFailureRetry`
- `TestWS04WorkspaceRefreshResetsPage`
- `TestWS05WorkspaceActionLockReloadAndFailure`
- `TestWS06ConfigProblemsPlacementAndDeleteRule`
- `TestWS07ConfigProblemDeleteCopyAndConfirmation`
- `TestWS08WorkspaceLeaveDiscardsInFlight`
- `TestWS09WorkspacePathsFromBackendEnvironment`

## 旧测试对照

- `useWorkspaceState.test.ts`（加载/错误/静默重读/重试）→ WS-01/03/05/08。
- `useWorkspaceAction.test.ts`（pageLock/scoped、reload 先于 onSuccess、错误兜底与 onError）→ WS-05。
- `configProblems.test.ts`（按类别归属、可删判定）→ WS-06/07。
- `docs/decisions/2026-12-12-config-entry-problems.md` 中的后端行为由 `internal/workspace/config_document_test.go` 继续守护（按条目解析、严格入口、删除只看登记等），不是 UI 场景重复实现。
