package providers

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	shared "reins/internal/ui/shared"
)

func (w *pane) buildModelsDevDialog(cx *core.Scope) core.Node {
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
				core.Text{Content: "models.dev 未找到该模型。", Style: ui.TypeBody.Merge(core.Style{Color: core.ColorTextMuted})},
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
