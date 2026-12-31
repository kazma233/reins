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
	haystack := make([]string, 0, 5+len(appState.ConfigPaths)+len(appState.SupportedProtocols))
	haystack = append(haystack, appLabel(appState.App))
	if appState.Profile != "" {
		haystack = append(haystack, appState.Profile)
	}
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
	closeDrawer := func() { w.closeToolsDrawer() }
	focusTarget := w.toolsFocus.GetUntracked()
	focusDone := false
	refs := map[providerTarget]*core.Ref{}

	description := "反读各工具的全局配置文件；「reins-」前缀条目按 providers.yaml 归类为「已应用 / 配置有偏差」，其余按外部配置展示。已应用的条目可以重新打开应用弹窗调整模型目录；默认模型与思考等级在本页切换。"
	toolbar := core.Show{When: func() bool { return w.state.Get() != nil }, Then: func(cx *core.Scope) core.Node {
		filterOptions := []ui.Option[string]{
			{Value: "all", Label: "全部", TestID: "tools-filter-all"},
			{Value: "applied", Label: "已应用", TestID: "tools-filter-applied"},
			{Value: "drifted", Label: "配置有偏差", TestID: "tools-filter-drifted"},
			{Value: "external", Label: "外部配置", TestID: "tools-filter-external"},
		}
		return core.View{
			TestID: "tools-toolbar",
			Style:  core.Style{Padding: core.Edges{Bottom: 8}},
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
		for index, item := range items {
			it := item
			ref := &core.Ref{}
			refs[targetOfState(it.AppState)] = ref
			if index > 0 {
				// 横线只出现在两个工具之间。
				cards = append(cards, core.View{
					TestID: "tools-divider-" + itoa(index-1),
					Style:  core.Style{Height: core.Pt(1), FlexShrink: core.NoShrink, Background: ui.ColorLine},
				})
			}
			cards = append(cards, w.buildToolCard(cx, ref, it, hasFilter, state.Providers, appErrors))
		}
		if focusTarget.App != "" && !focusDone {
			focusDone = true
			if ref, ok := refs[focusTarget]; ok && ref != nil {
				cx.Post(func() {
					ref.Reveal(core.RevealOptions{Vertical: core.ScrollAlignStart, Animated: false, Margin: core.Edges{Top: 8}})
				})
			}
		}
		return core.View{
			TestID:   "tools-cards",
			Style:    core.Style{Direction: core.Column, MinWidth: core.Pt(0)},
			Children: cards,
		}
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

func (w *workspace) buildToolCard(cx *core.Scope, ref *core.Ref, item toolCardItem, hasActiveFilter bool, providers []domain.ProviderView, appErrors map[providerTarget]string) core.Node {
	colors := ui.ColorsOf(cx)
	appState := item.AppState
	app := appState.App
	target := targetOfState(appState)
	key := target.key()
	loading := func() bool { return w.runningAction.Get() }
	headerTitleChildren := make([]core.Node, 0, 2)
	if spec := agents.SpecByProviderApp(app); spec != nil {
		headerTitleChildren = append(headerTitleChildren, core.View{
			TestID:   "tool-agent-icon-" + key,
			Style:    core.Style{FlexShrink: core.NoShrink},
			Children: []core.Node{shared.AgentIcon(spec.Key, 16)},
		})
	}
	headerTitleChildren = append(headerTitleChildren, core.Text{Content: appLabel(app), Style: ui.TypeTitle.Merge(core.Style{Color: core.ColorText, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)})})
	headerLeft := []core.Node{
		core.View{
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, MinWidth: core.Pt(0)},
			Children: headerTitleChildren,
		},
	}
	if target.Profile != "" {
		headerLeft = append(headerLeft, profileTag(target, "tool-profile-tag-"+key))
	}
	if len(appState.BehaviorNotes) > 0 {
		notesText := strings.Join(appState.BehaviorNotes, "\n")
		headerLeft = append(headerLeft, shared.Tooltip{
			Text:         notesText,
			BubbleTestID: "tool-help-bubble-" + key,
			Trigger: shared.TipIconButton(shared.TipIconProps{
				Icon:      lucide.CircleQuestionMark,
				LabelFunc: func() string { return target.label() + " 行为说明" },
				Size:      22,
				IconSize:  14,
				TestID:    "tool-help-" + key,
			}),
		})
	}
	headerRight := []core.Node{
		shared.Badge(targetModeLabel(appState.Additive), shared.ToneNeutral),
	}
	header := core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, MinWidth: core.Pt(0)},
		Children: []core.Node{
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, FlexGrow: 1, MinWidth: core.Pt(0)}, Children: headerLeft},
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexShrink: core.NoShrink}, Children: headerRight},
		},
	}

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
			OnChange:    func(value string) { w.setToolDefaultModel(target, value) },
			Placeholder: "未设置", Disabled: func() bool { return loading() || len(modelOptions) == 0 },
			Label: "默认模型", TestID: "tool-default-model-" + key,
			Searchable: true, SearchPlaceholder: "搜索模型", Empty: "没有匹配的模型。",
			Style: core.Style{Width: core.Pct(100)},
		},
	))
	if len(appState.SupportedReasoningLevels) > 0 {
		levelOpts := toolLevelOptions(appState, providers)
		uiLevelOpts := make([]ui.Option[string], 0, len(levelOpts))
		for _, option := range levelOpts {
			opt := option
			uiLevelOpts = append(uiLevelOpts, ui.Option[string]{
				Value: opt.Value, Label: opt.Label,
				Disabled: func() bool { return opt.Disabled },
			})
		}
		hasDefaultEntry := currentDefaultEntry(appState) != nil
		defaultsChildren = append(defaultsChildren, shared.StackGap(4,
			shared.Muted("默认思考等级"),
			ui.Select[string]{
				Options: uiLevelOpts, Value: func() string { return toolDefaultReasoningValue(appState) },
				OnChange: func(value string) { w.setToolDefaultReasoning(target, value) },
				Disabled: func() bool { return loading() || !hasDefaultEntry },
				Label:    "默认思考等级", TestID: "tool-default-level-" + key,
				Style: core.Style{Width: core.Pct(100)},
			},
		))
	}
	defaults := core.View{
		TestID:   "tool-defaults-" + key,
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
					Content: pathCopy, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}).Merge(core.Style{Color: core.ColorTextMuted}),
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
			core.Text{Content: strings.Join(protocols, " · "), Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})},
		}})
	}
	if mapping := reasoningEffortMappingText(appState); mapping != nil {
		metaNodes = append(metaNodes, ui.Wrap{Children: []core.Node{
			shared.Muted("思考等级"),
			core.Text{Content: *mapping, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})},
		}})
	}
	var metaNode core.Node = core.Group(nil)
	if len(metaNodes) > 0 {
		metaNode = core.View{TestID: "tool-meta-" + key, Children: []core.Node{shared.StackGap(4, metaNodes...)}}
	}

	body := []core.Node{defaults, metaNode}
	if appState.LoadError != nil && *appState.LoadError != "" {
		message := "读取失败：" + *appState.LoadError
		body = append(body, shared.LoadErrorBox(func() string { return message }, nil, "重试", func() { w.reloadProviderTargetState(target) }, "tool-load-error-"+key))
	}
	if message := appErrors[target]; message != "" {
		text := "刷新失败：" + message
		body = append(body, shared.LoadErrorBox(func() string { return text }, nil, "重试", func() { w.reloadProviderTargetState(target) }, "tool-refresh-error-"+key))
	}

	// 标题与工具头对齐；只有表格本体相对工具头缩进 1 个字符，表头下与行间的 hairline 属于该缩进区域。
	titleText := "已配置供应商："
	if len(item.Entries) == 0 {
		titleText = "未配置供应商"
	}
	titleChildren := []core.Node{core.Text{
		Content: titleText, Style: ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium}).Merge(core.Style{Color: core.ColorText}),
	}}
	titleStyle := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 8, MinWidth: core.Pt(0)}
	if len(item.Entries) > 0 {
		// 条目数跟随条目标题行，工具头只保留工具级信息。
		countText := itoa(len(item.Entries)) + " 个条目"
		if hasActiveFilter {
			countText = itoa(len(item.Entries)) + " 个匹配条目"
		}
		titleChildren = append(titleChildren, core.Text{Content: countText, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})})
		titleStyle = titleStyle.Merge(core.Style{Padding: core.Edges{Bottom: 6}})
	}
	title := core.View{
		TestID:   "tool-entries-title-" + key,
		Style:    titleStyle,
		Children: titleChildren,
	}
	body = append(body, title)
	if len(item.Entries) > 0 {
		tableChildren := []core.Node{w.buildToolEntryHeader(colors, target)}
		for index, entry := range item.Entries {
			tableChildren = append(tableChildren, w.buildToolEntryRow(cx, target, entry, providers, loading, index < len(item.Entries)-1))
		}
		table := core.View{
			TestID:   "tool-entries-" + key,
			Style:    core.Style{Direction: core.Column, MinWidth: core.Pt(0), Padding: core.Edges{Left: 12}},
			Children: []core.Node{core.View{Style: core.Style{Direction: core.Column, MinWidth: core.Pt(0)}, Children: tableChildren}},
		}
		body = append(body, table)
	}

	cardChildren := append([]core.Node{header}, body...)
	return core.View{
		TestID: "tool-card-" + key,
		Ref:    ref,
		Style: core.Style{
			Direction: core.Column, Gap: 12, MinWidth: core.Pt(0),
			Padding: core.Edges{Top: 16, Right: 4, Bottom: 16, Left: 4},
		},
		Children: cardChildren,
	}
}

// 模型列略宽并允许换行；协议与地址同列，地址换行展示。
const toolEntryTableColumns = "minmax(170px, 1.35fr) minmax(190px, 1.45fr) minmax(220px, 1.85fr) 148px"

func toolEntryRowStyle() core.Style {
	return core.Style{
		Display:             core.DisplayGrid,
		GridTemplateColumns: core.GridTracks(toolEntryTableColumns),
		AlignItems:          core.AlignStart,
		ColumnGap:           12,
		MinWidth:            core.Pt(0),
	}
}

func (w *workspace) buildToolEntryHeader(colors ui.Colors, target providerTarget) core.Node {
	key := target.key()
	caption := func(text string, alignRight bool) core.Node {
		style := ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium})
		if alignRight {
			style = style.Merge(core.Style{TextAlign: core.TextAlignRight})
		}
		return core.Text{Content: text, Style: (style).Merge(core.Style{Color: core.ColorTextMuted})}
	}
	return core.View{
		TestID: "tool-entries-header-" + key,
		Style: toolEntryRowStyle().Merge(core.Style{
			Padding: core.Symmetric(4, 4), Borders: core.Edges{Bottom: 1},
		}),
		StyleFunc: func() core.Style {
			return core.Style{BorderColors: core.EdgeColors{Bottom: colors.Line()}}
		},
		Children: []core.Node{
			caption("提供商", false),
			caption("协议 / 地址", false),
			caption("模型", false),
			caption("操作", true),
		},
	}
}

func (w *workspace) buildToolEntryRow(cx *core.Scope, target providerTarget, entry domain.ProviderAppEntry, providers []domain.ProviderView, loading func() bool, withDivider bool) core.Node {
	colors := ui.ColorsOf(cx)
	app := target.App
	targetKey := target.key()
	entryCopy := entry
	primary := entryPrimaryLabel(entryCopy, providers)
	// 名称的完整值提示只包名称文字，避免悬停右侧问号时同时弹出名称与提示两个气泡。
	headerChildren := []core.Node{
		shared.Tooltip{
			Text:         primary,
			BubbleTestID: "tool-entry-name-bubble-" + targetKey + "-" + entryCopy.Key,
			Style:        core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			Trigger: core.Text{
				Content: primary, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeLabel.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}).Merge(core.Style{Color: core.ColorText}),
			},
		},
	}
	if len(entryCopy.Notes) > 0 {
		// 条目的提示文字仅在 hover 时展开，避免行内堆叠小字遮挡供应商名称。
		headerChildren = append(headerChildren, shared.Tooltip{
			Text:         strings.Join(entryCopy.Notes, "\n"),
			BubbleTestID: "tool-entry-help-bubble-" + targetKey + "-" + entryCopy.Key,
			Style:        core.Style{FlexShrink: core.NoShrink},
			Trigger: shared.TipIconButton(shared.TipIconProps{
				Icon:      lucide.CircleQuestionMark,
				LabelFunc: func() string { return primary + " 提示" },
				Size:      20,
				IconSize:  13,
				Tint:      colors.Muted,
				TestID:    "tool-entry-help-" + targetKey + "-" + entryCopy.Key,
			}),
		})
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
	modelsText := toolEntryModelsText(entryCopy)
	actionNodes := make([]core.Node, 0, 2)
	if provider := reapplyProvider(entryCopy, providers); provider != nil {
		providerCopy := *provider
		actionNodes = append(actionNodes, ui.Button{
			Text: "重新应用", Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
			Disabled: loading, OnPress: func() { w.openApplyDialog(target, providerCopy.ID) },
			TestID: "tool-reapply-" + targetKey + "-" + entryCopy.Key,
		})
	}
	if entryCopy.ProviderID != nil && entryCopy.Status != domain.EntryStatusExternal {
		providerID := *entryCopy.ProviderID
		entryKey := entryCopy.Key
		actionNodes = append(actionNodes, ui.Button{
			Text: "移除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
			Disabled: loading, OnPress: func() { w.requestRemoveManaged(target, providerID, entryKey) },
			TestID: "tool-remove-" + targetKey + "-" + entryCopy.Key,
		})
	}
	if entryCopy.Status == domain.EntryStatusExternal && app != agents.ProviderClaude {
		entryKey := entryCopy.Key
		actionNodes = append(actionNodes, ui.Button{
			Text: "删除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
			Disabled: loading, OnPress: func() { w.requestRemoveExternal(target, entryKey) },
			TestID: "tool-delete-" + targetKey + "-" + entryCopy.Key,
		})
	}
	providerHeader := core.View{
		TestID: "tool-entry-provider-" + targetKey + "-" + entryCopy.Key,
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6,
			FlexShrink: core.Shrink(1), MinWidth: core.Pt(0),
		},
		Children: headerChildren,
	}
	providerChildren := []core.Node{providerHeader}
	if primary != entryCopy.Key {
		providerChildren = append(providerChildren, shared.Tooltip{
			Text:  entryCopy.Key,
			Style: core.Style{MinWidth: core.Pt(0)},
			Trigger: core.Text{
				Content: entryCopy.Key, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}).Merge(core.Style{Color: core.ColorTextMuted}),
			},
		})
	}
	providerCell := core.View{
		Style:    core.Style{Direction: core.Column, Gap: 2, MinWidth: core.Pt(0)},
		Children: providerChildren,
	}
	baseURLText := "—"
	if entryCopy.BaseURL != nil && *entryCopy.BaseURL != "" {
		baseURLText = *entryCopy.BaseURL
	}
	addressChildren := []core.Node{
		core.Text{
			Content: protocolText, MaxLines: 2, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCaption.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}).Merge(core.Style{Color: core.ColorTextMuted}),
		},
	}
	if baseURLText != "—" {
		addressChildren = append(addressChildren, shared.Tooltip{
			Text:  baseURLText,
			Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			Trigger: core.Text{
				Content: baseURLText, MaxLines: 3, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}).Merge(core.Style{Color: core.ColorText}),
			},
		})
	}
	addressCell := core.View{
		TestID:   "tool-entry-address-" + targetKey + "-" + entryCopy.Key,
		Style:    core.Style{Direction: core.Column, Gap: 2, MinWidth: core.Pt(0)},
		Children: addressChildren,
	}
	modelsCell := core.View{
		TestID: "tool-entry-models-" + targetKey + "-" + entryCopy.Key,
		Style:  core.Style{MinWidth: core.Pt(0)},
		Children: []core.Node{shared.Tooltip{
			Text: modelsText, Style: core.Style{MinWidth: core.Pt(0)},
			Trigger: core.Text{
				Content: modelsText, MaxLines: 3, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}).Merge(core.Style{Color: core.ColorText}),
			},
		}},
	}
	actionCell := core.View{
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd,
			Wrap: core.Wrap, Gap: 6, MinWidth: core.Pt(0),
		},
		Children: actionNodes,
	}
	rowStyle := toolEntryRowStyle().Merge(core.Style{Padding: core.Symmetric(6, 4)})
	if withDivider {
		rowStyle = rowStyle.Merge(core.Style{Borders: core.Edges{Bottom: 1}})
	}
	return core.View{
		TestID: "tool-entry-" + targetKey + "-" + entryCopy.Key,
		Style:  rowStyle,
		StyleFunc: func() core.Style {
			if !withDivider {
				return core.Style{}
			}
			return core.Style{BorderColors: core.EdgeColors{Bottom: colors.Line()}}
		},
		Children: []core.Node{
			providerCell,
			addressCell,
			modelsCell,
			actionCell,
		},
	}
}
