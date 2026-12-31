package providers

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"reins/internal/agents"
	domain "reins/internal/providers"
)

func drawerState() *domain.ProvidersState {
	alpha := domain.ProviderView{
		ID: "alpha", Label: "Alpha", Protocol: domain.ProtocolOpenaiResponses,
		BaseURL: "https://alpha.test/v1", APIKey: new("sk-alpha"),
		Models: []domain.ProviderModelView{
			{ID: "model-a", Label: "Model A"},
			{ID: "model-b", Label: "Model B"},
		},
	}
	return &domain.ProvidersState{
		ConfigPath: "providers.yaml", Providers: []domain.ProviderView{alpha},
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.ConfigPaths = []string{"~/.codex/config.toml", "~/.codex/reins-models.json"}
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiResponses}
				s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}
				s.ReasoningLevelWrites = []domain.ReasoningEffortWrite{
					{Level: domain.ReasoningLow, Writes: "low"},
					{Level: domain.ReasoningMedium, Writes: "medium"},
					{Level: domain.ReasoningHigh, Writes: "xhigh"},
				}
				s.DefaultReasoningLevel = levelPointer(domain.ReasoningLow)
				s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
					e.ModelIDs = []string{"model-a", "model-b"}
					e.DefaultModelID = new("model-a")
					e.BaseURL = new("https://alpha.test/v1")
					e.Protocol = protocolPointer(domain.ProtocolOpenaiResponses)
				})}
			}),
			makeAppState(agents.ProviderClaude, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.ConfigPaths = []string{"~/.claude/settings.json"}
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolAnthropicMessages}
				s.BehaviorNotes = []string{"聚合模型对 Claude Code 是不认识的模型 ID。"}
				s.Entries = []domain.ProviderAppEntry{entryFor("", domain.EntryStatusExternal, func(e *domain.ProviderAppEntry) {
					e.ProviderID = nil
					e.Key = "manual-claude"
					e.Label = nil
					e.Protocol = protocolPointer(domain.ProtocolAnthropicMessages)
					e.ModelIDs = []string{"claude-model"}
					e.Notes = []string{"手工配置"}
				})}
			}),
			makeAppState(agents.ProviderOpencode, func(s *domain.ProviderAppState) {
				s.Additive = true
				s.ConfigPaths = []string{"~/.config/opencode/opencode.json"}
				s.BehaviorNotes = []string{"OpenCode 的隐形行为说明一。"}
				s.Entries = []domain.ProviderAppEntry{
					entryFor("alpha", domain.EntryStatusDrifted, func(e *domain.ProviderAppEntry) {
						e.Notes = []string{"base_url 与平台 alpha 当前配置不一致。"}
						e.BaseURL = new("https://old-alpha.test/v1")
						e.Protocol = protocolPointer(domain.ProtocolOpenaiChatCompletions)
						e.ModelIDs = []string{"model-a"}
					}),
					entryFor("", domain.EntryStatusExternal, func(e *domain.ProviderAppEntry) {
						e.ProviderID = nil
						e.Key = "ext-manual"
						e.Label = new("Ext Manual")
						e.BaseURL = new("https://ext.test/v1")
						e.Protocol = protocolPointer(domain.ProtocolAnthropicMessages)
						e.ModelIDs = []string{"ext-model"}
						e.Notes = []string{"手工添加说明"}
					}),
					entryFor("gone", domain.EntryStatusDrifted, func(e *domain.ProviderAppEntry) {
						e.Notes = []string{"平台已删除。"}
						e.Protocol = protocolPointer(domain.ProtocolOpenaiResponses)
					}),
				}
			}),
			makeAppState(agents.ProviderPi, func(s *domain.ProviderAppState) {
				s.Additive = true
				s.ConfigPaths = []string{"~/.pi/agent/settings.json"}
				s.Entries = []domain.ProviderAppEntry{}
			}),
			makeAppState(agents.ProviderZcode, func(s *domain.ProviderAppState) {
				s.Additive = true
				s.SupportedReasoningLevels = []domain.ReasoningLevel{}
				s.Entries = []domain.ProviderAppEntry{}
			}),
		},
	}
}

//go:fix inline
func protocolPointer(p domain.ProviderProtocol) *domain.ProviderProtocol { return new(p) }

func TestPROV14ToolConfigDrawerSearchFilterFocusAndHelp(t *testing.T) {
	state := drawerState()
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)

	// 从卡片已应用 chip 打开抽屉并定位目标工具卡片。
	app.Press("id:provider-applied-chip-alpha-codex")
	app.WaitFor("id:provider-tools-drawer", time.Second)
	app.Find("id:provider-tools-drawer >> text:\"工具配置\"")
	if !app.Exists("id:provider-tools-drawer >> text:反读各工具的全局配置文件；「reins-」前缀条目按 providers.yaml 归类为「已应用 / 配置有偏差」，其余按外部配置展示。已应用的条目可以重新打开应用弹窗调整模型目录；默认模型与思考等级在本页切换。") {
		t.Fatal("drawer description missing")
	}
	app.WaitFor("id:tools-toolbar", time.Second)
	if sticky := app.Find("id:tools-scroll").Sticky; len(sticky) > 0 {
		t.Fatalf("tools toolbar must scroll with content instead of sticking: %+v", sticky)
	}
	app.Find("id:tools-search")
	app.Find("id:tools-status-filter")
	app.Find("id:tool-card-codex")
	app.Find("id:tool-card-claude")
	app.Find("id:tool-card-opencode")
	app.Find("id:tool-card-pi")
	app.Find("id:tool-card-zcode")
	for _, key := range []string{"codex", "claude", "opencode", "pi", "zcode"} {
		if !app.Exists("id:tool-card-"+key+" >> id:tool-agent-icon-"+key) || !hasIconDescendant(app.Find("id:tool-agent-icon-"+key)) {
			t.Fatalf("tool card %s missing agent icon before tool name", key)
		}
	}
	for _, id := range []string{"tool-card-codex", "tool-card-claude", "tool-card-opencode"} {
		row := app.Find("id:" + id)
		if row.Style.BorderWidth != 0 || row.Style.CornerRadius != 0 ||
			row.Style.Borders.Bottom != 0 || row.Style.Borders.Top != 0 || row.Style.Borders.Left != 0 || row.Style.Borders.Right != 0 {
			t.Fatalf("%s must be a flat tool section without internal rules, separators live only between tools: style=%+v", id, row.Style)
		}
	}
	if !app.Exists("id:tools-divider-0") || !app.Exists("id:tools-divider-1") {
		t.Fatal("tool sections must be separated by explicit dividers")
	}
	container := app.Find("id:tools-cards").WindowFrame()
	rowFrame := app.Find("id:tool-card-codex").WindowFrame()
	if rowFrame.Origin.Y < container.Origin.Y-0.5 || rowFrame.Origin.Y+rowFrame.Size.Height > container.Origin.Y+container.Size.Height+0.5 {
		t.Fatalf("tool rows should sit inside the tools list: row=%+v list=%+v", rowFrame, container)
	}
	if !app.Exists("id:tool-entries-title-codex >> text:已配置供应商：") || !app.Exists("id:tool-entries-title-codex >> text:1 个条目") ||
		!app.Exists("id:tool-entries-title-opencode >> text:3 个条目") {
		t.Fatal("entry count must sit on the 已配置供应商 title line")
	}

	// 元信息 / 默认值 / 映射文本。
	app.Find("id:tool-default-model-codex")
	app.Find("id:tool-default-level-codex")
	if app.Exists("id:tool-default-level-zcode") {
		t.Fatal("ZCode has empty supported levels and must hide reasoning select")
	}
	if !app.Find("id:tool-default-level-pi").Props.Disabled {
		t.Fatal("Pi has no current default entry and must disable reasoning select")
	}
	if !app.Find("id:tool-default-model-pi").Props.Disabled {
		t.Fatal("Pi has no managed model entries and must disable default model select")
	}
	if !app.Exists("id:tool-card-codex >> text:~/.codex/config.toml") || !app.Exists("id:tool-card-codex >> text:~/.codex/reins-models.json") {
		t.Fatal("config paths missing")
	}
	if !app.Exists("id:tool-card-codex >> text:high→xhigh") {
		t.Fatal("reasoning mapping text missing")
	}
	if !app.Exists("id:tool-card-codex >> text:OpenAI Responses") {
		t.Fatal("supported protocols missing")
	}

	// 条目展示：紧凑表格列（提供商/协议与地址/模型/操作，无内部横线）；外部无 label 回退外部配置；drifted 徽标；notes/协议/地址/模型；动作条件。
	if !app.Exists("id:tool-entries-title-codex >> text:已配置供应商：") || !app.Exists("id:tool-entries-title-pi >> text:未配置供应商") {
		t.Fatal("tool entries must carry a 已配置供应商/未配置供应商 title")
	}
	if !app.Exists("id:tool-entries-header-codex >> text:提供商") ||
		!app.Exists("id:tool-entries-header-codex >> text:协议 / 地址") ||
		!app.Exists("id:tool-entries-header-codex >> text:模型") ||
		!app.Exists("id:tool-entries-header-codex >> text:操作") {
		t.Fatal("tool entries must render a compact table header with provider/address/model/action columns")
	}
	addressCell := app.Find("id:tool-entry-address-codex-reins-alpha")
	if addressCell == nil || !app.Exists("id:tool-entry-address-codex-reins-alpha >> text:OpenAI Responses") ||
		!app.Exists("id:tool-entry-address-codex-reins-alpha >> text:https://alpha.test/v1") {
		t.Fatal("protocol and base URL must share the address column")
	}
	if app.Exists("id:tool-entry-provider-codex-reins-alpha >> text:https://alpha.test/v1") {
		t.Fatal("base URL must not stay in the provider column")
	}
	addressURL := app.Find("id:tool-entry-address-codex-reins-alpha >> text:https://alpha.test/v1")
	if addressURL == nil || addressURL.MaxLines != 3 {
		t.Fatalf("base URL must wrap up to three lines: %+v", addressURL)
	}
	modelsText := app.Find("id:tool-entry-models-codex-reins-alpha >> text:model-a、model-b")
	if modelsText == nil || modelsText.MaxLines != 3 {
		t.Fatalf("model list must wrap up to three lines: %+v", modelsText)
	}
	modelsCellWidth := app.Find("id:tool-entry-models-codex-reins-alpha").WindowFrame().Size.Width
	if modelsCellWidth <= addressCell.WindowFrame().Size.Width {
		t.Fatalf("model column should be wider than address column: models=%.1f address=%.1f", modelsCellWidth, addressCell.WindowFrame().Size.Width)
	}
	entriesFrame := app.Find("id:tool-entries-header-opencode").WindowFrame()
	opencodeFrame := app.Find("id:tool-card-opencode").WindowFrame()
	if entriesFrame.Origin.X-opencodeFrame.Origin.X < 12 {
		t.Fatalf("entries table must be indented under its tool header: entries=%+v tool=%+v", entriesFrame, opencodeFrame)
	}
	titleFrame := app.Find("id:tool-entries-title-opencode").WindowFrame()
	if titleFrame.Origin.X-opencodeFrame.Origin.X >= 8 {
		t.Fatalf("entries title must align with tool header, not be indented: title=%+v tool=%+v", titleFrame, opencodeFrame)
	}
	if app.Find("id:tool-entries-header-opencode").Style.Borders.Bottom != 1 {
		t.Fatal("entries table header should carry a hairline")
	}
	if app.Find("id:tool-entry-opencode-ext-manual").Style.Borders.Bottom != 1 {
		t.Fatal("entries between others should carry a hairline")
	}
	if app.Find("id:tool-entry-opencode-reins-gone").Style.Borders.Bottom != 0 {
		t.Fatal("last entry row must not add a bottom hairline before the tool separator")
	}
	if !app.Exists("id:tool-entry-provider-claude-manual-claude >> text:外部配置") {
		t.Fatal("external fallback label missing")
	}
	providerHeader := app.Find("id:tool-entry-provider-codex-reins-alpha").WindowFrame()
	reapplyAction := app.Find("id:tool-reapply-codex-reins-alpha").WindowFrame()
	if reapplyAction.Origin.X < providerHeader.Origin.X+providerHeader.Size.Width-0.5 {
		t.Fatalf("entry action should sit in the entry header row: header=%+v action=%+v", providerHeader, reapplyAction)
	}
	if reapplyAction.Origin.Y >= providerHeader.Origin.Y+providerHeader.Size.Height ||
		reapplyAction.Origin.Y+reapplyAction.Size.Height <= providerHeader.Origin.Y {
		t.Fatalf("entry action must share the header row rather than a separate column: header=%+v action=%+v", providerHeader, reapplyAction)
	}
	if !app.Exists("id:tool-card-opencode >> text:配置有偏差") || !app.Exists("id:tool-card-opencode >> text:https://old-alpha.test/v1") {
		t.Fatal("drifted entry display missing")
	}
	if app.Exists("id:tool-card-opencode >> text:手工添加说明") || !app.Exists("id:tool-card-opencode >> text:ext-model") {
		t.Fatal("external entry notes must be hidden in row tooltip while models stay visible")
	}
	if !app.Exists("id:tool-entry-opencode-reins-alpha >> text:reins-alpha") {
		t.Fatal("provider entry key/alias must stay visible under the provider name")
	}
	if app.Exists("id:tool-entry-opencode-reins-alpha >> text:base_url 与平台 alpha 当前配置不一致。") {
		t.Fatal("provider entry notes must not inline under the provider name")
	}
	if app.Exists("id:tool-entry-help-codex-reins-alpha") {
		t.Fatal("provider entries without notes must not show the help question mark")
	}
	app.Find("id:tool-reapply-codex-reins-alpha")
	if app.Exists("id:tool-reapply-opencode-reins-gone") {
		t.Fatal("deleted provider drifted entry must not show reapply")
	}
	app.Find("id:tool-remove-codex-reins-alpha")
	if app.Exists("id:tool-delete-claude-manual-claude") || app.Exists("id:tool-remove-claude-manual-claude") {
		t.Fatal("Claude external entry must not be removable/deletable")
	}
	app.Find("id:tool-delete-opencode-ext-manual")
	if app.Exists("id:tool-remove-opencode-ext-manual") {
		t.Fatal("external entry must not show managed remove")
	}
	if app.Exists("id:tool-entries-pi") || app.Exists("id:tool-card-pi >> text:无提供商") {
		t.Fatal("empty tool entries must hide the table and avoid 无提供商 placeholder")
	}
	if !app.Exists("id:tool-entries-title-pi >> text:未配置供应商") {
		t.Fatal("empty tool entries must show 未配置供应商 on the title line")
	}

	// 供应商名称右侧的问号 hover 展示该条目的实际提示文字，注释不再平铺在行内。
	app.Hover("id:tool-entry-help-opencode-reins-alpha")
	app.Advance(600 * time.Millisecond)
	app.WaitFor("id:tool-entry-help-bubble-opencode-reins-alpha", time.Second)
	app.Find("id:tool-entry-help-bubble-opencode-reins-alpha >> text:base_url 与平台 alpha 当前配置不一致。")
	if app.Exists("id:tool-entry-name-bubble-opencode-reins-alpha") {
		t.Fatal("hovering the notes question mark must not also show the provider-name tooltip")
	}
	app.Hover("id:tools-toolbar")

	// 搜索：按条目字段匹配；非 all 筛选下仅工具名命中不作为保留条件。
	app.Type("id:tools-search", "ALPHA")
	app.WaitForGone("id:tool-card-claude", time.Second)
	app.WaitForGone("id:tool-card-pi", time.Second)
	app.Find("id:tool-card-codex")
	app.Find("id:tool-card-opencode")
	if !app.Exists("id:tool-entries-title-codex >> text:1 个匹配条目") {
		t.Fatal("matching entry count missing")
	}
	if app.Exists("id:tool-entry-opencode-ext-manual") {
		t.Fatal("nonmatching entry should be filtered while searching")
	}
	app.Clear("id:tools-search")
	app.WaitFor("id:tool-card-claude", time.Second)
	app.Type("id:tools-search", "codex")
	app.WaitForGone("id:tool-card-opencode", time.Second)
	app.Find("id:tool-card-codex")
	// 搜索 + 状态组合：status=external 时工具名命中会被隐藏。
	app.Clear("id:tools-search")
	app.WaitFor("id:tool-card-claude", time.Second)
	app.Press("id:tools-filter-external")
	app.WaitForGone("id:tool-card-codex", time.Second)
	app.Find("id:tool-card-claude")
	app.Find("id:tool-card-opencode")
	app.Find("id:tool-entries-title-opencode >> text:1 个匹配条目")
	app.Type("id:tools-search", "no-such-thing")
	app.WaitForGone("id:tool-card-opencode", time.Second)
	app.WaitFor("id:tools-empty", time.Second)
	app.Find("text:没有匹配的工具配置。")

	// 关闭重置搜索/筛选；重开又显示全部。
	app.Press("id:tools-close")
	app.WaitForGone("id:provider-tools-drawer", time.Second)
	app.Press("id:providers-open-tools")
	app.WaitFor("id:provider-tools-drawer", time.Second)
	app.WaitFor("id:tool-card-claude", time.Second)
	if app.Find("id:tools-search").Text != "" {
		t.Fatalf("search should reset, got %q", app.Find("id:tools-search").Text)
	}
	app.Find("id:tool-card-codex")

	// 行为说明：hover 问号直接展示提示，不打开二级弹窗。
	app.Hover("id:tool-help-opencode")
	app.Advance(600 * time.Millisecond)
	app.WaitFor("id:tool-help-bubble-opencode", time.Second)
	app.Find("id:tool-help-bubble-opencode >> text:OpenCode 的隐形行为说明一。")
	if app.Exists("id:provider-app-help-dialog") {
		t.Fatal("behavior notes must show on hover instead of opening a dialog")
	}
	app.Find("id:provider-tools-drawer")
	app.Press("id:tools-close")
	app.WaitForGone("id:provider-tools-drawer", time.Second)
}

func TestPROV14ToolDrawerEmptyStateAndLoadErrors(t *testing.T) {
	empty := &domain.ProvidersState{ConfigPath: "providers.yaml", Providers: []domain.ProviderView{}, Apps: []domain.ProviderAppState{}}
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return empty, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:providers-empty", time.Second)
	app.Press("id:providers-open-tools")
	app.WaitFor("id:provider-tools-drawer", time.Second)
	app.WaitFor("id:tools-empty", time.Second)
	app.Find("text:还没有可查看的工具配置。")
	app.Press("id:tools-close")
	app.WaitForGone("id:provider-tools-drawer", time.Second)

	loadErr := "配置文件坏了"
	alphaView := domain.ProviderView{ID: "alpha", Label: "Alpha", Protocol: domain.ProtocolOpenaiResponses, BaseURL: "https://alpha.test/v1", Models: []domain.ProviderModelView{}}
	state := &domain.ProvidersState{
		ConfigPath: "providers.yaml", Providers: []domain.ProviderView{alphaView},
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.LoadError = &loadErr
				s.Entries = []domain.ProviderAppEntry{}
			}),
		},
	}
	var mu sync.Mutex
	appStateCalls := 0
	failAppState := false
	api2 := &fakeAPI{}
	api2.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	repaired := makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
		s.Additive = false
		s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied)}
	})
	api2.getAppStateFn = func(app, profile string) (*domain.ProviderAppState, error) {
		mu.Lock()
		appStateCalls++
		fail := failAppState
		mu.Unlock()
		if fail {
			return nil, errors.New("刷新失败")
		}
		return &repaired, nil
	}
	app2 := startProvidersApp(t, api2, defaultTestEnv())
	app2.WaitFor("id:provider-card-alpha", time.Second)
	app2.Press("id:providers-open-tools")
	app2.WaitFor("id:provider-tools-drawer", time.Second)
	app2.WaitFor("id:tool-load-error-codex", time.Second)
	app2.Find("text:读取失败：配置文件坏了")
	// 刷新失败：保留旧卡、appErrors 落到该卡片，显示刷新失败。
	mu.Lock()
	failAppState = true
	mu.Unlock()
	app2.Press("id:tool-load-error-codex-retry")
	app2.WaitFor("id:tool-refresh-error-codex", time.Second)
	app2.Find("text:刷新失败：刷新失败")
	app2.WaitFor("id:tool-load-error-codex", time.Second)
	// 重试单卡刷新成功：只调 GetProviderAppState，替换卡片并清错误。
	mu.Lock()
	failAppState = false
	mu.Unlock()
	app2.Press("id:tool-refresh-error-codex-retry")
	app2.WaitForGone("id:tool-refresh-error-codex", time.Second)
	app2.WaitForGone("id:tool-load-error-codex", time.Second)
	app2.WaitFor("id:tool-reapply-codex-reins-alpha", time.Second)
	mu.Lock()
	if appStateCalls != 2 {
		t.Fatalf("GetProviderAppState calls = %d", appStateCalls)
	}
	mu.Unlock()
	allCalls := api2.Calls()
	if got := strings.Count(strings.Join(allCalls, ","), "GetProvidersState"); got != 1 {
		t.Fatalf("single-card retry reloaded whole page: %v", allCalls)
	}
	app2.Press("id:tools-close")
	app2.WaitForGone("id:provider-tools-drawer", time.Second)
}

func TestPROV16ToolDefaultsModelAndReasoning(t *testing.T) {
	state := drawerState()
	var mu sync.Mutex
	current := *state
	current.Apps = append([]domain.ProviderAppState{}, state.Apps...)
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) {
		mu.Lock()
		defer mu.Unlock()
		cp := current
		cp.Providers = append([]domain.ProviderView{}, current.Providers...)
		cp.Apps = append([]domain.ProviderAppState{}, current.Apps...)
		return &cp, nil
	}
	applyInputs := make(chan domain.ApplyProviderInput, 4)
	failApply := false
	api.applyFn = func(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error) {
		mu.Lock()
		fail := failApply
		mu.Unlock()
		if fail {
			return domain.ProviderMutationResult{}, errors.New("默认设置写不进去")
		}
		applyInputs <- input
		mu.Lock()
		for i := range current.Apps {
			if current.Apps[i].App != input.App {
				continue
			}
			cp := current.Apps[i]
			cp.Entries = make([]domain.ProviderAppEntry, len(current.Apps[i].Entries))
			copy(cp.Entries, current.Apps[i].Entries)
			for j := range cp.Entries {
				if cp.Entries[j].ProviderID != nil && *cp.Entries[j].ProviderID == input.ProviderID {
					cp.Entries[j].ModelIDs = append([]string{}, input.ModelIDs...)
					cp.Entries[j].DefaultModelID = new(input.DefaultModelID)
				}
			}
			if input.DefaultReasoningLevel != nil {
				lv := *input.DefaultReasoningLevel
				cp.DefaultReasoningLevel = &lv
			} else {
				cp.DefaultReasoningLevel = nil
			}
			current.Apps[i] = cp
		}
		mu.Unlock()
		return domain.ProviderMutationResult{Action: "apply", Detail: "已写入"}, nil
	}
	appStateCalls := make(chan string, 8)
	api.getAppStateFn = func(app, profile string) (*domain.ProviderAppState, error) {
		appStateCalls <- app
		mu.Lock()
		defer mu.Unlock()
		for _, item := range current.Apps {
			if string(item.App) == app {
				cp := item
				return &cp, nil
			}
		}
		return nil, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:providers-open-tools")
	app.WaitFor("id:provider-tools-drawer", time.Second)
	app.WaitFor("id:tool-card-codex", time.Second)

	// 默认模型下拉：切换只重写该条目，档位保持工具当前默认，然后单卡刷新。
	app.Press("id:tool-default-model-codex")
	app.Press("role:option Alpha · Model B")
	input := waitInput(t, applyInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderCodex })
	if input.ProviderID != "alpha" || !slicesEqual(input.ModelIDs, []string{"model-a", "model-b"}) || input.DefaultModelID != "model-b" ||
		input.DefaultReasoningLevel == nil || *input.DefaultReasoningLevel != domain.ReasoningLow || input.PreserveDefaultModel {
		t.Fatalf("default model input = %+v", input)
	}
	// 刷新返回更新后的默认模型 b；卡片刷新，不整页重读。
	if got := <-appStateCalls; got != "codex" {
		t.Fatalf("app refresh = %q", got)
	}
	// 触发刷新是在 apply 后；等待 UI 更新。
	app.WaitUntil(time.Second, func() bool {
		return app.Exists("id:tool-default-model-codex >> text:Alpha · Model B")
	})

	// 默认思考等级下拉：写进当前默认条目，保持 modelIds/defaultModelId，空值清 null。
	// 由于上一步刷新尚未落地到 state? refresh 返回的 current 已更新；卡片本地已显示 b。
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:tool-default-level-codex").Props.Disabled })
	app.Press("id:tool-default-level-codex")
	app.Press("role:option 高（high，写入 xhigh）")
	input = waitInput(t, applyInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderCodex })
	if input.ProviderID != "alpha" || !slicesEqual(input.ModelIDs, []string{"model-a", "model-b"}) || input.DefaultModelID != "model-b" ||
		input.DefaultReasoningLevel == nil || *input.DefaultReasoningLevel != domain.ReasoningHigh {
		t.Fatalf("default reasoning input = %+v", input)
	}
	<-appStateCalls

	// 无当前默认条目的工具：默认思考等级控件禁用。
	// 用 Pi 加一个有 provider 但无 defaultModelId 的条目，经 reloadApp 触发？这里直接换状态更简单：
	// 使用 drawerState 里 ZCode 无 supported levels 已验证不渲染；Pi 无条目 -> 无 current default。
	// 通过点击默认模型选择后再失败场景验证错误落点。
	mu.Lock()
	failApply = true
	mu.Unlock()
	app.Press("id:tool-default-model-codex")
	app.Press("role:option Alpha · Model A")
	app.WaitFor("id:provider-tool-default-error-codex", time.Second)
	if !app.Exists("id:provider-tool-default-error-codex >> text:默认设置写不进去") {
		t.Fatal("default save error must be rendered as a notification")
	}
	if app.Exists("id:tool-card-codex >> id:provider-tool-default-error-codex") {
		t.Fatal("default save error must not use a card error slot")
	}
	// 失败后旧卡片值仍在。
	app.Find("id:tool-default-model-codex >> text:Alpha · Model B")
	// 清空默认思考等级写 null。
	mu.Lock()
	failApply = false
	mu.Unlock()
	app.Press("id:tool-default-level-codex")
	app.Press("role:option 不设置（应用不改档位）")
	input = waitInput(t, applyInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderCodex })
	if input.DefaultReasoningLevel != nil {
		t.Fatalf("clear level input = %+v", input)
	}
	<-appStateCalls
	app.Press("id:tools-close")
	app.WaitForGone("id:provider-tools-drawer", time.Second)
}

// 工具默认模型下拉支持搜索过滤（Searchable）：输入关键字只保留匹配项，无匹配显示空态文案。
func TestPROV16ToolDefaultModelSelectSearchable(t *testing.T) {
	state := drawerState()
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:providers-open-tools")
	app.WaitFor("id:provider-tools-drawer", time.Second)
	app.WaitFor("id:tool-card-codex", time.Second)
	app.Press("id:tool-default-model-codex")
	app.WaitFor("label:搜索模型", time.Second)
	app.Type("label:搜索模型", "model b")
	app.WaitUntil(time.Second, func() bool {
		return app.Exists("role:option /Alpha · Model B/") && !app.Exists("role:option /Alpha · Model A/")
	})
	app.Clear("label:搜索模型")
	app.Type("label:搜索模型", "zzz")
	app.WaitUntil(time.Second, func() bool { return app.Exists("text:没有匹配的模型。") })
	if app.Exists("role:option /Alpha · Model B/") {
		t.Fatal("search query should hide non-matching default model options")
	}
	app.Key("Escape")
	app.Settle()
	app.Press("id:tools-close")
	app.WaitForGone("id:provider-tools-drawer", time.Second)
}

func TestPROV16ToolDefaultReasoningOptionsFollowDefaultModel(t *testing.T) {
	state := &domain.ProvidersState{
		ConfigPath: "providers.yaml",
		Providers: []domain.ProviderView{{
			ID: "alpha", Label: "Alpha", Protocol: domain.ProtocolOpenaiResponses,
			BaseURL: "https://alpha.test/v1", APIKey: new("sk-alpha"),
			Models: []domain.ProviderModelView{
				{ID: "model-a", Label: "Model A", Reasoning: new(true), ReasoningLevels: []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}},
				{ID: "model-b", Label: "Model B", Reasoning: new(true), ReasoningLevels: []domain.ReasoningLevel{domain.ReasoningMedium}},
			},
		}},
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiResponses}
				s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}
				s.DefaultReasoningLevel = levelPointer(domain.ReasoningLow)
				s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
					e.ModelIDs = []string{"model-a", "model-b"}
					e.DefaultModelID = new("model-a")
					e.ModelReasoningLevels = map[string]domain.ReasoningLevel{
						"model-a": domain.ReasoningHigh,
						"model-b": domain.ReasoningMedium,
					}
				})}
			}),
		},
	}
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:providers-open-tools")
	app.WaitFor("id:provider-tools-drawer", time.Second)
	app.WaitFor("id:tool-card-codex", time.Second)
	if !app.Exists("id:tool-entry-models-codex-reins-alpha >> text:model-a（高）、model-b（中）") {
		t.Fatal("工具配置模型列应显示每个模型的思考等级")
	}

	app.Press("id:tool-default-level-codex")
	if low := app.Find("role:option 低（low）"); low == nil || low.Props.Disabled {
		t.Fatalf("Model A 应支持 low：%+v", low)
	}
	if high := app.Find("role:option 高（high）"); high == nil || high.Props.Disabled {
		t.Fatalf("Model A 应支持 high：%+v", high)
	}
	if medium := app.Find("role:option 中（medium）"); medium == nil || !medium.Props.Disabled {
		t.Fatalf("Model A 不支持 medium，应禁用：%+v", medium)
	}
	if none := app.Find("role:option 不设置（应用不改档位）"); none == nil || none.Props.Disabled {
		t.Fatalf("不设置应始终可选：%+v", none)
	}
	app.Key("Escape")
}

func TestPROV16ToolDefaultReasoningKeepsUnsupportedCurrentOption(t *testing.T) {
	state := &domain.ProvidersState{
		ConfigPath: "providers.yaml",
		Providers: []domain.ProviderView{{
			ID: "alpha", Label: "Alpha", Protocol: domain.ProtocolOpenaiResponses,
			BaseURL: "https://alpha.test/v1", APIKey: new("sk-alpha"),
			Models: []domain.ProviderModelView{
				{ID: "model-a", Label: "Model A", Reasoning: new(true), ReasoningLevels: []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}},
			},
		}},
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiResponses}
				s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}
				s.DefaultReasoningLevel = levelPointer(domain.ReasoningOff)
				s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
					e.ModelIDs = []string{"model-a"}
					e.DefaultModelID = new("model-a")
				})}
			}),
		},
	}
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:providers-open-tools")
	app.WaitFor("id:provider-tools-drawer", time.Second)
	app.WaitFor("id:tool-card-codex", time.Second)
	if !app.Exists("id:tool-default-level-codex >> text:无（off）") {
		t.Fatal("超出工具支持集的当前档位应显示为下拉框当前值")
	}
	app.Press("id:tool-default-level-codex")
	if off := app.Find("role:option 无（off）"); off == nil || !off.Props.Disabled {
		t.Fatalf("超出支持集的当前档位选项应禁用：%+v", off)
	}
	app.Key("Escape")
}

func TestPROV16ToolDefaultReasoningWarningNotification(t *testing.T) {
	state := drawerState()
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	var mu sync.Mutex
	warnings := []string{"默认思考等级 xhigh 不在模型 model-a 的菜单内（可选：low、high、max），已降为 high。"}
	firstWarning := warnings[0]
	applied := make(chan domain.ApplyProviderInput, 4)
	api.applyFn = func(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error) {
		mu.Lock()
		ws := append([]string{}, warnings...)
		mu.Unlock()
		applied <- input
		return domain.ProviderMutationResult{Action: "apply", Detail: "已写入：…（1 条能力警告）", Warnings: ws}, nil
	}
	api.getAppStateFn = func(app, profile string) (*domain.ProviderAppState, error) {
		for i := range state.Apps {
			if string(state.Apps[i].App) == app {
				cp := state.Apps[i]
				return &cp, nil
			}
		}
		return nil, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:providers-open-tools")
	app.WaitFor("id:provider-tools-drawer", time.Second)
	app.WaitFor("id:tool-card-codex", time.Second)

	app.Press("id:tool-default-model-codex")
	app.Press("role:option Alpha · Model B")
	app.WaitFor("id:provider-tool-default-warnings-codex", time.Second)
	if !app.Exists("id:provider-tool-default-warnings-codex >> text:" + firstWarning) {
		t.Fatal("default warnings must be rendered as a notification")
	}
	if app.Exists("id:tool-card-codex >> id:provider-tool-default-warnings-codex") {
		t.Fatal("default warnings must not use a card warning slot")
	}
	<-applied

	// 下一条默认设置动作成功且无警告：旧警告按错误规则常驻，仍需手动关闭。
	mu.Lock()
	warnings = nil
	mu.Unlock()
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:tool-default-level-codex").Props.Disabled })
	app.Press("id:tool-default-level-codex")
	app.Press("role:option 不设置（应用不改档位）")
	<-applied
	if !app.Exists("id:provider-tool-default-warnings-codex") {
		t.Fatal("warning notification must stay until dismissed")
	}
	app.Press("id:provider-tool-default-warnings-codex-close")
	app.WaitForGone("id:provider-tool-default-warnings-codex", time.Second)
}

func TestPROV15ToolEntryActionsReapplyRemoveExternalAndFailureStays(t *testing.T) {
	state := drawerState()
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	api.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		return previewFor(input), nil
	}
	var mu sync.Mutex
	removeFail := true
	removeCalls := make(chan [2]string, 4)
	api.removeProviderFn = func(providerID, app, profile string) (domain.ProviderMutationResult, error) {
		removeCalls <- [2]string{providerID, app}
		mu.Lock()
		fail := removeFail
		mu.Unlock()
		if fail {
			return domain.ProviderMutationResult{}, errors.New("移除被拒")
		}
		return domain.ProviderMutationResult{Action: "remove", Detail: "已移除"}, nil
	}
	externalCalls := make(chan [2]string, 4)
	api.removeExternalFn = func(app, profile, entryKey string) (domain.ProviderMutationResult, error) {
		externalCalls <- [2]string{app, entryKey}
		return domain.ProviderMutationResult{Action: "remove_external", Detail: "已删除"}, nil
	}
	var refreshedApp *domain.ProviderAppState
	mu.Lock()
	updated := makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
		s.Additive = false
		s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"model-a", "model-b"}
			e.DefaultModelID = new("model-a")
			e.Protocol = protocolPointer(domain.ProtocolOpenaiResponses)
		})}
	})
	refreshedApp = &updated
	mu.Unlock()
	appStateCalls := make(chan string, 8)
	api.getAppStateFn = func(app, profile string) (*domain.ProviderAppState, error) {
		appStateCalls <- app
		mu.Lock()
		cp := *refreshedApp
		mu.Unlock()
		return &cp, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:providers-open-tools")
	app.WaitFor("id:provider-tools-drawer", time.Second)
	app.WaitFor("id:tool-card-codex", time.Second)

	// 重新应用：打开内嵌单工具应用弹窗，抽屉保留；关闭回抽屉。
	app.Press("id:tool-reapply-codex-reins-alpha")
	app.WaitFor("id:provider-apply-dialog", time.Second)
	app.Find("text:应用 Alpha 到 Codex")
	app.Find("id:provider-tools-drawer")
	app.Press("id:provider-apply-close")
	app.WaitForGone("id:provider-apply-dialog", time.Second)
	app.Find("id:provider-tools-drawer")

	// managed 移除：确认文案、失败留确认框、错误就地；成功后单卡刷新关闭。
	app.Press("id:tool-remove-codex-reins-alpha")
	app.WaitFor("id:provider-remove-dialog", time.Second)
	app.Find(`id:provider-remove-dialog >> text:"移除应用"`)
	if !app.Exists("id:provider-remove-dialog >> text:将从 Codex 的配置文件中移除 reins-alpha 相关条目（默认模型仍引用时随移除清空）。") {
		t.Fatal("managed remove description missing")
	}
	app.Press("id:dialog-confirm")
	if got := <-removeCalls; got != [2]string{"alpha", "codex"} {
		t.Fatalf("remove args = %v", got)
	}
	app.WaitFor("id:provider-remove-error", time.Second)
	if !app.Exists("id:provider-remove-error >> text:移除被拒") {
		t.Fatal("remove failure notification missing")
	}
	app.Find("id:provider-remove-dialog")
	app.Find("id:provider-tools-drawer")
	if app.Exists("id:provider-remove-dialog >> id:provider-remove-error") {
		t.Fatal("remove failure must not use a confirm-dialog error slot")
	}
	mu.Lock()
	removeFail = false
	mu.Unlock()
	app.Press("id:dialog-confirm")
	if got := <-removeCalls; got != [2]string{"alpha", "codex"} {
		t.Fatalf("remove args = %v", got)
	}
	app.WaitForGone("id:provider-remove-dialog", time.Second)
	if got := <-appStateCalls; got != "codex" {
		t.Fatalf("refresh app = %q", got)
	}
	app.Press("id:provider-remove-error-close")
	app.WaitForGone("id:provider-remove-error", time.Second)
	app.Find("id:provider-tools-drawer")
	callsBefore := api.Calls()
	// 不应触发整页重读（初始一次 GetProvidersState 已在窗口里）。
	if count := strings.Count(strings.Join(callsBefore, ","), "GetProvidersState"); count != 1 {
		t.Fatalf("whole page reloaded on single remove: %v", callsBefore)
	}

	// external 删除确认：标题/描述/调用 RemoveExternalEntry；Claude 无删除已验证。
	app.Press("id:tool-delete-opencode-ext-manual")
	app.WaitFor("id:provider-remove-dialog", time.Second)
	app.Find(`id:provider-remove-dialog >> text:"删除外部条目"`)
	if !app.Exists("id:provider-remove-dialog >> text:将从 OpenCode 的配置文件中直接删除外部条目「ext-manual」。这是工具配置中手工添加的内容，删除后无法从 Reins 恢复。") {
		t.Fatal("external delete description missing")
	}
	app.Press("id:dialog-confirm")
	if got := <-externalCalls; got != [2]string{"opencode", "ext-manual"} {
		t.Fatalf("external args = %v", got)
	}
	app.WaitForGone("id:provider-remove-dialog", time.Second)
	if got := <-appStateCalls; got != "opencode" {
		t.Fatalf("refresh app = %q", got)
	}
	app.Press("id:tools-close")
	app.WaitForGone("id:provider-tools-drawer", time.Second)
}

func TestPROV14FocusAppScrollsIntoView(t *testing.T) {
	state := drawerState()
	// 给 ZCode 一个该提供商的条目，使卡片出现已应用 chip，并让卡片列表超过一屏。
	for i := range state.Apps {
		if state.Apps[i].App == agents.ProviderZcode {
			state.Apps[i].Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
				e.ModelIDs = []string{"model-a"}
				e.DefaultModelID = new("model-a")
			})}
		}
		if state.Apps[i].App == agents.ProviderGrokbuild {
			state.Apps[i].Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied)}
		}
	}
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-applied-chip-alpha-zcode")
	app.WaitFor("id:provider-tools-drawer", time.Second)
	app.WaitFor("id:tool-card-zcode", time.Second)
	app.WaitUntil(time.Second, func() bool { return app.Find("id:tools-scroll").Offset.Y > 0 })
	app.Press("id:tools-close")
	app.WaitForGone("id:provider-tools-drawer", time.Second)
}

func TestPROV14ToolbarScrollsWithContent(t *testing.T) {
	state := drawerState()
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:providers-open-tools")
	app.WaitFor("id:provider-tools-drawer", time.Second)
	app.WaitFor("id:tools-toolbar", time.Second)
	if sticky := app.Find("id:tools-scroll").Sticky; len(sticky) > 0 {
		t.Fatalf("tools toolbar must not be sticky: %+v", sticky)
	}
	before := app.Find("id:tools-toolbar").WindowFrame().Origin.Y
	app.Scroll("id:tools-scroll", 10000)
	app.WaitUntil(time.Second, func() bool { return app.Find("id:tools-scroll").Offset.Y > 0 })
	after := app.Find("id:tools-toolbar").WindowFrame().Origin.Y
	if after >= before {
		t.Fatalf("toolbar must move up with scrolled content: before=%.1f after=%.1f offset=%.1f", before, after, app.Find("id:tools-scroll").Offset.Y)
	}
}

func TestPROV05ModelRowToggleKeyboard(t *testing.T) {
	provider := makeProvider(func(p *domain.ProviderView) {
		p.Models = []domain.ProviderModelView{{ID: "model-a", Label: "Model A"}}
	})
	state := &domain.ProvidersState{ConfigPath: "providers.yaml", Providers: []domain.ProviderView{provider}, Apps: []domain.ProviderAppState{}}
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-openrouter", time.Second)
	app.Press("id:provider-edit-openrouter")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	toggle := app.Find("role:button model-a")
	app.Focus("id:" + toggle.Props.TestID)
	app.Key("Return")
	app.WaitFor("label:模型 ID", time.Second)
	if !toggle.Props.Expanded {
		_ = toggle
	}
	app.Key("Space")
	app.WaitForGone("label:模型 ID", time.Second)
}
