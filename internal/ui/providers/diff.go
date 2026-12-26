package providers

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

type diffPreview struct {
	Previews []domain.ProviderApplyPreview
	TestID   string
}

// previewWarnings：应用/同步能力警告列表，由弹窗放在「变更预览」区块上方；
// 多工具同步时用工具名作前缀区分归属。
type previewWarnings struct {
	Previews []domain.ProviderApplyPreview
	TestID   string
}

func (p previewWarnings) Render(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	items := make([]core.Node, 0)
	prefixApp := len(p.Previews) > 1
	for _, preview := range p.Previews {
		for _, warning := range preview.Warnings {
			content := warning
			if prefixApp {
				content = appLabel(preview.App) + "：" + warning
			}
			items = append(items, core.Text{Content: content, Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Warn)})
		}
	}
	if len(items) == 0 {
		return core.Group(nil)
	}
	return core.View{
		TestID:   p.TestID,
		Children: []core.Node{shared.StackGap(2, items...)},
	}
}

func diffCellText(cell diffCell) string {
	if !cell.Present {
		return ""
	}
	switch cell.Kind {
	case domain.DiffRemove:
		return "- " + cell.Text
	case domain.DiffAdd:
		return "+ " + cell.Text
	default:
		return cell.Text
	}
}

func (p diffPreview) Render(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	testID := p.TestID
	if testID == "" {
		testID = "provider-diff-preview"
	}
	sections := make([]core.Node, 0, len(p.Previews))
	for previewIndex, preview := range p.Previews {
		previewCopy := preview
		fileNodes := make([]core.Node, 0, len(previewCopy.Files))
		for fileIndex, file := range previewCopy.Files {
			fileCopy := file
			open := core.NewSignal(cx, true)
			rows := sideBySideRows(fileCopy.Diff)
			leftCells := make([]core.Node, 0, len(rows))
			rightCells := make([]core.Node, 0, len(rows))
			for rowIndex, row := range rows {
				leftCells = append(leftCells, diffCellNode(cx, row.Left, "diff-cell-left-"+itoa(previewIndex)+"-"+itoa(fileIndex)+"-"+itoa(rowIndex)))
				rightCells = append(rightCells, diffCellNode(cx, row.Right, "diff-cell-right-"+itoa(previewIndex)+"-"+itoa(fileIndex)+"-"+itoa(rowIndex)))
			}
			pathText := fileCopy.Path
			header := ui.ListRow{
				Leading: ui.IconOf(func() *core.SVG {
					if open.Get() {
						return lucide.ChevronDown()
					}
					return lucide.ChevronRight()
				}, 13, colors.Muted),
				TitleFunc: func() string { return pathText },
				LabelFunc: func() string { return pathText },
				OnPress:   func() { open.Set(!open.GetUntracked()) },
				Style:     core.Style{Position: core.Sticky, Top: core.Pt(0)},
				StyleFunc: ui.Filled(colors.Surface),
				TestID:    "diff-file-toggle-" + itoa(previewIndex) + "-" + itoa(fileIndex),
			}
			table := core.View{
				Style: core.Style{Padding: core.Edges{Left: listRowTitleIndent, Right: 8, Top: 2, Bottom: 4}, MinWidth: core.Pt(0)},
				Children: []core.Node{core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignStretch, Gap: 8},
					Children: []core.Node{
						diffColumn(cx, "当前", leftCells),
						diffColumn(cx, "应用后", rightCells),
					},
				}},
			}
			fileNode := core.View{
				TestID:   "diff-file-" + itoa(previewIndex) + "-" + itoa(fileIndex),
				Children: []core.Node{header, core.Show{When: open.Get, Then: func(*core.Scope) core.Node { return table }}},
			}
			fileNodes = append(fileNodes, fileNode)
		}
		sections = append(sections, core.View{
			TestID: "diff-preview-app-" + string(previewCopy.App),
			Children: []core.Node{shared.StackGap(6,
				shared.SectionTitle(appLabel(previewCopy.App)),
				shared.StackGap(6, fileNodes...),
			)},
		})
	}
	return core.View{TestID: testID, Children: []core.Node{shared.StackGap(12, sections...)}}
}

func diffColumn(cx *core.Scope, title string, cells []core.Node) core.Node {
	colors := ui.ColorsOf(cx)
	header := core.View{
		Style:     core.Style{Padding: core.Symmetric(6, 8)},
		StyleFunc: ui.Filled(colors.Inset),
		Children:  []core.Node{core.Text{Content: title, Style: ui.TypeLabel, StyleFunc: ui.Colored(colors.Muted)}},
	}
	content := core.Scroll{
		Horizontal: true,
		Children:   []core.Node{shared.StackGap(0, cells...)},
	}
	return core.View{
		Style:    ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0)}),
		Children: []core.Node{header, content},
	}
}

func diffCellNode(cx *core.Scope, cell diffCell, testID string) core.Node {
	colors := ui.ColorsOf(cx)
	text := diffCellText(cell)
	displayText := text
	if !cell.Present {
		displayText = " "
	}
	cellColor := func() core.Color {
		switch cell.Kind {
		case domain.DiffAdd:
			if cell.Present {
				return colors.Up()
			}
		case domain.DiffRemove:
			if cell.Present {
				return colors.Down()
			}
		}
		return colors.Text()
	}
	cellBackground := func() core.Color {
		switch cell.Kind {
		case domain.DiffAdd:
			if cell.Present {
				return ui.TintsOf(cx).Up()
			}
		case domain.DiffRemove:
			if cell.Present {
				return ui.TintsOf(cx).Danger()
			}
		}
		return colors.Surface()
	}
	content := core.View{
		TestID: testID,
		Style: ui.TypeCode.Merge(core.Style{
			WhiteSpace: core.WhiteSpaceNoWrap,
			Padding:    core.Edges{Top: 0, Bottom: 0, Left: 6, Right: 12}, MinHeight: core.Pt(18),
		}),
		StyleFunc: ui.Filled(cellBackground),
		Children: []core.Node{
			shared.Tooltip{
				Text: text,
				Trigger: core.Text{
					Content:   displayText,
					Style:     ui.TypeCode.Merge(core.Style{WhiteSpace: core.WhiteSpaceNoWrap}),
					StyleFunc: ui.Colored(cellColor),
				},
			},
		},
	}
	return content
}
