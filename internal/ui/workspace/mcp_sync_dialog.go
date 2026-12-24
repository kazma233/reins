package workspace

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

type mcpSyncDialog struct {
	cx  *core.Scope
	vm  *workspaceVM
	api API

	open    *core.Signal[bool]
	loading *core.Signal[bool]

	checked      *core.Signal[mcpCheckedCells]
	resultText   *core.Signal[string]
	resultFailed *core.Signal[bool]
	cellOutcomes *core.Signal[mcpCellOutcomeMap]

	confirmOpen          *core.Signal[bool]
	confirmErr           *core.Signal[string]
	confirmItems         *core.Signal[[]domain.McpSyncPreviewItem]
	confirmFailedCreates *core.Signal[[]domain.McpSyncPreviewItem]
	confirmPending       *core.Signal[[]domain.McpSyncCell]
	confirmWarnings      *core.Signal[[]string]
	previewWarnings      []string
}

func newMcpSyncDialog(cx *core.Scope, vm *workspaceVM) *mcpSyncDialog {
	return &mcpSyncDialog{
		cx:                   cx,
		vm:                   vm,
		api:                  vm.api,
		open:                 core.NewSignal(cx, false),
		loading:              core.NewSignal(cx, false),
		checked:              newAnySignal[mcpCheckedCells](cx, mcpCheckedCells{}),
		resultText:           core.NewSignal(cx, ""),
		resultFailed:         core.NewSignal(cx, false),
		cellOutcomes:         newAnySignal[mcpCellOutcomeMap](cx, mcpCellOutcomeMap{}),
		confirmOpen:          core.NewSignal(cx, false),
		confirmErr:           core.NewSignal(cx, ""),
		confirmItems:         newAnySignal[[]domain.McpSyncPreviewItem](cx, nil),
		confirmFailedCreates: newAnySignal[[]domain.McpSyncPreviewItem](cx, nil),
		confirmPending:       newAnySignal[[]domain.McpSyncCell](cx, nil),
		confirmWarnings:      newAnySignal[[]string](cx, nil),
	}
}

func (d *mcpSyncDialog) matrix() mcpMatrix {
	state := d.vm.state.Get()
	var doc *domain.WorkspaceConfigDocument
	var inspection *domain.WorkspaceInspection
	if state != nil {
		doc = state.Document
		inspection = state.Inspection
	}
	return newMcpMatrix(doc, inspection)
}

func (d *mcpSyncDialog) busy() bool {
	return d.loading.Get() || d.confirmOpen.Get() || d.vm.running.Get()
}

func (d *mcpSyncDialog) dialogBusy() bool {
	return d.busy()
}

func (d *mcpSyncDialog) confirmBusy() bool {
	return d.loading.Get() || d.vm.running.Get()
}

func (d *mcpSyncDialog) openDialog() {
	if d.vm.running.GetUntracked() {
		return
	}
	mat := d.matrix()
	d.loading.Set(false)
	d.resultText.Set("")
	d.resultFailed.Set(false)
	d.cellOutcomes.Set(mcpCellOutcomeMap{})
	d.previewWarnings = nil
	d.closeConfirm()
	d.checked.Set(defaultCheckedCells(mat.Servers, mat.Paths, mat.States))
	d.open.Set(true)
}

func (d *mcpSyncDialog) close() {
	if d.dialogBusy() {
		return
	}
	d.loading.Set(false)
	d.closeConfirm()
	d.open.Set(false)
}

func (d *mcpSyncDialog) closeConfirm() {
	if d.loading.GetUntracked() {
		return
	}
	d.confirmOpen.Set(false)
	d.confirmErr.Set("")
	d.confirmItems.Set(nil)
	d.confirmFailedCreates.Set(nil)
	d.confirmPending.Set(nil)
	d.confirmWarnings.Set(nil)
}

func (d *mcpSyncDialog) toggleCell(serverName, pathID string) {
	checked := d.checked.GetUntracked()
	if !d.matrix().selectable(serverName, pathID) {
		return
	}
	d.checked.Set(toggleCell(checked, serverName, pathID))
}

func (d *mcpSyncDialog) toggleCells(cells []domain.McpSyncCell) {
	checked := d.checked.GetUntracked()
	d.checked.Set(setCellsToggle(checked, cells))
}

func (d *mcpSyncDialog) collectedExecutableCells() []domain.McpSyncCell {
	mat := d.matrix()
	cells := collectCheckedCells(d.checked.GetUntracked())
	out := make([]domain.McpSyncCell, 0, len(cells))
	for _, cell := range cells {
		if mat.selectable(cell.ServerName, cell.PathID) {
			out = append(out, cell)
		}
	}
	return out
}

func (d *mcpSyncDialog) startSync() {
	if d.loading.GetUntracked() || d.confirmOpen.GetUntracked() {
		return
	}
	mat := d.matrix()
	if len(mat.Servers) == 0 || len(mat.Paths) == 0 {
		return
	}
	cells := d.collectedExecutableCells()
	d.loading.Set(true)
	d.resultText.Set("")
	d.resultFailed.Set(false)
	d.cellOutcomes.Set(mcpCellOutcomeMap{})
	d.previewWarnings = nil
	api := d.api
	scopedAction(d.cx, func() (*domain.McpSyncPreview, error) {
		return api.PreviewMcpSync(domain.McpSyncInput{Cells: cells})
	}, func(preview *domain.McpSyncPreview, err error) {
		if err != nil {
			d.loading.Set(false)
			d.resultText.Set(shared.ExtractErrorMessage(err, "预演同步失败。"))
			d.resultFailed.Set(true)
			d.cellOutcomes.Set(mcpCellOutcomeMap{})
			return
		}
		items := []domain.McpSyncPreviewItem{}
		failedCreates := []domain.McpSyncPreviewItem{}
		warnings := []string{}
		if preview != nil {
			if preview.Items != nil {
				items = preview.Items
			}
			if preview.FailedCreates != nil {
				failedCreates = preview.FailedCreates
			}
			if preview.Warnings != nil {
				warnings = preview.Warnings
			}
		}
		d.previewWarnings = append([]string(nil), warnings...)
		if len(warnings) > 0 {
			d.resultText.Set(strings.Join(warnings, "\n"))
			d.resultFailed.Set(true)
		}
		excluded := make([]domain.McpSyncCell, 0, len(failedCreates))
		for _, item := range failedCreates {
			excluded = append(excluded, domain.McpSyncCell{ServerName: item.ServerName, PathID: item.PathID})
		}
		executable := excludeCells(cells, excluded)
		if len(items) == 0 {
			d.execute(executable, failedCreates, false)
			return
		}
		d.loading.Set(false)
		d.confirmErr.Set("")
		d.confirmItems.Set(items)
		d.confirmFailedCreates.Set(failedCreates)
		d.confirmPending.Set(executable)
		d.confirmWarnings.Set(warnings)
		d.confirmOpen.Set(true)
	})
}

func (d *mcpSyncDialog) execute(pending []domain.McpSyncCell, failedCreates []domain.McpSyncPreviewItem, fromConfirm bool) {
	d.loading.Set(true)
	if fromConfirm {
		d.confirmErr.Set("")
	}
	api := d.api
	scopedAction(d.cx, func() (*domain.McpSyncResult, error) {
		return api.SyncMcpsToPaths(domain.McpSyncInput{Cells: pending})
	}, func(result *domain.McpSyncResult, err error) {
		if err != nil {
			d.loading.Set(false)
			if fromConfirm {
				d.confirmErr.Set(shared.ExtractErrorMessage(err, "同步失败。"))
			} else {
				d.resultText.Set(shared.ExtractErrorMessage(err, "同步失败。"))
				d.resultFailed.Set(true)
				d.cellOutcomes.Set(mcpCellOutcomeMap{})
			}
			return
		}
		warnings := []string{}
		if result != nil {
			warnings = append(warnings, result.Warnings...)
		}
		merged := append([]string(nil), d.previewWarnings...)
		for _, warning := range warnings {
			found := false
			for _, existing := range merged {
				if existing == warning {
					found = true
					break
				}
			}
			if !found {
				merged = append(merged, warning)
			}
		}
		if len(merged) > 0 {
			d.resultText.Set(strings.Join(merged, "\n"))
			d.resultFailed.Set(true)
		} else {
			d.resultText.Set("")
			d.resultFailed.Set(false)
		}
		var failed []domain.McpSyncItem
		if result != nil {
			failed = result.Failed
		}
		d.cellOutcomes.Set(buildMcpFailureOutcomes(failed, failedCreates))
		// 同步完成后确认弹窗收起，同步弹窗本身保持打开，勾选不重置。
		d.confirmOpen.Set(false)
		d.confirmErr.Set("")
		d.confirmItems.Set(nil)
		d.confirmFailedCreates.Set(nil)
		d.confirmPending.Set(nil)
		d.confirmWarnings.Set(nil)
		d.vm.reload(d.vm.cx, true, func() {
			d.loading.Set(false)
		})
	})
}

func (d *mcpSyncDialog) confirmSync() {
	if d.loading.GetUntracked() || !d.confirmOpen.GetUntracked() {
		return
	}
	pending := d.confirmPending.GetUntracked()
	if pending == nil {
		pending = []domain.McpSyncCell{}
	}
	failedCreates := d.confirmFailedCreates.GetUntracked()
	d.execute(pending, failedCreates, true)
}

func (d *mcpSyncDialog) node() core.Node {
	body := core.Dynamic(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		state := d.vm.state.Get()
		mat := newMcpMatrix(state.Document, state.Inspection)
		if len(mat.Servers) == 0 {
			return shared.Muted("还没有登记 MCP 服务。先「新增 MCP 服务」再回来同步。")
		}
		if len(mat.Paths) == 0 {
			return shared.Muted("还没有登记 MCP 路径。先「新增 MCP 路径」再回来同步。")
		}
		outcomes := d.cellOutcomes.Get()
		hint := "勾选就是期望状态：每条路径收敛到该列勾选——勾选写入/刷新，取消勾选已装条目会在同步时移除。默认已装全勾（纯刷新）；读取失败的路径整列禁用。"
		const pathColWidth core.Points = 120
		const rowHeaderWidth core.Points = 150
		cellStyle := func(state string, hasOutcome bool) func() core.Style {
			return func() core.Style {
				style := core.Style{Width: core.Pt(pathColWidth), MinHeight: core.Pt(38), Padding: core.Symmetric(4, 6), BorderWidth: 1, BorderColor: c.Border(), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4}
				if hasOutcome {
					style.BorderColor = c.Danger()
					style.Background = ui.TintsOf(cx).Danger()
				} else if state == "present" {
					style.Background = ui.TintsOf(cx).Up()
				} else if state == "error" {
					style.Background = ui.TintsOf(cx).Danger()
				}
				return style
			}
		}
		cellNode := func(server domain.McpConfigView, path domain.McpPathView) core.Node {
			stateEntry := mat.cellState(server.Name, path.Name)
			state := ""
			if stateEntry != nil {
				state = string(stateEntry.State)
			}
			outcome, hasOutcome := outcomes[mcpCellKey(server.Name, path.Name)]
			selectable := mat.selectable(server.Name, path.Name)
			children := []core.Node{}
			if selectable {
				checkbox := ui.Checkbox{
					Checked:  func() bool { return isCellChecked(d.checked.Get(), server.Name, path.Name) },
					Disabled: d.busy,
					OnChange: func(bool) { d.toggleCell(server.Name, path.Name) },
					Label:    "切换 " + server.Name + " → " + path.Name,
					TestID:   "mcp-sync-check-" + server.Name + "-" + path.Name,
				}
				if stateEntry != nil && stateEntry.Detail != "" {
					children = append(children, shared.Tooltip{
						Text: stateEntry.Detail, Trigger: checkbox,
						TestID:       "mcp-sync-cell-detail-" + server.Name + "-" + path.Name,
						BubbleTestID: "mcp-sync-cell-detail-bubble-" + server.Name + "-" + path.Name,
					})
				} else {
					children = append(children, checkbox)
				}
			} else {
				reason := cellDisabledReason(server.Transport, path.SSEUnsupported, stateEntry)
				children = append(children, shared.Tooltip{Text: reason, Trigger: core.View{
					TestID: "mcp-sync-blocked-" + server.Name + "-" + path.Name, Label: reason,
					Children: []core.Node{paddedStack(0, 0, 6, core.Text{Content: "—", Style: ui.TypeBody, StyleFunc: ui.Colored(c.Faint)})},
				}})
			}
			if hasOutcome {
				children = append(children, shared.Tooltip{Text: outcome.Detail, Trigger: core.View{
					TestID: "mcp-sync-cell-outcome-" + server.Name + "-" + path.Name,
					Role:   core.RoleStatus, Label: outcome.Label + "：" + outcome.Detail,
					Style: fillStackStyle(0), Children: []core.Node{
						core.Text{Content: outcome.Label, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Danger)},
					},
				}})
			}
			return core.View{TestID: "mcp-sync-cell-" + server.Name + "-" + path.Name, StyleFunc: cellStyle(state, hasOutcome), Children: children}
		}
		cornerCheck := ui.Checkbox{
			Checked:       func() bool { return mat.isGroupChecked(mat.allSelectableCells(), d.checked.Get()) },
			Indeterminate: func() bool { return mat.isGroupIndeterminate(mat.allSelectableCells(), d.checked.Get()) },
			Disabled:      d.busy,
			OnChange:      func(bool) { d.toggleCells(mat.allSelectableCells()) },
			Label:         "全选所有可选格子",
			TestID:        "mcp-sync-all-toggle",
		}
		headerCellStyle := func(width core.Points) core.Style {
			return core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, Padding: core.Symmetric(4, 6), BorderWidth: 1, Width: core.Pt(width)}
		}
		rowHeaderStyle := headerCellStyle(rowHeaderWidth)
		pathHeaderStyle := headerCellStyle(pathColWidth)
		headerStyleFunc := func() core.Style {
			return core.Style{BorderColor: c.Border()}
		}
		headerCells := []core.Node{
			core.View{Style: rowHeaderStyle, StyleFunc: headerStyleFunc, Children: []core.Node{
				core.View{Style: core.Style{FlexShrink: core.NoShrink}, Children: []core.Node{cornerCheck}},
				core.Text{
					Content: "服务 \\ 路径", MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
					Style:     ui.TypeCaption.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
					StyleFunc: ui.Colored(c.Text),
				},
			}},
		}
		for _, path := range mat.Paths {
			pathCopy := path
			headerCells = append(headerCells, shared.Tooltip{Text: pathCopy.Name + "\n" + mcpPathTooltip(pathCopy), Trigger: core.View{
				TestID: "mcp-sync-col-header-" + pathCopy.Name,
				Style:  pathHeaderStyle, StyleFunc: headerStyleFunc,
				Children: []core.Node{
					core.View{Style: core.Style{FlexShrink: core.NoShrink}, Children: []core.Node{
						ui.Checkbox{
							Checked: func() bool {
								cellsForCol := make([]domain.McpSyncCell, 0)
								for _, server := range mat.Servers {
									if mat.selectable(server.Name, pathCopy.Name) {
										cellsForCol = append(cellsForCol, domain.McpSyncCell{ServerName: server.Name, PathID: pathCopy.Name})
									}
								}
								return mat.isGroupChecked(cellsForCol, d.checked.Get())
							},
							Indeterminate: func() bool {
								cellsForCol := make([]domain.McpSyncCell, 0)
								for _, server := range mat.Servers {
									if mat.selectable(server.Name, pathCopy.Name) {
										cellsForCol = append(cellsForCol, domain.McpSyncCell{ServerName: server.Name, PathID: pathCopy.Name})
									}
								}
								return mat.isGroupIndeterminate(cellsForCol, d.checked.Get())
							},
							Disabled: d.busy,
							OnChange: func(bool) {
								cellsForCol := make([]domain.McpSyncCell, 0)
								for _, server := range mat.Servers {
									if mat.selectable(server.Name, pathCopy.Name) {
										cellsForCol = append(cellsForCol, domain.McpSyncCell{ServerName: server.Name, PathID: pathCopy.Name})
									}
								}
								d.toggleCells(cellsForCol)
							},
							Label:  "切换路径 " + pathCopy.Name,
							TestID: "mcp-sync-col-toggle-" + pathCopy.Name,
						},
					}},
					core.Text{
						Content: pathCopy.Name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
						Style:     ui.TypeCaption.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
						StyleFunc: ui.Colored(c.Text),
					},
				},
			}})
		}
		matrixRow := func(children ...core.Node) core.Node {
			return core.View{Style: core.Style{Direction: core.Row}, Children: children}
		}
		rows := []core.Node{
			matrixRow(headerCells...),
		}
		for _, server := range mat.Servers {
			serverCopy := server
			rowCellsForServer := make([]domain.McpSyncCell, 0, len(mat.Paths))
			for _, path := range mat.Paths {
				if mat.selectable(serverCopy.Name, path.Name) {
					rowCellsForServer = append(rowCellsForServer, domain.McpSyncCell{ServerName: serverCopy.Name, PathID: path.Name})
				}
			}
			rowChildren := []core.Node{
				shared.Tooltip{Text: serverCopy.Name + " · " + formatMcpTransport(serverCopy.Transport), Trigger: core.View{
					TestID: "mcp-sync-row-header-" + serverCopy.Name,
					Style:  rowHeaderStyle, StyleFunc: headerStyleFunc,
					Children: []core.Node{
						core.View{Style: core.Style{FlexShrink: core.NoShrink}, Children: []core.Node{
							ui.Checkbox{
								Checked:       func() bool { return mat.isGroupChecked(rowCellsForServer, d.checked.Get()) },
								Indeterminate: func() bool { return mat.isGroupIndeterminate(rowCellsForServer, d.checked.Get()) },
								Disabled:      d.busy,
								OnChange: func(bool) {
									cellsForRow := make([]domain.McpSyncCell, 0)
									for _, path := range mat.Paths {
										if mat.selectable(serverCopy.Name, path.Name) {
											cellsForRow = append(cellsForRow, domain.McpSyncCell{ServerName: serverCopy.Name, PathID: path.Name})
										}
									}
									d.toggleCells(cellsForRow)
								},
								Label:  "切换服务 " + serverCopy.Name,
								TestID: "mcp-sync-row-toggle-" + serverCopy.Name,
							},
						}},
						core.Text{
							Content: serverCopy.Name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
							Style:     ui.TypeCaption.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
							StyleFunc: ui.Colored(c.Text),
						},
					},
				}},
			}
			for _, path := range mat.Paths {
				rowChildren = append(rowChildren, cellNode(serverCopy, path))
			}
			rows = append(rows, matrixRow(rowChildren...))
		}
		matrix := core.Scroll{
			TestID:     "mcp-sync-matrix-scroll",
			Horizontal: true,
			Style:      core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			Children: []core.Node{
				core.View{TestID: "mcp-sync-matrix", Style: core.Style{AlignSelf: core.AlignStart}, Children: rows},
			},
		}
		return shared.StackGap(10,
			shared.Muted(hint),
			matrix,
			core.Func(func(cx *core.Scope) core.Node {
				return core.Text{ContentFunc: func() string { return "已勾选 " + itoa(countCheckedCells(d.checked.Get())) + " 格" }, Style: ui.TypeCaption, StyleFunc: ui.Colored(ui.ColorsOf(cx).Muted)}
			}),
		)
	})
	footer := []core.Node{
		core.Dynamic(func(cx *core.Scope) core.Node {
			text := d.resultText.Get()
			if text == "" {
				return core.Group(nil)
			}
			c := ui.ColorsOf(cx)
			if d.resultFailed.Get() {
				return core.Text{TestID: "mcp-sync-result", Role: core.RoleStatus, Content: text, Style: truncatingCaptionStyle, StyleFunc: ui.Colored(c.Danger)}
			}
			return core.Text{TestID: "mcp-sync-result", Role: core.RoleStatus, Content: text, Style: truncatingCaptionStyle, StyleFunc: ui.Colored(c.Muted)}
		}),
		shared.Spacer(),
		ui.Button{
			TextFunc: func() string {
				if d.loading.Get() {
					return "同步中..."
				}
				return "开始同步"
			},
			Variant: ui.ButtonPrimary, TestID: "mcp-sync-start",
			Busy: func() bool { return d.loading.Get() },
			Disabled: func() bool {
				if d.busy() {
					return true
				}
				mat := d.matrix()
				return len(mat.Servers) == 0 || len(mat.Paths) == 0
			},
			OnPress: d.startSync,
		},
	}
	formDialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.open.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.close()
			}
		},
		TestID:      "mcp-sync-dialog",
		CloseTestID: "mcp-sync-close",
		Width:       shared.DialogWidthWide,
		Busy:        d.dialogBusy,
		Eyebrow:     "MCP 同步",
		Title:       "同步 MCP 服务到 MCP 路径",
		Body:        []core.Node{body},
		Footer:      footer,
	})
	confirmDialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.confirmOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.closeConfirm()
			}
		},
		TestID:      "mcp-sync-confirm-dialog",
		Width:       shared.DialogWidthNarrow,
		Role:        core.RoleAlertDialog,
		Eyebrow:     "MCP 同步",
		Title:       "确认同步",
		Description: "勾选集合就是期望状态：确认后按清单收敛，未列出的已装条目只做刷新。未勾选的已装条目将移除。",
		Busy:        d.confirmBusy,
		Body: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				c := ui.ColorsOf(cx)
				items := d.confirmItems.Get()
				failedCreates := d.confirmFailedCreates.Get()
				warnings := d.confirmWarnings.Get()
				creates := make([]domain.McpSyncPreviewItem, 0)
				removes := make([]domain.McpSyncPreviewItem, 0)
				for _, item := range items {
					if item.Action == domain.McpSyncActionCreate {
						creates = append(creates, item)
					} else if item.Action == domain.McpSyncActionRemove {
						removes = append(removes, item)
					}
				}
				nodes := []core.Node{}
				if len(creates) > 0 {
					nodes = append(nodes, core.Text{Content: "将写入 " + itoa(len(creates)) + " 项", Style: ui.TypeLabel, StyleFunc: ui.Colored(c.Text)})
					for _, item := range creates {
						entry := item
						content := ""
						if entry.Content != nil {
							content = *entry.Content
						}
						line := entry.ServerName + " → " + entry.PathID
						open := core.NewSignal(cx, false)
						nodes = append(nodes, withTestID("mcp-sync-confirm-create", shared.StackGap(2,
							shared.ToolbarRow(
								fillStack(0, shared.Tooltip{Text: line, Trigger: core.Text{
									Content: line, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
									Style: ui.TypeLabel, StyleFunc: ui.Colored(c.Text),
								}}),
								shared.Spacer(),
								ui.Button{
									TextFunc: func() string {
										if open.Get() {
											return "收起写入内容"
										}
										return "写入内容"
									},
									Variant: ui.ButtonGhost, Size: ui.SizeSmall, OnPress: func() { open.Set(!open.GetUntracked()) },
								},
							),
							core.Show{When: func() bool { return open.Get() }, Then: func(cx *core.Scope) core.Node {
								return core.Text{Content: content, Style: ui.TypeCode, StyleFunc: ui.Colored(ui.ColorsOf(cx).Code)}
							}},
						)))
					}
				}
				if len(removes) > 0 {
					nodes = append(nodes, core.Text{Content: "将移除 " + itoa(len(removes)) + " 项", Style: ui.TypeLabel, StyleFunc: ui.Colored(c.Text)})
					for _, item := range removes {
						entry := item
						line := entry.ServerName + " → " + entry.PathID
						nodes = append(nodes, shared.Tooltip{Text: line, Trigger: core.Text{
							Content: line, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
							Style: ui.TypeBody, StyleFunc: ui.Colored(c.Text),
						}})
					}
				}
				if len(failedCreates) > 0 {
					nodes = append(nodes, core.Text{Content: "无法写入 " + itoa(len(failedCreates)) + " 项（已跳过）", Style: ui.TypeLabel, StyleFunc: ui.Colored(c.Danger)})
					for _, item := range failedCreates {
						entry := item
						line := entry.ServerName + " → " + entry.PathID
						nodes = append(nodes, shared.StackGap(2,
							shared.Tooltip{Text: line, Trigger: core.Text{
								Content: line, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
								Style: ui.TypeBody, StyleFunc: ui.Colored(c.Text),
							}},
							core.Text{Content: entry.Detail, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Danger)},
						))
					}
				}
				if len(warnings) > 0 {
					nodes = append(nodes, core.Text{Content: "预演提示", Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)})
					for _, warning := range warnings {
						text := warning
						nodes = append(nodes, core.Func(func(cx *core.Scope) core.Node {
							return core.Text{Content: text, Style: ui.TypeCaption, StyleFunc: ui.Colored(ui.ColorsOf(cx).Muted)}
						}))
					}
				}
				return shared.Stack(nodes...)
			}),
			shared.FieldErrorFunc(func() string { return d.confirmErr.Get() }, "mcp-sync-confirm-dialog-error"),
		},
		Footer: confirmFooter(d.confirmBusy, false, func() string {
			if d.loading.Get() {
				return "同步中..."
			}
			return "确认同步"
		}, d.closeConfirm, d.confirmSync),
	})
	return core.Group{formDialog, confirmDialog}
}
