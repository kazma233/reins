package workspace

import (
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

type skillSourceDeleteState struct {
	open       *core.Signal[bool]
	targetID   *core.Signal[string]
	label      *core.Signal[string]
	sourceType *core.Signal[string]
	duplicate  *core.Signal[bool]
	resolvable *core.Signal[bool]
}

func newSkillSourceDeleteState(cx *core.Scope) *skillSourceDeleteState {
	return &skillSourceDeleteState{
		open:       core.NewSignal(cx, false),
		targetID:   core.NewSignal(cx, ""),
		label:      core.NewSignal(cx, ""),
		sourceType: core.NewSignal(cx, "git"),
		duplicate:  core.NewSignal(cx, false),
		resolvable: core.NewSignal(cx, true),
	}
}

type skillSourceEditDialog struct {
	cx  *core.Scope
	vm  *workspaceVM
	api API

	open        *core.Signal[bool]
	loading     *core.Signal[bool]
	scopedBusy  *core.Signal[bool]
	sourceID    *core.Signal[string]
	sourceType  *core.Signal[string]
	label       *core.Signal[string]
	repo        *core.Signal[string]
	rootPath    *core.Signal[string]
	description *core.Signal[string]
	ref         *core.Signal[string]
	preview     *skillPreview

	deleteState *skillSourceDeleteState
}

func newSkillSourceEditDialog(cx *core.Scope, vm *workspaceVM) *skillSourceEditDialog {
	return &skillSourceEditDialog{
		cx:          cx,
		vm:          vm,
		api:         vm.api,
		open:        core.NewSignal(cx, false),
		loading:     core.NewSignal(cx, false),
		scopedBusy:  core.NewSignal(cx, false),
		sourceID:    core.NewSignal(cx, ""),
		sourceType:  core.NewSignal(cx, "git"),
		label:       core.NewSignal(cx, ""),
		repo:        core.NewSignal(cx, ""),
		rootPath:    core.NewSignal(cx, ""),
		description: core.NewSignal(cx, ""),
		ref:         core.NewSignal(cx, ""),
		preview:     newSkillPreview(cx, vm.api),
		deleteState: newSkillSourceDeleteState(cx),
	}
}

func (d *skillSourceEditDialog) busy() bool {
	return d.loading.Get() || d.scopedBusy.Get() || d.vm.running.Get()
}

func (d *skillSourceEditDialog) modalBusy() bool {
	return d.loading.Get() || d.vm.running.Get()
}

// formBusy：只有 Git 来源受 Git 拉取忙碌影响；本地来源不依赖 git 缓存，
// 拉取期间仍可正常编辑、保存和删除。
func (d *skillSourceEditDialog) formBusy() bool {
	return d.loading.Get() || d.vm.running.Get() || (d.sourceType.Get() == "git" && d.vm.skillSourceLocked(d.sourceID.Get()))
}

func (d *skillSourceEditDialog) openEdit(source domain.SkillSourceConfigView) {
	if d.vm.running.GetUntracked() || (source.Type == "git" && d.vm.skillSourceLockedNow(source.ID)) {
		return
	}
	d.loading.Set(false)
	d.scopedBusy.Set(false)
	d.sourceID.Set(source.ID)
	d.sourceType.Set(source.Type)
	d.label.Set(source.Label)
	d.repo.Set(source.Repo)
	d.rootPath.Set(source.RootPath)
	if source.Description != nil {
		d.description.Set(*source.Description)
	} else {
		d.description.Set("")
	}
	if source.Ref != nil {
		d.ref.Set(*source.Ref)
	} else {
		d.ref.Set("")
	}
	d.preview.resetWithPatterns(joinCommaList(source.IncludeNamePatterns), joinCommaList(source.IncludePathPatterns))
	d.open.Set(true)
	d.refreshPreview()
}

func (d *skillSourceEditDialog) reset() {
	d.loading.Set(false)
	d.scopedBusy.Set(false)
	d.sourceID.Set("")
	d.sourceType.Set("git")
	d.label.Set("")
	d.repo.Set("")
	d.rootPath.Set("")
	d.description.Set("")
	d.ref.Set("")
	d.preview.reset()
}

func (d *skillSourceEditDialog) close() {
	if d.modalBusy() {
		return
	}
	d.reset()
	d.open.Set(false)
}

func (d *skillSourceEditDialog) refreshPreview() {
	if !d.open.GetUntracked() {
		return
	}
	source := skillDiscoverSource{
		Kind:     d.sourceType.GetUntracked(),
		Repo:     d.repo.GetUntracked(),
		RootPath: d.rootPath.GetUntracked(),
		Ref:      d.ref.GetUntracked(),
	}
	d.scopedBusy.Set(true)
	d.preview.discover(source, "刷新导入来源预览失败。", func() {
		d.scopedBusy.Set(false)
	})
}

func (d *skillSourceEditDialog) updatePatterns(nameText, pathText string) {
	d.preview.nameText.Set(nameText)
	d.preview.pathText.Set(pathText)
	d.preview.patternsChanged()
}

func (d *skillSourceEditDialog) submit() {
	if d.formBusy() {
		return
	}
	sourceID := d.sourceID.GetUntracked()
	if sourceID == "" {
		return
	}
	sourceType := d.sourceType.GetUntracked()
	var refPtr *string
	if sourceType == "git" {
		ref := strings.TrimSpace(d.ref.GetUntracked())
		refPtr = &ref
	}
	input := domain.SkillSourceMutationInput{
		SourceID:            sourceID,
		Ref:                 refPtr,
		Description:         stringPtrOrNil(d.description.GetUntracked()),
		IncludeNamePatterns: parseCommaSeparatedList(d.preview.nameText.GetUntracked()),
		IncludePathPatterns: parseCommaSeparatedList(d.preview.pathText.GetUntracked()),
	}
	api := d.api
	d.loading.Set(true)
	d.preview.err.Set("")
	runAction(d.vm, d.cx, actionOptions[bool]{
		pageLock: true, reload: true, errorFallback: "更新导入来源失败。",
		work: func() (bool, error) {
			_, err := api.UpdateSkillSource(input)
			return true, err
		},
		onError: func(message string, _ error) {
			d.loading.Set(false)
			d.vm.notifier.Error("source-edit-error", message)
		},
		onSuccess: func(bool) {
			d.loading.Set(false)
			d.reset()
			d.open.Set(false)
		},
	})
}

func (d *skillSourceEditDialog) deleteFromEdit() {
	if d.formBusy() {
		return
	}
	sourceID := d.sourceID.GetUntracked()
	label := d.label.GetUntracked()
	sourceType := d.sourceType.GetUntracked()
	duplicate := d.hasDuplicateRegistration(sourceID)
	d.reset()
	d.open.Set(false)
	if sourceID != "" {
		d.openDelete(sourceID, label, duplicate, true, sourceType)
	}
}

// hasDuplicateRegistration 判断解析得到的来源之外是否还有同 id 的登记：
// 解析阶段会为重复 id 记一条同类的 ConfigProblem，存在即表示删除会连它们一起移除。
func (d *skillSourceEditDialog) hasDuplicateRegistration(sourceID string) bool {
	if strings.TrimSpace(sourceID) == "" {
		return false
	}
	state := d.vm.state.GetUntracked()
	if state == nil || state.Document == nil {
		return false
	}
	for _, problem := range state.Document.Validation.Problems {
		if problem.Kind == domain.ConfigEntrySkillSource && strings.TrimSpace(problem.ID) == sourceID {
			return true
		}
	}
	return false
}

func (d *skillSourceDeleteState) openDelete(id, label string, duplicate, resolvable bool, sourceType string) {
	d.targetID.Set(id)
	d.label.Set(label)
	d.sourceType.Set(sourceType)
	d.duplicate.Set(duplicate)
	d.resolvable.Set(resolvable)
	d.open.Set(true)
}

func (d *skillSourceDeleteState) close() {
	d.open.Set(false)
	d.targetID.Set("")
	d.label.Set("")
	d.sourceType.Set("git")
	d.duplicate.Set(false)
	d.resolvable.Set(true)
}

func (d *skillSourceEditDialog) openDelete(id, label string, duplicate, resolvable bool, sourceType string) {
	d.deleteState.openDelete(id, label, duplicate, resolvable, sourceType)
}

func (d *skillSourceEditDialog) closeDelete() {
	if d.vm.running.GetUntracked() {
		return
	}
	d.deleteState.close()
}

func (d *skillSourceEditDialog) deleteBusy() bool {
	return d.vm.running.Get() || (d.deleteState.sourceType.Get() == "git" && d.vm.skillSourceLocked(d.deleteState.targetID.Get()))
}

func (d *skillSourceEditDialog) confirmDelete() {
	if d.vm.running.GetUntracked() || (d.deleteState.sourceType.GetUntracked() == "git" && d.vm.skillSourceLockedNow(d.deleteState.targetID.GetUntracked())) {
		return
	}
	id := d.deleteState.targetID.GetUntracked()
	label := d.deleteState.label.GetUntracked()
	if id == "" {
		return
	}
	api := d.api
	runAction(d.vm, d.cx, actionOptions[bool]{
		pageLock: true, reload: true, errorFallback: "删除来源 " + label + " 失败。",
		work: func() (bool, error) {
			_, err := api.DeleteSkillSource(id)
			return true, err
		},
		onError: func(message string, _ error) { d.vm.notifier.Error("source-delete-error", message) },
		onSuccess: func(bool) {
			d.deleteState.close()
		},
	})
}

func (d *skillSourceEditDialog) deleteDescription() string {
	if !d.deleteState.resolvable.Get() {
		return "这条来源解析不了，删除只移除登记：不会移除任何软链接，也不会删除来源目录里的任何内容。"
	}
	if d.deleteState.duplicate.Get() {
		return "这个名字下的来源登记不止一条：删除会把它们一并移除，并移除技能路径中指向该来源的软链接；不会删除来源目录里的原始 skills。"
	}
	return "删除后会移除技能路径中指向该来源的软链接，但不会删除来源目录里的原始 skills。"
}

func (d *skillSourceEditDialog) node() core.Node {
	discoveryFields := []core.Node{
		shared.ToolbarRow(
			ui.Button{
				Text:      "刷新预览",
				Busy:      func() bool { return d.preview.loading.Get() },
				BusyLabel: "刷新中...",
				Variant:   ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "source-edit-refresh-preview",
				Style:    core.Style{MinWidth: shared.BusyButtonMinWidth(ui.SizeSmall, "刷新中...")},
				Disabled: func() bool { return d.busy() || d.preview.loading.Get() },
				OnPress:  d.refreshPreview,
			},
			core.Dynamic(func(cx *core.Scope) core.Node {
				if d.preview.loading.Get() {
					return core.Group(nil)
				}
				return shared.Muted(discoverySummary(d.preview.discovery.Get()))
			}),
		),
		skillDiscoveryPreviewView(d.preview, func() string {
			if d.preview.loading.Get() {
				return "正在读取来源..."
			}
			return "先刷新预览。"
		}),
	}
	sourceFields := []core.Node{
		shared.Field(shared.FieldProps{
			Label: "描述", Placeholder: "一句话说明这个来源的用途，会显示在列表标题",
			TestID: "source-edit-description", Value: d.description.Get,
			OnChange: func(value string) { d.description.Set(value) }, Disabled: d.formBusy,
		}),
		core.Show{When: func() bool { return d.sourceType.Get() == "git" }, Then: func(*core.Scope) core.Node {
			return startRow(12,
				wideField(shared.Field(shared.FieldProps{
					Label: "Git 仓库", TestID: "source-edit-repo", Value: d.repo.Get,
					OnChange: func(string) {}, Readonly: true, Disabled: d.formBusy,
				})),
				halfField(shared.Field(shared.FieldProps{
					Label: "分支", TestID: "source-edit-ref", Value: d.ref.Get,
					OnChange: func(value string) { d.ref.Set(value) }, Disabled: d.formBusy,
				})),
			)
		}},
		core.Show{When: func() bool { return d.sourceType.Get() != "git" }, Then: func(*core.Scope) core.Node {
			return shared.Field(shared.FieldProps{
				Label: "来源目录", TestID: "source-edit-root", Value: d.rootPath.Get,
				OnChange: func(string) {}, Readonly: true, Disabled: d.formBusy,
			})
		}},
	}
	rulesFields := []core.Node{
		startRow(12,
			halfField(shared.Field(shared.FieldProps{
				Label: "匹配名称", Placeholder: "按技能名称匹配，如 agent-*,draft-*",
				TestID: "source-edit-name-patterns",
				Value:  d.preview.nameText.Get,
				OnChange: func(value string) {
					d.updatePatterns(value, d.preview.pathText.GetUntracked())
				},
				Disabled: d.formBusy,
			})),
			halfField(shared.Field(shared.FieldProps{
				Label: "匹配路径", Placeholder: "按技能路径匹配，如 python/*,docs/*",
				TestID: "source-edit-path-patterns",
				Value:  d.preview.pathText.Get,
				OnChange: func(value string) {
					d.updatePatterns(d.preview.nameText.GetUntracked(), value)
				},
				Disabled: d.formBusy,
			})),
		),
	}
	body := []core.Node{
		shared.FieldErrorFunc(func() string { return d.preview.err.Get() }, "source-edit-dialog-error"),
		shared.StackGap(16,
			shared.FormGroup(shared.FormGroupProps{Title: "来源信息", TestID: "source-edit-source-group", Children: sourceFields}),
			shared.FormGroup(shared.FormGroupProps{Title: "匹配规则", TestID: "source-edit-rules-group", Children: rulesFields}),
			shared.FormGroup(shared.FormGroupProps{Title: "发现结果", TestID: "source-edit-discovery-group", Children: discoveryFields}),
		),
	}
	form := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.open.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.close()
			}
		},
		TestID:      "source-edit-dialog",
		CloseTestID: "source-edit-close",
		Width:       shared.DialogWidthMedium,
		Busy:        d.modalBusy,
		Eyebrow:     "Source",
		TitleFunc:   func() string { return "编辑导入来源: " + d.label.Get() },
		Body:        body,
		Footer: []core.Node{
			ui.Button{Text: "删除来源", Variant: ui.ButtonDanger, TestID: "source-edit-delete", Disabled: d.formBusy, OnPress: d.deleteFromEdit},
			shared.Spacer(),
			ui.Button{
				Text: "保存", BusyLabel: "保存中...",
				Variant: ui.ButtonPrimary, TestID: "source-edit-submit",
				Disabled: d.formBusy, Busy: func() bool { return d.loading.Get() },
				Style:   core.Style{MinWidth: shared.BusyButtonMinWidth(ui.SizeDefault, "保存中...")},
				OnPress: d.submit,
			},
		},
	})
	deleteDialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.deleteState.open.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.closeDelete()
			}
		},
		TestID:          "source-delete-dialog",
		Width:           shared.DialogWidthNarrow,
		Role:            core.RoleAlertDialog,
		Eyebrow:         "Source",
		TitleFunc:       func() string { return "删除来源: " + d.deleteState.label.Get() },
		DescriptionFunc: d.deleteDescription,
		Busy:            func() bool { return d.vm.running.Get() },
		Footer: confirmFooter(d.deleteBusy, true, func() string {
			return "确认删除"
		}, "删除中...", d.closeDelete, d.confirmDelete),
	})
	return core.Group{form, deleteDialog}
}

type skillExportDialog struct {
	cx        *core.Scope
	open      *core.Signal[bool]
	jsonText  *core.Signal[string]
	copyLabel *core.Signal[string]
	timerStop func() bool
}

func newSkillExportDialog(cx *core.Scope) *skillExportDialog {
	return &skillExportDialog{
		cx:        cx,
		open:      core.NewSignal(cx, false),
		jsonText:  core.NewSignal(cx, ""),
		copyLabel: core.NewSignal(cx, "复制 JSON"),
	}
}

func (d *skillExportDialog) stopTimer() {
	if d.timerStop != nil {
		d.timerStop()
		d.timerStop = nil
	}
}

func (d *skillExportDialog) openWith(sources []domain.SkillSourceConfigView) {
	text, ok := buildSkillSourcesBatchJSON(sources)
	if !ok {
		return
	}
	d.stopTimer()
	d.jsonText.Set(text)
	d.copyLabel.Set("复制 JSON")
	d.open.Set(true)
}

func (d *skillExportDialog) close() {
	d.stopTimer()
	d.copyLabel.Set("复制 JSON")
	d.jsonText.Set("")
	d.open.Set(false)
}

func (d *skillExportDialog) copyJSON() {
	text := d.jsonText.GetUntracked()
	if text == "" {
		return
	}
	ok := true
	func() {
		defer func() {
			if recover() != nil {
				ok = false
			}
		}()
		d.cx.SetClipboard(text, core.ClipboardOptions{Sensitive: true})
	}()
	d.stopTimer()
	if ok {
		d.copyLabel.Set("已复制")
	} else {
		d.copyLabel.Set("复制失败")
	}
	label := d.copyLabel
	d.cx.Run(func() {
		d.timerStop = d.cx.AfterFunc(1500*time.Millisecond, func() {
			d.timerStop = nil
			label.Set("复制 JSON")
		})
	})
}

func (d *skillExportDialog) node() core.Node {
	return shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.open.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.close()
			}
		},
		TestID:      "source-export-dialog",
		CloseTestID: "source-export-close",
		Width:       shared.DialogWidthMedium,
		Eyebrow:     "Source",
		Title:       "导出批量导入 JSON",
		Body: []core.Node{
			shared.Muted("导出当前搜索可见的远端来源；复制保存为 JSON 文件，或在「新增来源 → 批量 Git」中直接粘贴。"),
			shared.Inset(shared.InsetProps{Children: []core.Node{
				core.Func(func(cx *core.Scope) core.Node {
					return core.Text{
						TestID: "source-export-json", ContentFunc: d.jsonText.Get, Selectable: core.SelectableOn, Style: ui.TypeCode.Merge(core.Style{Color: core.ColorText}),
					}
				}),
			}}),
		},
		Footer: []core.Node{
			ui.Button{
				TextFunc: func() string { return d.copyLabel.Get() },
				Variant:  ui.ButtonPrimary, TestID: "source-export-copy",
				Disabled: func() bool { return d.jsonText.Get() == "" },
				OnPress:  d.copyJSON,
			},
		},
	})
}
