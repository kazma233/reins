# 弹窗叠放顺序由 DialogShell 打开顺序维护

- 日期：2026-12-22
- 状态：生效中
- 来源：批量应用弹窗（ProviderSyncDialog）多次出现在「应用到工具」目标选择弹窗后面（截图：目标选择器盖住批量应用确认）

## 根因

- 应用内所有弹窗都经 `DialogShell` Teleport 到 `body`，共用同一个 `.dialog-backdrop { z-index: var(--z-dialog) }`（100）。
- 同 z-index 的 fixed 元素叠放由 DOM 顺序决定。但多个 Teleport 在 `body` 的锚点顺序由**组件挂载先后**决定，不等于**弹窗打开先后**：
  - 例如先打开过一次「同步模型」，`ProviderSyncDialog` 因 `v-if="syncProvider"` 先挂载、锚点靠前；之后首次打开「应用到工具」才挂载 `ProviderApplyTargetDialog`，锚点在其后。
  - 再点「批量应用所选」时 SyncDialog 只是在已有靠前锚点内把 `open` 切为 true，于是后挂载的目标选择器 DOM 反而在它后面，把批量应用弹窗盖住。
- 之前 `dialogStack` 只维护了 Esc / 焦点陷阱的打开顺序，没有参与视觉叠放；修单个调用点（例如关闭目标选择器）治不了其他嵌套弹窗，且目标选择器保留在下层是既定交互。

## 结论

- `DialogShell` 在 `open` 变为 true 的 post-flush watcher 中，把自身 backdrop 移到父容器（`body`）末尾，再推入 `dialogStack`。
- DOM 顺序因此始终与弹窗打开顺序一致；同 z-index 下最新打开的弹窗自然在最上层，不用为每个调用点手调 z-index，也不引入内联样式。
- 现有 `dialogStack` 继续负责 Esc 只关栈顶、焦点陷阱；`body.dialog-open` 引用计数滚动锁不变。
- 各工具提示统一 `--z-tooltip: 1000`，仍盖过弹窗；弹窗内部 select / 下拉局部 z-index 不受影响。
- 如实记录：[dialog 归属下沉](2026-08-18-dialog-ownership-in-panels.md) 中「Teleport 后不受层级影响」仅指不受父级 overflow/stacking context 影响，弹窗之间的叠放现由 DialogShell 的打开顺序保证。

## 影响面

- `frontend/src/shared/ui/DialogShell.vue`：打开时把 backdrop 移动到父容器末尾。
- 全部使用 DialogShell 的弹窗（providers / workspace / sessions / ConfirmDialog）统一受益，无接口与调用点变更。
