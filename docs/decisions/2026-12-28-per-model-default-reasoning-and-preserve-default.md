# 逐模型默认思考等级与自动应用保留现有默认

- 日期：2026-12-28
- 状态：生效中
- 来源：用户需求——应用到工具/同步模型时可按模型设置默认思考等级，同时自动应用不应覆盖工具里属于其他条目的现有默认模型与默认思考等级

## 背景

原口径（[2026-12-09-provider-tool-defaults.md](2026-12-09-provider-tool-defaults.md) 结论 1、[2026-12-26-reasoning-level-warning-on-apply.md](2026-12-26-reasoning-level-warning-on-apply.md)）认为应用/同步弹窗只负责模型选择、默认档只由工具配置维护。实际使用中一次同步往往要同时调整多个模型的默认思考等级；而 Codex/Claude Code/OpenCode/Pi/Grok Build 的配置文件都有逐模型落点，工具配置抽屉只能改单个工具级默认档，无法表达「每个模型各自的默认档」。另一方面，additive 工具自动应用/同步另一个提供商时，整块重写默认字段会覆盖当前生效的其他提供商默认模型及其默认档。

## 结论

1. **应用与同步弹窗支持逐模型默认思考等级**：仅对 `perModelReasoning=true` 的工具（Codex/Claude Code/OpenCode/Pi/Grok Build）在模型选择行内联 Select；选项 = 模型 `reasoning_levels`（未声明时取工具 supported）∩ 目标中所有逐模型支持工具的 supported 交集，默认取最高档；显式非推理或空等级集不渲染。DSH/ZCode 不支持，忽略 `modelReasoningLevels`（无效果）。
2. **域入口统一归一化 `modelReasoningLevels`**：`ValidatePlan` 对逐模型支持工具逐个已选模型校验工具 supported 集合；不在集合内的档位按枚举强度降为最近低档、无更低档则清空该模型等级并汇总 warnings；归一后的 map 写回实际计划，适配器只消费归一结果。Grok 还按默认模型菜单校验默认档并降档/跳过，同时同步回写 map；默认模型显式不推理时发出跳过写入 warning，并保留配置里已有的 `default_reasoning_effort`（不主动清除）。
3. **自动应用/同步保留现有默认**：`ApplyProviderInput.preserveDefaultModel=true` 时，additive 适配器若工具现有默认指向其他条目（OpenCode 按 `opencode.json`/`opencode.jsonc` 合并后的生效视图判断），保留默认模型字段及其默认思考等级；无默认或当前默认属于本次条目时才按 `defaultModelId` 写入。工具抽屉显式切换默认不带该标记，始终覆盖。
4. **工具抽屉当前越界档位如实显示**：默认思考等级下拉按当前默认模型能力禁用不支持的档位；当前配置反读值超出工具 supported 集合时（如 Codex 的 `none`→`off`）在末尾追加禁用选项显示，不隐藏真实配置值。

## 取代与修订

- 修订 [2026-12-09-provider-tool-defaults.md](2026-12-09-provider-tool-defaults.md) 结论 1「应用弹窗只负责模型选择」：应用/同步弹窗仍不放默认模型控件，但可按模型内联设置默认思考等级；默认模型切换仍在工具配置。
- 修订 [2026-12-26-reasoning-level-warning-on-apply.md](2026-12-26-reasoning-level-warning-on-apply.md) 中「应用弹窗只负责模型选择，不以此设置默认档」的表述；不兼容默认档降档/跳过只警告不阻断、已有配置默认档不主动清除的规则保持不变。
- 反馈落点继续遵循 [2026-12-27-feedback-principles.md](2026-12-27-feedback-principles.md)（warnings/错误走应用内通知）。

## 影响面

- `internal/providers/{apps.go,app_grokbuild.go,app_opencode.go}`：`ValidatePlan` 归一化逐模型等级；Grok 菜单降档回写与非推理默认档保留；OpenCode 生效默认视图。
- `internal/ui/providers/{model.go,apply_dialogs.go,controller.go,model_selection.go,tool_drawer.go}`：逐模型内联 Select、输入组装、同步预览输入与工具默认档越界禁用选项。
- 文档：`docs/features/providers.md`、`docs/context/bdd-providers.md`、`docs/context/nsgo-parity-matrix.md`。
- 测试：`TestPerModelDefaultReasoningApplyAndInspect`、`TestClaudeModelSettingsMergePreservesOtherFields`、`TestClaudeModelSettingsClearsEmptyLevelAndEntry`、`TestPiRemoveCleansModelThinkingLevelsPrefix`、`TestGrokPerModelDefaultLevelDowngradedToMenu`、`TestGrokPerModelNonReasoningDefaultWarnsAndPreservesExistingLevel`、`TestCodexUnsupportedPerModelReasoningLevelWarnsAndSkips`、`TestAdditiveAdaptersPreserveDefaultModelOnAutoApply`、`TestOpencodePreserveDefaultModelUsesEffectiveDefaultAcrossFiles`、`TestToolLevelOptions`、`TestPROV16ToolDefaultReasoningKeepsUnsupportedCurrentOption`、`TestPROV10PerModelReasoningSettingsAndUnsupportedIgnored`、`TestPROV09ApplyTargetEmptyStateWhenNoCompatibleTools`。
