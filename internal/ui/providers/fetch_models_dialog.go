package providers

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	shared "reins/internal/ui/shared"
)

func (w *pane) buildFetchModelsDialog(cx *core.Scope) core.Node {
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
							core.Text{Content: "GET " + attemptCopy.URL, Style: ui.TypeCode.Merge(core.Style{Color: core.ColorText})},
							core.Text{Content: describeAttempt(attemptCopy), Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})},
						)},
					})
				}
				nodes = append(nodes, core.View{
					TestID: "provider-fetch-attempts",
					Children: []core.Node{shared.StackGap(4,
						core.Text{
							ContentFunc: func() string { return "实际请求（" + itoa(len(w.fetchAttempts.Get())) + " 次）" }, Style: ui.TypeLabel.Merge(core.Style{Color: core.ColorTextMuted}),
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
					core.Text{Content: "提供商返回了空的模型列表。", Style: ui.TypeBody.Merge(core.Style{Color: core.ColorTextMuted})},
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
			TestID:   "provider-fetch-url",
			Children: []core.Node{core.Text{ContentFunc: func() string { return "拉取地址：" + w.fetchURL.Get() }, Style: ui.TypeCode.Merge(core.Style{Color: core.ColorTextMuted})}},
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
