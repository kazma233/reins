# 历史会话（sessions）

- 功能域：sessions 顶层页（列表页 + 详情页），含来源探测、分页/搜索/排序/刷新、会话概览、消息与事件时间线、子代理查看
- 历史参考（旧 Wails/Vue 前端已于 2026-12-24 删除，仅作背景）：`frontend/src/features/sessions/**`（`SessionWorkspace.vue`、`SessionList.vue`、`SourceSwitcher.vue`、`SessionDetail.vue`、`MessageTimeline.vue`、`EventTimeline.vue`、`MessageBlockContent.vue`、`ToolRow.vue`、`CollapsedBlockRow.vue`、`MessageErrorRow.vue`、`ImageRow.vue`、`ProcessGroupRow.vue`、`Subagent*.vue`、`timeline-group.ts`、`subagent-payload.ts`、`session-selection.ts`、`session-models.ts`、`token-usage.ts`、`source-app.ts`、`session-identity.ts`、`makePagedList`/`useSessionTimeline`/`useSessionWorkspaceState`/`useProcessRowExpand`/`useKeepAliveScroll`、`api.ts`、`styles`、全部测试）、`internal/session/**`、`internal/agents/agents.go`、相关决策/context；旧页面部分文档漂移见 §7
- 壳与共享约定：[app-shell](app-shell.md)、[shared-ui](shared-ui.md)
- BDD：[bdd-sessions](../context/bdd-sessions.md)

## 1. 核心模型与边界

- **来源（SourceApp）**：`codex`、`claude_code`、`opencode`、`pi`、`grokbuild`、`zcode`、`dsh`（Hermes 不是会话来源；空来源占位不在界面出现）。产品名取 `internal/agents` 唯一清单（`claude_code → claude` 别名）；来源顺序由后端 `Sources` 注册表决定（codex、claude_code、opencode、pi、grokbuild、zcode、dsh）。
- **会话身份**：`${sourceApp}:${sourceSessionId}`（复合主键；`transcriptPath` 仅展示，不作缓存键/主键）。`selectedSummary` 解析：`selectedKey null → null`；否则在可见列表按身份 key 找；找不到回退 `overview.summary`（仅其身份 key 等于 selectedKey）；否则 null。`canLoadDetail(summary, selectedSource)`：null 拒绝；单来源要求 `summary.sourceApp === selectedSource`；合并视图 `"all"` 允许按 summary 自身来源加载；否则拒绝。`placeholderOverview(summary)` = `{summary, sourcePaths:[transcriptPath], messageCount:null, eventCount:null, agents:[]}`。
- **列表选择项**：`SourceSelection = SourceApp | "all"`；默认来源 `"all"`（合并视图）；`all` 只合并**可用**（根目录存在）来源；单来源即使不可用也尝试 reader（错误/空由 reader 决定）。
- **搜索**：后端 trim 空 → 不过滤；否则按 `Title` 或 `SourceSessionID` 小写子串包含；过滤前会加载全部摘要（非按页伪分页，性能语义需保留或明确优化）；前端仍按 offset/limit 分页。
- **排序**：`reverse=false` 默认降序（SortTimestamp 降序，同刻路径分量升序）；`reverse=true` 在过滤/分页前对整体顺序反转；合并视图按 SortTimestamp stable 重排（同刻路径分量）。
- **分页**：列表页大小 20（后端缺省 20，limit 钳制 [1,200]）；`SessionPage{sourceApp(null for all), sessions, offset, limit, nextOffset(null if !hasMore), totalCount, hasMore}`；offset 超总数钳到 total；空 sessions 空数组（非 nil）。
- **token 用量口径（列表/详情/统计共用，单一来源）**：
  - 总消耗 = input + output + cacheRead + cacheWrite（四项和）。
  - 缓存命中率 = `cacheRead / (input + cacheRead)`；分母 0 → null（显示 `—`）。
  - `formatCacheHitRate`：null→`—`；精确 1→`100%`；否则 `floor(rate*1000)/10`，整数不带小数（如 `0%`），否则 1 位小数（99.6% 不得四舍五入成 100%）。
  - `formatSessionUsage` = `⛁ ${formatTokenCount(total)} (${formatCacheHitRate(rate)})`。
  - `formatTokenCount`：|n|≥1e6 → 1 位小数 + `M`；≥1e3 → 1 位小数 + `k`；否则原数字（无千分位）；保留符号。
  - 详情精确值用 zh-CN 千分位数字串。
- **模型展示**：`formatSessionModel` 有 provider → `provider/model`，否则 model；`formatSessionModels` 按顺序用 `、` 连接全部；`sessionModelsBadge` 空→null，单个→model 名（不带 provider），多个→`primary.model +${n-1}`。
- **不提供会话删除**（决策 2026-11-11）：列表/详情无删除按钮/确认框；不要恢复旧删除能力。
- **子代理形态**：两条路径并存不可合并：Pi 旧扩展内嵌 `subagent_run` payload（`subagent-payload` 解析）与 family marker（`subagent_started` payload，由后端 marker 构造统一生成；会话族聚合）。

## 2. 工作区外壳与状态保持（列表↔详情 / 切模式）

- 历史会话页有两个整屏视图：**列表页**（`view="list"`）与**详情页**（`view="detail"`），不是左右分栏。列表页点会话进入详情；详情页使用统一 `PageHeaderWithBack`：左侧 `shared.BackButton`（仅 ArrowLeft 图标、无可见文字，可访问名称与 Tooltip 为「返回会话列表」，只切回 list，不清选中），紧随标题与会话 ID；不再有独立返回栏或重复的概览卡片标题带；列表返回后原行保持选中高亮；再次点同一会话时 `selectedKey` 不变、不重拉 overview（复用已存在 overview）。
- 状态所有权（旧 **只有 SessionWorkspace 被 KeepAlive**）：跨顶层模式切走再回来保留：来源选择、搜索词、防抖后 query、倒序、已加载分页/列表数据、总数、当前 list/detail 视图、选中会话、overview、各错误/加载态、列表与详情滚动位置；返回时不重新 `onMounted` 来源探测/首屏请求。其他顶层模式不保留（见 app-shell）。重写需在 root scope 持有这些状态/控制器（NSGo）。
- 滚动保持：离开 sessions 模式前（DOM 还在文档时）抓拍列表（key `sessions-list`）与详情（key `sessions-detail`）滚动位置；列表 `restoreOnMount=true`（从详情返回列表是重建，需要挂载回放），详情不开启（避免上一条会话滚动位置串到新会话）；列表→详情切换前也要抓拍列表 scrollTop（列表 DOM 即将销毁）；只恢复 `offset > 0`；不依赖 scroll 事件（程序化滚动可能不派发）。旧缺陷：`changeAppMode` 对所有非 sessions 目标都调用 capture（非 sessions 间切换也会碰已失活 DOM 可能写 0），重写只在**实际离开 sessions** 时抓拍（或正确隔离失活状态）。
- 离开 sessions / 卸载时列表请求 key 置 null（unmounted），阻止在途响应写回组件/store；KeepAlive 失活不算卸载。
- 详情重试：工作区层 `AppLoadError`（`detailError` fallback「加载会话详情失败。」，retrying=loadingDetail）整块替换详情，重试只递增 detailReloadToken 触发重取。

## 3. 列表页

### 3.1 页头、来源探测与加载

- 页头 `AppPageHeader`：标题「历史会话」，meta「读取各 AI 编码工具本地目录中的会话记录」；右侧控件组：来源选择（AppSelect label「会话来源」，aria-label「选择会话来源」）、搜索框（type search，aria-label「筛选会话」，placeholder「按标题或 Session ID 模糊搜索」）、倒序切换图标按钮（aria-label/title 随状态：当前默认/反向切换提示）、刷新按钮（`aria-label="刷新会话来源"`，文案「刷新」；加载时 BusyLabel「刷新中」并禁用，使用 `shared.BusyButtonMinWidth` 保留宽度，min-width 88）。
- 首次进入 `retryDetectSources`：loadingSources true、清 sourceError；调用 `DetectSources` → 成功写 sources；失败 sourceError=`extractErrorMessage(err,"加载来源失败。")`；finally 收 loadingSources false；无论探测成功/失败随后 `bootstrapToken++` 强制触发列表 watcher 首屏加载（即使初始 selectedSource 等于默认 all，setter 同值 no-op 不会触发 watcher）。
- 探测中（loadingSources）不渲染列表（避免空态/加载并存），正文居中加载态：`role=status`；aria-label「正在检测会话来源」；进度条 + 「正在扫描历史会话」（reduced-motion 静态轨道/文案），不显示耗时数字；探测错误条 `AppLoadError` 在正文上方常驻，retrying=loadingSources，重试 `retryDetectSources`。
- 来源选项：首项 `all` label `全部 · {availableCount}`（仅 available 来源 sessionCount 之和）；其余按后端顺序 label `{formatSourceAppName} · {count}`，不可用 `disabled`；切换来源禁用条件 refreshing || loadingSources || loadingSessions || loadingMoreSessions；**没有**“来源列表变化后自动回落” watcher（只有刷新返回 result.selectedSource 才切来源）；同值切换 no-op 保留列表/选中/overview；不同值清空 sessions/selectedKey/overview 后触发列表 replace；同源筛选/排序变化不清选中详情（`selectedSummary` 两级回退保留 overview）。

### 3.2 列表请求与刷新

- 搜索输入 `sessionQuery` 即时更新，`refDebounced(200)` 生成请求 query；排序 `reverseSessions` 默认 false。框架为 `createPagedList`（见 shared-ui）：
  - `requestKey = unmounted ? null : "${source}::${debouncedQuery}::${reverse?desc:asc}"`（内部再拼 `::version`）；`fetchPage(offset)` 调 `ListSessions(source,{offset,limit:20,query,reverse,refresh:false})`；`nextOffset` 缺失回退 `offset + items.length`；`items = sessions ?? []`；`totalCount` 缺失回退 items.length；
  - `apply replace` 全量替换 sessions，`append` 追加按身份去重（Map 按已有顺序 set：同 key 新条目覆盖旧条目但保持原位置，新 key 追加尾部）；`onError` 分 replace/append 两区：`listError` fallback「加载会话列表失败。」，`loadMoreError` fallback「加载更多会话失败。」；
  - `sessionList.loading` 同步到 store loadingSessions；`replace()` 接管在途 append（旧请求结果/错误/loading 都失效）；`resultKey` 由 replace/身份变更 version 改变，append 不变。
- **刷新（takeover）**：点击刷新，前置防重入 `loadingSources||loadingSessions||loadingMoreSessions||refreshing` 直接 return；`const request=sessionList.takeover()`（先 invalidate 在途 + 捕获 key/isStale）；refreshing=true；request.begin()（列表 loading=true、loadingMore=false）；清 listError/loadMoreError；detailLoad.invalidate(); detailReloadToken++（当前可加载的详情会重拉 overview 并连带重拉时间线）；调用 `RefreshSessions(source,{offset:0,limit:20,query:debouncedQuery,reverse})`：
  - 过期（isStale）return；
  - 成功：`store.setSources(result.sources ?? [])`；`nextSelection = result.selectedSource ?? "all"`；若 nextSelection !== 当前 source → `store.setSelectedSource(nextSelection)` 后直接 return（当前页结果不提交，来源变化 watcher 重新 replace；此时 store 已清 sessions/selectedKey/overview）；否则 `request.commit(page)` 应用并更新 resultKey（触发列表回顶）；
  - 失败非 stale：`listError=`extractErrorMessage(err,"刷新会话失败。")`；
  - finally 非 stale `request.settle()`；无论是否 stale `refreshing=false`。
  后端 RefreshSessions 只清内存目录/reader 内存缓存（`RescanSessionCachesInner`），重新 DetectSources（进程内目录）再 ListSessions(refresh=false)；不清持久摘要/行/用量缓存（靠 mtime 自失效）；单来源不可用回退首个可用来源否则 Codex；all 视图保持 all；返回 sources + page。
- **加载更多**：无限滚动阈值 240px（距底 ≤240 触发）；`canLoadMore` 门控 = 机器 canLoadMore（nextOffset 非空、hasMore、!loading、!loadingMore）且页面门 `!loadMoreError`；`autoFillDeps` = loading/loadingMore/hasMore/loadMoreError/sessions.length/queryKey/reverse/sourceKey，挂载/deps 变时自动 check 内容短于视口自动补拉；错误未清停止自动重试；重试按钮点击先清 loadMoreError 再 loadMore（机器门控不含 error）。追加成功后 `nextOffset` 推进，resultKey 字符串不变（不触发滚动回顶）。
- 列表展示：
  - loading 时不显示列表顶部状态条/耗时提示；加载态由页头刷新按钮 Busy（「刷新中」，保留宽度）与禁用、选择/搜索禁用以及无数据时骨架卡表达；有旧数据保留旧行（不清空），不闪空态。
  - 骨架 `loading && !sessions.length`：6 条骨架行（title 线 + meta 线，行间 hairline，无卡片表面）；空态 `!loading && !sessions.length`：有 query.trim()「没有匹配的会话。」否则「该来源下暂无会话。」；列表容器累计 busy 语义（旧 aria-busy loading||loadingMore）。
  - 列表行（button，key 身份，无卡片表面、行间 hairline、Gap 0、行内边距 10/14）：标题最多显示 4 行省略；行本身不挂 Tooltip（不随每项弹出标题提示）；meta 行顺序：更新时间（formatTimestamp，null/0→「未知」）；合并视图显示来源产品名；模型角标（无模型不占位；单 model 名，多 `primary.model +N`，title 全部模型 `provider/model` 用、连接，角标不带 provider）；`archived` chip「已归档」+ tooltip 工具归档语义（warning）；`compressed` chip「已压缩」+ tooltip 压缩存储需解压（中性）；tokenUsage 存在显示 `⛁ 缩写总量 (命中率)`（等宽数字靠右可换行）；时间/用量不拆字。选中行 active 态（tint 背景 + Accent 底部 hairline）。
  - 页脚按优先级：loadingMore → `已加载 N / total` +「正在加载更多...」；loadMoreError → role=alert 错误 +「重试」按钮（手动重试）；hasMore → `已加载 N / total` +「向下滚动以加载更多」；否则 totalCount>0 → `共加载 N 条会话`（右对齐）；无数据/无总数不渲染。
  - 滚动回顶：watch resultKey（replace/身份变化 version 变化时）在 nextTick 将列表容器 scrollTop 置 0；append 不触发。
- 列表页头显示/刷新/搜索防抖等旧 CSS 细节可重设计，但状态/文案语义、行为时序、选中/滚动保持、错误分区必须保留。

## 4. 详情页

### 4.1 加载与概览

- 详情 watch `[detailReloadToken, selectedSessionKey, selectedSource, selectedSummary.sourceSessionId]`：每次先 `detailLoad.invalidate()`（作废旧请求、清 error/loading）；summary 不存在/不可加载 → 清 overview、loading false；否则 `detailLoad.run({fetch: async()=>{ setOverview(placeholderOverview(summary)); return GetSessionOverview(summary.sourceApp, summary.sourceSessionId)}, apply:setOverview, failureText:"加载会话详情失败。", isCurrent: ()=>!cancelled})`；`onCleanup` 置 cancelled=true；loading 桥接 store。overview 变化后时间线 watch 重置并加载。
- 状态：`!overview && loading` → 详情骨架 3 块（概览块含 summary 网格占位、时间线块、消息块）；`!overview && !loading` →「请选择一个会话以查看其转录内容和元数据。」；有 overview 且 loading → 仍渲染完整详情（旧 aria-busy + 底部「正在加载会话详情...」覆盖层，不显示耗时数字）；view 有 detailError → 工作区整块 AppLoadError 带重试。
- 概览字段：
  - 页头统一 `PageHeaderWithBack`：返回按钮 `sessions-back` + 会话标题 `session-detail-title`（RoleHeader 一级，单行截断 + tooltip 完整标题；未加载时占位「会话详情」）+ 会话 ID `session-detail-session-id`（等宽单行 + tooltip）；概览卡为普通 `shared.Card`（`sessions-overview-card`），无 header 色带，body 直接排字段网格/工作目录/模型/Token、`Divider` 与转录文件路径，不再在 body 内包一层带圆角填底的 Inset/卡片，避免卡片套卡片；
  - 来源（产品名）；分支（空/未知→「未知」）；创建/更新时间（formatTimestamp 未知）；工作目录（未知）；模型列表仅非空才显示，`provider/model` 或 model 以 `、` 连接；
  - Token 消耗仅在 tokenUsage 存在时显示：命中率 + 输入/输出/缓存读/缓存写（缩写 + 精确 zh-CN 千分位）；
  - 转录文件路径（等宽单行尾省略，悬停/聚焦 Tooltip 展示完整路径）；
  - 非 root 的 `agents` 作为顶部 agent tab（Pi 单 agent 时为空隐藏）；`sourcePaths/messageCount/eventCount` 当前不渲染但 wire 字段保留；`messageCount/eventCount` 可 null。
- 概览变化必须：清空 `timelineFilter=""`、关闭子代理弹窗（invalidate 在途请求 + 清 panel）、reset 两个时间线 loader 并立即重拉。

### 4.2 Tab、过滤与时间线数据

- 时间线 tab 默认「消息」，另一项「raw」；同一 `timelineFilter` 输入在两个 tab 间保留，立即按当前 tab 过滤；filter 提示时：消息页「按消息内容、工具名、块类型筛选」，raw 页「按记录类型、摘要、载荷筛选」；`refDebounced(300)` 后生效；归一化 `trim + toLocaleLowerCase("zh-CN")`。
- 消息/事件全量加载（无分页/加载更多）：`createTimelineLoader`：detailKey=`${sourceApp}:${sourceSessionId}` 或 null；两个独立 loader（messages fallback「加载会话时间线失败。」，events fallback「加载会话记录失败。」）；load 在 key null 或 loading 中 no-op；成功/失败仅 key 仍等于捕获 key 才写 items/error；finally 仅 key 匹配清 loading；reset 清 items/loading/error。overview watch immediate：先 reset 两 loader；detailKey 非空同时发起 messages/events 全量拉取；不需要 detail 时抛对应「时间线加载缺少会话详情。」/「记录加载缺少会话详情。」。
- 消息单元：`buildTimelineItems(messages)` 产出未过滤渲染项；过滤后 `visibleItems = timelineItems.filter(itemSearchText包含filter)`；`displayItems = filter空 ? groupProcessItems(visibleItems) : visibleItems`（筛选时不分组，命中项直接可见）；底部计数标签用**未分组** visibleItems：无过滤 `已显示 N 条消息`，有过滤 `匹配 V / T 条消息`（T=未过滤单元数）；事件无过滤 `已显示 N 条记录`，有过滤 `匹配 N 条记录`；空态：有过滤 `没有匹配“<filter>”的消息。`/`没有匹配“<filter>”的记录。`；无过滤 `当前暂无消息。`/`当前暂无记录。`。
- 消息/事件错误：各自错误文案在列表前/独立显示，不自动重试；重试详情（overview 重取）会 reset+重拉；错误与空态可能同屏（旧实现，重写可把错误作为优先/独立态但不得隐藏错误）。
- 事件预处理：`sessionIdFromPayload` 仅对象且 `session_id` 为字符串；`eventSessionId = event.sessionId ?? payload.session_id`；`eventStableKey = "${eventSessionId ?? "root"}:${event.id}"`；subagent lifecycle 闭集四 kind：`subagent_started/spawned/closed/notification`；`payloadText = renderPayload(payload)`（null/undefined→null，否则 JSON 2 空格）；searchText 包含 id/kind/summary/sessionId/agentSessionId/payloadText（normalize trim lower、过滤空、`\n` join）。
- 事件卡片：kind pill（`/error|abort/i` → danger，其余中性）；时间 formatTimestamp；子代理 lifecycle 卡片加标识；`agentSessionId != null && != rootSessionId` 显示 Agent chip（value agentLabel(agentSessionId, agentOptions)）；summary；payloadText 非空显示 pre（等宽/限高滚动/overscroll contain）；底部 visibleEventLabel 仅 filteredEvents>0 显示。

### 4.3 时间线分组规则（`timeline-group.ts`，必须完整迁移）

**block kind**：对话文本 `text`/`input_text`/`output_text`（仅这些走 Markdown）；工具调用 `tool_use`/`function_call`；工具结果 `tool_result`/`function_call_output`；其他（thinking、image、message_error、context_injection、local_command、local_command_output、system_prompt、subagent_run、compactionSummary、patch、file、unsupported…）。`blocksOf(message)=message.blocks ?? []`。

**构建流程**：
1. 预扫 `subagentCallIds`：所有消息 blocks 中 `kind==="subagent_run"` 且 `toolCallId` 非空；对应 tool call 块不再生成工具行（由子代理入口代表）。
2. 预扫 family marker：消息 blocks 中首个 payload 对象 `type==="subagent_started"`：`sessionId = string payload.session_id ?? message.sessionId`（无则跳过该 marker）；`title = 非空 trim payload.title 否则「子代理会话」`；`markers[message.id]`、`childSessionIds` 集合。
3. 分区：marker 消息进 mainFlow（后续只渲染为 group 入口，不当正文）；非 marker 且 `message.sessionId ∈ childSessionIds` 进 buckets[sessionId]；其余 mainFlow。
4. mainFlow 顺序处理：marker 消息 → 取出该 session bucket（可为空）用独立 pending 调 processMessage 得 inner，push `subagent-group{key:"${message.id}:group", label, sessionId, items:inner}`（子消息不与根交错；inner 仅用于搜索索引）；其他消息 `processMessage(message, items, subagentCallIds, sharedPendingCalls)`（工具调用/结果跨根消息配对，pending 共享）。

**processMessage**：
- 含 `subagent_run` 块的消息：整条消息只走 pushSubagentEntry 并 return（同消息其他块不渲染）；filter 后每个 run 块（index 为过滤后序号）：
  - payload 必须对象、`runs` 非空数组；过滤非对象项；字段解析（类型不符 undefined）：`agent/agentSource/task/model/stopReason/exitCode/stderr/errorMessage/usage/nestedMessages`；`nestedMessages` 非数组→[]；过滤后空 runs → 不产生入口（解析失败无入口）。
  - 每个 run 一行 `subagent{key:"${msg.id}:subagent-${blockIndex}-${runIndex}", label: run.agent ?? "子代理", status: isFailedSubagentRun(run) ? "error":"ok", title: task 首非空行 trim 截 60（超过加…）非空否则 null, run}`。
  - `isFailedSubagentRun`：`stopReason==="error" || (exitCode !== undefined && exitCode !== 0)`；无 exitCode 不判失败；stopReason error 且 exitCode 0 仍失败；入口与弹窗共用。
- 块遍历（保序）：
  - 累积 `conversationText` 块（text/input_text/output_text），遇到任何非文本块或消息结束先 flush：非空则 push `text{key:"${id}:text-${items.length}"（位置计数）, role: user?user:assistant?assistant:other, message, blocks:textBlocks}`（只含本轮累积 text blocks，连续文本合并）。
  - thinking 块：flush；仅 `block.text` 真值 push `collapsed-block{key:"${msg.id}:${blockIndex}", text, label:"思考", markdown:true}`；空 text 忽略。
  - tool call 块：flush；`toolName=block.toolName ?? "tool"`；`callId=block.toolCallId`；若 callId ∈ subagentCallIds → 跳过；否则 `makeToolRow`：
    - key `${msg.id}:${blockIndex}`；label=`toolVerb(toolName)`（正则顺序见下）；summary=`argumentTextFromBlock(block) ?? ""`；detailText=`callInputText(block)`；status="no-result"；入 items；callId 非空记 `pendingCalls[callId]=row`（后出现同 id 覆盖）。
    - `toolVerb` 正则忽略大小写顺序：`read|view|cat`→已读取；`bash|shell|terminal|exec|command`→运行命令；`edit|write|apply|str_replace|save`→已编辑；`grep|search|rg|find`→已搜索；`ls|list|glob|tree`→已列出；`web|websearch|search_web|fetch|browser`→已检索网页；`todo|todowrite|plan`→更新计划；`subagent|task|agent`→子代理；否则原 toolName。
    - `argumentTextFromBlock`：payload 对象取 `payload.arguments ?? payload.input ?? null` 交 `argumentObject`：字符串尝试 JSON.parse 再递归，失败 `firstLine(str)`；非对象 null；对象按 `ARGUMENT_OBJECT_KEYS = [command,file_path,path,filename,url,query,pattern,description,prompt]` 首个非空 trim 字符串 `firstLine`；都不命中 `firstLine(JSON.stringify(args))`；`firstLine(text,max=80)` 取首个非空 trim 行，超长截断加 `…`。
    - `callInputText`：`block.text` 真值优先；否则对象 payload `arguments` → `input` → `state` 依次 `stringifyValue`；stringifyValue：string 原样，null/undefined null，否则 JSON.stringify(2) 异常回退 String。
  - tool result 块：flush；按 callId 查 pending：
    - 命中 `applyResultToRow`：`status = resultIsError(block) ? "error":"ok"`（`block.isError===true` 或 payload.is_error===true）；`detailText = 原 detailText + "\n\n─── 结果 ───\n\n" + resultOutputText(block)`（为空则直接结果文本）；从 pending 删除（只配一次）。
    - 未命中（孤儿/乱序）：独立工具行 key `${msg.id}:${blockIndex}`，toolName 块自身或 "tool"，label=toolVerb，summary=""，detailText=`resultOutputText`，status error/ok。
    - `resultOutputText`：block.text 真值；否则 payload 对象依次 `output` → `state.output`（state 为对象）→ `content` stringifyValue。
  - image 块：`reference = block.text?.trim()`；非空 → flush 并 push `image{key:"${msg.id}:${blockIndex}", reference, payload:block.payload}`（不序列化 payload base64）；空/空白落入通用折叠逻辑（用 payload 文本生成 label `"image"` 的 collapsed-block）。
  - message_error 块：`errorText=block.text?.trim()`；非空 → flush push `message-error{key, text:errorText, detailText: stringifyValue(payload) ?? ""}`；空落入通用折叠。
  - 其余块：flush；`text = block.text ?? stringifyValue(block.payload)`；仅 text 真值 push `collapsed-block{key, text, label: COLLAPSED_BLOCK_LABELS[kind] ?? kind, markdown:false, bodyText: collapsedBodyText(kind,text)}`；映射 `context_injection`→上下文、`local_command`→命令、`local_command_output`→命令输出、`system_prompt`→系统提示；`collapsedBodyText`：仅 system_prompt 且 `!text.startsWith("##")` 且含 `\n` 时去首行（拼接摘要）并去后续前导空行；body 非空才返回，否则 undefined（展开回退 item.text）；text 空则整块丢弃。

**过程分组 `groupProcessItems`**：`isProcessItem` 仅 tool/collapsed-block/message-error；text/image/subagent/subagent-group 是边界。顺序遍历，连续过程项累积；遇到非过程项先 flush：连续 1 条保持裸行（不包组）；连续 ≥2 条 push `process-group{key:第一项.key+":process", items}`；无过程序列不变。组摘要 `processGroupSummary`：类别固定顺序 `修改`（edit/write/apply/str_replace/save 全串正则匹配）、`查询`（read/view/cat/grep/search/rg/find/ls/list/glob/tree/web/websearch/search_web/fetch/browser）、`命令`（bash/shell/terminal/exec/command）、`工具调用`（其余 tool）、`思考`（collapsed-block label=思考）、`其他`（其他 collapsed-block）、`错误`（message-error）；只列出现类别 `${label} ${count}` 用 ` · ` 连接。

**itemSearchText**：每段 trim + lower("zh-CN")，过滤空，`\n` join；首段含 `item.key`；text=role + 各 block.text；tool=toolName/label/summary/detailText；collapsed-block=text（不含 label）；message-error=text/detailText；image=reference（不索引 payload）；subagent=label/title/task/stderr/errorMessage + 嵌套消息最后一条 blocks.text 以 `\n` 拼（不索引 usage/model/stopReason/agentSource/参数）；subagent-group=label + 递归 items；process-group=递归 items。

### 4.4 时间线渲染与交互

- `MessageTimeline`：错误 p、骨架（loading 且无 items：3 张骨架）、空态 muted p、`.flow` 按 item.kind：
  - text：role user → 右侧气泡容器 `flow-user`，否则左侧 `flow-text`；对 item.blocks 每个 block 渲染 `MessageBlockContent`（kind/contentText=block.text ?? ""）；
  - tool → ToolRow；collapsed-block → CollapsedBlockRow；message-error → MessageErrorRow；process-group → ProcessGroupRow；image → ImageRow；subagent → SubagentEntryRow；subagent-group → SubagentGroupRow（emit open)；底部 `.detail-pagination` 始终显示 visibleMessageLabel。
- **Markdown（MessageBlockContent）**：仅 conversation 三 kind 走 marked GFM：`gfm:true, breaks:true`（表格/删除线/任务列表；单换行 `<br>`）；原始 HTML 一律转义 `& < >` 为可见文本（不生成元素/脚本；测试钉住）；其他 kind 直接 `<pre>` 原文；`.message-markdown` 支持标题/代码块横向滚动/表格/链接图片；安全策略保留“原始 HTML 不执行”，注意 Markdown 语法链接/图片旧实现仍由 marked 输出 a/img（重写需决定是否额外限制外链；不要引入原始 HTML 注入）。
- **时间线表面与展开缩进（视觉契约）**：工具行、思考/折叠块行、过程组摘要行、图片引用行与子代理入口都以语义 `Inset` 底色形成连续块面，并从时间线内容左缘铺满整宽，内部 10pt 水平内边距让块面左缘与正文左缘对齐；叶子行无描边，过程组头 1pt `Line` 描边、错误行 `Danger` tint + `Danger` 描边、子代理入口 `Accent` tint + `Accent` 描边；展开中的行头改用 `Accent` 描边。过程组展开区左侧以 10pt 外边距 + 2pt `Line` 竖线 + 10pt 左内边距的 guide line 缩进子行，子行仍保持各自叶子底色与独立开合。
- `ToolRow`：默认收起；点击整行切换；tag label（颜色 error→danger、no-result→warning、其余 success），summary 单行省略，chevron ▸/▾；展开且 detailText 非空显示 pre（max-height 320、overflow auto、pre-wrap）；旧无 aria-expanded；展开态加 `Accent` 描边。
- `CollapsedBlockRow`：默认收起；preview=首个非空行 trim 前 60 字符（无省略号）；tag label；展开：markdown=true（思考）走 MessageBlockContent kind="text"（Markdown）并左右留 10pt 内边距与行内文字对齐，否则 pre `bodyText ?? text`。
- `MessageErrorRow`：默认收起；aria-expanded；常显红框/底 + tag 错误 + text + chevron；展开 pre detailText。
- `ProcessGroupRow`：默认收起；aria-expanded；tag 过程 + summary + chevron；展开在左侧 guide line 内渲染组内各 ToolRow/CollapsedBlockRow/MessageErrorRow（子项各自可再展开）。
- `ImageRow`：`reference.startsWith("data:image/")`（大小写敏感）→ 内嵌 `core.Image`/img（alt 会话中的图片 max-width 100%/max-height 320/1px 10% 黑 outline/圆角/底色）+ caption「图片」；非 data 引用（外链/路径/其他）不发请求：显示引用行按钮（tag 图片 + reference 单行省略 title + chevron，块面同叶子行），展开显示 `payloadText`（展开时才 JSON.stringify(payload,2) 或字符串）；初始不渲染 payload/不显示外链。
- 过程行展开状态行局部默认收起（toggle）；保留交互；重写可改用 NSGo Collapsible/Core 状态但默认收起/逐项开合语义一致。

### 4.5 子代理

**Pi 内嵌 `subagent_run` 入口（SubagentEntryRow + SubagentProcessDialog）**
- 入口行：badge 子代理 strong、item.label、状态胶囊 失败/完成（error/ok）、title 单行省略、chevron；点击打开本地弹窗。
- 弹窗（DialogShell）：title `子代理过程 · {run.agent ?? "子代理"}（{nestedMessages.length} 条消息）`；头部徽标 agent、状态胶囊、失败且有 exitCode 显示「退出码 N」、run.model 显示「模型 {model}」；任务 `task` 真值显示完整（pre-wrap）；用量 chips 仅 truthy 显示：输入/输出/缓存读/轮次/上下文（formatTokenCount）、成本（number 或 cost.total，`$${toFixed(4)}`）；不显示 cacheWrite；失败原因 errorMessage 非空先 pre（stderr 样式），stderr 非空再渲染一个；嵌套消息用 `buildTimelineItems(run.nestedMessages)` 完整走同一分组器，非空渲染 `SubagentFlow`，空显示「该运行没有留下过程消息。」；弹窗关闭/重开重来，无后端请求（数据来自 run payload）。
- `SubagentFlow`：只读 `.flow`；分发 text/tool/collapsed-block/message-error/image；不渲染 subagent/subagent-group/process-group；不做过程分组。

**Family marker 子代理（SubagentGroupRow + SubagentGroupDialog）**
- 主时间线 marker → `subagent-group` 行：badge 子代理 strong + label + chevron（不显示状态/条数；is_error 未填），点击 emit open(sessionId,label) 给 SessionDetail。
- 顶部 agent tab：`agentOptions = (overview.agents ?? []).filter(!isRoot)`；每个 tab label `agentDisplayLabel(sessionId, agentOptions)`：在 agents（传入即非 root 列表）按 sessionId 找；无 match 或 isRoot → `agentLabel`（无 match 回退 `Agent ${id前8}`）；非 root 且同名 label 重复（同 label 的 agents count>1）→ `label · id前8`；唯一原样。点击 tab 不切换/不过滤时间线，只打开同一弹窗（标题用原始 `agent.label`，不是消歧文本）。
- 弹窗状态：`subagentPanel{sessionId,label}|null`、`subagentItems`、`subagentLoad latest-wins`；`openSubagentDialog`：需 activeDetail；设 panel；清空 items；`subagentLoad.run`: fetch `GetSessionAgentMessages(detail.summary.sourceApp, detail.summary.sourceSessionId, sessionId)` 后用 `buildTimelineItems(agentMessages)` 找第一个 `subagent-group` 取 `.items`（无则 []），apply items，failureText「加载子代理内容失败。」；快速切换 latest-wins 丢弃旧；关闭 invalidate 并清 panel；overview 变化自动关闭。
- 弹窗 DialogShell：title `子代理 · {label}`；loading →「正在加载子代理内容...」；error →错误文案（无内联重试，关闭重开可重试）；否则 meta `{items.length} 条消息`（实际渲染项数）、items 非空 `SubagentFlow`，空「该子代理暂无内容。」；弹窗尺寸可重设计（旧覆盖 DialogShell 宽度与高度适配长消息）。
- 入口行与 agent tab 共用同一实例；重写保留“按需后端拉全量 + 分组取第一条 subagent-group”契约或等价后端返回，不依赖已加载时间线。

## 5. 后端方法映射（session 9 个）

| 方法 | 语义/关键规则 |
|---|---|
| `DetectSources` | 并行探测 7 来源，存在的根 available 并回填进程内 catalog；返回 `[]SourceStatus{app, available, rootPath, sessionCount, note}`；任一探测 error 整调用 error；顺序注册表顺序；note 文案保留；只读不写。 |
| `ClearSessionCaches` | 清进程内目录 + reader 内存层 + summary DB (`~/.reins/session-summary-cache_v5.db`) + rows DB (`~/.reins/session-rows-cache_v1.db`) + usage-day-cache 整表 (`~/.reins/usage-day-cache_v3.db`)；原文件不动；下次按需全量重建；UI 入口只在关于页（见 app-shell） |
| `ListSessions` | 参数：sourceApp（`all` 或合法 SourceApp，非法由 `ParseSourceSelection`/`ParseSourceApp` 报错文案保留）；offset 缺省 0；limit 缺省 20 钳 [1,200]；query 缺省 ""；reverse 缺省 false；refresh 缺省 `offset==0`，显式传 false 优先；`ListSessionsInner` refresh=false 若缓存路径失败自动 refresh=true 重试一次，仍失败报 `Failed to load cached session page: <err>`；返回 page；合并视图按可用来源合并；reverse 在过滤/分页前；query 过滤全量摘要；`sourceApp` 对 all 为 null；空数组非 nil；totalCount/nextOffset/hasMore 规则见 §1 |
| `RefreshSessions` | 清内存 catalog+reader cache（`RescanSessionCachesInner`）→ `DetectSourcesInner`；单来源请求若不可用回退首个可用否则 Codex；合并保持 all；再 ListSessions(refresh=false)；返回 `{selectedSource(null=all), sources, page}`；不清持久缓存 |
| `GetSessionOverview` | `ParseSourceApp`（`all` 不属于 SourceApp，`Unsupported source app: all` 等文案保留）；reader.ParseOverview；返回 `SessionOverview{summary, sourcePaths, messageCount?, eventCount?, agents}`（agents 含 root+子代理；sourcePaths 族成员；messageCount/eventCount 可 null）；取数失败不缓存错误 |
| `GetSessionMessages` | ParseSourceApp → reader.ParseMessages；全量返回（无分页）；`SessionMessage{id, role, timestamp, blocks[], model?, sessionId?}`；blocks 数组（空非 nil）；供前端完整分组/配对 |
| `GetSessionEvents` | ParseSourceApp → reader.ParseEvents；全量；`SessionEvent{id, kind, timestamp, summary, payload, sessionId?}` |
| `GetSessionAgentMessages` | ParseSourceApp → reader.ParseAgentMessages(source, sourceSessionID, agentSessionID)；family 来源返回 marker + agent 完整消息；不支持独立子会话的来源专门 error；前端取第一个 subagent-group items |
| `GetUsageStats` | 摘要/用量见 [usage.md](usage.md)；并行调各来源 UsageDays，任一 error 整调用 error；只返回可用且有数据的来源，按 Sources 注册顺序 |

**后端数据与缓存约束（必须保留）**：
- `SessionSummary`：title 无截断（空回退 sourceSessionId，后者缺失从文件名 stem 派生）；cwd/gitBranch/createdAt/updatedAt 可 null；transcriptPath 展示；tokenUsage 可省略；models 恒数组；archived/compressed bool。
- Token：`input` 不含缓存读；`output` 含 reasoning；`cacheWrite` 仅 Anthropic 系有，OpenAI 系恒 0；各 reader 归一；模型计数 `ModelTally` 按次数降序同次首次出现序、family 合并 count 0 排后；主模型是首项。
- Sources 注册表驱动：根目录/探测/缓存清理/用量采集统一；`DetectNote` 文案保留（wire 契约但 UI 未展示）；`ParallelCollect` 保序，panic 折叠 `<label> thread panicked`；`Root` 重定向（CODEX_HOME、CLAUDE_CONFIG_DIR、PI_CODING_AGENT_DIR、GROK_HOME、DSH_HOME 等）每命令读取环境；历史会话发现跟随重定向（session roots follow redirect）；Hermes 不在会话来源。
- Catalog/分页：`DetectSourcesInner` 缓存 catalog；availableSources 只含存在根；排序规则 sortEntries；伪分页仅对当前页按需 ParseSummary（摘要为 nil 来源如 Pi 才补）；过滤时全量摘要；持久缓存 mtime 自失效（不靠清空）；SQL 来源（opencode/zcode）usage-day cache 带采集日校验跨午夜失效；JSONL 单文件失败跳过记日志不阻断；任一来源 UsageDays error 整调用 fail-fast。
- marker 构造：后端唯一生产点生成 `SessionMessage{role:"assistant", blocks:[{kind:"output_text", text:"Sub-agent session: <title>\n<sessionId>", payload:{type:"subagent_started", session_id, title, extras}}], sessionId}`；事件 kind `subagent_started`、summary `Sub-agent session started: <title>`。前端依赖此 payload 契约。

## 6. 旧前端测试与迁移去向

| 旧测试文件 | 迁 Go/BDD 行为（必须保留断言/边界） |
|---|---|
| `MessageBlockContent.test.ts`（4） | Markdown GFM 表格/删除线/任务列表、原始 HTML 转义、单换行 `<br>`、非文本块 pre 不解析 → sessions 文档渲染行为测试/BDD |
| `createPagedList.test.ts`（24） | 分页状态机全部行为 → Go 分页控制器单测（见 shared-ui）；sessions BDD 覆盖列表/详情集成 |
| `session-detail-helpers.test.ts`（10） | event stable key/agent sessionId/payload session_id、lifecycle 闭集、agentDisplayLabel 消歧与 root → Go 单测 |
| `useProcessRowExpand.test.ts`（1） | 默认收起/切换 → BDD 行开合交互（或 Go 行状态控制器） |
| `useSessionTimeline.test.ts`（5） | timeline loader null key no-op、并发门、身份变化丢弃、错误仅匹配写、reset 清 → Go loader 控制器单测 |
| `useSessionWorkspaceState.test.ts`（3） | 切来源失效列表/选中/overview、同来源 no-op 保留、append 按身份去重覆盖保序 → Go store/控制器单测 + BDD |
| `session-selection.test.ts`（11） | resolveSelectedSummary/canLoadDetail/placeholderOverview 全部边界 → Go 单测 |
| `session-models.test.ts`（6） | 模型单条/多条/角标/全部拼接 → Go 单测 |
| `source-app.test.ts`（2） | 来源产品名经 agents 别名解析且不为原始 id → Go 测试（直接 `internal/agents`；不再依赖生成 TS） |
| `subagent-payload.test.ts`（3） | runs 解析字段、isFailedSubagentRun（0/缺失/非 0/stopReason error）、空 runs null → Go 单测 |
| `timeline-group.test.ts`（23） | 全部 21+ 个 buildTimelineItems/groupProcessItems/processGroupSummary 用例（配对/孤儿/子代理入口/嵌套流/family group/搜索文本/标签/裁摘要/message-error/分组边界/摘要计数）→ Go 单测逐条迁，不缩水 + sessions BDD 渲染集成 |
| `token-usage.test.ts`（11） | 总消耗/命中率/prompt 0/格式化 floor 99.6 不四舍五入/formatSessionUsage/缓存读 0/占位 → Go 单测（shared/token） |
| 相关 shared 测试（format/infinite-scroll/use-load-elapsed/latest-wins） | 见 shared-ui 文档迁移去向；加载耗时仅保留 Go 控制器单测，生产界面不展示耗时；sessions 列表/详情通过 BDD 集成 |
| 后端测试 | `internal/session/*_test.go`（catalog listing、usage_stats、service、token_usage、cache、readers 等）全部保留；进程内入口的参数解析等文案仍由入口测试守；wire-only 测试按架构审计 |

## 7. 易遗漏约束、已知漂移与重写核对

- **状态保持/滚动**：只有 sessions 跨模式保留；抓拍时机必须在 DOM 还在时；列表 restoreOnMount、详情不 restore；列表→详情先抓拍；同会话重复点击不重拉；筛选/排序同来源不清选中详情；刷新重取 detail 若刷新结果切换 selectedSource 则不提交 page 并切来源。
- **请求流**：`fetchPage` 必须 `refresh:false`；默认来源 `all`；探测失败仍尝试列表加载；来源加载/切换禁用条件；刷新 takeover begin/commit/settle；刷新 stale 时 finally 仍复位 refreshing 但不清 loading（已由新请求接管）；`nextOffset`/`totalCount` 兜底；append 去重覆盖不挪位；resultKey/滚动回顶只随 replace；`unmount` 后请求丢弃。
- **列表细节**：空态文案区分筛选；骨架仅在无数据时；无限滚动 240 阈值、8 个 autoFillDeps、错误阻断自动补拉、手动重试清错；页脚四状态与文案；卡片 meta 顺序/模型角标/archived/compressed 说明/token 格式化/选中态；搜索 200ms 防抖；sort 图标按钮 aria-label/title 随状态；刷新按钮加载时 Busy 显示「刷新中」并保留宽度，禁用不改视觉宽度；详情页使用统一页头返回按钮（无独立返回栏）。
- **详情**：overview 占位/骨架/错误覆盖层；字段展示与缺省「未知」；隐藏 wire 字段；token 精确值/命中率；agent tabs 非 root/消歧/空隐藏/点击只开弹窗；过滤输入跨 tab 共享但立即按 tab 过滤；消息 300ms 防抖；过滤时不分组；计数标签按未分组单元；错误与空态不互相隐藏；空/加载/骨架状态。
- **时间线分组**（最高遗漏风险，逐条见 §4.3）：三种 tool call/result kind；跨消息配对只向前；孤儿结果独立行；status no-result/ok/error 判定与 detail 分隔符；8 条 toolVerb 顺序；参数摘要 9 字段顺序 + JSON parse 一层 + 首行 80 截断；callInput/detail 读取顺序；Pi `subagent_run` 独占整消息、每 run 独立入口/key、失败判定、title 60 截断；抑制对应 tool 调用行；family marker 预扫/buckets/subagent-group 位置/key；子会话按 session 桶不与根交错；文本只认 conversation kind、合并连续文本、thinking 空丢弃、image 空入折叠、message_error 空入折叠；通用折叠标签映射与 system_prompt 摘要首行裁掉规则；过程组连续 ≥2 才包组、单条裸行、边界类型、key、摘要类别/顺序/只列出现类别；搜索文本 key 可搜、collapsed 不搜 label、image 不搜 payload、subagent 搜嵌套最后消息、不搜 usage/model 等；旧“只看对话”开关/消息级模型标注/单条过程包组已过时，不要复活。
- **渲染**：Markdown 仅三 kind、GFM/breaks、原始 HTML 转义、非 Markdown pre；thinking 展开走 Markdown，其他折叠走 pre（优先 bodyText）；过程行默认收起；错误行 aria-expanded；图片 data:image 大小写敏感内联/外链不发请求仅引用行+展开 payload（展开时序列化）、caption；SubagentFlow 不支持子代理/分组/过程组；Pi 弹窗字段/chips（truthy 才显示、cacheWrite 不展示）/errorMessage+stderr 两处/嵌套空态；family 弹窗 title/loading/error/meta/empty、按需后端取全量、latest-wins/close invalidate/overview 变化关弹窗；raw 事件 lifecycle 四 kind/agent chip 条件/kind 危险正则/payload 空不渲染；messageCount/sourcePaths 等不渲染但契约保留。
- **错误文案 fallback**：加载来源失败。 / 加载会话列表失败。 / 加载更多会话失败。 / 刷新会话失败。 / 加载会话详情失败。 / 加载会话时间线失败。 / 加载会话记录失败。 / 加载子代理内容失败。 / 空态/计数文案（引号/“条消息”“条记录”）。`extractErrorMessage` 规则见 shared-ui。
- **后端边界**：SourceApp 只有 7 个；`all` 仅列表/刷新；详情 API 必须具体来源；SourceStatus.note/rootPath 不展示但契约保留；SessionPage sourceApp all 为 null；空切片非 nil；Limit 钳制 [1,200]；ListSessions refresh=false 失败自动 refresh 重试一次并加前缀 `Failed to load cached session page:`；RefreshSessions 内存刷新语义；ClearSessionCaches 持久清空三库+内存；DetectSources 单来源失败整调用 error（Ref 注意单来源探测是否因 unavailable 报错）；reader 失败/损坏跳过单文件但整体某些调用 fail-fast；usage-day cache SQL 跨午夜校验；缓存文件名版本号不得改（summary v5 / rows v1 / usage-day v3）；`~/.reins/` 位置与 `reins-last-fetch` 保留；旧 `clearSelectedSession` 无 UI 调用（死代码）；不恢复会话删除；调用面无取消能力，UI 靠令牌/版本/卸载守卫。
- **文档漂移**（重写以功能文档/当前代码为准，实现时顺带更新旧文档指向）：`2026-10-15-session-pages-navigation.md` 的 1200/1000 限宽、48px 左栏、只看对话开关、消息级模型标注、单条过程也包组均已失效/变更；`2026-11-19-app-page-header.md` 中 usage meta 描述与代码不同（见 usage 文档）；旧 bindings 生成说明已随旧前端清理归档；Go UI 直接使用域类型/新 UI 类型，不保留 TS 副本。
- **旧限制/缺口记录**（可重设计时评估修正但不得遗漏功能）：消息中 Markdown 链接/图片由 marked 输出可触发外链（仅 ImageRow 遵守本地优先；重写需按安全策略显式决定，至少原始 HTML 不执行与 data:image 本地内联保持）；消息错误与空态可能同屏；事件错误处理同；详情概览变化清 filter 关闭子代理弹窗同时清详情滚动位置（旧详情不 restoreOnMount）；`changeAppMode` 非 sessions 切换误 capture 问题（见 app-shell）；`GetSessionAgentMessages` 依赖前端分组取 group，重写需保持契约或显式调整后端返回。
- **NSGo 重设计**：布局/卡片样式/骨架/进度条/详情排版/行展开图标/弹窗样式/表格/图片容器/Subagent 弹窗尺寸均可重构；必须保留列表/详情分屏导航、所有状态与交互、滚动/状态保持、数据加载与竞态语义、时间线分组与渲染语义、子代理两形态、错误/空态就地、可访问名称/键盘展开/弹窗焦点/Esc。旧 CSS 破损样式/阴影/鼠标优先 hover 规则由 `ui-design-language.md` 与 better-ui 指导；不需要复刻旧间距/像素。
