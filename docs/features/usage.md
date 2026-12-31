# 会话统计（usage）

- 功能域：usage 顶层页（按会话消耗事件统计 token 用量与趋势）
- 历史参考（旧 Wails/Vue 前端已于 2026-12-24 删除，仅作背景）：`frontend/src/features/usage/**`（`UsageWorkspace.vue`、`UsageMetricsRow.vue`、`UsageTrendChart.vue`、`useUsageState.ts`、`model.ts`、`api.ts`、`types.ts`、`styles.css`、测试）、`frontend/src/features/sessions/token-usage.ts`（展示口径共用）、`internal/session/usage_stats.go`/`usage_day_cache.go`/`service.go`、相关决策（`2026-11-19-usage-stats-top-level-tab.md`、`2026-12-09-usage-page-metric-scope.md`）
- 壳与共享约定：[app-shell](app-shell.md)、[shared-ui](shared-ui.md)、[sessions](sessions.md)（token 展示口径单一来源）
- BDD：[bdd-usage](../context/bdd-usage.md)

## 1. 目标与核心口径

- 数据唯一事实源：`GetUsageStats()` 返回各来源的全周期统计（日桶、今日小时桶、模型切片日桶/今日小时桶、sessionCount 等）；窗口裁剪、来源/模型筛选、指标与图表切换全部在界面（新 UI 控制器）推导，不改域统计口径、不在 Go/域内重复窗口逻辑。
- **时间窗口**（固定枚举，label 与 days 精确）：

| days | label | 模式 |
|---:|---|---|
| 1 | 今日 | 小时粒度（24 个小时桶，今日序列以域统计时刻的今天为准） |
| 7 | 7 天 | 日粒度窗口裁剪 |
| 30 | 30 天 | 日粒度窗口裁剪 |
| 90 | 90 天 | 日粒度窗口裁剪 |
| 0 | 全部 | 日粒度，从最早有记录日至今天 |

- 默认窗口「今日」；窗口切换只改界面推导，不重新请求域入口。
- 页面级刷新/首次加载：进入页面时加载一次 `GetUsageStats`；手动点击刷新/错误重试再加载；不自动轮询；跨午夜后点刷新（或重新进入触发加载）拿新一天。
- 时区口径：界面层与业务域都用**本地时区**：域小时桶键 `YYYY-MM-DDTHH`（`time.UnixMilli(ts).Format("2006-01-02T15")`）、今日前缀 `time.Now().Format("2006-01-02")`；界面 `localTodayDay()` 本地年月日；日期算术 `shiftDay` 用 UTC 日期搬移防 DST 跳变。

## 2. 页面结构、状态与工具栏

- 页头 `AppPageHeader`：标题「会话统计」；meta 语义当前代码「各 Agent 的 token 消耗与缓存效率」（历史文档写法「按会话内消耗事件的实际时间归日统计」不一致，重写可择一明确文案并更新文档，不丢「按实际时间归日统计」的语义说明）。
- 内容区自身可滚动（旧 padding 顶部 14、左右 16、底部 48；页头吸顶）；页面直接子项不压缩导致图表轴标签被裁切（重写保持可滚动、卡片不压扁）。
- 状态：
  - **模块级/跨进入保留的筛选偏好**：`windowDays`（默认 1/今日）、`selectedSource`（默认 `"all"`）、`selectedModel`（默认 `"all"`）；离开会话统计再回来保留上次筛选偏好（页面数据每次进入重拉；统计内容状态实例级）。
  - 实例级：`stats`、`loading`、`error`；首次 `onMounted(loadUsageStats)`；`loadUsageStats`：loading=true、error=null、成功 `stats=GetUsageStats()`、失败 `error=extractErrorMessage(err,"用量数据加载失败")`（注意旧 fallback 无尾句号）、finally loading=false；**失败不清空旧 stats**（已有数据显示中保留并顶部显示错误条）。
  - `setWindowDays(days)` 直接设置；`setSelectedSource(source)` 即使同值也写入来源并**总把 selectedModel 重置为 `"all"`**（也是 `clearFilters()` 的唯一入口）；`setSelectedModel(model)` 直接设置。
- 工具栏（页头下方独立一行，左对齐）：Agent 下拉（label「Agent」/aria-label「选择 Agent 工具」；选项标题：all→「全部」（无图标），否则 product name 且在文字前显示对应工具图标（含选中值）；原生 title 长模型/来源可读）；模型下拉（label「模型」/aria-label「选择模型」；选项 title：all→「全部模型」否则模型名；支持搜索过滤，搜索框 placeholder「搜索模型」、无匹配「没有匹配的模型。」）；时间窗口分段按钮组（role=group aria-label「时间窗口」；每个按钮选中态 `is-active` 当 `option.days===windowDays`；点击 setWindowDays）；刷新按钮（`aria-busy=loading`、disabled=loading、文案 `loading ? "刷新中" : "刷新"`、固定 min-width 防位移）。
- 错误条：`error` 非空显示在内容顶部（红色文案 +「重试」按钮，点击 loadUsageStats 重新加载并显示 loading）；常驻直到下一次加载开始/成功（`loadUsageStats` 启动清 error）。
- 首次加载态（`loading && !stats`）：文案 `正在扫描各 agent 的会话用量,首次扫描大体积转录需要一点时间…` + 进度条（reduced-motion 静态），不显示耗时数字；有 stats 时刷新不显示此块，只禁用刷新按钮显示「刷新中」。
- 无 stats 且非首次加载（无数据/失败后无数据）→ 空态「暂无用量数据」；数据存在时渲染指标行 + 图表卡。

## 3. 时间轴推导（model.ts，迁 Go 单测）

- 今日模式（`days===1`）：`buildHourAxis()` 固定 24 项两位字符串 `"00"`…`"23"`。
- 日窗口模式：
  - `present = [...new Set(stats.sources[].days[].day)].filter(day => day <= today).sort()`（去重升序，忽略晚于今天的日期）；
  - `present.length === 0` → 返回 `[]`（空轴；图表区/指标由空态规则处理）；
  - `windowStart = windowDays > 1 ? shiftDay(today, -(windowDays - 1)) : present[0]`（全部窗口 days=0 从最早出现日开始；7/30/90 从 `today-(days-1)` 开始）；
  - `start = max(windowStart, present[0])`（数据最早日期晚于窗口起点时从数据首日开始，不前置空白）；
  - 从 start 到 today 按天 `shiftDay(x,1)` 补齐完整序列（无数据日会补零）→ axis `YYYY-MM-DD[]`。
  - 示例：today=2026-09-07，present 仅 01-01、09-06，7 天窗口 → axis 09-01..09-07；present 晚于窗口开始（如数据仅从 06 起）→ 从 06 起。
- `shiftDay(day, offsetDays)`：解析 YYYY-MM-DD → `Date.UTC(y,m-1,d)+offsetDays*86400000` → 格式化 YYYY-MM-DD；跨月/跨年/闰年正确。
- `todayPrefix`（业务域）用于今日小时桶过滤；今日小时桶域入口返回 `bucket` 为整数小时（`0..23`），界面 `todaySources` 转两位字符串桶 `String(hour).padStart(2,"0")`；日桶 `day` 直接字符串。
- 窗口裁剪：`windowSources(sources, axis)` 只保留 `day ∈ axis`；`todaySources(sources)` 转今日小时桶（不按 axis 再裁，但桶均 00..23）。

## 4. 筛选与选项联动

- **来源选项**（`sourceOptions`）：
  - 首项 `{value:"all", label:"全部"}`；
  - 其余来自 `windowSourceSummaries(windowNormalized(allSources), axis)`：
    - 归一来源为当前窗口/今日的 points（窗口 `windowSources(sources,axis)`；今日 `todaySources(sources)`）；
    - 每个来源总消耗 = points 四项和累加；总合计 = 所有来源总量；share = tokens/合计（合计 0 → 0）；只保留 tokens>0；按 tokens 降序；
    - label `${formatSourceAppName(sourceApp)} · ${Math.round(share*100)}%`；
    - **来源占比分母是窗口内所有来源总量，不随模型筛选变化**；窗口内无消耗来源不出现在选项；
- **模型选项**（`modelOptions`）：
  - 首项 `{value:"all", label:"全部"}`；
  - 其余来自 `windowModelSummaries(agentSources, axis, isTodayMode)`：
    - `agentSources = allSources.filter(source => selectedSource==="all" || source.sourceApp===selectedSource)`（先按来源裁剪）；
    - 模型切片来自 `source.modelDays`（窗口）或 `source.modelTodayHours`（今日），只含能识别模型的消耗事件；取 今日桶转两位 / 窗口过滤 day∈axis；
    - **跨来源按模型名合并** tokens；分母是模型切片总和（不是来源总量）；share=tokens/切片总和（0→0）；过滤 tokens>0；按 tokens 降序；
    - label `${model} · ${Math.round(share*100)}%`；
    - 模型切片总量 ≠ 来源总量的情况是预期（取不到模型信息的事件不进模型切片）。
- 下拉桥接：string value ↔ 类型化 filter；`setSelectedSource(next)` / `setSelectedModel(next)`。
- 联动 watcher：
  - `watch(sourceOptions)`：若当前 `selectedSource` 不在新 options → `setSelectedSource("all")`（同时清模型为 all）；
  - `watch(modelOptions)`：若当前 `selectedModel` 不在新 options → `setSelectedModel("all")`；
  - 手动切来源 → 清模型为 all；切模型不改来源；
  - 窗口切换或数据刷新后已选项失效应回落 all 并刷新过滤；如果来源选项集合变化导致来源回落也要清模型。
- **筛选后的归一序列** (`normalizedSources`)：
  - `selectedModel==="all"` → `windowNormalized(agentSources)`（今日今日桶/窗口裁剪）；
  - 否则 `modelFilteredSources(agentSources, axis, selectedModel, isTodayMode)`：对每个来源取对应窗口/今日模型切片中 `slice.model === 选中模型` 的桶，同桶多样本累加四项；只保留选中模型；无匹配的来源得到 `points: []`（保留来源条目但无数据）；**总量/日均/命中率/曲线/图例全部切到模型切片口径**。
- 清除筛选：`hasActiveFilters = selectedSource!=="all" || selectedModel!=="all"`；`clearFilters()` 只调用 setSelectedSource(all)（连带清模型，单一入口）。

## 5. 指标口径（`computeMetrics` / `usageComposition`）

- `computeMetrics(sources, axis)` 遍历传入归一化序列的所有 points（已按模式/模型裁剪）累加 input/output/cacheRead/cacheWrite：
  - `totalTokens = input+output+cacheRead+cacheWrite`（与 sessions token 口径共用）；
  - `dailyAverage = axis.length>0 ? total/axis.length : 0`（今日模式也按 24 小时轴计算但 UI 隐藏日均卡）；
  - `cacheHitRate = cacheRead/(input+cacheRead)`，分母 0 → null。
- `usageComposition(metrics)`：固定顺序四项：**输入 input**、**输出 output**、**缓存读 cacheRead**、**缓存写 cacheWrite**；分母 `max(totalTokens,1)`（零数据四项 share 0，不 NaN）；`totalTokens=0` 时显示 0 与四项 0。
- `hasWindowUsage`（窗口/今日是否有任何用量）：对 `allSources` **不受来源/模型筛选影响** 按当前窗口/今日归一化后，任一来源任一 point `totalConsumedTokens>0` 即 true；用于区分“窗口无任何数据”与“当前筛选无消耗”。
- `chartSeries`：从 `normalizedSources`（受来源/模型/窗口筛选）过滤任一 point 消耗 >0 的来源（全 0 不画线/tooltip 不出现 0 行），映射 `{sourceApp, label:formatSourceAppName, color: sourceColor(sourceApp), values: sourceSeries(points,axis)}`；`sourceSeries` 按 bucket Map 四项和，`axis.map(bucket=>map.get(bucket)??0)` 缺失桶补 0。
- 来源固定配色（`sourceColor`；`$zero`/未知回退 `#64748b`）：codex `#0052ff`、claude_code `#d97706`、opencode `#16a34a`、pi `#9333ea`、grokbuild `#dc2626`、zcode `#0e7490`、dsh `#db2777`；重写可在浅/深主题下调整色值但需保持每来源稳定颜色、图例/曲线/tooltip 一致、两主题可读（用主题语义或固定中调）。
- `niceCeil(value)`：value ≤0 → 1；否则取 `[1,2,5,10]` 中首个满足 `value <= m * 10^floor(log10(value))` 的倍数（1/2/5 倍上限：7→10、1.4e6→2e6、600k→1e6）；图表 y 轴上限与刻度用此。

## 6. 指标卡（UsageMetricsRow）

- 指标行 flex wrap：总量卡（基准较宽，旧 2.2/360px）+ 日均卡（仅窗口模式）+ 缓存命中率卡，窄时自动换行（布局可重设计，字段/口径保留）：
  - **总量卡**：标题按模式：今日模式「今日总消耗」；windowLabel `"全部"` →「累计总消耗」；其余 `${windowLabel}总消耗`（如「7 天总消耗」）。值 `formatTokenCount(metrics.totalTokens)`（等宽大号）。
    - 堆叠构成条（role=img，aria-label 为各项 `标签 文本` 用中文逗号「，」连接；四段 width `${share*100}%`，背景轨道高 8px 圆角溢出隐藏，颜色：input `#0052ff`、output `#7c3aed`、cacheRead `#0f766e`、cacheWrite `#94a3b8`（可随主题调整））；图例网格 2 列（窄自动换行）：每项色点 + 中文标签 + `formatTokenCount(value)`；四项固定顺序存在（含 0）。零数据时总量 0、轨道空、四项 0。
  - **日均卡**（仅 `mode==="window"` 渲染，今日模式不出现）：label「日均消耗」、值 `formatTokenCount(metrics.dailyAverage)`、meta `dayCount>0 ? "按 N 个自然日平均" : "按窗口内自然日平均"`（dayCount=axis.length）。
  - **缓存命中率卡**：始终渲染；label「缓存命中率」，值 `formatCacheHitRate(metrics.cacheHitRate)`（null→`—`），meta「缓存读 / (输入 + 缓存读)」。
- 无「有消耗会话数」「峰值日/小时」卡；wire `sessionCount/todaySessionCount` 保留但不消费。

## 7. 趋势图（UsageTrendChart，重写可用 NSGo Canvas/plot）

输入：`axis: string[]`、`series: UsageChartSeries[]`（`sourceApp,label,color,values`）、`xLabelMode: "day"|"hour"`（今日 hour，其余 day）。

### 7.1 绘制几何/规则

- 图例（绘图区上方，常驻）：`legend` 由 series 计算 total（values 求和），过滤 total>0，按 total 降序；每项 color 圆点 + 工具图标 + label + `formatTokenCount(total)`；图例项紧凑排列在一行，放不下自动换行，每个 agent 的圆点/名称/消耗绑定为不可拆分的整体（一起换行或保持同一行，不撑满整行宽度）；图例是颜色常驻对照（tooltip 一次只读一个时间点不能替代）；图例基于筛选后 chartSeries，来源下拉基于全来源总量，两者筛选时集合/顺序可能不同（不要统一成同一口径）。
- 画布固定高度 260，宽度随容器（最小 320；旧 `useElementSize` 测容器），viewBox 与渲染像素 1:1；padding `{top:16,right:16,bottom:30,left:60}`；innerHeight=214；innerWidth=viewWidth-76；y 轴量程 `niceCeil(max(0,各序列值max))`。
- 网格/刻度：y 比例 `[0,0.25,0.5,0.75,1]`，label `formatTokenCount(maxY*ratio)`，水平线从 left 到 right，y 轴标签 x=left-8、文本右对齐/垂直居中；x 轴标签 y=高度-8 居中对齐。
- 折线：
  - hour 模式：桶为区间（`"23"` = 23:00–24:00）；顶点在桶中点 `xAt(i)=left+((i+0.5)/n)*innerWidth`；两端各补 `[left, 首值y]` 与 `[left+innerWidth, 末值y]` 平段铺满 0–24（避免末桶被读成截止 23:00、避免两端留空）；数据点 hover 圆点仍在桶中点。
  - day 模式：`xAt(i)=left + (i/last)*innerWidth`（last=len-1；单点 last≤0 → 居中 left+innerWidth/2）；首尾贴绘图区两端。
  - 单点轴（`axis.length===1`）：不画折线，退化为每个 `values[0]>0` 的来源画一个圆点（cx=xAt(0),cy=yAt(value),r=3.5,fill 颜色）；空轴不画线与点。
  - `yAt(v)=top+innerHeight-(v/maxY)*innerHeight`。
- x 轴刻度抽稀：
  - hour 模式：刻度是 0..24 的边界小时；最小间距 24；`maxLabels=floor(innerWidth/24)+1`；step 从 `[1,2,3,4,6,8,12,24]` 取首个满足 `24/step+1 <= maxLabels`（保证是 24 因子，0 与 24 必在）；x=`left+(hour/24)*innerWidth`，label 为整数小时 `0..24`；
  - day 模式：最小间距 40；`maxLabels=floor(innerWidth/40)+1`；`step=max(1,ceil(count/maxLabels))` 固定步长等距抽稀；遍历 index+=step（<count），x=xAt(index)，label=`bucket.slice(5)`（MM-DD）。
- 轴/序列变化时清空 hover 索引（避免旧索引指向别的桶）。

### 7.2 交互/键盘/无障碍

- 图表可聚焦（旧 SVG tabindex=0、role=img、aria-label `各 Agent 每小时/每日 token 消耗折线图；聚焦后可用左右方向键查看具体时间点`）；重写 Canvas 时由外层可聚焦视图/可访问性节点提供同等描述与操作。
- 鼠标移动：相对绘图区 viewX = clientX - bounds.left（viewBox 1:1）：
  - last=len-1；若 last≤0：len===1 ? 0 : null；
  - ratio=(viewX-left)/innerWidth；
  - hour 模式：ratio clamp [0,1]，`hoverIndex=min(last, floor(clamped*len))`（按区间归属取桶，不是就近点）；
  - day 模式：`min(last, max(0, round(ratio*last)))`（最近点）。
- 鼠标离开清 hover；聚焦（无 hover 时）设 `hoverIndex=last`（最近一个桶/最后时刻）；失焦清 hover。
- 键盘：聚焦时 `ArrowLeft` 左移 1、`ArrowRight` 右移 1（preventDefault；无 hover 时以 last 为基准）；`Home` → 0；`End` → last；`Escape` → 清 hover（不阻止默认）；moveHover 钳制 [0,last]；last<0 忽略方向键。
- 十字虚线：hover 时在 hoverX 从 top 到 top+innerHeight 绘制（虚线 3 3）；hover 圆点仅 `axis.length>1` 时画（每个 hoverRows 值>0 项，cx=hoverX、cy=yAt(value)、fill 颜色、r=3.5；单点轴沿用静态圆点不重复画 hover 点）。
- Tooltip（仅 hoverIndex != null 渲染）：
  - 位于绘图区上方（绝对定位视图/浮层），水平居中于 hoverX 并夹取在容器内（`clampCenteredOffset`：`half=width/2; min=half+margin; max=max(min, containerWidth-half-margin); clamp(center,min,max)`；margin 默认 0；气泡比容器宽时落在容器中点）；宽度实测兜底 148；`pointer-events:none`，不折行；role=status/aria-live=polite 语义；
  - 标题：hour 模式 `${bucket}:00–${Number(bucket)+1}:00`（en dash，如 `23:00–24:00`）；day 模式 bucket 原样 `YYYY-MM-DD`；
  - 行：`series` 映射取值（缺省 0）只保留 `value>0`，按 value 降序；每行色点+工具图标+label+`formatTokenCount(value)`；行空 → 显示「无消耗」（不显示合计）；非空追加合计行「合计」+ `formatTokenCount(hoverTotal)`。
- 图表数据为空/筛选无数据由父容器决定是否挂载图表（见 §8），图表自身假设 axis 非空/series 非空时才渲染；全 0 数据不渲染 UI。
- Canvas 重写注意：主题切换（浅/深色）重绘；图例/tooltip 可用 NSGo 视图（tooltip 需定位）；字体与数字等宽可读；绘制测试用 `View.Drawing`/`nsgotest.Render` 与交互断言；不要用 JS/Canvas 内写死浅色 hex（用 `cx.ResolveColor`/主题令牌；来源固定色需两主题可读）。

## 8. 页面空态/错误/加载/模型筛选提示

- 顶部错误条（error 非空）+ 旧 stats 仍显示（页面上方错误、下方内容保留）；重试按钮可用；loading 中刷新按钮禁用。
- `v-if loading && !stats` 首次加载块（文案 + 进度条，不显示耗时数字）优先于 stats 空态。
- 有 stats：
  1. 指标行 `UsageMetricsRow`（mode today/window、windowLabel、dayCount=axis.length）；
  2. 图表卡：header 标题 `今日「各 Agent 每小时消耗」` / 窗口「各 Agent 每日消耗」`；headerMeta 仅 `selectedModel !== "all"` 时显示 `仅统计模型 {selectedModel}`（未筛选不写归桶说明）；
     - 图表区按序：`!hasWindowUsage` → 空态「暂无用量数据」（窗口/今日全来源无任何消耗，不画图；即使有筛选也不给清除筛选按钮）；否则 `chartSeries.length===0` → 空态 `当前筛选条件下没有消耗数据` + 仅 `hasActiveFilters` 时显示「清除筛选」次按钮（点击 clearFilters）；否则渲染 UsageTrendChart（axis、series、xLabelMode）。
- 无 stats 且非首次 loading（失败后无数据/未加载完异常路径）→ 空态「暂无用量数据」。
- `hasWindowUsage` 与 chartSeries 的区别要保持：`hasWindowUsage` 不受筛选；筛掉所有数据时进入第二分支；若整个窗口无任何来源消耗，第一分支且不提供清除筛选按钮。

## 9. 域统计接口与缓存约束（`GetUsageStats`）

- `internal/session` service 第 9 方法 `GetUsageStats()` → `UsageStatsInner`：并行调用各来源 `UsageDays()`，任来源 error 整个调用 error；只保留当前可用且有数据的来源（nil 跳过）；按注册表 Sources 顺序输出；`UsageStats{sources: []UsageSourceStats}`；每来源 `{sourceApp, days[], todayHours[], sessionCount, todaySessionCount, modelDays[], modelTodayHours[]}`（界面当前只消费 days/todayHours/modelDays/modelTodayHours）。
- 类型：`UsageHourBucket`/`UsageDayPoint` 等（具体字段以 Go `internal/session` 为准；Go 重写 UI 直接用域类型，不保留 TS 副本）。`SessionTokenUsage` 四项 uint64；归桶统一本地时区小时键；日内按天升序合并、todayHours 只今日 0..23 升序、modelDayPoints 按 (model, day) 排序、modelTodayHourPoints 按 (model, hour) 排序、空 model 只进总量不进模型切片。
- 各来源采集类型：codex/claude_code/pi/dsh CachedJsonl；opencode/zcode SQL；grokbuild RawFiles（CachedJsonl/SQL/raw 细节由 reader engine 管）；`FullScopeUsage`（zcode input 含 cacheRead 时减）、`SplitReasoningUsage`（opencode output 加 reasoning）、负值钳 0；`MergeUsageEvent` 无小时键不进曲线（但 summary 总量可含）。
- 缓存：`~/.reins/usage-day-cache_v3.db`（`UsageDayDBFileName`，文件名字段/结构变更必须 bump 版本）；JSONL 以 (source, path, mtime) 命中；SQL 以 (db path, mtime) 命中且缓存值带采集日 `Day`，与今天不符即 miss 重算（跨午夜失效）；读/写缓存失败静默按 miss；清缓存 `UsageDayClearAll` 清表（关于页 ClearSessionCaches 连带清 summary/rows/usage-day）；单文件失败跳过日志不阻断，整体任一来源 error fail-fast；会话计数按非空桶文件计（family resume/subagent 每文件计，列表 family 求和一致）。
- 时间/时区：`HourKey` 本地格式、`TodayPrefix` 本地今天；界面轴/窗口从 today 本地推导；跨午夜刷新由用户触发（无自动轮询/定时刷新）；`TodayMode` 今日序列以域统计时刻的今天为准，界面只映射。
- 不改变文件路径/文件名/缓存键语义；不改 store 位置（`support.ConfigDirInApp` 与 `~/.reins`）。

## 10. 旧测试与迁移去向

- `usage/composables/useUsageState.test.ts`（2）→ Go 状态控制器测试：初始 all/all；先 setSelectedModel 再 setSelectedSource 重置模型 all；补 cross-entry 保留偏好测试（模块级偏好跨页面保留、数据重载）在控制器/BDD。
- `usage/model.test.ts`（33 个断言，22 组）→ **逐条迁 Go 表驱动单测**：buildDayAxis 补天/窗口裁剪/全部从最早/忽略未来/空轴；buildHourAxis；shiftDay 跨月跨年闰年；windowSources/todaySources/两位小时桶；sourceSeries 补零；windowSourceSummaries 降序/no-zero/空；computeMetrics 汇总/日均/命中率/同天多来源合并/今日按 24 小时轴/空轴 null；usageComposition 四项顺序/值/份额和/零数据；niceCeil 0/7/1.4e6/600k；windowModelSummaries 跨来源合并/分母切片总和/窗口外排除；modelFilteredSources 只保留切片/今日小时切片/无模型切片来源空；新增测试补：source/target watchers 选项回落、clearFilters 清模型、今日模式日均 UI 隐藏但计算按 24、图例排序、hasWindowUsage 不受筛选、sourceSeries 全零过滤。
- 旧前端组件/图表（已删除）无组件测试 → 全部由 BDD 场景覆盖（见 bdd-usage：USAGE-01…USAGE-10）。
- 相关 shared 测试（format/token-usage/load-elapsed/useUsageState）及 `sessions/token-usage.test.ts` 保留迁移见 sessions/shared 文档；业务域 `internal/session/usage_stats_test.go`、`usage_day_cache*`、`token_usage_test.go` 等全部保留（窗口/缓存/跨天/来源 fail-fast/差分/模型切片语义）。
- 历史决策 `2026-12-09-usage-page-metric-scope.md` 中旧指标/开关若已被代码取代以本功能文档为准；旧 `2026-10-15` 限宽/开关漂移同样不适用。

## 11. 易遗漏约束与重写核对

- 窗口枚举精确（今日1/7/30/90/全部0）；默认今日；窗口切换纯界面不请求；只有进入/刷新/重试请求；跨午夜需刷新。
- 筛选偏好跨页面进入保留（windowDays/source/model 模块级状态；stats 每次进入重拉），`setSelectedSource` 同值也清模型且是 clearFilters 唯一入口。
- Axis 全规则（missing 天补零、未来忽略、空轴、早于窗口只裁不外延、until today）；今日 axis 固定 "00".."23"；域与界面本地时区一致；`shiftDay` UTC 算术。
- 来源下拉口径（全来源窗口总量、不随模型筛选变、过期/无消耗不显示、秒 share 四舍五入）；模型下拉口径（当前来源裁剪、跨来源合并、分母模型切片总和、无模型切片来源除外）；选项中所有项 value 为 string filter。
- 指标口径（四项和/日均 total/axis.length/今日按24但隐藏/命中率 null/构成分母 max(total,1)/无会话数或峰值卡/零数据展示）；`sessionCount/todaySessionCount` 不消费但 wire 保留。
- 空态与清除筛选三态顺序（hasWindowUsage 判断全来源；筛选无消耗显示清除；无任何数据不清除）；旧 stats 失败保留 + 错误条 + 重试。
- 图表全部细节（§7）：固定高度/宽度最小/坐标/1:1/网格/y 量程 niceCeil/x 标签抽稀规则/日首尾贴边小时中点+两端平段/单点圆点/全零曲线过滤/图例过滤与降序/鼠标 hour 区间 floor vs day 最近 round/离开清/聚焦最后桶/失焦清/键盘 4 键/Esc/axis series 变化清 hover/cursor 虚线/hover 圆点仅多轴/tooltip 行 >0 降序/空行无消耗/合计/hour 标题 en dash/day 标题原样/tooltip clamp 居中/宽度 148 兜底/aria-live/role img/tabindex/aria-label 含键盘提示）。
- 数字/token 展示与 `sessions/token-usage.ts` 单一来源共用（不在 usage 再复刻一套；命中率 floor 避免假 100、无命中率 `—`、k/M 小数一位、精确 zh-CN 千分位）。
- 文案集合：页面标题/meta；刷新按钮「刷新中/刷新」（Busy 保留宽度）；首次加载文案；空态文案；窗口 label；指标卡标题/meta；图表标题/meta；图例/tooltip 行与合计/无消耗；`NO_CONSUME` 清除筛选文案；错误 fallback「用量数据加载失败」（无句号，保持契约）。
- 源色固定对应（可调色值但需稳定/可读/一致）；主题深浅色下 Canvas 重绘；旧 CSS/字体/布局不要求逐像素。
- 旧死字段/未消费字段（source counts、`ProviderAppState` 无关）保留兼容；不新增导出按钮/自动轮询/自定义日期选择等未要求功能。
