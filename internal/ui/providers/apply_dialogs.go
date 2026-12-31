package providers

import (
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/agents"
	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

func (w *workspace) buildApplyTargetDialog(cx *core.Scope) core.Node {
	titleFunc := func() string {
		state := w.state.Get()
		label := w.targetProviderID.Get()
		if state != nil {
			for _, provider := range state.Providers {
				if provider.ID == w.targetProviderID.Get() {
					label = provider.Label
					break
				}
			}
		}
		return "应用 " + label + " 到工具"
	}
	rows := core.Dynamic(func(cx *core.Scope) core.Node {
		if w.runningAction.Get() {
			return shared.EmptyState("读取中…", "provider-target-loading")
		}
		state := w.state.Get()
		provider := providerById(state, w.targetProviderID.Get())
		if state == nil || provider == nil {
			return core.Group(nil)
		}
		targets := providerApplyTargets(*state, *provider)
		if len(targets) == 0 {
			return shared.EmptyState("还没有可应用的工具。", "provider-target-empty")
		}
		nodes := make([]core.Node, 0, len(targets))
		for _, rowTarget := range targets {
			t := rowTarget
			target := targetOfState(t.AppState)
			app := target.App
			appName := appLabel(app)
			actionLabel := "应用"
			statusLabel := "未应用"
			statusTone := shared.ToneNeutral
			switch t.Status {
			case targetStatusApplied:
				actionLabel, statusLabel, statusTone = "调整", "已应用", shared.ToneSuccess
			case targetStatusDrifted:
				actionLabel, statusLabel, statusTone = "调整", "配置有偏差", shared.ToneWarn
			}
			blockerText := strings.Join(t.Blockers, " ")
			nameStyle := ui.TypeBody.Merge(core.Style{Color: core.ColorText, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)})
			if len(t.Blockers) > 0 {
				nameStyle = ui.TypeBody.Merge(core.Style{Color: ui.ColorFaint, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)})
			}
			nameChildren := make([]core.Node, 0, 2)
			if spec := agents.SpecByProviderApp(app); spec != nil {
				nameChildren = append(nameChildren, core.View{
					TestID:   "apply-target-agent-icon-" + target.key(),
					Style:    core.Style{FlexShrink: core.NoShrink},
					Children: []core.Node{shared.AgentIcon(spec.Key, 16)},
				})
			}
			nameChildren = append(nameChildren, core.Text{Content: appName, Style: nameStyle})
			headChildren := []core.Node{
				ui.Checkbox{
					Children: []core.Node{core.View{
						Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, MinWidth: core.Pt(0)},
						Children: nameChildren,
					}},
					Label: "选择 " + target.label(),
					Checked: func() bool {
						return slices.Contains(w.targetSelected.Get(), target)
					},
					Disabled: func() bool { return w.runningAction.Get() || len(t.Blockers) > 0 },
					OnChange: func(checked bool) { w.toggleTarget(target, checked) },
					TestID:   "apply-target-check-" + target.key(),
				},
			}
			if target.Profile != "" {
				headChildren = append(headChildren, profileTag(target, "apply-target-profile-tag-"+target.key()))
			}
			headChildren = append(headChildren, shared.Badge(targetModeLabel(t.AppState.Additive), shared.ToneNeutral))
			if len(t.ReplacedProviderLabels) > 0 {
				headChildren = append(headChildren, shared.Tooltip{
					Text:    "当前提供商：" + strings.Join(t.ReplacedProviderLabels, "、"),
					Trigger: shared.Badge("将替换", shared.ToneWarn),
					TestID:  "apply-target-replace-" + target.key(),
				})
			}
			headChildren = append(headChildren,
				shared.Badge(statusLabel, statusTone),
				shared.Tooltip{
					TextFunc: func() string {
						if len(t.Blockers) == 0 {
							return ""
						}
						return blockerText
					},
					Trigger: ui.Button{
						Text: actionLabel, Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
						LabelFunc: func() string {
							if len(t.Blockers) > 0 {
								return actionLabel + "：" + blockerText
							}
							return ""
						},
						Disabled: func() bool { return w.runningAction.Get() || len(t.Blockers) > 0 },
						OnPress:  func() { w.openApplyDialog(target, provider.ID) },
						TestID:   "apply-target-action-" + target.key(),
					},
				},
			)
			rowChildren := []core.Node{shared.Toolbar(headChildren...)}
			metaChildren := make([]core.Node, 0)
			if t.Entry != nil && t.Entry.DefaultModelID != nil && *t.Entry.DefaultModelID != "" {
				metaChildren = append(metaChildren, core.Text{Content: "默认 " + *t.Entry.DefaultModelID, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})})
			}
			if len(t.AppState.ConfigPaths) > 0 {
				metaChildren = append(metaChildren, core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, MinWidth: core.Pt(0)},
					Children: []core.Node{
						shared.Muted("配置"),
						shared.Tooltip{
							Text:  strings.Join(t.AppState.ConfigPaths, " · "),
							Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
							Trigger: core.Text{
								Content: t.AppState.ConfigPaths[0], MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}).Merge(core.Style{Color: core.ColorTextMuted}),
							},
						},
					},
				})
			}
			if len(metaChildren) > 0 {
				rowChildren = append(rowChildren, shared.StackGap(2, metaChildren...))
			}
			protocols := make([]string, 0, len(t.AppState.SupportedProtocols))
			for _, protocol := range t.AppState.SupportedProtocols {
				protocols = append(protocols, protocolLabel(protocol))
			}
			protocolText := "协议支持："
			if len(protocols) > 0 {
				protocolText += strings.Join(protocols, " · ")
			} else {
				protocolText += "—"
			}
			rowChildren = append(rowChildren, core.Text{Content: protocolText, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})})
			row := shared.FlatCard([]core.Node{shared.StackGap(6, rowChildren...)}, "apply-target-row-"+target.key())
			nodes = append(nodes, row)
		}
		return core.View{TestID: "provider-target-list", Children: []core.Node{shared.Stack(nodes...)}}
	})
	closeDialog := func() { w.closeApplyTargetsDialog() }
	batchCount := func() int { return len(w.batchSelectedTargets()) }
	footer := []core.Node{
		ui.Button{Text: "取消", Variant: ui.ButtonSecondary, OnPress: closeDialog, TestID: "provider-target-cancel"},
		ui.Button{
			TextFunc: func() string { return "批量应用所选（" + itoa(batchCount()) + "）" },
			Variant:  ui.ButtonPrimary,
			Disabled: func() bool { return w.runningAction.Get() || batchCount() == 0 },
			OnPress:  w.openBatchApplyFromTargets,
			TestID:   "provider-target-batch",
		},
	}
	return shared.Dialog(shared.DialogProps{
		Open: func() bool { return w.targetOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				closeDialog()
			}
		},
		TestID:      "provider-apply-target-dialog",
		TitleFunc:   titleFunc,
		Eyebrow:     "应用到工具",
		Description: "选择一个工具进入模型选择。",
		Width:       shared.DialogWidthMedium,
		Body:        []core.Node{rows},
		Footer:      footer,
		CloseTestID: "provider-target-close",
	})
}

func (w *workspace) buildApplyDialog(cx *core.Scope) core.Node {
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

// providerApplyNotesByTarget：按目标 key 汇总 appState.applyNotes，供变更预览
// 在各 agent 分组名后贴身展示（不放在弹窗顶部）。
func providerApplyNotesByTarget(state *domain.ProvidersState, targets []providerTarget) map[string][]string {
	notes := map[string][]string{}
	if state == nil {
		return notes
	}
	for _, target := range targets {
		if appState := findAppState(state, target.App, target.Profile); appState != nil && len(appState.ApplyNotes) > 0 {
			notes[target.key()] = append([]string(nil), appState.ApplyNotes...)
		}
	}
	return notes
}

func (w *workspace) buildSyncDialog(cx *core.Scope) core.Node {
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

func modelReasoningSelectionItem(
	model domain.ProviderModelView,
	targetStates []domain.ProviderAppState,
	levels *core.Signal[map[string]domain.ReasoningLevel],
	onChange func(modelID, value string),
	testIDPrefix string,
) selectionItem {
	modelID := model.ID
	item := selectionItem{ID: modelID, Name: model.Label}
	options := modelReasoningOptionsForTargets(model, targetStates)
	if len(options) == 0 {
		return item
	}
	item.Reasoning = &reasoningSelectSpec{
		Levels: options,
		Value:  func() string { return string(levels.Get()[modelID]) },
		OnChange: func(value string) {
			onChange(modelID, value)
		},
		Label:  modelReasoningLevelLabel(modelID),
		TestID: testIDPrefix + modelID,
	}
	return item
}

func perModelReasoningHintText(targetStates []domain.ProviderAppState) string {
	supported, unsupported := perModelReasoningAppLabels(targetStates)
	if len(supported) == 0 {
		return ""
	}
	if len(unsupported) > 0 {
		return "每个模型的默认思考等级只对 " + strings.Join(supported, "、") + " 生效；" +
			strings.Join(unsupported, "、") + " 不支持按模型设置默认思考等级，设置对它们无效。"
	}
	return "每个模型的默认思考等级会写入 " + strings.Join(supported, "、") + "；默认取模型支持的最高档。"
}

func perModelReasoningHint(testID string, targetStates []domain.ProviderAppState) core.Node {
	hint := perModelReasoningHintText(targetStates)
	if hint == "" {
		return core.Group(nil)
	}
	return core.View{TestID: testID, Children: []core.Node{shared.Muted(hint)}}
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

func targetModeLabel(additive bool) string {
	if additive {
		return "多提供商并存"
	}
	return "单活动提供商"
}
