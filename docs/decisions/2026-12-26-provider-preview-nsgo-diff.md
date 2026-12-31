# 变更预览改用 NSGo diff 组件

- 修订：2026-12-31 起文件区不做文件级收起/展开（全部铺开、无外层缩进，仅保留 NSGo diff 默认未变行收起），见 [应用目标弹窗/工具配置/同步弹窗工具图标与 DSH profile tag 简化](2026-12-31-provider-target-agent-icons.md)。

- 日期：2026-12-26
- 状态：生效中
- 来源：用户要求把应用到工具的变更预览改用 NSGo 官方 diff 组件，完整采用其默认行为（行号、gutter、折叠未变行、词级高亮），允许英文文案，不再做特殊处理

## 背景

此前 `internal/ui/providers/diff.go` 自绘两栏 diff（`sideBySideRows` + 手写 cell/scroll/header），后端 `PreviewProviderApply` 先算 `DiffLine[]` 再经 IPC 传给 UI。NSGo v0.7.0 已内置 `github.com/nsgo-dev/nsgo/ui/diff`（`diff.View`，包装 `base/diff.DiffView`），具备 Myers diff、行内词级高亮、Chroma 语法高亮、行号/gutter、折叠未变行并展开、split/unified、选中复制、`FitContent` 等能力，重复自绘没有必要。

## 决定

1. 后端 `ProviderFilePreview` 改为发送原文：`{path, exists, oldContent, newContent}`；删除 `DiffLine`/`DiffLineKind`、`DiffLines` 与 `splitLines`。旧文件读取失败仍按预览 error（`Failed to read <path>`）返回，不把不可读文件当成空文件；目标文件不存在时 `exists=false`、`oldContent=""`。
2. 前端 `diffPreview` 保留应用分组标题、可折叠文件行（路径 header sticky）与文件外层的 warnings 位置；文件展开区改用 `uidiff.View`。
3. 完整采用 `uidiff.View` 默认行为：split 双栏、行号与 gutter、增删行 tint、行内词级高亮、默认 `ContextLines`（0 等价 3 行，其余未变行折叠为可展开分隔条）、竖条 indicators、每侧独立横向滚动；接受 NSGo 默认英文文案（`Expand all`、`N unchanged lines` 等），不自建 `RenderSeparator`、不设置 `NoLineNumbers`/`ExpandAll`/`SoftWrap`/`Indicators` 覆盖。
4. 为让纵向滚动仍归弹窗唯一滚动区，设置 `FitContent: true`（视图高度随行自适应，不渲染内部 `diff-scroll`）。
5. 语法高亮按文件后缀选择语言：`.json`/`.jsonc` → `json`，`.toml` → `toml`，`.yaml`/`.yml` → `yaml`；未知后缀按纯文本。
6. 旧契约失效并同步：不再有自绘“当前/应用后”栏标题、`sideBySideRows` 配对、`+ `/`- ` 文本前缀、无行号约定、cell Tooltip、文件区左缘缩进对齐断言、`diff-cell-*` TestID。旧的“不新增 diff 行号”（2026-12-09 决策）与 Diff 预览章节按新契约改写。

## 影响

- `internal/providers/{types.go,commands.go,apps.go}`、`internal/ui/providers/{diff.go,model.go,apply_dialogs.go}`
- `docs/features/providers.md` §5/§6/§7/§8/§9、`docs/context/bdd-providers.md` PROV-17、`docs/context/nsgo-parity-matrix.md` PROV-17
- 测试：`TestPROV17DiffPreviewNSGoViewAndRawContent`、`TestDescribeAttemptFormats`、`TestCodexApplyWritesCatalogBeforeConfig` 等
