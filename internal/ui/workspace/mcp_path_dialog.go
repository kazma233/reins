package workspace

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/agents"
	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

type mcpPathDialog struct {
	cx  *core.Scope
	vm  *workspaceVM
	api API

	open         *core.Signal[bool]
	loading      *core.Signal[bool]
	originalName *core.Signal[string]
	name         *core.Signal[string]
	configPath   *core.Signal[string]
	configType   *core.Signal[string]
	configPrefix *core.Signal[string]
	errors       *core.Signal[fieldErrors]
	err          *core.Signal[string]

	presetsLoading *core.Signal[bool]
	presets        *core.Signal[[]domain.McpPathPreset]
	presetsErr     *core.Signal[string]
	presetsGuard   shared.Guard

	formatLoading *core.Signal[bool]
	formatInfos   *core.Signal[[]domain.McpFormatInfo]
	formatErr     *core.Signal[string]
	formatGuard   shared.Guard

	formatDescription *core.Signal[string]
	formatExamples    *core.Signal[[]domain.McpFormatExample]
	prefixRequired    *core.Signal[bool]

	composer *projectComposer

	deleteOpen          *core.Signal[bool]
	deletePathID        *core.Signal[string]
	deleteHasBlocked    *core.Signal[bool]
	deleteBlockedReason *core.Signal[string]
	deleteServerNames   *core.Signal[[]string]
	deleteErr           *core.Signal[string]
	deleteGuard         shared.Guard
}

func newMcpPathDialog(cx *core.Scope, vm *workspaceVM) *mcpPathDialog {
	return &mcpPathDialog{
		cx:                  cx,
		vm:                  vm,
		api:                 vm.api,
		open:                core.NewSignal(cx, false),
		loading:             core.NewSignal(cx, false),
		originalName:        core.NewSignal(cx, ""),
		name:                core.NewSignal(cx, ""),
		configPath:          core.NewSignal(cx, ""),
		configType:          core.NewSignal(cx, ""),
		configPrefix:        core.NewSignal(cx, ""),
		errors:              newAnySignal[fieldErrors](cx, fieldErrors{}),
		err:                 core.NewSignal(cx, ""),
		presetsLoading:      core.NewSignal(cx, false),
		presets:             newAnySignal[[]domain.McpPathPreset](cx, nil),
		presetsErr:          core.NewSignal(cx, ""),
		formatLoading:       core.NewSignal(cx, false),
		formatInfos:         newAnySignal[[]domain.McpFormatInfo](cx, nil),
		formatErr:           core.NewSignal(cx, ""),
		formatDescription:   core.NewSignal(cx, ""),
		formatExamples:      newAnySignal[[]domain.McpFormatExample](cx, nil),
		prefixRequired:      core.NewSignal(cx, false),
		composer:            newProjectComposer(cx, vm.api, "mcp"),
		deleteOpen:          core.NewSignal(cx, false),
		deletePathID:        core.NewSignal(cx, ""),
		deleteHasBlocked:    core.NewSignal(cx, false),
		deleteBlockedReason: core.NewSignal(cx, ""),
		deleteServerNames:   newAnySignal[[]string](cx, nil),
		deleteErr:           core.NewSignal(cx, ""),
	}
}

func (d *mcpPathDialog) busy() bool {
	return d.loading.Get() || d.vm.running.Get()
}

func (d *mcpPathDialog) resetForm() {
	d.presetsGuard.Invalidate()
	d.formatGuard.Invalidate()
	d.loading.Set(false)
	d.originalName.Set("")
	d.name.Set("")
	d.configPath.Set("")
	d.configType.Set("")
	d.configPrefix.Set("")
	d.errors.Set(fieldErrors{})
	d.err.Set("")
	d.presetsLoading.Set(false)
	d.presets.Set(nil)
	d.presetsErr.Set("")
	d.formatLoading.Set(false)
	d.formatInfos.Set(nil)
	d.formatErr.Set("")
	d.formatDescription.Set("")
	d.formatExamples.Set(nil)
	d.prefixRequired.Set(false)
	d.composer.reset()
}

func (d *mcpPathDialog) openCreate() {
	if d.vm.running.GetUntracked() {
		return
	}
	d.resetForm()
	d.open.Set(true)
	d.loadPresets()
	d.loadFormatInfos()
}

func (d *mcpPathDialog) openEdit(path domain.McpPathView) {
	if d.vm.running.GetUntracked() {
		return
	}
	d.resetForm()
	d.originalName.Set(path.Name)
	d.name.Set(path.Name)
	d.configPath.Set(path.ConfigPath)
	d.configPrefix.Set(path.ConfigPrefix)
	d.formatDescription.Set(path.MCPFormatDescription)
	d.formatExamples.Set(path.MCPFormatExamples)
	d.prefixRequired.Set(path.PrefixRequired)
	d.open.Set(true)
}

func (d *mcpPathDialog) close() {
	if d.busy() {
		return
	}
	d.resetForm()
	d.open.Set(false)
}

func (d *mcpPathDialog) loadPresets() {
	seq := d.presetsGuard.Next()
	d.presetsLoading.Set(true)
	d.presetsErr.Set("")
	api := d.api
	scopedAction(d.cx, func() ([]domain.McpPathPreset, error) {
		return api.GetMcpPathPresets()
	}, func(presets []domain.McpPathPreset, err error) {
		if !d.presetsGuard.Is(seq) {
			return
		}
		d.presetsLoading.Set(false)
		if err != nil {
			d.presets.Set(nil)
			d.presetsErr.Set(shared.ExtractErrorMessage(err, "读取预设失败。"))
			return
		}
		d.presets.Set(presets)
		d.presetsErr.Set("")
	})
}

func (d *mcpPathDialog) loadFormatInfos() {
	seq := d.formatGuard.Next()
	d.formatLoading.Set(true)
	d.formatErr.Set("")
	api := d.api
	scopedAction(d.cx, func() ([]domain.McpFormatInfo, error) {
		return api.GetMcpFormatInfos()
	}, func(infos []domain.McpFormatInfo, err error) {
		if !d.formatGuard.Is(seq) {
			return
		}
		d.formatLoading.Set(false)
		if err != nil {
			d.formatInfos.Set(nil)
			d.formatErr.Set(shared.ExtractErrorMessage(err, "读取配置格式失败。"))
			return
		}
		d.formatInfos.Set(infos)
		d.formatErr.Set("")
	})
}

func (d *mcpPathDialog) clearError(field string) {
	errors := d.errors.GetUntracked()
	if _, exists := errors[field]; !exists {
		return
	}
	next := fieldErrors{}
	for key, value := range errors {
		if key != field {
			next[key] = value
		}
	}
	d.errors.Set(next)
}

func (d *mcpPathDialog) setName(value string) {
	d.name.Set(value)
	d.clearError("name")
}

func (d *mcpPathDialog) setConfigPath(value string) {
	d.configPath.Set(value)
	d.clearError("configPath")
}

func (d *mcpPathDialog) setConfigPrefix(value string) {
	d.configPrefix.Set(value)
	d.clearError("configPrefix")
}

func (d *mcpPathDialog) applyPreset(name string) {
	for _, preset := range d.presets.GetUntracked() {
		if preset.Name == name {
			d.name.Set(preset.Name)
			d.configPath.Set(preset.ConfigPath)
			d.configType.Set(preset.ConfigType)
			d.configPrefix.Set(preset.ConfigPrefix)
			d.errors.Set(fieldErrors{})
			d.formatDescription.Set("")
			d.formatExamples.Set(nil)
			return
		}
	}
}

func (d *mcpPathDialog) applyProjectPreset(preset domain.ProjectPathPreset) {
	if preset.McpConfigPath == "" {
		return
	}
	existing := []string{}
	if doc := d.vm.state.GetUntracked().Document; doc != nil && doc.Config != nil {
		for _, path := range doc.Config.McpPaths {
			existing = append(existing, path.Name)
		}
	}
	d.name.Set(uniquePathName(preset.SuggestedName, existing))
	d.configPath.Set(preset.McpConfigPath)
	d.configType.Set(preset.McpConfigType)
	d.configPrefix.Set(preset.McpConfigPrefix)
	d.errors.Set(fieldErrors{})
	d.formatDescription.Set("")
	d.formatExamples.Set(nil)
}

func (d *mcpPathDialog) selectConfigType(configType string) {
	d.configType.Set(configType)
	d.clearError("configType")
	presets := d.presets.GetUntracked()
	var representative *domain.McpPathPreset
	for i := range presets {
		if presets[i].ConfigType == configType {
			representative = &presets[i]
			break
		}
	}
	currentPrefix := strings.TrimSpace(d.configPrefix.GetUntracked())
	belongsToOther := false
	if currentPrefix != "" {
		for _, preset := range presets {
			if preset.ConfigPrefix == currentPrefix && preset.ConfigPrefix != "" && preset.ConfigType != configType {
				belongsToOther = true
				break
			}
		}
	}
	if currentPrefix == "" || belongsToOther {
		nextPrefix := ""
		if representative != nil {
			nextPrefix = representative.ConfigPrefix
		}
		d.configPrefix.Set(nextPrefix)
		d.clearError("configPrefix")
	}
}

func (d *mcpPathDialog) pickConfigFile() {
	if d.busy() {
		return
	}
	current := strings.TrimSpace(d.configPath.GetUntracked())
	var currentPtr *string
	if current != "" {
		copied := current
		currentPtr = &copied
	}
	d.loading.Set(true)
	api := d.api
	scopedAction(d.cx, func() (*domain.WorkspaceSelection, error) {
		return api.SelectMcpPathConfigFile(currentPtr)
	}, func(selection *domain.WorkspaceSelection, err error) {
		d.loading.Set(false)
		if err != nil {
			d.err.Set(shared.ExtractErrorMessage(err, "选择 MCP 配置文件失败。"))
			return
		}
		if selection == nil || strings.TrimSpace(selection.WorkspaceDir) == "" {
			return
		}
		d.configPath.Set(selection.WorkspaceDir)
		d.clearError("configPath")
	})
}

func (d *mcpPathDialog) prefixRequiredForSubmit() bool {
	original := d.originalName.GetUntracked()
	if original != "" {
		return d.prefixRequired.GetUntracked()
	}
	configType := strings.TrimSpace(d.configType.GetUntracked())
	if configType == "" {
		return false
	}
	for _, info := range d.formatInfos.GetUntracked() {
		if info.ConfigType == configType {
			return info.PrefixRequired
		}
	}
	// 格式信息读取失败时仍要守住与后端一致的必填校验：当前清单里只有
	// dsh 按文件结构定位条目、允许空 prefix。
	return configType != string(agents.McpConfigDsh)
}

func (d *mcpPathDialog) submit() {
	if d.busy() {
		return
	}
	original := d.originalName.GetUntracked()
	name := d.name.GetUntracked()
	configPath := d.configPath.GetUntracked()
	configType := d.configType.GetUntracked()
	configPrefix := d.configPrefix.GetUntracked()
	var originalPtr *string
	if original != "" {
		originalPtr = &original
	}
	errors := buildMcpPathErrors(originalPtr, name, configPath, configType, configPrefix, d.prefixRequiredForSubmit())
	d.errors.Set(errors)
	if len(errors) > 0 {
		return
	}
	trimmedName := strings.TrimSpace(name)
	trimmedConfigPath := strings.TrimSpace(configPath)
	trimmedConfigType := strings.TrimSpace(configType)
	trimmedPrefix := strings.TrimSpace(configPrefix)
	isEdit := original != ""
	fallback := "添加 MCP 路径失败。"
	if isEdit {
		fallback = "更新 MCP 路径失败。"
	}
	api := d.api
	d.loading.Set(true)
	d.err.Set("")
	runAction(d.vm, d.cx, actionOptions[bool]{
		pageLock: true, reload: true, errorFallback: fallback,
		work: func() (bool, error) {
			if isEdit {
				_, err := api.UpdateMcpPath(original, trimmedName, trimmedConfigPath, trimmedPrefix)
				return true, err
			}
			_, err := api.CreateMcpPath(trimmedName, trimmedConfigPath, trimmedConfigType, trimmedPrefix)
			return true, err
		},
		onError: func(message string) {
			d.loading.Set(false)
			d.err.Set(message)
		},
		onSuccess: func(bool) {
			d.loading.Set(false)
			d.resetForm()
			d.open.Set(false)
		},
	})
}

func (d *mcpPathDialog) openDelete(pathID, blockedReason string, blocked bool) {
	d.deleteGuard.Invalidate()
	d.deleteErr.Set("")
	d.deletePathID.Set(pathID)
	d.deleteHasBlocked.Set(blocked)
	d.deleteBlockedReason.Set(blockedReason)
	d.deleteServerNames.Set(nil)
	d.deleteOpen.Set(true)
	if blocked {
		return
	}
	seq := d.deleteGuard.Next()
	api := d.api
	scopedAction(d.cx, func() (*domain.McpPathCleanupPreview, error) {
		return api.PreviewMcpPathCleanup(pathID)
	}, func(preview *domain.McpPathCleanupPreview, err error) {
		if !d.deleteGuard.Is(seq) {
			return
		}
		if err != nil {
			d.deleteErr.Set(shared.ExtractErrorMessage(err, "读取清理预演失败。"))
			return
		}
		names := []string{}
		if preview != nil && preview.ServerNames != nil {
			names = preview.ServerNames
		}
		d.deleteServerNames.Set(names)
	})
}

func (d *mcpPathDialog) closeDelete() {
	if d.vm.running.GetUntracked() {
		return
	}
	d.deleteGuard.Invalidate()
	d.deleteOpen.Set(false)
	d.deletePathID.Set("")
	d.deleteHasBlocked.Set(false)
	d.deleteBlockedReason.Set("")
	d.deleteServerNames.Set(nil)
	d.deleteErr.Set("")
}

func (d *mcpPathDialog) deleteFromEdit() {
	if d.busy() {
		return
	}
	original := d.originalName.GetUntracked()
	if original == "" {
		return
	}
	d.resetForm()
	d.open.Set(false)
	d.openDelete(original, "", false)
}

func (d *mcpPathDialog) confirmDelete() {
	if d.vm.running.GetUntracked() {
		return
	}
	pathID := d.deletePathID.GetUntracked()
	if pathID == "" {
		d.closeDelete()
		return
	}
	cleanup := !d.deleteHasBlocked.GetUntracked()
	d.deleteErr.Set("")
	api := d.api
	runAction(d.vm, d.cx, actionOptions[bool]{
		pageLock: true, reload: true, errorFallback: "删除 MCP 路径失败。",
		work: func() (bool, error) {
			_, err := api.DeleteMcpPath(pathID, cleanup)
			return true, err
		},
		onError: func(message string) { d.deleteErr.Set(message) },
		onSuccess: func(bool) {
			d.deleteGuard.Invalidate()
			d.deleteOpen.Set(false)
			d.deletePathID.Set("")
			d.deleteHasBlocked.Set(false)
			d.deleteBlockedReason.Set("")
			d.deleteServerNames.Set(nil)
			d.deleteErr.Set("")
		},
	})
}

func (d *mcpPathDialog) deleteDescription() string {
	if d.deleteHasBlocked.Get() {
		return "这条路径解析不了，无法确定该清理哪个配置文件（" + d.deleteBlockedReason.Get() + "）删除只移除登记，不会改动任何配置文件。"
	}
	names := d.deleteServerNames.Get()
	if len(names) > 0 {
		return "将一并移除写入该路径的条目：" + strings.Join(names, "、")
	}
	return "该路径里没有 Reins 写入的条目，删除只移除登记。"
}

// mcpFormatExamplesView puts each sample in its own code well so the example
// label, text, and serialized body read as distinct layers instead of a wall
// of muted prose.
func mcpFormatExamplesView(cx *core.Scope, examples []domain.McpFormatExample) core.Node {
	c := ui.ColorsOf(cx)
	rows := make([]core.Node, 0, len(examples))
	for index, snapshot := range examples {
		item := snapshot
		idx := index
		rows = append(rows, core.View{
			TestID: "mcp-path-format-example-" + itoa(idx),
			Style:  core.Style{Gap: 4, MinWidth: core.Pt(0)},
			Children: []core.Node{
				core.Text{Content: item.Label, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)},
				core.View{
					TestID: "mcp-path-format-example-code-" + itoa(idx),
					Style: core.Style{
						Padding: core.All(10), CornerRadius: ui.RadiusInset,
						BorderWidth: 1, BorderCurve: core.BorderCurveContinuous,
						MinWidth: core.Pt(0),
					},
					StyleFunc: func() core.Style {
						colors := ui.ColorsOf(cx)
						return core.Style{Background: colors.Surface(), BorderColor: colors.Line()}
					},
					Children: []core.Node{core.Text{
						Content:    item.Body,
						Style:      ui.TypeCode.Merge(core.Style{MinWidth: core.Pt(0)}),
						StyleFunc:  ui.Colored(ui.ColorsOf(cx).Code),
						Selectable: core.SelectableOn,
					}},
				},
			},
		})
	}
	return core.View{TestID: "mcp-path-format-examples", Style: core.Style{Gap: 8, MinWidth: core.Pt(0)}, Children: rows}
}

func (d *mcpPathDialog) node() core.Node {
	errorOf := func(field string) func() string {
		return func() string { return d.errors.Get()[field] }
	}
	activeInfos := func() []domain.McpFormatInfo {
		return d.formatInfos.Get()
	}
	presetsSection := core.Dynamic(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		if d.presetsLoading.Get() {
			return loadingNote("mcp-path-presets-loading", "正在读取预设...")
		}
		if d.presetsErr.Get() != "" {
			return shared.LoadErrorBox(func() string { return d.presetsErr.Get() }, d.presetsLoading.Get, "重试", d.loadPresets, "mcp-path-presets-error")
		}
		presets := d.presets.Get()
		buttons := make([]core.Node, 0, len(presets))
		for _, preset := range presets {
			item := preset
			buttons = append(buttons, shared.Tooltip{Text: item.ConfigPath, Trigger: ui.Button{
				Text: item.Name, Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
				TestID:  "mcp-path-preset-" + item.Name,
				OnPress: func() { d.applyPreset(item.Name) },
			}})
		}
		return shared.Stack(
			core.Text{Content: "工具预设", Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)},
			shared.Toolbar(buttons...),
		)
	})
	formatSection := core.Dynamic(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		labelRow := ui.HStack{Gap: 6, Children: []core.Node{
			core.Text{Content: "配置格式 *", Style: ui.TypeLabel, StyleFunc: ui.Colored(c.Text)},
			shared.InfoTip("配置文件的条目形态由格式决定；创建后不可更换；示例按该格式的约定前缀生成。"),
		}}
		typeError := shared.FieldErrorFunc(errorOf("configType"), "mcp-path-type-error")
		if d.formatLoading.Get() {
			return shared.Stack(labelRow, loadingNote("mcp-path-formats-loading", "正在读取配置格式..."))
		}
		if d.formatErr.Get() != "" {
			return shared.Stack(labelRow, shared.LoadErrorBox(func() string { return d.formatErr.Get() }, d.formatLoading.Get, "重试", d.loadFormatInfos, "mcp-path-formats-error"))
		}
		infos := activeInfos()
		selected := d.configType.Get()
		buttons := make([]core.Node, 0, len(infos))
		var active *domain.McpFormatInfo
		for i := range infos {
			info := infos[i]
			configType := info.ConfigType
			if selected == configType {
				copy := info
				active = &copy
			}
			buttons = append(buttons, shared.Tooltip{Text: info.Description, Trigger: choiceChip(
				"mcp-path-format-"+configType,
				configType,
				func() bool { return d.configType.Get() == configType },
				d.busy,
				func() { d.selectConfigType(configType) },
			)})
		}
		panelChildren := []core.Node{choiceGroup("配置格式", buttons...)}
		if active != nil {
			if active.Description != "" || len(active.FormatExamples) > 0 {
				panelChildren = append(panelChildren, shared.Divider())
			}
			if active.Description != "" {
				panelChildren = append(panelChildren, shared.Body(active.Description))
			}
			if len(active.FormatExamples) > 0 {
				panelChildren = append(panelChildren, mcpFormatExamplesView(cx, active.FormatExamples))
			}
		}
		return shared.Stack(
			labelRow,
			typeError,
			shared.Inset(shared.InsetProps{
				TestID: "mcp-path-format-panel", Gap: 8,
				Children: panelChildren,
			}),
		)
	})
	detailFields := []core.Node{
		shared.Field(shared.FieldProps{
			Label: "名称 *", Tip: "这条 MCP 路径的显示名。", TestID: "mcp-path-name",
			Value: d.name.Get, OnChange: d.setName, Error: errorOf("name"), Disabled: d.busy,
		}),
		shared.Field(shared.FieldProps{
			Label: "MCP 配置文件 *", Tip: "MCP 条目写进这个配置文件。", TestID: "mcp-path-config",
			Value: d.configPath.Get, OnChange: d.setConfigPath, Error: errorOf("configPath"), Disabled: d.busy,
		}),
		shared.ToolbarRow(
			ui.Button{Text: "选择配置", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "mcp-path-pick-config", Disabled: d.busy, OnPress: d.pickConfigFile},
			shared.Spacer(),
		),
		core.Show{When: func() bool { return d.originalName.Get() == "" }, Then: func(*core.Scope) core.Node {
			return formatSection
		}},
		core.Show{When: func() bool { return d.originalName.Get() != "" }, Then: func(*core.Scope) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				desc := d.formatDescription.Get()
				if desc == "" {
					return core.Group(nil)
				}
				c := ui.ColorsOf(cx)
				children := []core.Node{
					core.Text{Content: "MCP 配置格式", Style: ui.TypeLabel, StyleFunc: ui.Colored(c.Text)},
					shared.Body(desc),
				}
				if examples := d.formatExamples.Get(); len(examples) > 0 {
					children = append(children, mcpFormatExamplesView(cx, examples))
				}
				return shared.Inset(shared.InsetProps{
					TestID: "mcp-path-format-info", Gap: 8, Children: children,
				})
			})
		}},
		shared.Field(shared.FieldProps{
			Label:  "configPrefix",
			Tip:    "写入配置文件的节点路径。部分格式（按文件结构定位条目）没有前缀概念，留空即可；预设回填的值是该工具的固定约定。",
			TestID: "mcp-path-prefix", Value: d.configPrefix.Get, OnChange: d.setConfigPrefix,
			Error: errorOf("configPrefix"), Disabled: d.busy,
		}),
	}
	body := []core.Node{
		shared.FieldErrorFunc(func() string { return d.err.Get() }, "mcp-path-dialog-error"),
		core.Show{When: func() bool { return d.originalName.Get() == "" }, Then: func(*core.Scope) core.Node {
			return shared.StackGap(10,
				quickFillHeader(),
				presetsSection,
				projectComposerView(d.composer, d.applyProjectPreset, "mcp-path"),
				shared.Divider(),
			)
		}},
		shared.FormGroup(shared.FormGroupProps{
			Title: "路径详情", TestID: "mcp-path-detail-group", Children: detailFields,
		}),
	}
	formDialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.open.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.close()
			}
		},
		TestID:      "mcp-path-dialog",
		CloseTestID: "mcp-path-close",
		Width:       shared.DialogWidthMedium,
		Busy:        d.busy,
		Eyebrow:     "MCP 路径",
		TitleFunc: func() string {
			if d.originalName.Get() != "" {
				return "修改 MCP 路径"
			}
			return "新增 MCP 路径"
		},
		Body: body,
		Footer: []core.Node{
			core.Show{When: func() bool { return d.originalName.Get() != "" }, Then: func(*core.Scope) core.Node {
				return ui.Button{Text: "删除 MCP 路径", Variant: ui.ButtonDanger, TestID: "mcp-path-delete", Disabled: d.busy, OnPress: d.deleteFromEdit}
			}},
			shared.Spacer(),
			ui.Button{
				TextFunc: func() string {
					if d.originalName.Get() != "" {
						return "保存"
					}
					return "添加"
				},
				Variant: ui.ButtonPrimary, TestID: "mcp-path-submit",
				Busy: func() bool { return d.loading.Get() }, Disabled: d.busy, OnPress: d.submit,
			},
		},
	})
	deleteDialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.deleteOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.closeDelete()
			}
		},
		TestID:          "mcp-path-delete-dialog",
		Width:           shared.DialogWidthNarrow,
		Role:            core.RoleAlertDialog,
		Eyebrow:         "MCP 路径",
		TitleFunc:       func() string { return "删除 MCP 路径: " + d.deletePathID.Get() },
		DescriptionFunc: d.deleteDescription,
		Busy:            func() bool { return d.vm.running.Get() },
		Body: []core.Node{
			shared.FieldErrorFunc(func() string { return d.deleteErr.Get() }, "mcp-path-delete-dialog-error"),
		},
		Footer: confirmFooter(func() bool { return d.vm.running.Get() }, true, func() string {
			if d.vm.running.Get() {
				return "删除中..."
			}
			return "确认删除"
		}, d.closeDelete, d.confirmDelete),
	})
	return core.Group{formDialog, deleteDialog}
}
