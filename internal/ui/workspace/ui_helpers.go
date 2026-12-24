package workspace

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
)

// Shared styles for the repeated workspace page, card and dialog layouts.
// Keeping them here makes spacing and truncation consistent across Skills and MCP.
var (
	// columnFillStyle is one of the two independently scrolling list columns.
	columnFillStyle = ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0), Gap: 6})
	// twoColumnStyle lays the two list columns side by side, equal shares.
	twoColumnStyle = ui.FillRest.Merge(core.Style{Direction: core.Row, Gap: 16, AlignItems: core.AlignStretch})
	// halfFillStyle gives a form field one share of a two-column row.
	halfFillStyle = ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0)})
	// wideFieldStyle gives a form field two shares of a two-column row.
	wideFieldStyle = ui.FillRest.Merge(core.Style{FlexGrow: 2, FlexBasis: core.Pt(0)})
	// previewListStyle is one of the two discovery preview lists.
	previewListStyle = ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0), Gap: 4})
	// truncatingCaptionStyle lets a status caption fill a footer row without
	// squeezing the action buttons beside it.
	truncatingCaptionStyle = ui.TypeCaption.Merge(core.Style{FlexGrow: 1, MinWidth: core.Pt(0)})
)

// panelBody is the padded display area below a page's header.
func panelBody(testID string, children ...core.Node) core.Node {
	return core.View{
		TestID: testID,
		Style: ui.FillRest.Merge(core.Style{
			Gap:     12,
			Padding: core.Edges{Top: 12, Right: 20, Bottom: 16, Left: 20},
		}),
		Children: children,
	}
}

// loadingNote is the inline loading line used while a section loads.
func loadingNote(testID, text string) core.Node {
	return core.View{
		TestID:   testID,
		Style:    core.Style{Padding: core.Symmetric(6, 2)},
		Children: []core.Node{shared.Muted(text)},
	}
}

// itemList stacks independent small cards with spacing between them. The
// padding leaves room for card shadows inside the scroll viewport.
func itemList(children ...core.Node) core.Node {
	if len(children) == 0 {
		return core.Group(nil)
	}
	return core.View{
		Style:    core.Style{Gap: 10, Padding: core.All(4), MinWidth: core.Pt(0)},
		Children: children,
	}
}

// columnSection builds one display column: a plain section heading on the
// page background plus an independently scrolling list of item cards. It
// intentionally uses no outer Panel card around the column.
func columnSection(columnTestID, headerTestID, scrollTestID string, headerChildren []core.Node, cards []core.Node) core.Node {
	return core.View{
		TestID: columnTestID,
		Style:  columnFillStyle,
		Children: []core.Node{
			core.View{
				TestID:   headerTestID,
				Style:    core.Style{Padding: core.Edges{Top: 4, Right: 4, Bottom: 2, Left: 4}},
				Children: []core.Node{shared.Row(headerChildren...)},
			},
			core.Scroll{
				TestID:   scrollTestID,
				Style:    ui.FillRest,
				Children: []core.Node{itemList(cards...)},
			},
		},
	}
}

// itemCard wraps one list entry in its own compact card: a header row with
// an optional trailing action and a detail block below a divider. The whole
// card opens the editor with one hover/pressed highlight across header and
// detail; the header stays a focusable button for keyboard and assistive
// technology, and the action button remains an independent sibling so
// pressing it never opens the editor.
func itemCard(cx *core.Scope, cardTestID, editTestID, editLabel string, headerChildren, detailChildren []core.Node, action core.Node, running func() bool, onPress func()) core.Node {
	isRunning := func() bool { return running != nil && running() }
	press := func(core.PressEvent) {
		if !isRunning() && onPress != nil {
			onPress()
		}
	}
	header := core.View{
		TestID: editTestID, Role: core.RoleButton, Label: editLabel,
		Disabled: isRunning, OnPress: press,
		Style: core.Style{Gap: 4, Padding: core.Symmetric(6, 8), FlexGrow: 1, MinWidth: core.Pt(0), CornerRadius: ui.RadiusInset},
		StyleFunc: func() core.Style {
			return core.Style{FocusVisible: ui.FocusRing(cx, -2), Disabled: ui.Dimmed()}
		},
		Children: []core.Node{shared.StackGap(4, headerChildren...)},
	}
	headerRow := []core.Node{header}
	if action != nil {
		headerRow = append(headerRow, core.View{
			Style:    core.Style{Padding: core.Edges{Top: 6, Right: 2}, FlexShrink: core.NoShrink},
			Children: []core.Node{action},
		})
	}
	rows := []core.Node{startRow(4, headerRow...)}
	if len(detailChildren) > 0 {
		rows = append(rows,
			core.View{Style: core.Style{Padding: core.Symmetric(2, 8)}, Children: []core.Node{shared.Divider()}},
			core.View{
				NoFocus: true, Role: core.RoleNone, Disabled: isRunning,
				Style: core.Style{Gap: 4, Padding: core.Symmetric(6, 8), MinWidth: core.Pt(0)},
				StyleFunc: func() core.Style {
					return core.Style{Disabled: ui.Dimmed()}
				},
				Children: detailChildren,
			},
		)
	}
	return core.View{
		TestID: cardTestID, NoFocus: true, Role: core.RoleNone,
		Disabled: isRunning, OnPress: press,
		Style: core.Style{Direction: core.Column, MinWidth: core.Pt(0)},
		StyleFunc: func() core.Style {
			colors := ui.ColorsOf(cx)
			return shared.CardSurfaceStyle(cx).Merge(core.Style{
				Direction: core.Column, Padding: core.All(4), MinWidth: core.Pt(0),
				Hover:  &core.Style{Background: colors.Hover()},
				Active: &core.Style{Background: colors.Pressed()},
			})
		},
		Children: rows,
	}
}

// disclosureBodyIndent aligns expanded card content with the card header's
// title text: header button padding 4 + chevron 14 + gap 8, offset inside the
// card/band's own 16pt padding.
const disclosureBodyIndent core.Points = 26

// choiceChip renders a compact single-choice option used by option panels
// (format, transport, import kind): selected uses accent tint, accent border
// and text with a filled dot, while unselected stays on surface with a line
// border and hollow dot. Pressed gives it toggle semantics for assistive
// technology.
func choiceChip(testID, label string, selected, disabled func() bool, onSelect func()) core.Node {
	if disabled == nil {
		disabled = func() bool { return false }
	}
	return core.Func(func(cx *core.Scope) core.Node {
		return core.View{
			TestID:   testID,
			Role:     core.RoleButton,
			Label:    label,
			Pressed:  selected,
			Disabled: disabled,
			OnPress: func(core.PressEvent) {
				if disabled() {
					return
				}
				onSelect()
			},
			Style: core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6,
				Height: core.Pt(28), Padding: core.Symmetric(0, 10),
				CornerRadius: ui.RadiusControl, BorderCurve: core.BorderCurveContinuous,
				BorderWidth: 1, Cursor: core.CursorPointer, MinWidth: core.Pt(0),
			},
			StyleFunc: func() core.Style {
				c := ui.ColorsOf(cx)
				if selected() {
					tint := ui.TintsOf(cx).Accent()
					return core.Style{
						Background: tint, BorderColor: c.Accent(),
						Hover:        &core.Style{Background: tint, BorderColor: c.Accent()},
						Active:       &core.Style{Background: tint, BorderColor: c.Accent()},
						FocusVisible: ui.FocusRing(cx, 2),
						Disabled:     ui.Dimmed(),
					}
				}
				return core.Style{
					Background:   c.Surface(),
					BorderColor:  c.Line(),
					Hover:        &core.Style{Background: c.Hover(), BorderColor: c.Border()},
					Active:       &core.Style{Background: c.Pressed()},
					FocusVisible: ui.FocusRing(cx, 2),
					Disabled:     ui.Dimmed(),
				}
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Width: core.Pt(6), Height: core.Pt(6), CornerRadius: ui.RadiusFull, BorderWidth: 1},
					StyleFunc: func() core.Style {
						c := ui.ColorsOf(cx)
						if selected() {
							return core.Style{Background: c.Accent(), BorderColor: c.Accent()}
						}
						return core.Style{Background: core.Transparent, BorderColor: c.Border()}
					},
				},
				core.Text{
					Content: label, MaxLines: 1, Style: ui.TypeLabel,
					StyleFunc: func() core.Style {
						if selected() {
							return core.Style{Color: ui.ColorsOf(cx).Accent()}
						}
						return core.Style{Color: ui.ColorsOf(cx).Text()}
					},
				},
			},
		}
	})
}

// choiceGroup lays choice chips in a wrapping row and names the set for
// assistive technology.
func choiceGroup(label string, children ...core.Node) core.Node {
	return core.View{
		Role:     core.RoleGroup,
		Label:    label,
		Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8, MinWidth: core.Pt(0)},
		Children: children,
	}
}

// pathCountText renders a skill path's installed/external count as a compact
// colored number, matching the legacy count-only presentation; the meaning
// stays in the surrounding Tooltip.
func pathCountText(count int, color func() core.Color) core.Text {
	text := ui.Text(itoa(count), 14, ui.Semibold, color)
	text.Style.FontFamily = ui.Mono
	return ui.Tabular(text)
}

// boundedBadge keeps a long pattern/tag from overflowing its row by
// truncating the capsule text and offering the full value in a Tooltip.
func boundedBadge(text string) core.Node {
	runes := []rune(text)
	shown := text
	if len(runes) > 32 {
		shown = string(runes[:31]) + "…"
	}
	badge := shared.Badge(shown, shared.ToneNeutral)
	if shown == text {
		return badge
	}
	return shared.Tooltip{Text: text, Trigger: badge}
}

// truncatedCodeLine renders a machine value (path, URL, identifier) as one
// ellipsized monospace line with a Tooltip carrying the full value.
func truncatedCodeLine(text string, color func() core.Color) core.Node {
	return shared.Tooltip{
		Text:  text,
		Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
		Trigger: core.Text{
			Content: text, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
			Style:     ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
			StyleFunc: ui.Colored(color),
		},
	}
}

// paddedStack is a dense vertical block inset inside a card or row.
func paddedStack(gap, vertical, horizontal core.Points, children ...core.Node) core.Node {
	return core.View{Style: core.Style{Gap: gap, Padding: core.Symmetric(vertical, horizontal)}, Children: children}
}

// centeredArea is the centered placeholder or error block inside a dialog body.
func centeredArea(testID string, children ...core.Node) core.Node {
	return core.View{
		TestID:   testID,
		Style:    core.Style{Gap: 8, AlignItems: core.AlignCenter, Padding: core.All(20)},
		Children: children,
	}
}

// startRow aligns fields or card content to the top of a horizontal row.
func startRow(gap core.Points, children ...core.Node) core.Node {
	return core.View{
		Style:    core.Style{Direction: core.Row, AlignItems: core.AlignStart, Gap: gap},
		Children: children,
	}
}

// halfField constrains a field to one half of a two-column form row.
func halfField(child core.Node) core.Node {
	return core.View{Style: halfFillStyle, Children: []core.Node{child}}
}

// wideField gives the primary field in a two-column form row the wider share.
func wideField(child core.Node) core.Node {
	return core.View{Style: wideFieldStyle, Children: []core.Node{child}}
}

// fillStackStyle is the growing, shrinking text block style shared by rows
// whose long path or description text must not squeeze adjacent buttons.
func fillStackStyle(gap core.Points) core.Style {
	return core.Style{Gap: gap, FlexGrow: 1, MinWidth: core.Pt(0)}
}

// fillStack wraps content in fillStackStyle.
func fillStack(gap core.Points, children ...core.Node) core.Node {
	return core.View{Style: fillStackStyle(gap), Children: children}
}

// withTestID gives a non-interactive wrapper a TestID without adding layout
// styles, for shared helpers that do not accept one.
func withTestID(testID string, child core.Node) core.Node {
	return core.View{TestID: testID, Children: []core.Node{child}}
}

// pressableStateStyle adds NSGo hover/pressed/focus/disabled state styles to a
// custom pressable surface. NSGo reports hover only for hover-capable pointers,
// so touch devices never latch a hover state.
func pressableStateStyle(cx *core.Scope) func() core.Style {
	colors := ui.ColorsOf(cx)
	return func() core.Style {
		return core.Style{
			CornerRadius: ui.RadiusInset,
			Hover:        &core.Style{Background: colors.Hover()},
			Active:       &core.Style{Background: colors.Pressed()},
			FocusVisible: ui.FocusRing(cx, -2),
			Disabled:     ui.Dimmed(),
		}
	}
}

// confirmFooter builds the standard cancel/confirm pair for confirmation
// dialogs that need dynamic labels or extra body content on top of
// shared.Dialog. It preserves the shared dialog-cancel / dialog-confirm IDs
// and blocks both actions while busy.
func confirmFooter(busy func() bool, danger bool, confirmLabel func() string, onCancel, onConfirm func()) []core.Node {
	isBusy := func() bool { return busy != nil && busy() }
	variant := ui.ButtonPrimary
	if danger {
		variant = ui.ButtonDanger
	}
	return []core.Node{
		ui.Button{
			Text: "取消", Variant: ui.ButtonSecondary,
			TestID:   "dialog-cancel",
			Disabled: isBusy,
			OnPress: func() {
				if !isBusy() && onCancel != nil {
					onCancel()
				}
			},
		},
		ui.Button{
			TextFunc: confirmLabel, Variant: variant,
			TestID:   "dialog-confirm",
			Disabled: isBusy,
			Busy:     isBusy,
			OnPress: func() {
				if !isBusy() && onConfirm != nil {
					onConfirm()
				}
			},
		},
	}
}
