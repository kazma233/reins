# Skills 与 MCP 拆为顶层页并以独立条目小卡片呈现

- 日期：2026-12-24
- 状态：部分失效（展示区为独立小卡片的部分被 [2026-12-26-workspace-table-pages-and-unified-navigation](2026-12-26-workspace-table-pages-and-unified-navigation.md) 取代；顶层页与单页头的方向保留）中
- 来源：用户要求（重构配置页信息架构）
- 关联：[app-shell](../features/app-shell.md)、[workspace](../features/workspace.md)、[workspace-skills](../features/workspace-skills.md)、[workspace-mcp](../features/workspace-mcp.md)、[bdd-workspace](../context/bdd-workspace.md)、[ui-design-language](../context/ui-design-language.md)

## 结论

1. 去掉「配置与分发」包装页与页内 skills/mcp tab；左侧模式栏调整为 **Skills**、**MCP**、模型配置、历史会话、会话统计，底部关于（默认进入 Skills）。
2. Skills 与 MCP 是两个平级顶层页，各自拥有独立页面 scope 与工作区状态（配置文档 + 巡检、加载/刷新/动作锁、面板局部状态与弹窗）；进入任一页加载一次，离开销毁在途请求与回调，重进重新加载；两页不共享 tab 或页面状态。
3. 每页由上到下明确两段：**单一页头**（左侧标题/说明，右侧动作区集中搜索与新增/导出/同步及刷新，不再另设第二道带 hairline 的动作栏，避免双顶栏）→ **展示区**（错误/忙碌/加载/文档问题 + 双列列表）。
4. 展示区去掉包住整列的外层 `Panel` 大卡片；列标题直接放在页面背景，双列各自独立滚动。每个条目（技能来源、技能路径、MCP 服务、MCP 路径）与每个问题条目都是独立小卡片，卡片间以间距分隔。Skills 条目行头放标题/状态与业务动作按钮（管理关联/管理技能/查看技能），详情区在分隔线下方占满整行；MCP 条目卡片头部与详情区可点击编辑。

## 影响

- 功能行为、弹窗流程、错误文案、问题条目归属与删除确认契约保持不变。
- 选择器更新：移除 `workspace-page`/`workspace-tabs`/`workspace-tab-*`/`rail-workspace`/`workspace-refresh`；新增 `skills-page`/`mcp-page`、`rail-skills`/`rail-mcp`、`skills-refresh`/`mcp-refresh`；保留面板、列、卡片与问题条目 ID。
- 文档同步：`docs/architecture.md`、`docs/features/{app-shell,workspace,workspace-skills,workspace-mcp,README}.md`、`docs/context/{bdd-app-shell,bdd-workspace,bdd-workspace-skills,bdd-workspace-mcp,ui-design-language,nsgo-parity-matrix}.md`、`README.md`。
