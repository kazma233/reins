# 模型配置页第一版 UI 调整：应用状态前置、预览失效保护与表单收口

- 日期：2026-12-09
- 状态：生效中
- 来源：用户要求重新设计模型配置 UI，先落一版；完整分析见本次会话（better-ui）

> 2026-12-09 后续：本记录中的「去工具页应用」已升级为直接的应用目标选择，Agent 页签已移除，见 [模型配置单页决策](2026-12-09-provider-single-surface.md)。

## 背景

模型配置页的两个页签分别管理提供商与 Agent：提供商卡片不显示已应用到哪些工具，新建后只有禁用的「同步」，用户必须自己发现 Agent 页；应用弹窗的预览在修改选择后仍留在页面上；同一个模型字段在新增弹窗与编辑行使用不同控件。

## 结论

1. 提供商卡片常驻「已应用：…」状态；未应用时动作改为「去工具页应用」，点击切到 Agent 页。Agent 页在提供商为空时给出「去新增提供商」入口，避免首次进入找不到新增入口。
2. 应用弹窗的选择变化会作废旧预览；进行中的预览请求用请求号丢弃，避免旧 diff 回填。确认按钮仍可按当前输入直接应用。
3. 禁用按钮的原因统一走 `AppTooltip`，不再依赖原生 `title`（WKWebView 不显示禁用按钮的原生提示）。
4. 模型选择列表统一使用 `AppCheckbox`；手工新增与模型行编辑的思考等级都走 `ReasoningLevelsSelect`。
5. 空态/错误态分开：整页空态保留虚线；卡片内空态用整行弱化文本；读取、刷新、拉取、models.dev 查询失败使用 `AppLoadError`。
6. 视觉收口：区块标题 16px（弹窗内小节 14px）；提供商元数据标签弱化、机器值等宽；模型行去掉嵌套盒子，行内动作使用 28px compact 档；变更预览按文件分块并用语义 tint 标出增删；模型帮助入口统一为 info 字形；变更预览不自建内部滚动区，高度交给 `DialogShell` 的唯一滚动区（已含 `overscroll-behavior: contain`），双栏设最小宽度、由该滚动区横向滚动。

本条扩展 [提供商卡片入口](2026-12-05-provider-card-edit-entry.md)：编辑与删除入口仍在卡片点击 / 编辑弹窗内；卡片动作条在未应用时增加「去工具页应用」导航动作。

## 未纳入本版

- 提供商中心的「应用到工具」选择器（后续在[单页决策](2026-12-09-provider-single-surface.md)中实现）。
- 工具页的分组表改造。
- 模型选择列表的搜索、全选、已选计数（后续在[模型选择列表与三态](2026-12-09-provider-model-selection-and-tristate.md)中实现）。
- 图像输入的三态控件（后续在[模型选择列表与三态](2026-12-09-provider-model-selection-and-tristate.md)中实现）。
- Agent 页签改名「工具」（后续单页决策直接移除了页签）。

## 影响面

- 前端 providers 域：`ProvidersWorkspace.vue`、`ProvidersPanel.vue`、`AppsPanel.vue`、`ProviderApplyDialog.vue`、`ProviderEditDialog.vue`、`ProviderModelDialog.vue`、`ProviderSyncDialog.vue`、`ProviderFetchModelsDialog.vue`、`ModelsDevCompleteDialog.vue`、`model.ts`、`styles.css`。
- 无后端与前后端契约变更，无 bindings 重新生成。
- 验收：`pnpm check` + `pnpm test`。
