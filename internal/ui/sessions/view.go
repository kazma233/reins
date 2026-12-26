package sessions

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/session"
	"reins/internal/ui/shared"
)

const (
	archivedLabel   = "已归档"
	archivedHint    = "该会话已被工具自身归档，默认不出现在它的会话列表里。"
	compressedLabel = "已压缩"
	compressedHint  = "转录以压缩形式存储的冷会话，打开时会先解压。"
)

// View 在当前模式 scope 渲染会话工作区；持久状态在 State，本地信号随挂载树销毁重建。
func View(cx *core.Scope, st *State) core.Node {
	st.Enter()
	cx.Cleanup(st.Leave)
	colors := ui.ColorsOf(cx)
	return core.View{
		TestID:    "sessions-page",
		Style:     ui.FillRest,
		StyleFunc: ui.Filled(colors.Background),
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				switch st.view.Get() {
				case viewDetail:
					return sessionDetailView(cx, st)
				default:
					return sessionListView(cx, st)
				}
			}),
		},
	}
}

func sourceOptions(st *State) []ui.Option[string] {
	sources := st.sources.Get()
	availableCount := 0
	for _, source := range sources {
		if source.Available {
			availableCount += source.SessionCount
		}
	}
	options := make([]ui.Option[string], 0, len(sources)+1)
	options = append(options, ui.Option[string]{Value: allSources, Label: fmt.Sprintf("全部 · %d", availableCount)})
	for _, source := range sources {
		disabled := !source.Available
		options = append(options, ui.Option[string]{
			Value:    string(source.App),
			Label:    fmt.Sprintf("%s · %d", formatSourceAppName(source.App), source.SessionCount),
			Disabled: func() bool { return disabled },
		})
	}
	return options
}

func sessionListView(cx *core.Scope, st *State) core.Node {
	header := shared.PageHeader(
		"历史会话",
		"读取各 AI 编码工具本地目录中的会话记录",
		ui.Select[string]{
			OptionsFunc: func() []ui.Option[string] { return sourceOptions(st) },
			Value:       st.selectedSource.Get,
			OnChange:    st.selectSource,
			Disabled: func() bool {
				return st.refreshing.Get() || st.loadingSources.Get() || st.loadingSessions.Get() || st.loadingMore.Get()
			},
			Label:  "会话来源",
			TestID: "sessions-source-select",
			Style:  core.Style{Width: core.Pt(210)},
		},
		ui.Input{
			Value:       st.sessionQuery.Get,
			OnChange:    st.setQuery,
			Placeholder: "按标题或 Session ID 模糊搜索",
			Label:       "筛选会话",
			Role:        core.RoleSearchField,
			TestID:      "sessions-search",
			Style:       core.Style{Width: core.Pt(250)},
		},
		ui.IconButton{
			Icon: lucide.ArrowUpDown,
			LabelFunc: func() string {
				if st.reverse.Get() {
					return "切换为当前排序"
				}
				return "切换为反向排序"
			},
			Tooltip: func() string {
				if st.reverse.Get() {
					return "当前为反向排序，点击恢复默认排序"
				}
				return "当前为默认排序，点击切换为反向排序"
			},
			Selected: st.reverse.Get,
			OnPress:  st.toggleReverse,
			TestID:   "sessions-sort",
		},
		ui.Button{
			Text:    "刷新",
			Label:   "刷新会话来源",
			Variant: ui.ButtonSecondary,
			OnPress: st.handleRefresh,
			Disabled: func() bool {
				return st.loadingSources.Get() || st.loadingSessions.Get() || st.loadingMore.Get() || st.refreshing.Get()
			},
			TestID: "sessions-refresh",
			Style:  core.Style{MinWidth: core.Pt(88)},
		},
	)

	content := core.View{
		Style: ui.FillRest.Merge(core.Style{
			Gap:     8,
			Padding: core.Edges{Top: 16, Right: 20, Bottom: 12, Left: 20},
		}),
		Children: []core.Node{
			shared.LoadErrorBox(
				func() string { return st.sourceError.Get() },
				func() bool { return st.loadingSources.Get() },
				"",
				st.retryDetectSources,
				"sessions-source-error",
			),
			shared.LoadErrorBox(
				func() string { return st.listError.Get() },
				func() bool { return st.loadingSessions.Get() },
				"",
				st.reloadSessionList,
				"sessions-list-error",
			),
			core.Show{
				When: func() bool { return st.loadingSources.Get() },
				Then: func(cx *core.Scope) core.Node { return sourcesLoadingView(cx, st) },
				Else: func(cx *core.Scope) core.Node { return sessionListBody(cx, st) },
			},
		},
	}
	return core.View{
		TestID:   "sessions-list-page",
		Style:    ui.FillRest,
		Children: []core.Node{header, content},
	}
}

func sourcesLoadingView(cx *core.Scope, st *State) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		TestID: "sessions-sources-loading",
		Role:   core.RoleStatus,
		Label:  "正在检测会话来源",
		Style:  core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 14, Padding: core.All(24)},
		Children: []core.Node{
			core.View{Style: core.Style{Width: core.Pt(220)}, Children: []core.Node{
				ui.Progress{Indeterminate: func() bool { return true }, Label: "正在检测会话来源", TestID: "sessions-sources-progress"},
			}},
			shared.ToolbarRow(
				core.Text{Content: "正在扫描历史会话", Style: ui.TypeLabel, StyleFunc: ui.Colored(colors.Text)},
				core.Text{
					ContentFunc: func() string { return "已用时 " + st.sourceElapsed.Text.Get() },
					Style:       ui.TypeCaption,
					StyleFunc:   ui.Colored(colors.Muted),
				},
			),
		},
	}
}

func sessionListBody(cx *core.Scope, st *State) core.Node {
	colors := ui.ColorsOf(cx)
	statusBar := core.Show{
		When: func() bool { return st.loadingSessions.Get() },
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "sessions-list-loading",
				Children: []core.Node{shared.Toolbar(
					core.Text{
						ContentFunc: func() string {
							if strings.TrimSpace(st.sessionQuery.Get()) != "" {
								return "正在筛选会话..."
							}
							return "正在加载会话..."
						},
						Style:     ui.TypeCaption,
						StyleFunc: ui.Colored(colors.Muted),
					},
					core.Text{
						ContentFunc: func() string { return "已用时 " + st.listElapsed.Text.Get() },
						Style:       ui.TypeCaption,
						StyleFunc:   ui.Colored(colors.Muted),
					},
				)},
			}
		},
	}

	lastReset := st.listResetToken.GetUntracked()
	listRef := &core.Ref{}
	core.Watch(cx, func() int { return st.listResetToken.Get() }, func(token int) {
		if token == lastReset {
			return
		}
		lastReset = token
		listRef.ScrollTo(core.Point{Y: core.Points(st.listScrollY)}, false)
	})

	sessionsList := core.List{
		Ref:    listRef,
		TestID: "sessions-list",
		Count:  func() int { return len(st.sessions.Get()) },
		Key: func(i int) any {
			items := st.sessions.Get()
			if i < 0 || i >= len(items) {
				return ""
			}
			return sessionIdentityKey(items[i].SourceApp, items[i].SourceSessionID)
		},
		RowType: func(i int) any {
			items := st.sessions.Get()
			if i < 0 || i >= len(items) {
				return cardRowType{}
			}
			item := items[i]
			return cardRowType{
				showSource: st.selectedSource.GetUntracked() == allSources,
				hasModels:  len(item.Models) > 0,
				archived:   item.Archived,
				compressed: item.Compressed,
				hasUsage:   item.TokenUsage != nil,
			}
		},
		EstimatedSize: 65,
		Gap:           0,
		Style:         ui.FillRest.Merge(core.Style{Padding: core.Symmetric(6, 4)}),
		ContentOffset: core.Point{Y: core.Points(st.listScrollY)},
		OnScroll: func(event core.ScrollEvent) {
			st.OnListScroll(float64(event.Offset.Y))
			remaining := float64(event.ContentSize.Height) - float64(event.Offset.Y) - float64(event.Size.Height)
			if remaining <= 240 {
				st.autoLoadMore()
			}
		},
		OnLoadMore:        st.autoLoadMore,
		LoadMoreThreshold: 0.01,
		Row: func(cx *core.Scope, row core.ListRow) core.Node {
			return sessionCard(cx, st, row)
		},
		Empty: core.Dynamic(func(cx *core.Scope) core.Node {
			if st.loadingSessions.Get() {
				return sessionListSkeleton()
			}
			text := "该来源下暂无会话。"
			if strings.TrimSpace(st.sessionQuery.Get()) != "" {
				text = "没有匹配的会话。"
			}
			return shared.EmptyStateFill(text, "sessions-list-empty")
		}),
		Footer: core.Dynamic(func(cx *core.Scope) core.Node {
			return sessionListFooter(cx, st)
		}),
	}

	// The list's Empty block is content-sized inside its scroll area; when the
	// list is settled and empty, render a full-height centered empty state
	// instead so the message does not hover near the header.
	listContent := core.Show{
		When: func() bool { return !st.loadingSessions.Get() && len(st.sessions.Get()) == 0 },
		Then: func(cx *core.Scope) core.Node {
			text := "该来源下暂无会话。"
			if strings.TrimSpace(st.sessionQuery.Get()) != "" {
				text = "没有匹配的会话。"
			}
			return shared.EmptyStateFill(text, "sessions-list-empty")
		},
		Else: func(*core.Scope) core.Node {
			return core.View{Style: ui.FillRest, Children: []core.Node{sessionsList}}
		},
	}
	return core.View{
		Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Direction: core.Column, Gap: 4},
		Children: []core.Node{
			statusBar,
			core.View{Style: ui.FillRest, Children: []core.Node{listContent}},
		},
	}
}

func sessionListSkeleton() core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		rows := make([]core.Node, 0, 6)
		for i := range 6 {
			index := i
			rows = append(rows, core.View{
				TestID: fmt.Sprintf("sessions-skeleton-card-%d", index),
				Style: core.Style{
					Direction: core.Column, Gap: 6, MinWidth: core.Pt(0),
					Padding: core.Symmetric(10, 14), Borders: core.Edges{Bottom: 1},
				},
				StyleFunc: func() core.Style {
					return core.Style{BorderColors: core.EdgeColors{Bottom: colors.Line()}}
				},
				Children: []core.Node{
					ui.SkeletonBlock{Width: core.Pct(54), Height: core.Pt(14), Index: index * 2},
					ui.SkeletonBlock{Width: core.Pct(34), Height: core.Pt(10), Index: index*2 + 1},
				},
			})
		}
		return core.View{
			TestID:   "sessions-list-skeleton",
			Children: []core.Node{core.View{Style: core.Style{Direction: core.Column, MinWidth: core.Pt(0)}, Children: rows}},
		}
	})
}

type cardRowType struct {
	showSource bool
	hasModels  bool
	archived   bool
	compressed bool
	hasUsage   bool
}

func sessionSummaryAt(st *State, row core.ListRow) (session.SessionSummary, bool) {
	items := st.sessions.Get()
	index := row.Index()
	if index < 0 || index >= len(items) {
		return session.SessionSummary{}, false
	}
	return items[index], true
}

func sessionCard(cx *core.Scope, st *State, row core.ListRow) core.Node {
	colors := ui.ColorsOf(cx)
	titleFunc := func() string {
		if item, ok := sessionSummaryAt(st, row); ok {
			return item.Title
		}
		return ""
	}
	keyFunc := func() string {
		if item, ok := sessionSummaryAt(st, row); ok {
			return sessionIdentityKey(item.SourceApp, item.SourceSessionID)
		}
		return ""
	}
	summary := func() (session.SessionSummary, bool) { return sessionSummaryAt(st, row) }

	title := core.Text{
		ContentFunc:   titleFunc,
		MaxLines:      4,
		EllipsizeMode: core.EllipsizeTail,
		Style:         ui.TypeTitle,
		StyleFunc:     ui.Colored(colors.Text),
	}

	timeNode := core.Text{
		ContentFunc: func() string {
			if item, ok := summary(); ok {
				return shared.FormatTimestamp(item.UpdatedAt)
			}
			return ""
		},
		Style:     noWrap(ui.TypeCaption),
		StyleFunc: ui.Colored(colors.Muted),
	}

	sourceNode := core.Show{
		When: func() bool { return st.selectedSource.Get() == allSources },
		Then: func(cx *core.Scope) core.Node {
			return core.Text{
				ContentFunc: func() string {
					if item, ok := summary(); ok {
						return formatSourceAppName(item.SourceApp)
					}
					return ""
				},
				Style:     noWrap(ui.TypeCaption),
				StyleFunc: ui.Colored(colors.Muted),
			}
		},
	}

	modelsBadgeNode := core.Show{
		When: func() bool {
			if item, ok := summary(); ok {
				return len(item.Models) > 0
			}
			return false
		},
		Then: func(cx *core.Scope) core.Node {
			badgeText := func() string {
				if item, ok := summary(); ok {
					return sessionModelsBadge(item.Models)
				}
				return ""
			}
			hintText := func() string {
				if item, ok := summary(); ok {
					return "模型：" + formatSessionModels(item.Models)
				}
				return ""
			}
			return shared.Tooltip{
				TextFunc: hintText,
				Style: core.Style{
					Direction: core.Row, AlignItems: core.AlignCenter,
					FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100),
				},
				Trigger: core.Text{
					ContentFunc:   badgeText,
					MaxLines:      1,
					EllipsizeMode: core.EllipsizeTail,
					Style:         truncate(ui.TypeCode),
					StyleFunc:     ui.Colored(colors.Code),
				},
			}
		},
	}

	archivedNode := core.Show{
		When: func() bool {
			item, ok := summary()
			return ok && item.Archived
		},
		Then: func(cx *core.Scope) core.Node {
			return shared.Tooltip{
				Text:    archivedHint,
				Trigger: shared.BadgeTestID(archivedLabel, shared.ToneWarn, "session-chip-archived"),
			}
		},
	}
	compressedNode := core.Show{
		When: func() bool {
			item, ok := summary()
			return ok && item.Compressed
		},
		Then: func(cx *core.Scope) core.Node {
			return shared.Tooltip{
				Text:    compressedHint,
				Trigger: shared.BadgeTestID(compressedLabel, shared.ToneNeutral, "session-chip-compressed"),
			}
		},
	}

	usageNode := core.Show{
		When: func() bool {
			item, ok := summary()
			return ok && item.TokenUsage != nil
		},
		Then: func(cx *core.Scope) core.Node {
			return core.Text{
				ContentFunc: func() string {
					if item, ok := summary(); ok {
						return formatSessionUsage(item.TokenUsage)
					}
					return ""
				},
				MaxLines:      1,
				EllipsizeMode: core.EllipsizeTail,
				Style: ui.TypeCode.Merge(core.Style{
					FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0),
					TextAlign: core.TextAlignRight, WhiteSpace: core.WhiteSpaceNoWrap,
				}),
				StyleFunc: ui.Colored(colors.Muted),
			}
		},
	}

	metaRow := shared.Toolbar(
		timeNode,
		sourceNode,
		modelsBadgeNode,
		archivedNode,
		compressedNode,
		usageNode,
	)

	return core.View{
		Role:       core.RoleButton,
		TestIDFunc: func() string { return "session-card-" + keyFunc() },
		Selected:   func() bool { return keyFunc() != "" && st.selectedKey.Get() == keyFunc() },
		StyleFunc: func() core.Style {
			keys := ui.ColorsOf(cx)
			base := core.Style{
				Padding:      core.Symmetric(10, 14),
				Gap:          8,
				Hover:        ui.Hovered(cx),
				FocusVisible: ui.FocusRing(cx, -2),
				Borders:      core.Edges{Bottom: 1},
				BorderColors: core.EdgeColors{Bottom: keys.Line()},
			}
			if keyFunc() != "" && st.selectedKey.Get() == keyFunc() {
				tint := ui.TintsOf(cx).Accent()
				base.Background = tint
				base.BorderColors = core.EdgeColors{Bottom: keys.Accent()}
				base.Hover = &core.Style{Background: tint}
			}
			return base
		},
		OnPress: func(core.PressEvent) {
			if item, ok := summary(); ok {
				st.openSession(sessionIdentityKey(item.SourceApp, item.SourceSessionID))
			}
		},
		Children: []core.Node{title, metaRow},
	}
}

func sessionListFooterRow(testID string, role core.Role, row core.Node) core.Node {
	return core.View{
		TestID:   testID,
		Role:     role,
		Style:    core.Style{Padding: core.Symmetric(8, 4)},
		Children: []core.Node{row},
	}
}

func sessionListFooter(cx *core.Scope, st *State) core.Node {
	colors := ui.ColorsOf(cx)
	sessions := st.sessions.Get()
	if len(sessions) == 0 {
		return core.Group(nil)
	}
	loaded := func() string {
		return fmt.Sprintf("已加载 %d / %d", len(st.sessions.Get()), st.totalCount.Get())
	}
	loadedText := core.Text{ContentFunc: loaded, Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)}
	if st.loadingMore.Get() {
		return sessionListFooterRow("sessions-list-footer", core.RoleNone, shared.Toolbar(
			loadedText,
			core.Text{Content: "正在加载更多...", Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
		))
	}
	if errMsg := st.loadMoreError.Get(); errMsg != "" {
		return sessionListFooterRow("sessions-load-more-error", core.RoleAlert, shared.Toolbar(
			core.Text{
				Content:   errMsg,
				Style:     shrink(ui.TypeCaption),
				StyleFunc: ui.Colored(colors.Danger),
			},
			ui.Button{
				Text:    "重试",
				Size:    ui.SizeSmall,
				Variant: ui.ButtonSecondary,
				OnPress: st.retryLoadMore,
				TestID:  "sessions-load-more-retry",
			},
		))
	}
	if st.hasMore.Get() {
		return sessionListFooterRow("sessions-list-footer", core.RoleNone, shared.Toolbar(
			loadedText,
			core.Text{Content: "向下滚动以加载更多", Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
		))
	}
	if st.totalCount.Get() > 0 {
		return sessionListFooterRow("sessions-list-footer", core.RoleNone, shared.ToolbarRow(
			shared.Spacer(),
			core.Text{
				ContentFunc: func() string {
					return fmt.Sprintf("共加载 %d 条会话", len(st.sessions.Get()))
				},
				Style:     ui.TypeCaption,
				StyleFunc: ui.Colored(colors.Muted),
			},
		))
	}
	return core.Group(nil)
}
