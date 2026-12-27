# BDD：应用壳与关于页

- 对应功能说明：[features/app-shell.md](../features/app-shell.md)
- 选择器约定：`id:...` 对应控件 `TestID`；`role:...`/`label:...` 对应 NSGo 无障碍属性；具体文案为语义锚点，重设计若改文案需同步更新功能说明与选择器（以稳定 `TestID` 为主）。
- 测试规范：`nsgotest` headless；桌面布局用 `nsgotest.Idiom(core.IdiomDesktop)`；涉及原生窗口/关闭/单实例可用 `-target macos -offscreen` 或目标测试补充。目标宽度 1200 高度 800。

## SHELL-01 启动进入 Skills 模式

**Given** 应用以干净配置启动（临时 HOME/数据目录），主窗口创建。  
**When** 根视图渲染完成。  
**Then** 窗口标题为 `Reins`，内容尺寸为 1200×800（最小约束 1200×800）；窗口以 `TitleBarHidden` 打开，顶部存在 40pt 自绘标题栏 `id:app-titlebar`（`WindowDrag` 可拖动、品牌文字 `Reins` 位于标题栏），系统标题栏不再绘制但各平台原生窗口按钮保留；`id:mode-rail` 位于标题栏下方；主内容显示 Skills 顶层页（`id:skills-page`）；模式栏五个主入口（Skills、MCP、模型配置、历史会话、会话统计）+ 底部关于顺序正确；`id:rail-skills` 处于选中/current 状态，其余主入口（含 `id:rail-mcp`）未选中。默认这条不依赖历史数据/数据目录内容。

## SHELL-02 点击模式栏切换页面与选中态

**Given** 应用已启动在 Skills 页。  
**When** 依次点击 `id:rail-mcp`、`id:rail-providers`、`id:rail-sessions`、`id:rail-usage`、`id:rail-about`。  
**Then** 每次只显示对应页面（其他模式页面不可见/未挂载；Skills 与 MCP 页面互斥），被点击按钮变为选中/current，其余按钮清除选中；`id:rail-mcp` 进入 `id:mcp-page` 且 `id:skills-page` 不可见；about 进入后 `id:rail-about` 选中；再次点击当前模式不触发页面重载/状态重置（可用调用计数或页面内已编辑字段验证）。

## SHELL-03 历史会话页跨模式保留状态与滚动

**Given** 历史会话页已加载（有固定夹具会话列表），用户输入搜索词、切换倒序、加载到第二页、选中一条会话进入详情并滚动到某位置。  
**When** 点击模型配置模式，再点击历史会话模式返回。  
**Then** 返回后仍显示会话页（列表或详情按旧 KeepAlive 语义保留视图状态：当前详情/列表）、搜索词与倒序未清空、已加载页数与条数未减少、仍选中原会话、列表/详情滚动位置恢复；不重新发起来源探测/列表首屏请求（除非用户主动刷新）。  
**And** 在会话页加载在途时切到其他模式，返回会话页不会看到过期响应写回（请求代数/取消生效，重新加载由页面入口触发）。

## SHELL-04 非会话模式切换后重新进入

**Given** 分别在 Skills、MCP、模型配置、会话统计页完成加载。  
**When** 切到其他模式再切回。  
**Then** 页面重新进入并按该域入口重新加载状态（Skills/MCP 各自发起一次工作区读取，加载态可见；旧请求若在离场时在途，其结果被丢弃）；不错误展示上一实例的局部弹窗/表单错误；关于页页面内不持久保存清缓存成功/错误状态，应用内通知按根视图浮层生命周期处理。

## SHELL-05 关于页展示版本与工具清单

**Given** 构建的 `nsgo.yaml` 版本为 `0.3.0`，`internal/agents` 清单包含当前全部工具。  
**When** 进入关于页。  
**Then** 标题为关于 Reins，展示版本号 `0.3.0`（来自 `core.App().Version`）；若测试环境无法取得版本则显示「未知」占位且页面其余内容可用；展示支持工具产品名（按清单顺序、` / ` 连接，包含当前所有注册工具）；展示功能定位说明与清缓存说明。  
**And** 页面为单列纯文字排版：`本地缓存` 在上、`应用信息` 在下，两段同一左缘纵向堆叠，段根无卡片背景/边框/圆角（无卡片、信息井、版本或成功胶囊外壳），内容铺满可用页面宽度（不限制最大宽度）且 1200×800 内不溢出。  
**And** 不通过后端 RPC 调用取版本（无 `AppInfoService`）；关于页不含旧 `agent-labels.ts` 生成的第二份名称表。

## SHELL-06 清空缓存确认后成功

**Given** 关于页已打开；域入口 fake 记录清缓存调用并返回成功。  
**When** 点击 `id:about-clear-caches`，确认弹窗打开后点击确认按钮（`id:dialog-confirm`）。  
**Then** 确认前不调用清缓存；点击确认后进入 loading（确认按钮/取消/关闭均禁用）；域入口被调用一次；成功后弹窗关闭，发应用内普通成功通知 `about-clear-notice`（语义：缓存已清空，下次加载会话将全量重建），1 秒后自动消失；页面内不出现成功反馈槽位。

## SHELL-07 取消清空缓存与弹窗关闭

**Given** 关于页已打开，确认弹窗打开。  
**When** 分别点击取消、按 Esc、点击遮罩/关闭按钮（非 loading 状态）。  
**Then** 每种方式都关闭弹窗且不调用清缓存，不产生成功/错误通知；弹窗关闭后键盘焦点回到触发按钮 `id:about-clear-caches`；Esc 在多弹窗场景只关闭最上层（由 shared-ui 场景覆盖）。

## SHELL-08 清空缓存失败走应用内通知且弹窗可重试

**Given** 关于页确认弹窗打开；域入口 fake 第一次返回错误「清空缓存失败：磁盘忙」（或实际错误文案）。  
**When** 点击确认。  
**Then** 弹窗保持打开并恢复确认/取消/关闭可用；错误通过应用内错误通知 `about-clear-error` 展示（常驻手动关闭），弹窗内不预留错误位；不显示成功通知。  
**When** 再次点击确认且 fake 第二次返回成功。  
**Then** 弹窗关闭并发成功通知 `about-clear-notice`；原错误通知仍保留直至手动关闭；域入口被调用两次。

## SHELL-09 加载中禁止关闭清空缓存弹窗

**Given** 关于页确认弹窗打开，清缓存请求在途（fake 阻塞或用 gate 控制）。  
**When** 在请求返回前点击取消、按 Esc、点击遮罩或关闭按钮。  
**Then** 弹窗保持打开，loading 状态持续，域调用不取消、不重复发起；请求成功后按 SHELL-06 流程关闭并发 1 秒成功通知；请求失败后按 SHELL-08 发应用内错误通知并恢复按钮。

## 测试命名建议（仅命名建议，不作为覆盖证据；实际测试函数名以覆盖矩阵 §1 为准）

- `TestSHELL01StartInSkillsMode`
- `TestSHELL02ModeRailSwitchAndSelection`
- `TestSHELL03SessionsStateAndScrollPreserved`
- `TestSHELL04OtherModesReloadOnReentry`
- `TestSHELL05AboutVersionAndAgents`
- `TestSHELL06ClearCachesConfirmSuccess`
- `TestSHELL07ClearCachesCancelAndDialogDismiss`
- `TestSHELL08ClearCachesFailureStaysInDialog`
- `TestSHELL09ClearCachesBusyBlocksClose`

## 旧测试/旧行为对照

- 旧前端无独立 App 组件测试；`AboutWorkspace.vue` 行为来自代码与 `ConfirmDialog`/`DialogShell` 测试约定。
- `frontend/src/shared/lib/agent-labels.test.ts` 与 `internal/agents` TS 生成守卫在覆盖矩阵中标记退役（工具名直接从 `internal/agents` 读取，对应 SHELL-05）。
- `appinfo_test.go` 多文件版本一致性守卫退役，由 `core.App()` 单一来源保护；如保留版本断言改守 `nsgo.yaml` 单一版本（见 app-shell 功能文档 §8）。
