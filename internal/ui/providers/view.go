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
	addButton := ui.Button{
		Text: "新增提供商", Variant: ui.ButtonPrimary, TestID: "providers-add",
		OnPress: func() {
			if !w.runningAction.GetUntracked() {
				w.openCreateProvider()
			}
		},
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
			return w.buildProviderTable(cx, filtered, state)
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
			Actions:      []core.Node{search, addButton},
			HeaderTestID: "providers-section-header",
			Children:     sectionChildren,
		}),
	}}
}

// providerTableColumns 是表头与每个提供商行共用的列模板：提供商 / 协议 / Base URL / 模型 / Key / 已应用 / 操作。
// 表头与行用同一 GridTemplateColumns 才能保证不同内容的行保持列对齐；长值列允许收缩并在单元格内截断。
const providerTableColumns = "minmax(150px, 1.3fr) minmax(120px, 0.85fr) minmax(140px, 1.6fr) 64px 68px minmax(120px, 1.25fr) 200px"

func providerTableRowStyle() core.Style {
	return core.Style{
		Display:             core.DisplayGrid,
		GridTemplateColumns: core.GridTracks(providerTableColumns),
		AlignItems:          core.AlignCenter,
		ColumnGap:           12,
		MinWidth:            core.Pt(0),
	}
}

func (w *workspace) buildProviderTable(cx *core.Scope, providers []domain.ProviderView, state *domain.ProvidersState) core.Node {
	colors := ui.ColorsOf(cx)
	headerCell := func(text string, style core.Style) core.Node {
		return core.Text{
			Content: text, Style: ui.TypeCaption.Merge(style),
			StyleFunc: ui.Colored(colors.Muted),
		}
	}
	headerLabel := ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium})
	header := core.View{
		TestID: "providers-table-header",
		Style:  providerTableRowStyle().Merge(core.Style{Padding: core.Symmetric(6, 8), Borders: core.Edges{Bottom: 1}}),
		StyleFunc: func() core.Style {
			return core.Style{BorderColors: core.EdgeColors{Bottom: colors.Line()}}
		},
		Children: []core.Node{
			headerCell("提供商", headerLabel),
			headerCell("协议", headerLabel),
			headerCell("Base URL", headerLabel),
			headerCell("模型", headerLabel),
			headerCell("Key", headerLabel),
			headerCell("已应用", headerLabel),
			headerCell("操作", headerLabel.Merge(core.Style{TextAlign: core.TextAlignRight})),
		},
	}
	rows := make([]core.Node, 0, len(providers)+1)
	rows = append(rows, header)
	for _, provider := range providers {
		rows = append(rows, w.buildProviderRow(cx, provider, state))
	}
	return core.View{
		TestID:   "providers-table",
		Style:    core.Style{MinWidth: core.Pt(0)},
		Children: rows,
	}
}

func (w *workspace) buildProviderRow(cx *core.Scope, provider domain.ProviderView, state *domain.ProvidersState) core.Node {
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
		Style:    core.Style{Padding: core.Symmetric(1, 3), CornerRadius: ui.RadiusControl, MinWidth: core.Pt(0)},
		StyleFunc: func() core.Style {
			return core.Style{
				Hover:        &core.Style{Background: colors.Hover()},
				Active:       &core.Style{Background: colors.Pressed()},
				FocusVisible: ui.FocusRing(cx, -2),
				Disabled:     ui.Dimmed(),
			}
		},
		Children: []core.Node{core.Text{
			Content: label, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
			Style: ui.TypeLabel.Merge(core.Style{FontWeight: ui.Semibold}), StyleFunc: ui.Colored(colors.Text),
		}},
	}
	titleNode := shared.Tooltip{
		Text: label, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
		Trigger: titleButton,
	}
	idLine := "ID：" + provider.ID
	idNode := shared.Tooltip{
		Text: idLine, Style: core.Style{Padding: core.Edges{Left: 3}, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
		Trigger: core.Text{
			Content: idLine, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
			Style:     ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
			StyleFunc: ui.Colored(colors.Muted),
		},
	}
	providerCell := core.View{
		TestID:   "provider-cell-" + providerID,
		Style:    core.Style{Direction: core.Column, Gap: 2, MinWidth: core.Pt(0)},
		Children: []core.Node{titleNode, idNode},
	}
	protocolText := protocolLabel(provider.Protocol)
	protocolCell := core.View{
		TestID: "provider-protocol-" + providerID,
		Style:  core.Style{MinWidth: core.Pt(0)},
		Children: []core.Node{shared.Tooltip{
			Text: protocolText, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			Trigger: core.Text{
				Content: protocolText, MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
				Style:     ui.TypeCaption.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
				StyleFunc: ui.Colored(colors.Muted),
			},
		}},
	}
	baseURL := provider.BaseURL
	baseURLCell := core.View{
		TestID: "provider-base-url-" + providerID,
		Style:  core.Style{MinWidth: core.Pt(0)},
		Children: []core.Node{shared.Tooltip{
			Text: baseURL, Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			Trigger: core.Text{
				Content: baseURL, MaxLines: 3, EllipsizeMode: core.EllipsizeTail,
				Style:     ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
				StyleFunc: ui.Colored(colors.Muted),
			},
		}},
	}
	modelsCell := core.View{
		TestID: "provider-models-" + providerID,
		Style:  core.Style{MinWidth: core.Pt(0)},
		Children: []core.Node{core.Text{
			ContentFunc: func() string { return modelCount }, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
			Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted),
		}},
	}
	keyCell := core.View{
		TestID: "provider-key-" + providerID,
		Style:  core.Style{MinWidth: core.Pt(0)},
		Children: []core.Node{
			shared.BadgeTestID(keyText, keyTone, "provider-key-badge-"+providerID),
		},
	}
	appliedApps := providerAppliedApps(*state, providerID)
	var appliedCell core.View
	if len(appliedApps) > 0 {
		children := make([]core.Node, 0, len(appliedApps))
		for _, app := range appliedApps {
			appCopy := app
			children = append(children, ui.Button{
				Text: appLabel(appCopy), Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
				TestID:  "provider-applied-chip-" + providerID + "-" + string(appCopy),
				OnPress: func() { w.openToolsDrawer(appCopy) },
			})
		}
		appliedCell = core.View{
			TestID:   "provider-applied-" + providerID,
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap, Gap: 4, MinWidth: core.Pt(0)},
			Children: children,
		}
	} else {
		appliedCell = core.View{
			TestID: "provider-not-applied-" + providerID,
			Style:  core.Style{MinWidth: core.Pt(0)},
			Children: []core.Node{core.Text{
				Content: "尚未应用到任何工具", MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
				Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted),
			}},
		}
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
				Children: []core.Node{shared.Badge(symbol, tone)},
			},
		}
	})
	syncSlot := core.View{
		Style:    core.Style{Width: core.Pt(24), FlexShrink: core.NoShrink, Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		Children: []core.Node{syncBadge},
	}
	actions := []core.Node{
		syncSlot,
		ui.Button{
			Text: "应用到工具", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
			Disabled: func() bool { return w.runningAction.Get() },
			OnPress:  func() { w.openApplyTargets(providerID) },
			TestID:   "provider-apply-targets-" + providerID,
		},
	}
	targets := providerSyncTargets(providerSyncApps(*state, provider))
	hasTargets := len(targets.Targets) > 0
	buttonTitle := targets.ButtonTitle
	syncTooltip := func() string {
		if w.runningAction.Get() {
			return "正在执行其他操作，请稍候。"
		}
		if len(appliedApps) == 0 {
			return buttonTitle
		}
		if !hasTargets {
			return buttonTitle
		}
		return ""
	}
	actions = append(actions, shared.Tooltip{
		TextFunc: syncTooltip,
		Trigger: ui.Button{
			Text: "同步模型", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
			Disabled: func() bool { return w.runningAction.Get() || !hasTargets },
			OnPress:  func() { w.openSyncForProvider(providerID) },
			TestID:   "provider-sync-" + providerID,
		},
	})
	actionsCell := core.View{
		TestID:   "provider-actions-" + providerID,
		Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd, Gap: 8, MinWidth: core.Pt(0)},
		Children: actions,
	}
	return core.View{
		TestID:  "provider-card-" + providerID,
		OnPress: func(core.PressEvent) { edit() },
		NoFocus: true,
		Style: providerTableRowStyle().Merge(core.Style{
			Padding: core.Symmetric(10, 8), Borders: core.Edges{Bottom: 1},
		}),
		StyleFunc: func() core.Style {
			return core.Style{
				Hover:        &core.Style{Background: colors.Hover()},
				Active:       &core.Style{Background: colors.Pressed()},
				BorderColors: core.EdgeColors{Bottom: colors.Line()},
			}
		},
		Children: []core.Node{providerCell, protocolCell, baseURLCell, modelsCell, keyCell, appliedCell, actionsCell},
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
