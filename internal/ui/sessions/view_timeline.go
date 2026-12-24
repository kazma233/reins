package sessions

import (
	"regexp"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/session"
	"reins/internal/ui/shared"
)

var eventDangerKindPattern = regexp.MustCompile(`(?i)error|abort`)

// interactiveRowStyle 是时间线可点击行的统一样式：行以卡片内嵌 Inset 底色形成块面，
// hover/focus 由 NSGo 状态样式处理；错误/容器/展开态再叠加描边，不套独立卡片。
func interactiveRowStyle(cx *core.Scope, padding core.Edges) core.Style {
	colors := ui.ColorsOf(cx)
	return core.Style{
		Direction:    core.Row,
		AlignItems:   core.AlignCenter,
		Gap:          8,
		Padding:      padding,
		CornerRadius: ui.RadiusInset,
		Color:        colors.Muted(),
		Background:   colors.Inset(),
		Hover:        ui.Hovered(cx),
		FocusVisible: ui.FocusRing(cx, -2),
	}
}

func collapsedPreview(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			line = strings.TrimSpace(line)
			runes := []rune(line)
			if len(runes) > 60 {
				return string(runes[:60])
			}
			return line
		}
	}
	return ""
}

func messageTimelineNode(cx *core.Scope, st *State) core.Node {
	colors := ui.ColorsOf(cx)
	errorNode := shared.FieldErrorFunc(func() string { return st.messageError.Get() }, "sessions-messages-error")

	skeleton := core.Show{
		When: func() bool { return st.messagesLoading.Get() && len(st.displayMessages.Get()) == 0 },
		Then: func(cx *core.Scope) core.Node { return messageSkeleton() },
	}
	empty := core.Show{
		When: func() bool {
			return !st.messagesLoading.Get() && len(st.displayMessages.Get()) == 0
		},
		Then: func(cx *core.Scope) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				return shared.EmptyState(
					emptyMessageText(strings.TrimSpace(st.deferredTimelineFilter.Get())),
					"sessions-messages-empty",
				)
			})
		},
	}
	flow := core.Show{
		When: func() bool { return len(st.displayMessages.Get()) > 0 },
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "sessions-message-flow",
				Children: []core.Node{shared.StackGap(10, core.Each(
					func() []timelineItem { return st.displayMessages.Get() },
					func(item timelineItem) string { return item.Key },
					func(cx *core.Scope, item func() timelineItem, index func() int) core.Node {
						return timelineRowNode(cx, st, item)
					},
				))},
			}
		},
	}
	countFooter := core.View{
		TestID: "sessions-messages-count",
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string {
					rawFilter := strings.TrimSpace(st.deferredTimelineFilter.Get())
					return formatVisibleMessageLabel(
						len(st.visibleMessageItems.Get()),
						len(st.timelineItems.Get()),
						rawFilter,
					)
				},
				Style:     ui.TypeCaption,
				StyleFunc: ui.Colored(colors.Muted),
			},
		},
	}

	return core.View{
		TestID:   "sessions-message-timeline",
		Children: []core.Node{shared.StackGap(10, errorNode, skeleton, empty, flow, countFooter)},
	}
}

func messageSkeleton() core.Node {
	cards := make([]core.Node, 0, 3)
	for i := range 3 {
		cards = append(cards, shared.Card([]core.Node{
			ui.SkeletonBlock{Width: core.Pct(36), Height: core.Pt(12), Index: i * 3},
			ui.SkeletonBlock{Width: core.Pct(88), Height: core.Pt(10), Index: i*3 + 1},
			ui.SkeletonBlock{Width: core.Pct(60), Height: core.Pt(10), Index: i*3 + 2},
		}, ""))
	}
	return core.View{TestID: "sessions-messages-skeleton", Children: []core.Node{shared.StackGap(10, cards...)}}
}

func eventTimelineNode(cx *core.Scope, st *State) core.Node {
	colors := ui.ColorsOf(cx)
	errorNode := shared.FieldErrorFunc(func() string { return st.eventError.Get() }, "sessions-events-error")
	skeleton := func(cx *core.Scope) core.Node {
		cards := make([]core.Node, 0, 3)
		for i := range 3 {
			cards = append(cards, shared.Card([]core.Node{
				ui.SkeletonBlock{Width: core.Pct(26), Height: core.Pt(12), Index: i * 2},
				ui.SkeletonBlock{Width: core.Pct(78), Height: core.Pt(10), Index: i*2 + 1},
			}, ""))
		}
		return core.View{TestID: "sessions-events-skeleton", Children: []core.Node{shared.StackGap(10, cards...)}}
	}
	emptyNode := core.Show{
		When: func() bool { return len(st.filteredEvents.Get()) == 0 },
		Then: func(cx *core.Scope) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				return shared.EmptyState(
					emptyEventText(strings.TrimSpace(st.deferredTimelineFilter.Get())),
					"sessions-events-empty",
				)
			})
		},
		Else: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "sessions-event-flow",
				Children: []core.Node{shared.StackGap(10, core.Each(
					func() []preparedEvent { return st.filteredEvents.Get() },
					func(event preparedEvent) string { return event.key },
					func(cx *core.Scope, event func() preparedEvent, index func() int) core.Node {
						return eventCardNode(cx, st, event)
					},
				))},
			}
		},
	}
	body := core.Show{
		When: func() bool {
			return st.eventsLoading.Get() && len(st.preparedEvents.Get()) == 0
		},
		Then: func(cx *core.Scope) core.Node { return skeleton(cx) },
		Else: func(cx *core.Scope) core.Node { return emptyNode },
	}
	countFooter := core.Show{
		When: func() bool { return len(st.filteredEvents.Get()) > 0 },
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "sessions-events-count",
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string {
							rawFilter := strings.TrimSpace(st.deferredTimelineFilter.Get())
							return formatVisibleEventLabel(len(st.filteredEvents.Get()), rawFilter)
						},
						Style:     ui.TypeCaption,
						StyleFunc: ui.Colored(colors.Muted),
					},
				},
			}
		},
	}
	return core.View{
		TestID:   "sessions-event-timeline",
		Children: []core.Node{shared.StackGap(10, errorNode, body, countFooter)},
	}
}

func eventCardNode(cx *core.Scope, st *State, event func() preparedEvent) core.Node {
	colors := ui.ColorsOf(cx)
	rootSessionID := func() string {
		ov := st.overview.Get()
		if ov == nil {
			return ""
		}
		return ov.Summary.SourceSessionID
	}
	agentOptions := func() []session.SessionAgent {
		ov := st.overview.Get()
		if ov == nil {
			return nil
		}
		return nonRootAgents(ov.Agents)
	}
	header := shared.Toolbar(
		shared.BadgeFunc(
			func() string { return event().event.Kind },
			func() shared.Tone {
				if eventDangerKindPattern.MatchString(event().event.Kind) {
					return shared.ToneDanger
				}
				return shared.ToneNeutral
			},
			"event-kind",
		),
		core.Text{
			ContentFunc: func() string { return shared.FormatTimestamp(event().event.Timestamp) },
			Style:       ui.TypeCaption,
			StyleFunc:   ui.Colored(colors.Muted),
		},
		core.Show{
			When: func() bool { return event().isLifecycle },
			Then: func(cx *core.Scope) core.Node {
				return shared.BadgeTestID("子代理", shared.ToneAccent, "event-agent-lifecycle")
			},
		},
		core.Show{
			When: func() bool {
				return shouldShowEventAgentChip(event().agentSessionID, rootSessionID())
			},
			Then: func(cx *core.Scope) core.Node {
				return chipNode("event-agent-chip", "Agent", core.Text{
					ContentFunc: func() string {
						id := event().agentSessionID
						if id == nil {
							return ""
						}
						return agentLabel(*id, agentOptions())
					},
					Style:     ui.TypeCaption,
					StyleFunc: ui.Colored(colors.Text),
				})
			},
		},
	)
	summary := core.Text{
		ContentFunc: func() string { return event().event.Summary },
		Style:       ui.TypeBody,
		StyleFunc:   ui.Colored(colors.Text),
	}
	payload := core.Show{
		When: func() bool { return event().payloadText != "" },
		Then: func(cx *core.Scope) core.Node {
			text := core.Text{
				ContentFunc: func() string { return event().payloadText },
				Style:       ui.TypeCode,
				StyleFunc:   ui.Colored(colors.Code),
			}
			return codeBlock(cx, 220, core.All(8), true, text)
		},
	}
	return core.View{
		TestIDFunc: func() string { return "event-card-" + event().key },
		Children:   []core.Node{shared.StackGap(10, header, summary, payload)},
	}
}

func timelineRowNode(cx *core.Scope, st *State, item func() timelineItem) core.Node {
	it := core.Untracked(cx, item)
	switch it.Kind {
	case kindText:
		return textRowNode(cx, st, item, false)
	case kindTool:
		return toolRowNode(cx, st, item, false)
	case kindCollapsedBlock:
		return collapsedRowNode(cx, st, item, false)
	case kindMessageError:
		return messageErrorRowNode(cx, st, item, false)
	case kindImage:
		return imageRowNode(cx, st, item, false)
	case kindSubagent:
		return subagentEntryRowNode(cx, st, item)
	case kindSubagentGroup:
		return subagentGroupRowNode(cx, st, item)
	case kindProcessGroup:
		return processGroupRowNode(cx, st, item)
	default:
		return core.Group(nil)
	}
}

func subagentFlowRowNode(cx *core.Scope, st *State, item func() timelineItem) core.Node {
	it := core.Untracked(cx, item)
	switch it.Kind {
	case kindText:
		return textRowNode(cx, st, item, true)
	case kindTool:
		return toolRowNode(cx, st, item, true)
	case kindCollapsedBlock:
		return collapsedRowNode(cx, st, item, true)
	case kindMessageError:
		return messageErrorRowNode(cx, st, item, true)
	case kindImage:
		return imageRowNode(cx, st, item, true)
	default:
		return core.Group(nil)
	}
}

func textRowNode(cx *core.Scope, st *State, item func() timelineItem, embedded bool) core.Node {
	colors := ui.ColorsOf(cx)
	blocks := core.Dynamic(func(cx *core.Scope) core.Node {
		it := item()
		children := make([]core.Node, 0, len(it.Blocks))
		for _, block := range it.Blocks {
			text, _ := blockTextValue(block)
			children = append(children, messageBlockContent(cx, block.Kind, text, !embedded))
		}
		return shared.StackGap(6, children...)
	})
	bubble := core.View{
		StyleFunc: func() core.Style {
			role := item().Role
			style := core.Style{
				Padding:      core.Symmetric(8, 12),
				MaxWidth:     core.Pct(88),
				CornerRadius: ui.RadiusInset,
				Background:   colors.Inset(),
			}
			switch role {
			case "user":
				style.Background = ui.TintsOf(cx).Accent()
			case "assistant":
				style.Padding = core.Symmetric(0, 0)
				style.MaxWidth = core.Pct(100)
				style.Background = core.Transparent
			}
			return style
		},
		Children: []core.Node{blocks},
	}
	return core.View{
		TestIDFunc: func() string { return "timeline-text-" + item().Key },
		StyleFunc: func() core.Style {
			justify := core.JustifyStart
			if item().Role == "user" {
				justify = core.JustifyEnd
			}
			return core.Style{Direction: core.Row, JustifyContent: justify}
		},
		Children: []core.Node{bubble},
	}
}

func statusTone(status string) shared.Tone {
	switch status {
	case "error":
		return shared.ToneDanger
	case "no-result":
		return shared.ToneWarn
	default:
		return shared.ToneSuccess
	}
}

func expandableHeader(cx *core.Scope, kind string, item func() timelineItem, expanded *core.Signal[bool], children []core.Node) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Role:       core.RoleButton,
		TestIDFunc: func() string { return "timeline-" + kind + "-" + item().Key },
		Expanded:   expanded.Get,
		OnPress:    func(core.PressEvent) { expanded.Set(!expanded.GetUntracked()) },
		StyleFunc: func() core.Style {
			base := interactiveRowStyle(cx, core.Symmetric(6, 10))
			if kind == "process" {
				base.BorderWidth = 1
				base.BorderColor = colors.Line()
			}
			if kind == "error" {
				base.Background = ui.TintsOf(cx).Danger()
				base.BorderWidth = 1
				base.BorderColor = colors.Danger()
			}
			if expanded.Get() {
				base.BorderWidth = 1
				base.BorderColor = colors.Accent()
			}
			return base
		},
		Children: children,
	}
}

func chevronNode(expanded *core.Signal[bool]) core.Node {
	return ui.IconOf(func() *core.SVG {
		if expanded.Get() {
			return lucide.ChevronDown()
		}
		return lucide.ChevronRight()
	}, 16, ui.Inherited)
}

func toolRowNode(cx *core.Scope, st *State, item func() timelineItem, embedded bool) core.Node {
	colors := ui.ColorsOf(cx)
	expanded := core.NewSignal(cx, false)
	tag := shared.BadgeFunc(
		func() string { return item().Label },
		func() shared.Tone { return statusTone(item().Status) },
		"",
	)
	summary := core.Text{
		ContentFunc:   func() string { return item().Summary },
		MaxLines:      1,
		EllipsizeMode: core.EllipsizeTail,
		Style:         truncate(ui.TypeCode),
		StyleFunc:     ui.Colored(colors.Muted),
	}
	header := expandableHeader(cx, "tool", item, expanded, []core.Node{tag, summary, chevronNode(expanded)})
	detail := core.Show{
		When: func() bool { return expanded.Get() && item().DetailText != "" },
		Then: func(cx *core.Scope) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				text := item().DetailText
				if text == "" {
					return core.Group(nil)
				}
				return preformattedBlock(cx, text, !embedded)
			})
		},
	}
	return core.View{
		TestIDFunc: func() string { return "timeline-tool-wrap-" + item().Key },
		Children:   []core.Node{shared.StackGap(6, header, detail)},
	}
}

func collapsedRowNode(cx *core.Scope, st *State, item func() timelineItem, embedded bool) core.Node {
	colors := ui.ColorsOf(cx)
	expanded := core.NewSignal(cx, false)
	tag := shared.BadgeFunc(
		func() string { return item().Label },
		func() shared.Tone { return shared.ToneNeutral },
		"",
	)
	preview := core.Text{
		ContentFunc:   func() string { return collapsedPreview(item().Text) },
		MaxLines:      1,
		EllipsizeMode: core.EllipsizeTail,
		Style:         truncate(ui.TypeCaption),
		StyleFunc:     ui.Colored(colors.Muted),
	}
	header := expandableHeader(cx, "collapsed", item, expanded, []core.Node{tag, preview, chevronNode(expanded)})
	body := core.Show{
		When: expanded.Get,
		Then: func(cx *core.Scope) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				it := item()
				if it.Markdown {
					return core.View{
						Style:    core.Style{Padding: core.Edges{Left: 10, Right: 10}, MinWidth: core.Pt(0)},
						Children: []core.Node{messageBlockContent(cx, "text", it.Text, !embedded)},
					}
				}
				text := it.Text
				if it.BodyText != nil {
					text = *it.BodyText
				}
				return preformattedBlock(cx, text, !embedded)
			})
		},
	}
	return core.View{
		TestIDFunc: func() string { return "timeline-collapsed-wrap-" + item().Key },
		Children:   []core.Node{shared.StackGap(6, header, body)},
	}
}

func messageErrorRowNode(cx *core.Scope, st *State, item func() timelineItem, embedded bool) core.Node {
	colors := ui.ColorsOf(cx)
	expanded := core.NewSignal(cx, false)
	tag := shared.BadgeFunc(
		func() string { return "错误" },
		func() shared.Tone { return shared.ToneDanger },
		"",
	)
	text := core.Text{
		ContentFunc: func() string { return item().Text },
		Style:       grow(ui.TypeBody),
		StyleFunc:   ui.Colored(colors.Danger),
	}
	header := expandableHeader(cx, "error", item, expanded, []core.Node{tag, text, chevronNode(expanded)})
	detail := core.Show{
		When: expanded.Get,
		Then: func(cx *core.Scope) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				it := item()
				if it.DetailText == "" {
					return core.Group(nil)
				}
				return preformattedBlock(cx, it.DetailText, !embedded)
			})
		},
	}
	return core.View{
		TestIDFunc: func() string { return "timeline-error-wrap-" + item().Key },
		Children:   []core.Node{shared.StackGap(6, header, detail)},
	}
}

func imageRowNode(cx *core.Scope, st *State, item func() timelineItem, embedded bool) core.Node {
	colors := ui.ColorsOf(cx)
	expanded := core.NewSignal(cx, false)
	return core.Dynamic(func(cx *core.Scope) core.Node {
		it := item()
		if strings.HasPrefix(it.Reference, "data:image/") {
			img := core.Image{
				TestIDFunc: func() string { return "sessions-inline-image-" + item().Key },
				SourceFunc: func() core.ImageSource { return core.Src(item().Reference) },
				Label:      "会话中的图片",
				ResizeMode: core.Contain,
				Style: core.Style{
					Width: core.Pct(100), MaxWidth: core.Pt(320),
					Height: core.Pt(200), MaxHeight: core.Pt(320),
					CornerRadius: ui.RadiusInset,
				},
				StyleFunc: func() core.Style {
					s := inlineImageStyle(cx)
					s.Background = colors.Inset()
					return s
				},
			}
			return core.View{
				TestIDFunc: func() string { return "timeline-image-" + item().Key },
				Children: []core.Node{shared.StackGap(4,
					img,
					core.Text{Content: "图片", Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
				)},
			}
		}
		ref := core.Text{
			ContentFunc:   func() string { return item().Reference },
			MaxLines:      1,
			EllipsizeMode: core.EllipsizeTail,
			Style:         truncate(ui.TypeCode),
			StyleFunc:     ui.Colored(colors.Muted),
		}
		header := core.View{
			Role:       core.RoleButton,
			Expanded:   expanded.Get,
			OnPress:    func(core.PressEvent) { expanded.Set(!expanded.GetUntracked()) },
			TestIDFunc: func() string { return "timeline-image-" + item().Key },
			Tooltip:    core.Text{ContentFunc: func() string { return item().Reference }, Style: ui.TypeCaption},
			StyleFunc: func() core.Style {
				return interactiveRowStyle(cx, core.Symmetric(6, 10))
			},
			Children: []core.Node{
				shared.BadgeFunc(func() string { return "图片" }, func() shared.Tone { return shared.ToneNeutral }, ""),
				ref,
				chevronNode(expanded),
			},
		}
		detail := core.Show{
			When: expanded.Get,
			Then: func(cx *core.Scope) core.Node {
				return core.Dynamic(func(cx *core.Scope) core.Node {
					text := formatPayloadText(item().Payload)
					if text == "" {
						return core.Group(nil)
					}
					return preformattedBlock(cx, text, !embedded)
				})
			},
		}
		return core.View{
			TestIDFunc: func() string { return "timeline-image-wrap-" + item().Key },
			Children:   []core.Node{shared.StackGap(6, header, detail)},
		}
	})
}

func processGroupRowNode(cx *core.Scope, st *State, item func() timelineItem) core.Node {
	colors := ui.ColorsOf(cx)
	expanded := core.NewSignal(cx, false)
	tag := shared.BadgeFunc(func() string { return "过程" }, func() shared.Tone { return shared.ToneAccent }, "")
	summary := core.Text{
		ContentFunc: func() string {
			return processGroupSummary(item().Items)
		},
		MaxLines:      1,
		EllipsizeMode: core.EllipsizeTail,
		Style:         truncate(ui.TypeCaption),
		StyleFunc:     ui.Colored(colors.Muted),
	}
	header := expandableHeader(cx, "process", item, expanded, []core.Node{tag, summary, chevronNode(expanded)})
	children := core.Show{
		When: expanded.Get,
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestIDFunc: func() string { return "timeline-process-body-" + item().Key },
				Style: core.Style{
					Margin:     core.Edges{Left: 10},
					Padding:    core.Edges{Left: 10},
					Borders:    core.Edges{Left: 2},
					MinWidth:   core.Pt(0),
					FlexShrink: core.Shrink(1),
				},
				StyleFunc: func() core.Style {
					return core.Style{BorderColors: core.EdgeColors{Left: ui.ColorsOf(cx).Line()}}
				},
				Children: []core.Node{shared.StackGap(6, core.Each(
					func() []timelineItem { return item().Items },
					func(child timelineItem) string { return child.Key },
					func(cx *core.Scope, child func() timelineItem, index func() int) core.Node {
						return timelineRowNode(cx, st, child)
					},
				))},
			}
		},
	}
	return core.View{
		TestIDFunc: func() string { return "timeline-process-wrap-" + item().Key },
		Children:   []core.Node{shared.StackGap(6, header, children)},
	}
}
