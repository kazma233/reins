package providers

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/agents"
	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

func (w *workspace) render(cx *core.Scope) core.Node {
	header := shared.PageHeader(
		"模型配置",
		"集中管理聚合提供商的模型配置并一键应用到各工具",
		ui.Button{
			Text: "工具配置", Variant: ui.ButtonSecondary, TestID: "providers-open-tools",
			OnPress: func() { w.openToolsDrawer("") },
		},
		ui.Button{
			Text: "新增提供商", Variant: ui.ButtonPrimary, TestID: "providers-add",
			OnPress: func() {
				if !w.runningAction.GetUntracked() {
					w.openCreateProvider()
				}
			},
		},
	)
	page := core.View{
		TestID: "providers-page",
		Style:  ui.FillRest,
		Children: []core.Node{
			header,
			shared.PageBody(w.buildPanel(cx)),
		},
	}
	modals := []core.Node{
		core.Show{When: func() bool { return w.editOpen.Get() }, Then: func(cx *core.Scope) core.Node { return w.buildEditDialog(cx) }},
		core.Show{When: func() bool { return w.fetchOpen.Get() }, Then: func(cx *core.Scope) core.Node { return w.buildFetchModelsDialog(cx) }},
		core.Show{When: func() bool { return w.manualOpen.Get() }, Then: func(cx *core.Scope) core.Node { return w.buildManualModelDialog(cx) }},
		core.Show{When: func() bool { return w.manualDuplicateID.Get() != "" }, Then: func(cx *core.Scope) core.Node {
			id := w.manualDuplicateID.Get()
			return shared.ConfirmDialog(shared.ConfirmProps{
				Open: func() bool { return true },
				OnOpenChange: func(open bool) {
					if !open {
						w.closeManualDuplicateDialog()
					}
				},
				Eyebrow: "模型目录", Title: "模型 ID 已存在",
				Description:  "「" + id + "」已在当前模型目录里，请换一个 ID，或直接编辑已有条目。",
				ConfirmLabel: "知道了", OnConfirm: w.closeManualDuplicateDialog,
				TestID: "provider-model-duplicate-dialog",
			})
		}},
		core.Show{When: func() bool { return w.modelsDevOpen.Get() }, Then: func(cx *core.Scope) core.Node { return w.buildModelsDevDialog(cx) }},
		core.Show{When: func() bool { return len(w.skippedIDs.Get()) > 0 }, Then: func(cx *core.Scope) core.Node {
			ids := append([]string{}, w.skippedIDs.Get()...)
			return shared.ConfirmDialog(shared.ConfirmProps{
				Open: func() bool { return true },
				OnOpenChange: func(open bool) {
					if !open {
						w.closeSkippedDialog()
					}
				},
				Eyebrow: "模型目录", Title: "部分模型未加入",
				Description:  "以下模型已在模型目录中，已自动忽略：" + strings.Join(ids, "、") + "。",
				ConfirmLabel: "知道了", OnConfirm: w.closeSkippedDialog,
				TestID: "provider-fetched-skipped-dialog",
			})
		}},
		core.Show{When: func() bool { return w.deleteOpen.Get() }, Then: func(cx *core.Scope) core.Node {
			label := w.deleteProviderLabel.Get()
			return shared.ConfirmDialog(shared.ConfirmProps{
				Open: func() bool { return true },
				OnOpenChange: func(open bool) {
					if !open {
						w.closeDeleteDialog()
					}
				},
				Title:        "删除提供商",
				Description:  "将删除提供商 " + label + " 的元数据与其中的明文 API Key。已写入工具的配置不会被自动清理；如 " + appLabel(agents.ProviderClaude) + " 仍在引用该提供商，删除会被拒绝，请先在「工具配置」里移除。",
				ConfirmLabel: "删除", Danger: true,
				Loading:   func() bool { return w.runningAction.Get() },
				Error:     func() string { return w.deleteError.Get() },
				OnConfirm: w.confirmDeleteProvider,
				TestID:    "provider-delete-dialog",
			})
		}},
		core.Show{When: func() bool { return w.targetOpen.Get() }, Then: func(cx *core.Scope) core.Node { return w.buildApplyTargetDialog(cx) }},
		core.Show{When: func() bool { return w.syncOpen.Get() }, Then: func(cx *core.Scope) core.Node { return w.buildSyncDialog(cx) }},
		core.Show{When: func() bool { return w.toolsOpen.Get() }, Then: func(cx *core.Scope) core.Node { return w.buildToolDrawer(cx) }},
		core.Show{When: func() bool { return w.removeOpen.Get() }, Then: func(cx *core.Scope) core.Node {
			external := w.removeExternal.Get()
			app := domain.ProviderApp(w.removeApp.Get())
			entryKey := w.removeEntryKey.Get()
			label := appLabel(app)
			title := "移除应用"
			description := "将从 " + label + " 的配置文件中移除 " + entryKey + " 相关条目（默认模型仍引用时随移除清空）。"
			if external {
				title = "删除外部条目"
				description = "将从 " + label + " 的配置文件中直接删除外部条目「" + entryKey + "」。这是工具配置中手工添加的内容，删除后无法从 Reins 恢复。"
			}
			return shared.ConfirmDialog(shared.ConfirmProps{
				Open: func() bool { return true },
				OnOpenChange: func(open bool) {
					if !open {
						w.closeRemoveDialog()
					}
				},
				Title: title, Description: description, ConfirmLabel: "删除", Danger: true,
				Loading:   func() bool { return w.runningAction.Get() },
				Error:     func() string { return w.removeError.Get() },
				OnConfirm: w.confirmRemove,
				TestID:    "provider-remove-dialog",
			})
		}},
		core.Show{When: func() bool { return w.toolsHelpApp.Get() != "" }, Then: func(cx *core.Scope) core.Node { return w.buildHelpDialog(cx) }},
		core.Show{When: func() bool { return w.applyOpen.Get() }, Then: func(cx *core.Scope) core.Node { return w.buildApplyDialog(cx) }},
	}
	return core.View{
		TestID:   "providers-view",
		Style:    ui.FillRest,
		Children: append([]core.Node{page}, modals...),
	}
}

func (w *workspace) buildPanel(cx *core.Scope) core.Node {
	configPathText := func() string {
		state := w.state.Get()
		path := "providers.yaml"
		if state != nil && state.ConfigPath != "" {
			path = state.ConfigPath
		}
		return "提供商元数据与 API Key（明文）保存在 " + path + "。官方 OpenAI / Anthropic 不在此纳管。"
	}
	search := ui.Input{
		Value: func() string { return w.searchQuery.Get() }, OnChange: func(v string) { w.searchQuery.Set(v) },
		Placeholder: "搜索提供商", Label: "搜索提供商", TestID: "providers-search",
		Style: core.Style{Width: core.Pt(260)},
	}
	errorBox := shared.LoadErrorBox(
		func() string { return w.errorMsg.Get() },
		func() bool { return w.loadingState.Get() },
		"重试", w.retryProvidersState, "providers-load-error",
	)
	loading := core.Show{When: func() bool { return w.loadingState.Get() }, Then: func(*core.Scope) core.Node {
		return shared.EmptyState("读取中…", "providers-loading")
	}}
	content := core.Dynamic(func(cx *core.Scope) core.Node {
		state := w.state.Get()
		if state == nil || w.loadingState.Get() {
			return core.Group(nil)
		}
		filtered := sortedProvidersFiltered(state, w.searchQuery.Get())
		if len(filtered) > 0 {
			cards := make([]core.Node, 0, len(filtered))
			for _, provider := range filtered {
				cards = append(cards, w.buildProviderCard(cx, provider, state))
			}
			return core.View{
				TestID:   "providers-card-grid",
				Children: []core.Node{shared.Grid(300, 16, cards...)},
			}
		}
		if len(state.Providers) > 0 {
			return shared.EmptyState("没有匹配的提供商。", "providers-no-match")
		}
		guide := "还没有聚合提供商。点击「新增提供商」添加 OpenRouter、自建网关等。"
		return shared.EmptyState(guide, "providers-empty")
	})
	sectionChildren := make([]core.Node, 0, 4)
	sectionChildren = append(sectionChildren, errorBox, loading, content)
	return core.View{TestID: "providers-panel", Children: []core.Node{
		shared.Section(shared.SectionProps{
			Title:        "聚合提供商",
			TipFunc:      configPathText,
			Actions:      []core.Node{search},
			HeaderTestID: "providers-section-header",
			Children:     sectionChildren,
		}),
	}}
}

func (w *workspace) buildProviderCard(cx *core.Scope, provider domain.ProviderView, state *domain.ProvidersState) core.Node {
	colors := ui.ColorsOf(cx)
	providerID := provider.ID
	label := provider.Label
	edit := func() {
		if w.runningAction.GetUntracked() {
			return
		}
		w.openEditProvider(providerID)
	}
	modelCount := itoa(len(provider.Models)) + " 个模型"
	keyText := "未设 Key"
	keyTone := shared.ToneNeutral
	if hasApiKey(provider) {
		keyText = "已设 Key"
		keyTone = shared.ToneSuccess
	}
	titleButton := core.View{
		TestID: "provider-edit-" + providerID,
		Role:   core.RoleButton, Label: "编辑提供商：" + label,
		Disabled: func() bool { return w.runningAction.Get() },
		OnPress:  func(core.PressEvent) { edit() },
		Style:    core.Style{Padding: core.Symmetric(2, 4), CornerRadius: ui.RadiusControl, MinWidth: core.Pt(0)},
		StyleFunc: func() core.Style {
			return core.Style{
				Hover:        &core.Style{Background: colors.Hover()},
				Active:       &core.Style{Background: colors.Pressed()},
				FocusVisible: ui.FocusRing(cx, -2),
				Disabled:     ui.Dimmed(),
			}
		},
		Children: []core.Node{core.Text{
			Content: label, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
			Style: ui.TypeTitle, StyleFunc: ui.Colored(colors.Text),
		}},
	}
	titleNode := shared.Tooltip{
		Text: label, Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
		Trigger: titleButton,
	}
	metaGroup := core.View{
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
			Padding: core.Edges{Top: 4}, FlexShrink: core.NoShrink,
		},
		Children: []core.Node{
			core.Text{ContentFunc: func() string { return modelCount }, Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
			shared.BadgeTestID(keyText, keyTone, "provider-key-badge-"+providerID),
		},
	}
	titleRow := core.View{
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignStart, Gap: 8, MinWidth: core.Pt(0),
		},
		Children: []core.Node{titleNode, metaGroup},
	}
	idLine := "ID：" + provider.ID
	baseURLLine := "Base URL：" + provider.BaseURL
	meta := core.View{
		TestID:  "provider-card-meta-" + providerID,
		NoFocus: true,
		OnPress: func(core.PressEvent) { edit() },
		Children: []core.Node{shared.StackGap(4,
			shared.Tooltip{
				Text: idLine, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Trigger: core.Text{
					Content: idLine, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
					Style:     ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
					StyleFunc: ui.Colored(colors.Text),
				},
			},
			core.Text{Content: "协议：" + protocolLabel(provider.Protocol), Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
			shared.Tooltip{
				Text: baseURLLine, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Trigger: core.Text{
					Content: baseURLLine, MaxLines: 3, EllipsizeMode: core.EllipsizeTail,
					Style:     ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
					StyleFunc: ui.Colored(colors.Muted),
				},
			},
		)},
	}
	appliedApps := providerAppliedApps(*state, providerID)
	var appliedNode core.Node
	if len(appliedApps) > 0 {
		children := []core.Node{core.Text{Content: "已应用", Style: ui.TypeLabel, StyleFunc: ui.Colored(colors.Text)}}
		for _, app := range appliedApps {
			appCopy := app
			children = append(children, ui.Button{
				Text: appLabel(appCopy), Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
				TestID:  "provider-applied-chip-" + providerID + "-" + string(appCopy),
				OnPress: func() { w.openToolsDrawer(appCopy) },
			})
		}
		appliedNode = core.View{
			TestID:   "provider-applied-" + providerID,
			Children: []core.Node{shared.Toolbar(children...)},
		}
	} else {
		appliedNode = core.Text{TestID: "provider-not-applied-" + providerID, Content: "尚未应用到任何工具",
			Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)}
	}
	syncBadge := core.Dynamic(func(cx *core.Scope) core.Node {
		result, ok := w.syncResults.Get()[providerID]
		if !ok {
			return core.Group(nil)
		}
		symbol := "✓"
		tone := shared.ToneSuccess
		if result.Tone == "danger" {
			symbol = "!"
			tone = shared.ToneDanger
		}
		return shared.Tooltip{
			Text: result.Message,
			Trigger: core.View{
				TestID: "provider-sync-result-" + providerID, Role: core.RoleStatus, Label: result.Message,
				Style:    core.Style{AlignSelf: core.AlignStart},
				Children: []core.Node{shared.Badge(symbol, tone)},
			},
		}
	})
	actions := []core.Node{
		syncBadge,
		ui.Button{
			Text: "应用到工具", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
			Disabled: func() bool { return w.runningAction.Get() },
			OnPress:  func() { w.openApplyTargets(providerID) },
			TestID:   "provider-apply-targets-" + providerID,
		},
	}
	if len(appliedApps) > 0 {
		targets := providerSyncTargets(providerSyncApps(*state, provider))
		hasTargets := len(targets.Targets) > 0
		buttonTitle := targets.ButtonTitle
		tooltipText := func() string {
			if w.runningAction.Get() {
				return "正在执行其他操作，请稍候。"
			}
			if !hasTargets {
				return buttonTitle
			}
			return ""
		}
		actions = append(actions, shared.Tooltip{
			TextFunc: tooltipText,
			Trigger: ui.Button{
				Text: "同步模型", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
				Disabled: func() bool { return w.runningAction.Get() || !hasTargets },
				OnPress:  func() { w.openSyncForProvider(providerID) },
				TestID:   "provider-sync-" + providerID,
			},
		})
	}
	actionRow := core.View{
		TestID: "provider-actions-" + providerID,
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap,
			JustifyContent: core.JustifyEnd, Gap: 8,
		},
		Children: actions,
	}
	card := shared.SectionCard(shared.SectionCardProps{
		Header:   []core.Node{titleRow},
		Children: []core.Node{meta, shared.Divider(), appliedNode},
		Footer:   []core.Node{shared.Spacer(), actionRow},
	})
	return core.View{
		TestID:   "provider-card-" + providerID,
		OnPress:  func(core.PressEvent) { edit() },
		NoFocus:  true,
		Children: []core.Node{card},
	}
}

func (w *workspace) buildHelpDialog(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	app := domain.ProviderApp(w.toolsHelpApp.Get())
	state := w.state.Get()
	var notes []string
	if state != nil {
		if appState := findAppState(state, app); appState != nil {
			notes = appState.BehaviorNotes
		}
	}
	items := make([]core.Node, 0, len(notes))
	for _, note := range notes {
		items = append(items, core.Text{Content: "• " + note, Style: ui.TypeBody, StyleFunc: ui.Colored(colors.Text)})
	}
	return shared.Dialog(shared.DialogProps{
		Open: func() bool { return w.toolsHelpApp.Get() != "" },
		OnOpenChange: func(open bool) {
			if !open {
				w.closeBehaviorHelp()
			}
		},
		TestID:      "provider-app-help-dialog",
		Title:       appLabel(app) + " 的隐形行为",
		Eyebrow:     "工具行为",
		CloseTestID: "provider-help-close",
		Width:       shared.DialogWidthMedium,
		Body: []core.Node{core.View{
			TestID:   "provider-app-help",
			Children: []core.Node{shared.Stack(items...)},
		}},
	})
}
