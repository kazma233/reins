# BDD：历史会话（sessions）

- 对应功能说明：[features/sessions.md](../features/sessions.md)
- 测试规范同 [bdd-app-shell](bdd-app-shell.md)；域入口用 fake/固定夹具替换；会话/时间线数据用固定测试对象，不读真实 HOME 会话目录（后端域测试夹具自建临时数据）。时间/防抖用 `app.Advance` 等可推进时钟。

## SESS-01 进入历史会话、来源探测与加载态

**Given** `DetectSources` 返回固定来源（含可用/不可用、sessionCount），列表首屏可延迟返回；入口记录调用。  
**When** 从模式栏点击历史会话进入。  
**Then** 首次显示来源探测加载态：`role=status`/「正在检测会话来源」「正在扫描历史会话」，不显示已用时；探测期间不渲染列表也不显示空态；探测成功后显示来源下拉（首项 `全部 · 可用来源计数和`，其余产品或名+计数，不可用来源禁用）；`bootstrapToken` 保证即使初始来源是 `all` 也发起列表首屏请求；成功渲染列表并隐藏加载态；再次切回历史会话不重复探测/首屏（状态保留，见 SHELL-03）。  
**When** `DetectSources` 失败。  
**Then** loadingSources 结束、显示来源错误 AppLoadError（错误文本优先，fallback「加载来源失败。」）带重试；仍继续尝试列表加载；显示列表区域与来源错误条并存；点击重试重新探测（retrying 态禁用）。

## SESS-02 来源切换与同源保留

**Given** 已加载来源列表、当前选中 `all`，列表有数据且选中会话/详情已加载（overview 存在），记录详情/列表入口调用。  
**When** 重新选择当前来源 `all`。  
**Then** 无请求、列表/选中/overview 保持（no-op）。  
**When** 切换到来源 `codex`。  
**Then** 清空 sessions/selectedSessionKey/overview，触发列表 replace（offset 0、limit 20、query 为防抖值、reverse、refresh:false）；来源下拉被 loading 禁用；之后重新选回 `all` 同样清空并 reload；单来源加载详情时只允许 `summary.sourceApp === selectedSource`，`all` 则按会话自身来源可加载（`canLoadDetail` 断言）。  
**When** 在来源 `codex` 下修改搜索词但不清空搜索（或切换排序）且已选中某会话。  
**Then** 不清空选中/overview（筛选稳定性），列表 replace 完成后 `selectedSummary` 可在列表找不到时回退 overview.summary（同身份）继续显示详情或保持选中语义。

## SESS-03 列表分页、追加去重与滚动加载

**Given** 固定分页数据（每页 20、totalCount、nextOffset）；初始列表无数据。  
**When** 首次加载/搜索/来源变化/排序变化触发 watcher。  
**Then** 调用 `ListSessions` replace offset 0；loading 时页头刷新按钮 Busy 并显示「刷新中」、来源/刷新禁用，不再显示列表顶部状态条或已用时，旧数据保留；无数据时显示骨架 6 卡；成功后 replace 列表、totalCount；`resultKey` 变化触发滚动回顶；空列表且 query 非空显示「没有匹配的会话。」否则「该来源下暂无会话。」。  
**When** 向下滚动到距底 ≤240px（或内容短于视口自动补拉）。  
**Then** 门控通过时调用 `ListSessions` append offset=当前 nextOffset；成功后按复合身份去重追加（同 key 新条目覆盖不挪位，新条目尾追加）；loadingMore 显示页脚「已加载 N / total」+「正在加载更多...」；追加不改变 resultKey、不重置滚动；无更多 hasMore=false 后页脚按 `已加载 N / total` → 完成态「共加载 N 条会话」；总数为 0 不渲染页脚。  
**When** 追加请求失败。  
**Then** 页脚显示 loadMoreError role=alert + 错误文案（fallback「加载更多会话失败。」）+「重试」按钮；错误未清前自动滚动/内容补拉不再触发；点击重试先清错误再 loadMore；首屏 replace 失败则 listError 显示在列表区域（AppLoadError 或等价原位错误 + 重试，fallback「加载会话列表失败。」）与追加错误分区互不混淆。  
**When** 追加请求在途时执行 replace（筛选/来源变化）或页面卸载。  
**Then** 旧追加结果/错误不写入、不复位新请求 loading；卸载后响应丢弃（requestKey null）。

## SESS-04 搜索防抖与排序切换

**Given** 列表已加载，输入框 aria-label「筛选会话」/placeholder「按标题或 Session ID 模糊搜索」。  
**When** 连续输入搜索词。  
**Then** 200ms 内只发一次新查询请求（用防抖后的 query）；请求期间页头刷新按钮 Busy「刷新中」并按即时 query 保留旧行（不显示顶部加载条或已用时）；列表 loading 时不空白闪烁；清空恢复无过滤请求；搜索词跨模式切换保留。  
**When** 点击排序切换按钮。  
**Then** reverseSessions 翻转，aria-label/title 提示随状态改变（当前默认/反向、切换提示）；触发列表 replace（带 reverse 参数，后端在过滤/分页前反转整体）；再次点击翻回；排序状态保留。  
**And** 加载/刷新中搜索与排序控件仍可交互（旧行为），变化通过 replace 作废旧请求。

## SESS-05 刷新的接管式语义与来源变化

**Given** 列表有数据、刷新按钮 `id:sessions-refresh`；`RefreshSessions` fake 可控制返回 `{sources, selectedSource, page}`，可阻塞；同时有详情已加载。  
**When** 点击刷新。  
**Then** 若 loadingSources/loadingSessions/loadingMoreSessions/refreshing 任一进行中点击被忽略；否则 takeover：在途列表请求作废、列表 loading=true/loadingMore=false、清 listError/loadMoreError、detail 请求作废、detailReloadToken 递增（若有可加载详情会稍后重载）、refreshing=true、按钮禁用且文案不变「刷新」；调用 RefreshSessions(offset 0, limit 20, debouncedQuery, reverse)。  
**When** 成功返回同 selectedSource（all→all 视为相同）。  
**Then** 更新 sources；提交 page 并更新 resultKey（滚动回顶）；detail 重新加载 overview/时间线；refreshing 复位；失败（非 stale）显示 listError fallback「刷新会话失败。」并复位。  
**When** 刷新返回不同 selectedSource（如当前不可用回退到 `codex`）。  
**Then** 更新 sources 并切换来源（store 清 sessions/selectedKey/overview），不提交本次 page；来源变化 watcher 重新 replace 拉列表；refreshing 复位；旧刷新结果不被当成新来源列表。  
**When** 刷新在途被新的列表 replace 接管（isStale true）。  
**Then** 迟到刷新结果/错误不写入，不 settle 新 loading，但 refreshing 仍复位；旧 detail 请求不落盘。

## SESS-06 列表行内容与页脚状态

**Given** 列表含多种会话摘要：有/无 models、单/多模型（含 provider）、updatedAt null/0/日期、archived/compressed、tokenUsage 存在/缺失（含 cache 命中率 null/99.6%/100%）、合并视图/单来源视图。  
**When** 渲染会话列表行（无卡片表面、行间 hairline、Gap 0，选中行为 tint 背景 + Accent 底线）。  
**Then** 标题最多 4 行省略，行本身不挂 tooltip（悬停不弹标题提示）；meta 顺序：时间（未知/格式化）、合并视图来源产品名、模型角标（无模型不占位；单模型名不带 provider；多模型 `primary +N`，tooltip 全部 `provider/model` 用「、」连接）、已归档 chip+说明 tooltip、已压缩 chip+说明 tooltip、tokenUsage `⛁ 1.4k (91.6%)` 等（无 cache→0%、prompt 0→—）；时间/用量不拆字；卡片选中态随点击切换；页脚四态优先级：loadingMore > loadMoreError > hasMore「向下滚动以加载更多」> 完成「共加载 N 条会话」> 不渲染。

## SESS-07 详情加载、占位、错误与重试

**Given** 从列表点击一个会话；`GetSessionOverview` fake 可延迟/失败/成功；详情时间线数据 fake。  
**When** 点击会话进入详情视图。  
**Then** 立即切到详情页，使用统一 `PageHeaderWithBack`：左侧仅图标返回按钮 `sessions-back`（ArrowLeft，无可见文字，可访问名称/Tooltip「返回会话列表」），紧随会话标题 `session-detail-title` 与会话 ID `session-detail-session-id`；不存在独立返回栏 `sessions-detail-bar`；先写占位 overview（summary + sourcePaths[transcriptPath]、counts null、agents []）并 loadingDetail=true（有 summary 时以占位渲染 + 加载覆盖层「正在加载会话详情...」）；overview 返回后渲染正式字段并触发时间线全量加载；期间列表→详情切换前抓拍列表滚动位置；返回列表仅切回 list 不清选中，列表原行保持选中；再次点同一会话不重调 overview；点击返回按钮回到列表恢复列表滚动位置。  
**When** detail 加载失败。  
**Then** 以 AppLoadError（fallback「加载会话详情失败。」，retrying=loadingDetail）整块替换详情；点击重试重新 invalidate 并加载；成功后错误消失、overview 变化清 filter、关闭子代理弹窗、reset 并拉取消息/事件时间线。  
**When** 没有选中任何会话。  
**Then** 无 overview 且非 loading 显示空态「请选择一个会话以查看其转录内容和元数据。」（若通过返回列表到无选中列表）。  
**And** 详情加载中/切换会话时旧 overview 响应丢弃（latest-wins/isCurrent cancelled），不把旧会话详情写进新会话；须覆盖同 selectedKey 但来源变化、切回列表再点另一条等边界。

## SESS-08 概览字段与 token 展示

**Given** overview 字段齐全/部分为空（gitBranch/cwd/时间/models/token/agents）。  
**When** 渲染详情概览。  
**Then** 标题在统一页头（`PageHeaderWithBack`）中显示完整 tooltip（单行截断）；session ID 等宽单行在页头 meta 中可 tooltip；概览卡 `sessions-overview-card` 为普通 Card（无重复标题/ID header 色带），body 直接放字段网格/工作目录/模型/Token + `Divider` + 转录文件路径，body 内没有第二层带圆角与填底的卡片/Inset（无卡片套卡片）；来源产品名；分支/工作目录空显示「未知」；时间 null/0 显示「未知」否则本地格式化；模型仅非空数组显示、`provider/model` 或 model 用「、」连接；tokenUsage 存在才显示命中率 + 输入/输出/缓存读/缓存写缩写与精确 zh-CN 千分位；transcriptPath 等宽单行尾省略且 Tooltip 展示完整路径；`sourcePaths`/`messageCount`/`eventCount` 不渲染但返回数据不报错；非 root agents 显示顶部 agent tabs（Pi 单 agent 时无 tab 组）。

## SESS-09 时间线 Tab、过滤防抖、计数标签与空态

**Given** 详情已加载，消息与事件数据固定（含可搜索文本/工具/折叠块/子代理/事件 payload）。  
**When** 查看默认「消息」tab。  
**Then** 显示消息时间线；无过滤时连续过程项按规则分组（≥2 成组，1 条裸行）；输入过滤词（placeholder 消息语义）后 300ms 防抖才生效；过滤时不分组，命中项直接展示；过滤归一化 trim+小写；底部标签无过滤「已显示 N 条消息」、有过滤「匹配 V / T 条消息」（V/T 使用未分组渲染单元数）；无命中显示「没有匹配“<filter>”的消息。」（用 trim 后原文）；清空过滤后恢复分组。  
**When** 切到「raw」tab（同一过滤词保留并立即按事件搜索应用）。  
**Then** 占位变为事件语义提示；显示事件卡片列表；无过滤计数「已显示 N 条记录」，有过滤「匹配 N 条记录」；无命中「没有匹配“<filter>”的记录。」；无事件且无过滤「当前暂无记录。」；消息无数据「当前暂无消息。」。  
**When** 详情 overview 变化（切会话/重试）。  
**Then** filter 清空、子代理弹窗关闭、两时间线 reset 并重新全量加载；旧会话在途时间线结果/错误不落入新会话（key guard 丢弃，reset 清 loading）。  
**And** 时间线加载失败分别显示消息/事件错误文案（fallback「加载会话时间线失败。」/「加载会话记录失败。」）且不自动重试；重试详情会重拉；loading 时且无数据显示 3 张骨架；空态文案仍按 filter 显示（错误与空可分离；至少错误可见且不隐藏数据/不误报无错误）。

## SESS-10 消息时间线各类项渲染与交互

**Given** 消息流包含 text（user/assistant/other）、tool 调用/结果、thinking、collapsed（上下文/命令/系统提示等）、message-error、image（data:image 与外链）、subagent_run 入口、family subagent-group、process-group。  
**When** 渲染消息时间线。  
**Then** user 文本右侧气泡、其他左侧；conversation 三类 kind 走 Markdown（GFM 表格/删除线/任务列表/单换行 `<br>`；原始 HTML `<b>`/`<script>` 转义为可见文本，不生成元素）；非 conversation 块 pre 原文；工具行默认收起：tag 文案按 toolVerb、状态颜色 error/no-result/success、summary 单行省略；点击行切换展开/收起，展开 detailText 非空才显示 pre（长内容受限滚动/换行）；thinking 折叠行默认收起，预览首非空行前 60 字符，展开走 Markdown；其他折叠展开 pre 且优先 bodyText（system_prompt 去掉首行摘要后的正文）否则 text；message-error 行常显错误文本 + 展开 detailText pre；image data:image 内联显示 + caption「图片」；外链/路径只显示引用行不发起网络请求，点击展开才显示 payload pre；过程组行显示「过程」+ 分类计数摘要（如「修改 2 · 查询 2 · 命令 1」），默认收起，展开显示子过程行且子行独立开合；时间线底部计数条；所有交互可键盘激活（Enter/Space）且按钮/可展开控件具备可见焦点/必要 aria 状态（重写按 NSGo 无障碍，至少保留可展开语义与名称）。  
**And** 时间线表面/缩进：工具行、思考/折叠块行、过程组摘要行、图片引用行与子代理入口共享 `Inset` 底色并从时间线内容左缘铺满整宽；叶子行无描边，过程组头 1pt `Line` 描边、错误行 `Danger` tint + 描边、子代理入口 `Accent` tint + 描边、展开行头 `Accent` 描边；过程组展开区有左侧 2pt `Line` guide line（外边距 10 + 内边距 10），子行缩进其下且保留各自底色；思考 Markdown 正文左右 10pt 内边距与行内文字对齐。  
**And** Markdown 外链策略：原始 HTML 不执行是硬约束；若 Markdown 含链接/图片外链，重写需明确安全处理并测试（不要静默放开外链请求破坏本地优先原则；旧实现 marked 输出 a/img 属已知边界，记录实现选择）。

## SESS-11 时间线分组细则（对应旧 timeline-group 测试全量）

**Given** 各来源形态的固定消息夹具。  
**When** 构建时间线项。  
**Then** 断言以下全部规则（迁 Go 单测 + 页面 fixture 覆盖）：
- 分离调用/结果（Pi 式）跨消息合并为一行工具：label 运行命令、summary 命令首行、status ok、detail 含命令与结果分隔符 `\n\n─── 结果 ───\n\n`；Claude 式 user 角色携带 tool_result 配对到调用行（status error 判定 `is_error`）；OpenCode 同消息 function_call+output 合并；Codex 式无 toolName 孤儿结果独立一行（status ok），未配对的调用保留 status no-result 且 detail/summary 从 JSON arguments 解析；
- 工具动词 8 条正则（含大小写）；参数摘要 9 字段优先级、字符串 JSON.parse 一层失败回退首行、对象都未命中 JSON firstLine；callInputText text→arguments→input→state 顺序；resultOutputText text→output→state.output→content；空/缺失字段切换无结果；
- Pi `subagent_run`：整消息只产生入口行（同消息其它块不渲染）；每 run 独立行且 key 唯一（并行同名 run 不覆盖）；label `agent ?? 子代理`；title task 首非空行 60 截断；失败判定 `stopReason==="error"` 或 `exitCode` 存在且非 0（1/127 等）、缺失 exitCode 为 ok；空/非法 payload 不生成入口；搜索可搜 task/stderr/errorMessage/最后嵌套消息结论、不搜 usage/model/stopReason；对应的 tool_use callId 调用块被抑制；嵌套流 `nestedMessages` 按同一分组器展开每块（thinking/tool/text 等）并保留参数/结果；
- family marker：payload `subagent_started`，session_id 缺省 message.sessionId，title 缺省「子代理会话」；marker 消息自身不进正文；子会话消息按 sessionId 入桶并收成 marker 位置的 subagent-group（不按时间交错），组内 items 可用于搜索；根流程文本保留；marker 无 sessionId 跳过；
- 文本块：连续 conversation kind 合并一个 text item（role user/assistant/other），非文本块切段；thinking 有 text 成 collapsed-block label 思考 markdown=true，空 text 丢弃；image 块 reference 非空成 image item，空 text 落 collapsed-block label image 且 payload 可搜；message_error 有 text 成 message-error（detailText 含 payload 可搜），空 text 落 collapsed-block；通用折叠标签 context_injection→上下文、local_command→命令、local_command_output→命令输出、system_prompt→系统提示、未知保留 kind；`system_prompt` bodyText 仅在非 `##` 开头且含换行时裁首行与非空，否则 undefined 不裁；text 为空的普通块丢弃；
- `groupProcessItems`：连续过程项（tool/collapsed-block/message-error）≥2 组成 process-group（key 首项+`:process`，items 保序）；单条保持裸行；text/image/subagent/subagent-group 为边界；无过程项序列不变；`processGroupSummary` 类别映射（修改/查询/命令/工具调用/思考/其他/错误）、固定顺序、只列出现类别、用 ` · ` 连接；过滤时不分组；
- `itemSearchText`：key 可搜；collapsed 只搜 text 不搜 label；image 只搜 reference 不搜 payload；message-error 搜 text+detailText；tool 搜 toolName/label/summary/detailText；text 搜 role+块文本；subagent-group/process-group 递归搜索。

## SESS-12 Raw 事件时间线

**Given** 事件列表含 lifecycle 四 kind、普通 kind、error/abort kind、不同 sessionId/payload session_id/无 sessionId、payload null/对象、summary。  
**When** 渲染事件列表。  
**Then** 卡片 kind pill 仅 error/abort（大小写不敏感）危险色；lifecycle 卡片带子代理标识；时间格式未知/本地；agent chip 仅 `eventAgentSessionId != null && != rootSessionId` 显示，label 在非 root agentOptions 中找否则 `Agent 前8`；summary 显示；payload 非 null 才显示 2 空格缩进 pre（限高内部滚动、不透传）；stable key 优先 event.sessionId → payload.session_id → root；搜索包含 id/kind/summary/sessionId/agentSessionId/payloadText；错误/空/骨架/底部计数与消息 tab 对应；过滤时不重新分组/不丢失原始匹配；排序保持后端顺序。

## SESS-13 子代理 Pi 内嵌入口与过程弹窗

**Given** Pi subagent_run 夹具（含成功/失败 exitCode、model/task/usage 各字段零值或缺失、errorMessage/stderr、nestedMessages 有/无）。  
**When** 点击入口行。  
**Then** 打开 `DialogShell` 弹窗（焦点/Esc 顶层/遮罩/返回焦点）；标题含 agent 与 nestedMessages 条数；状态胶囊失败/完成；失败有 exitCode 显示退出码；有 model 显示模型 chip；task 完整显示；用量 chips 仅 truthy 显示（输入/输出/缓存读/轮次/上下文/成本 `$x.xxxx`；0 不显示；不显示 cacheWrite）；失败原因 errorMessage 与 stderr 各自非空均显示；嵌套消息按时间线规则展开（含工具行默认收起），空嵌套显示「该运行没有留下过程消息。」；关闭弹窗不改变时间线状态；同一页多个入口各自独立弹窗/关闭行为。

## SESS-14 Family 子代理入口、agent tab 与加载弹窗

**Given** overview.agents 含 root + 子代理（含同名重复 label、未知 id），marker 子代理消息与 `GetSessionAgentMessages` fake 可延迟/失败/成功。  
**When** 查看顶部 agent tabs。  
**Then** 只列出非 root agent；label 消歧规则（唯一 label 原样；同名加 `· id前8`；未知 id 标签 `Agent id前8`；root 不出现在列表且原样保留测试）；点击 tab 不切时间线 tab、不改变过滤；只打开子代理弹窗且标题用 agent 原始 label。  
**When** 点击 marker group 行（或 tab）打开弹窗。  
**Then** 打开即清旧 items、按需调用 GetSessionAgentMessages；loading 显示「正在加载子代理内容...」；返回的 messages 经分组找第一个 subagent-group 取 items 渲染 SubagentFlow（只渲染 text/tool/collapsed-block/message-error/image，不渲染子代理入口/过程组）；标题 `子代理 · {label}`；meta 条数；无 group/空 items 显示「该子代理暂无内容。」；快速点击不同子代理时旧响应丢弃（latest-wins），加载位归属最新；失败显示错误文案（fallback「加载子代理内容失败。」）；关闭弹窗清 panel/invalidate 在途，迟到响应丢弃；overview 变化（切会话）自动关闭弹窗；标记通道/顶部 tab 共用同一实例。  
**And** 旧 `subagent-payload` 与 `agentDisplayLabel` 等纯逻辑用例由 Go 单测覆盖（runs 解析/失败判定/标签消歧）。

## SESS-15 滚动与状态保持（与 SHELL-03 联动）

**Given** 会话列表已加载并滚动、进入详情滚动到中间、切到其他顶层模式再切回。  
**When** 返回 sessions 模式。  
**Then** 恢复离开前的视图（列表或详情）、搜索/排序/来源选择、已加载分页数据、选中会话与 overview；列表滚动位置恢复；详情滚动位置恢复（记录 key 隔离：详情不把上一条会话位置套到下一条；列表从详情返回时挂载回放）；不重新 DetectSources/首屏请求；若切走时请求在途，回写被作废/代数管理不污染状态；恢复只在 offset>0 时应用（0 不写）；切离非 sessions 模式再由其他非 sessions 模式切回不会错误把已失活会话容器滚动写成 0（重写不得复现旧 capture 缺陷，需测试非 sessions 间切换不破坏保存的会话滚动位置）。  
**When** 离开 sessions 模式后又重新进入（新页面实例/状态保留）并点击会话语义；需确认 NSGo 状态所有权由 root scope 持有（见架构文档），不依赖 Vue KeepAlive。

## SESS-16 来源切换/刷新与列表竞态

**Given** 列表请求 fake 可阻塞/乱序完成（replace/append/takeover）。  
**Then** 门控（未就绪/无更多/loading/loadingMore/requestKey null）不发请求；追加中执行 replace 作废旧结果；reset 回未就绪丢弃旧结果；错误按 mode 分区（replace/append 不同错误文案）；takeover begin/commit/settle stale 时不写/不复位；`resultKey` 只在 replace/身份版本变化时改变；同 key append 不触发滚动回顶；这些旧 `createPagedList.test.ts` 24 条断言迁 Go 控制器单测并在 SESS-03/05 集成覆盖。

## SESS-17 会话删除已移除与不可用功能

**Given** 列表/详情页。  
**Then** 不存在任何会话删除按钮/菜单/确认弹窗/删除 API 调用入口（功能已明确移除，矩阵标记移出）。  
**And** 后端若仍保留旧删除函数/测试则不得暴露到新 UI；旧 `clearSelectedSession` 无 UI 调用不作为功能。

## SESS-18 加载耗时控制器（界面不展示耗时）

**Given** 共享 `LoadElapsed` 控制器的 active 状态变化。  
**Then** 控制器计时从 0 起、每 100ms 更新、1 位小数 `x.xs`；停止定格、再次加载归零、scope 销毁清理 timer 由 Go 单测覆盖；生产界面（sessions/usage）不再展示“已用时”文字，仅由按钮 Busy/骨架/进度条等关联加载态表达，UI 测试断言不存在 `已用时` 与耗时元素。

## 测试命名建议（仅命名建议，不作为覆盖证据；实际测试函数名以覆盖矩阵 §1 为准）

- `TestSESS01DetectSourcesAndLoadStates`
- `TestSESS02SourceSwitchAndSameSourceNoop`
- `TestSESS03PagedListAppendDedupAndScrollLoad`
- `TestSESS04SearchDebounceAndSortToggle`
- `TestSESS05RefreshTakeoverAndSourceFallback`
- `TestSESS06SessionCardMetaAndFooterStates`
- `TestSESS07DetailLoadPlaceholderErrorRetry`
- `TestSESS08OverviewFieldsAndTokenDisplay`
- `TestSESS09TimelineTabsFilterDebounceAndCounts`
- `TestSESS10MessageTimelineRowsAndMarkdown`
- `TestSESS11TimelineGroupingRules`（拆多子测）
- `TestSESS12RawEventTimeline`
- `TestSESS13PiSubagentEntryAndDialog`
- `TestSESS14FamilySubagentTabsAndDialog`
- `TestSESS15ScrollAndStatePreserved`
- `TestSESS16PagedListControllerRules`
- `TestSESS17NoSessionDeletion`
- `TestSESS18LoadElapsedBehavior`（共享控制器单测 `TestLoadElapsedControllerRules`；界面不再显示耗时）

## 旧测试去向

详见 [features/sessions.md §6](../features/sessions.md)：13 个 sessions 测试文件逐文件映射到 Go 单测/控制器测试 + 上述 BDD；相关 shared 测试（format/token/load-elapsed/latest-wins/infinite-scroll）见 [bdd-shared-ui](bdd-shared-ui.md)；后端 `internal/session/*_test.go` 全部保留（列表分页/搜索/排序/合并、refresh all、usage stats、service 解析文案、缓存清理/自愈、reader 行为等）。
