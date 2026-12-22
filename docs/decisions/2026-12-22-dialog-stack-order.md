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

- `DialogShell` 维护一个全局递增的打开层号：`open` 与模板 ref 在 post-flush 同时就绪时，把层号写入弹窗根节点的 `--dialog-layer` CSS 变量并推入 `dialogStack`。
- `.dialog-backdrop` 的 `z-index` 改为 `calc(var(--z-dialog) + var(--dialog-layer, 0))`；样式表仍持有叠放公式，JS 只下发运行时状态。
- 不能靠移动 Teleport 根节点来调整 DOM 顺序：Teleport 锚点受组件挂载与 KeepAlive/卸载生命周期支配，移动 Vue 管理的节点会留下不可点击的陈旧层或干扰模式切换。首版尝试已撤销。
- 同时把 `open` 的 immediate watcher 改为同时观察 `open` 与模板 ref：父组件用 `v-if` 挂载时常见 `open=true` 但首次 immediate 回调里 ref 仍为 null，此时原先不会登记滚动锁、焦点陷阱与 dialogStack；现在等首次 post-flush 拿到真实 DOM 后再登记。
- 现有 `dialogStack` 继续负责 Esc 只关栈顶、焦点陷阱；`body.dialog-open` 引用计数滚动锁不变。
- 各工具提示统一 `--z-tooltip: 1000`，仍盖过弹窗；弹窗内部 select / 下拉局部 z-index 不受影响。
- 如实记录：[dialog 归属下沉](2026-08-18-dialog-ownership-in-panels.md) 中「Teleport 后不受层级影响」仅指不受父级 overflow/stacking context 影响，弹窗之间的叠放现由 DialogShell 的打开层号保证。

## 影响面

- `frontend/src/shared/ui/DialogShell.vue`：运行时层号通过 CSS 变量下发；watcher 同时观察 `open` 与模板 ref。
- `frontend/src/shared/ui/dialog-shell.css`：z-index 公式接入 `--dialog-layer`。
- 全部使用 DialogShell 的弹窗（providers / workspace / sessions / ConfirmDialog）统一受益，无接口与调用点变更。
