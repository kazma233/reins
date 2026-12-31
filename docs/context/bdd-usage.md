# BDD：会话统计（usage）

- 对应功能说明：[features/usage.md](../features/usage.md)
- 测试规范同 [bdd-app-shell](bdd-app-shell.md)；`GetUsageStats` 用固定夹具/fake；时间用可推进测试时钟；纯推导用 Go 表驱动单测（原 `usage/model.test.ts` 全部迁移），下列场景覆盖界面集成。

## USAGE-01 首次加载、刷新、错误与筛选偏好保留

**Given** `GetUsageStats` fake 可延迟/失败/成功；默认窗口今日、来源 all、模型 all；先设置某轮筛选（window=7、source=codex、model=m）。  
**When** 进入会话统计页。  
**Then** 首次加载一次 `GetUsageStats`，`loading && !stats` 显示首次加载文案（扫描各 agent 用量…）+ 进度条，不显示已用时；成功后隐藏加载块，显示指标行与图表卡；刷新按钮 `aria-busy`/disabled 随 loading，标题「刷新中」/「刷新」。  
**When** 点击刷新且请求失败（`Error("统计接口挂了")`）。  
**Then** 加载开始清旧 error、loading=true；失败写入 error（错误文本优先，fallback「用量数据加载失败」无句号），保留旧 stats 继续显示指标/图表；顶部出现错误条 + 重试按钮；loading 复位；点重试重新进入加载并成功后清错误。  
**When** 离开会话统计再进入。  
**Then** 筛选偏好（窗口/来源/模型）保留，但每次进入重新调用 `GetUsageStats`（stats/loading/error 实例状态重建）；加载中再进入不保留旧实例计时器（scope 清理）。

## USAGE-02 时间窗口切换与轴（今日/7/30/90/全部）

**Given** 固定统计含 2026-01-01、2026-09-05、2026-09-06、2026-09-07、以及未来日期 2026-12-31 的数据，today 夹具 2026-09-07。  
**When** 默认进入（days=1）。  
**Then** 选中「今日」；axis 为 24 个 `"00".."23"`；今日指标/今日曲线用 `todayHours` 桶转两位；日均卡不渲染，总量卡标题「今日总消耗」；无「今日无自然日概念」。  
**When** 依次点击「7 天」「30 天」「90 天」「全部」。  
**Then** 窗口切换只改界面、不调用域入口；按钮选中态切换；7 天 axis 从 `max(today-6, 最早present)` 到 today 补齐缺失天（示例 09-01..09-07 或仅数据首日到 07）；30/90 同理；全部从最早 present（09-05 等，忽略未来/01-01 若窗口规则…按实现：全部从最早 present，若最早是 01-01 则从 01-01）；忽略晚于 today 的日期；present 空 → axis=[]（空态规则）；切换后日均卡出现、总量卡标题「7 天总消耗」/「累计总消耗」（全部），meta「按 N 个自然日平均」。  
**And** `shiftDay` 跨月/跨年/闰年正确（可由 Go 单测覆盖）；**筛选偏好 replay/clear**；切换窗口后若当前来源/模型不在新 options，自动回落「全部」（来源回落同时清模型）。

## USAGE-03 来源/模型筛选选项与联动重置

**Given** 统计含 codex/claude/pi/dsh 等来源，耗时窗口内各有不同消耗与 modelDays/modelTodayHours（某来源无模型切片）；模型名跨来源重复（gpt-5.3 在 codex 与 claude）。  
**When** 查看 Agent/模型下拉。  
**Then** 来源选项首项「全部」（无图标）；其余仅窗口内有消耗的来源，按窗口内来源总量降序、label `产品名 · 四舍五入百分比` 且在文字前显示对应工具图标（含选中值）；占比分母是全部来源窗口总量；窗口内无消耗来源不出现；dsh 若无消耗/窗口外不出现；模型下拉打开显示搜索框，输入关键字按 label 过滤选项，无匹配显示「没有匹配的模型。」，选中仍走模型选项值。  
**When** 选择一个来源 `codex`。  
**Then** 模型筛选被重置回 `all`；模型选项只基于 codex 的来源裁剪生成；来源占比仍用全来源窗口总量口径；若之前选中了模型，此时清除模型后图表切回来源总量口径。  
**When** 在来源 `all` 下选择一个模型 `gpt-5.3`（跨来源）。  
**Then** 模型选项跨来源按模型名合并，占比分母=模型切片总和（不是来源总量）；label `gpt-5.3 · N%`；选中后 normalizedSources=modelFilteredSources：只保留该模型的切片按桶合并，无该模型切片的来源（如 dsh）points=[]；总量/日均/命中率/曲线/图例切到模型切片口径；图表卡 meta 显示「仅统计模型 gpt-5.3」。  
**When** 当前选中项在新 options 中消失（窗口切换/数据变化/watch）。  
**Then** 来源回落「全部」并因 setter 清理模型；模型消失回落「全部」；有活跃筛选且图表无数据时出现「清除筛选」按钮；点击 `clearFilters` 调 setSelectedSource(all) 同时清模型；`hasActiveFilters` 定义保持一致。

## USAGE-04 指标计算与展示

**Given** 固定归一化序列（含零数据场景）与轴长度 dayCount。  
**When** 渲染 UsageMetricsRow（window 模式/ today 模式）。  
**Then** 总量 = 四项和；`formatTokenCount` 缩写（k/M 一位小数）；构成条按输入/输出/缓存读/缓存写固定顺序四段（width share，aria-label 按中文逗号连接标签与文本），图例 2 列每项色点+标签+缩写值；零数据总量 0、四项 0、空轨道；日均卡仅 window 模式显示，值 total/dayCount，meta 按 `dayCount>0`「按 N 个自然日平均」/否则「按窗口内自然日平均」；缓存命中率= cacheRead/(input+cacheRead)，null→`—`（prompt 0），精确 1→`100%`，99.6%→`99.5`/`99.6`（floor 规则：不显示 99.6 为 100%）；meta「缓存读 / (输入 + 缓存读)」；`usageComposition` 空数据 share 全 0 不 NaN。  
**And** 旧 `usage/model.test.ts` 全部指标/份额/轴/筛选纯函数断言由 Go 单测覆盖（见 USAGE-09）。

## USAGE-05 趋势图绘制规则

**Given** 固定 axis（day 多日/单日；hour 24 桶）、series（含多来源、全 0 来源、单点 0/非 0）。  
**When** 渲染图表（fixture 视图或直接 Canvas 绘图断言）。  
**Then** 图表固定高度 260、宽度测量/最小 320；y 量程 niceCeil(max)（0→1、7→10、1.4e6→2e6、600k→1e6）；水平网格 5 条按 0/25/50/75/100% 与格式 label；轴标签正确；day 折线顶点首尾贴左右边界（单日轴居中）；hour 顶点桶中点且两端补平段铺满 0..24（末桶 23 不被读成截止 23:00）；单点轴只有值>0 的来源圆点；全 0 来源不画线/不出现在图例；x 轴 day 按等距步长抽稀、label `MM-DD`；hour 刻度 0..24，步长取 24 因子 `[1,2,3,4,6,8,12,24]` 且 0/24 必在；图例过滤 total>0、按 total 降序（不用来源下拉顺序），紧凑排列且放不下时按「圆点+图标+名称+消耗」整体换行；颜色与来源固定映射一致；axis/series 变化时清除 hover 状态。  
**When** 主题切换浅/深色。  
**Then** Canvas/文字/网格/图例/tooltip 颜色随主题重绘（用 `cx.Dark()`/`ResolveColor`/语义色；不写死浅色 hex 仅留在主题/来源色定义并保证两主题可读）。

## USAGE-06 图表鼠标悬停与 tooltip

**Given** axis≥2 的多来源系列与对应绘图区；固定鼠标坐标/fake pointer 事件。  
**When** 鼠标移动到 day 图某 x（如 ratio 0.5）。  
**Then** 按最近点 `round(ratio*last)` 取 hoverIndex，钳制 [0,last]；绘制虚线 cursor 在 hoverX；hover 圆点每个 value>0 行一个（y 对应值）；tooltip 标题为日期 `YYYY-MM-DD`；行只含 value>0，按 value 降序，色点+工具图标+label+formatTokenCount；非空显示合计；当 hover 处全 0 显示「无消耗」且无合计；tooltip 水平居中 hoverX 并在容器边缘 clamp（左右边缘整体移入，不超出容器），宽度实测/兜底 148，不折行、不拦截鼠标（pointer-events none）。  
**When** 鼠标移到 hour 图某 x。  
**Then** hoverIndex 按区间归属 `floor(clamp(ratio)*len)`（不是 nearest），最右 ratio=1 取 last；tooltip 标题 `HH:00–(HH+1):00`（en dash，23→23:00–24:00）。  
**When** 鼠标离开绘图区。  
**Then** 清除 hover/cursor/圆点/tooltip；单点轴 hover 固定 0（length===1），空轴无 hover；`axis.length===1` 不重复画 hover 圆点（静态圆点保留）；hoverRows 全按 >0 过滤（不显示 0 值行）。

## USAGE-07 图表键盘与焦点无障碍

**Given** 图表初始无 hover；axis 非空。  
**When** 聚焦图表。  
**Then** 图表可聚焦（旧 SVG tabindex=0/role=img/aria-label 含「各 Agent 每日/每小时 token 消耗折线图；聚焦后可用左右方向键查看具体时间点」；Canvas 重写提供等价可访问视图/描述），焦点后 hoverIndex 设为 last（最后桶），tooltip/cursor/圆点显示最后桶数据。  
**When** 依次按 ArrowLeft、ArrowRight、Home、End、Escape。  
**Then** 左移/右移 1 步并钳制 [0,last]（Arrow 阻止默认滚动/焦点移动）；Home=0；End=last；Escape 清 hover 不阻止默认；无 hover 时方向键以 last 为基准；失焦清 hover；axis 空时 Home/End 不崩（索引 null）；tooltip 更新同步。  
**And** tooltip 具有 status/polite 语义可供读屏获取当前桶摘要。

## USAGE-08 空态、筛选无数据与清除筛选

**Given** stats 存在，窗口内无任何来源消耗。  
**When** 渲染页面。  
**Then** hasWindowUsage=false → 图表卡显示「暂无用量数据」（不画图；即使有 active filters 也不显示清除筛选）；指标为 0（总量 0、命中率 — 等按指标规则）。  
**Given** 窗口内有消耗（hasWindowUsage=true），但当前筛选（来源或模型）下 chartSeries 为空。  
**Then** 显示「当前筛选条件下没有消耗数据」+ 仅 `hasActiveFilters` 时显示「清除筛选」次按钮；点清除筛选后来源/模型回到 all、图表重新出现；若无 active filters 但 chartSeries 空（例如窗口来源全无模型切片/异常），不显示清除按钮；`hasWindowUsage` 不随模型筛选变化。  
**Given** 无 stats 且非首次 loading（失败后无数据/异常加载结束）。  
**Then** 显示「暂无用量数据」空态（不显示指标/图表卡）。  
**Given** 首次 loading 中。  
**Then** 显示首次加载块而非空态/指标/图表。

## USAGE-09 纯模型规则迁移（Go 单测矩阵）

将原 `usage/model.test.ts` 全部断言迁 Go 表驱动单测，并在 BDD 辅助 fixture 中复用：`buildDayAxis`（补天/窗口外裁剪/全部从最早/忽略未来/空轴）、`buildHourAxis`（24 两位项）、`shiftDay`（跨月跨年闰年）、`windowSources`/`todaySources`（裁剪/两位小时桶）、`sourceSeries`（轴补零）、`windowSourceSummaries`（降序/占比/无消耗排除/空）、`computeMetrics`（四项/日均/命中率/同日多来源合并/今日 24 轴/空轴 null）、`usageComposition`（顺序/份额/零数据）、`niceCeil`（0/7/1.4e6/600k）、`windowModelSummaries`（跨来源合并/切片分母/窗口外排除）、`modelFilteredSources`（筛选切片/今日小时/无切片来源空）、`sourceColor`（固定映射/未知回退）、`formatCacheHitRate`/`formatTokenCount`/`totalConsumedTokens`（见 sessions/shared 单测）。  
**And** 原 `usage/composables/useUsageState.test.ts`（初始 all/all、先设 model 再设 source 重置 model）迁 Go 控制器测试；补充偏好跨模式保留、刷新失败保留 stats、错误 fallback 无句号、窗口切换不请求、clearFilters 清模型。

## USAGE-10 域统计契约与缓存（域测试保留）

**Given** Go 域测试保留并不得回退：  
**Then** `GetUsageStats` 并行各来源 UsageDays、任一错误整调用 error、只返回可用有数据来源、按注册表顺序；小时键/今日前缀本地时区；日点合并升序、todayHours 0..23 升序、模型点按 (model,day)/(model,hour) 排序、空 model 不进模型切片；JSONL 缓存键 (source,path,mtime)、SQL 缓存带采集日 Day 跨午夜失效、缓存读写失败按 miss；source 采集口径（zcode input 减 cacheRead、opencode output 加 reasoning、负值钳 0、无小时键不进曲线）；清除缓存清 usage-day_v3 表；文件路径 `~/.reins/usage-day-cache_v3.db` 与版本号不变；界面不再直接查库/读文件。

## 测试命名建议（仅命名建议，不作为覆盖证据；实际测试函数名以覆盖矩阵 §1 为准）

- `TestUSAGE01LoadRefreshErrorAndFilterPersistence`
- `TestUSAGE02TimeWindowsAndAxis`
- `TestUSAGE03SourceModelOptionsAndResetRules`
- `TestUSAGE04MetricsAndComposition`
- `TestUSAGE05ChartDrawingRules`
- `TestUSAGE06ChartPointerHoverTooltip`
- `TestUSAGE07ChartKeyboardAndA11y`
- `TestUSAGE08EmptyStatesAndClearFilters`
- `TestUSAGE09UsageModelRulesTableTests`
- `TestUSAGE10UsageStatsBackendContract`（域测试原有保留+入口断言）

## 旧测试去向

- `frontend/src/features/usage/model.test.ts`（22 组/33 断言）→ Go 表驱动单测 `TestUSAGE09` 全量迁移；不删边界（week 轴/全部/未来忽略/模型占比分母/今日/空/零/`niceCeil`/命中率/日均）。
- `frontend/src/features/usage/composables/useUsageState.test.ts`（2 项）→ Go 控制器单测 `TestUSAGE09` + `TestUSAGE01/03` UI 集成。
- 旧 `UsageWorkspace.vue`/`UsageMetricsRow.vue`/`UsageTrendChart.vue` 无组件测试 → 由 USAGE-01…08 页面/图表场景覆盖（图表绘制与交互按 NSGo Canvas/可访问视图测试策略实现；允许用 fixture 图表页）。
- 相关 `sessions/token-usage.test.ts`、`shared/lib/format.test.ts`、`shared/lib/use-load-elapsed.test.ts` → Go 单测（见 sessions/shared 文档）；业务域 `internal/session/usage_stats_test.go`、`usage_day_cache*_test.go`、`service_test.go`、`token_usage_test.go` 等全保留。
- 旧 `2026-12-09-usage-page-metric-scope.md` 中与当前代码不一致的旧指标描述不作为迁移规格，以 [features/usage.md](../features/usage.md) 为准；`2026-11-19-app-page-header.md` 的 meta 差异在实现时统一文案并更新文档。
