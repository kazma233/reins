# Skills 与 MCP 顶层页（workspace 域公共约束 / 配置文档与问题条目）

- 功能域：Skills 与 MCP 两个顶层页的公共约定、配置文档状态、配置问题条目、整页加载与动作编排、刷新
- 历史参考（旧 Wails/Vue 前端已于 2026-12-24 删除，仅作背景）：`frontend/src/features/workspace/Workspace.vue`、`composables/useWorkspaceState.ts`、`useWorkspaceAction.ts`、`configProblems.ts`、`components/ConfigProblemCard.vue`、`model.ts`（公共部分）、`styles.css`、`docs/decisions/2026-12-12-config-entry-problems.md`、`2026-12-12-delete-cleans-disk-before-registration.md`、`2026-12-05-workspace-panel-entry-and-display.md`、`docs/context/2026-09-09-storage-and-dev-constraints.md`
- 子功能说明：[workspace-skills](workspace-skills.md)、[workspace-mcp](workspace-mcp.md)
- BDD：[bdd-workspace](../context/bdd-workspace.md)、[bdd-workspace-skills](../context/bdd-workspace-skills.md)、[bdd-workspace-mcp](../context/bdd-workspace-mcp.md)

## 1. 目标与边界

workspace 业务域的管理界面包含两个**平级顶层页面**，直接进入左侧模式栏（与「模型配置」「历史会话」「会话统计」同层级），不再有「配置与分发」包装壳层或页内 skills/mcp tab：

- **Skills**（模式 id `skills`，导航 `rail-skills`）：管理技能源、技能路径，并把 skill 以目录链接装进各技能路径；来源与落点互不绑定。页头标题「Skills」，说明「把 skill 以目录链接装进各个技能路径；来源与落点互不绑定」。
- **MCP**（模式 id `mcp`，导航 `rail-mcp`）：集中管理 MCP 服务登记、MCP 路径，同步弹窗把勾选的服务收敛进各条 MCP 路径的配置文件。页头标题「MCP」，说明「集中管理 MCP 服务，同步弹窗把勾选的服务收敛进各条 MCP 路径的配置文件」。

本文件写两页共用的信息架构、配置文档与公共约束；Skills/MCP 各自细节见子文档。

### 1.1 信息架构（页头动作区 / 展示区）

每个顶层页由上到下分为两段，避免出现上下两道顶栏：

1. **单一页头**：`shared.PageHeader`（标题 + 说明在左，右侧集中本页动作区 `skills-panel-actions` / `mcp-panel-actions` 与常驻刷新 `skills-refresh` / `mcp-refresh`，同处在一条页头栏内，不再另设第二条带 hairline 的动作栏）。Skills 首页页头只保留同步已存在路径与管理入口（管理来源，进入技能来源子页），技能路径表头动作区 `skills-paths-actions` 放新增技能路径、刷新；MCP 首页页头只保留管理 MCP 服务（进入 MCP 服务子页），MCP 路径表头动作区 `mcp-paths-actions` 放同步、新增 MCP 路径、刷新；来源/服务子页使用 `PageHeaderWithBack`，页头左侧统一仅图标返回按钮（返回 Skills / 返回 MCP）；技能来源子页按 Git / 本地两个分类同页切换（Git 在前，见 workspace-skills §2.1），页头右侧不放拉取动作，上次拉取/全部拉取/导出在 Git 分类表头，表头上方动作区 `skills-sources-actions` 放来源搜索、新增来源、刷新；MCP 服务子页页头不放动作按钮，动作区 `mcp-servers-actions` 放新增服务、刷新。动作入口必须保留且归属其功能域，不跨页混用。
2. **展示区**：页头底线下方填充剩余高度，依次放整页错误条、首次加载占位（尚无文档时显示「正在读取配置...」）、文档级问题提示条与单张全宽表格式列表（带固定区块标题「技能路径 · N 项」「技能来源 · N 项」「MCP 路径 · N 项」「MCP 服务 · N 项」与表格独立滚动区）；不额外显示忙碌提示或「正在检查状态...」类加载条。首页与来源子页在同一个模式内切换，子页开关由页面 VM 持有：进入/返回子页不重新调用 `GetWorkspaceState`；刷新停留在当前子页并只重置面板局部状态；切换顶层模式再进入归首页。

### 1.2 表格式条目列表

- 展示区内每个可管理条目（技能来源、技能路径、MCP 服务、MCP 路径）都是**无卡片表面的全宽表格式行**，与 Providers 一致：共享 `GridTracks` 列模板、单行表头（`TypeCaption Medium Muted`）、行间 hairline、整行 hover/active 高亮与点击编辑；标题是真实可聚焦按钮（保留 `RoleButton`/`Label`/焦点环与禁用态，不叠加自身 hover/active 底色以免整行高亮内出现二次高亮），业务动作按钮与标题按钮都不触发整行编辑（或按各自语义独立）；长机器值/名称在单元格内截断 + 完整 Tooltip。
- 行内按列展示：来源（标题/描述副行 + 分支/拉取 + 匹配规则 chips + 更新/管理关联动作）、技能路径（名称 + 已装/外部/待清理数字列 + 目录/别名 + 管理技能/查看技能动作）、MCP 服务（名称/新增于 + 传输 + 摘要/主页）、MCP 路径（名称 + 配置文件 + 前缀 + MCP 条目 pill，颜色区分受管/非受管）。
- 问题条目作为同表紧凑错误行排在数据行前（危险色原因文本 + 右侧删除按钮），空态与问题行占满表格宽度；文档级 `$zero` 问题为页面顶部错误提示条，不成卡。
- 行与动作按钮保持 `Label`、`Role`、`TestID` 与键盘焦点环；禁用/悬停/按压态沿用共享样式。

### 1.3 边界（不做）

不做：workspace 容器/副本目录、项目注册表、项目级分发、target 概念与启停开关（历史已废弃，见 GLOSSARY）；不做 raw YAML 编辑器（问题条目只能删除后重建或手工改文件）；不做跨 skills/MCP 泛型同步引擎；不保留「配置与分发」聚合页与页内 tab。

## 2. 页面状态与加载

### 2.1 工作区状态组成

`GetWorkspaceState` 返回（等价新域入口）：

- **配置文档**：解析成功的 `config` 视图（技能来源、技能路径、MCP 服务、MCP 路径等）以及 `validation.problems` 问题条目清单；
- **巡检 `inspection`**：技能路径目录状态（七态）、MCP 路径/服务在场巡检（哪些条目已写入 / 存在）等，均由业务域探测；
- **路径摘要 `skillPathOverviews`**：全部技能路径的卡片计数（已装/待清理/外部）与别名归属，与配置文档、巡检出自同一次盘面扫描（决策记录 [2026-12-25-workspace-state-single-scan](../decisions/2026-12-25-workspace-state-single-scan.md)）。摘要扫描失败时为空，原因随 `skillPathOverviewErr` 返回，不让整页状态失败（见 §2.2）。

状态所有权：**Skills 页与 MCP 页各自持有自己的页面状态**（配置文档/巡检、加载/刷新/动作锁、面板局部状态与弹窗），挂在各自顶层页的 scope 上。两页不共享页面状态或 tab：进入任一页时由该页发起一次工作区加载；切到另一顶层页会卸载旧页并挂载新页，新页重新加载；离开再进入同样重新加载。写入操作完成后通过本页状态上下文静默重读工作区状态，保证界面拿到最新配置/巡检。

### 2.2 首次加载与加载态

- 进入 Skills 或 MCP 顶层页时，该页只发起一次工作区加载（配置文档、巡检、路径摘要与 Skills 全局上次拉取时间同一次返回）；请求在途页面显示加载状态（`skills-loading` / `mcp-loading` 文案「正在读取配置...」）。进入 Skills 顶层页时，首次加载成功后按全局 12 小时上次拉取时间触发一次后台全局拉取（详见 [workspace-skills](workspace-skills.md) §2.6）；进入 MCP 顶层页不触发。
- 加载成功：应用配置文档与巡检，清除 `loadError`。
- 加载失败：记录并常驻整页读取错误文案（默认「读取配置失败。」，来自错误 message 优先），错误条由页面就地渲染并提供「重试」（`workspace-load-error` / `workspace-load-error-retry`）；重试在加载中时忽略，不重复发请求；下次成功读取（重试或写操作后的后台重读）清除错误。有旧数据时失败保留旧数据并显示错误条，不清空为空白。
- 路径摘要扫描失败不整页失败：`skillPathOverviews` 为空、`skillPathOverviewErr` 带原因，Skills 首页路径表头显示「计数读取失败」（tooltip 带原因），来源行「管理关联」按未知处理不禁用；下次工作区重读成功即清除。
- 页面无配置文档时（尚未加载/失败）不显示具体条目行；有文档但无条目时显示对应空态（见子文档）；只有 `validation.problems` 的文档（YAML 不可读）按 §4 展示。

### 2.3 动作编排（runWorkspaceAction / scoped action）

所有写操作经统一动作控制器语义（旧 `useWorkspaceAction`）：

| 参数/行为 | 要求 |
|---|---|
| action | 调用对应域入口；在 worker goroutine 执行 |
| pageLock（默认 true） | 当前页写操作置 `runningAction=true`，期间当前页的页头刷新、动作区按钮（新增/同步/导出等）与卡片级按钮按各组件约束禁用，完成后复位；卡片级操作可显式 `pageLock=false`，不锁整页，由调用方维护自身 loading（如弹窗按钮，或卡片局部进行中状态） |
| error 兜底 | 失败时用 `extractErrorMessage(error, fallback)` 取错误文本，默认 fallback「操作失败。」 |
| onError | 错误落点由操作方声明：字段/表单错误与区域加载失败保留原位；操作结果类错误通过应用内通知（错误常驻手动关闭）表达，不在列表/卡片/弹窗内预留结果错误位；不提供 onError 时调用方自行捕获处理（例如已消费失败的结果对象） |
| reload（写操作默认） | 成功后在 `onSuccess` 之前静默调用 `reloadWorkspaceState({background:true})`；**先刷新数据再让回调看到新状态**；后台刷新不切整页 loading（避免已有内容闪烁/位移），失败时仍写 `loadError`；只有 action 成功才 reload，失败不 reload |
| onSuccess(result) | reload 成功后执行（关闭弹窗、推进流程、重置状态等）；失败跳过 |
| 页面忙碌时 | 本页动作按钮禁用；弹窗关闭按钮在 loading 期间禁用（旧规则）；同一动作不并发重复触发（按钮禁用 + 入口幂等保护） |
| 请求/刷新竞态 | 写操作后的后台重读应与新的操作按代数/顺序处理，旧响应不得覆盖新状态（采用操作串行或请求序号；具体实现自定但行为必须正确） |

- 只读的弹窗/卡片动作（来源扫描预览、文件/目录选择、应用预演、MCP 预演/同步等）不占用整页 `runningAction`，进度写在对应弹窗/区块自身 loading 上；关闭当前弹窗或进行中禁用按各自文档。
- 成功由目标对象自身状态表达（列表/卡片/矩阵/条目变化）；操作结果类错误/警告与无法归属的临时信息走应用内通知（错误与警告常驻手动关闭，其他通知 3 秒）；失败/跳过/批量结果不在列表行、卡片或弹窗内预留结果位；字段校验错误、表单字段错误与 LoadError 原位保留（见 shared-ui 与各子文档）。
- 错误文案要求：写明发生了什么 + 当前可做什么（域层错误文案逐字保持）；表单校验一次算出全部字段错误并展示。

### 2.4 刷新

- 每个顶层页页头常驻「刷新」按钮（Skills `skills-refresh`、MCP `mcp-refresh`）：点击执行当前页重载：
  1. 若正在刷新、整页 loading 或 `runningAction=true` 则忽略（按钮禁用）；
  2. 重置当前子页面板的局部状态（搜索词、输入、弹窗、MCP 同步矩阵勾选等随面板重新挂载丢失），但子页开关保存在 VM 上，刷新后仍停留在当前首页/来源子页；
  3. 调用 `reloadWorkspaceState()` 整页显式加载（显示 loading 语义，与后台静默重读区分）；
  4. 刷新过程按钮禁用，结束后恢复。
- 刷新不中断/取消已有写操作；写操作进行中刷新被禁用。另一顶层页有自己的状态与刷新，互不影响；切换过去时该页自行首次加载。
- 打开页面时加载并随写操作后台重读，不依赖轮询自动刷新。

## 3. 页头动作区与展示区

- **Skills 页**：默认从模式栏进入首页，首页只放技能路径表，页头只保留「管理来源」；技能路径表头动作区 `skills-paths-actions` 放新增技能路径与刷新；「管理来源」进入技能来源子页（搜索、新增来源、刷新 + 返回 Skills；Git/本地分类 Tab，Git 分类表头放上次拉取时间、全部拉取与导出），子页承载技能来源表。具体入口与行为见 [workspace-skills](workspace-skills.md)。
- **MCP 页**：首页只放 MCP 路径表，页头只保留「管理 MCP 服务」；MCP 路径表头动作区 `mcp-paths-actions` 放同步、新增 MCP 路径与刷新；「管理 MCP 服务」进入 MCP 服务子页（新增 MCP 服务、刷新 + 返回 MCP），子页承载 MCP 服务表。具体入口与行为见 [workspace-mcp](workspace-mcp.md)。
- 两页互不挂载对方的内容与弹窗；动作入口不得跨域混用。两页的标题/计数、条目顺序、空态与问题条目归属保持各子文档契约；所有条目列表使用同一无卡片表格式行与统一页头返回/进入样式。
- 切换顶层页卸载旧页面与旧面板局部状态（例如切到 MCP 再回到 Skills，Skills 的搜索词/弹窗/滚动和已加载数据不保留，重新加载）。

## 4. 配置文档与问题条目

域语义（`internal/workspace`，保留）：`config.yaml` 按条目解析，每条不成立的登记成为一条问题条目（类别 kind、名字 id、原因 message），不进入解析后的 config；其他条目照常解析。YAML 整份读不出来（语法错误、字段类型错误）或来源 `type` / MCP 路径 `config_type` 取未知值时整份读不出来，只记一条 `kind=$zero`、无名字的问题（带文件/原因信息）；严格入口（分发、同步、改名等盘面操作）遇问题条目整份报错并点名；按条目入口供配置视图、巡检与删除使用。删除是否成立、删哪条只看 raw 登记，不看解析（细节见各子文档）。

UI 展示规则：

- 问题条目作为同表紧凑错误行排在所属表格数据行前，不显示卡片表面：
  - 技能路径首页对应 kind `skillPath`；MCP 服务子页对应 kind `mcp`；MCP 路径首页对应 kind `mcpPath`；技能来源问题（kind `skillSource`）按不存在处理，不在任何分类显示、不提供问题行删除入口（其原始 YAML 仍由严格入口拒绝）；
  - 没有类别（`$zero`）或 YAML 读不出来的问题不属于任何表：Skills 页与 MCP 页各自顶部显示错误提示条（带引导 hint，提示修复方式/改文件），对应页没有可显示的数据行；
  - 空条目名/空来源 id/空 MCP 名等无名字的问题只显示原因，不给删除。
- 错误行显示：有 id 时显示 id 头；原因文本（危险色）；提示（如需要）；带名字的提供删除按钮，删除时**不提供编辑**，走该类条目现有删除确认流程（文案按问题类型如实说明，见子文档），且当前页 runningAction 时按钮禁用。
- `canDeleteConfigProblem` 规则：`kind != $zero` 且 `id.trim() != ""`；否则不可删。
- 问题条目没有巡检数据，不显示巡检状态；删除后通过 workspace 状态重读/局部刷新反映；删除按类型语义处理（删来源不清理解析不了的路径；删 MCP 服务只清理解析得了的路径；删 MCP 路径只删登记，不清理任何工具配置文件）。
- 问题条目不影响配置视图中其余可解析条目渲染（不再整页空白）；若整份 YAML 读不出来则两页仅显示说明提示条与可用的新增入口/导入入口（新增/导入写操作可能因配置 strict 校验失败并显示错误，按域行为）。

## 5. 域入口调用与持久化影响

| 动作 | 旧入口 | NSGo 目标 | 持久化/影响 |
|---|---|---|---|
| 读取工作区状态 | `WorkspaceService.GetWorkspaceState()` | workspace 域入口（`GetWorkspaceState` 等价） | 只读 config.yaml 与各路径/来源目录巡检；可触发目录读取（不写） |
| 刷新 | 同上（显式加载） | 同上 | 只读 |
| 写操作 | 各子功能域入口 | 各子功能域入口 | 见 skills/mcp 子文档；MCP 路径删除只删登记，其余清理类按「盘面清理在前，登记提交在后」及原子写规则 |
| 问题条目删除 | 复用各条目删除命令 | 同 | 删除按类型语义处理（见各子文档） |

环境重定向（`CODEX_HOME`/`CLAUDE_CONFIG_DIR`/`GROK_HOME`/`PI_CODING_AGENT_DIR`/`DSH_HOME`/`HERMES_HOME` 等）：每次域调用按当前进程环境读取（不缓存），UI 不自行拼路径；预设/巡检结果由业务域解析后的真实路径回显。

## 6. 错误、空态与边界

- 整页读取错误：展示区顶部错误条常驻，带重试；重试中禁用按钮并显示重试中语义；成功后清除。
- 无配置数据：两个顶层页仍可进入，各自展示空态/新增入口。
- 配置有问题条目：见 §4；严格操作在页面/弹窗中显示域错误并保持原状态可重试。
- 写操作失败：表单/字段错误与 LoadError 原位保留；操作结果类错误走应用内通知（常驻手动关闭），不关闭弹窗、不清空已填内容；重试幂等（删除/写盘按域语义）。
- 写操作成功：背景重读 workspace state；面板数据/卡片/矩阵/对象行变化即反馈，不追加成功提示。
- 刷新与动作并发：runningAction 时刷新禁用；刷新期间不发起其他整页动作；活动面板重挂后旧面板的请求回调/计时器必须失效（scope/代数丢弃）。
- 离开当前顶层页：页面卸载/scope 销毁，在途请求与动作回调结果丢弃；再次进入重新加载初始状态（见 app-shell）。

## 7. 无障碍与键盘

- 页面动作按钮有可访问名称，禁用时有原因说明（tooltip 或标签）；刷新按钮禁用时传达原因（进行中/有操作在跑）。
- 表格式条目行：整行可点击打开对应编辑弹窗，标题是可聚焦按钮（`RoleButton` + 可访问 `Label`，如「编辑来源：<标题>」「编辑技能路径：<name>」「编辑 MCP 服务：<name>」「编辑 MCP 路径：<name>」），键盘可聚焦并触发；业务动作按钮（管理关联/管理技能/查看技能）保留可访问名称且不触发整行编辑；页头返回按钮 `shared.BackButton` 可聚焦并有可访问名称。
- 问题条目行的删除按钮可聚焦并有清晰名称（如「删除问题条目：<名字>」或等价）；错误原因文本读屏可达；整页错误条重试按钮有名称。
- 弹窗/确认框遵循 shared-ui 焦点/ Esc/遮罩/返回焦点契约。
- 仅图标按钮必须有 `Label`；不依赖颜色单独表达状态（状态徽标同时有文字，如错误/成功/已取消等）。

## 8. 测试与验收

- 旧测试对应：`useWorkspaceState.test.ts`、`useWorkspaceAction.test.ts`、`configProblems.test.ts`、`useProjectPathPresets.test.ts`（部分）等；逐项登记在覆盖矩阵。
- BDD：[bdd-workspace](../context/bdd-workspace.md) 场景 WS-01…WS-09（顶层页首载/独立加载、刷新保持子页、动作锁/失败落点、问题条目展示/删除、离开页面丢弃、环境路径）。Skills/MCP 场景用子文档 BDD。
- 域测试保留：`internal/workspace/config_document_test.go`、`workspace_test.go` 等关于按条目解析、严格入口、问题条目删除、删除先后顺序的断言。
- UI 测试断言：Skills/MCP 顶层页根 `skills-page` / `mcp-page`，不存在 `workspace-page` / `workspace-tabs`；页头动作区位于单一 `page-header` 内且首页/来源子页动作分配正确，来源子页带统一 `BackButton`（`skills-sources-back` / `mcp-servers-back`）；首页与子页各为单张全宽表格式列表（`skills-paths-table*` / `skills-sources-table*` / `mcp-paths-table*` / `mcp-servers-table*`），表头列对齐、行间 hairline、无卡片表面（`source-card-*` / `skill-path-card-*` / `mcp-card-*` / `mcp-path-card-*` 为表格行）；进入/返回子页不重新读取工作区状态、刷新保持子页、切换顶层模式回首页。

## 9. 重设计自由与已知旧缺陷

- 页头/动作区/展示区的具体间距、按钮排列、表格行 hover 细节可按 `ui-design-language.md` 调整；但两页顶层化、无配置与分发包装层与 tab、首页只放路径、来源/服务独立子页、表格式条目列表与统一页头返回/进入样式是固定信息架构。
- 旧实现 `Workspace.vue` 通过 Teleport 把面板动作挂到页头下方；NSGo 直接将动作区集成进单一页头右侧（动作与刷新同一行，不再有色带/第二道顶栏），动作仍在对应顶层页可见且不越权混域。
- 旧 `Workspace.vue` 的 tab 本地状态“离开再回来保持上次选择”的注释与实际卸载重建存在偏差；新顶层页模型下该问题消失：每次进入顶层页重新挂载并加载，并默认回到首页。
