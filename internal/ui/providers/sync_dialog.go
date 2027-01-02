package providers

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/agents"
	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

func (w *pane) buildSyncDialog(cx *core.Scope) core.Node {
	state := w.state.GetUntracked()
	provider := providerById(state, w.syncProviderID.GetUntracked())
	if state == nil || provider == nil {
		return shared.Dialog(shared.DialogProps{
			Open: func() bool { return w.syncOpen.Get() },
			OnOpenChange: func(open bool) {
				if !open {
					w.closeSyncDialog()
				}
			},
			TestID: "provider-sync-dialog",
			Title:  "同步模型目录",
			Width:  shared.DialogWidthWide,
		})
	}
	providerCopy := *provider
	mode := w.syncMode.GetUntracked()
	targets := append([]providerTarget{}, w.syncTargets.GetUntracked()...)
	skipLines := append([]string{}, w.syncSkipLines.GetUntracked()...)
	loading := func() bool { return w.runningAction.Get() }
	closeDialog := func() {
		if !loading() {
			w.closeSyncDialog()
		}
	}
	isApply := mode == "apply"
	modeLabel := "同步"
	eyebrow := "同步到工具"
	title := "同步 " + providerCopy.Label + " 的模型目录"
	confirmLabel := "确认同步"
	busyLabel := "同步中…"
	if isApply {
		modeLabel = "应用"
		eyebrow = "应用到工具"
		title = "应用 " + providerCopy.Label + " 到所选工具"
		confirmLabel = "确认应用"
		busyLabel = "应用中…"
	}
	targetChips := make([]core.Node, 0, len(targets))
	for _, target := range targets {
		targetCopy := target
		key := targetCopy.key()
		chipChildren := make([]core.Node, 0, 2)
		if spec := agents.SpecByProviderApp(targetCopy.App); spec != nil {
			chipChildren = append(chipChildren, core.View{
				TestID:   "provider-sync-target-agent-icon-" + key,
				Style:    core.Style{FlexShrink: core.NoShrink},
				Children: []core.Node{shared.AgentIcon(spec.Key, 16)},
			})
		}
		chipChildren = append(chipChildren, core.Text{
			Content: targetCopy.label(), Style: ui.TypeBody.Merge(core.Style{FontWeight: ui.Medium, Color: core.ColorText, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
		})
		targetChips = append(targetChips, core.View{
			TestID: "provider-sync-target-" + key,
			Style: core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6,
				Padding: core.Symmetric(4, 10), CornerRadius: ui.RadiusCard, BorderWidth: 1,
				Background: core.ColorSurface, BorderColor: ui.ColorLine,
				FlexShrink: core.NoShrink,
			},
			Children: chipChildren,
		})
	}
	targetStates := appStatesForTargets(state, targets)
	scope := "各工具"
	if isApply {
		scope = "所选工具"
	}
	hints := make([]core.Node, 0, 1)
	if len(skipLines) > 0 {
		skipText := "未" + modeLabel + "：" + strings.Join(skipLines, "；") + "。"
		hints = append(hints, shared.Muted(skipText))
	}
	syncHint := syncDialogHint(scope, targetStates)
	applyNotes := providerApplyNotesByTarget(state, targets)
	emptySelectionBlocker := core.Show{
		When: func() bool { return len(w.syncSelected.Get()) == 0 },
		Then: func(*core.Scope) core.Node {
			return core.View{TestID: "provider-sync-blockers", Children: []core.Node{
				core.Text{Content: "• 至少选择一个模型。", Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorDanger})},
			}}
		},
	}
	items := make([]selectionItem, 0, len(providerCopy.Models))
	for _, model := range providerCopy.Models {
		items = append(items, modelReasoningSelectionItem(
			model, targetStates, w.syncModelLevels, w.setSyncModelLevel, "provider-sync-model-reasoning-"))
	}
	previewArea := core.Dynamic(func(cx *core.Scope) core.Node {
		if w.syncPreviewError.Get() != "" {
			return shared.LoadErrorBox(
				func() string { return w.syncPreviewError.Get() },
				func() bool { return w.syncPreviewLoading.Get() },
				"重试", w.runSyncPreview, "provider-sync-preview-error",
			)
		}
		previews := w.syncPreviews.Get()
		loadingPreview := w.syncPreviewLoading.Get()
		if len(previews) == 0 && !loadingPreview {
			return core.Group(nil)
		}
		nodes := make([]core.Node, 0, 2)
		if loadingPreview {
			text := "生成预览中…"
			if len(previews) > 0 {
				text = "预览更新中…"
			}
			nodes = append(nodes, shared.Muted(text))
		}
		if len(previews) > 0 {
			list := make([]domain.ProviderApplyPreview, len(previews))
			copy(list, previews)
			nodes = append(nodes, diffPreview{Previews: list, TestID: "provider-sync-diff", ApplyNotes: applyNotes})
		}
		return shared.SectionCard(shared.SectionCardProps{
			Title:    "变更预览",
			Children: nodes,
			TestID:   "provider-sync-preview",
			Flat:     true,
		})
	})
	footer := []core.Node{
		shared.Spacer(),
		ui.Button{
			Text: confirmLabel, BusyLabel: busyLabel,
			Busy:     func() bool { return w.runningAction.Get() },
			Variant:  ui.ButtonPrimary,
			Disabled: func() bool { return !w.syncConfirmable() },
			Style:    core.Style{MinWidth: shared.BusyButtonMinWidth(ui.SizeDefault, busyLabel)},
			OnPress:  w.confirmSync,
			TestID:   "provider-sync-confirm",
		},
	}
	bodyNodes := []core.Node{
		core.View{
			TestID:   "provider-sync-targets",
			Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8},
			Children: targetChips,
		},
	}
	if len(hints) > 0 {
		bodyNodes = append(bodyNodes, shared.StackGap(4, hints...))
	}
	bodyNodes = append(bodyNodes,
		emptySelectionBlocker,
		modelSelectionList{
			Items:     items,
			Selected:  func() []string { return w.syncSelected.Get() },
			OnChange:  w.setSyncSelection,
			Loading:   func() bool { return w.runningAction.Get() },
			EmptyText: "该提供商还没有模型。",
			TestID:    "provider-sync-model-list",
		},
		syncHint,
		previewArea,
	)
	return shared.Dialog(shared.DialogProps{
		Open: func() bool { return w.syncOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				closeDialog()
			}
		},
		TestID:      "provider-sync-dialog",
		Title:       title,
		Eyebrow:     eyebrow,
		Busy:        loading,
		Width:       shared.DialogWidthWide,
		Body:        bodyNodes,
		Footer:      footer,
		CloseTestID: "provider-sync-close",
	})
}

// syncDialogHint：同步/批量应用弹窗说明统一放在模型列表下方的一处，
// 前半段讲写入/保留语义，后半段接逐模型默认思考等级提示。
func syncDialogHint(scope string, targetStates []domain.ProviderAppState) core.Node {
	supported, _ := perModelReasoningAppLabels(targetStates)
	tail := scope + "的默认模型与思考等级保持当前值。"
	if len(supported) > 0 {
		tail = scope + "的默认模型保持当前值，默认思考等级按下方模型设置写入。"
	}
	hint := "勾选的模型会写入并保留在" + scope + "的本提供商条目里，未勾选的会被移除；" + tail
	if reasoning := perModelReasoningHintText(targetStates); reasoning != "" {
		hint += reasoning
	}
	return core.View{TestID: "provider-sync-hint", Children: []core.Node{shared.Muted(hint)}}
}
