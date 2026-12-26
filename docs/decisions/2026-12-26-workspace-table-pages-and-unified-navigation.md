# Skills / MCP 路径首页 + 来源管理子页 + 统一页头导航

- 日期：2026-12-26
- 状态：生效
- 来源：用户要求（去掉 Skills/MCP 卡片、来源与路径分页管理、统一进入/返回样式、压缩会话详情顶部空白）
- 关联：[workspace](../features/workspace.md)、[workspace-skills](../features/workspace-skills.md)、[workspace-mcp](../features/workspace-mcp.md)、[sessions](../features/sessions.md)、[shared-ui](../features/shared-ui.md)、[ui-design-language](../context/ui-design-language.md)；部分取代 [2026-12-24 Skills 与 MCP 拆为顶层页并以独立条目小卡片呈现](2026-12-24-skills-mcp-toplevel-information-architecture.md)

## 结论

1. **Skills 首页只放技能路径**，**MCP 首页只放 MCP 路径**；来源/服务分别进入各自的子页管理：
   - Skills 首页页头只放「管理来源」；技能路径表头动作区放新增技能路径、刷新。「管理来源」→「技能来源」子页：页头只放仅图标返回按钮（可访问名称/Tooltip「返回 Skills」），来源搜索、新增来源、导出 JSON、刷新全部放到技能来源表头上方。
   - MCP 首页页头只放「管理 MCP 服务」；MCP 路径表头动作区放同步、新增 MCP 路径、刷新。「管理 MCP 服务」→「MCP 服务」子页：页头只放仅图标返回按钮（可访问名称/Tooltip「返回 MCP」），新增 MCP 服务与刷新放到 MCP 服务表头上方。
   - Skills 首页动作：管理来源、新增技能路径、刷新；MCP 首页动作：同步、新增 MCP 路径、管理 MCP 服务、刷新。
2. 四张列表（技能来源、技能路径、MCP 服务、MCP 路径）全部改为**无卡片表面的全宽表格式列表**，沿用 Providers 表格配方：同一 `GridTracks` 列模板、单行表头、行间 hairline、整行 hover/active 与点击编辑、标题可聚焦按钮、操作列右对齐、长值单行/两行截断 + Tooltip、问题条目作为同表紧凑错误行。不再使用双列小卡片。
3. 子页开关保存在 `workspaceVM`，刷新后仍停留在当前子页；进入/返回子页不重新读取工作区状态；切换顶层模式或重新进入模式回首页。
4. **统一页头导航**：`shared.PageHeader` 增加可选左侧返回槽与 `shared.BackButton`（仅图标 Ghost 按钮，ArrowLeft，无可见文字；可访问名称/Tooltip 如「返回 Skills」）；所有进入按钮统一为页头右侧 `ButtonSecondary`；会话详情删除独立返回栏，改用统一 `PageHeaderWithBack`，标题与 Session ID 移入页头，概览卡去掉重复标题色带，减少顶部无意义空白。

## 影响

- 选择器：保留条目行/标题/动作既有 TestID（`source-card-*`、`skill-path-card-*`、`mcp-card-*`、`mcp-path-card-*`、`source-manage-*`、`skill-path-manage-*`、`mcp-state-*` 等）；新增子页与表格 ID（`skills-sources-*`、`skills-paths-table*`、`mcp-servers-*`、`mcp-paths-table*`、`skills-open-sources`、`mcp-open-servers`、`skills-sources-back`、`mcp-servers-back`）。
- 会话详情：移除 `sessions-detail-bar`；`sessions-back` 保留在统一页头；`session-detail-title` / `session-detail-session-id` 从概览卡移到页头；`sessions-overview-card` 改为普通 Card 且不再含重复标题块。
- 文档同步：`docs/features/{workspace,workspace-skills,workspace-mcp,sessions,shared-ui}.md`、`docs/context/{bdd-workspace,bdd-workspace-skills,bdd-workspace-mcp,bdd-sessions,ui-design-language,nsgo-parity-matrix}.md`、`README.md`。
