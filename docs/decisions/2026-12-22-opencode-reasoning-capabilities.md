# OpenCode 模型思考等级映射到 capabilities.reasoning

- 日期：2026-12-22
- 状态：生效中
- 来源：用户反馈模型声明了 max 思考等级（如 openkodo 的 `reasoning_levels` 含 `max`），但 OpenCode 模型条目只有 `limit` 与 `capabilities{tools,input,output}`，思考档位（含 max）没有映射

## 背景与依据

- OpenCode v2 模型字段 `capabilities.reasoning`（models.dev v2 形状）支持 `supported` / `toggle` / `effort` / `budget`，OpenCode 按它生成模型思考变体（variant），接受 `max` 作为 effort 值。
- 本机 OpenCode v2.6.6 隔离项目配置实测（`@opencode/ai/providers/openai/responses`、`openai-compatible`、`anthropic` 三个 Reins 使用的包）：`capabilities.reasoning = {supported:true, effort:["none","low","high","max"]}` 时 `#none/#low/#high/#max` 变体都能解析；`#off` 不可用。`toggle:true` 在 openai 系包不会单独生成 `none` 变体，off 必须作为 `"none"` 放进 `effort` 列表；anthropic 包对 effort 的 `"none"` 也会映射成 disabled。
- OpenCode 对 `{supported:true}` 无控件会清空包默认变体，因此只有 `reasoning=true`、没有 `reasoning_levels` 时省略 `capabilities.reasoning`，保留上游包按模型生成的默认档位。

## 结论

1. `OpencodeAdapter.Apply` 逐模型写入 `capabilities.reasoning`：
   - `reasoning=false` → `{supported:false}`；
   - `reasoning_levels` 非空 → `{supported:true, effort:[...]}`，档位按恒等方言拼写（`off` → `none`，其余同名，含 `max`）；
   - `reasoning=true` 且无档位 / 无任何能力元数据 → 不写 `capabilities.reasoning`。
2. `capabilities` 段同时承载旧的 `tools/input/output`（来自 `supports_images`）与 `reasoning`，任一维度有元数据才创建。
3. 默认思考等级写入口径不变：openai 系写 `settings.reasoningEffort`（`max` 直写），anthropic 包写 `settings.thinking` 预算（`max` 与 `xhigh` 同用最高预算 32768）。
4. `UnwrittenModelFields` 保持为空（思考能力已有落点）；运维说明删去「变体不含 max」的旧结论。
5. `providers.yaml` 里旧的 `app_settings.defaultReasoningLevel` 仅作为工具配置反读不到默认档时的回退初值（2026-12-22 修正，见 [推理元数据一致性修复](2026-12-22-provider-reasoning-consistency.md)），配置里已有档位时以工具配置为准。

## 变体与默认档的关系（2026-12-31 补充）

- 模型条目的 `settings.reasoningEffort`（openai 系）或 `settings.thinking`（anthropic 包）是**模型默认思考档**；`Select variant` 是请求级的**变体覆盖层**，两者不是同一概念。
- `Select variant` 的 `Default`（列表里显示为 `Default`，未选择时模型/会话界面显示空白）表示**不叠加任何变体**，请求使用模型 `settings` 的默认档；它不是「关闭思考」，也不是「默认模型」——OpenCode 配置里的顶层 `model` 才指默认选中的模型，与 variant 的 `Default` 无关。模型 `settings` 里的默认档本身不会出现在变体列表里，所以不能靠 OpenCode 的变体显示判断 Reins 是否写入成功。
- 手动选择任意变体会覆盖模型默认档并保留这次选择：会话的 `model.variant` 记录当前变体；TUI/CLI 另按 `provider/model` 保存到 `~/.local/state/opencode/model.json` 的 `variant` 映射（值 `default` 表示恢复默认档）。选回 `Default` 后才恢复使用模型 `settings` 的默认档。
- 变体列表由 `capabilities.reasoning.effort` 生成，列表外的档位不可选。例如 `deepseek-v4.1-flash-eco` 只声明 low/high/max，出现 `medium` 只能来自 OpenCode 侧该模型的变体选择，不会是 Reins 的写入。

## 影响面

- `internal/providers/app_opencode.go`：新增 `opencodeReasoningCapability` / `opencodeCapabilities`，Apply 接入，更新 BehaviorNotes。
- 测试：`TestOpencodeApplyWritesModelReasoningCapabilities`、`TestOpencodeApplyWritesReasoningEffortOrThinkingBudget`（补 max 档断言）。
- 文档：更新 [提供商模型管理计划](2026-09-24-provider-model-management-plan.md) 与 [契约核对记录](../context/2026-09-25-providers-contract-verification.md) 中「OpenCode 不放行 max」的过时描述。
