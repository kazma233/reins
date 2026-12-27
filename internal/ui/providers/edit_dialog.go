package providers

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

func (w *workspace) editFormValue() ProviderFormState {
	form := w.editForm.Get()
	if form == nil {
		return emptyProviderForm()
	}
	return *form
}

func (w *workspace) modelValue(rowKey string) ProviderModelForm {
	form := w.editForm.Get()
	if form == nil {
		return ProviderModelForm{}
	}
	if row := findModelRow(form.Models, rowKey); row != nil {
		return *row
	}
	return ProviderModelForm{}
}

func (w *workspace) formModelsDevProviderID() string {
	form := w.editFormValue()
	if form.OriginalProviderID != nil {
		return strings.TrimSpace(*form.OriginalProviderID)
	}
	return strings.TrimSpace(form.ProviderID)
}

func protocolUIOptions() []ui.Option[domain.ProviderProtocol] {
	options := make([]ui.Option[domain.ProviderProtocol], 0, len(protocolOptions))
	for _, option := range protocolOptions {
		options = append(options, ui.Option[domain.ProviderProtocol]{Value: option.Value, Label: option.Label})
	}
	return options
}

func triStateUIOptions() []ui.Option[string] {
	options := make([]ui.Option[string], 0, len(triStateOptions))
	for _, option := range triStateOptions {
		options = append(options, ui.Option[string]{Value: option.Value, Label: option.Label})
	}
	return options
}

func (w *workspace) buildEditDialog(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	loading := func() bool { return w.runningAction.Get() }
	closeDialog := func() {
		if !loading() {
			w.closeEditDialog()
		}
	}
	titleFunc := func() string {
		if !w.editCreating.Get() {
			return "编辑提供商"
		}
		if w.editStep.Get() == 1 {
			return "新增提供商"
		}
		return "新增提供商 · 模型目录"
	}
	apiKeyHint := func() string {
		form := w.editFormValue()
		if form.OriginalProviderID == nil {
			return "明文写入 providers.yaml，不加密；留空表示不设置。"
		}
		if w.editKeyPresent.Get() {
			return "当前已存 Key（明文显示）；修改后保存将覆盖，清空保存即删除。"
		}
		return "未设置。填写后随保存明文写入 providers.yaml。"
	}
	formError := shared.FieldErrorFunc(func() string { return w.editForm.Get().Errors.Form }, "provider-form-error")
	flowHint := core.Show{When: func() bool {
		form := w.editForm.Get()
		return w.editCreating.Get() && w.editStep.Get() == 2 && form != nil && form.OriginalProviderID != nil && *form.OriginalProviderID != ""
	}, Then: func(*core.Scope) core.Node {
		return core.Text{TestID: "provider-create-flow-hint", ContentFunc: func() string {
			form := w.editFormValue()
			if form.OriginalProviderID == nil {
				return ""
			}
			return "提供商 " + *form.OriginalProviderID + " 已保存，请继续设置模型目录。"
		}, Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)}
	}}
	showMeta := core.Show{When: func() bool {
		return !w.editCreating.Get() || w.editStep.Get() == 1
	}, Then: func(cx *core.Scope) core.Node {
		return w.buildEditMetaSection(cx, apiKeyHint)
	}}
	showModels := core.Show{When: func() bool {
		return !w.editCreating.Get() || w.editStep.Get() == 2
	}, Then: func(cx *core.Scope) core.Node {
		return w.buildEditModelsSection(cx)
	}}
	restingLabel := func() string {
		if w.editCreating.Get() && w.editStep.Get() == 1 {
			return "下一步"
		}
		if w.editCreating.Get() {
			return "完成"
		}
		return "保存"
	}
	footerChildren := make([]core.Node, 0, 3)
	if !w.editCreating.GetUntracked() {
		footerChildren = append(footerChildren,
			ui.Button{
				Text: "删除提供商", Variant: ui.ButtonDanger, TestID: "provider-delete-open",
				Disabled: loading, OnPress: w.requestDeleteProviderFromEdit,
			},
			shared.Spacer(),
		)
	}
	footerChildren = append(footerChildren, ui.Button{
		TextFunc: restingLabel, BusyLabel: "保存中…", Variant: ui.ButtonPrimary, Disabled: loading, Busy: loading,
		Style:   core.Style{MinWidth: shared.BusyButtonMinWidth(ui.SizeDefault, "保存中…")},
		OnPress: w.confirmEditProvider, TestID: "provider-edit-confirm",
	})
	return shared.Dialog(shared.DialogProps{
		Open: func() bool { return w.editOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				closeDialog()
			}
		},
		TestID:      "provider-edit-dialog",
		TitleFunc:   titleFunc,
		Eyebrow:     "聚合提供商",
		Busy:        loading,
		Width:       shared.DialogWidthMedium,
		Body:        []core.Node{flowHint, formError, showMeta, showModels},
		Footer:      footerChildren,
		CloseTestID: "provider-edit-close",
	})
}

func (w *workspace) buildEditMetaSection(cx *core.Scope, apiKeyHint func() string) core.Node {
	colors := ui.ColorsOf(cx)
	loading := func() bool { return w.runningAction.Get() }
	idField := shared.Field(shared.FieldProps{
		Label:  "ID *",
		Tip:    "唯一标识，保存后不可修改（纯本地标识，Key 存同一份 providers.yaml 的条目里）。只允许小写字母、数字和 -，不能以 reins- 开头。",
		TestID: "provider-id",
		Value:  func() string { return w.editFormValue().ProviderID },
		OnChange: func(value string) {
			w.setProviderIDInput(value)
		},
		Disabled: func() bool {
			form := w.editForm.Get()
			return loading() || (form != nil && form.OriginalProviderID != nil)
		},
		Error: func() string { return w.editForm.Get().Errors.ProviderID },
	})
	labelField := shared.Field(shared.FieldProps{
		Label:    "名称 *",
		Tip:      "提供商显示名，可随时修改。",
		TestID:   "provider-label",
		Value:    func() string { return w.editFormValue().Label },
		OnChange: w.setProviderLabelInput,
		Disabled: loading,
		Error:    func() string { return w.editForm.Get().Errors.Label },
	})
	protocolField := shared.StackGap(4,
		shared.RowGap(4,
			core.Text{Content: "协议", Style: ui.TypeLabel, StyleFunc: ui.Colored(colors.Text)},
			shared.InfoTip("决定写入各工具时的接口形态。"),
		),
		ui.Select[domain.ProviderProtocol]{
			Options: protocolUIOptions(), Value: func() domain.ProviderProtocol { return w.editFormValue().Protocol },
			OnChange: w.setProviderProtocolInput, Disabled: loading, Label: "协议", TestID: "provider-protocol",
			Style: core.Style{Width: core.Pct(100)},
		},
	)
	baseURLField := shared.Field(shared.FieldProps{
		Label:    "Base URL *",
		Tip:      "聚合提供商的 API 根地址，例如 https://openrouter.ai/api/v1。",
		TestID:   "provider-base-url",
		Value:    func() string { return w.editFormValue().BaseURL },
		OnChange: w.setProviderBaseURLInput,
		Disabled: loading,
		Error:    func() string { return w.editForm.Get().Errors.BaseURL },
	})
	apiKeyField := shared.StackGap(4,
		shared.RowGap(4,
			core.Text{Content: "API Key（可选）", Style: ui.TypeLabel, StyleFunc: ui.Colored(colors.Text)},
			shared.InfoTipFunc(apiKeyHint),
		),
		shared.SecretInput(
			func() string { return w.editFormValue().APIKey },
			w.setProviderAPIKeyInput,
			"", "", "provider-api-key", loading,
		),
	)
	grid := core.View{
		TestID: "provider-edit-meta",
		Children: []core.Node{shared.StackGap(12,
			shared.Grid(280, 12, idField, labelField, protocolField, baseURLField),
			apiKeyField,
		)},
	}
	return grid
}

func (w *workspace) buildEditModelsSection(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	loading := func() bool { return w.runningAction.Get() }
	header := shared.ToolbarRow(
		ui.HStack{Gap: 4, Children: []core.Node{
			core.Text{Content: "模型目录", Style: ui.TypeTitle, StyleFunc: ui.Colored(colors.Text)},
			shared.InfoTip("元数据（上下文窗口、最大输出、图像、思考等级）会随应用写入目标工具；缺失时对应工具可能展示能力警告。"),
		}},
		shared.Spacer(),
		ui.Button{
			Text: "从提供商拉取", Variant: ui.ButtonPrimary, Size: ui.SizeSmall,
			Disabled: loading, OnPress: w.openFetchModelsDialog, TestID: "provider-open-fetch",
		},
		ui.Button{
			Text: "手工新增", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
			Disabled: loading, OnPress: w.openManualModelDialog, TestID: "provider-open-manual",
		},
	)
	modelsError := shared.FieldErrorFunc(func() string { return w.editForm.Get().Errors.Models }, "provider-models-error")
	rows := core.Each(
		func() []ProviderModelForm {
			form := w.editForm.Get()
			if form == nil {
				return nil
			}
			return form.Models
		},
		func(model ProviderModelForm) string { return model.RowKey },
		func(cx *core.Scope, item func() ProviderModelForm, _ func() int) core.Node {
			rowKey := item().RowKey
			return w.buildModelRow(cx, rowKey)
		},
	)
	empty := core.Show{When: func() bool {
		form := w.editForm.Get()
		return form == nil || len(form.Models) == 0
	}, Then: func(*core.Scope) core.Node {
		return core.Text{TestID: "provider-models-empty", Content: "还没有模型。可以从提供商拉取，或手工新增。",
			Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)}
	}}
	return core.View{
		TestID:   "provider-edit-models",
		Children: []core.Node{shared.StackGap(10, header, modelsError, rows, empty)},
	}
}

func (w *workspace) buildModelRow(cx *core.Scope, rowKey string) core.Node {
	colors := ui.ColorsOf(cx)
	loading := func() bool { return w.runningAction.Get() }
	modelLabel := func() string {
		model := w.modelValue(rowKey)
		if model.ID == "" {
			return "未命名模型"
		}
		return model.ID
	}
	hint := func() string {
		if w.formModelsDevProviderID() != "" && strings.TrimSpace(w.modelValue(rowKey).ID) != "" {
			return ""
		}
		return "请先填写提供商 ID 与模型 ID。"
	}
	header := ui.ListRow{
		Leading: ui.IconOf(func() *core.SVG {
			if w.isModelRowExpanded(rowKey) {
				return lucide.ChevronDown()
			}
			return lucide.ChevronRight()
		}, 14, colors.Muted),
		TitleFunc: modelLabel,
		LabelFunc: modelLabel,
		OnPress:   func() { w.toggleModelRowExpanded(rowKey) },
		TestID:    "provider-model-row-toggle-" + rowKey,
		Trailing: core.Dynamic(func(cx *core.Scope) core.Node {
			nodes := make([]core.Node, 0, 4)
			chips := modelCapabilityChips(w.modelValue(rowKey))
			if len(chips) > 0 {
				chipNodes := make([]core.Node, 0, len(chips))
				for _, chip := range chips {
					chipNodes = append(chipNodes, shared.Badge(chip, shared.ToneNeutral))
				}
				nodes = append(nodes, core.View{
					TestID:   "provider-model-chips-" + rowKey,
					Children: []core.Node{shared.Wrap(chipNodes...)},
				})
			}
			nodes = append(nodes,
				shared.Tooltip{
					TextFunc: hint,
					Trigger: ui.Button{
						Text: "自动补全", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
						Disabled: func() bool {
							return loading() || w.formModelsDevProviderID() == "" || strings.TrimSpace(w.modelValue(rowKey).ID) == ""
						},
						OnPress: func() {
							prov := w.formModelsDevProviderID()
							id := strings.TrimSpace(w.modelValue(rowKey).ID)
							if prov != "" && id != "" {
								w.openModelsDevDialog(rowKey, prov, id)
							}
						},
						TestID: "provider-model-modelsdev-" + rowKey,
					},
				},
				ui.Button{
					Text: "移除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
					Disabled: loading, OnPress: func() { w.removeModelRow(rowKey) },
					TestID: "provider-model-remove-" + rowKey,
				},
			)
			return core.View{
				Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexShrink: core.NoShrink},
				Children: nodes,
			}
		}),
	}
	expanded := core.Show{When: func() bool { return w.isModelRowExpanded(rowKey) }, Then: func(cx *core.Scope) core.Node {
		return w.buildModelRowEditor(cx, rowKey)
	}}
	return core.View{TestID: "provider-model-row-" + rowKey, Children: []core.Node{shared.Stack(header, expanded)}}
}

func (w *workspace) buildModelRowEditor(cx *core.Scope, rowKey string) core.Node {
	colors := ui.ColorsOf(cx)
	loading := func() bool { return w.runningAction.Get() }
	idInput := shared.Field(shared.FieldProps{
		Label: "模型 ID", TestID: "provider-model-id-" + rowKey,
		Value: func() string { return w.modelValue(rowKey).ID }, OnChange: func(value string) {
			w.updateModelRow(rowKey, func(m *ProviderModelForm) { m.ID = value })
		}, Disabled: loading,
	})
	labelInput := shared.Field(shared.FieldProps{
		Label: "显示名", TestID: "provider-model-label-" + rowKey,
		Value: func() string { return w.modelValue(rowKey).Label }, OnChange: func(value string) {
			w.updateModelRow(rowKey, func(m *ProviderModelForm) { m.Label = value })
		}, Disabled: loading,
	})
	zero := 0.0
	minZero := func() *float64 { return &zero }
	contextInput := shared.NumberField(shared.NumberFieldProps{
		Label: "上下文窗口", TestID: "provider-model-context-" + rowKey,
		Value: func() *float64 { return int64PtrToFloatPtr(w.modelValue(rowKey).ContextWindow) },
		OnChange: func(value *float64) {
			parsed := numberInputFloatToInt64(value)
			w.updateModelRow(rowKey, func(m *ProviderModelForm) { m.ContextWindow = parsed })
		},
		Min: minZero, Step: 1, Snap: true, Precision: 1, Disabled: loading,
	})
	maxInput := shared.NumberField(shared.NumberFieldProps{
		Label: "最大输出", TestID: "provider-model-max-output-" + rowKey,
		Value: func() *float64 { return int64PtrToFloatPtr(w.modelValue(rowKey).MaxOutputTokens) },
		OnChange: func(value *float64) {
			parsed := numberInputFloatToInt64(value)
			w.updateModelRow(rowKey, func(m *ProviderModelForm) { m.MaxOutputTokens = parsed })
		},
		Min: minZero, Step: 1, Snap: true, Precision: 1, Disabled: loading,
	})
	imagesSelect := shared.StackGap(4,
		core.Text{Content: "图像输入", Style: ui.TypeLabel, StyleFunc: ui.Colored(colors.Text)},
		ui.Select[string]{
			Options: triStateUIOptions(),
			Value:   func() string { return triStateValue(w.modelValue(rowKey).SupportsImages) },
			OnChange: func(value string) {
				parsed := triStateFromValue(value)
				w.updateModelRow(rowKey, func(m *ProviderModelForm) { m.SupportsImages = parsed })
			}, Disabled: loading, Label: "图像输入", TestID: "provider-model-images-" + rowKey,
			Style: core.Style{Width: core.Pct(100)},
		},
	)
	reasoningSelect := shared.StackGap(4,
		core.Text{Content: "推理能力", Style: ui.TypeLabel, StyleFunc: ui.Colored(colors.Text)},
		ui.Select[string]{
			Options: triStateUIOptions(),
			Value:   func() string { return triStateValue(w.modelValue(rowKey).Reasoning) },
			OnChange: func(value string) {
				parsed := triStateFromValue(value)
				w.updateModelRow(rowKey, func(m *ProviderModelForm) { applyReasoningTriState(m, parsed) })
			}, Disabled: loading, Label: "推理能力", TestID: "provider-model-reasoning-" + rowKey,
			Style: core.Style{Width: core.Pct(100)},
		},
	)
	levels := reasoningLevelsControl{
		RowKey: rowKey,
		Disabled: func() bool {
			model := w.modelValue(rowKey)
			return loading() || model.Reasoning == nil || !*model.Reasoning
		},
		Levels: func() []domain.ReasoningLevel { return w.modelValue(rowKey).ReasoningLevels },
		OnChange: func(levels []domain.ReasoningLevel) {
			w.updateModelRow(rowKey, func(m *ProviderModelForm) { m.ReasoningLevels = levels })
		},
	}
	fieldGrid := shared.Grid(280, 12, idInput, labelInput, contextInput, maxInput)
	capGrid := shared.Grid(180, 12, imagesSelect, reasoningSelect, levels)
	return core.View{
		TestID:   "provider-model-editor-" + rowKey,
		Style:    core.Style{Padding: core.Edges{Left: listRowTitleIndent, Right: 8, Top: 2, Bottom: 4}, MinWidth: core.Pt(0)},
		Children: []core.Node{shared.StackGap(10, fieldGrid, capGrid)},
	}
}

type reasoningLevelsControl struct {
	RowKey   string
	Disabled func() bool
	Levels   func() []domain.ReasoningLevel
	OnChange func([]domain.ReasoningLevel)
	Label    string
	TestID   string
}

func (c reasoningLevelsControl) Render(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	label := c.Label
	if label == "" {
		label = "思考等级"
	}
	testID := c.TestID
	if testID == "" {
		testID = "provider-model-levels-" + c.RowKey
	}
	disabled := func() bool { return c.Disabled != nil && c.Disabled() }
	levels := make([]shared.MultiSelectOption[domain.ReasoningLevel], 0, len(domain.AllReasoningLevels()))
	for _, level := range domain.AllReasoningLevels() {
		levelCopy := level
		levels = append(levels, shared.MultiSelectOption[domain.ReasoningLevel]{
			Value: levelCopy, Label: reasonLevelLabel(levelCopy), Summary: reasoningLevelLabel(levelCopy),
			TestID: "reasoning-level-" + string(levelCopy),
		})
	}
	return shared.StackGap(4,
		core.Text{Content: label, Style: ui.TypeLabel, StyleFunc: ui.Colored(colors.Text)},
		shared.MultiSelect[domain.ReasoningLevel]{
			Options:     levels,
			Value:       c.Levels,
			Placeholder: "未设置",
			Label:       label,
			TestID:      testID,
			Disabled:    disabled,
			OnChange: func(selected []domain.ReasoningLevel) {
				if c.OnChange == nil {
					return
				}
				if len(selected) == 0 {
					c.OnChange(nil)
					return
				}
				c.OnChange(selected)
			},
		},
	)
}

func reasonLevelLabel(level domain.ReasoningLevel) string {
	return reasoningLevelOptionLabel(level)
}
