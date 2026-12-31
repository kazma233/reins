# 共享界面与交互约定（shared UI）

- 功能域：`internal/ui/shared`（共享组件、主题、控制器、格式化）
- 历史参考（旧 Wails/Vue 前端已于 2026-12-24 删除，仅作背景）：`frontend/src/shared/ui/**`、`frontend/src/shared/lib/**`、`frontend/src/styles.css`、`docs/decisions/2026-10-08-inline-feedback-over-toast.md`、`2026-12-22-dialog-stack-order.md`、`2026-08-18-dialog-ownership-in-panels.md`、`2026-11-19-app-page-header.md`、`2026-12-12-latest-wins-fetch-module.md`、`docs/context/ui-design-language.md`
- BDD：[bdd-shared-ui](../context/bdd-shared-ui.md)
- 设计参考：`better-ui` 技能 + [ui-design-language](../context/ui-design-language.md)（视觉可重设计，以下行为契约必须保留）

## 1. 总则

### 1.1 反馈语义与临时信息清理

| 语义 | 表达方式 | 落点 |
|---|---|---|
| 字段校验失败 / 表单字段错误 | 字段下方常驻红字，用户改动该字段即清空；提交时一次算出全部字段错误 | `FieldError`（或共享等价组件） |
| 区域加载/预览失败 | 出错区域原位错误条 + 重试按钮 | `LoadError` |
| 写操作成功（页面状态可表达） | 不弹提示；目标对象/列表/矩阵/弹窗关闭状态即反馈 | — |
| 加载中 | 优先用触发按钮 Busy、行/单元格/区域占位、骨架、进度条等关联元素表达；不另放状态条或“已用时” | 关联元素 |
| 操作结果错误（同步/应用/删除/导入/更新/清缓存等） | 应用内通知，常驻直到手动关闭 | 全局通知浮层 |
| 警告（思考等级降档、同步预演/执行 warnings、后台刷新失败等） | 应用内通知，按错误处理常驻直到手动关闭 | 全局通知浮层 |
| 其他无法归属的临时通知（如来源更新成功/汇总） | 应用内通知，展示 3 秒后自动消失 | 全局通知浮层 |
| 逐对象/批量失败 | 汇总为应用内错误通知（常驻手动关闭）；成功由刷新后的对象/矩阵/列表状态表达 | 全局通知浮层 |

- 不预留在各类界面固定展示临时信息的槽位（列表行结果徽标、底部结果栏、弹窗底部错误/结果位、逐对象结果标记、批量结果列表等）；本地字段/加载错误与阻断原因不属于临时结果位，继续原位保留。
- 不因成功而额外提示；需要用户复核但无法由页面状态表达的结果走应用内通知。
- 错误文案语义要求：写清“发生了什么 + 当前可做什么”；业务域既有中文错误文案保持逐字契约，不随意改写。
- 自动加载类交互（如会话列表滚到底加载更多）在错误未清除前停止自动重试；重试只能用户显式触发或下一次成功清空。

### 1.2 弹窗归属与层级

- 弹窗状态与渲染归属各业务面板/功能域（不集中上提到壳层）；共享封装只提供一致行为。
- 同一时刻可叠多个弹窗（嵌套流程，如应用到工具选择 → 应用弹窗、MCP 同步 → 预演确认、编辑 → 删除确认需先关编辑再开确认）；叠放顺序按打开先后决定，后打开在更上层；**Esc 只关闭最上层可关闭弹窗**，下层保持；关闭顶层后下层可继续操作。NSGo 用 `ui.Dialog`/`ui.AlertDialog`/`base.Dialog` 或薄封装实现；必须验证 NSGo 模态栈天然满足并按 BDD 覆盖，不自行实现 z-index/DOM 叠放。
- 焦点：打开弹窗时焦点进入弹窗（优先带 `data-autofocus`/autofocus 语义的控件，否则弹窗自身/第一个可聚焦控件）；Tab/Shift+Tab 焦点在弹窗内循环不逃逸；焦点意外落到弹窗外时拉回；关闭后焦点回到打开前的控件（若仍存在）。NSGo 组件自带焦点管理时须验证覆盖这些行为；不支持的部分由薄封装补齐。
- 背景/关闭按钮：默认点关闭按钮或 Esc 关闭（dismissible 时）；点击遮罩关闭必须“按下与松开都发生在遮罩上”（从弹窗内按下拖到遮罩松开不关闭）；`dismissible=false`（或等价）时遮罩/Esc 不关闭；`closeDisabled`（loading）时关闭按钮、确认、取消均禁用且忽略关闭请求。
- 滚动：弹窗内容在唯一内部滚动区滚动（头部/底部动作固定或等价布局），多弹窗时页面背景滚动锁住（引用计数式：首个打开锁、最后一个关闭解锁）；弹窗内滚动不把滚动穿透给背景；自带内部滚动面的业务布局可接管高度分配，但同样不能穿透。
- 可访问性：根节点暴露 dialog/alertdialog 角色；标题关联 `aria-labelledby`，有描述时 `aria-describedby`；关闭按钮有名称（「关闭弹窗」语义）；确认弹窗标题与说明可被读屏朗读。
- 视觉外壳（自定义 `shared.Dialog`）：外框使用 NSGo Surface + 16pt 同心圆角 + 语义边框与 dialog 阴影；内部为三段式——header 色带（eyebrow、标题、右侧关闭/自定义 action）、唯一可滚动的 body（说明与内容同区、统一内边距、高度夹取）与 footer 色带（动作右对齐）。header/footer 色带沿用浅色 `Inset`/深色 `Raised` + `Line` hairline，内层圆角 15（16 - 1px 边框）；body 内容在滚动区内滚动，头部/底部固定。宽度预设与窗口夹取、焦点陷阱、Esc/遮罩、叠放、busy 禁关与可访问 label/description 仍由 NSGo 模态层与 `shared.Dialog` 契约承担。弹窗打开期间内容/忙碌态/窗口尺寸变化只更新对应绑定，不得重挂弹窗节点或重播入场动画；busy 通过关闭按钮禁用与关闭请求拦截（Esc/遮罩/关闭按钮）实现，不靠重建模态节点。
- 弹窗重设计允许改布局/控件；不允许改上述打开/关闭/焦点/叠放/loading/Esc 语义。

### 1.3 主题与视觉打磨（重设计参考）

- 当前直接使用 NSGo 默认主题与系统浅/深色（不设自定义 `core.Theme` palette）；组件只用 NSGo 语义 token（`ui.ColorsOf(cx)` 颜色角色、`ui.Type*` 排版、`ui.TintsOf`/`ui.Radius*`/`ui.CardStyle`），不写死颜色 hex。详见 `docs/context/ui-design-language.md` 当前实现口径。
- `internal/ui/shared` 保留自定义组件层：`Card`/`SectionCard`/`Panel` 统一三段式表面与 header/footer 色带（浅色 `Inset`、深色 `Raised` + `Line` hairline；弹窗内卡片可用 `Flat`/`FlatCard` 只留 Surface + Border、不叠提层阴影），`Section` 组织页面级分组，`Inset` 承载局部下沉信息井，`FormGroup` 把弹窗表单按标题分组并以双列/整行网格排布短/长字段，`EmptyStateFill` 用于占满剩余区域的居中空态；`Tooltip` 是自定义可交互气泡（复用 NSGo 核心 hint hooks，支持悬停/聚焦、指针移入气泡保持、延迟收起、视口翻转/夹取、禁用触发提示与 Esc 先关提示再关弹窗，替换旧 `ui.Tooltip`，浮层阴影取 NSGo `Menu()` 提层阴影）；`Dialog` 是自定义三段式模态外壳（header 色带 + 单一滚动 body + footer 色带，16/15 同心圆角、Surface/语义边框/NSGo dialog 阴影，模态焦点/Esc/叠放/busy 由 `base.Dialog` 承担）；`PageHeader`/`Field`/`NumberField`/`SecretInput`/`LoadErrorBox`/`ResultBadge`/`InfoTip`/`ConfirmDialog`/`MultiSelect` 提供共享薄封装；`NumberField` 包装 NSGo `base.NumberInput`（支持 nil 空值、Min/Max/Step/吸附、字段错误布局），`Field` 包装 `ui.Input`；Checkbox 与 Select 使用 NSGo 原生 `ui`/`base` 控件，MultiSelect 由 `shared.MultiSelect` 组合 `ui.Popover` + `ui.Checkbox`（options 顺序摘要、summary/label 回退、disabled 态、options 顺序回写）。`shared` 控制器（`LatestWins`/`PagedMachine`/`LoadElapsed`/`Debouncer`/`Guard`）统一承载单发取数、分页列表、加载耗时、防抖与过期丢弃。卡片、弹窗与区组必须靠表面、色带、hairline 和间距明确分开，不允许把控件裸平铺成一堆；卡片表面使用透明 1px 边框 + better-ui 分层透明黑白 alpha 阴影环（浅色 6/6/4%，深色白 8% ring），弹窗内 `FlatCard` 保留结构边框但不叠阴影；行为与可访问性语义保持本文件与 BDD 约定。
- `better-ui` 原则作为实现打磨（不作为功能验收像素对照）：同心圆角、光学对齐、阴影只表达提层而结构用 hairline、图片 1px 透明边线、hover 仅悬停设备、弹层滚动不透传、图标单一 Lucide 库/轮廓默认/填充表示激活/`currentColor`、图标线宽随字重、disabled 图标按钮仍能触发原因提示（`ErrorTip` 可包在 wrapper/等效方式上）、`better-accessibility`/`better-typography`/`better-motion`/`better-colors` 各自域内要求。
- 焦点环统一 2px 语义 focusRing；按下回缩 0.96 仅在系统不要求减少动效时生效；高频交互不加动效。

## 2. 共享组件行为契约

> 以下组件在 NSGo 侧可用 `ui.*`/`base.*` 原生控件替代或薄封装；保留列出的输入/输出/可访问性/校验/状态行为。视觉与内部结构可重新设计。

### 2.1 PageHeader

- Props：`title`、`meta?`（页面数据口径描述）、右侧控件区（NSGo 子节点/参数而非插槽，布局可改）。
- 六个顶层页（Skills、MCP、模型配置、历史会话、会话统计、关于）使用统一页头语义；标题与左侧模式名一致；`meta` 描述数据口径/用途（可重写文案但语义保留：Skills 说明技能来源与落点互不绑定；MCP 说明集中管理 MCP 服务并收敛进各条 MCP 路径；providers 说明集中管理聚合提供商并应用到各工具；sessions 说明读取各工具本地会话目录；usage 说明按会话消耗事件实际时间统计）。
- 页头右侧放页面级控件（刷新、搜索、进入子页、工具配置入口等）；Skills/MCP 的页面动作区集中在单一 `PageHeader` 右侧，不另设第二道动作栏，展示区为单张全宽表格；返回控件统一走 `shared.BackButton`（仅图标 Ghost 按钮，ArrowLeft，无可见文字；可访问名称/Tooltip 为「返回 …」）放在 `PageHeaderWithBack` 左侧返回槽，不另设独立返回栏（见 2026-12-26 决策）。
- 布局（左标题 + 右控件；窄窗换行；顶部吸顶；分隔线）可重设计；标题/描述/控件在 1200 宽度下都可见可操作。

### 2.2 Card

- 结构语义：可选 header（标题/主区 + 右侧 `ext` 操作）、可选 `headerMeta` 次行（如来源地址副标题/说明）、内容区、可选 footer/actions。
- **可编辑卡片交互约定**（workspace 来源/技能路径/MCP 卡片、providers 卡片共用）：
  - 整卡（行头与详情区）可点击打开编辑弹窗；hover/active 高亮整卡表面（不再把行头/详情拆成两块独立高亮），标题保留键盘焦点环；卡片上不放独立「编辑」「删除」按钮；标题是真实可聚焦按钮（带「编辑…：<标题>」语义的无障碍名称），键盘/读屏与鼠标走同一入口，仅保留焦点环与禁用态，不叠加独立 hover/active 背景（避免整行高亮内二次高亮）；整卡点击与标题按钮不能重复触发两次（动作按钮阻止冒泡/等效事件隔离）。
  - 卡片只保留业务动作（如来源行的管理关联、技能路径卡片的查看/管理技能、MCP 卡片的同步/应用等）；业务动作按钮不误触发卡片编辑；loading/禁用时不能打开。
  - 删除入口放在对应编辑弹窗的底部（危险色描边语义），点击先关闭编辑弹窗再打开删除确认；创建形态不显示删除按钮。
- 卡片级错误落点：卡片内区域加载失败用 LoadError；操作结果错误/警告走应用内通知，不在卡片内预留结果位；不能挤动动作按钮位置（结果出现/消失不推动按钮布局）。
- 卡片标题/元信息/动作区/内容布局可完全重设计。视觉由共享组件层承载：`SectionCard` 提供标题/说明/右侧动作的 header 色带、body 内容区与 footer 色带；`Card` 是无 header 的标准卡片表面；`Panel` 是填充高度、列头色带 + 独立滚动内容的列/分区容器（用于仍有整块分区语义的页面，不用于 Skills/MCP 列表列）；Skills/MCP 四个条目列表与 Providers 一致使用无卡片表面的全宽表格式行（共享 `GridTracks` 列模板、单行表头、hairline 行分隔、整行 hover/active 与点击编辑、标题可聚焦按钮、操作列右对齐、问题条目为同表紧凑错误行），页面顶部只有 `PageHeader` 与其下方的单张表格；`Inset` 承载下沉信息井；`Flat`/`FlatCard` 供弹窗内卡片去掉提层阴影。卡片外表面使用 NSGo Surface + 语义 Border + 轻微提层阴影，header/footer 使用语义色带（浅色 Inset / 深色 Raised）与 Line hairline，禁止把页面控件平铺成无分组的一堆；长路径等机器值单行尾省略并保留完整值 Tooltip；同时不改变卡片的点击/标题可访问/删除入口/结果落点行为。

### 2.3 Input / SecretInput

- Input：受控文本/数字输入；可空数字字段空串保持为空（不自动变成 0），解析失败保留输入原文，由字段校验提示（例如 providers 数字字段、MCP timeout 等各自文档）；支持 `disabled`、`placeholder`、可访问 label；尺寸 `md`(36) / `sm`(28) 是设计口径（可调但需一致）；改动即清除该字段错误；校验失败时字段带无效状态与错误关联。
- SecretInput（API Key 等密钥）：
  - 默认遮蔽显示（password/masked）；眼睛切换按钮临时显示明文，再次点击遮蔽；不改变值；切换经 `Input.MaskedFunc` 原地更新遮蔽态，不重建输入框（焦点与光标保持）；
  - 切换按钮有可访问名称（显示密钥/隐藏密钥，按下态语义）；
  - 禁用时切换按钮也禁用；关闭自动填充/自动完成；
  - 编辑时若不修改密钥应保留原值，不把占位当新值提交；`SecretInput` 仅负责编辑表单的输入遮蔽/显示切换（具体 providers 文档）。
  - 重新挂载/关闭弹窗后恢复遮蔽，不记忆“显示”状态。

### 2.4 Select

- 选项：`value` + `label`，可 `disabled`；placeholder 存在时作为禁用的空值选项；选中值受控；`disabled` 整体不可交互。
- 可访问名称/标签；空间不足时选项长文本有 title/tooltip 可读（可重设计为 NSGo Select 的 tooltip/截断）。
- 交互用 NSGo `ui.Select` 或等价；键盘/点击选择、弹层翻转、Esc/外点关闭沿用 NSGo 行为；选中后触发变更回调。业务方负责保证当前值合法/重置失效选项（见 usage/workspace）。
- 支持搜索/可选项多的场景用 NSGo `ui.Select` 的 `Searchable` 增强：打开时显示搜索框按 label 过滤选项，无匹配显示空态文案（业务方提供中文 placeholder/空态）；选项多且长（模型列表、工具默认模型）默认启用。

### 2.5 MultiSelect

- 触发区摘要：显示已选选项（按 options 顺序，而非点击顺序）的 `summary ?? label`，用 ` / ` 连接；无选中显示 placeholder（默认「未设置」）；为空值/禁用时有禁用态。
- 点击触发区展开面板，面板内为勾选列表（Checkbox 语义）；勾选立即写入选择集合并保持 options 顺序；disabled 时不可打开/勾选。
- 关闭：点击面板外关闭（点击面板内不关）；共享实现为 `shared.MultiSelect`（`ui.Popover` + `ui.Checkbox` 列表）；面板下方空间不足时由 NSGo 弹层翻转或限制高度内部滚动；滚动/窗口尺寸变化不导致面板与触发区错位（NSGo 原生 popover 默认关闭或重定位均可，行为需合理且可访问）。
- 可选场景（tool config 过滤/多选等）使用此语义。

### 2.6 Checkbox 与 SelectAllCheckbox

- Checkbox：受控 checked、disabled、可带标签文本或 aria-label；点击/Space 切换并触发回调；标签与复选控件正确关联。
- SelectAllCheckbox（矩阵行/列头等批量勾选）：三态 `checked` / `indeterminate`（部分选中）/ `disabled`、`label` 同时作 aria-label 与 title；部分选中后点击语义由调用方决定（矩阵默认“全选当前集合”/清空规则见 MCP 文档）；视觉可用 NSGo `ui.Checkbox`（支持混合态）或 `base.Checkbox` 实现，必须暴露 indeterminate 状态给读屏/测试。
- 模型能力等三态选择使用独立的三态语义（未设置/支持/不支持），不要与“部分选中”混淆（见 providers 文档）。

### 2.7 Tooltip / InfoTip / ResultBadge

- Tooltip（通用提示）：
  - hover（指针悬停）与键盘聚焦都可显示；指针离开或失焦后延迟约 120ms 收起，允许指针移入气泡继续阅读（WCAG 1.4.13 可悬停）；点击/滚动/窗口 resize 可收起以免错位；
  - 当提示打开时按 Esc 先收起提示，不再同时关闭外层弹窗（需要停止事件传播/等价优先级）；再次 Esc 才关闭弹窗；
  - 气泡宽度受限且长文本换行；禁用按钮的包装层也能触发原因提示（disabled 控件无法点击但提示可读，必要时改用 Tooltip 包裹可聚焦 wrapper/等效）；
  - 气泡不拦截交互除非允许移入阅读；提示不是精确功能必需元素但用于传递禁用原因/字段说明/校验信息时，必须保证可通过键盘/读屏（aria-label/描述）或就地文本获得同等信息。
  - NSGo 可优先使用 `ui.Tooltip`；若其交互/关闭优先级/禁用原因提示与上述不一致，可薄封装/`ui.Popover` 受控实现。
- InfoTip：14px info 图标语义；触发显示 tip；图标本身可聚焦并带可访问名称（「说明：<tip>」）；点击图标不触发外层卡片编辑/按钮动作（阻止冒泡/等效）；支持 placement/align 语义但最终按 NSGo 自动翻转。静态字段/区块说明优先用 InfoTip，动态结果不要在 InfoTip 里。
- ResultBadge：保留为共享组件，但生产界面不再使用；操作结果改走应用内通知，不在列表/卡片/弹窗内预留结果徽标位。组件本身保持 tone `success`/`danger`、message 放 tooltip 且 `role=status`、`aria-label=message`、可聚焦与图标/颜色双重语义。

### 2.8 FieldError / LoadError / 其他状态组件

- FieldError：`message` 为空/null 不渲染；渲染时 `role=alert`；调用方提供 id 并与输入控件 `aria-describedby`/`aria-invalid` 配对；字段改动/下次提交时按业务清除。
- LoadError：`message`、`retrying`、`retryLabel`（默认「重试」）；红色错误样式 + 重试按钮；`retrying=true` 时按钮禁用并显示「重试中…」；`role=alert`；重试由调用方触发（不自动重试）。
- 空态/骨架/加载态：整页空态与卡片内空态区分（占满剩余区域的列表/整页空态用 `EmptyStateFill` 垂直水平居中，紧凑容器内用 `EmptyState`）；加载显示骨架或等价弱化；错误不得显示为空态；按钮忙碌态禁用并保留宽度（`BusyButtonMinWidth` 预留 spinner+Busy 标签宽度，语义如「保存中… / 应用中… / 同步中… / 重试中… / 清空中…」）；卡片/面板可暴露忙碌态。加载中优先在触发按钮、关联行/单元格/内容区展示 Busy、占位或骨架；不在工作区面板、会话列表顶部等额外位置放置“正在检查状态...”或“已用时”临时提示条；加载失败使用 LoadError（含重试）。
- 吸顶工具栏（dialog 内搜索/过滤/动作条）：滚动时保持可达；是否加阴影/背景可重设计（原 `sticky-shadow` 指令只是视觉增强，不构成功能契约）。

### 2.9 应用内通知（Notifier）

- `shared.Notifier` 基于 NSGo `base/toast`（`Manager`/`Stack`/`Toast`）自建通知卡片与浮层，由根壳（`app.Root`）创建一个实例并传入各 feature；feature 单独测试时可自建并在页面内挂载唯一通知浮层，生产环境只由根壳挂载一次。浮层位于窗口右下角，TestID `app-notifications`，并通过 NSGo `core.Overlay{Topmost: true}` 始终位于所有 Modal/弹窗之上（不被弹窗遮挡、关闭按钮可点击）；每条通知有独立 ID/TestID 与关闭按钮（Label「关闭通知」）。
- 语义与生命周期：
  - 宽度/高度：通知卡片最大宽度 520pt（随窗口收缩，`MaxWidth: 100%`）；正文（标题 + 描述）区域最大高度 220pt，超出后在卡片内纵向滚动，卡片高度不随内容无限撑高；
  - `Error(id, message)`：错误样式，标题「错误」+ message 描述，常驻，必须手动关闭（关闭按钮/Esc/滑动）或同 ID 替换；
  - `Warning(id, message)`：警告样式，标题「警告」+ message 描述，常驻，按错误处理手动关闭；
  - `Info(id, message)` / `Success(id, message)`：信息/成功样式，标题为 message，展示 3 秒后自动消失；同 ID 重复触发会替换旧通知并重新计时。
- 生命周期补充：预览/后台重读产生的 warnings 跟随数据状态——预览或数据变空、弹窗关闭时 `Dismiss` 对应同 ID 通知，文本未变不重复触发（后台静默重读不会把用户已关闭的同文本警告弹回来）；确认阶段域入口返回的 `ProviderMutationResult.Warnings` 与预览 warnings 合并去重后发通知。操作结果类警告（工具默认保存 warnings 等）按常驻手动关闭处理。
- 应用内通知承载无法由页面状态或关联加载元素表达的操作结果错误/警告与兜底临时信息，以及路径/来源弹窗中的预设/格式加载失败与目录/文件选择失败（见 workspace-skills/mcp 文档）；不用于重复成功提示，不替代字段校验错误、表单字段错误、页面级 LoadError 与阻断原因。
- 无障碍：所有通知（错误/警告/普通）均为 alert 语义，文本可被读屏读取；每条通知有独立 TestID 与关闭按钮（Label「关闭通知」）；通知关闭后不残留布局占位（浮层不参与页面布局）。

## 3. 共享控制器与工具行为

### 3.1 错误提取（extractErrorMessage）

- 入参 error 与 fallback：
  1. Error 实例且 message 非空 → message；
  2. 非空字符串（trim 后非空）→ 原字符串；
  3. 对象且 `message` 为非空字符串 → 该 message；
  4. 对象可 JSON 序列化且非 `{}` → 格式化 JSON 文本（仅旧 ES 对象容错；Go 侧 domain 入口返回 error 时取 `err.Error()` 优先）；
  5. 否则 `String(error).trim()` 非空 → 该字符串；
  6. 否则 fallback。
- Go 侧实现：`error.Error()` 非空取之，空/未知名 fallback；域错误文案不改写（保持现有测试逐字断言）。`fallback` 由调用方按场景提供（旧默认如「读取配置失败。」「操作失败。」「加载失败。」等，保留各域文档中的默认文案语义）。

### 3.2 latest-wins（单发取数状态机）

接口（Go 侧控制器/结构体等价）：`run(fetch, apply, failureText, isCurrent?, onFailed?)`、`invalidate()`；暴露 `loading`、`error` 状态信号。

行为（旧 `latest-wins.test.ts` 7 条断言迁 Go 单测）：

1. `run` 开始：取得新请求号、置 loading=true、清 error；完成仅最新请求才 `apply`，然后仅最新清 loading；成功 path error 保持清空。
2. 发起新请求后，旧请求成功结果丢弃、旧请求失败错误/onFailed 丢弃；旧请求 finally 不得清 loading（loading 归最新请求所有）；直到最新请求完成才清。
3. 失败：仅最新请求写 `error = extractErrorMessage(err, failureText)` 并调 `onFailed`；`isCurrent` 额外过期判定（输入快照/选择 key/离场标记）不满足时结果、错误、onFailed 全部丢弃（即使令牌最新），但 loading 仍由 finally 按令牌规则清除。
4. `invalidate()`：作废在途请求（请求号递增）并立即复位 loading=false、error=null；在途结果迟到静默丢弃、不改 loading。
5. 单发加载的调用点（旧 7 处）：ProviderApplyDialog、ProviderSyncDialog、ModelsDevCompleteDialog、SessionWorkspace 详情、SessionDetail 子代理弹窗、SkillPathManageDialog、SkillsPanel（错误文案/落点各自文档）；`useSourceAssociatedPreview` 的多段管线使用 token guard（见下）而非 latest-wins 单发。
6. `run` 启动即清上一条错误（旧 SkillsPanel 成功才清的差异按多数派统一）；ModelsDevComplete 命中 exact-match 后不手写停留在 loading 状态（由结果驱动空态，见 providers 文档）。

### 3.3 request guard / key guard

- `RequestGuard`：`next()` 递增并返回新请求号；`isLatest(id)` 判定；`invalidate()` 递增使所有在途失效。用于多段管线（来源关联预演等）的外部过期判定。
- `KeyGuard<T>`：`capture()` 读取当前身份 key；`isCurrent(key)` 判断身份是否未变（用于按选择会话/工具等 key 判过期）。
- Go 侧实现为可复用控制器/helper；竞态使用 engine goroutine 单线程语义 + worker 结果消息检查 token，不需要锁（或由拥有者同步）。

### 3.4 paged list（分页列表状态机）

接口/状态：`loading`、`loadingMore`、`nextOffset`、`hasMore`、`canLoadMore`、`resultKey`；操作 `replace()`、`prime()`、`loadMore()`、`reset()`、`invalidate()`、`currentRequestKey()`、`takeover()`。

行为（旧 `createPagedList.test.ts` 24 条断言迁 Go 控制器测试）：

- 请求身份 key = `requestKey() + "::" + version`；`requestKey()` 为 null（无会话/无来源）时不可加载：`loadMore` 不发请求，`replace` no-op；`prime()` 置 offset=0、hasMore=true 进入就绪态（懒加载页首次 `loadMore` 按首屏处理）。
- 门控：`canLoadMore = nextOffset != nil && hasMore && !loading && !loadingMore`；加载中/无更多/未就绪不放行追加。
- `loadMore`：若 offset==0 且 `isEmpty()` 为真按 `replace` 模式，否则 `append`；`replace` 强制替换模式并 version++（作废在途追加流，追加流 finally 因 key 失配不复位 loading；接管加载位 loading=true、loadingMore=false）。
- 成功（key 仍匹配）：`apply(result, mode)`、`nextOffset = result.nextOffset`、`hasMore = result.hasMore`、`resultKey = requestKey`；失配静默丢弃。
- 失败（key 仍匹配）：`onError(error, mode)`（首屏 replace / 追加 append 分错误区）；失配不写错误；finally 仅 key 匹配时清 loading/loadingMore（追加旧流不得清新 load 位）。
- `replace()`：version++ 后从 offset 0 全量替换（用于来源/筛选/重试/刷新）；作废在途追加；成功后更新 resultKey（调用方可据此重置滚动位置）。
- `reset()`：version++、loading/loadingMore=false、nextOffset=null、hasMore=false，回到未就绪；在途结果丢弃。
- `invalidate()`：仅 version++（不改进度/loading），供外部 stale 检查（`currentRequestKey()`）。
- `takeover()`：用于列表刷新等带旁路数据的接管式操作：invalidate 后返回 `{key,isStale,begin,commit,settle}`；`begin` 置 loading、loadingMore=false；`commit` 仅在 key 非空且未 stale 时按 replace 记账（apply/nextOffset/hasMore/resultKey）；`settle` 仅未 stale 清 loading；stale 时均 no-op。
- 空/错误/加载/分区的具体展示由 sessions 功能说明定义（首屏错误常驻列表区，追加错误常驻列表底部，不自动重试直到清除/下一次成功）。

### 3.5 load elapsed（加载耗时）

- 通用控制器 `LoadElapsed` 保留在共享层（起表/100ms/1 位小数/停止定格/重新激活归零/scope 清理行为由单测覆盖），但当前生产界面不再展示“已用时”文字；加载态由关联元素、骨架或进度条承担。

### 3.6 format 与格式化

- `formatTokenCount`：绝对值 ≥ 1,000,000 → 保留 1 位小数 + `M`（如 2916352→`2.9M`）；≥ 1,000 → 1 位小数 + `k`（636783→`636.8k`）；否则原整数（18→`18`）。负数按绝对值阈值，保留 `-` 号。
- `formatTimestamp`：null/0/空 → `未知`；否则按 zh-CN 本地时区的 medium 日期 + short 时间展示（实现用 Go 本地时区格式化，具体格式可微调但需可读且保持无值时「未知」；旧无单测）。用于来源上次拉取时间、会话概览/消息/事件时间等。
- 精确 token 数字（如详情/统计指标）用带千分位的 zh-CN 数字格式（旧 `toLocaleString("zh-CN")` 语义）；百分比/缓存命中率等展示口径见 sessions/usage 功能文档。
- `joinClasses` 为 Vue 样式细节，不迁移；`agent-labels.ts` 生成物退役，产品名/别名直接从 `internal/agents` 读取；`sticky-shadow`、`popover-position.ts`、`tooltip-position.ts`、`infinite-scroll.ts` 的 DOM/定位实现由 NSGo 弹层/列表/主题能力替代，不再迁移为 Go 工具函数（功能行为由 BDD 验收）。

### 3.7 列表滚动与无限加载（行为约定）

- 旧会话列表/详情滚动加载阈值：距底部 ≤240px 触发加载更多；内容短于视口时（列表挂载与数据/加载态变化后）自动补拉直到可滚动或 hasMore=false；请求门为 `canLoadMore`（加载中/无更多/无身份不发）。
- 错误未清除前停止自动补拉（见 §1.1）。NSGo 侧优先 `core.List{OnLoadMore, ...}` 与 `core.Scroll{OnScroll}`/`Ref`，不手工绑定 DOM 事件；自动补拉按 NSGo 列表实际布局事件实现并由 BDD 验证。
- 滚动位置保留：会话列表与详情切模式/切来源等场景按 sessions/app-shell 文档。
- 吸顶/工具栏阴影等视觉细节不迁移为功能。

## 4. 域入口调用与持久化

共享层不直接调用业务域；只提供 UI/控制器/格式化/主题/文案。弹窗/卡片/输入/控制器不读写文件；业务影响全部经各域的 area 文档与域入口。

## 5. 测试与旧测试去向

- `latest-wins.test.ts`（7 条）→ Go 控制器单测（对应 BDD 可通过 UI 场景再次覆盖；至少纯逻辑直测保留）。
- `createPagedList.test.ts`（24 条）→ Go 分页控制器单测；sessions BDD 覆盖 UI 集成。
- `use-load-elapsed.test.ts`（4 条：起表/每 100ms/停止定格/再次启动重置 + scope 清理）→ Go 控制器单测/计时集成（用可推进时钟）。
- `format.test.ts`（formatTokenCount 3 例）→ Go 单测；`formatTimestamp` 补「未知」与本地格式化用例。
- `infinite-scroll.test.ts`（阈值 240 边界/自定义阈值）→ 迁移为分页/滚动行为规格（BDD 覆盖近底部加载），不再保留 `isNearBottom` DOM 测试；如保留纯计算函数可测但 NSGo 应优先原生 List 回调。
- `popover-position.test.ts`（翻转/限高/边界）与 `tooltip-position.test.ts`（贴边翻转/clamp/居中 clamp）→ DOM/JS 定位实现不迁移；其行为（弹层不裁切、贴近边缘翻转/限制高度、图表 tooltip 不越界）由 NSGo 原生弹层与 usage BDD/Canvas 交互测试验收；这两份测试在矩阵标记「改写为 NSGo 行为测试」。
- `MessageBlockContent.test.ts`（Markdown GFM 表格/删除线/任务列表、原始 HTML 转义、单换行换行、非文本块 pre）→ 迁 sessions 的 Markdown 渲染行为测试/BDD（见 sessions 文档）。
- `agent-labels.test.ts` → 退役（工具名直接取 `internal/agents`，清单测试守卫）。
- `request-guard.ts` 无独立测试，行为纳入 latest-wins/管线测试。
- `errors.ts` 无独立测试，建议补 Go 单测锁 fallback 语义。
- 旧 DOM 测试删除需在 `nsgo-parity-matrix.md` 记录对应行为与替代验收。

## 6. 重设计自由度

组件外观、尺寸（在主题约束内）、图标选择（同语义 Lucide）、是否采用 `ui.Dialog` 或 `base.Dialog`、列表虚拟化实现、提示气泡样式等可重设计；不要为了复刻旧 CSS 引入 DOM/JS 样式计算。任何对上述行为契约的变更（如默认文案、确认按钮位置、取消关闭规则、错误落点语义）必须更新功能文档、BDD 与（涉及产品决策）新决策记录。
