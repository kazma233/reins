package providers

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

func (w *workspace) buildFetchModelsDialog(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	loading := func() bool { return w.fetchLoading.Get() }
	closeDialog := func() { w.closeFetchModelsDialog() }
	confirmCount := func() int { return len(w.selectedFetchedModels()) }
	content := core.Dynamic(func(cx *core.Scope) core.Node {
		if w.fetchLoading.Get() {
			return shared.EmptyState("拉取中…", "provider-fetch-loading")
		}
		if w.fetchError.Get() != "" {
			nodes := []core.Node{
				shared.LoadErrorBox(
					func() string { return w.fetchError.Get() },
					func() bool { return w.fetchLoading.Get() },
					"重试", w.retryFetchModels, "provider-fetch-error",
				),
			}
			attempts := w.fetchAttempts.Get()
			if len(attempts) > 0 {
				items := make([]core.Node, 0, len(attempts))
				for i, attempt := range attempts {
					attemptCopy := attempt
					items = append(items, core.View{
						TestID: "provider-fetch-attempt-" + itoa(i),
						Children: []core.Node{shared.StackGap(2,
							core.Text{Content: "GET " + attemptCopy.URL, Style: ui.TypeCode, StyleFunc: ui.Colored(colors.Text)},
							core.Text{Content: describeAttempt(attemptCopy), Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
						)},
					})
				}
				nodes = append(nodes, core.View{
					TestID: "provider-fetch-attempts",
					Children: []core.Node{shared.StackGap(4,
						core.Text{
							ContentFunc: func() string { return "实际请求（" + itoa(len(w.fetchAttempts.Get())) + " 次）" },
							Style:       ui.TypeLabel,
							StyleFunc:   ui.Colored(colors.Muted),
						},
						shared.StackGap(6, items...),
					)},
				})
			}
			return shared.StackGap(10, nodes...)
		}
		models := w.fetchModels.Get()
		if len(models) == 0 {
			return core.View{
				TestID: "provider-fetch-empty",
				Children: []core.Node{shared.StackGap(10,
					core.Text{Content: "提供商返回了空的模型列表。", Style: ui.TypeBody, StyleFunc: ui.Colored(colors.Muted)},
					shared.ToolbarRow(ui.Button{Text: "重试", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, OnPress: w.retryFetchModels, TestID: "provider-fetch-retry"}),
				)},
			}
		}
		existing := w.fetchExistingIDs.Get()
		items := make([]selectionItem, 0, len(models))
		for _, model := range models {
			name := ""
			if model.Name != nil {
				name = *model.Name
			}
			disabled := hasModelId(existing, model.ID)
			items = append(items, selectionItem{ID: model.ID, Name: name, Disabled: disabled, DisabledText: "已在模型目录"})
		}
		urlTab := core.View{
			TestID: "provider-fetch-url",
			Children: []core.Node{core.Text{ContentFunc: func() string { return "拉取地址：" + w.fetchURL.Get() },
				Style: ui.TypeCode, StyleFunc: ui.Colored(colors.Muted)}},
		}
		return shared.StackGap(10,
			urlTab,
			modelSelectionList{
				Items:     items,
				Selected:  func() []string { return w.fetchSelected.Get() },
				OnChange:  w.setFetchSelected,
				Loading:   func() bool { return w.fetchLoading.Get() },
				EmptyText: "提供商返回了空的模型列表。",
				TestID:    "provider-fetch-model-list",
			},
		)
	})
	footer := []core.Node{
		ui.Button{
			TextFunc: func() string { return "加入已选（" + itoa(confirmCount()) + "）" },
			Variant:  ui.ButtonPrimary,
			Disabled: func() bool { return w.fetchLoading.Get() || confirmCount() == 0 },
			OnPress:  w.confirmFetchModels,
			TestID:   "provider-fetch-confirm",
		},
	}
	return shared.Dialog(shared.DialogProps{
		Open: func() bool { return w.fetchOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				closeDialog()
			}
		},
		TestID:      "provider-fetch-dialog",
		Title:       "选择要加入的模型",
		Eyebrow:     "从提供商拉取",
		Busy:        loading,
		Width:       shared.DialogWidthMedium,
		Body:        []core.Node{content},
		Footer:      footer,
		CloseTestID: "provider-fetch-close",
	})
}

func (w *workspace) buildManualModelDialog(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	loading := func() bool { return w.runningAction.Get() }
	closeDialog := func() { w.closeManualModelDialog() }
	draft := func() ProviderModelForm {
		current := w.manualDraft.Get()
		if current == nil {
			return ProviderModelForm{}
		}
		return *current
	}
	hint := func() string {
		if w.manualModelsDevProviderID() != "" && strings.TrimSpace(draft().ID) != "" {
			return ""
		}
		return "请先填写提供商 ID 与模型 ID。"
	}
	idField := shared.StackGap(4,
		core.Text{Content: "模型 ID", Style: ui.TypeLabel, StyleFunc: ui.Colored(colors.Text)},
		ui.Input{
			Value: func() string { return draft().ID }, OnChange: w.setManualID, AutoFocus: true,
			Disabled: loading, Invalid: func() bool { return w.manualIDError.Get() != "" },
			Label: "模型 ID", TestID: "manual-model-id",
		},
		shared.FieldErrorFunc(func() string { return w.manualIDError.Get() }, "provider-model-id-error"),
	)
	labelField := shared.Field(shared.FieldProps{
		Label: "显示名", TestID: "manual-model-label",
		Value: func() string { return draft().Label }, OnChange: w.setManualLabel, Disabled: loading,
	})
	completeButton := shared.Tooltip{
		TextFunc: hint,
		Trigger: ui.Button{
			Text: "从 models.dev 补全", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
			Disabled: func() bool {
				return loading() || w.manualModelsDevProviderID() == "" || strings.TrimSpace(draft().ID) == ""
			},
			OnPress: func() {
				providerID := w.manualModelsDevProviderID()
				modelID := strings.TrimSpace(draft().ID)
				if providerID != "" && modelID != "" {
					w.openModelsDevDialog(manualModelsDevTarget, providerID, modelID)
				}
			},
			TestID: "manual-model-modelsdev",
		},
	}
	contextField := shared.Field(shared.FieldProps{
		Label: "上下文窗口", TestID: "manual-model-context",
		Value: func() string {
			model := draft()
			return nullableIntInputText(model.ContextWindowText, model.ContextWindow)
		},
		OnChange: func(value string) {
			w.setManualContextWindow(value)
		},
		Error: func() string {
			return nullableIntInputError(draft().ContextWindowText)
		},
		Disabled: loading,
	})
	maxField := shared.Field(shared.FieldProps{
		Label: "最大输出", TestID: "manual-model-max-output",
		Value: func() string {
			model := draft()
			return nullableIntInputText(model.MaxOutputTokensText, model.MaxOutputTokens)
		},
		OnChange: func(value string) {
			w.setManualMaxOutputTokens(value)
		},
		Error: func() string {
			return nullableIntInputError(draft().MaxOutputTokensText)
		},
		Disabled: loading,
	})
	imagesField := shared.StackGap(4,
		core.Text{Content: "图像输入", Style: ui.TypeLabel, StyleFunc: ui.Colored(colors.Text)},
		ui.Select[string]{
			Options: triStateUIOptions(), Value: func() string { return triStateValue(draft().SupportsImages) },
			OnChange: func(value string) { w.setManualSupportsImages(triStateFromValue(value)) },
			Disabled: loading, Label: "图像输入", TestID: "manual-model-images",
			Style: core.Style{Width: core.Pct(100)},
		},
	)
	reasoningField := shared.StackGap(4,
		core.Text{Content: "推理能力", Style: ui.TypeLabel, StyleFunc: ui.Colored(colors.Text)},
		ui.Select[string]{
			Options: triStateUIOptions(), Value: func() string { return triStateValue(draft().Reasoning) },
			OnChange: func(value string) { w.setManualReasoning(triStateFromValue(value)) },
			Disabled: loading, Label: "推理能力", TestID: "manual-model-reasoning",
			Style: core.Style{Width: core.Pct(100)},
		},
	)
	levelsField := reasoningLevelsControl{
		RowKey: "manual",
		Disabled: func() bool {
			model := draft()
			return loading() || model.Reasoning == nil || !*model.Reasoning
		},
		Levels:   func() []domain.ReasoningLevel { return draft().ReasoningLevels },
		OnChange: w.setManualReasoningLevels,
		Label:    "思考等级",
		TestID:   "manual-model-levels",
	}
	fieldGrid := shared.Grid(280, 12, idField, labelField, contextField, maxField)
	capGrid := shared.Grid(180, 12, imagesField, reasoningField, levelsField)
	hintText := "元数据（上下文窗口、最大输出、图像、思考等级）会随应用写入目标工具；缺失时对应工具可能展示能力警告。"
	return shared.Dialog(shared.DialogProps{
		Open: func() bool { return w.manualOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				closeDialog()
			}
		},
		TestID:  "provider-model-dialog",
		Title:   "新增模型",
		Eyebrow: "手工新增",
		Busy:    loading,
		Width:   shared.DialogWidthMedium,
		Body: []core.Node{
			fieldGrid,
			completeButton,
			shared.Muted(hintText),
			capGrid,
		},
		Footer: []core.Node{ui.Button{
			Text: "加入", Variant: ui.ButtonPrimary, Disabled: loading, OnPress: w.confirmManualModel, TestID: "manual-model-confirm",
		}},
		CloseTestID: "provider-model-close",
	})
}

func (w *workspace) buildModelsDevDialog(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	closeDialog := func() { w.closeModelsDevDialog() }
	titleFunc := func() string {
		id := w.modelsDevModelID.Get()
		if !w.modelsDevLoading.Get() && w.modelsDevError.Get() == "" && len(w.modelsDevCandidates.Get()) > 0 {
			return "「" + id + "」有多个匹配来源"
		}
		return "「" + id + "」"
	}
	content := core.Dynamic(func(cx *core.Scope) core.Node {
		if w.modelsDevLoading.Get() {
			return shared.EmptyState("获取数据中…", "modelsdev-loading")
		}
		if w.modelsDevError.Get() != "" {
			return shared.LoadErrorBox(
				func() string { return w.modelsDevError.Get() },
				func() bool { return w.modelsDevLoading.Get() },
				"重试", w.retryModelsDevFetch, "modelsdev-error",
			)
		}
		candidates := w.modelsDevCandidates.Get()
		if len(candidates) > 0 {
			radios := make([]core.Node, 0, len(candidates))
			for i, candidate := range candidates {
				index := i
				candidateCopy := candidate
				text := candidateCopy.Provider + " · " + candidateCopy.ModelID
				if candidateCopy.Label != nil && *candidateCopy.Label != "" {
					text += " · " + *candidateCopy.Label
				}
				radios = append(radios, ui.Radio{
					Text: text,
					Checked: func() bool {
						return w.modelsDevSelected.Get() == index
					},
					OnChange: func(checked bool) {
						if checked {
							w.selectModelsDevCandidate(index)
						}
					},
					TestID: "modelsdev-candidate-" + itoa(index),
				})
			}
			return shared.StackGap(10,
				shared.Muted("models.dev 返回多个匹配，请选择实际的来源提供商；确认后预填该行的空缺元数据。"),
				ui.RadioGroup{Label: "来源提供商", TestID: "modelsdev-candidates", Children: radios},
			)
		}
		return core.View{
			TestID: "modelsdev-not-found",
			Children: []core.Node{shared.StackGap(10,
				core.Text{Content: "models.dev 未找到该模型。", Style: ui.TypeBody, StyleFunc: ui.Colored(colors.Muted)},
				shared.ToolbarRow(ui.Button{Text: "重试", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, OnPress: w.retryModelsDevFetch, TestID: "modelsdev-retry"}),
			)},
		}
	})
	confirmDisabled := func() bool {
		return w.modelsDevLoading.Get() || w.modelsDevError.Get() != "" || len(w.modelsDevCandidates.Get()) == 0
	}
	return shared.Dialog(shared.DialogProps{
		Open: func() bool { return w.modelsDevOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				closeDialog()
			}
		},
		TestID:    "modelsdev-complete-dialog",
		TitleFunc: titleFunc,
		Eyebrow:   "从 models.dev 补全",
		Width:     shared.DialogWidthMedium,
		Body:      []core.Node{content},
		Footer: []core.Node{ui.Button{
			Text: "使用该来源补全", Variant: ui.ButtonPrimary, Disabled: confirmDisabled,
			OnPress: w.confirmModelsDevCandidate, TestID: "modelsdev-confirm",
		}},
		CloseTestID: "modelsdev-close",
	})
}
