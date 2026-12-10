# 模型选择列表与模型能力三态

- 日期：2026-12-09
- 状态：生效中
- 来源：用户要求先做模型选择列表搜索/全选/计数，以及图像输入三态

## 背景

同步、应用、从提供商拉取三个弹窗各自维护一份模型复选框列表，没有搜索、全选和已选计数；模型很多的提供商只能逐行找。模型编辑行里图像输入与推理能力仍是二态复选框，无法表达「未设置 / 支持 / 不支持」，与手工新增弹窗的三态下拉不一致。

## 结论

1. **共享 `ModelSelectionList`**：同步、应用、拉取三个弹窗统一使用。
   - 搜索按模型 ID 与显示名过滤，不区分大小写；
   - 「全选」只作用于当前筛选出的可选项；
   - 「清空」清掉全部已选，避免留下看不见的选中项；
   - 显示 `已选 N / M`，M 为可选项总数；
   - 已存在的模型以勾选且禁用展示，并标注「已在模型目录」；
   - 搜索无结果时显示独立空态。
2. **模型能力三态**：
   - 可空布尔字段统一用 `TRI_STATE_OPTIONS`（未设置 / 支持 / 不支持）与 `triStateValue` / `triStateFromValue` 互转；
   - 编辑行的图像输入、推理能力改为与手工新增弹窗一致的三态下拉；
   - 「未设置」保留已有思考等级，「不支持」由 `toggleReasoning` 连同等级一并清空；思考等级仍只在推理能力为「支持」时可编辑。
3. **紧凑控件**：`AppSelect` 的 stacked `size="sm"` 实际落到 28px 控件高度，与模型行的 `AppInput size="sm"`、`AppMultiSelect size="sm"` 对齐。

## 影响面

- 新增 `frontend/src/features/providers/components/ModelSelectionList.vue`。
- `ProviderSyncDialog.vue` / `ProviderApplyDialog.vue` / `ProviderFetchModelsDialog.vue` 改用共享列表；应用弹窗保留「默认模型必须在已选集合内」的联动。
- `ProviderEditDialog.vue` 能力行改为三态下拉；`ProviderModelDialog.vue` 复用共享三态常量与转换函数；`model.ts` 增加三态辅助函数与测试。
- 共享样式 `shared/ui/app-select.css` 的 stacked sm 高度改为 28px。
- 无后端与前后端契约变更。
- 验收：`pnpm check` + `pnpm test` + `pnpm build`。
