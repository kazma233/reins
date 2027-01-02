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
