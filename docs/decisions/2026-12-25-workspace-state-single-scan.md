# 路径摘要并入 GetWorkspaceState：技能路径单次扫描

- 日期：2026-12-25
- 状态：生效中
- 来源：用户报告 Skills/MCP 页进入时「读取配置」明显偏慢，实测定位后要求先做共享扫描的改造
- 关联：[workspace](../features/workspace.md)、[workspace-skills](../features/workspace-skills.md)、[2026-12-04-skill-path-first-sync](2026-12-04-skill-path-first-sync.md)、[2026-09-06-skills-sync-logic](../context/2026-09-06-skills-sync-logic.md)

## 背景

进入 Skills 页先后发起两次读命令：`GetWorkspaceState`（内含来源关联计数扫描）与 `getSkillPathOverview`（路径卡片计数）。两者对同一批技能路径目录各做一次完整的链接枚举与归类（每条链接 Lstat + 两次 canonicalize + 读 SKILL.md），且串行执行；MCP 页虽然只用巡检，也照付 `GetWorkspaceState` 里的计数扫描。实测（9 条技能路径、218 条链接、热缓存）：`GetWorkspaceState` ≈ 0.7–1.1s、`getSkillPathOverview` ≈ 1.0–1.5s，Skills 页进入合计 ≈ 2–2.5s。

## 结论

1. `getSkillPathOverview` 命令移除；`SkillPathOverview`（逐路径卡片摘要）与来源 → 已关联路径数改为 `GetWorkspaceState` 同一次磁盘扫描的产出，随 `WorkspaceState` 返回：
   - `skillPathOverviews`：全部路径摘要（「写 null」的 Option：扫描失败时为 nil）；
   - `skillPathOverviewErr`：扫描失败原因（成功时为空串）。
2. 一次扫描的唯一入口是域内 `buildWorkspaceSkillScan`（= 既有 `scanSkillPathOptions` + 逐路径外部技能枚举的合并消费）；config view 的 `associatedPathCount`、state 的 `skillPathOverviews` 都从这一份结果派生，不再有第二条扫盘路径。
3. 来源关联计数的口径修正为与来源更新预演「已关联」一致：别名路径（目录本身是软链接）不参与计数。旧实现对别名目录再扫一遍链接，会把别名与它的所有者各计一次；[2026-09-06-skills-sync-logic](../context/2026-09-06-skills-sync-logic.md) 里「≥1 条链接归属该来源的受管路径数」的本意即不含别名。
4. 失败语义保持：摘要扫描失败不让整个 `GetWorkspaceState` 失败——计数为未知（nil）+ 原因文本，来源卡的「管理关联」按未知处理不禁用，路径卡计数区显示「计数读取失败」；config/巡检错误仍整页失败。
5. 刷新时机随状态走：写操作后的后台重读（`reloadWorkspaceState`）与页头「刷新」天然带出最新摘要，不再有独立的 overview latest-wins 通道；`skillPathOverviewErr` 随下一次成功读取清除。

## 影响

- Skills 页进入从「状态加载 + 摘要加载」两次全量扫描串行变为一次扫描，实测进入耗时从 ≈2–2.5s 降至 ≈0.7–1.0s；MCP 页耗时不变（仍由 `GetWorkspaceState` 携带该扫描）。
- UI API 面收窄：`API.GetSkillPathOverview` 与 `WorkspaceService.GetSkillPathOverview` 删除；Skills 面板的 overview/overviewErr 信号删除，直接读 state。
- 每条链接读 SKILL.md 取描述的成本仍在（分类层行为未动），属后续优化方向，不在本决策范围。
