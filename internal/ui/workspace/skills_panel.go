package workspace

import (
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

const (
	skillSourcesTableColumns = "minmax(210px, 1.8fr) minmax(170px, 1.3fr) minmax(220px, 1.8fr) 104px"
	skillPathsTableColumns   = "minmax(140px, 1.2fr) 52px 92px minmax(180px, 2fr) 104px"
)

type skillsPanel struct {
	cx  *core.Scope
	vm  *workspaceVM
	api API

	searchInput     *core.Signal[string]
	searchDebounced *core.Signal[string]
	searchTimerStop func() bool

	borderPhase *marqueeBorderPhase

	pathDialog   *skillPathDialog
	importDialog *skillImportDialog
	sourceEdit   *skillSourceEditDialog
	exportDialog *skillExportDialog
	manageDialog *skillPathManageDialog
	assocDialog  *sourceAssociatedDialog
}

func newSkillsPanel(cx *core.Scope, vm *workspaceVM) *skillsPanel {
	return &skillsPanel{
		cx:              cx,
		vm:              vm,
		api:             vm.api,
		searchInput:     core.NewSignal(cx, ""),
		searchDebounced: core.NewSignal(cx, ""),
		borderPhase:     newMarqueeBorderPhase(cx),
		pathDialog:      newSkillPathDialog(cx, vm),
		importDialog:    newSkillImportDialog(cx, vm),
		sourceEdit:      newSkillSourceEditDialog(cx, vm),
		exportDialog:    newSkillExportDialog(cx),
		manageDialog:    newSkillPathManageDialog(cx, vm),
		assocDialog:     newSourceAssociatedDialog(cx, vm),
	}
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

func (p *skillsPanel) homeHeader() core.Node {
	vm := p.vm
	manageSources := ui.Button{
		Text: "管理来源", Variant: ui.ButtonSecondary, TestID: "skills-open-sources",
		Disabled: func() bool { return vm.running.Get() },
		OnPress:  func() { vm.skillsSourcesOpen.Set(true) },
	}
	return shared.PageHeader(
		"Skills",
		"把 skill 以目录链接装进各个技能路径；来源与落点互不绑定",
		pageActions("skills-panel-actions",
			ui.Button{
				Text: "同步已存在路径", Variant: ui.ButtonSecondary, TestID: "skills-sync-detected",
				Disabled: func() bool { return vm.running.Get() },
				OnPress:  p.syncDetectedPaths,
			},
			wrapWithActivityBorder(p.borderPhase, manageSources, "skills-open-sources-border",
				func() bool { return vm.skillSourcesBusy() },
				func() bool { return vm.hasSkillSourceErrors() },
			),
		),
	)
}

func (p *skillsPanel) syncDetectedPaths() {
	runAction(p.vm, p.cx, actionOptions[*domain.DetectedPathSyncResult]{
		pageLock: true, reload: true, errorFallback: "同步已存在技能路径失败。",
		work: func() (*domain.DetectedPathSyncResult, error) {
			return p.api.SyncDetectedSkillPaths()
		},
		onError: func(message string) {
			p.vm.notifier.Error("skills-sync-detected-error", message)
		},
	})
}

func (p *skillsPanel) sourcesHeader() core.Node {
	vm := p.vm
	globalSync := ui.Button{
		Text: "全部拉取", Variant: ui.ButtonSecondary, TestID: "skills-sync-sources",
		Busy: func() bool { return vm.skillSourcesSyncing.Get() }, BusyLabel: "拉取中...",
		Style:    core.Style{MinWidth: shared.BusyButtonMinWidth(ui.SizeDefault, "拉取中...")},
		Disabled: func() bool { return vm.running.Get() || vm.skillSourcesBusy() || !vm.hasGitSkillSources() },
		OnPress:  func() { vm.startSkillSourcesSync(true) },
	}
	lastFetchedText := func() string {
		state := vm.state.Get()
		if state == nil || state.SkillSourcesLastFetchedAt == nil || *state.SkillSourcesLastFetchedAt == 0 {
			return "上次拉取：尚未拉取"
		}
		return "上次拉取：" + shared.FormatTimestampValue(*state.SkillSourcesLastFetchedAt)
	}
	lastFetched := shared.Tooltip{
		TextFunc: lastFetchedText,
		Trigger: core.Text{
			TestID:      "skills-sources-last-fetched",
			ContentFunc: lastFetchedText,
			MaxLines:    1, EllipsizeMode: core.EllipsizeTail,
			Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted}),
		},
	}
	return shared.PageHeaderWithBack(
		shared.BackButton("返回 Skills", "skills-sources-back", func() { vm.skillsSourcesOpen.Set(false) }),
		"技能来源",
		"管理技能来源的地址、分支、匹配规则与已关联路径",
		shared.ToolbarRow(globalSync, lastFetched),
	)
}

func (p *skillsPanel) sourcesActions() []core.Node {
	vm := p.vm
	searchInput := ui.Input{
		Value: p.searchInput.Get, OnChange: p.setSearchInput,
		Placeholder: "按来源搜索...", Label: "按来源搜索",
		TestID: "skills-source-search",
		Style:  core.Style{Width: core.Pt(220)},
	}
	return []core.Node{
		searchInput,
		ui.Button{Text: "新增来源", Variant: ui.ButtonPrimary, TestID: "skills-add-source", Disabled: func() bool { return vm.running.Get() }, OnPress: p.importDialog.openDialog},
		ui.Button{
			Text: "导出 JSON", Variant: ui.ButtonSecondary, TestID: "skills-export-json",
			Disabled: func() bool { return vm.running.Get() || len(p.visibleGitSources()) == 0 },
			OnPress: func() {
				p.exportDialog.openWith(p.visibleGitSources())
			},
		},
		refreshButton(vm, "skills-refresh"),
	}
}

func buildSkillsPage(cx *core.Scope, vm *workspaceVM) (core.Node, core.Node) {
	p := newSkillsPanel(cx, vm)
	header := core.Dynamic(func(cx *core.Scope) core.Node {
		if vm.skillsSourcesOpen.Get() {
			return p.sourcesHeader()
		}
		return p.homeHeader()
	})
	return header, p.render(cx)
}

func (p *skillsPanel) render(cx *core.Scope) core.Node {
	vm := p.vm
	body := core.Dynamic(func(cx *core.Scope) core.Node {
		loading := core.Show{
			When: func() bool { return vm.loading.Get() && vm.document() == nil },
			Then: func(*core.Scope) core.Node {
				return loadingNote("skills-loading", "正在读取配置...")
			},
		}
		if vm.skillsSourcesOpen.Get() {
			return core.View{
				TestID: "skills-sources-page",
				Style:  ui.FillRest,
				Children: []core.Node{panelBody("skills-sources-panel-body",
					loadErrorBanner(vm),
					loading,
					documentProblemCards(vm),
					p.sourcesSection(vm),
				)},
			}
		}
		return panelBody("skills-panel-body",
			loadErrorBanner(vm),
			loading,
			documentProblemCards(vm),
			p.pathsSection(cx, vm),
		)
	})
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

func (p *skillsPanel) pathsSection(cx *core.Scope, vm *workspaceVM) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		state := vm.state.Get()
		doc := state.Document
		if doc == nil || doc.Config == nil {
			return core.Group(nil)
		}
		config := doc.Config
		inspection := state.Inspection
		overviewList := state.SkillPathOverviews
		overviewByPath := map[string]*domain.SkillPathOverview{}
		for i := range overviewList {
			overviewByPath[overviewList[i].Name] = &overviewList[i]
		}
		dirLinks := buildSkillDirLinkMap(inspection)
		problems := configProblemsOf(doc)
		pathProblems := problemsInKind(problems, domain.ConfigEntrySkillPath)

		rows := []core.Node{tableHeaderRow(cx, "skills-paths-table-header", skillPathsTableColumns,
			[]string{"名称", "已装", "外部 / 待清理", "技能目录", "操作"}, true)}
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
			rows = append(rows, configProblemRow(problem, "", onDelete, func() bool { return vm.running.Get() }))
		}
		if len(config.SkillPaths) == 0 && len(pathProblems) == 0 {
			rows = append(rows, shared.EmptyState("当前没有技能路径。从预设（按工具预填）或自定义任意目录开始。", ""))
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
			edit := func() {
				if vm.running.GetUntracked() {
					return
				}
				p.pathDialog.openEdit(path)
			}
			titleButton := core.View{
				TestID: "skill-path-card-edit-" + itoa(idx), Role: core.RoleButton, Label: editLabel,
				Disabled: func() bool { return vm.running.Get() },
				OnPress:  func(core.PressEvent) { edit() },
				Style:    core.Style{Padding: core.Symmetric(1, 3), CornerRadius: ui.RadiusControl, MinWidth: core.Pt(0)},
				StyleFunc: func() core.Style {
					return core.Style{
						FocusVisible: ui.FocusRing(-2),
						Disabled:     ui.Dimmed(),
					}
				},
				Children: []core.Node{core.Text{
					Content: path.Name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeLabel.Merge(core.Style{FontWeight: ui.Semibold, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}).Merge(core.Style{Color: core.ColorText}),
				}},
			}
			titleNode := shared.Tooltip{
				Text: path.Name, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Trigger: titleButton,
			}
			nameCell := core.View{
				TestID: "skill-path-name-" + itoa(idx), Style: core.Style{MinWidth: core.Pt(0)},
				Children: []core.Node{titleNode},
			}
			installedCell := emptyCell("skill-path-installed-empty-" + itoa(idx))
			overflowCell := emptyCell("skill-path-external-pending-empty-" + itoa(idx))
			if overview != nil && !alias {
				installed := overview.InstalledCount
				tip := "已装 " + itoa(installed) + " 个技能：这个路径里由 Reins 写入的链接"
				installedCell = shared.Tooltip{Text: tip, Style: core.Style{FlexShrink: core.NoShrink}, Trigger: core.View{
					TestID: "skill-path-installed-" + path.Name,
					Label:  "已装 " + itoa(installed) + " 个技能",
					Children: []core.Node{
						pathCountText(installed, c.Up),
					},
				}}
				external := overview.ExternalCount
				pending := overview.PendingCleanupCount
				externalText := pathCountText(external, func() core.Color {
					if external > 0 {
						return c.Danger()
					}
					return c.Muted()
				})
				externalText.TestID = "skill-path-external-" + path.Name
				pendingText := pathCountText(pending, func() core.Color {
					if pending > 0 {
						return c.Warn()
					}
					return c.Muted()
				})
				pendingText.TestID = "skill-path-pending-" + path.Name
				overflowCell = core.View{
					TestID: "skill-path-external-pending-" + path.Name,
					Label:  "外部/非受管 " + itoa(external) + " 个技能，待清理 " + itoa(pending) + " 项",
					Style:  core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 2, MinWidth: core.Pt(0)},
					Children: []core.Node{
						shared.Tooltip{
							Text:    "外部/非受管 " + itoa(external) + " 个技能：路径里直接存在的真实目录，不是 Reins 写入的链接",
							Trigger: externalText,
						},
						core.Text{
							TestID:  "skill-path-overflow-slash-" + path.Name,
							Content: "/", Style: ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium}).Merge(core.Style{Color: ui.ColorFaint}),
						},
						shared.Tooltip{
							Text:    "待清理 " + itoa(pending) + " 项：链接还在，但来源里已经没有这个技能",
							Trigger: pendingText,
						},
					},
				}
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
			dirChildren := []core.Node{shared.Tooltip{
				Text: dirTip, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Trigger: core.View{TestID: "skill-path-dir-" + path.Name, Label: dirDetail, Children: []core.Node{
					core.Text{
						Content: path.Dir, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
						Style: ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
						StyleFunc: func() core.Style {
							return core.Style{Color: dirColor()}
						},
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
					dirChildren = append(dirChildren, shared.Tooltip{
						Text: aliasText, Style: core.Style{MinWidth: core.Pt(0)},
						Trigger: core.Text{
							Content: aliasText, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted}),
						},
					})
				}
			}
			dirCell := core.View{
				TestID:   "skill-path-dir-cell-" + path.Name,
				Style:    core.Style{Direction: core.Column, Gap: 2, MinWidth: core.Pt(0)},
				Children: dirChildren,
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
			actionCell := core.View{
				TestID:   "skill-path-actions-" + itoa(idx),
				Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd, MinWidth: core.Pt(0)},
				Children: []core.Node{manage},
			}
			rows = append(rows, core.View{
				TestID:  "skill-path-card-" + itoa(idx),
				OnPress: func(core.PressEvent) { edit() },
				NoFocus: true,
				Style: tableRowStyle(skillPathsTableColumns).Merge(core.Style{
					Padding: core.Symmetric(10, 8), Borders: core.Edges{Bottom: 1},
				}),
				StyleFunc: tableRowStyleTokens(cx),
				Children:  []core.Node{nameCell, installedCell, overflowCell, dirCell, actionCell},
			})
		}

		pathHeaderChildren := []core.Node{
			shared.SectionTitle("技能路径 · " + itoa(len(config.SkillPaths)) + " 项"),
		}
		if errDetail := state.SkillPathOverviewErr; errDetail != "" {
			pathHeaderChildren = append(pathHeaderChildren, shared.Tooltip{
				Text: errDetail,
				Trigger: core.View{TestID: "skill-path-overview-error", Label: "计数读取失败", Children: []core.Node{
					core.Text{Content: "计数读取失败", Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorDanger})},
				}},
			})
		}
		pathHeaderActions := []core.Node{
			ui.Button{Text: "新增技能路径", Variant: ui.ButtonPrimary, TestID: "skills-add-path", Disabled: func() bool { return vm.running.Get() }, OnPress: p.pathDialog.openCreate},
			refreshButton(vm, "skills-refresh"),
		}
		return core.View{
			TestID: "skills-paths-column",
			Style:  ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0), Gap: 6}),
			Children: []core.Node{
				core.View{
					TestID: "skills-paths-header",
					Style:  core.Style{Padding: core.Edges{Top: 4, Right: 4, Bottom: 2, Left: 4}},
					Children: []core.Node{core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, MinWidth: core.Pt(0)},
						Children: []core.Node{
							core.View{
								Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexGrow: 1, MinWidth: core.Pt(0)},
								Children: pathHeaderChildren,
							},
							core.View{
								TestID:   "skills-paths-actions",
								Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexShrink: core.NoShrink},
								Children: pathHeaderActions,
							},
						},
					}},
				},
				core.Scroll{
					TestID:   "skills-paths-scroll",
					Style:    ui.FillRest,
					Children: []core.Node{core.View{TestID: "skills-paths-table", Style: core.Style{MinWidth: core.Pt(0)}, Children: rows}},
				},
			},
		}
	})
}

func (p *skillsPanel) sourceForceUpdateButton(vm *workspaceVM, source domain.SkillSourceConfigView, idx int) core.Node {
	title := skillSourceRowTitle(source)
	return core.Dynamic(func(cx *core.Scope) core.Node {
		hasError := vm.skillSourceError(source.ID) != ""
		button := ui.Button{
			Text: "强制更新", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
			Label:  "强制更新：" + title,
			TestID: "source-force-update-" + itoa(idx),
			Busy:   func() bool { return vm.skillSourceBusy(source.ID) }, BusyLabel: "更新中...",
			Style:    core.Style{MinWidth: shared.BusyButtonMinWidth(ui.SizeSmall, "更新中...")},
			Disabled: func() bool { return vm.running.Get() || vm.skillSourcesBusy() },
			OnPress:  func() { vm.refreshSkillSource(source) },
		}
		if hasError {
			button.Variant = ui.ButtonOutline
			button.TextStyle = core.Style{Color: ui.ColorsOf(cx).Warn()}
		}
		wrapped := wrapWithActivityBorder(p.borderPhase, button, "source-force-update-border-"+itoa(idx),
			func() bool { return false },
			func() bool { return vm.skillSourceError(source.ID) != "" },
		)
		return shared.Tooltip{
			TextFunc:     func() string { return vm.skillSourceError(source.ID) },
			BubbleTestID: "source-force-update-error-" + itoa(idx),
			Trigger:      wrapped,
		}
	})
}

func (p *skillsPanel) sourcesSection(vm *workspaceVM) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		state := vm.state.Get()
		doc := state.Document
		if doc == nil || doc.Config == nil {
			return core.Group(nil)
		}
		config := doc.Config
		problems := configProblemsOf(doc)
		sourceProblems := problemsInKind(problems, domain.ConfigEntrySkillSource)
		visibleSources := p.visibleSources(state, p.searchDebounced.Get())

		rows := []core.Node{tableHeaderRow(cx, "skills-sources-table-header", skillSourcesTableColumns,
			[]string{"来源", "分支 / 上次拉取", "匹配规则", "操作"}, true)}
		for _, snapshotProblem := range sourceProblems {
			problem := snapshotProblem
			var onDelete func()
			if canDeleteConfigProblem(problem) {
				onDelete = func() {
					if vm.running.GetUntracked() || vm.skillSourcesBusyNow() {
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
			rows = append(rows, configProblemRow(problem, "", onDelete, func() bool { return vm.running.Get() || vm.skillSourcesBusy() }))
		}
		if len(visibleSources) == 0 && len(sourceProblems) == 0 {
			rows = append(rows, shared.EmptyState("当前没有匹配的来源。", ""))
		}
		for index, snapshotSource := range visibleSources {
			source := snapshotSource
			idx := index
			title := skillSourceRowTitle(source)
			titleButton := core.View{
				TestID: "source-card-edit-" + itoa(idx), Role: core.RoleButton, Label: "编辑来源：" + title,
				Disabled: func() bool { return vm.running.Get() || vm.skillSourcesBusy() },
				OnPress: func(core.PressEvent) {
					if vm.running.GetUntracked() || vm.skillSourcesBusyNow() {
						return
					}
					p.sourceEdit.openEdit(source)
				},
				Style: core.Style{Padding: core.Symmetric(1, 3), CornerRadius: ui.RadiusControl, MinWidth: core.Pt(0)},
				StyleFunc: func() core.Style {
					return core.Style{
						FocusVisible: ui.FocusRing(-2),
						Disabled:     ui.Dimmed(),
					}
				},
				Children: []core.Node{core.Text{
					Content: title, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeLabel.Merge(core.Style{FontWeight: ui.Semibold, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}).Merge(core.Style{Color: core.ColorText}),
				}},
			}
			titleNode := shared.Tooltip{
				Text: title, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Trigger: titleButton,
			}
			sourceCellChildren := []core.Node{titleNode}
			rowLabel := skillSourceRowLabel(source)
			if source.Description != nil && strings.TrimSpace(*source.Description) != "" && rowLabel != title {
				sourceCellChildren = append(sourceCellChildren, truncatedCodeLine(rowLabel, c.Muted))
			}
			sourceCell := core.View{
				TestID: "source-cell-" + itoa(idx), Style: core.Style{Gap: 2, MinWidth: core.Pt(0)},
				Children: sourceCellChildren,
			}
			var syncChildren []core.Node
			if source.Type == "git" {
				fetched := "尚未拉取"
				if source.LastFetchedAt != nil && *source.LastFetchedAt != 0 {
					fetched = shared.FormatTimestampValue(*source.LastFetchedAt)
				}
				branchText := "分支：" + sourceRefLabel(source)
				fetchedText := "上次拉取：" + fetched
				syncChildren = []core.Node{
					shared.Tooltip{
						Text: branchText, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
						Trigger: core.Text{
							Content: branchText, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCaption.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}).Merge(core.Style{Color: core.ColorTextMuted}),
						},
					},
					shared.Tooltip{
						Text: fetchedText, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
						Trigger: core.Text{
							Content: fetchedText, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCaption.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}).Merge(core.Style{Color: core.ColorTextMuted}),
						},
					},
				}
			} else {
				syncChildren = []core.Node{core.Text{
					Content: "本地来源", MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted}),
				}}
			}
			syncCell := core.View{
				TestID: "source-sync-" + itoa(idx), Style: core.Style{Direction: core.Column, Gap: 2, MinWidth: core.Pt(0)},
				Children: syncChildren,
			}
			ruleCell := core.View{
				TestID: "source-rules-" + itoa(idx), Style: core.Style{MinWidth: core.Pt(0)},
				Children: buildSourceRuleNodes(source),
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
			actionChildren := make([]core.Node, 0, 2)
			if source.Type == "git" {
				actionChildren = append(actionChildren, p.sourceForceUpdateButton(vm, source, idx))
			}
			actionChildren = append(actionChildren, manageNode)
			actionCell := core.View{
				TestID: "source-actions-" + itoa(idx),
				Style: core.Style{
					Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd,
					Gap: 6, MinWidth: core.Pt(0),
				},
				Children: actionChildren,
			}
			rows = append(rows, core.View{
				TestID: "source-card-" + itoa(idx),
				OnPress: func(core.PressEvent) {
					if vm.running.GetUntracked() || vm.skillSourcesBusyNow() {
						return
					}
					p.sourceEdit.openEdit(source)
				},
				NoFocus: true,
				Style: tableRowStyle(skillSourcesTableColumns).Merge(core.Style{
					Padding: core.Symmetric(10, 8), Borders: core.Edges{Bottom: 1},
				}),
				StyleFunc: tableRowStyleTokens(cx),
				Children:  []core.Node{sourceCell, syncCell, ruleCell, actionCell},
			})
		}

		return core.View{
			TestID: "skills-sources-column",
			Style:  ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0), Gap: 6}),
			Children: []core.Node{
				core.View{
					TestID: "skills-sources-header",
					Style:  core.Style{Padding: core.Edges{Top: 4, Right: 4, Bottom: 2, Left: 4}},
					Children: []core.Node{core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, MinWidth: core.Pt(0)},
						Children: []core.Node{
							core.View{
								Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexGrow: 1, MinWidth: core.Pt(0)},
								Children: []core.Node{shared.SectionTitle("技能来源 · " + itoa(len(visibleSources)) + " 项")},
							},
							core.View{
								TestID:   "skills-sources-actions",
								Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexShrink: core.NoShrink},
								Children: p.sourcesActions(),
							},
						},
					}},
				},
				core.Scroll{
					TestID:   "skills-sources-scroll",
					Style:    ui.FillRest,
					Children: []core.Node{core.View{TestID: "skills-sources-table", Style: core.Style{MinWidth: core.Pt(0)}, Children: rows}},
				},
			},
		}
	})
}

// buildSourceRuleNodes：匹配规则列改为纯文字展示，名称与路径匹配写在同一段
// 文本里（同一行起排，超宽自然换行），不再用 chips；都为空显示「匹配全部」。
func buildSourceRuleNodes(source domain.SkillSourceConfigView) []core.Node {
	namePatterns := source.IncludeNamePatterns
	pathPatterns := source.IncludePathPatterns
	if len(namePatterns) == 0 && len(pathPatterns) == 0 {
		return []core.Node{core.Text{Content: "匹配全部", Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})}}
	}
	parts := make([]string, 0, 2)
	if len(namePatterns) > 0 {
		parts = append(parts, "名称："+strings.Join(namePatterns, ", "))
	}
	if len(pathPatterns) > 0 {
		parts = append(parts, "路径："+strings.Join(pathPatterns, ", "))
	}
	return []core.Node{core.Text{
		Content: strings.Join(parts, "　"),
		Style:   ui.TypeCaption.Merge(core.Style{Color: core.ColorText}),
	}}
}
