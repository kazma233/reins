# BDD：共享界面与交互约定

- 对应功能说明：[features/shared-ui.md](../features/shared-ui.md)
- 测试规范同 [bdd-app-shell](bdd-app-shell.md)；弹窗/控件可通过测试夹具页面（fixture harness）驱动，断言可观察行为与稳定选择器，不依赖像素/视觉截图。

## UI-01 弹窗焦点与键盘基本契约

**Given** 页面上有触发按钮 `id:open-dialog`，点击打开一个共享 Dialog（标题/说明/内容/操作按钮，含自动聚焦输入或首焦点），背景还有另一个可聚焦按钮。  
**When** 弹窗打开。  
**Then** 焦点进入弹窗（优先自动聚焦控件；否则弹窗内首个可聚焦/弹窗自身），背景不可聚焦（focus trap）：按 Tab/Shift+Tab 焦点在弹窗内循环，不会落到背景按钮；按 Esc 关闭（dismissible 时）后焦点回到 `id:open-dialog`。  
**When** 使用屏幕阅读器语义检查。  
**Then** 弹窗根暴露 dialog/alertdialog 角色，标题为可访问名称，说明作为描述关联；关闭按钮有名称。  
**When** 内容超出高度。  
**Then** 在弹窗内部滚动区滚动，头部/底部操作保持可达；打开期间背景列表/页面滚动被锁住，全部弹窗关闭后解锁。

## UI-02 嵌套弹窗按打开顺序叠放与 Esc 只关栈顶

**Given** 依次打开弹窗 A（先）与弹窗 B（后，可含子弹窗 C）；A 保持打开不关闭。焦点可能仍停留在 A 的某控件上（或 B 控件上）。  
**When** 按 Esc。  
**Then** 只关闭最上层可关闭弹窗（C 或 B），下层保持打开可见可操作；再次 Esc 再关下一层；不会一次关闭全部。  
**And** 视觉叠放与可交互层：后打开的弹窗盖在上面，点击上层坐标不会落到下层控件（用可观察按压结果断言）；关闭上层后回到下层，不丢失下层输入内容。  
**And** 若上层被设为不可关闭（closeDisabled/loading/dismissible=false），Esc 不关闭它，也不穿透到下层关闭。

## UI-03 遮罩点击与关闭按钮/非 dismissible 语义

**Given** 弹窗打开，dismissible=true；背景遮罩可点击。  
**When** 在遮罩按下、在弹窗内松开；或在弹窗内按下、在遮罩松开。  
**Then** 都不关闭弹窗（按下与松开必须都在遮罩上才关闭）。  
**When** 在遮罩上按下并松开。  
**Then** 关闭弹窗并恢复触发前焦点；`id:dialog-close` 关闭同理。  
**Given** dismissible=false 或 loading 使 closeDisabled=true。  
**When** 点击遮罩、按 Esc、点击关闭/取消/确认。  
**Then** 不关闭，取消/确认/关闭按钮禁用（loading 时），操作不触发。  
**And** 弹窗打开期间 busy 状态、内容或窗口尺寸变化只更新对应绑定/样式，不重挂弹窗节点、不重播入场动画（弹窗节点 ID 稳定）；busy 解除后 Esc/遮罩/关闭按钮恢复关闭能力。

## UI-04 ConfirmDialog 确认/取消/loading（操作错误由调用方通知）

**Given** 确认弹窗打开（标题、eyebrow 默认「删除确认」语义、说明、取消/确认按钮；支持 danger 确认样式）。  
**When** 点击取消、按 Esc、点遮罩（非 loading）。  
**Then** 触发关闭，不调用确认动作。  
**When** 点击确认且动作在途。  
**Then** 确认/取消/关闭禁用（loading 语义，确认按钮显示「处理中...」并保持宽度），重复点击不重复发起动作；成功后关闭弹窗并执行入口回调（成功反馈由调用方按页面状态表达）。  
**When** 确认动作失败并返回错误信息。  
**Then** 弹窗保持打开、按钮恢复可用可重试或取消；操作结果错误由调用方发应用内错误通知（常驻手动关闭），弹窗内不再预留操作结果错误槽位；字段校验/表单字段错误仍原位保留。

## UI-05 Tooltip 悬停/聚焦/移入与 Esc 优先级

**Given** 一个带 Tooltip 的图标/按钮及外层弹窗（或页面）；另有禁用按钮带禁用原因 Tooltip。  
**When** 指针悬停触发元素，或键盘聚焦触发元素。  
**Then** 显示提示气泡（文本正确、宽度受限换行不越界）；禁用按钮的提示也可显示（包装层/可访问 approach）。  
**When** 指针离开触发元素进入气泡区域（120ms 内）。  
**Then** 气泡保持可见供阅读/复制，离开气泡后延迟收起。  
**When** 气泡打开且位于一个可关闭弹窗内，按 Esc。  
**Then** 第一次 Esc 只收起气泡，弹窗保持打开；第二次 Esc 关闭弹窗。  
**When** 滚动页面/改变窗口尺寸/点击别处。  
**Then** 气泡收起且不残留错位显示。  
**And** 提示文本若承载必要信息（禁用原因/字段说明），通过读屏/键盘可获知（aria-label/可聚焦触发/描述关联）。

## UI-06 InfoTip 静态说明

**Given** 表单字段/卡片标题旁放 InfoTip，位于可点击卡片内。  
**When** 聚焦/悬停图标或按 Enter/Space/点击。  
**Then** 显示说明气泡；图标有可访问名称（「说明：<tip>」语义）；点击图标不会触发外层卡片导航/编辑；不激活外层的点击动作。

## UI-07 Input / SecretInput 与字段错误联动

**Given** 表单含普通输入、可空数字输入与 SecretInput（密钥），字段下方可显示 FieldError。  
**When** 用户在可空数字输入清空内容/输入非法文本/输入合法数字。  
**Then** 清空保持为空（不写 0）；非法文本保留原样由校验报错；合法数字正常保存；错误文案出现时与字段关联（`aria-describedby`/无效状态），用户修改该字段后错误清除。  
**When** SecretInput 初始显示。  
**Then** 内容遮蔽；切换按钮有「显示密钥/隐藏密钥」语义且不改变值；点击显示明文，再次点击遮蔽，切换不重建输入框（节点 ID/焦点保持）；disabled 时不可切换；重新打开弹窗恢复遮蔽；输出侧（日志/错误/预览）按 providers 文档口径不做密钥脱敏（`SecretInput` 仅管输入控件遮蔽）。  
**When** 一次提交存在多个字段错误。  
**Then** 一次展示所有字段错误（不是修一个才出现下一个），每个错误就地对应字段；修正后各自清除。

## UI-08 Select 与 MultiSelect

**Given** Select 有若干选项（含 disabled 项）与 placeholder；MultiSelect 有选项 A(label A, summary a)、B、C，placeholder「未设置」。  
**When** 打开 Select 选择一项/禁用项/空 placeholder。  
**Then** 选中值更新与回调触发；禁用项和 placeholder 不可选；关闭后显示选中 label；disabled 整体不可操作。  
**When** MultiSelect 依次勾选 C、A、B，再取消 A。  
**Then** 摘要按 options 顺序显示所选 summary/label（如 `a / B`→取消 A 后 `B / C`），无选中显示「未设置」；勾选立即生效；打开面板后点击面板内控件不关闭，点击面板外关闭。  
**And** 面板在可用空间不足时向上翻转或限高滚动，不被窗口/容器裁切；打开期间滚动/改窗口尺寸不导致交互错位；disabled 不可打开/勾选；选择集合顺序以选项顺序为准。

## UI-09 Checkbox / 三态 SelectAllCheckbox

**Given** 批量勾选控件有 label，状态可为全选/部分选中/未选/禁用。  
**When** 处于部分选中。  
**Then** 暴露 indeterminate/mixed 可访问状态；点击触发调用方的 toggle 行为（由业务决定全选或清空）；disabled 时不可改变；aria-label 与可见标签/title 一致。

## UI-10 ResultBadge / LoadError / FieldError 可访问性

**Given** 操作结果徽标（success/danger + message）、区域加载错误（message）、字段错误（message）。  
**When** 结果徽标显示并聚焦。  
**Then** 可被读屏识别为 status 且可访问名称/提示包含 message，图标不是唯一信息（语气 success/danger 有不同可读语义）；成功/错误结果不依赖颜色区分。  
**When** LoadError 显示且正在重试。  
**Then** 错误文案与重试按钮存在；retrying 时按钮禁用并显示「重试中…」语义，结束后恢复默认「重试」（或自定义标签）；不自动重复请求。**When** FieldError message=null 时不渲染；有 message 时作为 alert 可读且与字段关联。

## UI-11 窄/宽窗口与滚动容器内的浮层

**Given** 1200×800 窗口内，卡片/弹窗内容区自身可滚动；其中有下拉/多选/提示触发器位于窗口底部或右侧。  
**When** 打开这些浮层。  
**Then** 浮层不被父级裁剪，按 NSGo 定位在可见区域内翻转/贴边/限高滚动；滚动容器关闭时浮层收起不僵留；无 JS/DOM 测量残留在实现代码中（实现检查）。  
**And** 弹窗内滚动不穿透背景（滚动结束不带动页面滚动；`better-ui` 语义由 NSGo 滚动容器配置验证）。

## UI-12 应用内通知（Notifier）

**Given** 应用根 scope 持有共享 Notifier 并在根视图挂载唯一通知浮层（feature 测试自建时在其页面内挂载同构浮层）。  
**When** 触发错误通知 `Error(id, message)` 或警告 `Warning(id, message)`。  
**Then** 右下角通知浮层显示对应 TestID 通知与关闭按钮（Label「关闭通知」）；错误/警告常驻，不随 `Advance` 消失，必须点击关闭按钮（或 Esc/同 ID 替换）才移除，`Dismiss(id)` 可移除；通知文本可被读屏作为 alert 访问（所有类型均为 alert）。  
**When** 触发普通通知 `Info(id, message)` 或 `Success(id, message)`。  
**Then** 展示 3 秒后自动消失；同 ID 重复触发替换旧通知并重新计时。  
**When** 触发长内容错误通知（多行批量失败汇总）。  
**Then** 通知卡片最大宽度 520pt（大于原 360pt 且不超出窗口），正文区域高度上限 220pt；内容超出时卡片高度受限并在正文滚动区（`<id>-body`）内滚动，关闭按钮始终可达。  
**When** 预览/后台重读等数据状态变化导致派生 warnings 变空，或对应弹窗关闭。  
**Then** 通过 `Dismiss(id)` 关闭同 ID 警告通知；文本未变的后台重读不重复触发；确认阶段域入口返回的 mutation warnings 与预览 warnings 合并去重后发通知。  
**And** 通知浮层不参与页面布局、不预留占位，不挤动按钮/列表几何；根视图只挂载一个 `app-notifications` 浮层；浮层带 `Topmost`，在 Modal/弹窗打开时仍保持可见在最前且可点击关闭。

## 测试命名建议（仅命名建议，不作为覆盖证据；实际测试函数名以覆盖矩阵 §1 为准）

- `TestUI01DialogFocusTrapAndRestore`
- `TestUI02NestedDialogsStackAndEsc`
- `TestUI03DialogBackdropAndBusyDismiss`
- `TestUI04ConfirmDialogFlow`
- `TestUI05TooltipHoverFocusAndEscPriority`
- `TestUI06InfoTipDoesNotTriggerCard`
- `TestUI07InputSecretInputAndFieldErrors`
- `TestUI08SelectAndMultiSelectBehavior`
- `TestUI09CheckboxIndeterminate`
- `TestUI10ResultBadgeLoadErrorFieldError`
- `TestUI11PopoversInScrollableContainers`
- `TestUI12InAppNotifierLifecycleAndAccessibility`

## 控制器/逻辑测试命名建议（Go 单测）

- `TestLatestWins*`（7 个旧场景：最新结果、过期结果、错误归一/onFailed、过期错误丢弃、isCurrent 额外过期、invalidate、loading 归属）
- `TestPagedList*`（门控/首屏 replace/append/replace 接管/错误分区/过期丢弃/reset/invalidate/takeover begin commit settle stale/null key）
- `TestLoadElapsed*`（起表、100ms、停止定格、重新激活归零、scope 清理）
- `TestFormatTokenCount`、`TestFormatTimestampUnknownAndLocal`
- `TestErrorMessageFallback`
- `TestAgentLabelsFromAgentsSpec`（或由 `internal/agents` 测试覆盖，无需重复）

## 旧测试去向

- `shared/lib/latest-wins.test.ts` → Go 控制器单测
- `createPagedList.test.ts` → Go 分页控制器单测（BDD sessions 集成）
- `use-load-elapsed.test.ts` → Go 控制器单测（BDD sessions/usage 计时）
- `format.test.ts` → Go 单测（并补 timestamp）
- `infinite-scroll.test.ts` → NSGo 列表滚动行为（BDD sessions 近底加载/错误停止重试）；不保留 DOM 元素桩
- `popover-position.test.ts` / `tooltip-position.test.ts` → 删除对应 JS 定位实现，行为由 UI-02/UI-11 与 usage 图表 tooltip 贴边 BDD 验收
- `MessageBlockContent.test.ts` → sessions Markdown 行为测试/BDD
- `agent-labels.test.ts` → 退役（`internal/agents` 清单）
- `errors.ts`、`request-guard.ts` 无独立测试 → 新增/纳入上述 Go 单测
