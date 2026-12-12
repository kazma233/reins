# 技能路径管理的对应规则收进 skillPathManage.ts

- 日期：2026-12-12
- 状态：生效中
- 来源：2026-12-11 架构评审第 5 号候选（「sourceRelatives 优先、回退技能名」写了三份、`sectionNeedsApply` 困在零测试的弹窗里）
- 前置：[技能分发改为路径优先](2026-12-04-skill-path-first-sync.md) 第 2 节的期望态口径不变；[技能分发的预演与执行收为后端分发计划](2026-12-12-skill-distribution-plan.md) 的计划与回执口径不变

## 背景

「一条链接 ↔ 一个技能行」的对应规则决定三件事：区块默认勾选哪些技能（`initialCheckedForSource`，已测）、已排除链接是否算「本次保留」（弹窗私有 `linkIsKept`，零测试）、技能行的状态徽标对应哪条链接（弹窗私有 `installedLinkFor`，零测试）。同一套「sourceRelatives 优先、回退技能名」因此在三处各写一遍，改对应语义要同步三处且只有一处有测试；决定「应用更改会提交哪些来源」的 `sectionNeedsApply` 也是弹窗私有纯函数，没有测试接缝。

## 结论

- 对应规则唯一落点是 `skillPathManage.ts`：
  - `linkRelativePathsForSource(link, sourceId)`：relatives 命中当前来源时返回相对路径数组，否则返回 `null` 表示回退按技能名对应。「优先 relatives、否则名称」的分支只此一处。
  - `linkCorrespondsToSkill(link, sourceId, skill)`：行级对应判定；`initialCheckedForSource` 改为消费同一原语，`installedLinkForSkill` 是它的直接消费点。
  - `isLinkKept`、`installedLinkForSkill`、`sectionNeedsApply` 从弹窗搬入模块；`sourceMissingLinks` 把「链接还在、技能已不在来源扫描结果里 = 待清理」收成模块口径，供提交范围判定与弹窗待清理列表共用。模块函数一律收原始链接集合与来源顺序、内部自行圈定本来源，弹窗只保留组件状态到模块函数的映射与模板渲染。
- 语义钉死（由 `skillPathManage.test.ts` 守护）：
  - relatives 命中当前来源时只按相对路径对应，技能名不再参与；无 relatives 的链接回退按技能名对应。同一来源可有不同路径下的同名技能，只按名称匹配会把两条都算上。
  - 保留判定的名称回退只在**未匹配行**里找：被排除的技能不再匹配 patterns、落在未匹配组；同名的已匹配行是别的技能实例，勾选它不构成对这条链接的保留。
  - `sectionNeedsApply(section, links, sourceOrder)` = 已加载 ∧（勾选偏离初始 ∨ 有 sourceMissing ∨ 有未保留的已排除链接）。它是区块是否进提交范围的唯一判定，`dirtySections`、状态点与徽标共用。

## 明确不做

- 不改变任何行为口径：期望态、保留、待清理、提交范围判定与搬移前逐语义一致。
- 不为路径侧管理新增术语；「期望态」「已关联路径」沿用现有词条。
- 不在本卡内收窄 `syncAssociations.ts` 的死导出（评审第 12 号候选，另行处理）。

## 影响面

- 前端 workspace 域：`skillPathManage.ts` 新增对应原语、`sourceMissingLinks` 与三个搬入函数；`SkillPathManageDialog.vue` 删除同名私有函数，调用点改为注入 `allLinks` / `sourceOrder`；`skillPathManage.test.ts` 新增对应规则、保留判定与提交范围用例。
- 纯前端结构收拢，无 Go、bindings 变化。
