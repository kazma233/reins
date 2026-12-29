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
				Leading: core.Icon{SVGFunc: func() *core.SVG {
					if open.Get() {
						return lucide.ChevronDown()
					}
					return lucide.ChevronRight()
				}, Style: core.Style{Width: core.Pt(13), Height: core.Pt(13), Color: core.ColorTextMuted}},
				TitleFunc: func() string { return pathText },
				LabelFunc: func() string { return pathText },
				OnPress:   func() { open.Set(!open.GetUntracked()) }, Style: core.Style{Position: core.Sticky, Top: core.Pt(0)}.Merge(core.Style{Background: core.ColorSurface}), TestID: "diff-file-toggle-" + itoa(previewIndex) + "-" + itoa(fileIndex),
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
		target := targetOfPreview(previewCopy)
		headerChildren := []core.Node{shared.SectionTitle(appLabel(previewCopy.App))}
		if target.Profile != "" {
			headerChildren = append(headerChildren, profileTag(target, "diff-profile-tag-"+target.key()))
		}
		sections = append(sections, core.View{
			TestID: "diff-preview-app-" + target.key(),
			Children: []core.Node{shared.StackGap(6,
				core.View{
					Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
					Children: headerChildren,
				},
				shared.StackGap(6, fileNodes...),
			)},
		})
	}
	return core.View{TestID: testID, Children: []core.Node{shared.StackGap(12, sections...)}}
}
