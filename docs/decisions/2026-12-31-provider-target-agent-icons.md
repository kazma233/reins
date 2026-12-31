# 应用目标弹窗/工具配置/同步弹窗工具图标与 DSH profile tag 简化

- 日期：2026-12-31
- 状态：生效中
- 来源：用户需求（「应用到工具」弹窗每个工具名前显示对应工具图标；DSH profile 去掉标签内图标，仅保留 profile 名）
- 修订：[DSH profile 作为独立目标条目](2026-12-28-dsh-profile-targets.md) 中「小鲸鱼 + profile name tag」的展示口径

## 结论

- 「应用到工具」目标选择弹窗（`provider-apply-target-dialog`）的每个目标行都在 Checkbox 内工具名前显示对应工具图标：使用 `shared.AgentIcon`（16pt，按 `agents.SpecByProviderApp(target.App).Key` 取资产，TestID `apply-target-agent-icon-{targetKey}`）。Checkbox 可访问 Label 仍为 `选择 {targetLabel}`，过滤、阻断、勾选与批量规则不变；DSH 每个 profile 仍独立成行，各自显示 DeepSeek Harness 工具图标。
- 「工具配置」抽屉的每个工具分段（`tool-card-{targetKey}`）header 同样在工具名前显示对应工具图标（`shared.AgentIcon`，16pt，TestID `tool-agent-icon-{targetKey}`）；DSH 各 profile 卡片各自显示 DeepSeek Harness 工具图标，后接仅含 profile 名的 profile tag。
- 同步模型 / 批量应用（apply）弹窗正文顶部用自动换行的 UI chip 展示参与目标（`provider-sync-targets`，每项 `provider-sync-target-{targetKey}` = 16pt 工具图标 `provider-sync-target-agent-icon-{targetKey}` + `target.label()` 文本），替换顶部文字「参与同步：…」；写入/移除与默认模型/思考等级语义、逐模型默认思考等级提示合并为模型列表下方唯一一条灰色文案（`provider-sync-hint`），顶部不再放说明条（仅保留 skipLines），移除「变更预览会自动生成；确认前请先核对与当前选择一致的 diff。」固定提示。
- 应用/同步/批量应用弹窗的 `appState.applyNotes`（如 Codex 重启提示）不再铺在弹窗顶部说明区，而是显示在变更预览中对应 `(app, profile)` agent 分组名（及 profile tag）之后（muted 文案，TestID `diff-apply-note-{targetKey}`）；预览未生成/失败时顶部不再重复显示该提示。
- 变更预览的文件区不做文件级收起/展开：所有文件直接铺开、无 chevron/点击切换与 sticky 路径 header（静态 `ui.ListRow`，TestID `diff-file-path-<preview>-<file>`），diff 本体不做外层左缩进（与路径标题左缘对齐）；仅保留 NSGo diff 自身默认的未变行收起分隔条。
- DSH profile tag 组件（目标选择弹窗、单工具应用弹窗、工具配置抽屉卡片头、diff 预览分组）不再内嵌小鲸鱼图标，只保留 profile 名；既有 TestID（`apply-target-profile-tag-{targetKey}`、`apply-dialog-profile-tag-{targetKey}`、`tool-profile-tag-{targetKey}`、`diff-profile-tag-{targetKey}`）保持不变。provider 列表「已应用」chip 仍只显示 `DeepSeek Harness · profile` 文本，非 DSH 不显示 tag。
- 删除 `internal/ui/providers/dsh_favicon.svg` 与对应固定品牌色例外登记；工具品牌图标统一来自 `internal/agents/icons/*.svg`（见 [2026-12-30 决策](2026-12-30-workspace-source-tabs-and-agent-binding.md)）。

## 影响面

- `internal/ui/providers`：`profile_tag.go`、`apply_dialogs.go`、`dsh_favicon.svg`（删除）；测试 `flows_profile_test.go`、`flows_apply_test.go`。
- 文档：`docs/features/providers.md`、`docs/context/bdd-providers.md`、`docs/context/nsgo-parity-matrix.md`、`docs/context/ui-design-language.md`、`GLOSSARY.md`。
