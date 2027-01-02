package workspace

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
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
