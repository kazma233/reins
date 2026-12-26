package providers

import (
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	uidiff "github.com/nsgo-dev/nsgo/ui/diff"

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

// diffLanguageForPath：NSGo ui/diff 的旧/新文本模式按语言名着色，不按路径
// 推断；这里只做后缀→Chroma 语言名映射，未知后缀按纯文本。
func diffLanguageForPath(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json", ".jsonc":
		return "json"
	case ".toml":
		return "toml"
	case ".yaml", ".yml":
		return "yaml"
	default:
		return ""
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
			body := core.View{
				Style: core.Style{Padding: core.Edges{Left: listRowTitleIndent, Right: 8, Top: 2, Bottom: 4}, MinWidth: core.Pt(0)},
				Children: []core.Node{uidiff.View{
					TestID:       "diff-view-" + itoa(previewIndex) + "-" + itoa(fileIndex),
					OldValue:     func() string { return fileCopy.OldContent },
					NewValue:     func() string { return fileCopy.NewContent },
					LanguageFunc: func() string { return diffLanguageForPath(fileCopy.Path) },
					FitContent:   true,
					Style:        core.Style{Width: core.Pct(100), MinWidth: core.Pt(0)},
				}},
			}
			fileNode := core.View{
				TestID:   "diff-file-" + itoa(previewIndex) + "-" + itoa(fileIndex),
				Children: []core.Node{header, core.Show{When: open.Get, Then: func(*core.Scope) core.Node { return body }}},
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
