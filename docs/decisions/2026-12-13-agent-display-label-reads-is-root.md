# 会话子代理的展示判定改读 isRoot 结构字段

- 日期：2026-12-13
- 状态：生效中
- 来源：2026-12-11 架构评审第 11 号候选（wire 已带 `isRoot`，前端却把 Go 的展示文案当契约反推：`label === "主 Agent"`、`label.startsWith("Agent ")`；测试夹具恒造 `isRoot: false` 再断言「主 Agent」行为）
- 前置：wire 契约不变——`SessionAgent.isRoot`（`internal/session/model.go`）与后端文案（`internal/session/family_timeline.go`）都不动，本记录只改前端判定来源

## 背景

子代理展示标签的消歧逻辑（同名标签追加 sessionId 前缀）需要区分两类「不消歧」的情况：族根（后端 label 即权威文案）与回退文案（会话不在 agents 列表里时的 `Agent <id前8位>`）。这两个结构事实 wire 都有（`isRoot` 字段、agents 列表命中与否），前端却从文案拼写反推：Go 侧改掉「主 Agent」文案前端就认不出族根；测试只能伪造 `isRoot: false` 的夹具来守护文案拼写。

## 结论

- `agentDisplayLabel` 的判定来源改为结构字段：**未命中 agents 列表或命中 `isRoot: true`** → 直接返回 `agentLabel` 的文案（不消歧）；其余按同名消歧。文案拼写（「主 Agent」「Agent 」前缀）不再参与任何判定。
- `agentLabel` 保持字符串返回：它还有纯文案消费方（`EventTimeline.vue` 的 agent chip），不为消歧需求改它的签名。
- 测试改为按事实造夹具（族根 `isRoot: true`），并新增守护「Go 改文案前端不炸」的用例：族根 label 换成任意文案且与子代理同名时，仍不加消歧后缀。

## 影响面

- 前端 sessions 域：`session-detail-helpers.ts` 的 `agentDisplayLabel` 改判定来源；`session-detail-helpers.test.ts` 夹具与用例更新。
- 纯前端改动，无 Go、bindings 变化。
