package providers

import (
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
	uidiff "github.com/nsgo-dev/nsgo/ui/diff"

	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

type diffPreview struct {
	Previews   []domain.ProviderApplyPreview
	TestID     string
	ApplyNotes map[string][]string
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
			header := ui.ListRow{
				Title:  fileCopy.Path,
				TestID: "diff-file-path-" + itoa(previewIndex) + "-" + itoa(fileIndex),
			}
			diff := uidiff.View{
				TestID:       "diff-view-" + itoa(previewIndex) + "-" + itoa(fileIndex),
				OldValue:     func() string { return fileCopy.OldContent },
				NewValue:     func() string { return fileCopy.NewContent },
				LanguageFunc: func() string { return diffLanguageForPath(fileCopy.Path) },
				FitContent:   true,
				Style:        core.Style{Width: core.Pct(100), MinWidth: core.Pt(0)},
			}
			fileNode := core.View{
				TestID:   "diff-file-" + itoa(previewIndex) + "-" + itoa(fileIndex),
				Style:    core.Style{Gap: 4, MinWidth: core.Pt(0)},
				Children: []core.Node{header, diff},
			}
			fileNodes = append(fileNodes, fileNode)
		}
		target := targetOfPreview(previewCopy)
		headerChildren := []core.Node{shared.SectionTitle(appLabel(previewCopy.App))}
		if target.Profile != "" {
			headerChildren = append(headerChildren, profileTag(target, "diff-profile-tag-"+target.key()))
		}
		if notes := p.ApplyNotes[target.key()]; len(notes) > 0 {
			noteNodes := make([]core.Node, 0, len(notes))
			for _, note := range notes {
				noteNodes = append(noteNodes, shared.Muted(note))
			}
			headerChildren = append(headerChildren, core.View{
				TestID:   "diff-apply-note-" + target.key(),
				Style:    core.Style{Gap: 2, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Children: noteNodes,
			})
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
