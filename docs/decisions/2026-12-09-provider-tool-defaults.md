# 工具配置卡片与默认模型 / 默认思考等级

- 日期：2026-12-09
- 状态：生效中（结论 1 的「应用弹窗只负责模型选择」被 [2026-12-28-per-model-default-reasoning-and-preserve-default.md](2026-12-28-per-model-default-reasoning-and-preserve-default.md) 修订：应用/同步弹窗可按模型内联设置默认思考等级；默认模型控件仍只在工具配置）
- 来源：用户要求默认模型按工具单独设置，不再在应用模型时顺带修改；工具配置页每个工具用卡片包裹

## 背景

应用弹窗同时承担「选择模型」和「设置默认模型 / 默认思考等级」两件事。用户经常只想给某提供商增加模型，却被迫经过默认值控件；默认值的归属也不清晰。工具配置页此前是分组表，没有卡片边界，默认模型也没有切换入口。

## 结论

1. **应用弹窗只负责模型选择**：移除默认模型和默认思考等级控件。应用时从当前工具配置读取默认模型与默认档位并原样回写；只有当前默认模型被取消勾选、或目录收窄到不包含它时，才按既有规则顺延到第一个已选模型。2026-12-28 修订：不移回默认模型控件，但支持逐模型工具的应用/同步弹窗可按模型内联设置默认思考等级（见 [2026-12-28-per-model-default-reasoning-and-preserve-default.md](2026-12-28-per-model-default-reasoning-and-preserve-default.md)）。
2. **默认设置移动到工具配置**：每个工具卡片头部放「默认模型」与「默认思考等级」，和原有工具级默认档放在一起。
   - 默认模型候选来自该工具所有受管条目实际写入的模型；切换时按模型所属提供商重写该提供商的当前模型集与新默认模型，其他提供商条目不动。
   - 默认思考等级写回当前默认模型所属条目的工具配置；additive 工具的应用弹窗改为保留当前 `defaultReasoningLevel`，不再使用旧的 `appReasoningLevel` 设置来覆盖。2026-12-22 补充：`app_settings` 的旧 `defaultReasoningLevel` 仅作为工具配置反读不到默认档时的回退初值，配置里已有档位时仍以配置为准。
3. **每个工具用 `AppCard` 包裹**：分组表仍在卡片内容里，卡片头放工具名、类型徽标、条目数和默认设置；搜索/过滤条保持吸顶。
4. 默认设置修改失败时，错误展示在对应卡片内，不静默失败。

## 影响面

- `ProviderApplyDialog.vue`：移除默认模型 / 默认档位控件和相关档位说明；应用时保留当前默认值。
- `ToolConfigDrawer.vue`：工具卡片化；默认模型与默认档位控件；按当前模型所属提供商重写默认值。
- `model.ts`：additive 工具的 `providerApplyInput` 改用当前 `defaultReasoningLevel`。
- `styles.css`：卡片、默认设置组、错误提示样式。
- 无后端 / bindings 变更；`setProviderAppReasoningLevel` 命令保留但前端工具配置不再使用该设置项。
- 验收：`pnpm check` + `pnpm test` + `pnpm build`。
