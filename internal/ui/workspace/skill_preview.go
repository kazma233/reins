package workspace

import (
	"errors"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

var (
	// previewListStyle is one of the two discovery preview lists.
	previewListStyle = ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0), Gap: 4})
)

const skillPreviewFilterDebounce = 300 * time.Millisecond

type skillPreview struct {
	cx  *core.Scope
	api API

	discovery   *core.Signal[*domain.SkillDiscoveryResultView]
	loading     *core.Signal[bool]
	err         *core.Signal[string]
	nameText    *core.Signal[string]
	pathText    *core.Signal[string]
	guard       shared.Guard
	timerStop   func() bool
	requestText [2]string
}

func newSkillPreview(cx *core.Scope, api API) *skillPreview {
	return &skillPreview{
		cx:        cx,
		api:       api,
		discovery: newAnySignal[*domain.SkillDiscoveryResultView](cx, nil),
		loading:   core.NewSignal(cx, false),
		err:       core.NewSignal(cx, ""),
		nameText:  core.NewSignal(cx, ""),
		pathText:  core.NewSignal(cx, ""),
	}
}

func (p *skillPreview) stopTimer() {
	if p.timerStop != nil {
		p.timerStop()
		p.timerStop = nil
	}
}

func (p *skillPreview) invalidate() {
	p.stopTimer()
	p.guard.Invalidate()
}

func (p *skillPreview) reset() {
	p.invalidate()
	p.discovery.Set(nil)
	p.loading.Set(false)
	p.err.Set("")
	p.nameText.Set("")
	p.pathText.Set("")
	p.requestText = [2]string{}
}

func (p *skillPreview) resetWithPatterns(nameText, pathText string) {
	p.invalidate()
	p.discovery.Set(nil)
	p.loading.Set(false)
	p.err.Set("")
	p.nameText.Set(nameText)
	p.pathText.Set(pathText)
	p.requestText = [2]string{}
}

func (p *skillPreview) setPatterns(nameText, pathText string) {
	p.nameText.Set(nameText)
	p.pathText.Set(pathText)
	p.patternsChanged()
}

func sameStringItems(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func patternsMatchDiscovery(discovery *domain.SkillDiscoveryResultView, namePatterns, pathPatterns []string) bool {
	if discovery == nil {
		return false
	}
	return sameStringItems(discovery.IncludeNamePatterns, namePatterns) &&
		sameStringItems(discovery.IncludePathPatterns, pathPatterns)
}

func (p *skillPreview) patternsChanged() {
	p.stopTimer()
	if p.discovery.GetUntracked() == nil {
		p.loading.Set(false)
		return
	}
	namePatterns := parseCommaSeparatedList(p.nameText.GetUntracked())
	pathPatterns := parseCommaSeparatedList(p.pathText.GetUntracked())
	if patternsMatchDiscovery(p.discovery.GetUntracked(), namePatterns, pathPatterns) {
		p.loading.Set(false)
		return
	}
	p.loading.Set(true)
	p.err.Set("")
	cx := p.cx
	cx.Run(func() {
		p.timerStop = cx.AfterFunc(skillPreviewFilterDebounce, func() {
			p.timerStop = nil
			p.loading.Set(true)
			p.err.Set("")
			p.filterNow()
		})
	})
}

func (p *skillPreview) filterNow() {
	discovery := p.discovery.GetUntracked()
	if discovery == nil {
		p.loading.Set(false)
		return
	}
	nameText := p.nameText.GetUntracked()
	pathText := p.pathText.GetUntracked()
	namePatterns := parseCommaSeparatedList(nameText)
	pathPatterns := parseCommaSeparatedList(pathText)
	seq := p.guard.Next()
	api := p.api
	discoveryID := discovery.DiscoveryID
	scopedAction(p.cx, func() (*domain.SkillDiscoveryResultView, error) {
		return api.FilterDiscoveredSkills(discoveryID, namePatterns, pathPatterns)
	}, func(result *domain.SkillDiscoveryResultView, err error) {
		if !p.guard.Is(seq) {
			return
		}
		if p.nameText.GetUntracked() != nameText || p.pathText.GetUntracked() != pathText {
			return
		}
		if err != nil {
			p.loading.Set(false)
			p.err.Set(shared.ExtractErrorMessage(err, "刷新预览失败。"))
			return
		}
		if result == nil || !patternsMatchDiscovery(result, namePatterns, pathPatterns) {
			return
		}
		p.loading.Set(false)
		p.err.Set("")
		p.discovery.Set(result)
	})
}

type skillDiscoverSource struct {
	Kind     string // "git" or "local"
	Repo     string
	RootPath string
	Ref      string
	// Refresh 只在新增来源扫描时为 true（拉取一次保证缓存存在）；编辑来源
	// 预览只读现有缓存。
	Refresh bool
}

func (p *skillPreview) discover(source skillDiscoverSource, fallback string, done func()) {
	p.stopTimer()
	seq := p.guard.Next()
	nameText := p.nameText.GetUntracked()
	pathText := p.pathText.GetUntracked()
	namePatterns := parseCommaSeparatedList(nameText)
	pathPatterns := parseCommaSeparatedList(pathText)
	p.discovery.Set(nil)
	p.loading.Set(true)
	p.err.Set("")
	api := p.api
	scopedAction(p.cx, func() (*domain.SkillDiscoveryResultView, error) {
		var result *domain.SkillDiscoveryResultView
		var err error
		if source.Kind == "git" {
			repo := strings.TrimSpace(source.Repo)
			if repo == "" {
				return nil, errors.New("缺少 git 仓库地址。")
			}
			var ref *string
			if trimmed := strings.TrimSpace(source.Ref); trimmed != "" {
				copied := trimmed
				ref = &copied
			}
			result, err = api.DiscoverGitSkills(repo, ref, source.Refresh)
		} else {
			root := strings.TrimSpace(source.RootPath)
			if root == "" {
				return nil, errors.New("缺少本地来源目录。")
			}
			result, err = api.DiscoverLocalSkills(root)
		}
		if err != nil {
			return nil, err
		}
		if len(namePatterns) == 0 && len(pathPatterns) == 0 {
			return result, nil
		}
		return api.FilterDiscoveredSkills(result.DiscoveryID, namePatterns, pathPatterns)
	}, func(result *domain.SkillDiscoveryResultView, err error) {
		if done != nil {
			defer done()
		}
		if !p.guard.Is(seq) {
			return
		}
		if err != nil {
			p.loading.Set(false)
			p.err.Set(shared.ExtractErrorMessage(err, fallback))
			return
		}
		if p.nameText.GetUntracked() != nameText || p.pathText.GetUntracked() != pathText {
			return
		}
		if result == nil || !patternsMatchDiscovery(result, namePatterns, pathPatterns) {
			return
		}
		p.loading.Set(false)
		p.err.Set("")
		p.discovery.Set(result)
	})
}

func discoverySummary(discovery *domain.SkillDiscoveryResultView) string {
	if discovery == nil {
		return ""
	}
	text := "将导入 " + itoa(len(discovery.Skills)) + " 个 skills"
	includeCount := len(discovery.IncludeNamePatterns) + len(discovery.IncludePathPatterns)
	if includeCount > 0 {
		text += " · 匹配 " + itoa(includeCount) + " 项"
	}
	if len(discovery.ExcludedSkills) > 0 {
		text += " · 排除 " + itoa(len(discovery.ExcludedSkills)) + " 项"
	}
	return text
}

func discoverySkillDescription(skill domain.DiscoveredSkill) string {
	if skill.Description == nil {
		return ""
	}
	return strings.TrimSpace(*skill.Description)
}

func skillDiscoveryPreviewView(preview *skillPreview, emptyText func() string) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		if msg := preview.err.Get(); msg != "" {
			return core.Group(nil)
		}
		discovery := preview.discovery.Get()
		if discovery == nil || preview.loading.Get() {
			return shared.Muted(emptyText())
		}
		includeRows := make([]core.Node, 0, len(discovery.Skills))
		for _, skill := range discovery.Skills {
			item := skill
			desc := discoverySkillDescription(item)
			rowChildren := []core.Node{
				shared.Tooltip{Text: item.Name, Trigger: core.Text{Content: item.Name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeLabel.Merge(core.Style{Color: core.ColorText})}},
				truncatedCodeLine(item.RelativePath, c.Muted),
			}
			if desc != "" {
				rowChildren = append(rowChildren, shared.Tooltip{Text: desc, Trigger: core.Text{
					Content: desc, MaxLines: 2, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted}),
				}})
			}
			includeRows = append(includeRows, withTestID("discovery-included-row", paddedStack(2, 4, 0, rowChildren...)))
		}
		excludedRows := make([]core.Node, 0, len(discovery.ExcludedSkills))
		for _, skill := range discovery.ExcludedSkills {
			item := skill
			desc := discoverySkillDescription(item)
			rowChildren := []core.Node{
				shared.Tooltip{Text: item.Name, Trigger: core.Text{Content: item.Name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeLabel.Merge(core.Style{Color: core.ColorText})}},
				truncatedCodeLine(item.RelativePath, c.Muted),
			}
			if desc != "" {
				rowChildren = append(rowChildren, shared.Tooltip{Text: desc, Trigger: core.Text{
					Content: desc, MaxLines: 2, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted}),
				}})
			}
			excludedRows = append(excludedRows, withTestID("discovery-excluded-row", paddedStack(2, 4, 0, rowChildren...)))
		}
		var includeEmpty core.Node = core.Group(nil)
		if len(includeRows) == 0 {
			includeEmpty = shared.Muted("没有匹配 include 条件的 skills。")
		}
		var excludedEmpty core.Node = core.Group(nil)
		if len(excludedRows) == 0 {
			excludedEmpty = shared.Muted("暂无被排除的 skills。")
		}
		includeList := core.View{TestID: "discovery-included-list", Label: "将导入的列表", Style: previewListStyle, Children: append([]core.Node{
			shared.Body("将导入 " + itoa(len(discovery.Skills)) + " 项"),
		}, append(includeRows, includeEmpty)...)}
		excludedList := core.View{TestID: "discovery-excluded-list", Label: "被排除的列表", Style: previewListStyle, Children: append([]core.Node{
			shared.Body("被排除的列表 " + itoa(len(discovery.ExcludedSkills)) + " 项"),
		}, append(excludedRows, excludedEmpty)...)}
		return shared.Inset(shared.InsetProps{
			Children: []core.Node{startRow(16, includeList, excludedList)},
		})
	})
}
