# 移除提供商 Key 输出脱敏

- 日期：2026-12-26
- 状态：生效中
- 来源：用户决定不做密钥脱敏（`******`），认为本地已明文存储、脱敏无实际保护意义，预览与错误摘要都改为展示真实内容

## 决定

1. **变更预览不再脱敏**：`previewApplyInner` 直接返回旧文件原文与新文件内容；删除 `MaskedKey`、`computeApply` 为预览回传密钥的返回值和 `******` 替换逻辑；预览标题固定为「变更预览」。
2. **拉取模型失败明细不再脱敏**：删除 `maskSecret`；`describeBodyHead` 只做单行化与 1000 字符截断（响应头读取仍限 4KB），`payloadErr.detail` 保留 upstream 错误摘要（仍截断 200 runes）；传输层失败仍只给粗分类（`未收到响应：请求超时`/`连接失败`）。
3. **不改变的范围**：`providers.yaml` 仍是明文凭据边界；`ProviderView.apiKey` 仍为明文供编辑；编辑表单 `shared.SecretInput` 默认遮蔽、可切换显示（输入控件行为，不是输出脱敏）；`catalog.go` 的 `logger.Info` 仍只记 URL/状态码/try_next，不写请求头或响应体。
4. **威胁模型**：接受预览弹窗、模型拉取失败明细直接显示明文 API Key；屏幕共享、远程协助、截图/录屏与手工复制的泄漏风险由本地可信展示面承担；不再声称错误/预览是脱敏边界。

## 取代

本决定取代以下文档中关于密钥输出脱敏的约束（历史决策保留作背景）：

- `AGENTS.md` 凭据与存储边界中“日志、错误与预览一律脱敏（`******`）”
- `docs/architecture.md` 的 providers 凭据红线段
- `docs/features/providers.md` §1 凭据红线、§3.4 拉取模型脱敏、§5 Diff 脱敏、§7/§8/§9 相关约束
- `docs/features/shared-ui.md` SecretInput 中“错误/日志/预览不得回显明文”
- `docs/context/bdd-providers.md` PROV-04/06/17 的脱敏断言
- `docs/decisions/2026-05-22-domain-boundaries.md` 第 4 条、`2026-09-24-provider-model-management-plan.md` 第 4 节、`2026-11-26-provider-models-fetch-failure-report.md` 脱敏边界段

## 影响

- `internal/providers/{apps.go,commands.go,catalog.go,types.go}`
- `docs/features/providers.md`、`docs/features/shared-ui.md`、`docs/context/bdd-providers.md`、`docs/context/nsgo-parity-matrix.md`
- 测试：预览、DSH 凭据、拉取模型 Attempts、UI 预览与标题断言
