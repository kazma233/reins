package providers

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

func (w *pane) buildApplyDialog(cx *core.Scope) core.Node {
	state := w.state.GetUntracked()
	provider := providerById(state, w.applyProviderID.GetUntracked())
	target := w.applyTarget.GetUntracked()
	if state == nil || provider == nil || target.App == "" {
		return shared.Dialog(shared.DialogProps{
			Open: func() bool { return w.applyOpen.Get() },
			OnOpenChange: func(open bool) {
				if !open {
					w.closeApplyDialog()
				}
			},
			TestID: "provider-apply-dialog",
			Title:  "应用到工具",
			Width:  shared.DialogWidthWide,
		})
	}
	providerCopy := *provider
	appState := findAppState(state, target.App, target.Profile)
	loading := func() bool { return w.runningAction.Get() }
	closeDialog := func() {
		if !loading() {
			w.closeApplyDialog()
		}
	}
	title := "应用 " + providerCopy.Label + " 到 " + target.label()
	isAdditive := appState != nil && appState.Additive
	scopeHint := "该工具只保留一个活动聚合提供商，本次应用会替换旧提供商的配置。"
	if isAdditive {
		scopeHint = "该工具支持多个聚合提供商并存，本次应用只新增/更新本提供商的条目。"
	}
	hints := []core.Node{shared.Muted(scopeHint)}
	if appState != nil {
		if text := unwrittenModelFieldsText(*appState); text != nil {
			hints = append(hints, shared.Muted(*text))
		}
	}
	applyNotes := providerApplyNotesByTarget(state, []providerTarget{target})
	blockers := core.Dynamic(func(cx *core.Scope) core.Node {
		list := w.applyCurrentBlockers()
		if len(list) == 0 {
			return core.Group(nil)
		}
		items := make([]core.Node, 0, len(list))
		for _, blocker := range list {
			items = append(items, core.Text{Content: "• " + blocker, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorDanger})})
		}
		return core.View{TestID: "provider-apply-blockers", Children: []core.Node{shared.StackGap(2, items...)}}
	})
	targetStates := []domain.ProviderAppState{}
	if appState != nil {
		targetStates = append(targetStates, *appState)
	}
	items := make([]selectionItem, 0, len(providerCopy.Models))
	for _, model := range providerCopy.Models {
		items = append(items, modelReasoningSelectionItem(
			model, targetStates, w.applyModelLevels, w.setApplyModelLevel, "provider-apply-model-reasoning-"))
	}
	previewArea := core.Dynamic(func(cx *core.Scope) core.Node {
		if w.applyPreviewError.Get() != "" {
			return shared.LoadErrorBox(
				func() string { return w.applyPreviewError.Get() },
				func() bool { return w.applyPreviewLoading.Get() },
				"重试", w.runApplyPreview, "provider-apply-preview-error",
			)
		}
		preview := w.applyPreview.Get()
		loadingPreview := w.applyPreviewLoading.Get()
		if preview == nil && !loadingPreview {
			return core.Group(nil)
		}
		nodes := make([]core.Node, 0, 2)
		if loadingPreview {
			text := "生成预览中…"
			if preview != nil {
				text = "预览更新中…"
			}
			nodes = append(nodes, shared.Muted(text))
		}
		if preview != nil {
			nodes = append(nodes, diffPreview{Previews: []domain.ProviderApplyPreview{*preview}, TestID: "provider-apply-diff", ApplyNotes: applyNotes})
		}
		return shared.SectionCard(shared.SectionCardProps{
			Title:    "变更预览",
			Children: nodes,
			TestID:   "provider-apply-preview",
			Flat:     true,
		})
	})
	fixedNote := "本次只更新模型选择，不改默认模型与默认思考等级；需要切换默认设置请到「工具配置」。"
	if supported, _ := perModelReasoningAppLabels(targetStates); len(supported) > 0 {
		fixedNote = "本次更新模型选择与各模型的默认思考等级，不改默认模型；需要切换默认模型请到「工具配置」。"
	}
	body := []core.Node{}
	if target.Profile != "" {
		body = append(body, profileTag(target, "apply-dialog-profile-tag-"+target.key()))
	}
	body = append(body,
		shared.StackGap(6, hints...),
		blockers,
		modelSelectionList{
			Items:     items,
			Selected:  func() []string { return w.applySelected.Get() },
			OnChange:  w.setApplySelection,
			Loading:   func() bool { return w.runningAction.Get() },
			EmptyText: "该提供商还没有模型。",
			TestID:    "provider-apply-model-list",
		},
		perModelReasoningHint("provider-apply-model-reasoning", targetStates),
		shared.Muted(fixedNote),
		previewArea,
	)
	footer := []core.Node{
		shared.Spacer(),
		ui.Button{
			Text: "应用", BusyLabel: "应用中…",
			Busy:     func() bool { return w.runningAction.Get() },
			Variant:  ui.ButtonPrimary,
			Disabled: func() bool { return !w.applyConfirmable() },
			Style:    core.Style{MinWidth: shared.BusyButtonMinWidth(ui.SizeDefault, "应用中…")},
			OnPress:  w.confirmApply,
			TestID:   "provider-apply-confirm",
		},
	}
	return shared.Dialog(shared.DialogProps{
		Open: func() bool { return w.applyOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				closeDialog()
			}
		},
		TestID:      "provider-apply-dialog",
		Title:       title,
		Eyebrow:     "应用到工具",
		Busy:        loading,
		Width:       shared.DialogWidthWide,
		Body:        body,
		Footer:      footer,
		CloseTestID: "provider-apply-close",
	})
}
