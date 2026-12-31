package workspace

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

const (
	mcpServersTableColumns = "minmax(180px, 1.4fr) 88px minmax(240px, 2.4fr)"
	mcpPathsTableColumns   = "minmax(160px, 1.1fr) minmax(220px, 1.8fr) minmax(120px, 0.8fr) minmax(280px, 2.4fr)"
)

type mcpPanel struct {
	cx           *core.Scope
	vm           *workspaceVM
	serverDialog *mcpServerDialog
	pathDialog   *mcpPathDialog
	syncDialog   *mcpSyncDialog
}

func newMcpPanel(cx *core.Scope, vm *workspaceVM) *mcpPanel {
	return &mcpPanel{
		cx:           cx,
		vm:           vm,
		serverDialog: newMcpServerDialog(cx, vm),
		pathDialog:   newMcpPathDialog(cx, vm),
		syncDialog:   newMcpSyncDialog(cx, vm),
	}
}

func (p *mcpPanel) homeHeader(vm *workspaceVM) core.Node {
	return shared.PageHeader(
		"MCP",
		"集中管理 MCP 服务，同步弹窗把勾选的服务收敛进各条 MCP 路径的配置文件",
		pageActions("mcp-panel-actions",
			ui.Button{
				Text: "同步已存在路径", Variant: ui.ButtonSecondary, TestID: "mcp-sync-detected",
				Disabled: func() bool { return vm.running.Get() },
				OnPress:  p.syncDetectedPaths,
			},
			ui.Button{
				Text: "管理 MCP 服务", Variant: ui.ButtonSecondary, TestID: "mcp-open-servers",
				Disabled: func() bool { return vm.running.Get() },
				OnPress:  func() { vm.mcpServersOpen.Set(true) },
			},
		),
	)
}

func (p *mcpPanel) syncDetectedPaths() {
	runAction(p.vm, p.cx, actionOptions[*domain.DetectedPathSyncResult]{
		pageLock: true, reload: true, errorFallback: "同步已存在 MCP 路径失败。",
		work: func() (*domain.DetectedPathSyncResult, error) {
			return p.vm.api.SyncDetectedMcpPaths()
		},
		onError: func(message string, _ error) {
			p.vm.notifier.Error("mcp-sync-detected-error", message)
		},
	})
}

func (p *mcpPanel) serversHeader(vm *workspaceVM) core.Node {
	return shared.PageHeaderWithBack(
		shared.BackButton("返回 MCP", "mcp-servers-back", func() { vm.mcpServersOpen.Set(false) }),
		"MCP 服务",
		"管理 MCP 服务的传输方式、命令或地址与写入情况",
	)
}

func (p *mcpPanel) serversActions(vm *workspaceVM) []core.Node {
	return []core.Node{
		ui.Button{Text: "新增 MCP 服务", Variant: ui.ButtonPrimary, TestID: "mcp-create-open", Disabled: func() bool { return vm.running.Get() }, OnPress: p.serverDialog.openCreate},
		refreshButton(vm, "mcp-refresh"),
	}
}

func buildMcpPage(cx *core.Scope, vm *workspaceVM) (core.Node, core.Node) {
	panel := newMcpPanel(cx, vm)
	header := core.Dynamic(func(cx *core.Scope) core.Node {
		if vm.mcpServersOpen.Get() {
			return panel.serversHeader(vm)
		}
		return panel.homeHeader(vm)
	})
	return header, panel.render(cx, vm)
}

func (p *mcpPanel) render(cx *core.Scope, vm *workspaceVM) core.Node {
	body := core.Dynamic(func(cx *core.Scope) core.Node {
		loading := core.Show{
			When: func() bool { return vm.loading.Get() && vm.document() == nil },
			Then: func(*core.Scope) core.Node {
				return loadingNote("mcp-loading", "正在读取配置...")
			},
		}
		if vm.mcpServersOpen.Get() {
			return core.View{
				TestID: "mcp-servers-page",
				Style:  ui.FillRest,
				Children: []core.Node{panelBody("mcp-servers-panel-body",
					loadErrorBanner(vm),
					loading,
					documentProblemCards(vm),
					p.serversSection(cx, vm),
				)},
			}
		}
		return panelBody("mcp-panel-body",
			loadErrorBanner(vm),
			loading,
			documentProblemCards(vm),
			p.pathsSection(cx, vm),
		)
	})
	return core.View{
		TestID: "mcp-panel",
		Style:  ui.FillRest,
		Children: []core.Node{
			body,
			p.serverDialog.node(),
			p.pathDialog.node(),
			p.syncDialog.node(),
		},
	}
}

func (p *mcpPanel) pathsSection(cx *core.Scope, vm *workspaceVM) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		state := vm.state.Get()
		doc := state.Document
		if doc == nil || doc.Config == nil {
			return core.Group(nil)
		}
		config := doc.Config
		problems := configProblemsOf(doc)
		mcpPathProblems := problemsInKind(problems, domain.ConfigEntryMcpPath)
		inspectionByPath := mcpPathInspectionByID(state.Inspection)

		rows := []core.Node{tableHeaderRow(cx, "mcp-paths-table-header", mcpPathsTableColumns,
			[]string{"名称", "配置文件", "前缀", "MCP"}, false)}
		for _, problem := range mcpPathProblems {
			problemCopy := problem
			var onDelete func()
			if canDeleteConfigProblem(problemCopy) {
				onDelete = func() {
					if vm.running.GetUntracked() {
						return
					}
					p.pathDialog.openDelete(problemCopy.ID, problemCopy.ID)
				}
			}
			rows = append(rows, configProblemRow(problemCopy, "", onDelete, func() bool { return vm.running.Get() }))
		}
		if len(config.McpPaths) == 0 && len(mcpPathProblems) == 0 {
			rows = append(rows, shared.EmptyState("当前没有 MCP 路径。从预设（按工具预填）或自定义路径开始。", ""))
		}
		for index, snapshot := range config.McpPaths {
			path := snapshot
			idx := index
			pathID := path.ID
			editLabel := "编辑 MCP 路径：" + path.Name
			edit := func() {
				if vm.running.GetUntracked() {
					return
				}
				p.pathDialog.openEdit(path)
			}
			titleButton := core.View{
				TestID: "mcp-path-card-edit-" + pathID, Role: core.RoleButton, Label: editLabel,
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
			nameChildren := []core.Node{titleNode}
			if path.Agent != "" {
				// 工具图标紧跟路径名之后（不占右上角浮层），名称截断时图标仍可见。
				icon := shared.AgentIcon(path.Agent, 16)
				nameChildren = append(nameChildren, core.View{
					TestID:   "mcp-path-agent-icon-" + pathID,
					Style:    core.Style{FlexShrink: core.NoShrink},
					Children: []core.Node{icon},
				})
			}
			nameCell := core.View{
				TestID:   "mcp-path-name-" + itoa(idx),
				Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, MinWidth: core.Pt(0)},
				Children: nameChildren,
			}
			configCell := core.View{
				TestID: "mcp-path-config-" + itoa(idx), Style: core.Style{MinWidth: core.Pt(0)},
				Children: []core.Node{shared.Tooltip{
					Text:  path.ConfigPath,
					Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
					Trigger: core.Text{
						Content: path.ConfigPath, MaxLines: 2, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}).Merge(core.Style{Color: core.ColorTextMuted}),
					},
				}},
			}
			prefixCell := core.View{
				TestID: "mcp-path-prefix-" + itoa(idx), Style: core.Style{MinWidth: core.Pt(0)},
			}
			if path.ConfigPrefix != "" {
				prefixCell.Children = []core.Node{truncatedCodeLine(path.ConfigPrefix, c.Muted)}
			} else {
				prefixCell.Children = []core.Node{emptyCell("mcp-path-prefix-empty-" + itoa(idx))}
			}
			mcpCell := core.View{
				TestID: "mcp-path-mcp-" + itoa(idx), Style: core.Style{MinWidth: core.Pt(0)},
			}
			if groups := mcpPathGroups(inspectionByPath, pathID, idx); len(groups) > 0 {
				mcpCell.Children = []core.Node{core.View{
					Style:    core.Style{Direction: core.Column, Gap: 4, MinWidth: core.Pt(0)},
					Children: groups,
				}}
			} else {
				mcpCell.Children = []core.Node{emptyCell("mcp-path-mcp-empty-" + itoa(idx))}
			}
			rows = append(rows, core.View{
				TestID:  "mcp-path-card-" + itoa(idx),
				OnPress: func(core.PressEvent) { edit() },
				NoFocus: true,
				Style: tableRowStyle(mcpPathsTableColumns).Merge(core.Style{
					Padding: core.Symmetric(10, 8), Borders: core.Edges{Bottom: 1},
				}),
				StyleFunc: tableRowStyleTokens(cx),
				Children:  []core.Node{nameCell, configCell, prefixCell, mcpCell},
			})
		}

		actionDisabled := func() bool { return vm.running.Get() }
		pathHeaderActions := []core.Node{
			ui.Button{Text: "同步", Variant: ui.ButtonPrimary, TestID: "mcp-sync-open", Disabled: actionDisabled, OnPress: p.syncDialog.openDialog},
			ui.Button{Text: "新增 MCP 路径", Variant: ui.ButtonSecondary, TestID: "mcp-path-create-open", Disabled: actionDisabled, OnPress: p.pathDialog.openCreate},
			refreshButton(vm, "mcp-refresh"),
		}
		return core.View{
			TestID: "mcp-paths-column",
			Style:  ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0), Gap: 6}),
			Children: []core.Node{
				core.View{
					TestID: "mcp-paths-header",
					Style:  core.Style{Padding: core.Edges{Top: 4, Right: 4, Bottom: 2, Left: 4}},
					Children: []core.Node{core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, MinWidth: core.Pt(0)},
						Children: []core.Node{
							core.View{
								Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexGrow: 1, MinWidth: core.Pt(0)},
								Children: []core.Node{shared.SectionTitle("MCP 路径 · " + itoa(len(config.McpPaths)) + " 项")},
							},
							core.View{
								TestID:   "mcp-paths-actions",
								Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexShrink: core.NoShrink},
								Children: pathHeaderActions,
							},
						},
					}},
				},
				core.Scroll{
					TestID:   "mcp-paths-scroll",
					Style:    ui.FillRest,
					Children: []core.Node{core.View{TestID: "mcp-paths-table", Style: core.Style{MinWidth: core.Pt(0)}, Children: rows}},
				},
			},
		}
	})
}

func (p *mcpPanel) serversSection(cx *core.Scope, vm *workspaceVM) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		state := vm.state.Get()
		doc := state.Document
		if doc == nil || doc.Config == nil {
			return core.Group(nil)
		}
		config := doc.Config
		problems := configProblemsOf(doc)
		mcpProblems := problemsInKind(problems, domain.ConfigEntryMcp)

		rows := []core.Node{tableHeaderRow(cx, "mcp-servers-table-header", mcpServersTableColumns,
			[]string{"服务", "传输", "摘要"}, false)}
		for _, problem := range mcpProblems {
			problemCopy := problem
			duplicate := false
			for _, mcp := range config.Mcps {
				if mcp.Name == problemCopy.ID {
					duplicate = true
					break
				}
			}
			var onDelete func()
			if canDeleteConfigProblem(problemCopy) {
				onDelete = func() {
					if vm.running.GetUntracked() {
						return
					}
					p.serverDialog.openDelete([]string{problemCopy.ID}, duplicate)
				}
			}
			rows = append(rows, configProblemRow(problemCopy, "", onDelete, func() bool { return vm.running.Get() }))
		}
		if len(config.Mcps) == 0 && len(mcpProblems) == 0 {
			rows = append(rows, shared.EmptyState("当前还没有 MCP 服务。", ""))
		}
		for index, snapshot := range config.Mcps {
			mcp := snapshot
			idx := index
			editLabel := "编辑 MCP 服务：" + mcp.Name
			edit := func() {
				if vm.running.GetUntracked() {
					return
				}
				p.serverDialog.openEdit(mcp)
			}
			titleButton := core.View{
				TestID: "mcp-card-edit-" + mcp.Name, Role: core.RoleButton, Label: editLabel,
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
					Content: mcp.Name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeLabel.Merge(core.Style{FontWeight: ui.Semibold, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}).Merge(core.Style{Color: core.ColorText}),
				}},
			}
			nameChildren := []core.Node{shared.Tooltip{
				Text: mcp.Name, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Trigger: titleButton,
			}}
			if mcp.CreatedAt != nil && *mcp.CreatedAt != 0 {
				created := shared.FormatTimestamp(mcp.CreatedAt)
				nameChildren = append(nameChildren, shared.Muted("新增于 "+created))
			}
			nameCell := core.View{
				TestID: "mcp-cell-" + itoa(idx), Style: core.Style{Gap: 2, MinWidth: core.Pt(0)},
				Children: nameChildren,
			}
			transportLabel := "stdio"
			switch mcp.Transport {
			case domain.TransportHTTP:
				transportLabel = "HTTP"
			case domain.TransportSSE:
				transportLabel = "SSE"
			}
			transportCell := core.View{
				TestID: "mcp-transport-" + itoa(idx), Style: core.Style{MinWidth: core.Pt(0)},
				Children: []core.Node{core.Text{
					Content: transportLabel, MaxLines: 1, Style: ui.TypeCode.Merge(core.Style{Color: core.ColorTextMuted}),
				}},
			}
			summaryText := mcpSummary(mcp)
			summaryChildren := []core.Node{truncatedCodeLine(summaryText, c.Muted)}
			if mcp.Homepage != nil && *mcp.Homepage != "" {
				summaryChildren = append(summaryChildren, truncatedCodeLine("主页 "+*mcp.Homepage, c.Muted))
			}
			summaryCell := core.View{
				TestID: "mcp-summary-" + itoa(idx), Style: core.Style{Gap: 2, MinWidth: core.Pt(0)},
				Children: summaryChildren,
			}
			rows = append(rows, core.View{
				TestID:  "mcp-card-" + itoa(idx),
				OnPress: func(core.PressEvent) { edit() },
				NoFocus: true,
				Style: tableRowStyle(mcpServersTableColumns).Merge(core.Style{
					Padding: core.Symmetric(10, 8), Borders: core.Edges{Bottom: 1},
				}),
				StyleFunc: tableRowStyleTokens(cx),
				Children:  []core.Node{nameCell, transportCell, summaryCell},
			})
		}

		return core.View{
			TestID: "mcp-servers-column",
			Style:  ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0), Gap: 6}),
			Children: []core.Node{
				core.View{
					TestID: "mcp-servers-header",
					Style:  core.Style{Padding: core.Edges{Top: 4, Right: 4, Bottom: 2, Left: 4}},
					Children: []core.Node{core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, MinWidth: core.Pt(0)},
						Children: []core.Node{
							core.View{
								Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexGrow: 1, MinWidth: core.Pt(0)},
								Children: []core.Node{shared.SectionTitle("MCP 服务 · " + itoa(len(config.Mcps)) + " 项")},
							},
							core.View{
								TestID:   "mcp-servers-actions",
								Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexShrink: core.NoShrink},
								Children: p.serversActions(vm),
							},
						},
					}},
				},
				core.Scroll{
					TestID:   "mcp-servers-scroll",
					Style:    ui.FillRest,
					Children: []core.Node{core.View{TestID: "mcp-servers-table", Style: core.Style{MinWidth: core.Pt(0)}, Children: rows}},
				},
			},
		}
	})
}

// mcpPathGroups 构建路径行的 MCP 列：只展示配置文件里已存在的条目。
// 登记的命中显示为绿色，配置文件里存在但不在登记的显示为白色中性；
// 读取失败整条路径单独提示；未关联的登记 server 不展示。
func mcpPathGroups(byPath map[string]domain.McpPathInspection, pathID string, idx int) []core.Node {
	inspection, ok := byPath[pathID]
	if !ok {
		return nil
	}
	if inspection.State == domain.PathStateError {
		return []core.Node{shared.Tooltip{
			Text: inspection.Detail,
			Trigger: core.View{
				TestID: "mcp-path-failed-" + itoa(idx),
				Style:  core.Style{Direction: core.Row, AlignItems: core.AlignCenter, MinWidth: core.Pt(0)},
				Children: []core.Node{core.Text{
					Content: "读取失败", Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorDanger}),
				}},
			},
		}}
	}
	if len(inspection.Entries) == 0 {
		return nil
	}
	pills := make([]core.Node, 0, len(inspection.Entries))
	for _, entry := range inspection.Entries {
		testID := "mcp-state-" + entry.Name + "-" + pathID
		tone := shared.ToneSuccess
		if !entry.Managed {
			testID = "mcp-state-unmanaged-" + entry.Name + "-" + pathID
			tone = shared.ToneNeutral
		}
		pills = append(pills, shared.Tooltip{
			Text:    entry.Detail,
			Trigger: shared.BadgeTestID(entry.Name, tone, testID),
		})
	}
	return []core.Node{core.View{
		TestID:   "mcp-path-entries-" + itoa(idx),
		Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap, Gap: 4, MinWidth: core.Pt(0)},
		Children: pills,
	}}
}

func mcpPathInspectionByID(inspection *domain.WorkspaceInspection) map[string]domain.McpPathInspection {
	byPath := map[string]domain.McpPathInspection{}
	if inspection == nil {
		return byPath
	}
	for _, path := range inspection.McpPaths {
		byPath[path.PathID] = path
	}
	return byPath
}
