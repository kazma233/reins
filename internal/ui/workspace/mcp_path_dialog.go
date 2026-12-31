package workspace

import (
	stderrors "errors"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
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
	agent        *core.Signal[string]
	configPath   *core.Signal[string]
	configType   *core.Signal[string]
	configPrefix *core.Signal[string]
	errors       *core.Signal[fieldErrors]

	presetsLoading  *core.Signal[bool]
	presets         *core.Signal[[]domain.McpPathPreset]
	presetsGuard    shared.Guard
	selectedTool    *core.Signal[string]
	selectedProfile *core.Signal[string]
	profileOpen     *core.Signal[bool]

	formatLoading *core.Signal[bool]
	formatInfos   *core.Signal[[]domain.McpFormatInfo]
	formatGuard   shared.Guard

	formatDescription *core.Signal[string]
	formatExamples    *core.Signal[[]domain.McpFormatExample]
	prefixRequired    *core.Signal[bool]

	composer *projectComposer

	deleteOpen     *core.Signal[bool]
	deletePathID   *core.Signal[string]
	deleteOpenPath *core.Signal[string]
}

func newMcpPathDialog(cx *core.Scope, vm *workspaceVM) *mcpPathDialog {
	d := &mcpPathDialog{
		cx:                cx,
		vm:                vm,
		api:               vm.api,
		open:              core.NewSignal(cx, false),
		loading:           core.NewSignal(cx, false),
		originalName:      core.NewSignal(cx, ""),
		name:              core.NewSignal(cx, ""),
		agent:             core.NewSignal(cx, ""),
		configPath:        core.NewSignal(cx, ""),
		configType:        core.NewSignal(cx, ""),
		configPrefix:      core.NewSignal(cx, ""),
		errors:            newAnySignal[fieldErrors](cx, fieldErrors{}),
		presetsLoading:    core.NewSignal(cx, false),
		presets:           newAnySignal[[]domain.McpPathPreset](cx, nil),
		selectedTool:      core.NewSignal(cx, ""),
		selectedProfile:   core.NewSignal(cx, ""),
		profileOpen:       core.NewSignal(cx, false),
		formatLoading:     core.NewSignal(cx, false),
		formatInfos:       newAnySignal[[]domain.McpFormatInfo](cx, nil),
		formatDescription: core.NewSignal(cx, ""),
		formatExamples:    newAnySignal[[]domain.McpFormatExample](cx, nil),
		prefixRequired:    core.NewSignal(cx, false),
		composer:          newProjectComposer(cx, vm.api, "mcp", vm.notifier),
		deleteOpen:        core.NewSignal(cx, false),
		deletePathID:      core.NewSignal(cx, ""),
		deleteOpenPath:    core.NewSignal(cx, ""),
	}
	d.composer.onLoaded = d.onProjectLoaded
	d.composer.onCleared = d.onProjectCleared
	return d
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
	d.agent.Set("")
	d.configPath.Set("")
	d.configType.Set("")
	d.configPrefix.Set("")
	d.errors.Set(fieldErrors{})
	d.presetsLoading.Set(false)
	d.presets.Set(nil)
	d.selectedTool.Set("")
	d.selectedProfile.Set("")
	d.profileOpen.Set(false)
	d.formatLoading.Set(false)
	d.formatInfos.Set(nil)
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
	d.originalName.Set(path.ID)
	d.name.Set(path.Name)
	d.agent.Set(path.Agent)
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
			d.vm.notifier.Error("mcp-path-presets-error", shared.ExtractErrorMessage(err, "读取预设失败。"))
			return
		}
		d.vm.notifier.Dismiss("mcp-path-presets-error")
		d.presets.Set(presets)
	})
}

func (d *mcpPathDialog) loadFormatInfos() {
	seq := d.formatGuard.Next()
	d.formatLoading.Set(true)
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
			d.vm.notifier.Error("mcp-path-formats-error", shared.ExtractErrorMessage(err, "读取配置格式失败。"))
			return
		}
		d.vm.notifier.Dismiss("mcp-path-formats-error")
		d.formatInfos.Set(infos)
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

// mcpPresetsFor：某工具的全局 MCP 预设列表（profile 维度工具为多个 profile）。
func mcpPresetsFor(presets []domain.McpPathPreset, agentKey string) []domain.McpPathPreset {
	out := make([]domain.McpPathPreset, 0)
	for _, preset := range presets {
		if preset.AgentKey == agentKey {
			out = append(out, preset)
		}
	}
	return out
}

// mcpFirstPresetFor：某工具的首个全局 MCP 预设。
func mcpFirstPresetFor(presets []domain.McpPathPreset, agentKey string) *domain.McpPathPreset {
	for i := range presets {
		if presets[i].AgentKey == agentKey {
			item := presets[i]
			return &item
		}
	}
	return nil
}

func toolHasProfiles(spec *agents.AgentSpec) bool {
	return spec != nil && spec.Global.Profiles != nil
}

func mcpToolSupportsProject(agentKey string) bool {
	spec := agents.SpecByKey(agentKey)
	return spec != nil && spec.Project != nil && strings.TrimSpace(spec.Project.McpConfigPath) != ""
}

func (d *mcpPathDialog) applyGlobalPreset(agentKey string, preset domain.McpPathPreset) {
	d.selectedTool.Set(agentKey)
	if toolHasProfiles(agents.SpecByKey(agentKey)) {
		d.selectedProfile.Set(preset.Name)
	} else {
		d.selectedProfile.Set("")
	}
	// 全局工具预设只做回填，不绑定工具（agent 为空），字段仍可编辑。
	d.agent.Set("")
	d.name.Set(preset.Name)
	d.configPath.Set(preset.ConfigPath)
	d.configType.Set(preset.ConfigType)
	d.configPrefix.Set(preset.ConfigPrefix)
	d.errors.Set(fieldErrors{})
	d.formatDescription.Set("")
	d.formatExamples.Set(nil)
	d.profileOpen.Set(false)
}

func (d *mcpPathDialog) applyProjectPreset(preset domain.ProjectPathPreset) {
	if preset.McpConfigPath == "" {
		return
	}
	// 选定工具后该 MCP 路径绑定工具：名称固定为项目目录名。
	d.selectedTool.Set(preset.AgentKey)
	d.selectedProfile.Set("")
	d.agent.Set(preset.AgentKey)
	d.name.Set(preset.FolderName)
	d.configPath.Set(preset.McpConfigPath)
	d.configType.Set(preset.McpConfigType)
	d.configPrefix.Set(preset.McpConfigPrefix)
	d.errors.Set(fieldErrors{})
	d.formatDescription.Set("")
	d.formatExamples.Set(nil)
	d.profileOpen.Set(false)
}

// selectTool：项目目录为空时回填全局预设（profile 维度工具通过浮动面板
// 选择 profile）；已选项目目录时按项目级路径回填并绑定工具，不支持项目级
// 的工具置灰。
func (d *mcpPathDialog) selectTool(agentKey string) {
	if d.busy() {
		return
	}
	if d.composer.active() {
		if !mcpToolSupportsProject(agentKey) {
			return
		}
		d.selectedTool.Set(agentKey)
		d.selectedProfile.Set("")
		d.composer.applyAgent(agentKey, d.applyProjectPreset)
		return
	}
	if toolHasProfiles(agents.SpecByKey(agentKey)) {
		return
	}
	preset := mcpFirstPresetFor(d.presets.GetUntracked(), agentKey)
	if preset == nil {
		return
	}
	d.applyGlobalPreset(agentKey, *preset)
}

func (d *mcpPathDialog) selectProfile(agentKey, name string) {
	for _, preset := range mcpPresetsFor(d.presets.GetUntracked(), agentKey) {
		if preset.Name == name {
			d.applyGlobalPreset(agentKey, preset)
			return
		}
	}
}

func (d *mcpPathDialog) onProjectLoaded(root string, presets []domain.ProjectPathPreset) {
	d.profileOpen.Set(false)
	key := d.selectedTool.GetUntracked()
	if key == "" {
		return
	}
	if !mcpToolSupportsProject(key) {
		return
	}
	for _, preset := range presets {
		if preset.AgentKey == key && preset.McpConfigPath != "" {
			d.applyProjectPreset(preset)
			return
		}
	}
	d.vm.notifier.Error("mcp-path-project-error", "该工具没有可用的项目内路径。")
}

func (d *mcpPathDialog) onProjectCleared() {
	profile := d.selectedProfile.GetUntracked()
	d.agent.Set("")
	key := d.selectedTool.GetUntracked()
	if key == "" {
		return
	}
	if toolHasProfiles(agents.SpecByKey(key)) {
		profiles := mcpPresetsFor(d.presets.GetUntracked(), key)
		if len(profiles) == 0 {
			d.selectedTool.Set("")
			d.selectedProfile.Set("")
			return
		}
		chosen := profiles[0]
		for _, preset := range profiles {
			if preset.Name == profile {
				chosen = preset
				break
			}
		}
		d.applyGlobalPreset(key, chosen)
		return
	}
	if preset := mcpFirstPresetFor(d.presets.GetUntracked(), key); preset != nil {
		d.applyGlobalPreset(key, *preset)
	} else {
		d.selectedTool.Set("")
		d.selectedProfile.Set("")
	}
}

// projectBlockedReason：当前选中的全局工具不支持项目级 MCP 时，项目目录选择
// 被禁用（与工具选择双向互斥）。
func (d *mcpPathDialog) projectBlockedReason() string {
	if d.composer.active() {
		return ""
	}
	key := d.selectedTool.Get()
	if key == "" {
		return ""
	}
	if !mcpToolSupportsProject(key) {
		if spec := agents.SpecByKey(key); spec != nil {
			return spec.Label + " 不支持项目级 MCP 路径。"
		}
	}
	return ""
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
			d.vm.notifier.Error("mcp-path-pick-config-error", shared.ExtractErrorMessage(err, "选择 MCP 配置文件失败。"))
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
	// 格式信息读取失败时仍要守住与域入口一致的必填校验：当前清单里只有
	// dsh 按文件结构定位条目、允许空 prefix。
	return configType != string(agents.McpConfigDsh)
}

func (d *mcpPathDialog) submit() {
	if d.busy() {
		return
	}
	original := d.originalName.GetUntracked()
	name := d.name.GetUntracked()
	agent := d.agent.GetUntracked()
	configPath := d.configPath.GetUntracked()
	configType := d.configType.GetUntracked()
	configPrefix := d.configPrefix.GetUntracked()
	var originalPtr *string
	if original != "" {
		originalPtr = &original
	}
	errors := buildMcpPathErrors(originalPtr, name, configPath, configType, configPrefix, d.prefixRequiredForSubmit(), agent)
	d.errors.Set(errors)
	if len(errors) > 0 {
		return
	}
	trimmedName := strings.TrimSpace(name)
	trimmedAgent := strings.TrimSpace(agent)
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
	runAction(d.vm, d.cx, actionOptions[bool]{
		pageLock: true, reload: true, errorFallback: fallback,
		work: func() (bool, error) {
			if isEdit {
				_, err := api.UpdateMcpPath(original, trimmedName, trimmedConfigPath, trimmedPrefix)
				return true, err
			}
			_, err := api.CreateMcpPath(trimmedName, trimmedConfigPath, trimmedConfigType, trimmedPrefix, trimmedAgent)
			return true, err
		},
		onError: func(message string, err error) {
			d.loading.Set(false)
			if stderrors.Is(err, domain.ErrPathAlreadyExists) {
				d.vm.notifier.Warning("mcp-path-save-error", message)
				return
			}
			d.vm.notifier.Error("mcp-path-save-error", message)
		},
		onSuccess: func(bool) {
			d.loading.Set(false)
			d.resetForm()
			d.open.Set(false)
		},
	})
}

// openDelete 打开删除 MCP 路径确认：只删登记，不主动删除任何工具配置文件里
// 的 MCP 条目。
func (d *mcpPathDialog) openDelete(pathID, name string) {
	d.deletePathID.Set(pathID)
	d.deleteOpenPath.Set(name)
	d.deleteOpen.Set(true)
}

func (d *mcpPathDialog) closeDelete() {
	if d.vm.running.GetUntracked() {
		return
	}
	d.deleteOpen.Set(false)
	d.deletePathID.Set("")
	d.deleteOpenPath.Set("")
}

func (d *mcpPathDialog) deleteFromEdit() {
	if d.busy() {
		return
	}
	original := d.originalName.GetUntracked()
	if original == "" {
		return
	}
	name := d.name.GetUntracked()
	d.resetForm()
	d.open.Set(false)
	d.openDelete(original, name)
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
	api := d.api
	runAction(d.vm, d.cx, actionOptions[bool]{
		pageLock: true, reload: true, errorFallback: "删除 MCP 路径失败。",
		work: func() (bool, error) {
			_, err := api.DeleteMcpPath(pathID)
			return true, err
		},
		onError: func(message string, _ error) { d.vm.notifier.Error("mcp-path-delete-error", message) },
		onSuccess: func(bool) {
			d.deleteOpen.Set(false)
			d.deletePathID.Set("")
			d.deleteOpenPath.Set("")
		},
	})
}

// mcpFormatInfoPanel 渲染格式说明 + 示例预览（创建态底部预览与编辑态格式信息共用）。
func mcpFormatInfoPanel(cx *core.Scope, testID, title, description string, examples []domain.McpFormatExample) core.Node {
	if description == "" && len(examples) == 0 {
		return core.Group(nil)
	}
	children := []core.Node{
		core.Text{Content: title, Style: ui.TypeLabel.Merge(core.Style{Color: core.ColorText})},
	}
	if description != "" {
		children = append(children, shared.Body(description))
	}
	if len(examples) > 0 {
		children = append(children, mcpFormatExamplesView(cx, examples))
	}
	return shared.Inset(shared.InsetProps{TestID: testID, Gap: 8, Children: children})
}

// mcpFormatExamplesView puts each sample in its own code well so the example
// label, text, and serialized body read as distinct layers instead of a wall
// of muted prose.
func mcpFormatExamplesView(cx *core.Scope, examples []domain.McpFormatExample) core.Node {
	rows := make([]core.Node, 0, len(examples))
	for index, snapshot := range examples {
		item := snapshot
		idx := index
		rows = append(rows, core.View{
			TestID: "mcp-path-format-example-" + itoa(idx),
			Style:  core.Style{Gap: 4, MinWidth: core.Pt(0)},
			Children: []core.Node{
				core.Text{Content: item.Label, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})},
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
						Content: item.Body, Style: ui.TypeCode.Merge(core.Style{MinWidth: core.Pt(0)}).Merge(core.Style{Color: ui.ColorCode}), Selectable: core.SelectableOn,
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
	bound := func() bool { return d.agent.Get() != "" }
	locked := func() bool { return bound() && d.originalName.Get() != "" }
	formatSection := core.Dynamic(func(cx *core.Scope) core.Node {
		labelRow := core.HStack(core.Style{Gap: 6},
			core.Text{Content: "配置格式 *", Style: ui.TypeLabel.Merge(core.Style{Color: core.ColorText})},
			shared.InfoTip("配置文件的条目形态由格式决定；创建后不可更换；示例按该格式的约定前缀生成。"),
		)
		typeError := shared.FieldErrorFunc(errorOf("configType"), "mcp-path-type-error")
		if d.formatLoading.Get() {
			return shared.Stack(labelRow, loadingNote("mcp-path-formats-loading", "正在读取配置格式..."))
		}
		infos := activeInfos()
		if len(infos) == 0 {
			return shared.Stack(labelRow, typeError)
		}
		buttons := make([]core.Node, 0, len(infos))
		for i := range infos {
			info := infos[i]
			configType := info.ConfigType
			buttons = append(buttons, shared.Tooltip{Text: info.Description, Trigger: choiceChip(
				"mcp-path-format-"+configType,
				configType,
				func() bool { return d.configType.Get() == configType },
				func() bool { return d.busy() || bound() },
				func() { d.selectConfigType(configType) },
			)})
		}
		return shared.Stack(
			labelRow,
			typeError,
			core.View{
				TestID:   "mcp-path-format-panel",
				Style:    core.Style{Gap: 8, MinWidth: core.Pt(0)},
				Children: []core.Node{choiceGroup("配置格式", buttons...)},
			},
		)
	})
	// 格式预览（说明 + 示例）放到弹窗最底部；配置格式选项本身仍在路径详情中。
	formatPreview := core.Dynamic(func(cx *core.Scope) core.Node {
		if d.formatLoading.Get() {
			return core.Group(nil)
		}
		selected := d.configType.Get()
		for _, info := range activeInfos() {
			if info.ConfigType != selected {
				continue
			}
			return mcpFormatInfoPanel(cx, "mcp-path-format-preview", "格式预览", info.Description, info.FormatExamples)
		}
		return core.Group(nil)
	})
	editFormatInfo := core.Dynamic(func(cx *core.Scope) core.Node {
		desc := d.formatDescription.Get()
		if desc == "" {
			return core.Group(nil)
		}
		return mcpFormatInfoPanel(cx, "mcp-path-format-info", "MCP 配置格式", desc, d.formatExamples.Get())
	})
	roDisabled := func() bool { return true }
	detailFields := []core.Node{
		core.Dynamic(func(cx *core.Scope) core.Node {
			if bound() {
				return shared.Field(shared.FieldProps{
					Label: "名称", Tip: "绑定工具后，路径名称固定为项目目录名。", TestID: "mcp-path-name",
					Value: d.name.Get, Readonly: true, Disabled: roDisabled, Error: errorOf("name"),
				})
			}
			return shared.Field(shared.FieldProps{
				Label: "名称 *", Tip: "这条 MCP 路径的显示名。", TestID: "mcp-path-name",
				Value: d.name.Get, OnChange: d.setName, Error: errorOf("name"), Disabled: d.busy,
			})
		}),
		core.Dynamic(func(cx *core.Scope) core.Node {
			if bound() {
				return shared.Field(shared.FieldProps{
					Label: "MCP 配置文件", Tip: "MCP 条目写进这个配置文件。", TestID: "mcp-path-config",
					Value: d.configPath.Get, Readonly: true, Disabled: roDisabled, Error: errorOf("configPath"),
				})
			}
			return shared.Field(shared.FieldProps{
				Label: "MCP 配置文件 *", Tip: "MCP 条目写进这个配置文件。", TestID: "mcp-path-config",
				Value: d.configPath.Get, OnChange: d.setConfigPath, Error: errorOf("configPath"), Disabled: d.busy,
			})
		}),
		core.Show{When: func() bool { return !bound() }, Then: func(*core.Scope) core.Node {
			return shared.ToolbarRow(
				ui.Button{Text: "选择配置", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "mcp-path-pick-config", Disabled: d.busy, OnPress: d.pickConfigFile},
				shared.Spacer(),
			)
		}},
		core.Dynamic(func(cx *core.Scope) core.Node {
			if bound() {
				return shared.Field(shared.FieldProps{
					Label: "configPrefix", Tip: "绑定工具的路径整条不可修改。", TestID: "mcp-path-prefix",
					Value: d.configPrefix.Get, Readonly: true, Disabled: roDisabled, Error: errorOf("configPrefix"),
				})
			}
			return shared.Field(shared.FieldProps{
				Label:  "configPrefix",
				Tip:    "写入配置文件的节点路径。部分格式（按文件结构定位条目）没有前缀概念，留空即可；预设回填的值是该工具的固定约定。",
				TestID: "mcp-path-prefix", Value: d.configPrefix.Get, OnChange: d.setConfigPrefix,
				Error: errorOf("configPrefix"), Disabled: d.busy,
			})
		}),
		core.Show{When: func() bool { return d.originalName.Get() == "" }, Then: func(*core.Scope) core.Node {
			return formatSection
		}},
	}
	body := []core.Node{
		shared.FormGroup(shared.FormGroupProps{
			Title: "路径详情", TestID: "mcp-path-detail-group", Children: detailFields,
		}),
		core.Show{When: func() bool { return d.originalName.Get() == "" }, Then: func(*core.Scope) core.Node {
			return shared.FormGroup(shared.FormGroupProps{
				Title: "快捷填充", TestID: "mcp-path-tool-group",
				Children: []core.Node{mcpPathToolSection(d)},
			})
		}},
		core.Show{When: func() bool { return d.originalName.Get() == "" }, Then: func(*core.Scope) core.Node {
			return formatPreview
		}},
		core.Show{When: func() bool { return d.originalName.Get() != "" }, Then: func(*core.Scope) core.Node {
			return editFormatInfo
		}},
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
			if locked() {
				return "查看 MCP 路径"
			}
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
			ui.Button{TextFunc: func() string {
				if locked() {
					return "关闭"
				}
				return "取消"
			}, Variant: ui.ButtonSecondary, TestID: "mcp-path-cancel", Disabled: d.busy, OnPress: d.close},
			core.Show{When: func() bool { return !locked() }, Then: func(*core.Scope) core.Node {
				return ui.Button{
					TextFunc: func() string {
						if d.originalName.Get() != "" {
							return "保存"
						}
						return "添加"
					},
					Variant: ui.ButtonPrimary, TestID: "mcp-path-submit",
					Busy: func() bool { return d.loading.Get() }, Disabled: d.busy, OnPress: d.submit,
				}
			}},
		},
	})
	deleteDialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.deleteOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.closeDelete()
			}
		},
		TestID:      "mcp-path-delete-dialog",
		Width:       shared.DialogWidthNarrow,
		Role:        core.RoleAlertDialog,
		Eyebrow:     "MCP 路径",
		TitleFunc:   func() string { return "删除 MCP 路径: " + d.deleteOpenPath.Get() },
		Description: "删除只移除这条 MCP 路径登记，不会删除任何工具配置文件里的 MCP 条目：已写入的配置原样保留。",
		Busy:        func() bool { return d.vm.running.Get() },
		Footer: confirmFooter(func() bool { return d.vm.running.Get() }, true, func() string {
			return "确认删除"
		}, "删除中...", d.closeDelete, d.confirmDelete),
	})
	return core.Group{formDialog, deleteDialog}
}

// mcpPathToolSection：下方所有工具可选 + 项目目录控制器。项目目录为空时
// 点击工具回填全局预设；已选项目目录时按项目级路径回填并绑定工具。profile
// 维度工具按 profile 展开选择，无 profile 或项目级下置灰并 hover 提示原因。
func mcpPathToolSection(d *mcpPathDialog) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if d.presetsLoading.Get() {
			return shared.StackGap(10,
				loadingNote("mcp-path-presets-loading", "正在读取预设..."),
				projectComposerView(d.composer, d.onProjectCleared, "mcp-path", d.projectBlockedReason),
			)
		}
		projectMode := d.composer.active()
		presets := d.presets.Get()
		buttons := make([]core.Node, 0, len(agents.AgentSpecs))
		for i := range agents.AgentSpecs {
			spec := &agents.AgentSpecs[i]
			key := spec.Key
			if toolHasProfiles(spec) {
				profiles := mcpPresetsFor(presets, key)
				disabledReason := ""
				if projectMode {
					disabledReason = spec.Label + " 不支持项目级 MCP 路径。"
				} else if len(profiles) == 0 {
					disabledReason = "未发现 " + spec.Label + " 的 profile，无法添加该工具的 MCP 路径。"
				}
				if disabledReason != "" {
					buttons = append(buttons, toolChoiceChip(
						"mcp-path", key, spec.Label,
						func() bool { return d.selectedTool.Get() == key },
						func() bool { return true },
						disabledReason,
						func() {},
					))
					continue
				}
				shortLabel := func(full string) string {
					if strings.HasPrefix(full, spec.Label+" · ") {
						return strings.TrimSpace(strings.TrimPrefix(full, spec.Label+" · "))
					}
					return full
				}
				profileButtons := make([]core.Node, 0, len(profiles))
				for _, profile := range profiles {
					item := profile
					profileButtons = append(profileButtons, choiceChip(
						"mcp-path-preset-"+item.Name,
						shortLabel(item.Name),
						func() bool { return d.selectedTool.Get() == key && d.selectedProfile.Get() == item.Name },
						func() bool { return d.busy() },
						func() { d.selectProfile(key, item.Name) },
					))
				}
				buttons = append(buttons, base.Popover{
					Open: d.profileOpen.Get,
					OnOpenChange: func(open bool, _ base.Reason) {
						d.profileOpen.Set(open)
					},
					Disabled:  func() bool { return d.busy() },
					Placement: core.PlaceBottom,
					Align:     core.AlignStart,
					Offset:    4,
					Margin:    8,
					LabelFunc: func() string {
						label := spec.Label + " profile"
						if d.selectedTool.Get() == key {
							if profile := d.selectedProfile.Get(); profile != "" {
								return label + "：" + shortLabel(profile)
							}
						}
						return label
					},
					TestID:  "mcp-path-tool-" + key,
					Trigger: choiceChipFace(spec.Label, func() bool { return d.selectedTool.Get() == key }),
					StyleFunc: func() core.Style {
						style := core.Style{FocusVisible: ui.FocusRing(2)}
						if d.busy() {
							return style.Merge(*ui.Dimmed())
						}
						return style
					},
					PopupStyle: core.Style{
						Padding: core.All(12), Gap: 8, MinWidth: core.Pt(200), MaxWidth: core.Pt(360),
					},
					PopupStyleFunc: func() core.Style {
						return ui.FinOf(cx).Menu().Over(core.Style{CornerRadius: ui.RadiusCard, BorderWidth: 1, Color: core.ColorText})
					},
					Children: []core.Node{shared.Toolbar(profileButtons...)},
				})
				continue
			}
			disabledReason := ""
			tip := ""
			preset := mcpFirstPresetFor(presets, key)
			if projectMode {
				if !mcpToolSupportsProject(key) {
					disabledReason = spec.Label + " 不支持项目级 MCP 路径。"
				}
			} else if preset == nil {
				disabledReason = "没有可用的全局 MCP 路径。"
			} else {
				tip = preset.ConfigPath
			}
			if tip == "" {
				tip = disabledReason
			}
			buttons = append(buttons, toolChoiceChip(
				"mcp-path", key, spec.Label,
				func() bool { return d.selectedTool.Get() == key },
				func() bool { return disabledReason != "" || d.busy() },
				tip,
				func() { d.selectTool(key) },
			))
		}
		return shared.StackGap(10,
			shared.Toolbar(buttons...),
			projectComposerView(d.composer, d.onProjectCleared, "mcp-path", d.projectBlockedReason),
		)
	})
}
