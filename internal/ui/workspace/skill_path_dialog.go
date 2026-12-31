package workspace

import (
	stderrors "errors"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/agents"
	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

type skillPathDialog struct {
	cx  *core.Scope
	vm  *workspaceVM
	api API

	open         *core.Signal[bool]
	loading      *core.Signal[bool]
	originalName *core.Signal[string]
	name         *core.Signal[string]
	dir          *core.Signal[string]
	agent        *core.Signal[string]
	errors       *core.Signal[fieldErrors]

	presetsLoading *core.Signal[bool]
	presets        *core.Signal[[]domain.SkillPathPreset]
	presetsGuard   shared.Guard
	selectedTool   *core.Signal[string]

	composer *projectComposer

	deleteOpen   *core.Signal[bool]
	deleteTarget *core.Signal[string]
}

func newSkillPathDialog(cx *core.Scope, vm *workspaceVM) *skillPathDialog {
	d := &skillPathDialog{
		cx:             cx,
		vm:             vm,
		api:            vm.api,
		open:           core.NewSignal(cx, false),
		loading:        core.NewSignal(cx, false),
		originalName:   core.NewSignal(cx, ""),
		name:           core.NewSignal(cx, ""),
		dir:            core.NewSignal(cx, ""),
		agent:          core.NewSignal(cx, ""),
		errors:         newAnySignal[fieldErrors](cx, fieldErrors{}),
		presetsLoading: core.NewSignal(cx, false),
		presets:        newAnySignal[[]domain.SkillPathPreset](cx, nil),
		selectedTool:   core.NewSignal(cx, ""),
		composer:       newProjectComposer(cx, vm.api, "skill", vm.notifier),
		deleteOpen:     core.NewSignal(cx, false),
		deleteTarget:   core.NewSignal(cx, ""),
	}
	d.composer.onLoaded = d.onProjectLoaded
	d.composer.onCleared = d.onProjectCleared
	return d
}

func (d *skillPathDialog) busy() bool {
	return d.loading.Get() || d.vm.running.Get()
}

func (d *skillPathDialog) resetForm() {
	d.presetsGuard.Invalidate()
	d.originalName.Set("")
	d.name.Set("")
	d.dir.Set("")
	d.agent.Set("")
	d.errors.Set(fieldErrors{})
	d.presetsLoading.Set(false)
	d.presets.Set(nil)
	d.selectedTool.Set("")
	d.composer.reset()
}

func (d *skillPathDialog) openCreate() {
	if d.vm.running.GetUntracked() {
		return
	}
	d.resetForm()
	d.composer.reset()
	d.open.Set(true)
	d.loadPresets()
}

func (d *skillPathDialog) openEdit(path domain.SkillPathView) {
	if d.vm.running.GetUntracked() {
		return
	}
	d.resetForm()
	d.originalName.Set(path.ID)
	d.name.Set(path.Name)
	d.dir.Set(path.Dir)
	d.agent.Set(path.Agent)
	d.open.Set(true)
}

func (d *skillPathDialog) close() {
	if d.busy() {
		return
	}
	d.resetForm()
	d.open.Set(false)
}

func (d *skillPathDialog) loadPresets() {
	seq := d.presetsGuard.Next()
	d.presetsLoading.Set(true)
	api := d.api
	scopedAction(d.cx, func() ([]domain.SkillPathPreset, error) {
		return api.GetSkillPathPresets()
	}, func(presets []domain.SkillPathPreset, err error) {
		if !d.presetsGuard.Is(seq) {
			return
		}
		d.presetsLoading.Set(false)
		if err != nil {
			d.presets.Set(nil)
			d.vm.notifier.Error("skill-path-presets-error", shared.ExtractErrorMessage(err, "读取预设失败。"))
			return
		}
		d.vm.notifier.Dismiss("skill-path-presets-error")
		d.presets.Set(presets)
	})
}

func (d *skillPathDialog) clearFieldError(field string) {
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

func (d *skillPathDialog) setName(value string) {
	d.name.Set(value)
	d.clearFieldError("name")
}

func (d *skillPathDialog) setDir(value string) {
	d.dir.Set(value)
	d.clearFieldError("dir")
}

// skillPresetFor：某工具的全局技能预设（按 AgentKey 精确匹配）。
func skillPresetFor(presets []domain.SkillPathPreset, agentKey string) *domain.SkillPathPreset {
	for i := range presets {
		if presets[i].AgentKey == agentKey {
			item := presets[i]
			return &item
		}
	}
	return nil
}

// globalPresetForNow 在事件处理器里读取预设快照。
func (d *skillPathDialog) globalPresetForNow(agentKey string) *domain.SkillPathPreset {
	return skillPresetFor(d.presets.GetUntracked(), agentKey)
}

func skillToolSupportsProject(agentKey string) bool {
	spec := agents.SpecByKey(agentKey)
	return spec != nil && spec.Project != nil && strings.TrimSpace(spec.Project.SkillDir) != ""
}

func (d *skillPathDialog) applyGlobalTool(agentKey string, preset *domain.SkillPathPreset) {
	if preset == nil {
		return
	}
	d.selectedTool.Set(agentKey)
	// 全局工具预设只做回填，不绑定工具（agent 为空），字段仍可编辑。
	d.agent.Set("")
	d.name.Set(preset.Name)
	d.dir.Set(preset.Dir)
	d.errors.Set(fieldErrors{})
}

func (d *skillPathDialog) applyProjectPreset(preset domain.ProjectPathPreset) {
	if preset.SkillDir == "" {
		return
	}
	// 选定工具后该路径绑定工具：名称固定为项目目录名，技能目录随之回填。
	d.selectedTool.Set(preset.AgentKey)
	d.agent.Set(preset.AgentKey)
	d.name.Set(preset.FolderName)
	d.dir.Set(preset.SkillDir)
	d.errors.Set(fieldErrors{})
}

// selectTool：项目目录为空时回填全局预设；已选项目目录时按项目级路径回填并绑定工具。
func (d *skillPathDialog) selectTool(agentKey string) {
	if d.busy() {
		return
	}
	if d.composer.active() {
		if !skillToolSupportsProject(agentKey) {
			return
		}
		d.selectedTool.Set(agentKey)
		d.composer.applyAgent(agentKey, d.applyProjectPreset)
		return
	}
	d.applyGlobalTool(agentKey, d.globalPresetForNow(agentKey))
}

func (d *skillPathDialog) onProjectLoaded(root string, presets []domain.ProjectPathPreset) {
	key := d.selectedTool.GetUntracked()
	if key == "" {
		return
	}
	if !skillToolSupportsProject(key) {
		return
	}
	for _, preset := range presets {
		if preset.AgentKey == key && preset.SkillDir != "" {
			d.applyProjectPreset(preset)
			return
		}
	}
	d.vm.notifier.Error("skill-path-project-error", "该工具没有可用的项目内路径。")
}

func (d *skillPathDialog) onProjectCleared() {
	d.agent.Set("")
	key := d.selectedTool.GetUntracked()
	if key == "" {
		return
	}
	if preset := d.globalPresetForNow(key); preset != nil {
		d.applyGlobalTool(key, preset)
	}
}

// projectBlockedReason：当前选中的全局工具不支持项目级时，项目目录选择被禁用
// （与工具选择双向互斥）。
func (d *skillPathDialog) projectBlockedReason() string {
	if d.composer.active() {
		return ""
	}
	key := d.selectedTool.Get()
	if key == "" || skillToolSupportsProject(key) {
		return ""
	}
	if spec := agents.SpecByKey(key); spec != nil {
		return spec.Label + " 不支持项目级技能路径。"
	}
	return ""
}

func (d *skillPathDialog) pickDir() {
	if d.busy() {
		return
	}
	current := strings.TrimSpace(d.dir.GetUntracked())
	var currentPtr *string
	if current != "" {
		copied := current
		currentPtr = &copied
	}
	d.loading.Set(true)
	api := d.api
	scopedAction(d.cx, func() (*domain.WorkspaceSelection, error) {
		return api.SelectSkillPathDirectory(currentPtr)
	}, func(selection *domain.WorkspaceSelection, err error) {
		d.loading.Set(false)
		if err != nil {
			d.vm.notifier.Error("skill-path-pick-dir-error", shared.ExtractErrorMessage(err, "选择技能目录失败。"))
			return
		}
		if selection == nil || strings.TrimSpace(selection.WorkspaceDir) == "" {
			return
		}
		d.dir.Set(selection.WorkspaceDir)
		d.clearFieldError("dir")
	})
}

func (d *skillPathDialog) submit() {
	if d.busy() {
		return
	}
	original := d.originalName.GetUntracked()
	name := d.name.GetUntracked()
	dir := d.dir.GetUntracked()
	agent := d.agent.GetUntracked()
	errors := buildSkillPathErrors(name, dir, agent)
	d.errors.Set(errors)
	if len(errors) > 0 {
		return
	}
	trimmedName := strings.TrimSpace(name)
	trimmedDir := strings.TrimSpace(dir)
	trimmedAgent := strings.TrimSpace(agent)
	isEdit := original != ""
	api := d.api
	d.loading.Set(true)
	fallback := "添加技能路径失败。"
	if isEdit {
		fallback = "更新技能路径失败。"
	}
	runAction(d.vm, d.cx, actionOptions[bool]{
		pageLock:      true,
		reload:        true,
		errorFallback: fallback,
		work: func() (bool, error) {
			if isEdit {
				_, err := api.UpdateSkillPath(original, trimmedName, trimmedDir)
				return true, err
			}
			_, err := api.CreateSkillPath(trimmedName, trimmedDir, trimmedAgent)
			return true, err
		},
		onError: func(message string, err error) {
			d.loading.Set(false)
			if stderrors.Is(err, domain.ErrPathAlreadyExists) {
				d.vm.notifier.Warning("skill-path-save-error", message)
				return
			}
			d.vm.notifier.Error("skill-path-save-error", message)
		},
		onSuccess: func(bool) {
			d.loading.Set(false)
			d.resetForm()
			d.open.Set(false)
		},
	})
}

func (d *skillPathDialog) openDelete(name string) {
	if strings.TrimSpace(name) == "" {
		return
	}
	d.deleteTarget.Set(name)
	d.deleteOpen.Set(true)
}

func (d *skillPathDialog) closeDelete() {
	if d.vm.running.GetUntracked() {
		return
	}
	d.deleteOpen.Set(false)
	d.deleteTarget.Set("")
}

func (d *skillPathDialog) deleteFromEdit() {
	if d.busy() {
		return
	}
	original := d.originalName.GetUntracked()
	if original == "" {
		return
	}
	d.resetForm()
	d.open.Set(false)
	d.openDelete(original)
}

func (d *skillPathDialog) confirmDelete() {
	if d.vm.running.GetUntracked() {
		return
	}
	target := d.deleteTarget.GetUntracked()
	if target == "" {
		return
	}
	api := d.api
	runAction(d.vm, d.cx, actionOptions[bool]{
		pageLock:      true,
		reload:        true,
		errorFallback: "删除技能路径失败。",
		work: func() (bool, error) {
			_, err := api.DeleteSkillPath(target)
			return true, err
		},
		onError: func(message string, _ error) { d.vm.notifier.Error("skill-path-delete-error", message) },
		onSuccess: func(bool) {
			d.deleteOpen.Set(false)
			d.deleteTarget.Set("")
		},
	})
}

func (d *skillPathDialog) node() core.Node {
	busy := func() bool { return d.busy() }
	bound := func() bool { return d.agent.Get() != "" }
	locked := func() bool { return bound() && d.originalName.Get() != "" }
	detailChildren := []core.Node{
		core.Dynamic(func(cx *core.Scope) core.Node {
			if bound() {
				return shared.Field(shared.FieldProps{
					Label: "名称", Tip: "绑定工具后，路径名称固定为项目目录名。", TestID: "skill-path-name",
					Value: d.name.Get, Readonly: true, Disabled: func() bool { return true },
				})
			}
			return shared.Field(shared.FieldProps{
				Label: "名称", Tip: "条目名，同组唯一，可自由命名。", TestID: "skill-path-name",
				Value: d.name.Get, OnChange: d.setName,
				Error:    func() string { return d.errors.Get()["name"] },
				Disabled: busy,
			})
		}),
		core.Dynamic(func(cx *core.Scope) core.Node {
			if bound() {
				return shared.Field(shared.FieldProps{
					Label: "技能目录", Tip: "技能会以目录链接装进这个目录。", TestID: "skill-path-dir",
					Value: d.dir.Get, Readonly: true, Disabled: func() bool { return true },
				})
			}
			return shared.Field(shared.FieldProps{
				Label: "技能目录", Tip: "技能会以目录链接装进这个目录。", Placeholder: "/path/to/skills",
				TestID: "skill-path-dir", Value: d.dir.Get, OnChange: d.setDir,
				Error:    func() string { return d.errors.Get()["dir"] },
				Disabled: busy,
			})
		}),
		core.Show{When: func() bool { return !bound() }, Then: func(*core.Scope) core.Node {
			return shared.ToolbarRow(
				ui.Button{Text: "选择目录", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "skill-path-pick-dir", OnPress: d.pickDir,
					Disabled: busy},
				shared.Spacer(),
			)
		}},
	}
	detailGroup := shared.FormGroup(shared.FormGroupProps{
		Title: "路径详情", TestID: "skill-path-detail-group", Children: detailChildren,
	})
	body := []core.Node{
		detailGroup,
		core.Show{When: func() bool { return d.originalName.Get() == "" }, Then: func(*core.Scope) core.Node {
			return shared.FormGroup(shared.FormGroupProps{
				Title: "快捷填充", TestID: "skill-path-tool-group",
				Children: []core.Node{skillPathToolSection(d)},
			})
		}},
	}
	formDialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.open.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.close()
			}
		},
		TestID:      "skill-path-dialog",
		CloseTestID: "skill-path-close",
		Width:       shared.DialogWidthMedium,
		Busy:        busy,
		Eyebrow:     "技能路径",
		TitleFunc: func() string {
			if locked() {
				return "查看技能路径"
			}
			if d.originalName.Get() != "" {
				return "修改技能路径"
			}
			return "新增技能路径"
		},
		Body: body,
		Footer: []core.Node{
			core.Show{When: func() bool { return d.originalName.Get() != "" }, Then: func(*core.Scope) core.Node {
				return ui.Button{Text: "删除技能路径", Variant: ui.ButtonDanger, TestID: "skill-path-delete", Disabled: busy, OnPress: d.deleteFromEdit}
			}},
			shared.Spacer(),
			ui.Button{TextFunc: func() string {
				if locked() {
					return "关闭"
				}
				return "取消"
			}, Variant: ui.ButtonSecondary, TestID: "skill-path-cancel", Disabled: busy, OnPress: d.close},
			core.Show{When: func() bool { return !locked() }, Then: func(*core.Scope) core.Node {
				return ui.Button{
					TextFunc: func() string {
						if d.originalName.Get() != "" {
							return "保存"
						}
						return "添加"
					},
					Variant:  ui.ButtonPrimary,
					Busy:     func() bool { return d.loading.Get() },
					Disabled: busy,
					TestID:   "skill-path-submit",
					OnPress:  d.submit,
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
		TestID:      "skill-path-delete-dialog",
		Width:       shared.DialogWidthNarrow,
		Role:        core.RoleAlertDialog,
		Eyebrow:     "技能路径",
		TitleFunc:   func() string { return "删除技能路径: " + d.deleteTarget.Get() },
		Description: "删除只移除这条技能路径，不会移除任何 skills：已写入的目录链接与目录里的内容都原样保留。想清掉某条链接，先在「管理技能」里单独移除。",
		Busy:        func() bool { return d.vm.running.Get() },
		Footer: confirmFooter(func() bool { return d.vm.running.Get() }, true, func() string {
			return "确认删除"
		}, "删除中...", d.closeDelete, d.confirmDelete),
	})
	return core.Group{formDialog, deleteDialog}
}

// skillPathToolSection：下方所有工具可选 + 项目目录控制器。项目目录为空时
// 点击工具回填全局预设；已选项目目录时按项目级路径回填并绑定工具，不支持
// 项目级的工具置灰并给出原因。
func skillPathToolSection(d *skillPathDialog) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if d.presetsLoading.Get() {
			return shared.StackGap(10,
				loadingNote("skill-path-presets-loading", "正在读取预设..."),
				projectComposerView(d.composer, d.onProjectCleared, "skill-path", d.projectBlockedReason),
			)
		}
		projectMode := d.composer.active()
		presets := d.presets.Get()
		buttons := make([]core.Node, 0, len(agents.AgentSpecs))
		for i := range agents.AgentSpecs {
			spec := agents.AgentSpecs[i]
			key := spec.Key
			preset := skillPresetFor(presets, key)
			supportsProject := spec.Project != nil && strings.TrimSpace(spec.Project.SkillDir) != ""
			disabledReason := ""
			if projectMode {
				if !supportsProject {
					disabledReason = spec.Label + " 不支持项目级技能路径。"
				}
			} else if preset == nil {
				disabledReason = "没有可用的全局技能路径。"
			}
			tip := disabledReason
			if tip == "" && preset != nil {
				tip = preset.Dir
			}
			buttons = append(buttons, toolChoiceChip(
				"skill-path", key, spec.Label,
				func() bool { return d.selectedTool.Get() == key },
				func() bool { return disabledReason != "" || d.busy() },
				tip,
				func() { d.selectTool(key) },
			))
		}
		return shared.StackGap(10,
			shared.Toolbar(buttons...),
			projectComposerView(d.composer, d.onProjectCleared, "skill-path", d.projectBlockedReason),
		)
	})
}
