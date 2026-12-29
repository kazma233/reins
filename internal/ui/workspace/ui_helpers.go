package workspace

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
)

// Shared styles for the repeated workspace page and dialog layouts. Keeping
// them here makes spacing and truncation consistent across Skills and MCP.
var (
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

// tableRowStyle is the shared grid template used by a table header and its
// rows; reusing one column template keeps cells aligned across different rows.
func tableRowStyle(columns string) core.Style {
	return core.Style{
		Display:             core.DisplayGrid,
		GridTemplateColumns: core.GridTracks(columns),
		AlignItems:          core.AlignCenter,
		ColumnGap:           12,
		MinWidth:            core.Pt(0),
	}
}

func tableHeaderCell(text string, style core.Style) core.Node {
	return core.Text{
		Content: text, Style: ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium}).Merge(style).Merge(core.Style{Color: core.ColorTextMuted}),
	}
}

// tableHeaderRow builds the caption row above a table: same grid tracks as
// the data rows plus a hairline bottom border.
func tableHeaderRow(cx *core.Scope, testID, columns string, labels []string, rightLast bool) core.Node {
	colors := ui.ColorsOf(cx)
	cells := make([]core.Node, 0, len(labels))
	for i, label := range labels {
		style := core.Style{}
		if rightLast && i == len(labels)-1 {
			style = core.Style{TextAlign: core.TextAlignRight}
		}
		cells = append(cells, tableHeaderCell(label, style))
	}
	return core.View{
		TestID: testID,
		Style:  tableRowStyle(columns).Merge(core.Style{Padding: core.Symmetric(6, 8), Borders: core.Edges{Bottom: 1}}),
		StyleFunc: func() core.Style {
			return core.Style{BorderColors: core.EdgeColors{Bottom: colors.Line()}}
		},
		Children: cells,
	}
}

// tableRowStyleTokens applies the shared row finish: padding, bottom hairline
// and hover/pressed fills for the whole row.
func tableRowStyleTokens(cx *core.Scope) func() core.Style {
	colors := ui.ColorsOf(cx)
	return func() core.Style {
		return core.Style{
			Hover:        &core.Style{Background: colors.Hover()},
			Active:       &core.Style{Background: colors.Pressed()},
			BorderColors: core.EdgeColors{Bottom: colors.Line()},
		}
	}
}

// emptyCell renders a muted placeholder in a table cell.
func emptyCell(testID string) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		return core.View{
			TestID: testID,
			Style:  core.Style{MinWidth: core.Pt(0)},
			Children: []core.Node{core.Text{
				Content: "—", Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted}),
			}},
		}
	})
}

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
						FocusVisible: ui.FocusRing(2),
						Disabled:     ui.Dimmed(),
					}
				}
				return core.Style{
					Background:   c.Surface(),
					BorderColor:  c.Line(),
					Hover:        &core.Style{Background: c.Hover(), BorderColor: c.Border()},
					Active:       &core.Style{Background: c.Pressed()},
					FocusVisible: ui.FocusRing(2),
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
	return core.Text{
		Content:   itoa(count),
		Style:     core.Style{FontSize: 14, FontWeight: ui.Semibold, FontFamily: ui.Mono, FontVariant: core.FontTabularNums},
		StyleFunc: func() core.Style { return core.Style{Color: color()} },
	}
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
			Style: ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
			StyleFunc: func() core.Style {
				return core.Style{Color: color()}
			},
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
			FocusVisible: ui.FocusRing(-2),
			Disabled:     ui.Dimmed(),
		}
	}
}

// confirmFooter builds the standard cancel/confirm pair for confirmation
// dialogs that need dynamic labels or extra body content on top of
// shared.Dialog. It preserves the shared dialog-cancel / dialog-confirm IDs
// and blocks both actions while busy; the busy width is reserved so the
// button keeps its width when its label changes.
func confirmFooter(busy func() bool, danger bool, restingLabel func() string, busyLabel string, onCancel, onConfirm func()) []core.Node {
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
			TextFunc: restingLabel, BusyLabel: busyLabel, Variant: variant,
			TestID:   "dialog-confirm",
			Disabled: isBusy,
			Busy:     isBusy,
			Style:    core.Style{MinWidth: shared.BusyButtonMinWidth(ui.SizeDefault, busyLabel)},
			OnPress: func() {
				if !isBusy() && onConfirm != nil {
					onConfirm()
				}
			},
		},
	}
}
