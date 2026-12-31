# Skills 来源分类开关、路径工具绑定与工具图标

- 日期：2026-12-30
- 状态：生效中
- 来源：用户需求（来源本地/Git 拆表同页切换、拉取/导出归 Git 分类、项目内路径绑定工具并锁定名称、会话/统计/图例显示工具图标）；修订 [项目内路径拼接](2026-12-02-project-path-composer.md) 中「条目名只是默认值可改」与「config.yaml 不新增字段」的口径

## 结论

### 1. 技能来源子页分为本地 / Git 两个分类（同页切换）

- 子页顶部一行改为 `Git 来源 · N`（在前、默认）/ `本地来源 · N` 两个分段 Tab（`skills-source-tabs`、`skills-source-tab-git`、`skills-source-tab-local`），同一页面内切换，不做上下两张表。
- 本地来源表列 `来源 | 匹配规则 | 操作`（无「分支 / 上次拉取」列、无更新）；Git 来源表保留 `来源 | 分支 / 上次拉取 | 匹配规则 | 操作`。
- 解析不了的来源（`skill_source` 问题条目）按不存在处理：不在任何分类显示，也不提供问题行删除入口；文档级 `$zero` 问题提示条保留。
- 搜索框同时过滤两个分类，Tab 计数为当前过滤后的数量；空态分别显示「当前没有匹配的本地来源。」/「当前没有匹配的 Git 来源。」。

### 2. 全部拉取、上次拉取时间与导出 JSON 只在 Git 分类

- 来源子页页头不再放全局拉取按钮和上次拉取时间，只保留返回按钮、标题与说明。
- Git 分类表头行（`skills-git-sources-header` / `skills-git-sources-actions`）按「上次拉取时间（`skills-sources-last-fetched`）、全部拉取（`skills-sync-sources`）、导出（`skills-export-json`，文案改为「导出」）」从左到右排布；本地分类不出现这些控件。
- 全局 12 小时自动拉取、首页「管理来源」按钮活动边框、单来源更新与通知语义均不变；全局拉取锁定全部 Git 来源，单来源更新只锁定该来源自身，本地来源始终不受影响（仍可正常编辑/保存/删除）。

### 3. 项目内路径绑定工具：落盘 `agent`、名称锁定、列表图标

- `skill_paths` 与 `mcp_paths` 条目新增可选字段 `agent`（`AgentSpec.Key`，空 = 未绑定）。只有创建弹窗「项目内路径」快捷拼接选定工具时写入；全局工具预设、手填、目录选择器、同步已存在路径均保持未绑定。
- 绑定工具后条目名固定为**项目根目录的文件夹名**（从路径中去掉该工具项目布局后缀 `Project.SkillDir` / `Project.McpConfigPath` 后剩下的最后一段，如 `/work/my-app/.claude/skills` → `my-app`）；后端创建/更新时按此推导，匹配不到布局后缀或目录取不到名字时报错，界面字段只读。
- 绑定工具的路径**整条不可修改**：编辑弹窗为只读查看（标题「查看技能路径」/「查看 MCP 路径」，无保存按钮，只能删除后重建），后端更新入口也拒绝。存量条目没有 `agent` 视为未绑定，保持现有普通文本与可编辑名称；绑定不可从编辑入口新增或解除。
- 重复判定带上工具：`(展示名, agent)` 唯一，且同一工具内路径唯一（同一目录/配置文件允许不同工具各登记一条，存储键被占用时附加工具后缀；未绑定条目与已占用存储键同名时附加「 · 未绑定」后缀并以可选 `name` 字段保留展示名，不覆盖既有条目）；未绑定条目按名称唯一与路径唯一。新增/修改失败（含「已存在」重复）改走应用内通知（重复类为警告通知），不在弹窗内预留错误位。
- 路径列表（技能路径与 MCP 路径）名称文字后紧跟对应工具图标（`skill-path-agent-icon-<id>` / `mcp-path-agent-icon-<id>`，`<id>` 为存储键，避免同名不同工具冲突），未绑定条目不显示。
- 工具图标资产归属 `internal/agents/icons/`（按 `AgentSpec.Key` 命名，原样嵌入 SVG），由 `agents.AgentIconSVG` 提供；`shared.AgentIcon` / `shared.SourceAppIcon` 统一解析缓存并渲染。品牌色图标是 `ui-design-language` 的固定色例外（替代原仅 DSH favicon 的单工具例外）。

### 4. 会话与统计的来源工具图标

- 历史会话来源下拉（含禁用项）、会话列表行来源文字、会话详情概览「来源」字段，在文字前显示工具图标；「全部」选项不加图标。
- 会话统计 Agent 下拉（含选中值）、趋势图图例与 tooltip 每行在来源文字前加工具图标；图例仍保留原有颜色圆点；「全部」选项不加图标。
- 未知/无对应工具的来源不渲染图标，其余文字对齐不变。

## 影响面

- `internal/agents`：`icons/` 资产 + `AgentIconSVG` + `SpecByKey`。
- `internal/workspace`：`types.go`（`agent` 字段、View/Resolved/Input）、`paths_crud.go`（名称推导与锁定）、`project_paths.go`（`FolderName`）、`service.go`。
- `internal/ui/shared/agent_icon.go`；`internal/ui/workspace`（来源 Tab、路径列表图标、弹窗只读名称、下方统一工具选择器与项目 composer）；`internal/ui/sessions`、`internal/ui/usage`。
- 文档：`docs/features/{workspace,workspace-skills,workspace-mcp,sessions,usage}.md`、对应 BDD、覆盖矩阵、`ui-design-language.md`、`GLOSSARY.md`。

### 5. 删除 MCP 路径不清理工具配置

- `DeleteMcpPath(name)` 只删除 `mcp_paths` 登记，不再清理任何工具配置文件里的 MCP 条目；删除确认文案固定说明配置原样保留，取消清理预演 `PreviewMcpPathCleanup` 及其 UI/类型。
- 绑定工具的 MCP 路径与技能路径同规则：整条只读、名称由项目目录决定、删除后重建。

### 6. 通知宽度/高度与路径弹窗加载/选择失败改走通知

- `shared.Notifier` 改用 NSGo `base/toast`（`Manager`/`Stack`/`Toast`）自建卡片与浮层：通知最大宽 520pt（`MaxWidth: 100%`），正文（标题 + 描述）最大高 220pt，超出在卡片内纵向滚动（`<id>-body`）；错误/警告仍常驻手动关闭、普通通知 3 秒自动消失、同 ID 替换重新计时、Esc 关闭最新、Topmost 盖在 Modal 之上。
- 预设/格式加载失败与目录/文件选择失败改为应用内错误通知，不再在弹窗/表单内预留错误位：`skill-path-presets-error`、`mcp-path-presets-error`、`mcp-path-formats-error`、`skill-path-project-error` / `mcp-path-project-error`（项目内路径加载失败）、`skill-path-project-pick-error` / `mcp-path-project-pick-error`（选择项目目录失败）、`skill-path-pick-dir-error`、`mcp-path-pick-config-error`、`skill-import-pick-local-error`、`skill-import-pick-batch-error`。字段必填校验与阻断原因仍原位保留；后续 discover/filter 等预览加载失败仍落对应预览/错误区。

### 7. 创建弹窗下方统一工具选择器（全局 / 项目级两态，仅新建）

- 新建技能路径 / MCP 路径弹窗：顶部为路径详情；下方「快捷填充」分组中工具按钮在上、项目目录控制器在下（`skill-path-tool-<key>` / `mcp-path-tool-<key>`，按 `AgentSpecs` 顺序）。编辑弹窗不显示该分组。
- 项目目录为空（全局模式）：点击工具回填该工具全局预设，不写 `agent`、字段可编辑、不记录工具图标（全局预设仅作快捷回填）。预设结构新增 `AgentKey` 以便工具与全局预设对应。
- 已选项目目录（项目级模式）：点击支持项目布局的工具回填项目级预设并绑定 `agent`，名称固定为项目目录名、字段只读；不支持项目布局的工具（HermesAgent 技能/MCP、DeepSeek Harness MCP）置灰并 hover 提示原因。清除项目目录回到全局模式并恢复当前工具的全局预设。
- 双向互斥：全局选中不支持项目级的工具时项目目录输入与选择按钮禁用并 hover 提示原因；改选支持项目级的工具后恢复可选。
- MCP 的 DeepSeek Harness 全局预设保留每 profile 一个选项，工具行内按钮与其它工具按钮同样式（`choiceChip` 外观 + `base.Popover`，选中态通过 `LabelFunc` 暴露），点击弹出浮动面板，面板内 flex 横排各 profile 选项按钮（`choiceChip`，只显示 profile 名）；无可用 profile 时禁用并 hover 提示。
- MCP 配置格式选项留在路径详情，无灰色背景/无边框（与快捷填充分组同样式）；格式说明与示例预览移到弹窗最底部并带标题「格式预览」（创建态 `mcp-path-format-preview`，编辑态 `mcp-path-format-info`）。
- 所有切换操作（点击工具、选择/更换项目目录、清除）都覆盖当前表单值；项目目录加载/选择失败走应用内错误通知。
- 项目内路径加载/选择/找不到工具的失败走应用内错误通知（`skill-path-project-error`/`mcp-path-project-error`、`skill-path-project-pick-error`/`mcp-path-project-pick-error`）；后端 `GetProjectPathPresets`/`SelectProjectDirectory`、`agent` 绑定/名称锁定/唯一性规则保留。
- 编辑已绑定工具的既有路径仍整条只读（标题「查看技能路径」/「查看 MCP 路径」，无保存按钮与快捷填充，仅删除/关闭），后端更新入口继续拒绝修改。
