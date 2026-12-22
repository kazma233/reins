# 推理元数据跨适配器一致性修复

- 日期：2026-12-22
- 状态：生效中
- 来源：[OpenCode 思考等级映射](2026-12-22-opencode-reasoning-capabilities.md) 修复后排查其余工具时顺带发现的四处口径不一致
- 前置：[工具默认模型与思考等级](2026-12-09-provider-tool-defaults.md)

## 结论

1. **Codex 的能力提示收窄**：目录条目已写 `input_modalities`（`supports_images`）与 `supported_reasoning_levels`（`reasoning`/`reasoning_levels`），`UnwrittenModelFields` 只保留 `FieldMaxOutputTokens`（最大输出无模型级字段），不再误报图像输入与推理能力不写入。
2. **显式非推理优先于残留等级集**：`reasoning=false` 与 `reasoning_levels` 并存时（仅手工编辑 providers.yaml 可能出现），Codex 目录 `supported_reasoning_levels` 写空集，Pi 不写 `thinkingLevelMap`，ZCode 只写关闭档 `disabled`；与 Grok/DSH/OpenCode 既有口径一致。
3. **旧 `app_settings.defaultReasoningLevel` 作为回退初值**：`inspectApp` 在工具配置反读不到默认档时用旧设置填充 `DefaultReasoningLevel`，工具配置里有档位时以配置为准。这样存量 Pi/DSH/Grok/OpenCode 的旧设置不会空转，下一次 apply 会把默认档写进工具配置；该字段不再覆盖已有配置。
4. **DSH 保持 `FieldReasoning` 未写入声明**：`PiAiModelProfile` 没有独立推理布尔字段，`reasoning=true` 且无等级集这种组合无法表达，属于真实缺口，非提示过时。

## 影响面

- `internal/providers/commands.go`：`inspectApp` 回退旧 `app_settings` 默认档。
- `internal/providers/app_codex.go`：`catalogEfforts` 显式 `false` 优先；`UnwrittenModelFields` 收窄为 `FieldMaxOutputTokens`。
- `internal/providers/app_pi.go`、`internal/providers/app_zcode.go`：显式非推理不写/只写关闭档。
- 测试：`TestLegacyAppReasoningLevelSeedsMissingConfigReadback`、`TestCodexCatalogRespectsExplicitNonReasoningOverLevels`、`TestAppStatesDeclareUnwrittenModelFields`、`TestPiApplyWritesThinkingLevelMapFromModelLevels`、`TestZcodeApplyDerivesReasoningValuesFromBooleanFlag`。
- 文档同步更新管理计划与两份相关决策记录。
