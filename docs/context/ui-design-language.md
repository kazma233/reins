# Reins 界面设计语言

2026-12-24 重写。Reins 是本地桌面开发者控制台，视觉目标是「安静的仪表台」：数据是主角，框架退后，安静、精密、工具感。本文吸收 [DESIGN.md](../../DESIGN.md)（Hugging Face 设计分析）中适合开发者工具的原则，但丢弃其营销站/社区站品牌表达；几何、表面、图标与状态的精确打磨以 `better-ui` 技能为准，并全部映射到 NSGo 原生语义 token 与控件。

本文件是**视觉与布局口径**；交互、错误文案、键盘/读屏、弹窗焦点与叠放等行为契约仍以 `docs/features/` 与 `docs/context/bdd-*.md` 为准。`better-ui` 只负责视觉打磨，不替代 `better-accessibility`、`better-layout`、`better-motion`、`better-typography`、`better-colors`。

## 1. 设计原则

1. **工具先于品牌**：界面像开发工具，不像官网。中性表面与细线承担结构，颜色只表达动作、选中与状态，不拿装饰/渐变制造层级。
2. **开发者密度**：信息密度接近代码宿主。PC 最小窗口 1200×800；页内用 4pt 基准间距、紧凑控件与列表卡片，不用营销页的大留白、大标题与整屏 hero。
3. **中性骨架 + 单一动作/选中强调**：中性 `Background/Surface/Inset/Raised/Line/Text/Muted` 构成绝大部分界面；`Accent` 只用于主按钮、选中态、链接与焦点；语义色只表达成功/警告/危险/信息。
4. **机器值可复制，人读文案克制**：路径、URL、模型 ID、Session ID、配置键、代码片段与表格机器值统一等宽（`ui.TypeCode`/Mono），其余用系统 UI 字体；长值单行/两行尾省略 + 完整 Tooltip。
5. **结构靠表面层级与 hairline，阴影只表达提层**：色带/Inset/Line 分组；卡片只保留极轻提层，弹窗内卡片不再浮起；浮层弹窗用 NSGo 弹窗/菜单阴影。禁止装饰渐变、光晕与重阴影。
6. **页面状态优先、应用内通知兜底**：页面或对象状态能表达的写操作结果不追加提示；字段/加载错误与阻断原因原位保留；加载态优先挂在关联元素上；操作结果类错误与警告走常驻手动关闭的应用内通知，其他兜底通知 3 秒；不在各类界面预留临时信息展示位（详见 DESIGN.md 与 [2026-12-27 决策](../decisions/2026-12-27-feedback-principles.md)）。

## 2. DESIGN.md 取舍分析（采用 / 改造 / 丢弃）

| DESIGN.md 项 | 判定 | Reins 口径 |
|---|---|---|
| 白底 + 冷灰中性量尺、「tool before brand」、开发者密度 | **采用原则** | 映射为 NSGo `Background/Surface/Inset/Raised/Line/Border/Text/Muted`；不照抄 hex 与 Tailwind 灰阶 |
| 卡片扁平、1px hairline 边框、极轻 level-1 阴影、重阴影只给浮层/hero | **改造采用** | 结构用语义表面 + `Line`/`Border` hairline；卡片仅保留轻微提层；弹窗内 `FlatCard` 无阴影；浮层用 NSGo `Menu()`/Dialog shadow。按 better-ui 用 1px 透明 border + 分层透明黑白 alpha 阴影环（浅色 6/6/4%，深色白 8% ring），不写死 hex |
| IBM Plex Mono 用于仓库名/硬件表/代码 | **改造采用** | 不引入外部字体；机器值、路径、ID、配置键、代码、表格数值/键名用 NSGo Mono/`ui.TypeCode` + tabular 数字；卡片标题与正文用系统无衬线字体 |
| Source Sans Pro 全套字体与 48/36/30/24 营销字号、900 价格字重 | **丢弃** | 使用 NSGo `TypeCaption/TypeBody/TypeLabel/TypeTitle/TypeHeading/TypeCode`（12/13/15/20 阶梯）；层级靠字重 400/500/600 与 `Text/Muted/Faint`，不靠巨大字号与外部字体 |
| 主按钮黑色、链接蓝色、PRO 粉绿黄渐变与光晕 | **丢弃字面色** | 继续遵守 NSGo 语义 token：`Accent` 是唯一动作/选中强调色，状态色只作语义；不引入黑/蓝/粉/绿/黄字面色、不给 CTA 做渐变与 halo |
| 深色 `hero-night` 卡片与 `enterprise-panel` 深色渐变块、每页一个 hero/深色面板 | **丢弃** | Reins 没有营销 hero；不使用整块深色展示面板；浅/深主题都跟随 NSGo 系统语义 token |
| 1280 容器、64px section、80px hero padding、405px footer、404 个组织 logo 等营销版式 | **丢弃** | 桌面常驻应用最小 1200×800；页头 + 内容区固定骨架；页内区块间距 16–24，卡片/组内 8–12，列表卡片间距 8–10 |
| 8px 工具控件/12px 卡片/25px hero/全圆胶囊按钮与导航 | **改造采用** | 使用 NSGo 圆角档：控件与 Inset 8、小标记 4、卡片 12、弹窗 16；`RadiusFull` 只给状态徽标、骨架、圆点/头像；页签/分段/动作按钮不做胶囊；嵌套表面遵循 `外 = 内 + padding + border` |
| 列表行 62px、tag chip 28px、过滤 sidebar 20px tab、8px 卡间距 | **改造采用** | 采用紧凑卡片/列表与 24–28px chips、8–10px 卡片间距；行高随内容，名称+状态占第一行，长描述另起整行；交互命中区域按 NSGo/accessibility 保持可点，不为视觉密度缩小到不可点 |
| 表单输入白底/1px 边框/清晰 label、inset 阴影 | **改造采用** | 用 NSGo `Field`/`FieldBorder`/`Border` + 2px `FocusRing`，不使用装饰性 inset 阴影；标签 600 字重，placeholder 不当 label；字段错误就地常驻、随输入清空 |
| 蓝色/琥珀/紫色 wash 分类胶囊、PRO 渐变徽标、count 黑底徽标 | **部分采用 / 丢弃装饰版** | 仅保留语义状态胶囊（success/warn/danger/info），用 NSGo `TintsOf` + 语义边 + 语义文字；丢弃营销分类色与多色 wash 装饰；状态不只靠颜色表达 |
| 黑色实心 active 过滤 tab、黑色 count badge | **丢弃** | 选中态统一 Accent tint + Accent 边框 + Accent/600 文字 + 实心点/勾选标记，不用实心强调色填充（除真正主 CTA）；选项统一 choice chip（配置格式等中大型组放 Inset 面板） |
| 搜索触发按钮 + 键盘快捷键 chip | **按需改造** | 常规输入用 NSGo `ui.Input`/`Field`；只有真实存在快捷键时才放 `kbd` 小胶囊，不添加装饰性 ⌘K 提示 |
| 定价页 blueprint grid、方角 tier column、硬件价格表、3D 方块 | **丢弃营销结构** | 只吸收表格/矩阵纪律：紧凑行高、对齐的等宽机器列、hairline、粘性表头、截断 + Tooltip；不引入网格背景与方角定价列 |
| 移动/平板断点、触控 40px 目标、营销折行 | **丢弃** | 桌面优先、最小 1200×800；窄/宽适配只保证窗口内不溢出与滚动，不按移动营销页设计；NSGo idiom 能力保留但非视觉目标 |
| hover/disabled/focus 状态 | **与 better-ui 合并** | hover 只在有悬停能力的指针生效；focus 2px `FocusRing` 清晰可见；disabled 降透明度并禁用按压；按压 0.96 仅在系统未要求减少动效时生效，高频交互不加动效 |

## 3. better-ui 的采用与边界

`better-ui` 的精确配方在 NSGo 中映射为 `core.Style`/`ui.*`，不引入 CSS 文件、CSS 变量或 WebView：

- **同心圆角**：`outerRadius = innerRadius + padding + borderWidth`。全出血色带按 `外圆角 - 1px 边框`（卡片 12→11，弹窗 16→15）；嵌套 Inset/控件用 `ui.RadiusInset`/`ui.RadiusControl`（8），小标记用 `ui.RadiusSmall`（4）；确有均匀 padding 的独立嵌套面按公式检查，padding 超过 24 或刻意不对称时按独立表面处理。当前实现要审计同级嵌套圆角是否相同。
- **光学对齐**：带前后图标的自定义按钮，图标侧 padding 比文字侧少约 2px；播放三角、星形等不对称 glyph 在 SVG/包装层微调；列表展开区、正文、徽标左缘按标题文字同轴而非容器左缘（见 §5）。
- **阴影表达提层，边框表达结构**：仅用于区分深度的边界改透明 1px border + 透明黑白 alpha 分层阴影环（浅色 `ui.Black(0.06/0.06/0.04)`，深色 `ui.White(0.08)` ring）；分隔线、表格线、选中态、表单输入仍保留真实 border；焦点环由 `ui.FocusRing(…)` 承担。透明 border 保证 forced-colors 下仍有边缘。不写十六进制/oklch 字面量，统一用 `ui.Black/White` 透明 alpha。
- **内容图片描边**：会话内 data URI 图片等真实内容图片加 1px 内缩 `outline` 感：浅色纯黑 10% alpha、深色纯白 10% alpha；不用调色板近黑、带色 neutral 或 Accent 描边；透明 logo/插画不加。
- **Hover 只给有悬停能力指针**：NSGo `ui.Hovered()` 与状态样式只在真实 hover 上报；不在触屏目标保留挂起选中态。
- **滚动不穿透**：弹窗/抽屉/弹层滚动区设置 NSGo 的 overscroll contain 等价物；若框架控件当前能力不足按缺口记录，不让滚动传给背景页面。
- **图标**：统一 `icons/lucide`，`currentColor`/`core.Icon` 继承语义色，不写死 `fill`/`stroke` hex；默认轮廓、填充只表示激活/选中态（若图标集提供成对形态）。描边随相邻文字字重：400→1.5px、500/600→2px、700 或强调独立图标→2.5px（渲染像素，24 网格缩放需补偿）；行内图标 1em–1.25em；图标按钮必须有可访问名称；RTL 只镜像方向性图标（返回/前进、导航 chevron、列表缩进），不镜像 logo、勾选、媒体播放。当前不做 RTL，但保留 NSGo `LayoutDirection` 空间。
- **动效边界**：转场/进入/退出/图标切换归 `better-motion`；高频 hover/页签不做动画；浮层只做必要 fade/pop；状态更新不得重挂弹窗重播入场动画（见 `shared.Dialog` 稳定挂载契约）。
- **验证**：无浏览器时逐项从代码核对状态（hover/pressed/selected/loading/empty/disabled）与浅/深语义；可运行 `nsgotest` 做几何/交互断言与隔离 HOME 截图；视觉验证缺口在报告中标注 Not verified，不伪造截图结论。

## 4. 色彩、排版与度量（NSGo 语义映射）

### 4.1 颜色角色

| 用途 | NSGo 语义角色 | 说明 |
|---|---|---|
| 页面画布 / 卡片表面 / 卡片内井 | `Background()` / `Surface()` / `Inset()`（深色结构带用 `Raised()`） | 层级靠 Surface/Inset/色带 + `Line` hairline，不靠阴影堆叠 |
| 结构线 / 控件边框 / 强调边框 | `Line()` / `Border()` / `Accent()` | 分隔与表格线用 `Line`；输入/二级按钮用 `Border`；选中/展开态用 `Accent` |
| 标题 / 正文 / 辅助 / 弱化 | `Text()` / `Text()`（正文）/ `Muted()` / `Faint()` | 层级首先靠字重与明度，不靠放大字号 |
| 动作与选中 | `Accent()` / `OnAccent()` / `AccentFill()`；tint 用 `ui.TintsOf(cx).Accent()` | 实心 Accent 仅主按钮/真正 CTA；选中态一律 tint + 描边 + Accent/600 文字 |
| 状态色 | `Up()` / `Warn()` / `Danger()` / `Info()` + `TintsOf(cx).Up/Warn/Danger/Info` | 徽标 = tint 底 + 对应语义边 + 语义字；错误/警告按钮用描边式；颜色不是唯一信号 |
| 代码/机器值 | `Code()` / `Text()` + `ui.TypeCode` | 代码井用 `Surface` + `Line` 边 + 圆角，不裸铺段落 |
| 焦点 / 浮层 | `ui.FocusRing(offset)`；`ui.FinOf(cx).Menu()` / `Dialog()` | 2px 焦点环；浮层阴影沿用 NSGo 提层配方的 alpha，不自定义 palette |
| 唯一数据色例外 | usage 图表 8 个来源固定色；工具品牌图标资产（`internal/agents/icons/*.svg`，`docs/decisions/2026-12-30-workspace-source-tabs-and-agent-binding.md`） | 仅图表数据系列与工具图标资产；其余一律禁止颜色字面量/hex |

遵循 better-colors：普通文本至少 4.5:1、大号粗体 3:1、控件或边界图形 3:1；浅/深两套主题用同一组语义角色，不自建主题 palette。

### 4.2 排版阶梯

系统 UI 字体（macOS PingFang/SF、Windows Microsoft YaHei、Linux Noto Sans CJK）+ 等宽字体仅用于机器值。采用 NSGo `ui.Type*`，不引入 Source Sans/IBM Plex 或 48px 营销档：

| 角色 | 样式 | 用途 |
|---|---|---|
| 页面标题 | `TypeHeading` 20/26 Semibold | 页头标题；至多一种页面级标题 |
| 区块/弹窗标题 | `TypeTitle` 15/20 Semibold | 弹窗标题、卡片标题、对话框分组标题；最多 2 行尾省略 + Tooltip |
| 控件/行标题 | `TypeLabel` 13/18 Medium；选中/强调可 Semibold | 字段标签、行标题、选项文字 |
| 正文 | `TypeBody` 13/18 Regular | 说明、描述、消息正文、表格正文 |
| 辅助/说明 | `TypeCaption` 12/16 Regular（弱化用 `Muted`） | meta、badge、辅助说明、caption |
| 机器值/代码 | `TypeCode` 12/18 Mono + tabular 数字 | 路径、URL、模型/Session ID、配置键、表格机器值、代码块；可复制代码井允许选择 |

规则：标题/正文/辅助保持稳定对比与行高；单行省略用 `MaxLines:1 + EllipsizeTail + Tooltip`；长描述/备注另起整行最多 2 行 + Tooltip，不挤扁同一行控件；绝对路径/URL/模型 ID 不折成多行（必要时 horizontal scroll code well）；徽标/状态用 11–12px（`TypeCaption`），不转大写（纯英文 600 可保留）。

### 4.3 间距、控件与圆角

- **间距基准 4pt**：2/4（控件内）/6/8（同组紧邻）/10–12（卡片内、表单组内）/16–24（页内分组与页边距）。列表小卡片间距 8–10；页内区块 16–24；不用 64/80px 营销留白。
- **控件高度**：小/中/大 28/32/36（NSGo `ui.SizeSmall/SizeDefault` 等），移动端 idiom 由 NSGo 处理，桌面目标按此密度；交互命中区域不可缩到无法点击。
- **圆角**：控件/按钮 8（`ui.RadiusControl`）；Inset/小面板 8（`ui.RadiusInset`）；小标记 4（`ui.RadiusSmall`）；卡片 12（`ui.RadiusCard`）；弹窗 16（`ui.RadiusDialog`）；全圆仅徽标、骨架、圆点/头像。嵌套表面按同心公式；禁用 25px hero 圆角与全圆动作/导航按钮。
- **布局骨架**：顶部 40pt 自绘标题栏（整条拖动窗口、品牌 `Reins`）；其下左侧模式栏 184 固定 + 主区填充；最小 1200×800；页头单一栏（标题/说明左、页头动作右、底部 hairline），内容区填充剩余高度，需要独立滚动时由 `Panel`/列滚动或弹窗唯一 body 滚动区承担。
- **卡片/分组**：`shared.Card`（纯内容卡）+ `shared.SectionCard`（header 色带/body/footer 色带）+ `shared.Panel`（有整块分区语义的列/容器）+ `shared.Inset`（卡内下沉井）+ `shared.FormGroup`（弹窗表单分组）。Skills/MCP 列表改用无卡片表面的全宽表格行；弹窗内卡片用 `Flat`/`FlatCard` 无阴影；`Divider` 做分隔。**禁止卡片套卡片**：整卡 body 直接放字段网格/行/分隔线，不再把整段 body 包进第二个 `Inset`/`Card`；`Inset` 只包局部元信息/预览/代码井等小井，不替代整卡 body。
- **表单**：字段标签在上（600/500 字重），输入边框 `Border`，hover 边框加深、focus Accent 边 + 2px FocusRing；字段错误常驻字段下方并随输入清除；短字段在 720 弹窗双列，长字段整行。
- **选项与代码示例**：单选/多选组统一用 choice chip（`RoleButton` + `Pressed` 语义）：选中项 Accent tint 底 + Accent 边框/文字 + 实心点/勾选，未选中项保持 Surface 底 + Line 边框 + 空心/无点；MCP 配置格式选项留在路径详情内且无背景/无边框，格式说明与示例预览放弹窗底部 `Inset` 面板（`mcp-path-format-preview` / `mcp-path-format-info`）；其他中大型选项组可放进带边框的 `Inset` 面板，紧凑模式切换（MCP transport、技能导入形态）可用一行 choice chips；示例代码放入独立代码井（`Surface` 底 + `Line` 边框 + 圆角 + `TypeCode` 可复制）。

## 5. 组件与页面口径

- **模式栏 / 页头**：左侧模式栏 `Skills/MCP/模型配置/历史会话/会话统计` + 底部关于；选中项 Accent tint + Accent 描边 + Accent 文字/图标，未选中项透明底悬停轻填色，不实心蓝。所有页面单一 `PageHeader`（标题/说明左，页头动作右），下方内容直接开始，不再加第二道工具栏色带；二级动作按钮用 Secondary/Outline，主操作仅有必要时一个 Primary。返回控件统一走 `shared.BackButton`（仅图标 Ghost 按钮，ArrowLeft，无可见文字；可访问名称与 Tooltip 为「返回 Skills」等）并放在 `PageHeader` 左侧返回槽（`PageHeaderWithBack`）；不另设独立返回栏；进入子页的按钮统一为页头右侧 Secondary 按钮。
- **Skills/MCP 顶层页与来源子页**：首页只放路径表（技能路径 / MCP 路径），来源/服务管理各自成为子页（技能来源 / MCP 服务），通过页头右侧次按钮进入、页头左侧统一返回按钮返回；技能来源子页按 Git / 本地分类同页切换，页头右侧不放拉取动作，Git 分类表头行放上次拉取时间、全部拉取与导出（本地分类不出现）；首页「管理来源」按钮拉取中显示四边彩虹渐变虚线跑马灯边框（固定装饰色契约，reduced motion 静态），有错误且未在拉取时显示警告色实线边框，装饰 Canvas 不拦截指针事件；页头下方直接是 `PageBody` 滚动区 + 单张全宽表格（无卡片表面、共享列模板、单行表头、行间 hairline、整行 hover/active 与点击编辑、长值截断 + Tooltip、操作列右对齐），问题条目作为同表紧凑错误行，文档级问题为顶部提示条；子页刷新保持当前页且不重复加载数据。
- **Providers**：提供商列表为无卡片表面的表格式行（单行表头 提供商/协议/Base URL/模型/Key/已应用/操作 + 每 provider 一行，行间 hairline，整行 hover/active 高亮并点击编辑，长值单元格内单行截断 + Tooltip，操作列右对齐，只放业务动作按钮）；模型目录行折叠摘要 chips、展开编辑器与标题文字左缘对齐（34pt）；每个模型行最右侧固定「自动补全」「移除」，展开区不放操作；上下文窗口/最大输出用 `shared.NumberField` 数字输入框（空=null、非数字拒绝、Min 0）；「从提供商拉取」用主色按钮（与新增提供商同色）；diff 预览左右两栏独立横向滚动、文件行展开表与文件名左对齐（34pt）；工具配置抽屉为无卡片表面的工具列表分段（段间唯一全宽 hairline，段内默认设置/元信息不画线；工具栏随正文滚动不吸顶；工具头左侧名称+行为说明 `?` hover 展示，右侧仅模式徽标；条目为缩进 12pt（1 字符）的紧凑四列表格：提供商/协议与地址/模型/操作（协议与地址同列，模型列略宽且支持多行换行，URL 在地址列内换行；提供商名称右侧 `?` 仅在存在 notes 提示时显示，hover 展示原始提示文字，notes 不再平铺行内），表格前有与工具头对齐的「已配置供应商：」标题与右侧条目数（无条目时写「未配置供应商」并隐藏表格），缩进区域内允许表头下/行间 hairline，最后一行不加）；模型/提供商/配置等长值截断 + Tooltip。
- **Sessions**：列表为无卡片表面的列表行（行间 hairline、Gap 0，选中 tint 底 + Accent 底线，行内边距 10/14）；详情页使用统一 `PageHeaderWithBack`（仅图标返回按钮 + 会话标题 + Session ID），不再有独立返回栏与重复标题色带；概览卡无 header 色带直接展示字段；时间线用 `SectionCard` 色带头；时间线叶子/过程/思考/工具行用 `Inset` 底色铺满内容宽，过程组头 Line 描边，错误行 Danger tint+描边，子代理入口 Accent tint+描边，展开行头 Accent 描边；过程组展开用左侧 2pt `Line` 竖线 + 10/10 缩进嵌套；思考 Markdown 正文左右 10pt 与行内文字对齐。
- **Usage**：指标/图表卡用 `SectionCard`；图表仅用 8 个来源固定数据色，网格/文字用语义 token；图例/指标/网格响应式网格，焦点环仅在键盘 FocusVisible 时显示。
- **About / 清缓存**：单列纯文字排版（无 `SectionCard`/`Inset`/卡片表面/徽标外壳）：`本地缓存` 段（标题 + 说明 + 清缓存按钮）在上、`应用信息` 段（标题 + 版本 caption + 功能说明 + 支持工具）在下，靠字号/字重/颜色层级与 32pt 段间距组织，内容铺满可用页面宽度（不限制最大宽度），1200×800 内不溢出；版本/工具清单与清缓存确认沿用 shared-ui 行为（操作结果走应用内通知，页面不预留成功/错误槽位）；无营销 hero/渐变。
- **弹窗与浮层**：统一 `shared.Dialog` 三段式外壳（Surface + RadiusDialog 16 + 语义边框/NSGo dialog 阴影；header/footer 色带用 Inset/Raised + Line hairline；唯一滚动 body，宽度按窗口夹取）；打开期间只更新绑定，不重挂节点/重播入场动画；busy 通过关闭按钮禁用 + `OnCancel` 实时拦截（Esc/遮罩/滑动）；关闭按钮有名称；标题最多 2 行 + Tooltip；嵌套弹窗按打开顺序叠放、Esc 只关栈顶；弹窗内卡片 Flat/Inset。
- **Tooltip / Popover / Select**：统一 `shared.Tooltip`（可移入气泡，120ms 延迟收起、宽度限幅换行、贴边翻转/夹取、禁用控件可读、弹窗内 Esc 先关气泡）；浮层不裁切、滚动不穿透；hover 仅悬停设备。
- **列表 / 表格 / 矩阵**：紧凑行高、机器列等宽、表头对齐、粘性表头；三态用 NSGo Checkbox（含 indeterminate）；长名称单行尾省略 + Tooltip；表格用 `ui`/`base` 或 `core.List`，不手写 CSS 表格。
- **展开 / 缩进**：展开内容左缘对齐标题文字，不贴容器/chevron 左缘（`ui.ListRow` 标题偏移 = 行内边距 8 + leading 18 + gap 8 = 34；`SectionCard`/`FlatCard` 16 内边距后再补 26 = 头按钮 4 + chevron 14 + gap 8；未匹配子区再缩进 18）；子级过程组与自定义折叠按自身 icon+gap 递进；长描述独立行、限宽 2 行、不挤压同行。
- **空态 / 加载 / 错误**：整页空态用 `EmptyStateFill` 居中，紧凑区用 `EmptyState`（区分整页与卡片内空态）；骨架线/弱化文本；错误比空态优先，原位 `LoadErrorBox` + 重试；加载优先用触发按钮 Busy、关联区域/单元格占位、骨架或进度条（不另放状态条/已用时）；按钮忙态禁用并保留宽度，Busy 文案沿用「保存中… / 应用中… / 同步中… / 重试中… / 清空中…」语义；操作结果错误与警告用应用内通知（右下角浮层，错误/警告手动关闭，其他 3 秒）；禁用原因可经 Tooltip/可访问描述获得。

## 6. 状态、动效与可访问性底线

- **选中态**：Accent tint + Accent 描边 + Accent/600 文字 + 实心点/勾选；不用实心 Accent 填充（仅主 CTA）。
- **hover / pressed / disabled**：hover 仅 hover-capable 指针；pressed 使用 NSGo `Pressed/Active` 语义；disabled 降透明度并阻止交互；按钮按下重缩 0.96 只在 `ReduceMotion == false` 时生效，高频交互不做动效。
- **焦点**：所有可交互控件可 Tab 到达并显示 2px `FocusRing`；弹窗焦点陷阱、关闭恢复焦点；图标/按钮有名称，仅有图标时显式 `Label`。
- **动效**：只给真正进入/退出的浮层/dialog 做 fade/pop；状态/内容变化不得重挂容器或重播动画；高频切换瞬时变色。
- **遮挡**：弹窗/抽屉/弹层滚动 不穿透背景（overscroll contain 等价物）；Esc 优先关气泡再关弹窗；busy 禁关；叠放按打开顺序。
- **图片**：内容图片 1px 黑/白 10% 内描边（outline 感、不改尺寸、随圆角）；透明 logo/插画不加。
- **图标**：Lucide 单一来源、currentColor、轮廓默认/填充激活、描边 1.5/2/2.5 随字重、行内 1em–1.25em、方向性图标 RTL 镜像；不写死 hex fill/stroke。例外仅限固定品牌色 SVG 资产：`internal/agents/icons/*.svg` 工具图标（原样嵌入、不随主题重着色）。

## 7. 历史与落地审计

- 旧 Wails/Vue CSS token 表、SAP 分析、`#0052ff` 等旧 CSS 数值已退役，只作历史参考；色彩以 NSGo 语义角色为准（唯一数据色例外：usage 图表 8 源色与工具品牌图标资产 `internal/agents/icons/*.svg`）。
- 遵循本项目结构边界：颜色/圆角/字体只来自 NSGo 语义令牌与 `ui.ColorsOf(cx)`/`ui.TintsOf(cx)`/`ui.Type*`/`ui.Radius*`/`ui.CardStyle`（NSGo 0.8 起为 `core.Style` 值；语义颜色可直接写 `core.Color*`/`ui.Color*`，不维护自定义主题或 `theme.go`，不用 CSS/WebView/JS 样式、不写死 hex）；不引入 i18n。
- 后续改 UI 时按本规范逐项审计并按页落地（文档先行，改行为同步 features/BDD/矩阵并跑 `gofmt` + `nsgo check` + `nsgo test` + `nsgo build`）：
  1. `shared` 层：Card/SectionCard/Inset/Dialog 的同心圆角、透明 border + alpha 阴影环、FlatCard 无阴影、色带与间距一致；
  2. 控件：选中态避免实心 Accent、choice chip（tint/边框/实心点 + Pressed）、格式选项留原位而格式预览 Inset、代码井与 machine 值等宽/可复制/截断；
  3. 页面：模式栏/页头单栏、卡片密度与列表行、表格矩阵、弹窗唯一滚动区、Tooltip/Esc/overscroll；
  4. better-ui 收尾检查：`rounded-*` 嵌套同半径、阴影环缺透明 border、图片描边字面色、图标硬编码 fill/stroke、非 hover-capable hover、浮层滚动无 contain；无法实测的浅/深/焦点状态在报告中标注 Not verified；
  5. 行为/TestID/可访问语义与既有 BDD 不因视觉重构改变；新增/调整测试先失败再转绿。
