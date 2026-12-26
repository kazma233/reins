package workspace

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

// skillRowChildIndent 让技能描述与名称文字左缘对齐（勾选框 16 + 间距 8），
// 描述另起整行时不会退回贴近勾选框。
const skillRowChildIndent core.Points = 24

type conflictEntry struct {
	SourceID    string
	SourceLabel string
	Conflict    domain.SourceSyncConflict
}

type skillPathManageDialog struct {
	cx  *core.Scope
	vm  *workspaceVM
	api API

	open     *core.Signal[bool]
	pathName *core.Signal[string]

	loading      *core.Signal[bool]
	content      *core.Signal[*domain.SkillPathContent]
	loadErr      *core.Signal[string]
	contentGuard shared.Guard

	sections        *core.Signal[[]managedSourceSection]
	unmatchedOpen   *core.Signal[map[string]bool]
	search          *core.Signal[string]
	loadingSourceID *core.Signal[string]
	sectionGuard    shared.Guard

	applying        *core.Signal[bool]
	applyErr        *core.Signal[string]
	sectionFailures *core.Signal[map[string]distributionFailure]

	conflictOpen  *core.Signal[bool]
	conflictInput *core.Signal[*domain.SkillPathChangeInput]
	conflicts     *core.Signal[[]conflictEntry]

	removalOpen        *core.Signal[bool]
	removalKind        *core.Signal[domain.SkillPathEntryKind]
	removalName        *core.Signal[string]
	removalPath        *core.Signal[string]
	removalReconfirmed *core.Signal[bool]
	removalErr         *core.Signal[string]
	removing           *core.Signal[bool]
}

func newSkillPathManageDialog(cx *core.Scope, vm *workspaceVM) *skillPathManageDialog {
	return &skillPathManageDialog{
		cx:                 cx,
		vm:                 vm,
		api:                vm.api,
		open:               core.NewSignal(cx, false),
		pathName:           core.NewSignal(cx, ""),
		loading:            core.NewSignal(cx, false),
		content:            newAnySignal[*domain.SkillPathContent](cx, nil),
		loadErr:            core.NewSignal(cx, ""),
		sections:           newAnySignal[[]managedSourceSection](cx, nil),
		unmatchedOpen:      newAnySignal[map[string]bool](cx, map[string]bool{}),
		search:             core.NewSignal(cx, ""),
		loadingSourceID:    core.NewSignal(cx, ""),
		applying:           core.NewSignal(cx, false),
		applyErr:           core.NewSignal(cx, ""),
		sectionFailures:    newAnySignal[map[string]distributionFailure](cx, map[string]distributionFailure{}),
		conflictOpen:       core.NewSignal(cx, false),
		conflictInput:      newAnySignal[*domain.SkillPathChangeInput](cx, nil),
		conflicts:          newAnySignal[[]conflictEntry](cx, nil),
		removalOpen:        core.NewSignal(cx, false),
		removalKind:        core.NewSignal(cx, domain.SkillPathEntryLink),
		removalName:        core.NewSignal(cx, ""),
		removalPath:        core.NewSignal(cx, ""),
		removalReconfirmed: core.NewSignal(cx, false),
		removalErr:         core.NewSignal(cx, ""),
		removing:           core.NewSignal(cx, false),
	}
}

func (d *skillPathManageDialog) baseBusy() bool {
	return d.loading.Get() || d.applying.Get() || d.removing.Get() || d.removalOpen.Get() ||
		d.conflictOpen.Get() || d.vm.running.Get() || d.loadingSourceID.Get() != ""
}

func (d *skillPathManageDialog) busy() bool {
	if d.baseBusy() {
		return true
	}
	for _, section := range d.sections.Get() {
		if section.Loading {
			return true
		}
	}
	return false
}

func (d *skillPathManageDialog) contentLinks() []domain.SkillLinkAssociation {
	content := d.content.Get()
	if content == nil {
		return nil
	}
	return content.Links
}

func (d *skillPathManageDialog) sourcesSnapshot() []domain.SkillSourceConfigView {
	doc := d.vm.state.GetUntracked().Document
	if doc == nil || doc.Config == nil {
		return nil
	}
	return append([]domain.SkillSourceConfigView(nil), doc.Config.SkillSources...)
}

func (d *skillPathManageDialog) sourceOrder() []string {
	sources := d.sourcesSnapshot()
	order := make([]string, 0, len(sources))
	for _, source := range sources {
		order = append(order, source.ID)
	}
	return order
}

func (d *skillPathManageDialog) readOnly() bool {
	content := d.content.Get()
	return content != nil && content.DirLinkTarget != nil
}

func (d *skillPathManageDialog) openDialog(pathName string) {
	if d.vm.running.GetUntracked() || strings.TrimSpace(pathName) == "" {
		return
	}
	d.closeConflict()
	d.closeRemoval()
	d.contentGuard.Invalidate()
	d.sectionGuard.Invalidate()
	d.pathName.Set(pathName)
	d.loading.Set(false)
	d.content.Set(nil)
	d.sections.Set(nil)
	d.loadErr.Set("")
	d.applying.Set(false)
	d.applyErr.Set("")
	d.sectionFailures.Set(map[string]distributionFailure{})
	d.search.Set("")
	d.loadingSourceID.Set("")
	d.unmatchedOpen.Set(map[string]bool{})
	d.open.Set(true)
	d.loadContent(nil)
}

func (d *skillPathManageDialog) close() {
	if d.busy() {
		return
	}
	d.contentGuard.Invalidate()
	d.sectionGuard.Invalidate()
	d.removing.Set(false)
	d.closeRemoval()
	d.closeConflict()
	d.open.Set(false)
	d.pathName.Set("")
	d.loading.Set(false)
	d.content.Set(nil)
	d.sections.Set(nil)
	d.loadErr.Set("")
	d.applyErr.Set("")
	d.sectionFailures.Set(map[string]distributionFailure{})
	d.search.Set("")
	d.loadingSourceID.Set("")
	d.unmatchedOpen.Set(map[string]bool{})
}

func (d *skillPathManageDialog) loadContent(after func()) {
	pathName := d.pathName.GetUntracked()
	if pathName == "" {
		if after != nil {
			after()
		}
		return
	}
	seq := d.contentGuard.Next()
	d.loading.Set(true)
	d.loadErr.Set("")
	api := d.api
	scopedAction(d.cx, func() (*domain.SkillPathContent, error) {
		return api.GetSkillPathContent(pathName)
	}, func(content *domain.SkillPathContent, err error) {
		if !d.contentGuard.Is(seq) {
			return
		}
		d.loading.Set(false)
		if err != nil {
			d.content.Set(nil)
			d.sections.Set(nil)
			d.loadErr.Set(shared.ExtractErrorMessage(err, "读取技能路径内容失败。"))
			if after != nil {
				after()
			}
			return
		}
		d.content.Set(content)
		d.syncSectionsFromContent(content)
		if after != nil {
			after()
		}
	})
}

func (d *skillPathManageDialog) syncSectionsFromContent(content *domain.SkillPathContent) {
	sources := d.sourcesSnapshot()
	order := d.sourceOrder()
	existing := map[string]managedSourceSection{}
	for _, section := range d.sections.GetUntracked() {
		existing[section.SourceID] = section
	}
	next := make([]managedSourceSection, 0, len(sources))
	for _, source := range sources {
		section, found := existing[source.ID]
		if !found {
			section = managedSourceSection{
				SourceID:       source.ID,
				InitialChecked: map[string]bool{},
				Checked:        map[string]bool{},
			}
		}
		section.Source = source
		if section.Loaded && !isSectionDirty(section) && content != nil {
			initial := initialCheckedForSource(section.Skills, content.Links, source.ID, order)
			section.InitialChecked = cloneStringSet(initial)
			section.Checked = cloneStringSet(initial)
		}
		next = append(next, section)
	}
	d.sections.Set(next)
}

func (d *skillPathManageDialog) updateSection(sourceID string, fn func(*managedSourceSection)) {
	sections := d.sections.GetUntracked()
	next := make([]managedSourceSection, len(sections))
	copy(next, sections)
	for i := range next {
		if next[i].SourceID == sourceID {
			fn(&next[i])
		}
	}
	d.sections.Set(next)
}

func (d *skillPathManageDialog) findSection(sourceID string) *managedSourceSection {
	for _, section := range d.sections.Get() {
		if section.SourceID == sourceID {
			copy := section
			return &copy
		}
	}
	return nil
}

func (d *skillPathManageDialog) toggleSection(sourceID string) {
	section := d.findSection(sourceID)
	if section == nil || section.Loading {
		return
	}
	expanded := !section.Expanded
	d.updateSection(sourceID, func(s *managedSourceSection) { s.Expanded = expanded })
	if expanded && !d.readOnly() && !section.Loaded && section.Error == "" {
		d.pumpSectionLoading()
	}
}

func (d *skillPathManageDialog) pumpSectionLoading() {
	if d.loadingSourceID.GetUntracked() != "" {
		return
	}
	sections := d.sections.GetUntracked()
	next := nextSectionToLoad(sections)
	if next != nil {
		d.loadSource(next.SourceID)
	}
}

func (d *skillPathManageDialog) loadSource(sourceID string) {
	if d.baseBusy() || d.loadingSourceID.GetUntracked() != "" {
		return
	}
	section := d.findSection(sourceID)
	if section == nil || d.readOnly() {
		return
	}
	d.loadingSourceID.Set(sourceID)
	d.sectionFailuresClear(sourceID)
	d.updateSection(sourceID, func(s *managedSourceSection) {
		s.Expanded = true
		s.Loading = true
		s.Error = ""
	})
	seq := d.sectionGuard.Next()
	api := d.api
	scopedAction(d.cx, func() (*domain.SyncSkillOptionsResult, error) {
		return api.GetSyncSkillOptions(sourceID)
	}, func(result *domain.SyncSkillOptionsResult, err error) {
		if !d.sectionGuard.Is(seq) {
			return
		}
		links := d.contentLinks()
		order := d.sourceOrder()
		skills := []domain.SyncSkillOption{}
		if err == nil && result != nil && result.Skills != nil {
			skills = result.Skills
		}
		d.updateSection(sourceID, func(s *managedSourceSection) {
			s.Loading = false
			if err != nil {
				s.Error = shared.ExtractErrorMessage(err, "读取来源技能失败。")
				return
			}
			initial := initialCheckedForSource(skills, links, sourceID, order)
			s.Skills = skills
			s.InitialChecked = cloneStringSet(initial)
			s.Checked = cloneStringSet(initial)
			s.Loaded = true
			s.Error = ""
		})
		if d.loadingSourceID.GetUntracked() == sourceID {
			d.loadingSourceID.Set("")
		}
		d.pumpSectionLoading()
	})
}

func (d *skillPathManageDialog) retrySection(sourceID string) {
	if d.baseBusy() {
		return
	}
	d.updateSection(sourceID, func(s *managedSourceSection) { s.Error = "" })
	d.pumpSectionLoading()
}

func (d *skillPathManageDialog) cancelFetch() {
	api := d.api
	scopedAction(d.cx, func() (bool, error) {
		return true, api.CancelSkillSourceFetch()
	}, func(bool, error) {})
}

func (d *skillPathManageDialog) sectionFailuresClear(sourceID string) {
	failures := d.sectionFailures.GetUntracked()
	if _, exists := failures[sourceID]; !exists {
		return
	}
	next := map[string]distributionFailure{}
	for key, value := range failures {
		if key != sourceID {
			next[key] = value
		}
	}
	d.sectionFailures.Set(next)
}

func (d *skillPathManageDialog) setSearch(value string) {
	d.search.Set(value)
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return
	}
	sections := d.sections.GetUntracked()
	changed := false
	next := make([]managedSourceSection, len(sections))
	copy(next, sections)
	for i := range next {
		if !next[i].Loaded {
			continue
		}
		for _, skill := range next[i].Skills {
			if matchesSkillQuery(skill, trimmed) {
				if !next[i].Expanded {
					next[i].Expanded = true
					changed = true
				}
				break
			}
		}
	}
	if changed {
		d.sections.Set(next)
	}
}

func (d *skillPathManageDialog) toggleSkillChecked(sourceID, relativePath string) {
	d.sectionFailuresClear(sourceID)
	d.applyErr.Set("")
	d.updateSection(sourceID, func(s *managedSourceSection) {
		s.Checked = toggleChecked(s.Checked, relativePath)
	})
}

func (d *skillPathManageDialog) toggleGroup(sourceID string, matched bool) {
	section := d.findSection(sourceID)
	if section == nil {
		return
	}
	query := d.search.GetUntracked()
	visible := make([]domain.SyncSkillOption, 0)
	for _, skill := range section.Skills {
		if skill.Matched == matched && matchesSkillQuery(skill, query) {
			visible = append(visible, skill)
		}
	}
	d.sectionFailuresClear(sourceID)
	d.applyErr.Set("")
	d.updateSection(sourceID, func(s *managedSourceSection) {
		s.Checked = toggleGroupChecked(s.Checked, visible)
	})
}

func (d *skillPathManageDialog) dirtySections() []managedSourceSection {
	content := d.content.Get()
	// Track workspace state so dirty counts follow reloads too.
	_ = d.vm.state.Get()
	order := d.sourceOrder()
	var links []domain.SkillLinkAssociation
	if content != nil {
		links = content.Links
	}
	out := make([]managedSourceSection, 0)
	for _, section := range d.sections.Get() {
		if sectionNeedsApply(section, links, order) {
			out = append(out, section)
		}
	}
	return out
}

func (d *skillPathManageDialog) canApply() bool {
	if d.baseBusy() || d.readOnly() {
		return false
	}
	return len(d.dirtySections()) > 0
}

func (d *skillPathManageDialog) apply() {
	if !d.canApply() {
		return
	}
	pathName := d.pathName.GetUntracked()
	if pathName == "" {
		return
	}
	input := buildSkillPathChangeInput(pathName, d.dirtySections())
	d.applyErr.Set("")
	d.sectionFailures.Set(map[string]distributionFailure{})
	d.applying.Set(true)
	api := d.api
	scopedAction(d.cx, func() (*domain.SkillPathChangePreview, error) {
		return api.PreviewSkillPathChanges(input)
	}, func(preview *domain.SkillPathChangePreview, err error) {
		if err != nil {
			d.applying.Set(false)
			d.applyErr.Set(shared.ExtractErrorMessage(err, "同步预演失败。"))
			return
		}
		conflicts := []conflictEntry{}
		if preview != nil {
			for _, source := range preview.Sources {
				if len(source.Conflicts) == 0 {
					continue
				}
				label := source.SourceID
				if section := d.findSection(source.SourceID); section != nil {
					label = skillPathDisplayTitle(section.Source)
				}
				for _, conflict := range source.Conflicts {
					conflicts = append(conflicts, conflictEntry{SourceID: source.SourceID, SourceLabel: label, Conflict: conflict})
				}
			}
		}
		d.applying.Set(false)
		if len(conflicts) > 0 {
			d.conflictInput.Set(&input)
			d.conflicts.Set(conflicts)
			d.conflictOpen.Set(true)
			return
		}
		d.executeApply(input, []string{})
	})
}

func (d *skillPathManageDialog) closeConflict() {
	if d.applying.GetUntracked() {
		return
	}
	d.conflictOpen.Set(false)
	d.conflictInput.Set(nil)
	d.conflicts.Set(nil)
}

func (d *skillPathManageDialog) confirmConflicts() {
	if d.applying.GetUntracked() {
		return
	}
	inputPtr := d.conflictInput.GetUntracked()
	overwriteSeen := map[string]bool{}
	overwrite := make([]string, 0)
	for _, entry := range d.conflicts.GetUntracked() {
		if overwriteSeen[entry.SourceID] {
			continue
		}
		overwriteSeen[entry.SourceID] = true
		overwrite = append(overwrite, entry.SourceID)
	}
	d.conflictOpen.Set(false)
	d.conflictInput.Set(nil)
	d.conflicts.Set(nil)
	if inputPtr != nil {
		d.executeApply(*inputPtr, overwrite)
	}
}

func (d *skillPathManageDialog) executeApply(input domain.SkillPathChangeInput, overwriteSourceIDs []string) {
	d.applying.Set(true)
	d.applyErr.Set("")
	d.sectionFailures.Set(map[string]distributionFailure{})
	api := d.api
	scopedAction(d.cx, func() ([]domain.SkillDistributionReceipt, error) {
		return api.ApplySkillPathChanges(input, overwriteSourceIDs)
	}, func(receipts []domain.SkillDistributionReceipt, err error) {
		if err != nil {
			d.applying.Set(false)
			d.applyErr.Set(shared.ExtractErrorMessage(err, "应用更改失败。"))
			return
		}
		applied := map[string]bool{}
		failures := map[string]distributionFailure{}
		for _, receipt := range receipts {
			if receipt.Status == domain.SkillDistributionApplied {
				applied[receipt.SourceID] = true
				continue
			}
			if failure := distributionFailureOf(receipt, "已跳过", "应用失败"); failure != nil {
				failures[receipt.SourceID] = *failure
			}
		}
		d.sectionFailures.Set(failures)
		for sourceID := range applied {
			d.updateSection(sourceID, func(s *managedSourceSection) {
				s.InitialChecked = cloneStringSet(s.Checked)
			})
		}
		d.loadContent(func() {
			d.vm.reload(d.vm.cx, true, func() {
				if !d.cx.Disposed() {
					d.applying.Set(false)
				}
			})
		})
	})
}

func (d *skillPathManageDialog) askRemoveLink(link domain.SkillLinkAssociation) {
	d.removalKind.Set(domain.SkillPathEntryLink)
	d.removalName.Set(link.SkillName)
	d.removalPath.Set("")
	d.removalReconfirmed.Set(false)
	d.removalErr.Set("")
	d.removalOpen.Set(true)
}

func (d *skillPathManageDialog) askRemoveExternal(skill domain.ExternalSkillView) {
	d.removalKind.Set(domain.SkillPathEntryExternalSkill)
	d.removalName.Set(skill.Name)
	d.removalPath.Set(skill.Path)
	d.removalReconfirmed.Set(false)
	d.removalErr.Set("")
	d.removalOpen.Set(true)
}

func (d *skillPathManageDialog) closeRemoval() {
	if d.removing.GetUntracked() {
		return
	}
	d.removalOpen.Set(false)
	d.removalReconfirmed.Set(false)
	d.removalErr.Set("")
}

func (d *skillPathManageDialog) confirmRemoval() {
	kind := d.removalKind.GetUntracked()
	if kind == domain.SkillPathEntryExternalSkill && !d.removalReconfirmed.GetUntracked() {
		d.removalReconfirmed.Set(true)
		return
	}
	pathName := d.pathName.GetUntracked()
	name := d.removalName.GetUntracked()
	if pathName == "" || name == "" || d.removing.GetUntracked() {
		return
	}
	d.removing.Set(true)
	d.removalErr.Set("")
	api := d.api
	kindSnap := kind
	scopedAction(d.cx, func() (*domain.SkillSyncItem, error) {
		return api.RemoveSkillPathEntry(pathName, name, kindSnap)
	}, func(_ *domain.SkillSyncItem, err error) {
		if err != nil {
			d.removing.Set(false)
			d.removalErr.Set(shared.ExtractErrorMessage(err, "移除失败。"))
			return
		}
		d.sectionFailures.Set(map[string]distributionFailure{})
		d.removalOpen.Set(false)
		d.removalReconfirmed.Set(false)
		d.removalErr.Set("")
		d.loadContent(func() {
			d.vm.reload(d.vm.cx, true, func() {
				if !d.cx.Disposed() {
					d.removing.Set(false)
				}
			})
		})
	})
}

func (d *skillPathManageDialog) removalPrompt() (eyebrow, title, desc, confirm string) {
	name := d.removalName.Get()
	if d.removalKind.Get() == domain.SkillPathEntryExternalSkill {
		path := d.removalPath.Get()
		if d.removalReconfirmed.Get() {
			return "二次确认", "再次确认删除外部技能 " + name,
				"这是最后一道确认：目录 " + path + " 及其中的全部内容会被永久删除，无法撤销。", "确认删除目录"
		}
		return "删除确认", "删除外部技能 " + name,
			"该目录不是 Reins 写入的链接。继续后将删除目录 " + path + " 及其中的全部内容，无法撤销。", "继续"
	}
	return "移除确认", "移除 " + name, "只删除这条目录链接，来源目录和其中的技能内容不会被删除。", "确认移除"
}

func (d *skillPathManageDialog) node() core.Node {
	searchInput := ui.Input{
		Value: d.search.Get, OnChange: d.setSearch,
		Placeholder: "搜索技能名、路径或描述", Label: "搜索技能",
		TestID: "skill-manage-search",
		Disabled: func() bool {
			return d.loading.Get() && d.content.Get() == nil
		},
		Style: core.Style{Width: core.Pt(280)},
	}
	body := []core.Node{
		core.Dynamic(func(cx *core.Scope) core.Node {
			if len(d.sections.Get()) == 0 {
				return core.Group(nil)
			}
			return searchInput
		}),
		core.Dynamic(func(cx *core.Scope) core.Node {
			if d.loading.Get() && d.content.Get() == nil {
				return loadingNote("", "正在读取技能路径内容...")
			}
			if loadErr := d.loadErr.Get(); loadErr != "" {
				c := ui.ColorsOf(cx)
				return withTestID("skill-manage-load-error", shared.Stack(
					core.Text{Content: loadErr, Style: ui.TypeBody, StyleFunc: ui.Colored(c.Danger)},
					ui.Button{Text: "重试", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "skill-manage-retry", OnPress: func() { d.loadContent(nil) }},
				))
			}
			content := d.content.Get()
			if content == nil {
				return core.Group(nil)
			}
			return d.contentBody(cx, content)
		}),
	}
	dialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.open.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.close()
			}
		},
		TestID:      "skill-manage-dialog",
		CloseTestID: "skill-manage-close",
		Width:       shared.DialogWidthWide,
		Busy:        d.busy,
		Eyebrow:     "技能路径",
		TitleFunc:   func() string { return "管理技能: " + d.pathName.Get() },
		Body:        body,
		Footer:      d.footerNodes(),
	})
	conflictDialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.conflictOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.closeConflict()
			}
		},
		TestID:      "skill-manage-conflict-dialog",
		Width:       shared.DialogWidthNarrow,
		Role:        core.RoleAlertDialog,
		Eyebrow:     "同步确认",
		Title:       "覆盖已有内容",
		Description: "以下落点已有其它内容，确认后会先移除再写入。取消则本次所有来源都不执行。",
		Busy:        func() bool { return d.applying.Get() },
		Body: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				c := ui.ColorsOf(cx)
				entries := d.conflicts.Get()
				rows := make([]core.Node, 0, len(entries))
				for _, entry := range entries {
					item := entry
					rows = append(rows, withTestID("skill-manage-conflict-row", paddedStack(2, 6, 0,
						shared.ToolbarRow(
							core.Text{Content: item.Conflict.SkillName, Style: ui.TypeLabel, StyleFunc: ui.Colored(c.Text)},
							shared.Muted(item.SourceLabel+" · "+item.Conflict.PathID),
							shared.Spacer(),
							shared.Badge(item.Conflict.ExistingKind, shared.ToneDanger),
						),
						core.Text{Content: item.Conflict.Detail, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)},
					)))
				}
				return shared.Stack(rows...)
			}),
		},
		Footer: confirmFooter(func() bool { return d.applying.Get() }, true, func() string {
			if d.applying.Get() {
				return "应用中..."
			}
			return "覆盖并应用"
		}, d.closeConflict, d.confirmConflicts),
	})
	removalDialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.removalOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.closeRemoval()
			}
		},
		TestID: "skill-manage-remove-dialog",
		Width:  shared.DialogWidthNarrow,
		Role:   core.RoleAlertDialog,
		EyebrowFunc: func() string {
			eyebrow, _, _, _ := d.removalPrompt()
			return eyebrow
		},
		TitleFunc: func() string {
			_, title, _, _ := d.removalPrompt()
			return title
		},
		DescriptionFunc: func() string {
			_, _, desc, _ := d.removalPrompt()
			return desc
		},
		Busy: func() bool { return d.removing.Get() },
		Body: []core.Node{
			shared.FieldErrorFunc(func() string { return d.removalErr.Get() }, "skill-manage-remove-dialog-error"),
		},
		Footer: confirmFooter(func() bool { return d.removing.Get() }, true, func() string {
			if d.removing.Get() {
				return "移除中..."
			}
			_, _, _, confirm := d.removalPrompt()
			return confirm
		}, d.closeRemoval, d.confirmRemoval),
	})
	return core.Group{dialog, conflictDialog, removalDialog}
}

func (d *skillPathManageDialog) footerNodes() []core.Node {
	busy := d.busy
	return []core.Node{
		core.Dynamic(func(cx *core.Scope) core.Node {
			c := ui.ColorsOf(cx)
			if err := d.applyErr.Get(); err != "" {
				return core.Text{TestID: "skill-manage-apply-error", Role: core.RoleStatus, Content: err, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Danger)}
			}
			dirty := len(d.dirtySections())
			if dirty > 0 {
				return shared.Muted(itoa(dirty) + " 个来源有未应用改动")
			}
			return core.Group(nil)
		}),
		shared.Spacer(),
		ui.Button{
			TextFunc: func() string {
				if d.applying.Get() {
					return "应用中..."
				}
				return "应用更改"
			},
			Variant: ui.ButtonPrimary, TestID: "skill-manage-apply",
			Busy:     func() bool { return d.applying.Get() },
			Disabled: func() bool { return !d.canApply() },
			OnPress:  d.apply,
		},
		ui.Button{Text: "关闭", Variant: ui.ButtonSecondary, TestID: "skill-manage-footer-close", Disabled: busy, OnPress: d.close},
	}
}

func (d *skillPathManageDialog) contentBody(cx *core.Scope, content *domain.SkillPathContent) core.Node {
	c := ui.ColorsOf(cx)
	children := []core.Node{}
	if content.DirLinkTarget != nil {
		note := "该技能路径的目录是软链接，内容由链接另一端负责"
		if content.LinkedPathID != nil {
			note += "（归属于技能路径 " + *content.LinkedPathID + "）"
		}
		note += "。这里只读展示，请到所有者路径管理。"
		children = append(children, core.View{TestID: "skill-manage-alias-note", Children: []core.Node{
			core.Text{Content: note, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)},
		}})
	} else {
		children = append(children, ui.HStack{Gap: 6, Children: []core.Node{
			core.Text{Content: "勾选即为期望状态；取消已装技能会在应用时移除", Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)},
			shared.InfoTip("未勾选的新技能不会安装。每个来源独立收敛，失败不影响其他来源。单路径移除不是永久排除，来源侧「更新关联」仍可能按来源规则重新添加。"),
		}})
	}
	children = append(children, core.Dynamic(func(cx *core.Scope) core.Node {
		return d.sectionsView(cx, content)
	}))
	return shared.StackGap(10, children...)
}

func (d *skillPathManageDialog) sectionsView(cx *core.Scope, content *domain.SkillPathContent) core.Node {
	c := ui.ColorsOf(cx)
	sections := d.sections.Get()
	search := d.search.Get()
	sectionsOrder := d.sourceOrder()
	links := content.Links
	failures := d.sectionFailures.Get()
	readOnly := content.DirLinkTarget != nil
	unmatchedOpen := d.unmatchedOpen.Get()
	busy := d.busy()

	sourceSections := make([]core.Node, 0, len(sections))
	for _, snapshot := range sections {
		section := snapshot
		title, subtitle, titleIsMachine := skillSourceSectionLines(section.Source)
		sectionLinksList := linksForSource(links, section.SourceID, sectionsOrder)
		linkCount := len(sectionLinksList)
		needsApply := sectionNeedsApply(section, links, sectionsOrder)
		linkLabel := "未关联"
		if linkCount > 0 {
			linkLabel = "已关联 " + itoa(linkCount) + " 项"
		}
		statusTooltip := "未关联；这个路径还没有安装该来源的技能，展开后可选择。"
		if section.Error != "" {
			statusTooltip = "读取来源失败：" + section.Error
		} else if needsApply {
			statusTooltip = linkLabel + "；有未应用改动。"
		} else if linkCount > 0 {
			statusTooltip = linkLabel + "；展开后可管理该来源在这个路径里的技能。"
		}
		failure, hasFailure := failures[section.SourceID]
		statusAreaChildren := []core.Node{}
		switch {
		case hasFailure:
			statusAreaChildren = append(statusAreaChildren, core.View{TestID: "skill-manage-section-failure", Label: failure.Label + "：" + failure.Text, Children: []core.Node{
				shared.Badge(failure.Label, shared.ToneDanger),
			}})
		case section.Error != "":
			statusAreaChildren = append(statusAreaChildren, shared.Tooltip{Text: statusTooltip, Trigger: shared.Badge(linkLabel, shared.ToneDanger)})
		case needsApply:
			statusAreaChildren = append(statusAreaChildren, shared.Tooltip{Text: statusTooltip, Trigger: shared.Badge(linkLabel, shared.ToneWarn)})
		default:
			// 正常状态是元信息而不是异常：用弱化文本 + 状态点，把彩色徽标留给
			// 错误与未应用改动这两类需要被注意的例外。
			statusAreaChildren = append(statusAreaChildren, shared.Tooltip{Text: statusTooltip, Trigger: shared.RowGap(5,
				sectionStatusDot(c, linkCount > 0),
				core.Text{Content: linkLabel, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)},
			)})
		}
		statusCell := core.View{
			TestID:   "skill-manage-section-status-" + section.SourceID,
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, Width: core.Pt(116), FlexShrink: core.NoShrink, MinWidth: core.Pt(0)},
			Children: statusAreaChildren,
		}
		var subtitleNode core.Node
		if subtitle == "本地来源" {
			subtitleNode = core.View{Style: core.Style{MinWidth: core.Pt(0)}, Children: []core.Node{core.Text{
				Content: subtitle, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
				Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted),
			}}}
		} else {
			subtitleNode = truncatedCodeLine(subtitle, c.Muted)
		}
		sourceCell := core.View{
			Style:    core.Style{Direction: core.Column, Gap: 1, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			Children: []core.Node{sourceSectionTitle(section.SourceID, title, titleIsMachine, c.Text), subtitleNode},
		}
		headerMainChildren := []core.Node{
			ui.IconOf(func() *core.SVG {
				if section.Expanded {
					return lucide.ChevronDown()
				}
				return lucide.ChevronRight()
			}, 14, c.Muted),
			sourceCell,
			statusCell,
		}
		headerMain := core.View{
			TestID:        "skill-manage-section-header-" + section.SourceID,
			Role:          core.RoleButton,
			Label:         title,
			Expanded:      func() bool { return d.sectionExpanded(section.SourceID) },
			ShowsExpanded: true,
			OnPress:       func(core.PressEvent) { d.toggleSection(section.SourceID) },
			Disabled:      func() bool { return d.sectionLoading(section.SourceID) },
			Style: core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
				MinWidth: core.Pt(0), MinHeight: core.Pt(56),
				Padding: core.Edges{Top: 6, Right: 8, Bottom: 6, Left: 8},
			},
			StyleFunc: pressableStateStyle(cx),
			Children:  headerMainChildren,
		}
		bodyChildren := []core.Node{}
		if hasFailure {
			bodyChildren = append(bodyChildren, core.View{TestID: "skill-manage-section-failure-text", Children: []core.Node{
				core.Text{Content: failure.Text, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Danger)},
			}})
		}
		if section.Error != "" {
			errorChildren := []core.Node{core.Text{
				Content: section.Error, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
				Style: ui.TypeCaption.Merge(core.Style{FlexGrow: 1, MinWidth: core.Pt(0)}), StyleFunc: ui.Colored(c.Danger),
			}}
			if !readOnly {
				errorChildren = append(errorChildren, ui.Button{
					Text: "重试", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
					TestID:   "skill-manage-retry-" + section.SourceID,
					Disabled: func() bool { return d.busy() },
					OnPress:  func() { d.retrySection(section.SourceID) },
				})
			}
			bodyChildren = append(bodyChildren, core.View{
				Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, MinWidth: core.Pt(0)},
				Children: errorChildren,
			})
		}
		if section.Expanded {
			bodyChildren = append(bodyChildren, d.sectionBody(section, content, links, sectionsOrder, search, readOnly, busy, unmatchedOpen)...)
		}
		bodyNodes := []core.Node(nil)
		if len(bodyChildren) > 0 {
			bodyNodes = []core.Node{core.View{
				TestID: "skill-manage-section-body-" + section.SourceID,
				Style: core.Style{
					Gap: 10, Padding: core.Edges{Top: 4, Right: 8, Bottom: 10, Left: 30}, MinWidth: core.Pt(0),
				},
				Children: bodyChildren,
			}}
		}
		sectionChildren := append([]core.Node{headerMain}, bodyNodes...)
		sourceSections = append(sourceSections, core.View{
			TestID: "skill-manage-section-" + section.SourceID,
			Style: core.Style{
				Direction: core.Column, MinWidth: core.Pt(0), Borders: core.Edges{Bottom: 1},
			},
			StyleFunc: func() core.Style {
				return core.Style{BorderColors: core.EdgeColors{Bottom: c.Line()}}
			},
			Children: sectionChildren,
		})
	}
	sectionsOut := make([]core.Node, 0, len(sourceSections)+2)
	if len(sourceSections) > 0 {
		sourcesChildren := make([]core.Node, 0, len(sourceSections)+1)
		sourcesChildren = append(sourcesChildren, skillManageSourcesHeader(c))
		sourcesChildren = append(sourcesChildren, sourceSections...)
		sectionsOut = append(sectionsOut, core.View{
			TestID:   "skill-manage-sources",
			Style:    core.Style{Direction: core.Column, MinWidth: core.Pt(0)},
			Children: sourcesChildren,
		})
	}
	unmanaged := unmanagedLinks(links, sectionsOrder)
	if len(unmanaged) > 0 {
		rows := make([]core.Node, 0, len(unmanaged)+1)
		rows = append(rows, core.View{
			Style:    core.Style{Padding: core.Edges{Left: 8, Right: 8, Bottom: 6}},
			Children: []core.Node{shared.Muted("这些链接不属于任何已登记来源，可以按条移除。")},
		})
		for _, snapshotLink := range unmanaged {
			link := snapshotLink
			info := skillLinkStateLabel(link.State)
			var action core.Node
			if !readOnly {
				linkCopy := link
				action = ui.Button{
					Text: "移除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
					TestID:   "skill-manage-unmanaged-remove-" + link.SkillName,
					Disabled: func() bool { return d.busy() },
					OnPress:  func() { d.askRemoveLink(linkCopy) },
				}
			}
			rows = append(rows, manageFlatRow(c, skillEntryRow(
				"skill-manage-unmanaged-row", link.SkillName, shared.Badge(info.Label, shared.ToneNeutral),
				link.SourcePath, "", action,
			)))
		}
		sectionsOut = append(sectionsOut, manageFlatSection(
			c, "skill-manage-unmanaged-section", "非受管链接", itoa(len(unmanaged))+" 项", rows,
		))
	}
	if len(content.ExternalSkills) > 0 {
		rows := make([]core.Node, 0, len(content.ExternalSkills)+1)
		rows = append(rows, core.View{
			Style:    core.Style{Padding: core.Edges{Left: 8, Right: 8, Bottom: 6}},
			Children: []core.Node{shared.Muted("这些是路径里直接存在的真实技能目录，不是 Reins 写入的链接。删除会移除目录内容。")},
		})
		for _, snapshotSkill := range content.ExternalSkills {
			skill := snapshotSkill
			var action core.Node
			if !readOnly {
				skillCopy := skill
				action = ui.Button{
					Text: "删除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
					TestID:   "skill-manage-external-remove-" + skill.Name,
					Disabled: func() bool { return d.busy() },
					OnPress:  func() { d.askRemoveExternal(skillCopy) },
				}
			}
			description := ""
			if skill.Description != nil {
				description = strings.TrimSpace(*skill.Description)
			}
			rows = append(rows, manageFlatRow(c, skillEntryRow(
				"skill-manage-external-row", skill.Name, nil, skill.Path, description, action,
			)))
		}
		sectionsOut = append(sectionsOut, manageFlatSection(
			c, "skill-manage-external-section", "外部技能", itoa(len(content.ExternalSkills))+" 项", rows,
		))
	}
	if len(sections) == 0 && len(unmanaged) == 0 && len(content.ExternalSkills) == 0 {
		if !readOnly {
			if len(d.sourcesSnapshot()) == 0 {
				return shared.Muted("还没有登记技能来源。先在来源列表「新增来源」，再回来管理技能。")
			}
			return shared.Muted("这个路径还是空的。")
		}
	}
	return shared.StackGap(14, sectionsOut...)
}

func skillManageSourcesHeader(c ui.Colors) core.Node {
	caption := func(text string) core.Node {
		return core.Text{
			Content: text, Style: ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium}),
			StyleFunc: ui.Colored(c.Muted),
		}
	}
	return core.View{
		TestID: "skill-manage-sources-header",
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
			Padding: core.Edges{Top: 6, Right: 8, Bottom: 6, Left: 8},
			Borders: core.Edges{Bottom: 1}, MinWidth: core.Pt(0),
		},
		StyleFunc: func() core.Style {
			return core.Style{BorderColors: core.EdgeColors{Bottom: c.Line()}}
		},
		Children: []core.Node{
			core.View{Style: core.Style{Width: core.Pt(14), FlexShrink: core.NoShrink}},
			core.View{Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0)}, Children: []core.Node{caption("来源")}},
			core.View{Style: core.Style{Width: core.Pt(116), FlexShrink: core.NoShrink}, Children: []core.Node{caption("关联状态")}},
		},
	}
}

func manageFlatSection(c ui.Colors, testID, title, meta string, rows []core.Node) core.Node {
	header := core.View{
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignBaseline, Gap: 8,
			Padding: core.Symmetric(8, 8), MinWidth: core.Pt(0),
		},
		Children: []core.Node{
			core.Text{
				Content: title, Role: core.RoleHeader,
				Style: ui.TypeLabel.Merge(core.Style{FontWeight: ui.Semibold}), StyleFunc: ui.Colored(c.Text),
			},
			core.Text{Content: meta, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)},
		},
	}
	children := append([]core.Node{header}, rows...)
	return core.View{
		TestID: testID,
		Style: core.Style{
			Direction: core.Column, MinWidth: core.Pt(0), Borders: core.Edges{Bottom: 1},
		},
		StyleFunc: func() core.Style {
			return core.Style{BorderColors: core.EdgeColors{Bottom: c.Line()}}
		},
		Children: children,
	}
}

func manageFlatRow(c ui.Colors, child core.Node) core.Node {
	return core.View{
		Style: core.Style{
			Direction: core.Column, Padding: core.Edges{Left: 8, Right: 8},
			Borders: core.Edges{Bottom: 1}, MinWidth: core.Pt(0),
		},
		StyleFunc: func() core.Style {
			return core.Style{BorderColors: core.EdgeColors{Bottom: c.Line()}}
		},
		Children: []core.Node{child},
	}
}

func (d *skillPathManageDialog) sectionExpanded(sourceID string) bool {
	section := d.findSection(sourceID)
	return section != nil && section.Expanded
}

func (d *skillPathManageDialog) sectionLoading(sourceID string) bool {
	section := d.findSection(sourceID)
	return section != nil && section.Loading
}

func (d *skillPathManageDialog) sectionDirty(sourceID string) bool {
	section := d.findSection(sourceID)
	if section == nil {
		return false
	}
	content := d.content.GetUntracked()
	var links []domain.SkillLinkAssociation
	if content != nil {
		links = content.Links
	}
	return sectionNeedsApply(*section, links, d.sourceOrder())
}

func (d *skillPathManageDialog) sectionBody(
	section managedSourceSection,
	content *domain.SkillPathContent,
	links []domain.SkillLinkAssociation,
	sourceOrder []string,
	search string,
	readOnly bool,
	busy bool,
	unmatchedOpen map[string]bool,
) []core.Node {
	cx := d.cx
	c := ui.ColorsOf(cx)
	children := []core.Node{}
	if section.Loading {
		children = append(children, withTestID("skill-manage-section-loading", shared.Row(
			shared.Muted("正在读取来源技能..."),
			ui.Button{Text: "取消拉取", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "skill-manage-cancel-fetch", OnPress: d.cancelFetch},
		)))
		return children
	}
	if !section.Loaded {
		if d.loadingSourceID.Get() != "" {
			children = append(children, shared.Muted("前面的来源读取完成后会自动读取。"))
		}
		sectionLinksList := linksForSource(links, section.SourceID, sourceOrder)
		if len(sectionLinksList) == 0 {
			children = append(children, shared.Muted("这个路径还没有该来源的技能。"))
			return children
		}
		for _, snapshotLink := range sectionLinksList {
			link := snapshotLink
			info := skillLinkStateLabel(link.State)
			var action core.Node
			if !readOnly && link.State == domain.LinkStateSourceMissed {
				linkCopy := link
				action = ui.Button{
					Text: "移除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
					TestID:   "skill-manage-unloaded-remove-" + link.SkillName,
					Disabled: func() bool { return d.busy() },
					OnPress:  func() { d.askRemoveLink(linkCopy) },
				}
			}
			children = append(children, skillEntryRow(
				"skill-manage-unloaded-row", link.SkillName,
				shared.Badge(info.Label, shared.ToneNeutral), link.SourcePath, "", action,
			))
		}
		return children
	}
	if len(section.Skills) == 0 {
		children = append(children, shared.Muted("这个来源里没有发现技能。"))
		return children
	}
	visibleMatched := make([]domain.SyncSkillOption, 0)
	visibleUnmatched := make([]domain.SyncSkillOption, 0)
	totalUnmatched := 0
	for _, skill := range section.Skills {
		if skill.Matched {
			if matchesSkillQuery(skill, search) {
				visibleMatched = append(visibleMatched, skill)
			}
		} else {
			totalUnmatched++
			if matchesSkillQuery(skill, search) {
				visibleUnmatched = append(visibleUnmatched, skill)
			}
		}
	}
	if len(visibleMatched) == 0 && len(visibleUnmatched) == 0 {
		children = append(children, shared.Muted("没有匹配的技能。"))
		return children
	}
	renderSkillRow := func(skill domain.SyncSkillOption) core.Node {
		link := installedLinkForSkill(links, section.SourceID, sourceOrder, skill)
		label := "未装"
		tone := shared.ToneNeutral
		if link != nil {
			info := skillLinkStateLabel(link.State)
			label = info.Label
			switch info.Tone {
			case "success":
				tone = shared.ToneSuccess
			case "warning":
				tone = shared.ToneWarn
			case "danger":
				tone = shared.ToneDanger
			}
		}
		relativePath := skill.RelativePath
		disabled := func() bool { return d.busy() || readOnly }
		checkbox := ui.Checkbox{
			Checked:  func() bool { return d.skillChecked(section.SourceID, relativePath) },
			Disabled: disabled,
			OnChange: func(bool) { d.toggleSkillChecked(section.SourceID, relativePath) },
			Label:    skill.Name,
			Children: []core.Node{shared.Tooltip{
				Text:  skill.Name,
				Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Trigger: core.Text{
					Content: skill.Name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
					Style:     ui.TypeBody.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
					StyleFunc: ui.Colored(c.Text),
				},
			}},
			Style:  core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			TestID: "skill-manage-skill-" + section.SourceID + "-" + relativePath,
		}
		stateBadge := shared.Tooltip{
			Text:  skillStateTip(link),
			Style: core.Style{FlexShrink: core.NoShrink},
			Trigger: withTestID("skill-manage-skill-state-"+section.SourceID+"-"+relativePath,
				shared.Badge(label, tone)),
		}
		// 技能名/状态占一行，描述另起一整行并限宽：描述作为同一行的弹性兄弟会把
		// 勾选框压到只剩指示器宽度，文本溢出后和状态徽标重叠、撑乱弹窗。
		lines := []core.Node{shared.Row(checkbox, stateBadge)}
		if skill.Description != nil && strings.TrimSpace(*skill.Description) != "" {
			desc := strings.TrimSpace(*skill.Description)
			lines = append(lines, core.View{
				Style: core.Style{Padding: core.Edges{Left: skillRowChildIndent}, MinWidth: core.Pt(0)},
				Children: []core.Node{shared.Tooltip{
					Text:  desc,
					Style: core.Style{Width: core.Pct(100), MinWidth: core.Pt(0)},
					Trigger: core.Text{
						TestID:  "skill-manage-skill-description-" + section.SourceID + "-" + relativePath,
						Content: desc, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
						Style:     ui.TypeCaption.Merge(core.Style{Width: core.Pct(100), MinWidth: core.Pt(0)}),
						StyleFunc: ui.Colored(c.Muted),
					},
				}},
			})
		}
		return withTestID("skill-manage-skill-row", core.View{
			Style:    core.Style{Gap: 2, Padding: core.Symmetric(3, 0), CornerRadius: ui.RadiusSmall, MinWidth: core.Pt(0)},
			Children: lines,
		})
	}
	if len(visibleMatched) > 0 {
		children = append(children, skillGroup(skillGroupProps{
			selectAll: ui.Checkbox{
				Checked:       func() bool { return d.groupSelection(section.SourceID, true).Checked },
				Indeterminate: func() bool { return d.groupSelection(section.SourceID, true).Indeterminate },
				Disabled:      func() bool { return d.busy() || readOnly },
				OnChange:      func(bool) { d.toggleGroup(section.SourceID, true) },
				Text:          "全选当前已匹配技能",
				TestID:        "skill-manage-select-matched-" + section.SourceID,
				Style:         core.Style{FlexGrow: 1, MinWidth: core.Pt(0)},
			},
			countText:   itoa(len(visibleMatched)) + " 项",
			countTestID: "skill-manage-matched-count-" + section.SourceID,
			rows: func() []core.Node {
				rows := make([]core.Node, 0, len(visibleMatched))
				for _, skill := range visibleMatched {
					rows = append(rows, renderSkillRow(skill))
				}
				return rows
			}(),
		}))
	}
	if totalUnmatched > 0 {
		children = append(children, skillGroup(skillGroupProps{
			selectAll: ui.Checkbox{
				Checked:       func() bool { return d.groupSelection(section.SourceID, false).Checked },
				Indeterminate: func() bool { return d.groupSelection(section.SourceID, false).Indeterminate },
				Disabled:      func() bool { return d.busy() || readOnly },
				OnChange:      func(bool) { d.toggleGroup(section.SourceID, false) },
				Text:          "全选当前未匹配技能",
				TestID:        "skill-manage-select-unmatched-" + section.SourceID,
				Style:         core.Style{FlexGrow: 1, MinWidth: core.Pt(0)},
			},
			countText:   itoa(len(visibleUnmatched)) + " 项",
			countTestID: "skill-manage-unmatched-count-" + section.SourceID,
			rows: func() []core.Node {
				rows := make([]core.Node, 0, len(visibleUnmatched))
				for _, skill := range visibleUnmatched {
					rows = append(rows, renderSkillRow(skill))
				}
				return rows
			}(),
			collapse: &skillGroupCollapse{
				expanded:      func() bool { return d.unmatchedIsOpen(section.SourceID) },
				onToggle:      func() { d.toggleUnmatched(section.SourceID) },
				testID:        "skill-manage-unmatched-toggle-" + section.SourceID,
				expandLabel:   "展开未匹配 " + itoa(totalUnmatched) + " 项",
				collapseLabel: "收起未匹配 " + itoa(totalUnmatched) + " 项",
			},
		}))
	}
	missingLinks := sourceMissingLinks(links, section.SourceID, sourceOrder)
	if len(missingLinks) > 0 {
		rows := make([]core.Node, 0, len(missingLinks))
		for _, snapshotLink := range missingLinks {
			link := snapshotLink
			var action core.Node
			if !readOnly {
				linkCopy := link
				action = ui.Button{
					Text: "移除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
					TestID:   "skill-manage-pending-remove-" + link.SkillName,
					Disabled: func() bool { return d.busy() },
					OnPress:  func() { d.askRemoveLink(linkCopy) },
				}
			}
			rows = append(rows, skillEntryRow(
				"skill-manage-pending-row", link.SkillName,
				shared.Badge("源已缺失", shared.ToneDanger), link.SourcePath, "", action,
			))
		}
		children = append(children, withTestID("skill-manage-pending-section", shared.StackGap(4, append([]core.Node{
			core.Text{Content: "待清理 " + itoa(len(missingLinks)) + " 项", Style: ui.TypeCaption.Merge(core.Style{FontWeight: ui.Semibold}), StyleFunc: ui.Colored(c.Muted)},
			shared.Muted("链接还在，但来源里已经没有这个技能。移除只删链接，来源目录不受影响。"),
		}, rows...)...)))
	}
	return children
}

// skillGroupCollapse 让一个技能组可折叠：组头左侧多一个 chevron 切换按钮，
// 组头其余部分（全选、项数）与不可折叠组完全一致，展开后的行不变。未匹配组
// 用它做到「与已匹配组同款 UI，只是默认收起」。
type skillGroupCollapse struct {
	expanded      func() bool
	onToggle      func()
	testID        string
	expandLabel   string
	collapseLabel string
}

type skillGroupProps struct {
	selectAll core.Node
	countText string
	rows      []core.Node
	// collapse 非空时组头尾部加 chevron，并只在展开时渲染 rows。
	collapse *skillGroupCollapse
	// countTestID 命名右侧项数，供布局测试对齐组头与行右缘。
	countTestID string
}

// skillGroup 是区块内一组技能（已匹配 / 未匹配）的组头加行集合：组头左侧是
// 全选勾选，右侧是组内项数与（可折叠组）chevron，下面用细线把组头与行分开。
// chevron 放右侧，是为了让可折叠的未匹配组与已匹配组的勾选框落在同一列——
// 放左侧会把未匹配组的全选整体右移一个图标宽度。
func skillGroup(p skillGroupProps) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		headerChildren := []core.Node{
			p.selectAll,
			shared.Spacer(),
			core.Text{TestID: p.countTestID, Content: p.countText, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Faint)},
		}
		if p.collapse != nil {
			collapse := p.collapse
			headerChildren = append(headerChildren, shared.Tooltip{
				TextFunc: func() string { return skillGroupToggleLabel(collapse) },
				Trigger: core.View{
					TestID:        collapse.testID,
					Role:          core.RoleButton,
					LabelFunc:     func() string { return skillGroupToggleLabel(collapse) },
					Expanded:      collapse.expanded,
					ShowsExpanded: true,
					OnPress:       func(core.PressEvent) { collapse.onToggle() },
					HitSlop:       core.Edges{Top: 6, Right: 6, Bottom: 6, Left: 6},
					Style:         core.Style{Width: core.Pt(14), Height: core.Pt(14), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, CornerRadius: ui.RadiusSmall},
					StyleFunc:     pressableStateStyle(cx),
					Children: []core.Node{ui.IconOf(func() *core.SVG {
						if collapse.expanded() {
							return lucide.ChevronDown()
						}
						return lucide.ChevronRight()
					}, 12, c.Muted)},
				},
			})
		}
		children := []core.Node{shared.RowGap(6, headerChildren...)}
		if p.collapse == nil || p.collapse.expanded() {
			children = append(children,
				core.View{Style: core.Style{Padding: core.Edges{Left: 2, Right: 2}}, Children: []core.Node{shared.Divider()}},
				core.View{Style: core.Style{Gap: 0, MinWidth: core.Pt(0)}, Children: p.rows},
			)
		}
		return core.View{Style: core.Style{Gap: 4, MinWidth: core.Pt(0)}, Children: children}
	})
}

func skillGroupToggleLabel(collapse *skillGroupCollapse) string {
	if collapse.expanded() {
		return collapse.collapseLabel
	}
	return collapse.expandLabel
}

// skillEntryRow 是非勾选类技能条目的统一行：名称 + 可选状态徽标占首行，
// 机器路径与说明（可选）占后续行，动作按钮固定在右缘。非受管链接、待清理
// 链接与外部技能共用它，避免三种条目各写一份行结构。
func skillEntryRow(testID, name string, badge core.Node, path, description string, action core.Node) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		line := []core.Node{shared.Tooltip{
			Text:  name,
			Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			Trigger: core.Text{
				Content: name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
				Style:     ui.TypeLabel.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
				StyleFunc: ui.Colored(c.Text),
			},
		}}
		if badge != nil {
			line = append(line, badge)
		}
		details := []core.Node{}
		if description != "" {
			details = append(details, shared.Tooltip{
				Text:  description,
				Style: core.Style{MinWidth: core.Pt(0)},
				Trigger: core.Text{
					Content: description, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
					Style:     ui.TypeCaption.Merge(core.Style{MinWidth: core.Pt(0)}),
					StyleFunc: ui.Colored(c.Muted),
				},
			})
		}
		if path != "" {
			details = append(details, truncatedCodeLine(path, c.Faint))
		}
		children := []core.Node{shared.Row(line...)}
		if len(details) > 0 {
			// 这一行没有勾选框，名称就从行左缘开始；说明/路径不能再额外缩进，
			// 否则会相对名称右移一截，看起来像层级没对齐。
			children = append(children, core.View{
				Style:    core.Style{Gap: 2, MinWidth: core.Pt(0)},
				Children: details,
			})
		}
		row := core.View{
			// FlexGrow/MinWidth 让长路径优先在行内省略，而不是把右侧动作按钮顶出弹窗；
			// 不加水平内边距，条目标题与上方组头/区块标题左缘保持同一列。
			Style:    core.Style{Gap: 2, Padding: core.Symmetric(3, 0), MinWidth: core.Pt(0), FlexGrow: 1, FlexShrink: core.Shrink(1)},
			Children: children,
		}
		if action == nil {
			return withTestID(testID, row)
		}
		return withTestID(testID, shared.Row(row, action))
	})
}

// sectionStatusDot 是来源区块右侧正常态的弱化状态点：实心表示该来源在这个路径
// 里已有关联，空心表示还没有。异常态仍走彩色徽标，因此这里不用语义色。
func sectionStatusDot(c ui.Colors, associated bool) core.Node {
	return core.View{
		Style: core.Style{Width: core.Pt(6), Height: core.Pt(6), CornerRadius: ui.RadiusFull, BorderWidth: 1},
		StyleFunc: func() core.Style {
			if associated {
				return core.Style{Background: c.Faint(), BorderColor: c.Faint()}
			}
			return core.Style{Background: core.Transparent, BorderColor: c.Faint()}
		},
	}
}

// skillSourceSectionLines 统一管理技能弹窗里的来源两行信息：第一行是描述（无描述
// 时是 repo / 本地路径），第二行是机器标识、分支或「本地来源」，保证每行固定两行。
func skillSourceSectionLines(source domain.SkillSourceConfigView) (title, subtitle string, machine bool) {
	description := ""
	if source.Description != nil {
		description = strings.TrimSpace(*source.Description)
	}
	if description != "" {
		return description, source.Label, false
	}
	if source.Type == "git" && strings.TrimSpace(source.Repo) != "" {
		return source.Repo, "分支：" + sourceRefLabel(source), true
	}
	return source.Label, "本地来源", true
}

// sourceSectionTitle 渲染来源行标题：固定单行尾省略 + Tooltip；人写的描述用
// TypeLabel，机器值用等宽 TypeCode，避免长路径换行撑乱行高。
func sourceSectionTitle(sourceID, title string, machine bool, color func() core.Color) core.Node {
	style := ui.TypeLabel
	if machine {
		style = ui.TypeCode
	}
	return shared.Tooltip{
		Text:  title,
		Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
		Trigger: core.Text{
			TestID: "skill-manage-section-title-" + sourceID, Content: title,
			MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
			Style:     style.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
			StyleFunc: ui.Colored(color),
		},
	}
}

// skillStateTip 说明某个技能在该路径里的链接状态，供状态徽标 Tooltip 使用；
// 未装（没有任何链接）时给出「勾选后应用才会装入」的下一步。
func skillStateTip(link *domain.SkillLinkAssociation) string {
	if link == nil {
		return "未装：勾选并应用后会在这个路径里写入指向该技能的目录链接。"
	}
	switch link.State {
	case domain.LinkStateLinked:
		return "已装：路径里有 Reins 写入的目录链接。取消勾选并应用会移除它。"
	case domain.LinkStateExcluded:
		return "已排除：已装链接不再满足来源的匹配规则，应用后会被移除；重新勾选即本次保留。"
	default:
		return skillLinkStateLabel(link.State).Label + "：" + link.SourcePath
	}
}

func (d *skillPathManageDialog) skillChecked(sourceID, relativePath string) bool {
	section := d.findSection(sourceID)
	return section != nil && section.Checked[relativePath]
}

func (d *skillPathManageDialog) groupSelection(sourceID string, matched bool) groupSelection {
	section := d.findSection(sourceID)
	if section == nil {
		return groupSelection{}
	}
	query := d.search.GetUntracked()
	visible := make([]domain.SyncSkillOption, 0)
	for _, skill := range section.Skills {
		if skill.Matched == matched && matchesSkillQuery(skill, query) {
			visible = append(visible, skill)
		}
	}
	return groupSelectionState(visible, section.Checked)
}

func (d *skillPathManageDialog) unmatchedIsOpen(sourceID string) bool {
	open := d.unmatchedOpen.GetUntracked()
	return open[sourceID]
}

func (d *skillPathManageDialog) toggleUnmatched(sourceID string) {
	open := d.unmatchedOpen.GetUntracked()
	next := map[string]bool{}
	for key, value := range open {
		next[key] = value
	}
	next[sourceID] = !next[sourceID]
	d.unmatchedOpen.Set(next)
}
