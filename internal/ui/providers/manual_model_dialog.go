package providers

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

func (w *pane) buildManualModelDialog() core.Node {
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
		core.Text{Content: "模型 ID", Style: ui.TypeLabel.Merge(core.Style{Color: core.ColorText})},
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
			Text: "自动补全", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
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
	zero := 0.0
	minZero := func() *float64 { return &zero }
	contextField := shared.NumberField(shared.NumberFieldProps{
		Label: "上下文窗口", TestID: "manual-model-context",
		Value: func() *float64 { return int64PtrToFloatPtr(draft().ContextWindow) },
		OnChange: func(value *float64) {
			w.setManualContextWindow(numberInputFloatToInt64(value))
		},
		Min: minZero, Step: 1, Snap: true, Precision: 1, Disabled: loading,
	})
	maxField := shared.NumberField(shared.NumberFieldProps{
		Label: "最大输出", TestID: "manual-model-max-output",
		Value: func() *float64 { return int64PtrToFloatPtr(draft().MaxOutputTokens) },
		OnChange: func(value *float64) {
			w.setManualMaxOutputTokens(numberInputFloatToInt64(value))
		},
		Min: minZero, Step: 1, Snap: true, Precision: 1, Disabled: loading,
	})
	imagesField := shared.StackGap(4,
		core.Text{Content: "图像输入", Style: ui.TypeLabel.Merge(core.Style{Color: core.ColorText})},
		ui.Select[string]{
			Options: triStateUIOptions(), Value: func() string { return triStateValue(draft().SupportsImages) },
			OnChange: func(value string) { w.setManualSupportsImages(triStateFromValue(value)) },
			Disabled: loading, Label: "图像输入", TestID: "manual-model-images",
			Style: core.Style{Width: core.Pct(100)},
		},
	)
	reasoningField := shared.StackGap(4,
		core.Text{Content: "推理能力", Style: ui.TypeLabel.Merge(core.Style{Color: core.ColorText})},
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
