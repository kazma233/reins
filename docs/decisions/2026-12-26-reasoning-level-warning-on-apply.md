# 默认思考等级不兼容改为应用期黄色警告

- 日期：2026-12-26
- 状态：生效中（落点部分被 [2026-12-27-feedback-principles.md](2026-12-27-feedback-principles.md) 取代：warnings 与保存失败改走应用内通知；应用/同步弹窗逐模型默认思考等级见 [2026-12-28-per-model-default-reasoning-and-preserve-default.md](2026-12-28-per-model-default-reasoning-and-preserve-default.md)）
- 来源：用户反馈应用模型到工具时，当前默认思考等级在目标工具/模型不可用会阻断应用；应用弹窗只负责模型选择，不以此设置默认档

## 背景

应用弹窗与同步/批量应用只更新模型选择，默认模型与默认思考等级由工具配置维护（2026-12-28 修订：逐模型工具可按模型内联设置默认思考等级，见 [2026-12-28-per-model-default-reasoning-and-preserve-default.md](2026-12-28-per-model-default-reasoning-and-preserve-default.md)）。应用流程会携带工具当前默认档以防整文件重写时丢失，`ValidatePlan` 却把「工具不支持该档」「Grok 默认模型不推理」「默认档不在模型菜单」当作阻断错误，导致用户仅调整模型目录也被拒绝。Grok 配置层虽接受菜单外 `default_reasoning_effort`，但 `/effort` 与 `--effort` 只接受菜单内档位，直接写坏配置同样不可取。

## 结论

1. **不兼容默认档只警告不阻断**：默认思考等级与工具能力或默认模型能力不兼容时，`ValidatePlan` 不再返回 error，而是把说明加入 `warnings`（应用/同步弹窗收到非空 warnings 时发应用内警告通知 `provider-apply-warnings` / `provider-sync-warnings`，常驻手动关闭，确认按钮保持可用；确认成功时合并预览与 `ApplyProviderToApp` 结果 warnings 后再通知）。
2. **不兼容默认档优先降档，降无可降才跳过**：`ValidatePlan` 返回实际写入计划。若当前默认思考等级不受支持，按枚举强度顺序向下找最近一个受支持档位（如 Grok 菜单 `low/high/max` 下 `xhigh` → `high`）作为本次写入的默认档并警告；没有更低可用档位（请求已是受支持最低档以下、或默认模型声明不支持推理）时将 `DefaultReasoningLevel` 置空，跳过默认档写入，仅应用模型目录；已有配置中的默认档不主动清除。
3. **工具抽屉保存结果走应用内通知**：`ProviderMutationResult` 增加 `warnings` 字段；工具抽屉保存默认模型/默认思考等级成功后，把返回的 warnings 发应用内警告通知 `provider-tool-default-warnings-<app>`（常驻手动关闭）；失败发应用内错误通知 `provider-tool-default-error-<app>`（常驻手动关闭），不在卡片内预留警告/错误位。
4. **阻断口径不变**：空选择、模型不在目录、默认模型不在已选、必填模型字段缺失、协议不支持、缺 Key 仍为阻断错误。
5. **Grok 菜单校验改为降档/跳过检查**：`DefaultReasoningLevelChecker.CheckDefaultReasoningLevel(provider, plan) (effective, warning)` 取代返回 error 的校验；菜单外档位降到菜单内最近低档并警告，非推理模型或菜单内无更低档时返回 nil 并警告跳过写入。

## 影响面

- `internal/providers/apps.go`：`ValidatePlan` 返回可写计划与 warnings；`DefaultReasoningLevelChecker` 接口。
- `internal/providers/app_grokbuild.go`：`CheckDefaultReasoningLevel` 返回有效档位/警告；`BehaviorNotes` 同步说明。
- `internal/providers/commands.go`、`types.go`：`computeApply` 使用有效计划；`ProviderMutationResult.warnings`。
- `internal/ui/providers/{controller,tool_drawer}.go`：warnings 与保存失败改走应用内通知（见 2026-12-27 决策）。
- 测试：`TestCodexOffReasoningLevelWarnsAndSkipsDefaultLevel`、`TestGrokWarnsDefaultLevelOutsideModelMenu`、`TestGrokSkipsDefaultLevelWhenNoLowerMenuLevel`、`TestGrokWarnsDefaultLevelForNonReasoningModel`、`TestZcodeUnsupportedDefaultLevelWarnsNotBlocks`、`TestPROV16ToolDefaultReasoningWarningNotification`。
