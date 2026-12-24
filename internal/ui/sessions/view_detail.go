package sessions

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/session"
	"reins/internal/ui/shared"
)

func sessionDetailView(cx *core.Scope, st *State) core.Node {
	backBar := core.View{
		TestID: "sessions-detail-bar",
		Style:  core.Style{Padding: core.Symmetric(10, 20)},
		Children: []core.Node{
			shared.ToolbarRow(
				ui.Button{
					Text:    "返回会话列表",
					Label:   "返回会话列表",
					Icon:    lucide.ArrowLeft,
					Variant: ui.ButtonGhost,
					Size:    ui.SizeSmall,
					OnPress: st.backToList,
					TestID:  "sessions-back",
				},
			),
		},
	}

	detailRef := &core.Ref{}
	scroll := core.Scroll{
		Ref:           detailRef,
		TestID:        "sessions-detail-scroll",
		Style:         ui.FillRest,
		ContentOffset: core.Point{Y: core.Points(st.detailScrollY)},
		OnScroll:      func(event core.ScrollEvent) { st.OnDetailScroll(float64(event.Offset.Y)) },
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Padding: core.Edges{Top: 16, Right: 20, Bottom: 32, Left: 20},
				},
				Children: []core.Node{
					shared.StackGap(16,
						core.Show{
							When: func() bool { return st.detailError.Get() != "" },
							Then: func(cx *core.Scope) core.Node {
								return shared.LoadErrorBox(
									func() string { return st.detailError.Get() },
									func() bool { return st.loadingDetail.Get() },
									"",
									st.retryLoadDetail,
									"sessions-detail-error",
								)
							},
							Else: func(cx *core.Scope) core.Node { return detailStage(cx, st) },
						},
					),
				},
			},
		},
	}

	return core.View{
		TestID:   "sessions-detail-page",
		Style:    ui.FillRest,
		Children: []core.Node{backBar, scroll},
	}
}

func detailStage(cx *core.Scope, st *State) core.Node {
	stage := core.NewMemo(cx, func() string {
		if st.overview.Get() == nil {
			if st.loadingDetail.Get() {
				return "skeleton"
			}
			return "empty"
		}
		return "detail"
	})
	return core.Dynamic(func(cx *core.Scope) core.Node {
		switch stage.Get() {
		case "skeleton":
			return detailSkeleton()
		case "empty":
			return shared.EmptyState("请选择一个会话以查看其转录内容和元数据。", "sessions-detail-empty")
		default:
			return detailPanel(cx, st)
		}
	})
}

func detailSkeleton() core.Node {
	gridCells := make([]core.Node, 0, 4)
	for i := range 4 {
		gridCells = append(gridCells, shared.StackGap(6,
			ui.SkeletonBlock{Width: core.Pct(40), Height: core.Pt(10), Index: i},
			ui.SkeletonBlock{Width: core.Pct(85), Height: core.Pt(12), Index: i + 4},
		))
	}
	return core.View{
		TestID: "sessions-detail-skeleton",
		Children: []core.Node{shared.StackGap(16,
			shared.Card([]core.Node{
				ui.SkeletonBlock{Width: core.Pct(42), Height: core.Pt(20)},
				ui.SkeletonBlock{Width: core.Pct(30), Height: core.Pt(12), Index: 1},
				shared.Grid(140, 12, gridCells...),
			}, ""),
			shared.Card([]core.Node{
				ui.SkeletonBlock{Width: core.Pct(28), Height: core.Pt(16)},
				ui.SkeletonBlock{Width: core.Pct(90), Height: core.Pt(12), Index: 2},
				ui.SkeletonBlock{Width: core.Pct(64), Height: core.Pt(12), Index: 3},
			}, ""),
			shared.Card([]core.Node{
				ui.SkeletonBlock{Width: core.Pct(28), Height: core.Pt(16)},
				ui.SkeletonBlock{Width: core.Pct(92), Height: core.Pt(12), Index: 4},
				ui.SkeletonBlock{Width: core.Pct(84), Height: core.Pt(12), Index: 5},
				ui.SkeletonBlock{Width: core.Pct(54), Height: core.Pt(12), Index: 6},
			}, ""),
		)},
	}
}

func detailPanel(cx *core.Scope, st *State) core.Node {
	return core.View{
		TestID: "session-detail-panel",
		Children: []core.Node{shared.StackGap(24,
			overviewSection(cx, st),
			timelineSection(cx, st),
			subagentGroupDialogNode(st),
			core.Show{
				When: func() bool { return st.loadingDetail.Get() },
				Then: func(cx *core.Scope) core.Node {
					colors := ui.ColorsOf(cx)
					return core.View{
						TestID: "sessions-detail-loading",
						Role:   core.RoleStatus,
						Label:  "正在加载会话详情",
						Children: []core.Node{
							shared.Card([]core.Node{
								core.View{
									Style: core.Style{
										Direction: core.Row, AlignItems: core.AlignCenter,
										JustifyContent: core.JustifyCenter, Gap: 10,
									},
									Children: []core.Node{
										ui.Spinner{},
										core.Text{Content: "正在加载会话详情...", Style: ui.TypeLabel, StyleFunc: ui.Colored(colors.Text)},
										core.Text{
											ContentFunc: func() string { return "已用时 " + st.detailElapsed.Text.Get() },
											Style:       ui.TypeCaption,
											StyleFunc:   ui.Colored(colors.Muted),
										},
									},
								},
							}, ""),
						},
					}
				},
			},
		)},
	}
}

func overviewSection(cx *core.Scope, st *State) core.Node {
	colors := ui.ColorsOf(cx)
	summaryOf := func() (session.SessionSummary, bool) {
		ov := st.overview.Get()
		if ov == nil {
			return session.SessionSummary{}, false
		}
		return ov.Summary, true
	}
	titleFunc := func() string {
		if s, ok := summaryOf(); ok {
			return s.Title
		}
		return ""
	}
	idFunc := func() string {
		if s, ok := summaryOf(); ok {
			return s.SourceSessionID
		}
		return ""
	}

	titleText := core.Text{
		TestID:             "session-detail-title",
		Role:               core.RoleHeader,
		AccessibilityLevel: func() int { return 2 },
		ContentFunc:        titleFunc,
		MaxLines:           3,
		EllipsizeMode:      core.EllipsizeTail,
		Style:              ui.TypeHeading,
		StyleFunc:          ui.Colored(colors.Text),
	}
	titleView := core.View{
		Tooltip:  core.Text{ContentFunc: titleFunc, Style: ui.TypeCaption},
		Children: []core.Node{titleText},
	}
	idText := core.Text{
		TestID:        "session-detail-session-id",
		ContentFunc:   idFunc,
		MaxLines:      1,
		EllipsizeMode: core.EllipsizeTail,
		Style:         ui.TypeCode,
		StyleFunc:     ui.Colored(colors.Muted),
	}
	idView := core.View{
		Tooltip:  core.Text{ContentFunc: idFunc, Style: ui.TypeCaption},
		Children: []core.Node{idText},
	}
	headerBlock := shared.StackGap(4, titleView, idView)

	valueStyle := shrink(ui.TypeBody)
	field := func(label string, value func() string) core.Node {
		return shared.ToolbarRow(
			shared.Muted(label),
			core.Text{ContentFunc: value, Style: valueStyle, StyleFunc: ui.Colored(colors.Text)},
		)
	}
	wideField := func(label string, value core.Node) core.Node {
		return core.View{
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignBaseline, Gap: 6, FlexGrow: 1, MinWidth: core.Pt(0)},
			Children: []core.Node{
				shared.Muted(label),
				value,
			},
		}
	}

	fields := []core.Node{
		field("来源", func() string {
			if s, ok := summaryOf(); ok {
				return formatSourceAppName(s.SourceApp)
			}
			return ""
		}),
		field("分支", func() string {
			if s, ok := summaryOf(); ok {
				return optionalStringOrUnknown(s.GitBranch)
			}
			return "未知"
		}),
		field("创建时间", func() string {
			if s, ok := summaryOf(); ok {
				return shared.FormatTimestamp(s.CreatedAt)
			}
			return "未知"
		}),
		field("更新时间", func() string {
			if s, ok := summaryOf(); ok {
				return shared.FormatTimestamp(s.UpdatedAt)
			}
			return "未知"
		}),
	}
	grid := shared.Toolbar(fields...)

	cwdValue := core.Text{
		ContentFunc: func() string {
			if s, ok := summaryOf(); ok {
				return optionalStringOrUnknown(s.Cwd)
			}
			return "未知"
		},
		Style:     shrink(ui.TypeCode),
		StyleFunc: ui.Colored(colors.Text),
	}
	cwdRow := wideField("工作目录", cwdValue)

	modelsRow := core.Show{
		When: func() bool {
			s, ok := summaryOf()
			return ok && len(s.Models) > 0
		},
		Then: func(cx *core.Scope) core.Node {
			return wideField("模型", core.Text{
				ContentFunc: func() string {
					if s, ok := summaryOf(); ok {
						return formatSessionModels(s.Models)
					}
					return ""
				},
				Style:     shrink(ui.TypeCode),
				StyleFunc: ui.Colored(colors.Text),
			})
		},
	}

	tokenRow := core.Show{
		When: func() bool {
			s, ok := summaryOf()
			return ok && s.TokenUsage != nil
		},
		Then: func(cx *core.Scope) core.Node {
			usageOf := func() *session.SessionTokenUsage {
				if s, ok := summaryOf(); ok {
					return s.TokenUsage
				}
				return nil
			}
			rateText := func() string {
				return "命中率 " + cacheHitRateText(usageOf())
			}
			tokenText := func(label string, pick func(*session.SessionTokenUsage) uint64) func() string {
				return func() string {
					u := usageOf()
					if u == nil {
						return label + " 0 (0)"
					}
					value := pick(u)
					return label + " " + shared.FormatTokenCountUint(value) + " (" + shared.FormatIntWithCommas(value) + ")"
				}
			}
			mutedText := func(fn func() string) core.Node {
				return core.Text{
					ContentFunc: fn,
					Style:       ui.TypeCode,
					StyleFunc:   ui.Colored(colors.Muted),
				}
			}
			tokenValues := core.View{
				Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0)},
				Children: []core.Node{shared.Toolbar(
					mutedText(rateText),
					mutedText(tokenText("输入", func(u *session.SessionTokenUsage) uint64 { return u.InputTokens })),
					mutedText(tokenText("输出", func(u *session.SessionTokenUsage) uint64 { return u.OutputTokens })),
					mutedText(tokenText("缓存读", func(u *session.SessionTokenUsage) uint64 { return u.CacheReadTokens })),
					mutedText(tokenText("缓存写", func(u *session.SessionTokenUsage) uint64 { return u.CacheWriteTokens })),
				)},
			}
			return wideField("Token 消耗", tokenValues)
		},
	}

	transcriptPath := func() string {
		if s, ok := summaryOf(); ok {
			return s.TranscriptPath
		}
		return ""
	}
	transcriptRow := wideField("转录文件", shared.Tooltip{
		TextFunc: transcriptPath,
		Style:    core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
		Trigger: core.Text{
			TestID:        "sessions-transcript-path",
			ContentFunc:   transcriptPath,
			MaxLines:      1,
			EllipsizeMode: core.EllipsizeTail,
			Style:         ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
			StyleFunc:     ui.Colored(colors.Muted),
		},
	})

	return shared.SectionCard(shared.SectionCardProps{
		Header:   []core.Node{headerBlock},
		Children: []core.Node{grid, cwdRow, modelsRow, tokenRow, shared.Divider(), transcriptRow},
		TestID:   "sessions-overview-card",
	})
}

func timelineSection(cx *core.Scope, st *State) core.Node {
	controlsRow := shared.Toolbar(
		ui.Tabs[string]{
			Variant: ui.TabsUnderline,
			Size:    ui.SizeSmall,
			Label:   "时间线视图",
			TestID:  "sessions-timeline-tabs",
			Options: []ui.Option[string]{
				{Value: tabMessages, Label: "消息", TestID: "sessions-timeline-tab-messages"},
				{Value: tabEvents, Label: "raw", TestID: "sessions-timeline-tab-events"},
			},
			Value:    st.timelineTab.Get,
			OnChange: st.setTimelineTab,
		},
		ui.Input{
			Value:    st.timelineFilter.Get,
			OnChange: st.setTimelineFilter,
			PlaceholderFunc: func() string {
				if st.timelineTab.Get() == tabMessages {
					return "按消息内容、工具名、块类型筛选"
				}
				return "按记录类型、摘要、载荷筛选"
			},
			Label:  "筛选时间线",
			Role:   core.RoleSearchField,
			TestID: "sessions-timeline-filter",
			Style:  core.Style{Width: core.Pt(300)},
		},
	)

	agentTabs := core.Show{
		When: func() bool {
			ov := st.overview.Get()
			return ov != nil && len(nonRootAgents(ov.Agents)) > 0
		},
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "sessions-agent-tabs",
				Children: []core.Node{shared.Toolbar(
					core.Each(
						func() []session.SessionAgent {
							ov := st.overview.Get()
							if ov == nil {
								return nil
							}
							return nonRootAgents(ov.Agents)
						},
						func(agent session.SessionAgent) string { return agent.SessionID },
						func(cx *core.Scope, item func() session.SessionAgent, index func() int) core.Node {
							agent := core.Untracked(cx, item)
							sessionID := agent.SessionID
							labelFunc := func() string {
								current := core.Untracked(cx, item)
								ov := st.overview.Get()
								if ov == nil {
									return current.Label
								}
								return agentDisplayLabel(sessionID, nonRootAgents(ov.Agents))
							}
							return ui.Button{
								TextFunc: labelFunc,
								Variant:  ui.ButtonGhost,
								Size:     ui.SizeSmall,
								OnPress:  func() { st.openSubagentForSession(sessionID) },
								TestID:   "sessions-agent-tab-" + sessionID,
							}
						},
					),
				)},
			}
		},
	}

	content := core.Show{
		When: func() bool { return st.timelineTab.Get() == tabMessages },
		Then: func(cx *core.Scope) core.Node { return messageTimelineNode(cx, st) },
		Else: func(cx *core.Scope) core.Node { return eventTimelineNode(cx, st) },
	}

	return shared.SectionCard(shared.SectionCardProps{
		Header:   []core.Node{controlsRow, agentTabs},
		Children: []core.Node{content},
		TestID:   "sessions-timeline-card",
		BodyGap:  10,
	})
}

func nonRootAgents(agents []session.SessionAgent) []session.SessionAgent {
	out := make([]session.SessionAgent, 0, len(agents))
	for _, agent := range agents {
		if !agent.IsRoot {
			out = append(out, agent)
		}
	}
	return out
}
