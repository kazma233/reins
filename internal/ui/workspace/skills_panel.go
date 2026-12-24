package workspace

import (
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

type skillsPanel struct {
	cx  *core.Scope
	vm  *workspaceVM
	api API

	searchInput     *core.Signal[string]
	searchDebounced *core.Signal[string]
	searchTimerStop func() bool

	overview      *core.Signal[[]domain.SkillPathOverview]
	overviewErr   *core.Signal[string]
	overviewGuard shared.Guard

	pathDialog   *skillPathDialog
	importDialog *skillImportDialog
	sourceEdit   *skillSourceEditDialog
	exportDialog *skillExportDialog
	manageDialog *skillPathManageDialog
	assocDialog  *sourceAssociatedDialog
}

func newSkillsPanel(cx *core.Scope, vm *workspaceVM) *skillsPanel {
	p := &skillsPanel{
		cx:              cx,
		vm:              vm,
		api:             vm.api,
		searchInput:     core.NewSignal(cx, ""),
		searchDebounced: core.NewSignal(cx, ""),
		overview:        newAnySignal[[]domain.SkillPathOverview](cx, nil),
		overviewErr:     core.NewSignal(cx, ""),
		pathDialog:      newSkillPathDialog(cx, vm),
		importDialog:    newSkillImportDialog(cx, vm),
		sourceEdit:      newSkillSourceEditDialog(cx, vm),
		exportDialog:    newSkillExportDialog(cx),
		manageDialog:    newSkillPathManageDialog(cx, vm),
		assocDialog:     newSourceAssociatedDialog(cx, vm),
	}
	cx.Effect(func() {
		state := vm.state.Get()
		hasDocument := state != nil && state.Document != nil
		p.loadOverview(hasDocument)
	})
	return p
}

func (p *skillsPanel) stopSearchTimer() {
	if p.searchTimerStop != nil {
		p.searchTimerStop()
		p.searchTimerStop = nil
	}
}

func (p *skillsPanel) setSearchInput(value string) {
	p.searchInput.Set(value)
	p.stopSearchTimer()
	cx := p.cx
	deferred := value
	cx.Run(func() {
		p.searchTimerStop = cx.AfterFunc(200*time.Millisecond, func() {
			p.searchTimerStop = nil
			p.searchDebounced.Set(deferred)
		})
	})
}

func (p *skillsPanel) loadOverview(hasDocument bool) {
	if !hasDocument {
		p.overviewGuard.Invalidate()
		p.overview.Set(nil)
		p.overviewErr.Set("")
		return
	}
	seq := p.overviewGuard.Next()
	api := p.api
	scopedAction(p.cx, func() ([]domain.SkillPathOverview, error) {
		return api.GetSkillPathOverview()
	}, func(overview []domain.SkillPathOverview, err error) {
		if !p.overviewGuard.Is(seq) {
			return
		}
		if err != nil {
			p.overview.Set(nil)
			p.overviewErr.Set(shared.ExtractErrorMessage(err, "读取技能路径状态失败。"))
			return
		}
		p.overview.Set(overview)
		p.overviewErr.Set("")
	})
}

func (p *skillsPanel) visibleSources(state *domain.WorkspaceState, search string) []domain.SkillSourceConfigView {
	if state == nil || state.Document == nil || state.Document.Config == nil {
		return nil
	}
	sources := state.Document.Config.SkillSources
	normalized := strings.ToLower(strings.TrimSpace(search))
	if normalized == "" {
		return sources
	}
	out := make([]domain.SkillSourceConfigView, 0, len(sources))
	for _, source := range sources {
		if strings.Contains(strings.ToLower(source.Label), normalized) {
			out = append(out, source)
			continue
		}
		if source.Description != nil && strings.Contains(strings.ToLower(*source.Description), normalized) {
			out = append(out, source)
		}
	}
	return out
}

func (p *skillsPanel) visibleGitSources() []domain.SkillSourceConfigView {
	state := p.vm.state.Get()
	visible := p.visibleSources(state, p.searchDebounced.Get())
	out := make([]domain.SkillSourceConfigView, 0)
	for _, source := range visible {
		if source.Type == "git" {
			out = append(out, source)
		}
	}
	return out
}

func (p *skillsPanel) actionNodes() []core.Node {
	running := func() bool { return p.vm.running.Get() }
	searchInput := ui.Input{
		Value: p.searchInput.Get, OnChange: p.setSearchInput,
		Placeholder: "按来源搜索...", Label: "按来源搜索",
		TestID: "skills-source-search",
		Style:  core.Style{Width: core.Pt(240)},
	}
	return []core.Node{
		searchInput,
		ui.Button{Text: "新增来源", Variant: ui.ButtonPrimary, TestID: "skills-add-source", Disabled: running, OnPress: p.importDialog.openDialog},
		ui.Button{Text: "新增技能路径", Variant: ui.ButtonSecondary, TestID: "skills-add-path", Disabled: running, OnPress: p.pathDialog.openCreate},
		ui.Button{
			Text: "导出 JSON", Variant: ui.ButtonSecondary, TestID: "skills-export-json",
			Disabled: func() bool { return p.vm.running.Get() || len(p.visibleGitSources()) == 0 },
			OnPress: func() {
				p.exportDialog.openWith(p.visibleGitSources())
			},
		},
	}
}

func buildSkillsPage(cx *core.Scope, vm *workspaceVM) (core.Node, core.Node) {
	p := newSkillsPanel(cx, vm)
	actions := append(p.actionNodes(), refreshButton(vm, "skills-refresh"))
	header := shared.PageHeader(
		"Skills",
		"把 skill 以目录链接装进各个技能路径；来源与落点互不绑定",
		pageActions("skills-panel-actions", actions...),
	)
	return header, p.render(cx)
}

func (p *skillsPanel) render(cx *core.Scope) core.Node {
	vm := p.vm
	loading := core.Show{
		When: func() bool { return vm.loading.Get() && vm.document() == nil },
		Then: func(*core.Scope) core.Node {
			return loadingNote("skills-loading", "正在读取配置...")
		},
	}
	body := panelBody("skills-panel-body",
		loadErrorBanner(vm),
		busyPill(vm),
		loading,
		documentProblemCards(vm),
		skillsColumns(cx, vm, p),
	)
	return core.View{
		TestID: "skills-panel",
		Style:  ui.FillRest,
		Children: []core.Node{
			body,
			p.pathDialog.node(),
			p.importDialog.node(),
			p.sourceEdit.node(),
			p.exportDialog.node(),
			p.manageDialog.node(),
			p.assocDialog.node(),
		},
	}
}

func skillsColumns(cx *core.Scope, vm *workspaceVM, p *skillsPanel) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		state := vm.state.Get()
		doc := state.Document
		if doc == nil || doc.Config == nil {
			return core.Group(nil)
		}
		config := doc.Config
		inspection := state.Inspection
		search := p.searchDebounced.Get()
		overviewList := p.overview.Get()
		overviewByPath := map[string]*domain.SkillPathOverview{}
		for i := range overviewList {
			overviewByPath[overviewList[i].Name] = &overviewList[i]
		}
		dirLinks := buildSkillDirLinkMap(inspection)
		problems := configProblemsOf(doc)
		sourceProblems := problemsInKind(problems, domain.ConfigEntrySkillSource)
		pathProblems := problemsInKind(problems, domain.ConfigEntrySkillPath)
		visibleSources := p.visibleSources(state, search)

		sourceChildren := []core.Node{}
		for _, snapshotProblem := range sourceProblems {
			problem := snapshotProblem
			var onDelete func()
			if canDeleteConfigProblem(problem) {
				onDelete = func() {
					if vm.running.GetUntracked() {
						return
					}
					resolvable := false
					duplicate := false
					for _, candidate := range config.SkillSources {
						if candidate.ID == problem.ID {
							resolvable = true
							duplicate = true
							break
						}
					}
					p.sourceEdit.openDelete(problem.ID, problem.ID, duplicate, resolvable)
				}
			}
			sourceChildren = append(sourceChildren, configProblemCard(problem, "", onDelete, func() bool { return vm.running.Get() }))
		}
		if len(visibleSources) == 0 && len(sourceProblems) == 0 {
			sourceChildren = append(sourceChildren, shared.EmptyState("当前没有匹配的来源。", ""))
		}
		for index, snapshotSource := range visibleSources {
			source := snapshotSource
			idx := index
			title := skillPathDisplayTitle(source)
			headerChildren := []core.Node{shared.Tooltip{
				Text: title, Style: core.Style{MinWidth: core.Pt(0)},
				Trigger: core.Text{
					Content: title, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
					Style: ui.TypeTitle, StyleFunc: ui.Colored(c.Text),
				},
			}}
			detailChildren := []core.Node{}
			if source.Description != nil && strings.TrimSpace(*source.Description) != "" && source.Label != title {
				detailChildren = append(detailChildren, truncatedCodeLine(source.Label, c.Muted))
			}
			if source.Type == "git" {
				fetched := "尚未拉取"
				if source.LastFetchedAt != nil && *source.LastFetchedAt != 0 {
					fetched = shared.FormatTimestampValue(*source.LastFetchedAt)
				}
				detailChildren = append(detailChildren, shared.Muted("分支："+sourceRefLabel(source)+" · 上次拉取："+fetched))
			}
			namePatterns := source.IncludeNamePatterns
			pathPatterns := source.IncludePathPatterns
			if len(namePatterns) == 0 && len(pathPatterns) == 0 {
				detailChildren = append(detailChildren, shared.Muted("匹配全部"))
			} else {
				if len(namePatterns) > 0 {
					chips := []core.Node{core.Text{Content: "名称", Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)}}
					for _, pattern := range namePatterns {
						chips = append(chips, boundedBadge(pattern))
					}
					detailChildren = append(detailChildren, shared.Toolbar(chips...))
				}
				if len(pathPatterns) > 0 {
					chips := []core.Node{core.Text{Content: "路径", Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)}}
					for _, pattern := range pathPatterns {
						chips = append(chips, boundedBadge(pattern))
					}
					detailChildren = append(detailChildren, shared.Toolbar(chips...))
				}
			}
			countZero := source.AssociatedPathCount != nil && *source.AssociatedPathCount == 0
			manageDisabled := func() bool {
				return vm.running.Get() || (source.AssociatedPathCount != nil && *source.AssociatedPathCount == 0)
			}
			manageButton := ui.Button{
				Text: "管理关联", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
				Label:    "管理关联：" + title,
				TestID:   "source-manage-" + itoa(idx),
				Disabled: manageDisabled,
				OnPress: func() {
					if vm.running.GetUntracked() || (source.AssociatedPathCount != nil && *source.AssociatedPathCount == 0) {
						return
					}
					p.assocDialog.openDialog(source)
				},
			}
			var manageNode core.Node = manageButton
			if countZero {
				manageNode = shared.Tooltip{Text: "这个来源还没有已关联路径。先到技能路径的『管理技能』里把这个来源的技能装进路径。", Trigger: manageButton}
			}
			sourceChildren = append(sourceChildren, itemCard(cx,
				"source-card-"+itoa(idx), "source-card-edit-"+itoa(idx), "编辑来源："+title,
				headerChildren, detailChildren, manageNode,
				func() bool { return vm.running.Get() },
				func() { p.sourceEdit.openEdit(source) },
			))
		}

		pathChildren := []core.Node{}
		for _, snapshotProblem := range pathProblems {
			problem := snapshotProblem
			var onDelete func()
			if canDeleteConfigProblem(problem) {
				onDelete = func() {
					if vm.running.GetUntracked() {
						return
					}
					p.pathDialog.openDelete(problem.ID)
				}
			}
			pathChildren = append(pathChildren, configProblemCard(problem, "", onDelete, func() bool { return vm.running.Get() }))
		}
		if len(config.SkillPaths) == 0 && len(pathProblems) == 0 {
			pathChildren = append(pathChildren, shared.EmptyState("当前没有技能路径。从预设（按工具预填）或自定义任意目录开始。", ""))
		}
		for index, snapshotPath := range config.SkillPaths {
			path := snapshotPath
			idx := index
			overview := overviewByPath[path.Name]
			lookup, hasLookup := dirLinks[path.Name]
			alias := (overview != nil && overview.DirLinkTarget != nil) || (hasLookup && (lookup.State == domain.SkillPathDirAlias || lookup.Place != ""))
			editLabel := "编辑技能路径：" + path.Name
			if overview != nil && !alias {
				editLabel = "编辑技能路径：" + path.Name + "，已装 " + itoa(overview.InstalledCount) + " 个技能"
			}
			titleNode := shared.Tooltip{
				Text: path.Name, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Trigger: core.Text{
					Content: path.Name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
					Style:     ui.TypeTitle.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
					StyleFunc: ui.Colored(c.Text),
				},
			}
			headChildren := []core.Node{titleNode}
			if overview != nil && !alias {
				installed := overview.InstalledCount
				tip := "已装 " + itoa(installed) + " 个技能：这个路径里由 Reins 写入的链接"
				summaryChildren := []core.Node{
					titleNode,
					shared.Tooltip{Text: tip, Style: core.Style{FlexShrink: core.NoShrink}, Trigger: core.View{
						TestID: "skill-path-installed-" + path.Name,
						Label:  "已装 " + itoa(installed) + " 个技能",
						Children: []core.Node{
							pathCountText(installed, c.Up),
						},
					}},
				}
				if overview.ExternalCount > 0 {
					external := overview.ExternalCount
					summaryChildren = append(summaryChildren, shared.Tooltip{
						Text:  "外部技能：路径里直接存在的真实目录，不是 Reins 写入的链接",
						Style: core.Style{FlexShrink: core.NoShrink},
						Trigger: core.View{
							TestID: "skill-path-external-" + path.Name,
							Label:  "外部/非受管 " + itoa(external) + " 个技能",
							Children: []core.Node{
								pathCountText(external, c.Danger),
							},
						},
					})
				}
				if overview.PendingCleanupCount > 0 {
					summaryChildren = append(summaryChildren, shared.Badge("待清理 "+itoa(overview.PendingCleanupCount), shared.ToneWarn))
				}
				headChildren[0] = ui.HStack{Gap: 6, Children: summaryChildren}
			}
			dirTone := dirToneNeutral
			dirDetail := "正在读取目录状态。"
			if hasLookup {
				dirTone = skillPathDirStateTone(lookup.State)
				if lookup.Detail != "" {
					dirDetail = lookup.Detail
				}
			}
			dirToneCopy := dirTone
			dirColor := func() core.Color {
				switch dirToneCopy {
				case dirToneWarning:
					return c.Warn()
				case dirToneInfo:
					return c.Info()
				case dirToneDanger:
					return c.Danger()
				default:
					return c.Muted()
				}
			}
			dirTip := path.Dir
			if dirDetail != "" {
				dirTip += "\n" + dirDetail
			}
			detailChildren := []core.Node{shared.Tooltip{
				Text: dirTip, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Trigger: core.View{TestID: "skill-path-dir-" + path.Name, Label: dirDetail, Children: []core.Node{
					core.Text{
						Content: path.Dir, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
						Style:     ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
						StyleFunc: ui.Colored(dirColor),
					},
				}},
			}}
			if alias {
				place := ""
				linkedID := ""
				if overview != nil && overview.DirLinkTarget != nil {
					place = *overview.DirLinkTarget
				}
				if hasLookup && lookup.Place != "" {
					place = lookup.Place
				}
				if hasLookup {
					linkedID = lookup.LinkedPathID
				}
				if linkedID == "" && overview != nil && overview.LinkedPathID != nil {
					linkedID = *overview.LinkedPathID
				}
				if place != "" {
					aliasText := "落点 " + place
					if linkedID != "" {
						aliasText += "（归属于技能路径 " + linkedID + "）"
					}
					detailChildren = append(detailChildren, shared.Tooltip{
						Text: aliasText, Style: core.Style{MinWidth: core.Pt(0)},
						Trigger: core.Text{
							Content: aliasText, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
							Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted),
						},
					})
				}
			}
			actionLabel := "管理技能"
			if alias {
				actionLabel = "查看技能"
			}
			manage := ui.Button{
				Text: actionLabel, Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
				Label:    "管理技能：" + path.Name,
				TestID:   "skill-path-manage-" + itoa(idx),
				Disabled: func() bool { return vm.running.Get() },
				OnPress: func() {
					if vm.running.GetUntracked() {
						return
					}
					p.manageDialog.openDialog(path.Name)
				},
			}
			pathChildren = append(pathChildren, itemCard(cx,
				"skill-path-card-"+itoa(idx), "skill-path-card-edit-"+itoa(idx), editLabel,
				headChildren, detailChildren, manage,
				func() bool { return vm.running.Get() },
				func() { p.pathDialog.openEdit(path) },
			))
		}

		pathHeaderChildren := []core.Node{
			shared.SectionTitle("技能路径 · " + itoa(len(config.SkillPaths)) + " 项"),
		}
		if errDetail := p.overviewErr.Get(); errDetail != "" {
			pathHeaderChildren = append(pathHeaderChildren, shared.Tooltip{
				Text: errDetail,
				Trigger: core.View{TestID: "skill-path-overview-error", Label: "计数读取失败", Children: []core.Node{
					core.Text{Content: "计数读取失败", Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Danger)},
				}},
			})
		}
		return core.View{
			TestID: "skills-columns",
			Style:  twoColumnStyle,
			Children: []core.Node{
				columnSection(
					"skills-sources-column", "skills-sources-header", "skills-sources-scroll",
					[]core.Node{shared.SectionTitle("技能来源 · " + itoa(len(visibleSources)) + " 项")},
					sourceChildren,
				),
				columnSection(
					"skills-paths-column", "skills-paths-header", "skills-paths-scroll",
					pathHeaderChildren, pathChildren,
				),
			},
		}
	})
}
