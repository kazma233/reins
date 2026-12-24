package workspace

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

type mcpPanel struct {
	serverDialog *mcpServerDialog
	pathDialog   *mcpPathDialog
	syncDialog   *mcpSyncDialog
}

func newMcpPanel(cx *core.Scope, vm *workspaceVM) *mcpPanel {
	return &mcpPanel{
		serverDialog: newMcpServerDialog(cx, vm),
		pathDialog:   newMcpPathDialog(cx, vm),
		syncDialog:   newMcpSyncDialog(cx, vm),
	}
}

func (p *mcpPanel) actionNodes(vm *workspaceVM) []core.Node {
	actionDisabled := func() bool { return vm.running.Get() }
	return []core.Node{
		ui.Button{Text: "同步", Variant: ui.ButtonPrimary, TestID: "mcp-sync-open", Disabled: actionDisabled, OnPress: p.syncDialog.openDialog},
		ui.Button{Text: "新增 MCP 服务", Variant: ui.ButtonSecondary, TestID: "mcp-create-open", Disabled: actionDisabled, OnPress: p.serverDialog.openCreate},
		ui.Button{Text: "新增 MCP 路径", Variant: ui.ButtonSecondary, TestID: "mcp-path-create-open", Disabled: actionDisabled, OnPress: p.pathDialog.openCreate},
	}
}

func buildMcpPage(cx *core.Scope, vm *workspaceVM) (core.Node, core.Node) {
	panel := newMcpPanel(cx, vm)
	actions := append(panel.actionNodes(vm), refreshButton(vm, "mcp-refresh"))
	header := shared.PageHeader(
		"MCP",
		"集中管理 MCP 服务，同步弹窗把勾选的服务收敛进各条 MCP 路径的配置文件",
		pageActions("mcp-panel-actions", actions...),
	)
	return header, panel.render(cx, vm)
}

func (p *mcpPanel) render(cx *core.Scope, vm *workspaceVM) core.Node {
	loading := core.Show{
		When: func() bool { return vm.loading.Get() && vm.document() == nil },
		Then: func(*core.Scope) core.Node {
			return loadingNote("mcp-loading", "正在读取配置...")
		},
	}
	body := panelBody("mcp-panel-body",
		loadErrorBanner(vm),
		busyPill(vm),
		loading,
		documentProblemCards(vm),
		panelColumns(cx, vm, p),
	)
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

func panelColumns(cx *core.Scope, vm *workspaceVM, panel *mcpPanel) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		state := vm.state.Get()
		doc := state.Document
		if doc == nil || doc.Config == nil {
			return core.Group(nil)
		}
		config := doc.Config
		inspection := state.Inspection
		problems := configProblemsOf(doc)

		mcpProblems := problemsInKind(problems, domain.ConfigEntryMcp)
		mcpPathProblems := problemsInKind(problems, domain.ConfigEntryMcpPath)

		serverChildren := []core.Node{}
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
					panel.serverDialog.openDelete([]string{problemCopy.ID}, duplicate)
				}
			}
			serverChildren = append(serverChildren, configProblemCard(problemCopy, "", onDelete, func() bool { return vm.running.Get() }))
		}
		if len(config.Mcps) == 0 && len(mcpProblems) == 0 {
			serverChildren = append(serverChildren, shared.EmptyState("当前还没有 MCP 服务。", ""))
		}
		inspectionByName := map[string]*domain.McpInspection{}
		if inspection != nil {
			for i := range inspection.Mcps {
				inspectionByName[inspection.Mcps[i].Name] = &inspection.Mcps[i]
			}
		}
		for index, snapshot := range config.Mcps {
			mcp := snapshot
			idx := index
			headerChildren := []core.Node{shared.Tooltip{
				Text: mcp.Name, Style: core.Style{MinWidth: core.Pt(0)},
				Trigger: core.Text{
					Content: mcp.Name, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
					Style: ui.TypeTitle, StyleFunc: ui.Colored(c.Text),
				},
			}}
			if mcp.CreatedAt != nil && *mcp.CreatedAt != 0 {
				created := shared.FormatTimestamp(mcp.CreatedAt)
				headerChildren = append(headerChildren, shared.Muted("新增于 "+created))
			}
			summaryText := mcpSummary(mcp)
			detailChildren := []core.Node{
				shared.Tooltip{
					Text: summaryText, Style: core.Style{MinWidth: core.Pt(0)},
					Trigger: core.Text{
						Content: summaryText, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
						Style: ui.TypeBody, StyleFunc: ui.Colored(c.Muted),
					},
				},
			}
			if mcp.Homepage != nil && *mcp.Homepage != "" {
				detailChildren = append(detailChildren, truncatedCodeLine("主页 "+*mcp.Homepage, c.Muted))
			}
			if insp, ok := inspectionByName[mcp.Name]; ok && len(insp.Paths) > 0 {
				pills := []core.Node{core.Text{Content: "MCP 路径", Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)}}
				for _, snapPath := range insp.Paths {
					p := snapPath
					tone := shared.ToneNeutral
					switch p.State {
					case domain.PathStatePresent:
						tone = shared.ToneSuccess
					case domain.PathStateError:
						tone = shared.ToneDanger
					}
					pills = append(pills, shared.Tooltip{
						Text:    p.Detail,
						Trigger: shared.BadgeTestID(p.PathID, tone, "mcp-state-"+mcp.Name+"-"+p.PathID),
					})
				}
				detailChildren = append(detailChildren, shared.Toolbar(pills...))
			}
			serverChildren = append(serverChildren, itemCard(cx,
				"mcp-card-"+itoa(idx), "mcp-card-edit-"+mcp.Name, "编辑 MCP 服务："+mcp.Name,
				headerChildren, detailChildren, nil,
				func() bool { return vm.running.Get() },
				func() { panel.serverDialog.openEdit(mcp) },
			))
		}

		pathChildren := []core.Node{}
		for _, problem := range mcpPathProblems {
			problemCopy := problem
			var onDelete func()
			if canDeleteConfigProblem(problemCopy) {
				onDelete = func() {
					if vm.running.GetUntracked() {
						return
					}
					panel.pathDialog.openDelete(problemCopy.ID, problemCopy.Message, true)
				}
			}
			pathChildren = append(pathChildren, configProblemCard(problemCopy, "", onDelete, func() bool { return vm.running.Get() }))
		}
		if len(config.McpPaths) == 0 && len(mcpPathProblems) == 0 {
			pathChildren = append(pathChildren, shared.EmptyState("当前没有 MCP 路径。从预设（按工具预填）或自定义路径开始。", ""))
		}
		for index, snapshot := range config.McpPaths {
			path := snapshot
			idx := index
			headerChildren := []core.Node{shared.Tooltip{
				Text: path.Name, Style: core.Style{MinWidth: core.Pt(0)},
				Trigger: core.Text{
					Content: path.Name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
					Style: ui.TypeTitle, StyleFunc: ui.Colored(c.Text),
				},
			}}
			detailChildren := []core.Node{
				truncatedCodeLine("配置 "+path.ConfigPath, c.Muted),
			}
			if path.ConfigPrefix != "" {
				detailChildren = append(detailChildren, truncatedCodeLine("前缀 "+path.ConfigPrefix, c.Muted))
			}
			pathChildren = append(pathChildren, itemCard(cx,
				"mcp-path-card-"+itoa(idx), "mcp-path-card-edit-"+path.Name, "编辑 MCP 路径："+path.Name,
				headerChildren, detailChildren, nil,
				func() bool { return vm.running.Get() },
				func() { panel.pathDialog.openEdit(path) },
			))
		}

		return core.View{
			TestID: "mcp-columns",
			Style:  twoColumnStyle,
			Children: []core.Node{
				columnSection(
					"mcp-servers-column", "mcp-servers-header", "mcp-servers-scroll",
					[]core.Node{shared.SectionTitle("MCP 服务 · " + itoa(len(config.Mcps)) + " 项")},
					serverChildren,
				),
				columnSection(
					"mcp-paths-column", "mcp-paths-header", "mcp-paths-scroll",
					[]core.Node{shared.SectionTitle("MCP 路径 · " + itoa(len(config.McpPaths)) + " 项")},
					pathChildren,
				),
			},
		}
	})
}
