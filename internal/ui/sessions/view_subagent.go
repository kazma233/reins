package sessions

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
)

func subagentEntryRowNode(cx *core.Scope, st *State, item func() timelineItem) core.Node {
	colors := ui.ColorsOf(cx)
	it := core.Untracked(cx, item)
	run := it.Run
	dialogOpen := core.NewSignal(cx, false)
	statusText := "完成"
	statusTone := shared.ToneSuccess
	if run != nil && isFailedSubagentRun(*run) {
		statusText = "失败"
		statusTone = shared.ToneDanger
	}
	header := core.View{
		Role:       core.RoleButton,
		TestIDFunc: func() string { return "timeline-subagent-" + item().Key },
		OnPress:    func(core.PressEvent) { dialogOpen.Set(true) },
		StyleFunc: func() core.Style {
			base := interactiveRowStyle(cx, core.Symmetric(8, 10))
			base.Background = ui.TintsOf(cx).Accent()
			base.BorderWidth = 1
			base.BorderColor = colors.Accent()
			return base
		},
		Children: []core.Node{
			shared.Badge("子代理", shared.ToneAccent),
			core.Text{
				ContentFunc: func() string { return item().Label },
				Style:       semiboldLabel(),
				StyleFunc:   ui.Colored(colors.Text),
			},
			shared.Badge(statusText, statusTone),
			core.Show{
				When: func() bool {
					it := item()
					return it.Title != nil && *it.Title != ""
				},
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						ContentFunc: func() string {
							it := item()
							if it.Title == nil {
								return ""
							}
							return *it.Title
						},
						MaxLines:      1,
						EllipsizeMode: core.EllipsizeTail,
						Style:         truncate(ui.TypeCaption),
						StyleFunc:     ui.Colored(colors.Muted),
					}
				},
			},
			ui.Icon(lucide.ChevronRight, 16, ui.Inherited),
		},
	}
	return core.View{
		TestIDFunc: func() string { return "timeline-subagent-wrap-" + item().Key },
		Children: []core.Node{
			shared.StackGap(6, header, subagentProcessDialogNode(st, run, dialogOpen)),
		},
	}
}

func subagentProcessDialogNode(st *State, run *subagentRun, open *core.Signal[bool]) core.Node {
	if run == nil {
		return core.Group(nil)
	}
	title := fmt.Sprintf("子代理过程 · %s（%d 条消息）", run.agentLabel(), len(run.NestedMessages))
	return shared.Dialog(shared.DialogProps{
		Open: open.Get,
		OnOpenChange: func(next bool) {
			if !next {
				open.Set(false)
			}
		},
		TestID:      "sessions-subagent-process-dialog",
		Title:       title,
		Width:       shared.DialogWidthWide,
		BodyTestID:  "sessions-subagent-process-body-scroll",
		CloseTestID: "sessions-subagent-process-close",
		Body: []core.Node{
			core.Show{
				When: open.Get,
				Then: func(cx *core.Scope) core.Node {
					return subagentProcessBody(cx, st, run)
				},
			},
		},
	})
}

func subagentProcessBody(cx *core.Scope, st *State, run *subagentRun) core.Node {
	if run == nil {
		return core.Group(nil)
	}
	colors := ui.ColorsOf(cx)
	failed := isFailedSubagentRun(*run)
	headerChildren := []core.Node{
		shared.Badge(run.agentLabel(), shared.ToneAccent),
	}
	if failed {
		headerChildren = append(headerChildren, shared.Badge("失败", shared.ToneDanger))
	} else {
		headerChildren = append(headerChildren, shared.Badge("完成", shared.ToneSuccess))
	}
	if failed && run.ExitCode != nil {
		headerChildren = append(headerChildren, core.Text{
			Content:   "退出码 " + formatFloat(*run.ExitCode),
			Style:     ui.TypeCaption,
			StyleFunc: ui.Colored(colors.Muted),
		})
	}
	if run.Model != nil && *run.Model != "" {
		headerChildren = append(headerChildren, subagentChipNode(colors, "模型", *run.Model))
	}
	body := []core.Node{shared.Toolbar(headerChildren...)}
	if run.Task != nil && *run.Task != "" {
		body = append(body, core.View{
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignStart, Gap: 8},
			Children: []core.Node{
				core.Text{
					Content:   "任务",
					Style:     mediumCaption(),
					StyleFunc: ui.Colored(colors.Muted),
				},
				core.Text{
					Content:   *run.Task,
					Style:     grow(ui.TypeBody),
					StyleFunc: ui.Colored(colors.Text),
				},
			},
		})
	}
	if chips := run.usageChips(); len(chips) > 0 {
		chipNodes := make([]core.Node, 0, len(chips))
		for _, chip := range chips {
			chipNodes = append(chipNodes, subagentChipNode(colors, chip.Label, chip.Value))
		}
		body = append(body, shared.Toolbar(chipNodes...))
	}
	if run.ErrorMessage != nil && *run.ErrorMessage != "" {
		body = append(body, preformattedBlock(cx, *run.ErrorMessage, false))
	}
	if run.Stderr != nil && *run.Stderr != "" {
		body = append(body, preformattedBlock(cx, *run.Stderr, false))
	}
	nested := buildTimelineItems(run.NestedMessages)
	if len(nested) > 0 {
		body = append(body, subagentFlowStatic(cx, st, nested))
	} else {
		body = append(body, core.Text{
			Content:   "该运行没有留下过程消息。",
			Style:     ui.TypeBody,
			StyleFunc: ui.Colored(colors.Muted),
		})
	}
	return core.View{
		TestID:   "sessions-subagent-process-body",
		Children: []core.Node{shared.StackGap(12, body...)},
	}
}

func subagentChipNode(colors ui.Colors, label, value string) core.Node {
	return chipNode("", label, core.Text{
		Content:   value,
		Style:     ui.TypeCaption,
		StyleFunc: ui.Colored(colors.Text),
	})
}

func subagentGroupRowNode(cx *core.Scope, st *State, item func() timelineItem) core.Node {
	colors := ui.ColorsOf(cx)
	header := core.View{
		Role:       core.RoleButton,
		TestIDFunc: func() string { return "timeline-subagent-group-" + item().Key },
		OnPress: func(core.PressEvent) {
			if st == nil {
				return
			}
			current := core.Untracked(cx, item)
			st.openSubagentDialog(current.SessionID, current.Label)
		},
		StyleFunc: func() core.Style {
			base := interactiveRowStyle(cx, core.Symmetric(8, 10))
			base.Background = ui.TintsOf(cx).Accent()
			base.BorderWidth = 1
			base.BorderColor = colors.Accent()
			return base
		},
		Children: []core.Node{
			shared.Badge("子代理", shared.ToneAccent),
			core.Text{
				ContentFunc: func() string { return item().Label },
				Style:       grow(semiboldLabel()),
				StyleFunc:   ui.Colored(colors.Text),
			},
			ui.Icon(lucide.ChevronRight, 16, ui.Inherited),
		},
	}
	return core.View{
		TestIDFunc: func() string { return "timeline-subagent-group-wrap-" + item().Key },
		Children:   []core.Node{header},
	}
}

func subagentGroupDialogNode(st *State) core.Node {
	return shared.Dialog(shared.DialogProps{
		Open: func() bool { return st.subagentPanel.Get() != nil },
		OnOpenChange: func(open bool) {
			if !open {
				st.closeSubagentDialog()
			}
		},
		TitleFunc: func() string {
			panel := st.subagentPanel.Get()
			if panel == nil {
				return "子代理"
			}
			return "子代理 · " + panel.Label
		},
		TestID:      "sessions-subagent-group-dialog",
		Width:       shared.DialogWidthWide,
		BodyTestID:  "sessions-subagent-group-body-scroll",
		CloseTestID: "sessions-subagent-dialog-close",
		Body: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				if st.subagentPanel.Get() == nil {
					return core.Group(nil)
				}
				colors := ui.ColorsOf(cx)
				if st.subagentLoading.Get() {
					return core.Text{
						Content:   "正在加载子代理内容...",
						Style:     ui.TypeBody,
						StyleFunc: ui.Colored(colors.Muted),
					}
				}
				if errMsg := st.subagentError.Get(); errMsg != "" {
					return shared.FieldError(errMsg, "sessions-subagent-error")
				}
				flow := subagentFlowDynamic(cx, st, func() []timelineItem { return st.subagentItems.Get() })
				return core.View{
					TestID: "sessions-subagent-content",
					Children: []core.Node{shared.StackGap(10,
						core.Text{
							ContentFunc: func() string { return fmt.Sprintf("%d 条消息", len(st.subagentItems.Get())) },
							Style:       ui.TypeCaption,
							StyleFunc:   ui.Colored(colors.Muted),
						},
						flow,
						core.Show{
							When: func() bool { return len(st.subagentItems.Get()) == 0 },
							Then: func(cx *core.Scope) core.Node {
								return core.Text{
									Content:   "该子代理暂无内容。",
									Style:     ui.TypeBody,
									StyleFunc: ui.Colored(colors.Muted),
								}
							},
						},
					)},
				}
			}),
		},
	})
}

func subagentFlowStatic(cx *core.Scope, st *State, items []timelineItem) core.Node {
	rows := make([]core.Node, 0, len(items))
	for _, item := range items {
		current := item
		node := subagentFlowRowNode(cx, st, func() timelineItem { return current })
		if node != nil {
			rows = append(rows, node)
		}
	}
	return core.View{
		TestID:   "sessions-subagent-flow",
		Children: []core.Node{shared.Stack(rows...)},
	}
}

func subagentFlowDynamic(cx *core.Scope, st *State, items func() []timelineItem) core.Node {
	return core.View{
		TestID: "sessions-subagent-flow",
		Children: []core.Node{shared.Stack(core.Each(
			items,
			func(item timelineItem) string { return item.Key },
			func(cx *core.Scope, item func() timelineItem, index func() int) core.Node {
				return subagentFlowRowNode(cx, st, item)
			},
		))},
	}
}
