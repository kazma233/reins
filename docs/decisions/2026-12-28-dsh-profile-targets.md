# DSH profile 作为独立目标条目

- 日期：2026-12-28
- 状态：生效中
- 来源：用户需求（DSH 除 desktop 外的 profile，如 web，也需要独立应用与反显）
- 修订：2026-12-31 起 profile tag 去掉小鲸鱼图标、仅保留 profile 名，见 [应用目标弹窗工具图标与 DSH profile tag 简化](2026-12-31-provider-target-agent-icons.md)。
- 前置：[2026-12-13 适配器条目身份单处](2026-12-13-adapter-entry-identity-single-site.md)、[2026-12-27 反馈原则](2026-12-27-feedback-principles.md)

## 背景

dsh 的组合配置按 `$DSH_HOME/profiles/<profile>/cordis.patch.yml` 分 profile 生效：`dsh web` 对应 `profiles/web`，桌面版对应 `profiles/desktop`，自定义 profile 同理。旧实现只读写 `profiles/desktop/cordis.patch.yml`，既无法把 `web` 等 profile 配置成聚合模型，也会在用户只有 `web` profile 时把配置写到不会生效的 `desktop`。

profile 不是所有工具都有的维度；只有 DSH 有 profile，其余工具没有 profile 概念，默认环境为空。UI 若用单个 DSH 卡片内的下拉切换 profile，会让「应用目标」「同步」「已应用 chip」「工具抽屉引用/移除」仍按工具粒度混淆多个 profile。用户要求每个 profile 作为独立条目，选中该条目即选中对应 profile，并以小鲸鱼 tag 固定标出 profile 名。

## 结论

- 目标身份在 providers 域与 UI 统一为 `(app, profile)`：非 DSH 的 `profile` 恒为空串；DSH 的 `profile` 是 `$DSH_HOME/profiles` 下的目录名。`ProviderAppState`、`ApplyProviderInput`、`ProviderApplyPreview`、`ProviderMutationResult` 增加 `profile` 字段（空时省略），服务方法 `GetProviderAppState` / `RemoveProviderFromApp` / `RemoveExternalEntry` 增加 profile 参数；`GetProvidersState` 按工具顺序展开：DSH 每个 profile 一条 `ProviderAppState`，其余工具一条空 profile。
- DSH profile 发现：读取 `$DSH_HOME/profiles` 的直接子目录，跳过隐藏目录（含 `.name.staging-*` 与 dotfile）与 `node_modules`，按名称排序；目录不存在或没有可用 profile 时返回空（Reins 不做 profile 创建/初始化，也不合成 desktop 条目）；目录读取失败（权限/IO 等非不存在错误）向上暴露错误，不静默当作空。显式传入空 profile 的 DSH 请求报「无效的 dsh profile」；非 DSH 传入非空 profile 报错。profile 名校验复刻 dsh：非空、不含 `/` 或 `\`、不是 `.`/`..`/`node_modules`。DSH Apply 要求目标 profile 目录实际存在，否则报 `dsh profile 不存在：{profile}`，不创建 profile 目录。
- DSH 落盘：路由（`llm-pi-ai`）与默认模型/思考档（`agent-default-model`）行只写当前 profile 的 `cordis.patch.yml`，不再写全局 `cordis.patch.yml`；全局 patch 仅在旧版本残留 reins-only `llm-pi-ai` 行时经 `FileOutput` 一并清理（预览不产生写入副作用）。密钥仍写共享的 `$DSH_HOME/.credentials.yaml` 的 `refs.REINS_*`，保持 owner-only 0600。移除路由时仅当当前 profile 剩余条目、其它 profile 或全局 patch 仍引用同一凭据 ref 时才删除该 ref，避免移除一个 profile 破坏其它 profile 或当前 profile 的其它条目。
- UI：DSH 的状态卡、应用目标行、provider 行已应用 chip、工具抽屉卡片、diff 分组都按 `(app, profile)` 拆成独立条目；DSH 条目固定显示 DeepSeek 官方文档站 favicon（https://api-docs.deepseek.com/zh-cn/img/favicon.svg，原样 SVG 资产 `internal/ui/providers/dsh_favicon.svg`，固定品牌色 `#4D6BFE` 是 ui-design-language 登记的例外） + profile 名的 tag；provider 列表已应用 chip 只显示 `DeepSeek Harness · profile` 文本、不带鲸鱼 logo；非 DSH 不显示 tag。目标 key：无 profile 用 `{app}`，有 profile 用 `{app}-{profile}`；相关 TestID 使用该 key（`apply-target-row-dsh-web`、`tool-card-dsh-web`、`provider-applied-chip-alpha-dsh-web`、`tool-entry-dsh-web-reins-alpha` 等），非 DSH 既有 TestID 保持不变。应用/同步输入、刷新与移除调用携带 profile；批量应用与同步自然支持同一提供商在多个 DSH profile 上分别操作。
- 文档先行同步范围：`docs/features/providers.md`、`docs/context/bdd-providers.md`（新增 PROV-22）、`docs/context/nsgo-parity-matrix.md` 与 `GLOSSARY.md`（补充 DSH profile 词条）。测试覆盖：域测试守 profile 发现/隔离/共享凭据/校验与预览，UI 测试守按 profile 拆分的条目、tag、选择、刷新、同步与抽屉操作。

## 影响面

- `internal/providers`：`types.go`、`apps.go`、`commands.go`、`service.go`、`app_dsh.go` 与各适配器（仅签名/空 profile 透传）。
- `internal/ui/providers`：目标 key/tag、模型查询与同步输入、controller 信号与 API 调用、应用/同步弹窗、工具抽屉、provider 行 chip、diff 分组与测试 fixture。
- 无 `providers.yaml` 持久化 schema 变化；profile 是运行时目标维度，不保存到 providers 条目。
