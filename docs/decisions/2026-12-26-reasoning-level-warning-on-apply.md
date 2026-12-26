# 默认思考等级不兼容改为应用期黄色警告

- 日期：2026-12-26
- 状态：生效中
- 来源：用户反馈应用模型到工具时，当前默认思考等级在目标工具/模型不可用会阻断应用；应用弹窗只负责模型选择，不以此设置默认档

## 背景

应用弹窗与同步/批量应用只更新模型选择，默认模型与默认思考等级由工具配置维护。应用流程会携带工具当前默认档以防整文件重写时丢失，`ValidatePlan` 却把「工具不支持该档」「Grok 默认模型不推理」「默认档不在模型菜单」当作阻断错误，导致用户仅调整模型目录也被拒绝。Grok 配置层虽接受菜单外 `default_reasoning_effort`，但 `/effort` 与 `--effort` 只接受菜单内档位，直接写坏配置同样不可取。

## 结论

1. **不兼容默认档只警告不阻断**：默认思考等级与工具能力或默认模型能力不兼容时，`ValidatePlan` 不再返回 error，而是把说明加入 `warnings`（应用/同步弹窗在「变更预览（密钥已脱敏）」区块上方以黄色列表列出，确认按钮保持可用；`ApplyProviderToApp` 结果仍带警告计数）。
2. **不兼容默认档优先降档，降无可降才跳过**：`ValidatePlan` 返回实际写入计划。若当前默认思考等级不受支持，按枚举强度顺序向下找最近一个受支持档位（如 Grok 菜单 `low/high/max` 下 `xhigh` → `high`）作为本次写入的默认档并警告；没有更低可用档位（请求已是受支持最低档以下、或默认模型声明不支持推理）时将 `DefaultReasoningLevel` 置空，跳过默认档写入，仅应用模型目录；已有配置中的默认档不主动清除。
3. **工具抽屉同样就地显示黄色警告**：`ProviderMutationResult` 增加 `warnings` 字段；工具抽屉保存默认模型/默认思考等级成功后，把返回的 warnings 以黄色列在对应工具卡片内（`tool-default-warnings-<app>`），下一条动作/关闭抽屉时清空；失败仍走 `defaultErrors` 红字原位显示。
4. **阻断口径不变**：空选择、模型不在目录、默认模型不在已选、必填模型字段缺失、协议不支持、缺 Key 仍为阻断错误。
5. **Grok 菜单校验改为降档/跳过检查**：`DefaultReasoningLevelChecker.CheckDefaultReasoningLevel(provider, plan) (effective, warning)` 取代返回 error 的校验；菜单外档位降到菜单内最近低档并警告，非推理模型或菜单内无更低档时返回 nil 并警告跳过写入。

## 影响面

- `internal/providers/apps.go`：`ValidatePlan` 返回可写计划与 warnings；`DefaultReasoningLevelChecker` 接口。
- `internal/providers/app_grokbuild.go`：`CheckDefaultReasoningLevel` 返回有效档位/警告；`BehaviorNotes` 同步说明。
- `internal/providers/commands.go`、`types.go`：`computeApply` 使用有效计划；`ProviderMutationResult.warnings`。
- `internal/ui/providers/{controller,tool_drawer}.go`：工具卡片内黄色 warnings 状态与渲染。
- 测试：`TestCodexOffReasoningLevelWarnsAndSkipsDefaultLevel`、`TestGrokWarnsDefaultLevelOutsideModelMenu`、`TestGrokSkipsDefaultLevelWhenNoLowerMenuLevel`、`TestGrokWarnsDefaultLevelForNonReasoningModel`、`TestZcodeUnsupportedDefaultLevelWarnsNotBlocks`、`TestPROV16ToolDefaultReasoningWarningShownInline`。
