package usage

import (
	"fmt"
	"slices"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/session"
	"reins/internal/ui/shared"
)

type filterWatchKey struct {
	sourceOptions []filterOption
	modelOptions  []filterOption
	statsLoaded   bool
}

func filterWatchKeyEqual(a, b filterWatchKey) bool {
	return a.statsLoaded == b.statsLoaded &&
		slices.Equal(a.sourceOptions, b.sourceOptions) &&
		slices.Equal(a.modelOptions, b.modelOptions)
}

type usagePage struct {
	cx    *core.Scope
	api   API
	prefs *Prefs

	windowDays *core.Signal[int]
	source     *core.Signal[string]
	model      *core.Signal[string]
	stats      *core.Signal[*session.UsageStats]
	loading    *core.Signal[bool]
	errMsg     *core.Signal[string]
	today      *core.Signal[string]
	elapsed    *shared.LoadElapsed
	latest     *shared.LatestWins[session.UsageStats]

	isToday           *core.Memo[bool]
	windowLabel       *core.Memo[string]
	allSources        *core.Memo[[]session.UsageSourceStats]
	axis              *core.Memo[[]string]
	normalizedAll     *core.Memo[[]normalizedSource]
	agentSources      *core.Memo[[]session.UsageSourceStats]
	sourceOptions     *core.Memo[[]filterOption]
	modelOptions      *core.Memo[[]filterOption]
	normalizedSources *core.Memo[[]normalizedSource]
	metrics           *core.Memo[metrics]
	hasWindowUsage    *core.Memo[bool]
	chartSeries       *core.Memo[[]chartSeries]
}

func newUsagePage(cx *core.Scope, api API, prefs *Prefs) *usagePage {
	p := &usagePage{
		cx:         cx,
		api:        api,
		prefs:      prefs,
		windowDays: core.NewSignal(cx, prefs.WindowDays),
		source:     core.NewSignal(cx, prefs.Source),
		model:      core.NewSignal(cx, prefs.Model),
		stats:      core.NewSignal[*session.UsageStats](cx, nil),
		loading:    core.NewSignal(cx, false),
		errMsg:     core.NewSignal(cx, ""),
		today:      core.NewSignal(cx, dayString(cx.WallTime())),
	}
	p.elapsed = shared.NewLoadElapsed(cx)
	p.latest = shared.NewLatestWins[session.UsageStats](func() {
		p.loading.Set(p.latest.Loading())
		p.errMsg.Set(p.latest.Error())
		if !p.latest.Loading() {
			p.elapsed.Finish()
		}
	})

	p.isToday = core.NewMemo(cx, func() bool { return p.windowDays.Get() == 1 })
	p.windowLabel = core.NewMemo(cx, func() string { return usageWindowLabel(p.windowDays.Get()) })
	p.allSources = core.NewMemoFunc(cx, func() []session.UsageSourceStats {
		value := p.stats.Get()
		if value == nil || len(value.Sources) == 0 {
			return []session.UsageSourceStats{}
		}
		return value.Sources
	}, nil)
	p.axis = core.NewMemoFunc(cx, func() []string {
		if p.isToday.Get() {
			return buildHourAxis()
		}
		sources := p.allSources.Get()
		days := make([]string, 0)
		for _, source := range sources {
			for _, point := range source.Days {
				days = append(days, point.Day)
			}
		}
		return buildDayAxis(days, p.windowDays.Get(), p.today.Get())
	}, slices.Equal)
	p.normalizedAll = core.NewMemoFunc(cx, func() []normalizedSource {
		return windowing(p.allSources.Get(), p.axis.Get(), p.isToday.Get())
	}, nil)
	p.agentSources = core.NewMemoFunc(cx, func() []session.UsageSourceStats {
		sources := p.allSources.Get()
		selected := p.source.Get()
		if selected == AllSources {
			return sources
		}
		out := make([]session.UsageSourceStats, 0, len(sources))
		for _, source := range sources {
			if string(source.SourceApp) == selected {
				out = append(out, source)
			}
		}
		return out
	}, nil)
	p.sourceOptions = core.NewMemoFunc(cx, func() []filterOption {
		return sourceOptionsFromSummaries(windowSourceSummaries(p.normalizedAll.Get(), p.axis.Get()))
	}, slices.Equal)
	p.modelOptions = core.NewMemoFunc(cx, func() []filterOption {
		return modelOptionsFromSummaries(windowModelSummaries(p.agentSources.Get(), p.axis.Get(), p.isToday.Get()))
	}, slices.Equal)
	p.normalizedSources = core.NewMemoFunc(cx, func() []normalizedSource {
		sources := p.agentSources.Get()
		axis := p.axis.Get()
		if p.model.Get() == AllModels {
			return windowing(sources, axis, p.isToday.Get())
		}
		return modelFilteredSources(sources, axis, p.model.Get(), p.isToday.Get())
	}, nil)
	p.metrics = core.NewMemo(cx, func() metrics {
		return computeMetrics(p.normalizedSources.Get(), p.axis.Get())
	})
	p.hasWindowUsage = core.NewMemo(cx, func() bool {
		return hasAnyUsage(p.normalizedAll.Get())
	})
	p.chartSeries = core.NewMemoFunc(cx, func() []chartSeries {
		return buildChartSeries(p.normalizedSources.Get(), p.axis.Get())
	}, nil)
	p.watchFilters()
	return p
}

func (p *usagePage) setWindowDays(days int) {
	p.prefs.setWindowDays(days)
	p.windowDays.Set(p.prefs.WindowDays)
}

func (p *usagePage) setSource(source string) {
	p.prefs.setSource(source)
	p.source.Set(p.prefs.Source)
	p.model.Set(p.prefs.Model)
}

func (p *usagePage) setModel(model string) {
	p.prefs.setModel(model)
	p.model.Set(p.prefs.Model)
}

func (p *usagePage) clearFilters() {
	p.setSource(AllSources)
}

func (p *usagePage) watchFilters() {
	core.WatchFunc(p.cx, func() filterWatchKey {
		return filterWatchKey{
			sourceOptions: p.sourceOptions.Get(),
			modelOptions:  p.modelOptions.Get(),
			statsLoaded:   p.stats.Get() != nil,
		}
	}, filterWatchKeyEqual, func(key filterWatchKey) {
		// 首次响应前来源选项只有「全部」，此时应用回落会误清从偏好恢复的筛选。
		if !key.statsLoaded {
			return
		}
		selectedSource := p.source.GetUntracked()
		selectedModel := p.model.GetUntracked()
		nextSource, nextModel := filterFallback(selectedSource, selectedModel, key.sourceOptions, key.modelOptions)
		if nextSource != selectedSource {
			p.setSource(nextSource)
			return
		}
		if nextModel != selectedModel {
			p.setModel(nextModel)
		}
	})
}

func (p *usagePage) loadUsageStats() {
	if p.latest.Loading() {
		return
	}
	p.today.Set(dayString(p.cx.WallTime()))
	p.elapsed.Start()
	api := p.api
	p.latest.Run(p.cx, func() (session.UsageStats, error) {
		return api.GetUsageStats()
	}, func(value session.UsageStats) {
		next := value
		p.stats.Set(&next)
	}, "用量数据加载失败", nil, nil)
}

func (p *usagePage) render() core.Node {
	return core.View{
		TestID: "usage-page",
		Style:  ui.FillRest,
		Children: []core.Node{
			shared.PageHeader("会话统计", "各 Agent 的 token 消耗与缓存效率"),
			shared.PageBody(
				p.renderToolbar(),
				shared.LoadErrorBox(
					func() string { return p.errMsg.Get() },
					func() bool { return p.loading.Get() },
					"重试",
					p.loadUsageStats,
					"usage-error",
				),
				core.Show{
					When: func() bool { return p.loading.Get() && p.stats.Get() == nil },
					Then: func(cx *core.Scope) core.Node { return p.renderLoading(cx) },
				},
				core.Show{
					When: func() bool { return p.stats.Get() != nil },
					Then: func(cx *core.Scope) core.Node { return p.renderStats(cx) },
				},
				core.Show{
					When: func() bool { return !p.loading.Get() && p.stats.Get() == nil },
					Then: func(*core.Scope) core.Node {
						return shared.EmptyState("暂无用量数据", "usage-empty")
					},
				},
			),
		},
	}
}

func (p *usagePage) renderToolbar() core.Node {
	selectStyle := core.Style{Width: core.Pt(220)}
	sourceSelect := ui.Select[string]{
		OptionsFunc: func() []ui.Option[string] {
			return toUIOptions(p.sourceOptions.Get())
		},
		Value:    func() string { return p.source.Get() },
		OnChange: p.setSource,
		Label:    "选择 Agent 工具",
		TestID:   "usage-source-select",
		Style:    selectStyle,
	}
	modelSelect := ui.Select[string]{
		OptionsFunc: func() []ui.Option[string] {
			return toUIOptions(p.modelOptions.Get())
		},
		Value:    func() string { return p.model.Get() },
		OnChange: p.setModel,
		Label:    "选择模型",
		TestID:   "usage-model-select",
		Style:    selectStyle,
	}
	windows := make([]ui.Option[int], 0, len(usageWindows))
	for _, option := range usageWindows {
		windows = append(windows, ui.Option[int]{
			Value:  option.Days,
			Label:  option.Label,
			TestID: fmt.Sprintf("usage-window-%d", option.Days),
		})
	}
	tabs := ui.Tabs[int]{
		Variant:  ui.TabsSegmented,
		Size:     ui.SizeSmall,
		Options:  windows,
		Value:    func() int { return p.windowDays.Get() },
		OnChange: p.setWindowDays,
		Label:    "时间窗口",
		TestID:   "usage-window-tabs",
	}
	refresh := ui.Button{
		Text:      "刷新",
		BusyLabel: "刷新中",
		Variant:   ui.ButtonSecondary,
		Busy:      func() bool { return p.loading.Get() },
		Disabled:  func() bool { return p.loading.Get() },
		OnPress:   p.loadUsageStats,
		TestID:    "usage-refresh",
		Style:     core.Style{MinWidth: core.Pt(84)},
	}
	return shared.Card([]core.Node{
		shared.Toolbar(
			filterField("Agent", sourceSelect),
			filterField("模型", modelSelect),
			tabs,
			refresh,
		),
	}, "usage-toolbar")
}

func toUIOptions(options []filterOption) []ui.Option[string] {
	out := make([]ui.Option[string], 0, len(options))
	for _, option := range options {
		out = append(out, ui.Option[string]{Value: option.Value, Label: option.Label})
	}
	return out
}

func filterField(label string, control core.Node) core.Node {
	return shared.Row(shared.Muted(label), control)
}

func (p *usagePage) renderLoading(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		TestID: "usage-loading",
		Role:   core.RoleStatus,
		Label:  "正在加载会话用量",
		Style: core.Style{
			Padding:    core.Symmetric(32, 0),
			AlignItems: core.AlignCenter,
			Gap:        8,
		},
		Children: []core.Node{
			centerText(core.Text{
				Content:   "正在扫描各 agent 的会话用量,首次扫描大体积转录需要一点时间…",
				Style:     ui.TypeBody,
				StyleFunc: ui.Colored(colors.Text),
			}),
			ui.Tabular(core.Text{
				TestID:      "usage-loading-elapsed",
				ContentFunc: func() string { return "已用时 " + p.elapsed.Text.Get() },
				Style:       ui.TypeCode,
				StyleFunc:   ui.Colored(colors.Muted),
			}),
			ui.Progress{
				Indeterminate: func() bool { return p.loading.Get() },
				Label:         "正在加载会话用量",
				TestID:        "usage-loading-progress",
				Style:         core.Style{Width: core.Pt(220)},
			},
		},
	}
}

func (p *usagePage) renderStats(cx *core.Scope) core.Node {
	return shared.StackGap(20,
		p.renderMetrics(cx),
		p.renderChartCard(cx),
	)
}

func (p *usagePage) renderMetrics(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	metricsValue := func() metrics { return p.metrics.Get() }
	totalCard := p.metricCard("usage-metric-total", 2, 360,
		mediumCaption(core.Text{
			ContentFunc: func() string { return totalCardLabel(p.isToday.Get(), p.windowLabel.Get()) },
			Style:       ui.TypeCaption,
			StyleFunc:   ui.Colored(colors.Muted),
		}),
		[]core.Node{
			monoText(core.Text{
				TestID:      "usage-metric-total-value",
				ContentFunc: func() string { return shared.FormatTokenCount(float64(metricsValue().TotalTokens)) },
				Style:       ui.TypeHeading,
				StyleFunc:   ui.Colored(colors.Text),
			}),
			p.renderComposition(cx),
		},
	)
	dailyCard := p.metricCard("usage-metric-daily", 1, 180,
		mediumCaption(core.Text{
			Content:   "日均消耗",
			Style:     ui.TypeCaption,
			StyleFunc: ui.Colored(colors.Muted),
		}),
		[]core.Node{
			monoText(core.Text{
				TestID:      "usage-metric-daily-value",
				ContentFunc: func() string { return shared.FormatTokenCount(metricsValue().DailyAverage) },
				Style:       ui.TypeTitle,
				StyleFunc:   ui.Colored(colors.Text),
			}),
			core.Text{
				TestID: "usage-metric-daily-meta",
				ContentFunc: func() string {
					if count := len(p.axis.Get()); count > 0 {
						return fmt.Sprintf("按 %d 个自然日平均", count)
					}
					return "按窗口内自然日平均"
				},
				Style:     ui.TypeCaption,
				StyleFunc: ui.Colored(colors.Muted),
			},
		},
	)
	cacheCard := p.metricCard("usage-metric-cache-rate", 1, 180,
		mediumCaption(core.Text{
			Content:   "缓存命中率",
			Style:     ui.TypeCaption,
			StyleFunc: ui.Colored(colors.Muted),
		}),
		[]core.Node{
			monoText(core.Text{
				TestID:      "usage-metric-cache-rate-value",
				ContentFunc: func() string { return formatMetricsCacheHitRate(metricsValue()) },
				Style:       ui.TypeTitle,
				StyleFunc:   ui.Colored(colors.Text),
			}),
			core.Text{
				Content:   "缓存读 / (输入 + 缓存读)",
				Style:     ui.TypeCaption,
				StyleFunc: ui.Colored(colors.Muted),
			},
		},
	)
	return core.View{
		TestID: "usage-metrics",
		Style: core.Style{
			Direction:  core.Row,
			Wrap:       core.Wrap,
			Gap:        16,
			AlignItems: core.AlignStretch,
		},
		Children: []core.Node{
			totalCard,
			core.Show{
				When: func() bool { return !p.isToday.Get() },
				Then: func(*core.Scope) core.Node { return dailyCard },
			},
			cacheCard,
		},
	}
}

func (p *usagePage) metricCard(testID string, grow float32, basis core.Points, header core.Node, children []core.Node) core.Node {
	return shared.SectionCard(shared.SectionCardProps{
		Header:   []core.Node{header},
		Children: children,
		TestID:   testID,
		Style: core.Style{
			FlexGrow:  grow,
			FlexBasis: core.Pt(basis),
			MinWidth:  core.Pt(200),
		},
	})
}

func totalCardLabel(isToday bool, windowLabel string) string {
	if isToday {
		return "今日总消耗"
	}
	if windowLabel == "全部" {
		return "累计总消耗"
	}
	return windowLabel + "总消耗"
}

func compositionColor(cx *core.Scope, key string) core.Color {
	colors := ui.ColorsOf(cx).Now()
	switch key {
	case "input":
		return colors.AccentFill
	case "output":
		return colors.Warn
	case "cacheRead":
		return colors.Up
	default:
		return colors.Faint
	}
}

func compositionLookup(parts []compositionPart, key string) compositionPart {
	for _, part := range parts {
		if part.Key == key {
			return part
		}
	}
	return compositionPart{}
}

func (p *usagePage) renderComposition(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	segments := make([]core.Node, 0, len(compositionDefinitions))
	for _, def := range compositionDefinitions {
		d := def
		segments = append(segments, core.View{
			StyleFunc: func() core.Style {
				part := compositionLookup(usageComposition(p.metrics.Get()), d.Key)
				return core.Style{
					Height:     core.Pct(100),
					Width:      core.Pct(float32(part.Share * 100)),
					Background: compositionColor(cx, d.Key),
				}
			},
		})
	}
	track := core.View{
		TestID: "usage-composition",
		Role:   core.RoleImage,
		LabelFunc: func() string {
			parts := usageComposition(p.metrics.Get())
			label := ""
			for i, part := range parts {
				if i > 0 {
					label += "，"
				}
				label += part.Label + " " + shared.FormatTokenCount(float64(part.Value))
			}
			return label
		},
		Style: core.Style{
			Direction:    core.Row,
			Height:       core.Pt(8),
			CornerRadius: ui.RadiusFull,
			Overflow:     core.Hidden,
			Width:        core.Pct(100),
		},
		StyleFunc: ui.Filled(colors.Track),
		Children:  segments,
	}

	legendItems := make([]core.Node, 0, len(compositionDefinitions))
	for _, def := range compositionDefinitions {
		d := def
		legendItems = append(legendItems, shared.RowGap(6,
			legendDot(func() core.Color { return compositionColor(cx, d.Key) }),
			fillCaption(core.Text{
				Content:   d.Label,
				Style:     ui.TypeCaption,
				StyleFunc: ui.Colored(colors.Muted),
			}),
			mediumCaption(core.Text{
				ContentFunc: func() string {
					part := compositionLookup(usageComposition(p.metrics.Get()), d.Key)
					return shared.FormatTokenCount(float64(part.Value))
				},
				Style:     ui.TypeCaption,
				StyleFunc: ui.Colored(colors.Text),
			}),
		))
	}
	legend := core.View{
		TestID:   "usage-composition-legend",
		Children: []core.Node{shared.Grid(200, 12, legendItems...)},
	}
	return shared.StackGap(8, track, legend)
}

func (p *usagePage) renderChartCard(cx *core.Scope) core.Node {
	header := core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		children := []core.Node{
			core.Text{
				Role: core.RoleHeader,
				ContentFunc: func() string {
					if p.isToday.Get() {
						return "各 Agent 每小时消耗"
					}
					return "各 Agent 每日消耗"
				},
				Style:     ui.TypeTitle,
				StyleFunc: ui.Colored(colors.Text),
			},
		}
		children = append(children, core.Show{
			When: func() bool { return p.model.Get() != AllModels },
			Then: func(cx *core.Scope) core.Node {
				colors := ui.ColorsOf(cx)
				return core.Text{
					TestID:      "usage-chart-meta",
					ContentFunc: func() string { return "仅统计模型 " + p.model.Get() },
					Style:       ui.TypeCaption,
					StyleFunc:   ui.Colored(colors.Muted),
				}
			},
		})
		return shared.StackGap(2, children...)
	})

	emptyWindow := shared.EmptyState("暂无用量数据", "usage-chart-empty")
	filteredEmpty := core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		return core.View{
			TestID: "usage-filtered-empty",
			Style: core.Style{
				Padding:        core.All(24),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Gap:            10,
			},
			Children: []core.Node{
				centerText(core.Text{
					Content:   "当前筛选条件下没有消耗数据",
					Style:     ui.TypeBody,
					StyleFunc: ui.Colored(colors.Muted),
				}),
				core.Show{
					When: func() bool { return p.hasActiveFilters() },
					Then: func(*core.Scope) core.Node {
						return ui.Button{
							Text:    "清除筛选",
							Variant: ui.ButtonSecondary,
							Size:    ui.SizeSmall,
							TestID:  "usage-clear-filters",
							OnPress: p.clearFilters,
						}
					},
				},
			},
		}
	})
	chart := trendChart(cx, chartInput{
		Axis:   func() []string { return p.axis.Get() },
		Series: func() []chartSeries { return p.chartSeries.Get() },
		Hour:   func() bool { return p.isToday.Get() },
	})

	return shared.SectionCard(shared.SectionCardProps{
		Header: []core.Node{header},
		Children: []core.Node{
			core.Group{
				core.Show{
					When: func() bool { return !p.hasWindowUsage.Get() },
					Then: func(*core.Scope) core.Node { return emptyWindow },
				},
				core.Show{
					When: func() bool {
						hasUsage := p.hasWindowUsage.Get()
						series := p.chartSeries.Get()
						return hasUsage && len(series) == 0
					},
					Then: func(*core.Scope) core.Node { return filteredEmpty },
				},
				core.Show{
					When: func() bool {
						hasUsage := p.hasWindowUsage.Get()
						series := p.chartSeries.Get()
						return hasUsage && len(series) > 0
					},
					Then: func(*core.Scope) core.Node { return chart },
				},
			},
		},
		TestID: "usage-chart-card",
	})
}

func (p *usagePage) hasActiveFilters() bool {
	return p.source.Get() != AllSources || p.model.Get() != AllModels
}
