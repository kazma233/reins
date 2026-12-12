# 适配器条目身份的可识别口径收单处

- 日期：2026-12-13
- 状态：生效中
- 来源：2026-12-11 架构评审第 8 号候选（codex 的同一条可识别谓词在 Apply 清旧条目与 Remove 硬门各写一遍）
- 前置：[provider 移除策略](2026-10-12-provider-removal-policy.md) 的取舍继续成立——跨适配器不强造统一身份接口；本记录只收适配器内部的重复

## 背景

「什么算 Reins 写的、内容仍可识别的条目」在 codex 里写了三份中的两份完全相同：Apply 应用新平台时清旧的 reins- 条目用 `hasBaseURL && hasWire && wire == wireAPI()`，Remove 的硬门用 `!hasBaseURL || !hasWire || wire != wireAPI() → 拒绝`——同一谓词的肯定/否定两份拼写。漂移（比如一边加了新字段口径另一边没跟上）不会有测试变红。Inspect 对 wire_api 不符只加手工修改痕迹 note，是另一个语义（归类提示，不是删除门），不算重复。

其余六个适配器逐一核实：grokbuild 经 `removeProviderTree(requireRecognizable)` 单处声明、zcode / pi / dsh / opencode 的硬门各只在 Remove 一处——没有适配器内部的第二份拼写。

## 结论

- codex 新增唯一谓词 `codexEntryRecognizable(hasBaseURL, wire) bool`（base_url 在场且 wire_api 是协议写入拼写；`hasWire` 缺失时 wire 为空串恒不匹配，无需单独判断），Apply 清旧条目与 Remove 硬门共同消费。
- `hasWire && wire == wireAPI()` 与 `wire == wireAPI()` 在 `wireAPI()` 恒非空的前提下等价，谓词收成两参形态；行为逐语义不变。
- 跨适配器不收：七个适配器的可识别字段本来就随方言不同（codex 看 wire_api、grokbuild 看 api_backend、zcode 看 api.type 可解析、其余看 baseUrl 在场），这是方言差异不是重复；强造统一身份接口会重演 2026-10-12 拒绝过的「单独收它撑不起一次接口变化」。

## 影响面

- `internal/providers/app_codex.go`：新增谓词，Apply 与 Remove 改共同消费。
- 纯 Go 结构收拢，无行为、wire、bindings 变化；守护面为 `providers_codex_test.go` 的 idempotent/replace 与 rejects-modified 用例。
