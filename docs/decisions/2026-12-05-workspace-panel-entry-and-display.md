# workspace 面板：卡片点击编辑、来源单列与路径目录状态

- 日期：2026-12-05
- 状态：生效中
- 来源：随 [路径优先同步](2026-12-04-skill-path-first-sync.md) 一并落地的界面调整，2026-12-05 评审时经用户确认为有意变更，补记决策

## 背景

路径优先同步改造时，workspace 面板有三处界面口径跟着变了，当时的决策记录只写了同步模型，没有覆盖它们。其中 MCP 卡片的变化还与 [MCP 矩阵同步](2026-11-28-mcp-matrix-sync.md) 第 4 条相左。按「行为口径以 docs 为准」在这里补记。

## 结论

### 1. 卡片点击即编辑，删除入口收进编辑弹窗

- 来源行、技能路径卡片、MCP 卡片、MCP 路径卡片共用同一套入口：卡片主体与标题可点，点开编辑弹窗。卡片上不再放「编辑」「删除」按钮，只保留各自的业务动作（来源行的「更新关联 / 移除关联」、技能路径卡片的「管理技能 / 查看技能」）。
- 业务动作按钮自行阻止冒泡，不会误触发编辑。
- 标题是真实的按钮：可聚焦，带「编辑…」无障碍名称，键盘与读屏用户和点击卡片走同一条路。
- 删除入口放在各编辑弹窗的左下角（危险色描边按钮），点击后先关编辑弹窗、再复用原有的删除确认；创建形态下不显示删除按钮。涉及的编辑弹窗：来源编辑、技能路径新建/编辑、MCP 新建/编辑、MCP 路径新建/编辑。
- 同步与删除的确认流程本身不变，变的只是入口位置。

本条取代 [MCP 矩阵同步](2026-11-28-mcp-matrix-sync.md) 第 4 条里「McpCard 只留状态 pill + 修改/删除」的表述：状态 pill 仍不可点，修改与删除不再以卡片按钮的形式存在。

### 2. 来源列表不分组，按创建顺序单列

- 来源列表去掉「本地 / 远端」两组，所有来源在一列里展示。
- 顺序 = `config.yaml` 里的列表序号，即创建顺序（导入总在末尾追加），不再按来源 ID 字节序排。后端解析时给每条来源记下 `Order`，视图按它排序；手工构造、没有 `Order` 的条目退回 ID 字节序。
- 「导出 JSON」从远端分组标题移到面板动作区，导出范围不变（只含 git 来源）。
- 链接的来源归属展示跟随该顺序：一条链接同时落在多个来源根目录下时，展示层把它算给排在前的来源。归属判定本身仍由后端的 `matchedSourceIds` 负责。

### 3. 技能路径目录的七态显示

- 巡检对每条技能路径的目录给出 `dirState` 与可读说明 `dirStateDetail`：`ready`（存在且可访问）、`missing`（尚未创建）、`alias`（目录是软链接）、`brokenLink`（软链目标不存在）、`notDirectory`（不是目录）、`inaccessible`（无法访问）、`unreadable`（存在但读不了内容）。
- 判定与文案只在后端一处，前端只做颜色与 tooltip 映射：`missing` 警告色，`alias` 信息色，`brokenLink` / `notDirectory` / `inaccessible` / `unreadable` 危险色，`ready` 与未知值弱化色。
- 技能路径卡片的目录文本按状态着色，悬停显示后端给的说明；原来的「目录不存在」徽标并入这套显示。
- 只读探测，不创建、不修复目录。

## 影响面

- 后端 `internal/workspace`：`ResolvedSkillSourceDefinition.Order` 与 `sortedSkillSourceIDs`；`SkillPathDirState`、`SkillPathInspection.DirState` / `DirStateDetail` 与 `inspectSkillPathDir`。
- 前端 workspace 域：`SourceRow.vue`、`McpCard.vue`、`SkillsPanel.vue`、`McpPanel.vue` 的卡片结构；四个编辑弹窗的删除按钮；`skillDirLink.ts` 的状态到样式映射；`SkillSourceGroup.vue` 删除。
- 样式：`manager-editable-card`、`manager-edit-dialog__delete`、`manager-path-dir--*`。
- 验收：`go test ./internal/...` 覆盖来源排序；卡片交互与目录着色没有自动化测试。
