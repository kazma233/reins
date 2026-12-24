package workspace

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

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
		Style: core.Style{MaxWidth: core.Pt(420)},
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

	sectionCards := make([]core.Node, 0, len(sections)+2)
	for _, snapshot := range sections {
		section := snapshot
		title := skillPathDisplayTitle(section.Source)
		var subtitle string
		if section.Source.Description != nil && strings.TrimSpace(*section.Source.Description) != "" && section.Source.Label != title {
			subtitle = section.Source.Label
		}
		sectionLinksList := linksForSource(links, section.SourceID, sectionsOrder)
		linkCount := len(sectionLinksList)
		needsApply := sectionNeedsApply(section, links, sectionsOrder)
		statusTone := shared.ToneNeutral
		if section.Error != "" {
			statusTone = shared.ToneDanger
		} else if needsApply {
			statusTone = shared.ToneWarn
		} else if linkCount > 0 {
			statusTone = shared.ToneAccent
		}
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
		if hasFailure {
			statusAreaChildren = append(statusAreaChildren, core.View{TestID: "skill-manage-section-failure", Label: failure.Label + "：" + failure.Text, Children: []core.Node{
				shared.Badge(failure.Label, shared.ToneDanger),
			}})
		} else {
			statusAreaChildren = append(statusAreaChildren, shared.Tooltip{Text: statusTooltip, Trigger: shared.Badge(linkLabel, statusTone)})
		}
		statusArea := ui.HStack{Gap: 6, Children: statusAreaChildren}
		titleChildren := []core.Node{
			core.Text{TestID: "skill-manage-section-title-" + section.SourceID, Content: title, Style: ui.TypeLabel, StyleFunc: ui.Colored(c.Text)},
		}
		if subtitle != "" {
			titleChildren = append(titleChildren, truncatedCodeLine(subtitle, c.Muted))
		}
		headerMainChildren := []core.Node{
			ui.IconOf(func() *core.SVG {
				if section.Expanded {
					return lucide.ChevronDown()
				}
				return lucide.ChevronRight()
			}, 14, c.Muted),
			fillStack(2, titleChildren...),
			statusArea,
		}
		headerMain := core.View{
			TestID: "skill-manage-section-header-" + section.SourceID,
			Role:   core.RoleButton, Label: title,
			Expanded:      func() bool { return d.sectionExpanded(section.SourceID) },
			ShowsExpanded: true,
			OnPress:       func(core.PressEvent) { d.toggleSection(section.SourceID) },
			Disabled:      func() bool { return d.sectionLoading(section.SourceID) },
			Style:         core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexGrow: 1, MinWidth: core.Pt(0), Padding: core.Symmetric(4, 4)},
			StyleFunc:     pressableStateStyle(cx),
			Children:      headerMainChildren,
		}
		actions := []core.Node{}
		if !readOnly {
			if !section.Loaded && !section.Loading {
				label := "加载技能"
				if section.Error != "" {
					label = "重试"
				}
				actions = append(actions, ui.Button{
					Text: label, Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
					TestID:   "skill-manage-load-" + section.SourceID,
					Disabled: func() bool { return d.busy() },
					OnPress: func() {
						if section.Error != "" {
							d.retrySection(section.SourceID)
						} else {
							d.loadSource(section.SourceID)
						}
					},
				})
			}
			if section.Loaded {
				actions = append(actions, ui.Button{
					Text: "刷新技能", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
					TestID: "skill-manage-refresh-" + section.SourceID,
					Disabled: func() bool {
						return d.busy() || !d.sectionDirty(section.SourceID)
					},
					OnPress: func() { d.loadSource(section.SourceID) },
				})
			}
		}
		header := shared.ToolbarRow(append([]core.Node{headerMain}, actions...)...)
		bodyChildren := []core.Node{}
		if hasFailure {
			bodyChildren = append(bodyChildren, core.View{TestID: "skill-manage-section-failure-text", Children: []core.Node{
				core.Text{Content: failure.Text, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Danger)},
			}})
		}
		if section.Error != "" {
			bodyChildren = append(bodyChildren, core.Text{Content: section.Error, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Danger)})
		}
		if section.Expanded {
			bodyChildren = append(bodyChildren, d.sectionBody(section, content, links, sectionsOrder, search, readOnly, busy, unmatchedOpen)...)
		}
		bodyNodes := []core.Node(nil)
		if len(bodyChildren) > 0 {
			bodyNodes = []core.Node{core.View{
				TestID:   "skill-manage-section-body-" + section.SourceID,
				Style:    core.Style{Gap: 10, Padding: core.Edges{Left: disclosureBodyIndent}, MinWidth: core.Pt(0)},
				Children: bodyChildren,
			}}
		}
		sectionCards = append(sectionCards, shared.SectionCard(shared.SectionCardProps{
			Header:   []core.Node{header},
			Children: bodyNodes,
			BodyGap:  10,
			TestID:   "skill-manage-section-" + section.SourceID,
			Flat:     true,
		}))
	}
	unmanaged := unmanagedLinks(links, sectionsOrder)
	if len(unmanaged) > 0 {
		rows := make([]core.Node, 0, len(unmanaged))
		for _, snapshotLink := range unmanaged {
			link := snapshotLink
			info := skillLinkStateLabel(link.State)
			rowChildren := []core.Node{
				shared.Tooltip{
					Text: link.SkillName, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
					Trigger: core.Text{
						Content: link.SkillName, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
						Style:     ui.TypeLabel.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
						StyleFunc: ui.Colored(c.Text),
					},
				},
				shared.Badge(info.Label, shared.ToneNeutral),
				fillStack(0, truncatedCodeLine(link.SourcePath, c.Muted)),
			}
			if !readOnly {
				linkCopy := link
				rowChildren = append(rowChildren, ui.Button{
					Text: "移除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
					TestID:   "skill-manage-unmanaged-remove-" + link.SkillName,
					Disabled: func() bool { return d.busy() },
					OnPress:  func() { d.askRemoveLink(linkCopy) },
				})
			}
			rows = append(rows, withTestID("skill-manage-unmanaged-row", shared.Row(rowChildren...)))
		}
		sectionCards = append(sectionCards, shared.SectionCard(shared.SectionCardProps{
			Title: "非受管链接", Meta: itoa(len(unmanaged)) + " 项",
			Children: rows, TestID: "skill-manage-unmanaged-section",
			Flat: true,
		}))
	}
	if len(content.ExternalSkills) > 0 {
		rows := make([]core.Node, 0, len(content.ExternalSkills))
		for _, snapshotSkill := range content.ExternalSkills {
			skill := snapshotSkill
			rowChildren := []core.Node{
				fillStack(2,
					shared.Tooltip{Text: skill.Name, Trigger: core.Text{
						Content: skill.Name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
						Style: ui.TypeLabel, StyleFunc: ui.Colored(c.Text),
					}},
					truncatedCodeLine(skill.Path, c.Muted),
				),
			}
			if !readOnly {
				skillCopy := skill
				rowChildren = append(rowChildren, ui.Button{
					Text: "删除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
					TestID:   "skill-manage-external-remove-" + skill.Name,
					Disabled: func() bool { return d.busy() },
					OnPress:  func() { d.askRemoveExternal(skillCopy) },
				})
			}
			rows = append(rows, withTestID("skill-manage-external-row", shared.Row(rowChildren...)))
		}
		children := []core.Node{shared.Muted("这些是路径里直接存在的真实技能目录，不是 Reins 写入的链接。删除会移除目录内容。")}
		children = append(children, rows...)
		sectionCards = append(sectionCards, shared.SectionCard(shared.SectionCardProps{
			Title: "外部技能", Meta: itoa(len(content.ExternalSkills)) + " 项",
			Children: children, TestID: "skill-manage-external-section",
			Flat: true,
		}))
	}
	if len(sections) == 0 && len(unmanaged) == 0 && len(content.ExternalSkills) == 0 {
		if !readOnly {
			if len(d.sourcesSnapshot()) == 0 {
				return shared.Muted("还没有登记技能来源。先在来源列表「新增来源」，再回来管理技能。")
			}
			return shared.Muted("这个路径还是空的。")
		}
	}
	return shared.StackGap(10, sectionCards...)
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
			rowChildren := []core.Node{
				core.Text{Content: link.SkillName, Style: ui.TypeLabel, StyleFunc: ui.Colored(c.Text)},
				shared.Badge(info.Label, shared.ToneNeutral),
				fillStack(0, truncatedCodeLine(link.SourcePath, c.Muted)),
			}
			if !readOnly && link.State == domain.LinkStateSourceMissed {
				linkCopy := link
				rowChildren = append(rowChildren, ui.Button{
					Text: "移除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
					TestID:   "skill-manage-unloaded-remove-" + link.SkillName,
					Disabled: func() bool { return d.busy() },
					OnPress:  func() { d.askRemoveLink(linkCopy) },
				})
			}
			children = append(children, shared.ToolbarRow(rowChildren...))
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
		rowChildren := []core.Node{
			ui.Checkbox{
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
			},
			shared.Badge(label, tone),
		}
		// 技能名/状态占一行，描述另起一整行并限宽：描述作为同一行的弹性兄弟会把
		// 勾选框压到只剩指示器宽度，文本溢出后和状态徽标重叠、撑乱弹窗。
		lines := []core.Node{shared.Row(rowChildren...)}
		if skill.Description != nil && strings.TrimSpace(*skill.Description) != "" {
			desc := strings.TrimSpace(*skill.Description)
			lines = append(lines, shared.Tooltip{
				Text:  desc,
				Style: core.Style{Width: core.Pct(100), MinWidth: core.Pt(0)},
				Trigger: core.Text{
					TestID:  "skill-manage-skill-description-" + section.SourceID + "-" + relativePath,
					Content: desc, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
					Style:     ui.TypeCaption.Merge(core.Style{Width: core.Pct(100), MinWidth: core.Pt(0)}),
					StyleFunc: ui.Colored(c.Muted),
				},
			})
		}
		return withTestID("skill-manage-skill-row", shared.StackGap(2, lines...))
	}
	if len(visibleMatched) > 0 {
		children = append(children, shared.StackGap(4,
			ui.Checkbox{
				Checked:       func() bool { return d.groupSelection(section.SourceID, true).Checked },
				Indeterminate: func() bool { return d.groupSelection(section.SourceID, true).Indeterminate },
				Disabled:      func() bool { return d.busy() || readOnly },
				OnChange:      func(bool) { d.toggleGroup(section.SourceID, true) },
				Text:          "全选当前已匹配技能",
				TestID:        "skill-manage-select-matched-" + section.SourceID,
			},
		))
		rows := make([]core.Node, 0, len(visibleMatched))
		for _, skill := range visibleMatched {
			rows = append(rows, renderSkillRow(skill))
		}
		children = append(children, shared.StackGap(4, rows...))
	}
	if totalUnmatched > 0 {
		open := unmatchedOpen[section.SourceID]
		children = append(children, core.View{
			TestID: "skill-manage-unmatched-toggle-" + section.SourceID, Role: core.RoleButton,
			Expanded:      func() bool { return d.unmatchedIsOpen(section.SourceID) },
			ShowsExpanded: true,
			OnPress:       func(core.PressEvent) { d.toggleUnmatched(section.SourceID) },
			StyleFunc:     pressableStateStyle(cx),
			Children: []core.Node{shared.RowGap(6,
				ui.IconOf(func() *core.SVG {
					if open {
						return lucide.ChevronDown()
					}
					return lucide.ChevronRight()
				}, 12, c.Muted),
				shared.Muted("未匹配 "+itoa(totalUnmatched)+" 项"),
			)},
		})
		if open {
			unmatchedNodes := []core.Node{}
			if len(visibleUnmatched) > 0 {
				unmatchedNodes = append(unmatchedNodes, ui.Checkbox{
					Checked:       func() bool { return d.groupSelection(section.SourceID, false).Checked },
					Indeterminate: func() bool { return d.groupSelection(section.SourceID, false).Indeterminate },
					Disabled:      func() bool { return d.busy() || readOnly },
					OnChange:      func(bool) { d.toggleGroup(section.SourceID, false) },
					Text:          "全选当前未匹配技能",
					TestID:        "skill-manage-select-unmatched-" + section.SourceID,
				})
				for _, skill := range visibleUnmatched {
					unmatchedNodes = append(unmatchedNodes, renderSkillRow(skill))
				}
			}
			children = append(children, core.View{
				Style:    core.Style{Gap: 4, Padding: core.Edges{Left: 18}, MinWidth: core.Pt(0)},
				Children: unmatchedNodes,
			})
		}
	}
	missingLinks := sourceMissingLinks(links, section.SourceID, sourceOrder)
	if len(missingLinks) > 0 {
		rows := make([]core.Node, 0, len(missingLinks))
		for _, snapshotLink := range missingLinks {
			link := snapshotLink
			rowChildren := []core.Node{
				shared.Tooltip{
					Text: link.SkillName, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
					Trigger: core.Text{
						Content: link.SkillName, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
						Style:     ui.TypeLabel.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
						StyleFunc: ui.Colored(c.Text),
					},
				},
				fillStack(0, truncatedCodeLine(link.SourcePath, c.Muted)),
			}
			if !readOnly {
				linkCopy := link
				rowChildren = append(rowChildren, ui.Button{
					Text: "移除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
					TestID:   "skill-manage-pending-remove-" + link.SkillName,
					Disabled: func() bool { return d.busy() },
					OnPress:  func() { d.askRemoveLink(linkCopy) },
				})
			}
			rows = append(rows, withTestID("skill-manage-pending-row", shared.Row(rowChildren...)))
		}
		children = append(children, withTestID("skill-manage-pending-section", shared.StackGap(4, append([]core.Node{
			shared.Muted("待清理 " + itoa(len(missingLinks)) + " 项"),
		}, rows...)...)))
	}
	return children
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
