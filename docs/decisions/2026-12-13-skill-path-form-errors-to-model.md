# buildSkillPathErrors 搬进 model.ts

- 日期：2026-12-13
- 状态：生效中
- 来源：2026-12-11 架构评审第 13 号候选（同类校验两个家：`buildMcpPathErrors` 在已测的 model.ts，`buildSkillPathErrors` 困在零测试的 composable 里）
- 前置：不改变任何校验行为与文案；[workspace 面板卡片入口](2026-12-05-workspace-panel-entry-and-display.md) 的表单口径不变

## 背景

技能路径表单的「必填」校验（条目名、技能目录）是 `useSkillPathMutations.ts` 的模块级私有函数，零测试；同类的 MCP 路径校验 `buildMcpPathErrors` 在 `model.ts`、有直测。同一条「路径表单逐字段校验」规则只有一个半有接缝：改文案或加字段时，一半有测试兜底、一半靠手。

## 结论

- `buildSkillPathErrors(form)` 搬进 `model.ts`，与 `buildMcpPathErrors` 同区导出、同测法（`model.test.ts` 直测文案与逐字段结果）；`useSkillPathMutations.ts` 改为导入，只保留编排与错误落点。
- 校验语义与文案逐字保持：`name` / `dir` 必填，文案不变。

## 明确不做

- 不合并两个路径表单的差异字段（MCP 有 configType / configPrefix 条件必填，技能路径没有）；两个函数同区不同名，不强行抽公共骨架。
- 两个 composable 的预设加载与删除确认骨架是否共享，等出现第三处再定（评审卡原文口径）。

## 影响面

- 前端 workspace 域：`model.ts` 新增导出、`useSkillPathMutations.ts` 删私有函数改导入、`model.test.ts` 新增两条直测。
- 纯前端结构收拢，无 Go、bindings 变化。
