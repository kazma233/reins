package workspace

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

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
	errors       *core.Signal[fieldErrors]
	err          *core.Signal[string]

	presetsLoading *core.Signal[bool]
	presets        *core.Signal[[]domain.SkillPathPreset]
	presetsErr     *core.Signal[string]
	presetsGuard   shared.Guard

	composer *projectComposer

	deleteOpen   *core.Signal[bool]
	deleteTarget *core.Signal[string]
	deleteErr    *core.Signal[string]
}

func newSkillPathDialog(cx *core.Scope, vm *workspaceVM) *skillPathDialog {
	return &skillPathDialog{
		cx:             cx,
		vm:             vm,
		api:            vm.api,
		open:           core.NewSignal(cx, false),
		loading:        core.NewSignal(cx, false),
		originalName:   core.NewSignal(cx, ""),
		name:           core.NewSignal(cx, ""),
		dir:            core.NewSignal(cx, ""),
		errors:         newAnySignal[fieldErrors](cx, fieldErrors{}),
		err:            core.NewSignal(cx, ""),
		presetsLoading: core.NewSignal(cx, false),
		presets:        newAnySignal[[]domain.SkillPathPreset](cx, nil),
		presetsErr:     core.NewSignal(cx, ""),
		composer:       newProjectComposer(cx, vm.api, "skill"),
		deleteOpen:     core.NewSignal(cx, false),
		deleteTarget:   core.NewSignal(cx, ""),
		deleteErr:      core.NewSignal(cx, ""),
	}
}

func (d *skillPathDialog) busy() bool {
	return d.loading.Get() || d.vm.running.Get()
}

func (d *skillPathDialog) resetForm() {
	d.presetsGuard.Invalidate()
	d.originalName.Set("")
	d.name.Set("")
	d.dir.Set("")
	d.errors.Set(fieldErrors{})
	d.err.Set("")
	d.presetsLoading.Set(false)
	d.presets.Set(nil)
	d.presetsErr.Set("")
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
	d.originalName.Set(path.Name)
	d.name.Set(path.Name)
	d.dir.Set(path.Dir)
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
	d.presetsErr.Set("")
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
			d.presetsErr.Set(shared.ExtractErrorMessage(err, "读取预设失败。"))
			return
		}
		d.presets.Set(presets)
		d.presetsErr.Set("")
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

func (d *skillPathDialog) applyPreset(name string) {
	for _, preset := range d.presets.GetUntracked() {
		if preset.Name == name {
			d.name.Set(preset.Name)
			d.dir.Set(preset.Dir)
			d.errors.Set(fieldErrors{})
			return
		}
	}
}

func (d *skillPathDialog) applyProjectPreset(preset domain.ProjectPathPreset) {
	if preset.SkillDir == "" {
		return
	}
	existing := []string{}
	if cfg := d.vm.state.GetUntracked().Document; cfg != nil && cfg.Config != nil {
		for _, path := range cfg.Config.SkillPaths {
			existing = append(existing, path.Name)
		}
	}
	d.name.Set(uniquePathName(preset.SuggestedName, existing))
	d.dir.Set(preset.SkillDir)
	d.errors.Set(fieldErrors{})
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
			d.err.Set(shared.ExtractErrorMessage(err, "选择技能目录失败。"))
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
	errors := buildSkillPathErrors(name, dir)
	d.errors.Set(errors)
	if len(errors) > 0 {
		return
	}
	trimmedName := strings.TrimSpace(name)
	trimmedDir := strings.TrimSpace(dir)
	isEdit := original != ""
	api := d.api
	d.loading.Set(true)
	d.err.Set("")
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
			_, err := api.CreateSkillPath(trimmedName, trimmedDir)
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

func (d *skillPathDialog) openDelete(name string) {
	if strings.TrimSpace(name) == "" {
		return
	}
	d.deleteErr.Set("")
	d.deleteTarget.Set(name)
	d.deleteOpen.Set(true)
}

func (d *skillPathDialog) closeDelete() {
	if d.vm.running.GetUntracked() {
		return
	}
	d.deleteOpen.Set(false)
	d.deleteErr.Set("")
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
	d.deleteErr.Set("")
	api := d.api
	runAction(d.vm, d.cx, actionOptions[bool]{
		pageLock:      true,
		reload:        true,
		errorFallback: "删除技能路径失败。",
		work: func() (bool, error) {
			_, err := api.DeleteSkillPath(target)
			return true, err
		},
		onError: func(message string) { d.deleteErr.Set(message) },
		onSuccess: func(bool) {
			d.deleteOpen.Set(false)
			d.deleteErr.Set("")
			d.deleteTarget.Set("")
		},
	})
}

func (d *skillPathDialog) node() core.Node {
	busy := func() bool { return d.busy() }
	detailGroup := shared.FormGroup(shared.FormGroupProps{
		Title: "路径详情", TestID: "skill-path-detail-group",
		Children: []core.Node{
			shared.Field(shared.FieldProps{
				Label: "名称", Tip: "条目名，同组唯一，可自由命名。", TestID: "skill-path-name",
				Value: d.name.Get, OnChange: d.setName,
				Error:    func() string { return d.errors.Get()["name"] },
				Disabled: busy,
			}),
			shared.Field(shared.FieldProps{
				Label: "技能目录", Tip: "技能会以目录链接装进这个目录。", Placeholder: "/path/to/skills",
				TestID: "skill-path-dir", Value: d.dir.Get, OnChange: d.setDir,
				Error:    func() string { return d.errors.Get()["dir"] },
				Disabled: busy,
			}),
			shared.ToolbarRow(
				ui.Button{Text: "选择目录", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "skill-path-pick-dir", OnPress: d.pickDir,
					Disabled: busy},
				shared.Spacer(),
			),
		},
	})
	body := []core.Node{
		shared.FieldErrorFunc(func() string { return d.err.Get() }, "skill-path-dialog-error"),
		core.Show{When: func() bool { return d.originalName.Get() == "" }, Then: func(*core.Scope) core.Node {
			return shared.StackGap(10,
				quickFillHeader(),
				skillPathPresetsView(d),
				projectComposerView(d.composer, d.applyProjectPreset, "skill-path"),
				shared.Divider(),
			)
		}},
		detailGroup,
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
			ui.Button{Text: "取消", Variant: ui.ButtonSecondary, TestID: "skill-path-cancel", Disabled: busy, OnPress: d.close},
			ui.Button{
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
		TestID:      "skill-path-delete-dialog",
		Width:       shared.DialogWidthNarrow,
		Role:        core.RoleAlertDialog,
		Eyebrow:     "技能路径",
		TitleFunc:   func() string { return "删除技能路径: " + d.deleteTarget.Get() },
		Description: "删除只移除这条技能路径，不会移除任何 skills：已写入的目录链接与目录里的内容都原样保留。想清掉某条链接，先在「管理技能」里单独移除。",
		Busy:        func() bool { return d.vm.running.Get() },
		Body: []core.Node{
			shared.FieldErrorFunc(func() string { return d.deleteErr.Get() }, "skill-path-delete-dialog-error"),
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

func skillPathPresetsView(d *skillPathDialog) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if d.presetsLoading.Get() {
			return loadingNote("skill-path-presets-loading", "正在读取预设...")
		}
		if err := d.presetsErr.Get(); err != "" {
			return shared.LoadErrorBox(func() string { return d.presetsErr.Get() }, d.presetsLoading.Get, "重试", d.loadPresets, "skill-path-presets-error")
		}
		presets := d.presets.Get()
		if len(presets) == 0 {
			return core.Group(nil)
		}
		buttons := make([]core.Node, 0, len(presets))
		for _, preset := range presets {
			item := preset
			buttons = append(buttons, shared.Tooltip{
				Text: item.Dir,
				Trigger: ui.Button{
					Text: item.Name, Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
					TestID:   "skill-path-preset-" + item.Name,
					Disabled: func() bool { return d.busy() },
					OnPress:  func() { d.applyPreset(item.Name) },
				},
			})
		}
		return shared.Stack(
			shared.Muted("内置工具预设："),
			shared.Toolbar(buttons...),
		)
	})
}
