package providers

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/agents"
	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

type toolCardItem struct {
	AppState      domain.ProviderAppState
	Entries       []domain.ProviderAppEntry
	MatchedByTool bool
}

func entryMatchesQuery(entry domain.ProviderAppEntry, query string, providers []domain.ProviderView) bool {
	haystack := make([]string, 0, 12)
	if label := entryProviderLabel(entry, providers); label != nil {
		haystack = append(haystack, *label)
	}
	haystack = append(haystack, entry.Key)
	if entry.Label != nil {
		haystack = append(haystack, *entry.Label)
	}
	if entry.BaseURL != nil {
		haystack = append(haystack, *entry.BaseURL)
	}
	if entry.DefaultModelID != nil {
		haystack = append(haystack, *entry.DefaultModelID)
	}
	haystack = append(haystack, entry.ModelIDs...)
	haystack = append(haystack, entry.Notes...)
	if entry.Protocol != nil {
		haystack = append(haystack, protocolLabel(*entry.Protocol))
	}
	return strings.Contains(strings.ToLower(strings.Join(haystack, " ")), query)
}

func toolMatchesQuery(appState domain.ProviderAppState, query string) bool {
	haystack := make([]string, 0, 4+len(appState.ConfigPaths)+len(appState.SupportedProtocols))
	haystack = append(haystack, appLabel(appState.App))
	haystack = append(haystack, appState.ConfigPaths...)
	for _, protocol := range appState.SupportedProtocols {
		haystack = append(haystack, protocolLabel(protocol))
	}
	return strings.Contains(strings.ToLower(strings.Join(haystack, " ")), query)
}

func filterToolCards(state *domain.ProvidersState, queryRaw, status string) ([]toolCardItem, bool) {
	query := strings.ToLower(strings.TrimSpace(queryRaw))
	hasFilter := query != "" || status != "all"
	items := make([]toolCardItem, 0, len(state.Apps))
	for _, appState := range state.Apps {
		matchedByTool := query != "" && toolMatchesQuery(appState, query)
		entries := make([]domain.ProviderAppEntry, 0)
		for _, entry := range appState.Entries {
			if status != "all" && string(entry.Status) != status {
				continue
			}
			if query != "" && !matchedByTool && !entryMatchesQuery(entry, query, state.Providers) {
				continue
			}
			entries = append(entries, entry)
		}
		if !hasFilter || len(entries) > 0 || (matchedByTool && status == "all") {
			items = append(items, toolCardItem{AppState: appState, Entries: entries, MatchedByTool: matchedByTool})
		}
	}
	return items, hasFilter
}

func (w *workspace) buildToolDrawer(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	closeDrawer := func() { w.closeToolsDrawer() }
	focusApp := domain.ProviderApp(w.toolsFocusApp.GetUntracked())
	focusDone := false
	refs := map[domain.ProviderApp]*core.Ref{}

	description := "反读各工具的全局配置文件；「reins-」前缀条目按 providers.yaml 归类为「已应用 / 配置有偏差」，其余按外部配置展示。已应用的条目可以重新打开应用弹窗调整模型目录；默认模型与思考等级在本页切换。"
	toolbar := core.Show{When: func() bool { return w.state.Get() != nil }, Then: func(cx *core.Scope) core.Node {
		filterOptions := []ui.Option[string]{
			{Value: "all", Label: "全部", TestID: "tools-filter-all"},
			{Value: "applied", Label: "已应用", TestID: "tools-filter-applied"},
			{Value: "drifted", Label: "配置有偏差", TestID: "tools-filter-drifted"},
			{Value: "external", Label: "外部配置", TestID: "tools-filter-external"},
		}
		return core.View{
			TestID:    "tools-toolbar",
			Style:     core.Style{Position: core.Sticky, Top: core.Pt(0), Padding: core.Edges{Bottom: 8}},
			StyleFunc: ui.Filled(colors.Surface),
			Children: []core.Node{shared.Toolbar(
				ui.Input{
					Value: func() string { return w.toolsQuery.Get() }, OnChange: w.setToolsQuery,
					Placeholder: "搜索提供商、注册键、模型或路径", Label: "搜索工具配置", TestID: "tools-search",
					Style: core.Style{Width: core.Pt(280)},
				},
				ui.Tabs[string]{
					Options: filterOptions, Value: func() string { return w.toolsStatus.Get() },
					OnChange: w.setToolsStatus, Label: "按状态筛选", TestID: "tools-status-filter",
					Size: ui.SizeSmall, Variant: ui.TabsSegmented,
				},
			)},
		}
	}}
	errorBox := shared.LoadErrorBox(
		func() string { return w.errorMsg.Get() },
		func() bool { return w.loadingState.Get() },
		"重试", w.retryProvidersState, "tools-load-error",
	)
	loading := core.Show{When: func() bool { return w.loadingState.Get() }, Then: func(*core.Scope) core.Node {
		return shared.EmptyState("读取中…", "tools-loading")
	}}
	body := core.Dynamic(func(cx *core.Scope) core.Node {
		state := w.state.Get()
		if state == nil || w.loadingState.Get() {
			return core.Group(nil)
		}
		items, hasFilter := filterToolCards(state, w.toolsQuery.Get(), w.toolsStatus.Get())
		if len(items) == 0 {
			text := "还没有可查看的工具配置。"
			if hasFilter {
				text = "没有匹配的工具配置。"
			}
			return shared.EmptyState(text, "tools-empty")
		}
		cards := make([]core.Node, 0, len(items))
		appErrors := w.appErrors.Get()
		defaultErrors := w.toolsDefaultErrors.Get()
		for _, item := range items {
			it := item
			ref := &core.Ref{}
			refs[it.AppState.App] = ref
			cards = append(cards, w.buildToolCard(cx, ref, it, hasFilter, state.Providers, appErrors, defaultErrors))
		}
		if focusApp != "" && !focusDone {
			focusDone = true
			if ref, ok := refs[focusApp]; ok && ref != nil {
				cx.Post(func() {
					ref.Reveal(core.RevealOptions{Vertical: core.ScrollAlignStart, Animated: false, Margin: core.Edges{Top: 80}})
				})
			}
		}
		return core.View{TestID: "tools-cards", Children: []core.Node{shared.StackGap(12, cards...)}}
	})
	footer := []core.Node{ui.Button{Text: "关闭", Variant: ui.ButtonSecondary, OnPress: closeDrawer, TestID: "tools-close"}}
	return shared.Dialog(shared.DialogProps{
		Open: func() bool { return w.toolsOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				closeDrawer()
			}
		},
		TestID:      "provider-tools-drawer",
		Title:       "工具配置",
		Eyebrow:     "应用到工具",
		Description: description,
		Width:       shared.DialogWidthWide,
		BodyTestID:  "tools-scroll",
		Body:        []core.Node{toolbar, errorBox, loading, body},
		Footer:      footer,
		CloseTestID: "tools-close-icon",
	})
}

func (w *workspace) buildToolCard(cx *core.Scope, ref *core.Ref, item toolCardItem, hasActiveFilter bool, providers []domain.ProviderView, appErrors map[domain.ProviderApp]string, defaultErrors map[domain.ProviderApp]string) core.Node {
	colors := ui.ColorsOf(cx)
	appState := item.AppState
	app := appState.App
	loading := func() bool { return w.runningAction.Get() }
	headerChildren := []core.Node{
		core.Text{Content: appLabel(app), Style: ui.TypeTitle, StyleFunc: ui.Colored(colors.Text)},
	}
	if len(appState.BehaviorNotes) > 0 {
		headerChildren = append(headerChildren, ui.IconButton{
			Icon: lucide.CircleQuestionMark, Label: appLabel(app) + " 行为说明", Size: 22, IconSize: 14,
			OnPress: func() { w.openBehaviorHelp(app) }, TestID: "tool-help-" + string(app),
		})
	}
	headerChildren = append(headerChildren,
		shared.Badge(targetModeLabel(appState.Additive), shared.ToneNeutral),
	)
	countText := itoa(len(item.Entries)) + " 个条目"
	if hasActiveFilter {
		countText = itoa(len(item.Entries)) + " 个匹配条目"
	}
	headerChildren = append(headerChildren, core.Text{Content: countText, Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)})
	header := shared.Toolbar(headerChildren...)

	defaultsChildren := make([]core.Node, 0, 2)
	modelOptions := toolDefaultModelOptions(appState, providers)
	uiModelOptions := make([]ui.Option[string], 0, len(modelOptions))
	for _, option := range modelOptions {
		uiModelOptions = append(uiModelOptions, ui.Option[string]{Value: option.Value, Label: option.Label})
	}
	defaultsChildren = append(defaultsChildren, shared.StackGap(4,
		shared.Muted("默认模型"),
		ui.Select[string]{
			Options: uiModelOptions, Value: func() string { return toolDefaultModelValue(appState) },
			OnChange:    func(value string) { w.setToolDefaultModel(app, value) },
			Placeholder: "未设置", Disabled: func() bool { return loading() || len(modelOptions) == 0 },
			Label: "默认模型", TestID: "tool-default-model-" + string(app),
			Style: core.Style{Width: core.Pct(100)},
		},
	))
	if len(appState.SupportedReasoningLevels) > 0 {
		levelOpts := toolLevelOptions(appState)
		uiLevelOpts := make([]ui.Option[string], 0, len(levelOpts))
		for _, option := range levelOpts {
			uiLevelOpts = append(uiLevelOpts, ui.Option[string]{Value: option.Value, Label: option.Label})
		}
		hasDefaultEntry := currentDefaultEntry(appState) != nil
		defaultsChildren = append(defaultsChildren, shared.StackGap(4,
			shared.Muted("默认思考等级"),
			ui.Select[string]{
				Options: uiLevelOpts, Value: func() string { return toolDefaultReasoningValue(appState) },
				OnChange: func(value string) { w.setToolDefaultReasoning(app, value) },
				Disabled: func() bool { return loading() || !hasDefaultEntry },
				Label:    "默认思考等级", TestID: "tool-default-level-" + string(app),
				Style: core.Style{Width: core.Pct(100)},
			},
		))
	}
	defaults := core.View{
		TestID:   "tool-defaults-" + string(app),
		Children: []core.Node{shared.Grid(360, 12, defaultsChildren...)},
	}

	metaNodes := make([]core.Node, 0, 3)
	if len(appState.ConfigPaths) > 0 {
		metaChildren := []core.Node{shared.Muted("配置")}
		for _, path := range appState.ConfigPaths {
			pathCopy := path
			metaChildren = append(metaChildren, shared.Tooltip{
				Text:  pathCopy,
				Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)},
				Trigger: core.Text{
					Content: pathCopy, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
					Style:     ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
					StyleFunc: ui.Colored(colors.Muted),
				},
			})
		}
		metaNodes = append(metaNodes, core.View{
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap, Gap: 8, MinWidth: core.Pt(0)},
			Children: metaChildren,
		})
	}
	if len(appState.SupportedProtocols) > 0 {
		protocols := make([]string, 0, len(appState.SupportedProtocols))
		for _, protocol := range appState.SupportedProtocols {
			protocols = append(protocols, protocolLabel(protocol))
		}
		metaNodes = append(metaNodes, ui.Wrap{Children: []core.Node{
			shared.Muted("协议"),
			core.Text{Content: strings.Join(protocols, " · "), Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
		}})
	}
	if mapping := reasoningEffortMappingText(appState); mapping != nil {
		metaNodes = append(metaNodes, ui.Wrap{Children: []core.Node{
			shared.Muted("思考等级"),
			core.Text{Content: *mapping, Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
		}})
	}
	var metaNode core.Node = core.Group(nil)
	if len(metaNodes) > 0 {
		metaNode = core.View{TestID: "tool-meta-" + string(app), Children: []core.Node{shared.StackGap(4, metaNodes...)}}
	}

	body := []core.Node{defaults, metaNode}
	if appState.LoadError != nil && *appState.LoadError != "" {
		message := "读取失败：" + *appState.LoadError
		body = append(body, shared.LoadErrorBox(func() string { return message }, nil, "重试", func() { w.reloadProviderAppState(app) }, "tool-load-error-"+string(app)))
	}
	if message := appErrors[app]; message != "" {
		text := "刷新失败：" + message
		body = append(body, shared.LoadErrorBox(func() string { return text }, nil, "重试", func() { w.reloadProviderAppState(app) }, "tool-refresh-error-"+string(app)))
	}
	if message := defaultErrors[app]; message != "" {
		body = append(body, shared.FieldError(message, "tool-default-error-"+string(app)))
	}

	tableChildren := []core.Node{}
	if len(item.Entries) == 0 {
		tableChildren = append(tableChildren, shared.Muted("无提供商"))
	}
	for _, entry := range item.Entries {
		tableChildren = append(tableChildren, w.buildToolEntryRow(cx, app, entry, providers, loading))
	}
	table := core.View{TestID: "tool-entries-" + string(app), Children: []core.Node{shared.StackGap(4, tableChildren...)}}
	body = append(body, shared.Divider(), table)

	card := shared.SectionCard(shared.SectionCardProps{
		Header:   []core.Node{header},
		Children: body,
		Flat:     true,
	})
	return core.View{
		TestID:   "tool-card-" + string(app),
		Ref:      ref,
		Children: []core.Node{card},
	}
}

func (w *workspace) buildToolEntryRow(cx *core.Scope, app domain.ProviderApp, entry domain.ProviderAppEntry, providers []domain.ProviderView, loading func() bool) core.Node {
	colors := ui.ColorsOf(cx)
	entryCopy := entry
	primary := entryPrimaryLabel(entryCopy, providers)
	headerChildren := []core.Node{
		core.Text{
			Content: primary, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
			Style:     ui.TypeLabel.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
			StyleFunc: ui.Colored(colors.Text),
		},
	}
	if entryCopy.Status == domain.EntryStatusDrifted {
		headerChildren = append(headerChildren, core.View{
			Style:    core.Style{FlexShrink: core.NoShrink},
			Children: []core.Node{shared.Badge("配置有偏差", shared.ToneWarn)},
		})
	}
	protocolText := "—"
	if entryCopy.Protocol != nil {
		if label := protocolLabel(*entryCopy.Protocol); label != "" {
			protocolText = label
		}
	}
	modelsText := "—"
	if len(entryCopy.ModelIDs) > 0 {
		modelsText = strings.Join(entryCopy.ModelIDs, "、")
	}
	actionNodes := make([]core.Node, 0, 3)
	if provider := reapplyProvider(entryCopy, providers); provider != nil {
		providerCopy := *provider
		actionNodes = append(actionNodes, ui.Button{
			Text: "重新应用", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
			Disabled: loading, OnPress: func() { w.openApplyDialog(app, providerCopy.ID) },
			TestID: "tool-reapply-" + string(app) + "-" + entryCopy.Key,
		})
	}
	if entryCopy.ProviderID != nil && entryCopy.Status != domain.EntryStatusExternal {
		providerID := *entryCopy.ProviderID
		key := entryCopy.Key
		actionNodes = append(actionNodes, ui.Button{
			Text: "移除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
			Disabled: loading, OnPress: func() { w.requestRemoveManaged(app, providerID, key) },
			TestID: "tool-remove-" + string(app) + "-" + entryCopy.Key,
		})
	}
	if entryCopy.Status == domain.EntryStatusExternal && app != agents.ProviderClaude {
		key := entryCopy.Key
		actionNodes = append(actionNodes, ui.Button{
			Text: "删除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
			Disabled: loading, OnPress: func() { w.requestRemoveExternal(app, key) },
			TestID: "tool-delete-" + string(app) + "-" + entryCopy.Key,
		})
	}
	providerHeader := core.View{
		TestID: "tool-entry-provider-" + string(app) + "-" + entryCopy.Key,
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6,
			FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0),
		},
		Children: headerChildren,
	}
	headerChildrenNodes := []core.Node{providerHeader}
	if len(actionNodes) > 0 {
		headerChildrenNodes = append(headerChildrenNodes, core.View{
			Style:    core.Style{FlexShrink: core.NoShrink},
			Children: []core.Node{shared.Toolbar(actionNodes...)},
		})
	}
	headerRow := core.View{
		Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, MinWidth: core.Pt(0)},
		Children: headerChildrenNodes,
	}

	metaNodes := make([]core.Node, 0, 6)
	if primary != entryCopy.Key {
		metaNodes = append(metaNodes, shared.Tooltip{
			Text:  entryCopy.Key,
			Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			Trigger: core.Text{
				Content: entryCopy.Key, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
				Style:     ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
				StyleFunc: ui.Colored(colors.Muted),
			},
		})
	}
	if entryCopy.BaseURL != nil && *entryCopy.BaseURL != "" {
		baseURL := *entryCopy.BaseURL
		metaNodes = append(metaNodes, shared.Tooltip{
			Text:  baseURL,
			Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			Trigger: core.Text{
				Content: baseURL, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
				Style:     ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
				StyleFunc: ui.Colored(colors.Muted),
			},
		})
	}
	for _, note := range entryCopy.Notes {
		metaNodes = append(metaNodes, core.Text{
			Content: note, Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted),
			MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
		})
	}
	metaNodes = append(metaNodes,
		core.View{
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, MinWidth: core.Pt(0)},
			Children: []core.Node{
				core.View{Style: core.Style{FlexShrink: core.NoShrink}, Children: []core.Node{shared.Muted("协议")}},
				core.Text{
					Content: protocolText, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
					Style:     ui.TypeCaption.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
					StyleFunc: ui.Colored(colors.Text),
				},
			},
		},
		core.View{
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, MinWidth: core.Pt(0)},
			Children: []core.Node{
				core.View{Style: core.Style{FlexShrink: core.NoShrink}, Children: []core.Node{shared.Muted("模型")}},
				shared.Tooltip{
					Text:  modelsText,
					Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
					Trigger: core.Text{
						Content: modelsText, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
						Style:     ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
						StyleFunc: ui.Colored(colors.Text),
					},
				},
			},
		},
	)
	row := core.View{
		Style: core.Style{Gap: 4, Padding: core.Symmetric(6, 4), MinWidth: core.Pt(0)},
		Children: []core.Node{
			headerRow,
			shared.StackGap(4, metaNodes...),
		},
	}
	return core.View{
		TestID:   "tool-entry-" + string(app) + "-" + entryCopy.Key,
		Children: []core.Node{shared.Divider(), row},
	}
}
