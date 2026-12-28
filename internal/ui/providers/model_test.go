package providers

import (
	"reflect"
	"slices"
	"testing"

	"reins/internal/agents"
	domain "reins/internal/providers"
)

func boolPointer(v bool) *bool    { return &v }
func int64Pointer(v int64) *int64 { return &v }
func stringPointer(v string) *string {
	return &v
}

func levelPointer(v domain.ReasoningLevel) *domain.ReasoningLevel { return &v }

func appState(mut ...func(*domain.ProviderAppState)) domain.ProviderAppState {
	s := domain.ProviderAppState{
		App:                agents.ProviderCodex,
		SupportedProtocols: []domain.ProviderProtocol{domain.ProtocolOpenaiResponses},
		SupportedReasoningLevels: []domain.ReasoningLevel{
			domain.ReasoningMinimal, domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh,
		},
		Entries: []domain.ProviderAppEntry{},
	}
	for _, fn := range mut {
		fn(&s)
	}
	return s
}

func testProvider(mut ...func(*domain.ProviderView)) domain.ProviderView {
	p := domain.ProviderView{
		ID: "openrouter", Label: "OpenRouter", Protocol: domain.ProtocolOpenaiResponses,
		BaseURL: "https://openrouter.test/v1", APIKey: stringPointer("sk-test-secret"), Models: []domain.ProviderModelView{},
	}
	for _, fn := range mut {
		fn(&p)
	}
	return p
}

func testModel(id string, mut ...func(*domain.ProviderModelView)) domain.ProviderModelView {
	m := domain.ProviderModelView{ID: id, Label: id}
	for _, fn := range mut {
		fn(&m)
	}
	return m
}

func testEntry(providerID string, mut ...func(*domain.ProviderAppEntry)) domain.ProviderAppEntry {
	e := domain.ProviderAppEntry{
		Key: "reins-" + providerID, Status: domain.EntryStatusApplied, ProviderID: stringPointer(providerID),
		ModelIDs: []string{}, Notes: []string{},
	}
	for _, fn := range mut {
		fn(&e)
	}
	return e
}

func stateOf(apps []domain.ProviderAppState, providers []domain.ProviderView) domain.ProvidersState {
	return domain.ProvidersState{ConfigPath: "providers.yaml", Providers: providers, Apps: apps}
}

func TestProtocolCompatible(t *testing.T) {
	app := appState(func(s *domain.ProviderAppState) {
		s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiChatCompletions}
	})
	if protocolCompatible(app, testProvider()) {
		t.Fatal("expected incompatible protocol")
	}
	if !protocolCompatible(appState(), testProvider()) {
		t.Fatal("expected compatible protocol")
	}
}

func TestReasoningLevelOptions(t *testing.T) {
	got := reasoningLevelOptions(appState(), nil)
	want := []domain.ReasoningLevel{domain.ReasoningMinimal, domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}
	if !slices.Equal(got, want) {
		t.Fatalf("unconstrained = %v, want %v", got, want)
	}
	got = reasoningLevelOptions(appState(), []domain.ReasoningLevel{domain.ReasoningOff, domain.ReasoningLow, domain.ReasoningXhigh, domain.ReasoningHigh})
	if !slices.Equal(got, []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}) {
		t.Fatalf("intersection = %v", got)
	}
	got = reasoningLevelOptions(appState(), []domain.ReasoningLevel{domain.ReasoningMax})
	if len(got) != 0 {
		t.Fatalf("no intersection = %v", got)
	}
	// 空数组不是 nil：按已声明的空集合求交集，不回退全集。
	got = reasoningLevelOptions(appState(), []domain.ReasoningLevel{})
	if len(got) != 0 {
		t.Fatalf("empty slice should narrow to nothing, got %v", got)
	}
}

func TestReasoningEffortWriteAndMapping(t *testing.T) {
	app := appState(func(s *domain.ProviderAppState) {
		s.ReasoningLevelWrites = []domain.ReasoningEffortWrite{
			{Level: domain.ReasoningLow, Writes: "low"},
			{Level: domain.ReasoningMax, Writes: "xhigh"},
			{Level: domain.ReasoningOff, Writes: "none"},
		}
	})
	if got := reasoningEffortWrite(app, domain.ReasoningMax); got != "xhigh" {
		t.Fatalf("max write = %q", got)
	}
	if got := reasoningEffortWrite(app, domain.ReasoningLow); got != "low" {
		t.Fatalf("low write = %q", got)
	}
	if got := reasoningEffortWrite(appState(), domain.ReasoningHigh); got != "high" {
		t.Fatalf("fallback write = %q", got)
	}
	text := reasoningEffortMappingText(app)
	if text == nil || *text != "max→xhigh、off→none" {
		t.Fatalf("mapping text = %v", text)
	}
	same := appState(func(s *domain.ProviderAppState) {
		s.ReasoningLevelWrites = []domain.ReasoningEffortWrite{{Level: domain.ReasoningLow, Writes: "low"}}
	})
	if got := reasoningEffortMappingText(same); got != nil {
		t.Fatalf("all same should be nil, got %q", *got)
	}
}

func TestUnwrittenModelFieldsText(t *testing.T) {
	app := appState(func(s *domain.ProviderAppState) {
		s.App = agents.ProviderGrokbuild
		s.UnwrittenModelFields = []string{"最大输出", "图像输入"}
	})
	text := unwrittenModelFieldsText(app)
	if text == nil || !containsSubstring(*text, "Grok Build") || !containsSubstring(*text, "最大输出、图像输入") {
		t.Fatalf("unwritten text = %v", text)
	}
	if got := unwrittenModelFieldsText(appState(func(s *domain.ProviderAppState) { s.App = agents.ProviderPi })); got != nil {
		t.Fatalf("expected nil, got %q", *got)
	}
}

func containsSubstring(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && stringsContains(s, sub))
}

func stringsContains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestApplyBlockers(t *testing.T) {
	app := appState(func(s *domain.ProviderAppState) {
		s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolAnthropicMessages}
	})
	blockers := applyBlockers(app, testProvider(func(p *domain.ProviderView) { p.APIKey = nil }), nil)
	if len(blockers) != 3 {
		t.Fatalf("blockers = %v", blockers)
	}
	if !containsSubstring(blockers[0], "不支持协议") || !containsSubstring(blockers[1], "API Key") || !containsSubstring(blockers[2], "至少选择一个模型") {
		t.Fatalf("blocker order = %v", blockers)
	}
	if got := applyBlockers(appState(), testProvider(), []string{"model-a"}); len(got) != 0 {
		t.Fatalf("expected no blockers, got %v", got)
	}
}

func TestTriStateCapabilityValues(t *testing.T) {
	cases := []struct {
		in   *bool
		str  string
		back *bool
	}{
		{nil, "", nil},
		{boolPointer(true), "true", boolPointer(true)},
		{boolPointer(false), "false", boolPointer(false)},
	}
	for _, tc := range cases {
		if got := triStateValue(tc.in); got != tc.str {
			t.Fatalf("triStateValue(%v) = %q, want %q", tc.in, got, tc.str)
		}
		back := triStateFromValue(tc.str)
		if !reflect.DeepEqual(back, tc.back) {
			t.Fatalf("triStateFromValue(%q) = %v, want %v", tc.str, back, tc.back)
		}
	}
	labels := make([]string, 0, len(triStateOptions))
	for _, option := range triStateOptions {
		labels = append(labels, option.Label)
	}
	if !slices.Equal(labels, []string{"未设置", "支持", "不支持"}) {
		t.Fatalf("option order = %v", labels)
	}
}

func TestNormalizeProviderIdInput(t *testing.T) {
	cases := map[string]string{
		"GLM_OAI":        "glm-oai",
		" DeepSeek OAI ": "deepseekoai",
		"glm-oai-2":      "glm-oai-2",
		"ReIns_Bad!@#":   "reins-bad",
	}
	for in, want := range cases {
		if got := normalizeProviderIdInput(in); got != want {
			t.Fatalf("normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEntriesForProviderAndAppliedApps(t *testing.T) {
	app := appState(func(s *domain.ProviderAppState) {
		s.Entries = []domain.ProviderAppEntry{
			testEntry("openrouter"),
			{Key: "someone-else", Status: domain.EntryStatusExternal, ModelIDs: []string{}, Notes: []string{}},
		}
	})
	if got := entriesForProvider(app, "openrouter"); len(got) != 1 {
		t.Fatalf("entries = %v", got)
	}
	if got := entriesForProvider(app, "other"); len(got) != 0 {
		t.Fatalf("other entries = %v", got)
	}
	state := stateOf([]domain.ProviderAppState{
		appState(func(s *domain.ProviderAppState) {
			s.App = agents.ProviderCodex
			s.Entries = []domain.ProviderAppEntry{testEntry("openrouter")}
		}),
		appState(func(s *domain.ProviderAppState) {
			s.App = agents.ProviderClaude
			s.Entries = []domain.ProviderAppEntry{testEntry("other")}
		}),
		appState(func(s *domain.ProviderAppState) {
			s.App = agents.ProviderOpencode
			s.Entries = []domain.ProviderAppEntry{{Key: "external", Status: domain.EntryStatusExternal, ModelIDs: []string{}, Notes: []string{}}}
		}),
		appState(func(s *domain.ProviderAppState) { s.App = agents.ProviderPi }),
	}, []domain.ProviderView{testProvider()})
	if got := providerAppliedApps(state, "openrouter"); !slices.Equal(got, []domain.ProviderApp{agents.ProviderCodex}) {
		t.Fatalf("applied apps = %v", got)
	}
	if got := providerAppliedApps(stateOf([]domain.ProviderAppState{appState()}, []domain.ProviderView{testProvider()}), "openrouter"); len(got) != 0 {
		t.Fatalf("not applied = %v", got)
	}
}

func TestProviderApplyTargets(t *testing.T) {
	target := testProvider(func(p *domain.ProviderView) {
		p.Models = []domain.ProviderModelView{testModel("model-a", func(m *domain.ProviderModelView) { m.Label = "Model A" })}
	})
	state := stateOf([]domain.ProviderAppState{
		appState(func(s *domain.ProviderAppState) {
			s.App = agents.ProviderCodex
			s.Entries = []domain.ProviderAppEntry{testEntry("openrouter")}
		}),
		appState(func(s *domain.ProviderAppState) {
			s.App = agents.ProviderOpencode
			s.Entries = []domain.ProviderAppEntry{testEntry("openrouter", func(e *domain.ProviderAppEntry) { e.Status = domain.EntryStatusDrifted })}
		}),
		appState(func(s *domain.ProviderAppState) { s.App = agents.ProviderPi }),
	}, []domain.ProviderView{target})
	got := providerApplyTargets(state, target)
	statuses := []providerApplyTargetStatus{got[0].Status, got[1].Status, got[2].Status}
	if !slices.Equal(statuses, []providerApplyTargetStatus{targetStatusApplied, targetStatusDrifted, targetStatusNone}) {
		t.Fatalf("statuses = %v", statuses)
	}

	blocked := testProvider(func(p *domain.ProviderView) {
		p.APIKey = stringPointer("")
		p.Protocol = domain.ProtocolAnthropicMessages
		p.Models = nil
	})
	other := testProvider(func(p *domain.ProviderView) { p.ID = "other"; p.Label = "Other" })
	state = stateOf([]domain.ProviderAppState{
		appState(func(s *domain.ProviderAppState) {
			s.App = agents.ProviderCodex
			s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiResponses}
			s.Entries = []domain.ProviderAppEntry{testEntry("other")}
		}),
		appState(func(s *domain.ProviderAppState) {
			s.App = agents.ProviderClaude
			s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolAnthropicMessages}
			s.Entries = []domain.ProviderAppEntry{testEntry("other")}
		}),
	}, []domain.ProviderView{blocked, other})
	rows := providerApplyTargets(state, blocked)
	if len(rows) != 1 || rows[0].AppState.App != agents.ProviderClaude {
		t.Fatalf("协议不兼容工具应被过滤，只保留 Claude：%+v", rows)
	}
	joined := ""
	for _, b := range rows[0].Blockers {
		joined += b
	}
	if containsSubstring(joined, "不支持协议") || !containsSubstring(joined, "API Key") || !containsSubstring(joined, "还没有模型") {
		t.Fatalf("blockers = %v", rows[0].Blockers)
	}
	if !slices.Equal(rows[0].ReplacedProviderLabels, []string{"Other"}) {
		t.Fatalf("replaced = %v", rows[0].ReplacedProviderLabels)
	}

	additive := testProvider(func(p *domain.ProviderView) {
		p.Models = []domain.ProviderModelView{testModel("model-a", func(m *domain.ProviderModelView) { m.Label = "Model A" })}
	})
	state = stateOf([]domain.ProviderAppState{
		appState(func(s *domain.ProviderAppState) {
			s.App = agents.ProviderOpencode
			s.Additive = true
			s.Entries = []domain.ProviderAppEntry{testEntry("other")}
		}),
	}, []domain.ProviderView{additive, other})
	if got := providerApplyTargets(state, additive)[0].ReplacedProviderLabels; len(got) != 0 {
		t.Fatalf("additive replaced = %v", got)
	}
}

func TestReapplyProvider(t *testing.T) {
	providers := []domain.ProviderView{testProvider(func(p *domain.ProviderView) { p.ID = "glm" })}
	for _, status := range []domain.ProviderAppEntryStatus{domain.EntryStatusApplied, domain.EntryStatusDrifted} {
		entry := testEntry("glm", func(e *domain.ProviderAppEntry) { e.Status = status })
		if got := reapplyProvider(entry, providers); got == nil || got.ID != "glm" {
			t.Fatalf("reapply %s = %v", status, got)
		}
	}
	external := domain.ProviderAppEntry{Key: "ext", Status: domain.EntryStatusExternal, ModelIDs: []string{}, Notes: []string{}}
	if got := reapplyProvider(external, providers); got != nil {
		t.Fatalf("external = %v", got)
	}
	deleted := testEntry("gone", func(e *domain.ProviderAppEntry) { e.Status = domain.EntryStatusDrifted })
	if got := reapplyProvider(deleted, providers); got != nil {
		t.Fatalf("deleted = %v", got)
	}
}

func TestInitialApplySelection(t *testing.T) {
	catalog := testProvider(func(p *domain.ProviderView) {
		p.Models = []domain.ProviderModelView{testModel("model-a", func(m *domain.ProviderModelView) { m.Label = "Model A" }), testModel("model-b", func(m *domain.ProviderModelView) { m.Label = "Model B" }), testModel("model-c", func(m *domain.ProviderModelView) { m.Label = "Model C" })}
	})
	appliedEntry := func(modelIDs []string, defaultModelID *string) domain.ProviderAppEntry {
		return testEntry("openrouter", func(e *domain.ProviderAppEntry) {
			e.ModelIDs = modelIDs
			e.DefaultModelID = defaultModelID
		})
	}

	appStateValue := appState(func(s *domain.ProviderAppState) {
		s.Entries = []domain.ProviderAppEntry{appliedEntry([]string{"model-b", "model-a"}, stringPointer("model-b"))}
	})
	got := initialApplySelection(&appStateValue, catalog)
	if !slices.Equal(got.ModelIDs, []string{"model-b", "model-a"}) || got.DefaultModelID != "model-b" || got.DefaultReasoningLevel != nil {
		t.Fatalf("reuse applied = %+v", got)
	}

	app := appState(func(s *domain.ProviderAppState) {
		s.Entries = []domain.ProviderAppEntry{appliedEntry([]string{"model-a", "removed"}, stringPointer("removed"))}
	})
	got = initialApplySelection(&app, catalog)
	if !slices.Equal(got.ModelIDs, []string{"model-a"}) || got.DefaultModelID != "model-a" || got.DefaultReasoningLevel != nil {
		t.Fatalf("drop removed = %+v", got)
	}

	app = appState(func(s *domain.ProviderAppState) { s.DefaultReasoningLevel = levelPointer(domain.ReasoningHigh) })
	if got := initialApplySelection(&app, catalog); got.DefaultReasoningLevel == nil || *got.DefaultReasoningLevel != domain.ReasoningHigh {
		t.Fatalf("current level = %+v", got)
	}
	app = appState(func(s *domain.ProviderAppState) { s.DefaultReasoningLevel = levelPointer(domain.ReasoningMax) })
	if got := initialApplySelection(&app, catalog); got.DefaultReasoningLevel != nil {
		t.Fatalf("unsupported level = %v", *got.DefaultReasoningLevel)
	}

	empty := appState()
	got = initialApplySelection(&empty, catalog)
	if !slices.Equal(got.ModelIDs, []string{"model-a", "model-b", "model-c"}) || got.DefaultModelID != "model-a" || got.DefaultReasoningLevel != nil {
		t.Fatalf("whole catalog = %+v", got)
	}
	got = initialApplySelection(nil, catalog)
	if !slices.Equal(got.ModelIDs, []string{"model-a", "model-b", "model-c"}) || got.DefaultModelID != "model-a" || got.DefaultReasoningLevel != nil {
		t.Fatalf("nil app state = %+v", got)
	}
}

func TestReasoningLevelChoices(t *testing.T) {
	models := testProvider(func(p *domain.ProviderView) {
		p.Models = []domain.ProviderModelView{
			testModel("model-a", func(m *domain.ProviderModelView) {
				m.Label = "Model A"
				m.ReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}
			}),
			testModel("model-b", func(m *domain.ProviderModelView) {
				m.Label = "Model B"
				m.ReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningMedium}
			}),
		}
	})
	if got := reasoningLevelChoices(appState(), models, []string{"model-a", "model-b"}, nil); !slices.Equal(got, []domain.ReasoningLevel{domain.ReasoningLow}) {
		t.Fatalf("intersection = %v", got)
	}
	if got := reasoningLevelChoices(appState(), models, []string{"model-a"}, levelPointer(domain.ReasoningHigh)); !slices.Equal(got, []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}) {
		t.Fatalf("keep high = %v", got)
	}
	if got := reasoningLevelChoices(appState(), models, []string{"model-a"}, levelPointer(domain.ReasoningMedium)); !slices.Equal(got, []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh, domain.ReasoningMedium}) {
		t.Fatalf("append current = %v", got)
	}
	if got := reasoningLevelChoices(appState(), models, nil, nil); len(got) != 0 {
		t.Fatalf("no models = %v", got)
	}
	additive := appState(func(s *domain.ProviderAppState) {
		s.Additive = true
		s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh, domain.ReasoningMax}
	})
	if got := reasoningLevelChoices(additive, models, []string{"model-a", "model-b"}, nil); !slices.Equal(got, []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh, domain.ReasoningMax}) {
		t.Fatalf("additive = %v", got)
	}
	if got := reasoningLevelChoices(additive, models, []string{"model-a"}, levelPointer(domain.ReasoningMax)); !slices.Equal(got, []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh, domain.ReasoningMax}) {
		t.Fatalf("additive current = %v", got)
	}
}

func TestToolLevelOptions(t *testing.T) {
	additive := appState(func(s *domain.ProviderAppState) {
		s.Additive = true
		s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}
		s.ReasoningLevelWrites = []domain.ReasoningEffortWrite{{Level: domain.ReasoningHigh, Writes: "xhigh"}}
	})
	want := []levelOption{
		{Value: "", Label: "不设置（应用不改档位）"},
		{Value: "low", Label: "低（low）"},
		{Value: "high", Label: "高（high，写入 xhigh）"},
	}
	if got := toolLevelOptions(additive, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("options = %+v, want %+v", got, want)
	}
	noLevels := appState(func(s *domain.ProviderAppState) {
		s.Additive = true
		s.SupportedReasoningLevels = []domain.ReasoningLevel{}
	})
	want = []levelOption{{Value: "", Label: "不设置（应用不改档位）"}}
	if got := toolLevelOptions(noLevels, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("empty options = %+v", got)
	}

	provider := testProvider(func(p *domain.ProviderView) {
		p.Models = []domain.ProviderModelView{
			testModel("model-a", func(m *domain.ProviderModelView) {
				m.ReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}
			}),
			testModel("model-b", func(m *domain.ProviderModelView) {
				m.Reasoning = boolPointer(false)
			}),
		}
	})
	withDefault := appState(func(s *domain.ProviderAppState) {
		s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}
		s.Entries = []domain.ProviderAppEntry{testEntry("openrouter", func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"model-a"}
			e.DefaultModelID = stringPointer("model-a")
		})}
	})
	want = []levelOption{
		{Value: "", Label: "不设置（应用不改档位）"},
		{Value: "low", Label: "低（low）"},
		{Value: "medium", Label: "中（medium）", Disabled: true},
		{Value: "high", Label: "高（high）"},
	}
	if got := toolLevelOptions(withDefault, []domain.ProviderView{provider}); !reflect.DeepEqual(got, want) {
		t.Fatalf("model-matched options = %+v, want %+v", got, want)
	}

	nonReasoning := appState(func(s *domain.ProviderAppState) {
		s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}
		s.Entries = []domain.ProviderAppEntry{testEntry("openrouter", func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"model-b"}
			e.DefaultModelID = stringPointer("model-b")
		})}
	})
	want = []levelOption{
		{Value: "", Label: "不设置（应用不改档位）"},
		{Value: "low", Label: "低（low）", Disabled: true},
		{Value: "high", Label: "高（high）", Disabled: true},
	}
	if got := toolLevelOptions(nonReasoning, []domain.ProviderView{provider}); !reflect.DeepEqual(got, want) {
		t.Fatalf("non-reasoning options = %+v, want %+v", got, want)
	}

	unsupportedCurrent := appState(func(s *domain.ProviderAppState) {
		s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}
		s.DefaultReasoningLevel = levelPointer(domain.ReasoningOff)
	})
	want = []levelOption{
		{Value: "", Label: "不设置（应用不改档位）"},
		{Value: "low", Label: "低（low）"},
		{Value: "high", Label: "高（high）"},
		{Value: "off", Label: "无（off）", Disabled: true},
	}
	if got := toolLevelOptions(unsupportedCurrent, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("unsupported current options = %+v, want %+v", got, want)
	}
}

func TestHasModelId(t *testing.T) {
	if !hasModelId([]string{"glm-4.5", "deepseek-chat"}, " glm-4.5 ") {
		t.Fatal("trimmed match expected")
	}
	if hasModelId([]string{"glm-4.5"}, "glm-4.6") {
		t.Fatal("unexpected match")
	}
	if hasModelId([]string{"glm-4.5"}, "GLM-4.5") {
		t.Fatal("must stay case sensitive")
	}
}

func TestMergeFetchedModels(t *testing.T) {
	existing := []ProviderModelForm{func() ProviderModelForm {
		row := emptyModelForm("glm-4.5")
		row.ID = "glm-4.5"
		row.Label = "GLM 4.5"
		return row
	}()}
	added, skipped := mergeFetchedModels(existing, []domain.FetchedModel{
		{ID: "glm-4.5", Name: stringPointer("GLM 4.5")},
		{ID: "glm-4.6", Name: stringPointer("GLM 4.6")},
	})
	if len(skipped) != 1 || skipped[0].ID != "glm-4.5" {
		t.Fatalf("skipped = %+v", skipped)
	}
	if len(added) != 1 || added[0].ID != "glm-4.6" || added[0].Label != "GLM 4.6" {
		t.Fatalf("added = %+v", added)
	}

	added, _ = mergeFetchedModels(nil, []domain.FetchedModel{{ID: "glm-4.6"}})
	if len(added) != 1 || added[0].Label != "glm-4.6" {
		t.Fatalf("fallback label = %+v", added)
	}

	added, skipped = mergeFetchedModels(nil, []domain.FetchedModel{{ID: "glm-4.6"}, {ID: "glm-4.6"}})
	if len(added) != 1 || len(skipped) != 1 || skipped[0].ID != "glm-4.6" {
		t.Fatalf("batch duplicates added=%+v skipped=%+v", added, skipped)
	}

	existing = []ProviderModelForm{func() ProviderModelForm {
		row := emptyModelForm("glm-4.5 ")
		row.ID = "glm-4.5 "
		return row
	}()}
	added, skipped = mergeFetchedModels(existing, []domain.FetchedModel{{ID: "glm-4.5"}})
	if len(added) != 0 || len(skipped) != 1 {
		t.Fatalf("trim comparison added=%+v skipped=%+v", added, skipped)
	}
}

func TestProviderApplyInput(t *testing.T) {
	baseAppState := appState()
	input := providerApplyInput(&baseAppState, testProvider(), agents.ProviderCodex, applySelection{
		ModelIDs: []string{"glm-4.5", "glm-4.6"}, DefaultModelID: "glm-4.6", DefaultReasoningLevel: levelPointer(domain.ReasoningHigh),
	})
	if input.ProviderID != "openrouter" || input.App != agents.ProviderCodex || !slices.Equal(input.ModelIDs, []string{"glm-4.5", "glm-4.6"}) ||
		input.DefaultModelID != "glm-4.6" || input.DefaultReasoningLevel == nil || *input.DefaultReasoningLevel != domain.ReasoningHigh ||
		!input.PreserveDefaultModel || input.ModelReasoningLevels != nil {
		t.Fatalf("input = %+v", input)
	}
	input = providerApplyInput(&baseAppState, testProvider(), agents.ProviderCodex, applySelection{
		ModelIDs:       []string{"glm-4.5", "glm-4.6"},
		DefaultModelID: "glm-4.6",
		ModelReasoningLevels: map[string]domain.ReasoningLevel{
			"glm-4.5": domain.ReasoningHigh,
			"glm-4.6": domain.ReasoningLow,
			"other":   domain.ReasoningMax,
		},
	})
	if len(input.ModelReasoningLevels) != 2 || input.ModelReasoningLevels["glm-4.5"] != domain.ReasoningHigh ||
		input.ModelReasoningLevels["glm-4.6"] != domain.ReasoningLow {
		t.Fatalf("apply model reasoning levels = %v", input.ModelReasoningLevels)
	}
	additive := appState(func(s *domain.ProviderAppState) {
		s.Additive = true
		s.DefaultReasoningLevel = levelPointer(domain.ReasoningLow)
	})
	input = providerApplyInput(&additive, testProvider(), agents.ProviderCodex, applySelection{
		ModelIDs: []string{"glm-4.5"}, DefaultModelID: "glm-4.5", DefaultReasoningLevel: levelPointer(domain.ReasoningHigh),
	})
	if input.DefaultReasoningLevel == nil || *input.DefaultReasoningLevel != domain.ReasoningLow {
		t.Fatalf("additive level = %v", input.DefaultReasoningLevel)
	}
	additive = appState(func(s *domain.ProviderAppState) { s.Additive = true })
	input = providerApplyInput(&additive, testProvider(), agents.ProviderCodex, applySelection{
		ModelIDs: []string{"glm-4.5"}, DefaultModelID: "glm-4.5", DefaultReasoningLevel: levelPointer(domain.ReasoningHigh),
	})
	if input.DefaultReasoningLevel != nil {
		t.Fatalf("additive no default = %v", *input.DefaultReasoningLevel)
	}
	app := appState()
	input = providerApplyInput(&app, testProvider(), agents.ProviderCodex, applySelection{
		ModelIDs: []string{"glm-4.5"}, DefaultModelID: "glm-4.5", DefaultReasoningLevel: levelPointer(domain.ReasoningMedium),
	})
	if input.DefaultReasoningLevel == nil || *input.DefaultReasoningLevel != domain.ReasoningMedium {
		t.Fatalf("medium should stay in intersection candidates: %v", input.DefaultReasoningLevel)
	}
	input = providerApplyInput(&app, testProvider(func(p *domain.ProviderView) {
		p.Models = []domain.ProviderModelView{testModel("glm-4.5", func(m *domain.ProviderModelView) {
			m.ReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow}
		})}
	}), agents.ProviderCodex, applySelection{
		ModelIDs: []string{"glm-4.5"}, DefaultModelID: "glm-4.5", DefaultReasoningLevel: levelPointer(domain.ReasoningHigh),
	})
	if input.DefaultReasoningLevel == nil || *input.DefaultReasoningLevel != domain.ReasoningHigh {
		t.Fatalf("narrowed catalog should keep current = %v", input.DefaultReasoningLevel)
	}
	input = providerApplyInput(&app, testProvider(), agents.ProviderCodex, applySelection{
		ModelIDs: []string{"glm-4.5"}, DefaultModelID: "glm-4.5",
	})
	if input.DefaultReasoningLevel != nil {
		t.Fatal("nil chosen level expected")
	}
	input = providerApplyInput(nil, testProvider(), agents.ProviderCodex, applySelection{
		ModelIDs: []string{"glm-4.5"}, DefaultModelID: "glm-4.5", DefaultReasoningLevel: levelPointer(domain.ReasoningHigh),
	})
	if input.DefaultReasoningLevel != nil || !slices.Equal(input.ModelIDs, []string{"glm-4.5"}) {
		t.Fatalf("nil app state = %+v", input)
	}
}

func TestPerModelReasoningOptionsAndDefaults(t *testing.T) {
	provider := testProvider(func(p *domain.ProviderView) {
		p.Models = []domain.ProviderModelView{
			testModel("model-a", func(m *domain.ProviderModelView) {
				m.ReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}
			}),
			testModel("model-b", func(m *domain.ProviderModelView) {
				m.ReasoningLevels = nil
			}),
			testModel("model-c", func(m *domain.ProviderModelView) {
				m.Reasoning = boolPointer(false)
				m.ReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}
			}),
			testModel("model-d", func(m *domain.ProviderModelView) {
				m.ReasoningLevels = []domain.ReasoningLevel{}
			}),
			testModel("model-e", func(m *domain.ProviderModelView) {
				m.ReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningMax}
			}),
		}
	})
	codex := appState(func(s *domain.ProviderAppState) {
		s.App = agents.ProviderCodex
		s.PerModelReasoning = true
		s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningMinimal, domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}
	})
	dsh := appState(func(s *domain.ProviderAppState) {
		s.App = agents.ProviderDsh
		s.PerModelReasoning = false
		s.SupportedReasoningLevels = domain.AllReasoningLevels()
	})
	if got := modelReasoningOptionsForTargets(provider.Models[0], []domain.ProviderAppState{codex}); !slices.Equal(got, []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}) {
		t.Fatalf("model-a options = %v", got)
	}
	if got := modelReasoningOptionsForTargets(provider.Models[1], []domain.ProviderAppState{codex}); !slices.Equal(got, []domain.ReasoningLevel{domain.ReasoningMinimal, domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}) {
		t.Fatalf("model-b 未声明等级应取工具 supported：%v", got)
	}
	if got := modelReasoningOptionsForTargets(provider.Models[2], []domain.ProviderAppState{codex}); len(got) != 0 {
		t.Fatalf("显式非推理不应有选项：%v", got)
	}
	if got := modelReasoningOptionsForTargets(provider.Models[3], []domain.ProviderAppState{codex}); len(got) != 0 {
		t.Fatalf("显式空等级不应有选项：%v", got)
	}
	if got := modelReasoningOptionsForTargets(provider.Models[4], []domain.ProviderAppState{codex}); !slices.Equal(got, []domain.ReasoningLevel{domain.ReasoningLow}) {
		t.Fatalf("模型等级应受工具支持集过滤：%v", got)
	}
	if got := modelReasoningOptionsForTargets(provider.Models[0], []domain.ProviderAppState{dsh}); len(got) != 0 {
		t.Fatalf("不支持逐模型设置的工具不应有选项：%v", got)
	}
	claude := appState(func(s *domain.ProviderAppState) {
		s.App = agents.ProviderClaude
		s.PerModelReasoning = true
		s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}
	})
	if got := modelReasoningOptionsForTargets(provider.Models[1], []domain.ProviderAppState{codex, claude}); !slices.Equal(got, []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}) {
		t.Fatalf("多目标应按所有支持工具的档位交集过滤：%v", got)
	}
	if got := initialModelReasoningLevels(provider, []domain.ProviderAppState{dsh}); got != nil {
		t.Fatalf("无支持工具不应生成默认映射：%v", got)
	}
	defaults := initialModelReasoningLevels(provider, []domain.ProviderAppState{codex})
	if defaults["model-a"] != domain.ReasoningHigh || defaults["model-b"] != domain.ReasoningHigh ||
		defaults["model-c"] != "" || defaults["model-d"] != "" || defaults["model-e"] != domain.ReasoningLow {
		t.Fatalf("默认映射应取各模型支持的最高档：%v", defaults)
	}
	selected := modelReasoningLevelsForIDs(defaults, []string{"model-a"})
	if len(selected) != 1 || selected["model-a"] != domain.ReasoningHigh {
		t.Fatalf("按已选模型过滤映射：%v", selected)
	}
}

func TestToolEntryModelsText(t *testing.T) {
	entry := domain.ProviderAppEntry{
		ModelIDs: []string{"model-a", "model-b", "model-c"},
		ModelReasoningLevels: map[string]domain.ReasoningLevel{
			"model-a":     domain.ReasoningHigh,
			"model-b":     domain.ReasoningLow,
			"model-extra": domain.ReasoningMedium,
		},
	}
	if got := toolEntryModelsText(entry); got != "model-a（高）、model-b（低）、model-c、model-extra（中）" {
		t.Fatalf("models text = %q", got)
	}
	if got := toolEntryModelsText(domain.ProviderAppEntry{}); got != "—" {
		t.Fatalf("empty models text = %q", got)
	}
}

func TestProviderSyncInputModelReasoningLevels(t *testing.T) {
	target := testProvider(func(p *domain.ProviderView) {
		p.ID = "glm"
		p.Models = []domain.ProviderModelView{testModel("glm-4.5"), testModel("glm-4.6")}
	})
	baseApps := []domain.ProviderAppState{appState(func(s *domain.ProviderAppState) {
		s.Entries = []domain.ProviderAppEntry{testEntry("glm", func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"glm-4.5", "glm-4.6"}
			e.DefaultModelID = stringPointer("glm-4.5")
		})}
	})}
	input := providerSyncInput(
		stateOf(baseApps, []domain.ProviderView{target}), target, agents.ProviderCodex,
		[]string{"glm-4.5", "glm-4.6"},
		map[string]domain.ReasoningLevel{"glm-4.5": domain.ReasoningHigh, "glm-4.6": domain.ReasoningLow, "other": domain.ReasoningMax},
	)
	if len(input.ModelReasoningLevels) != 2 || input.ModelReasoningLevels["glm-4.5"] != domain.ReasoningHigh ||
		input.ModelReasoningLevels["glm-4.6"] != domain.ReasoningLow {
		t.Fatalf("sync model reasoning levels = %v", input.ModelReasoningLevels)
	}
	if legacy := providerSyncInput(stateOf(baseApps, []domain.ProviderView{target}), target, agents.ProviderCodex, []string{"glm-4.5"}, nil); legacy.ModelReasoningLevels != nil {
		t.Fatalf("legacy sync input should not carry model levels: %v", legacy.ModelReasoningLevels)
	}
}

func TestProviderSyncApps(t *testing.T) {
	target := testProvider(func(p *domain.ProviderView) {
		p.ID = "glm"
		p.Models = []domain.ProviderModelView{testModel("glm-4.5")}
	})
	state := stateOf([]domain.ProviderAppState{
		appState(func(s *domain.ProviderAppState) {
			s.App = agents.ProviderCodex
			s.Entries = []domain.ProviderAppEntry{testEntry("glm")}
		}),
		appState(func(s *domain.ProviderAppState) {
			s.App = agents.ProviderClaude
			s.Entries = []domain.ProviderAppEntry{testEntry("glm", func(e *domain.ProviderAppEntry) { e.Status = domain.EntryStatusDrifted })}
		}),
		appState(func(s *domain.ProviderAppState) {
			s.App = agents.ProviderOpencode
			s.Entries = []domain.ProviderAppEntry{{Key: "someone-else", Status: domain.EntryStatusExternal, ModelIDs: []string{}, Notes: []string{}}}
		}),
	}, []domain.ProviderView{target})
	apps := providerSyncApps(state, target)
	if len(apps) != 2 || apps[0].App != agents.ProviderCodex || apps[1].App != agents.ProviderClaude {
		t.Fatalf("sync apps = %+v", apps)
	}
	if len(apps[0].Blockers) != 0 || len(apps[1].Blockers) != 0 {
		t.Fatalf("unexpected blockers = %+v", apps)
	}

	blockedTarget := testProvider(func(p *domain.ProviderView) {
		p.ID = "glm"
		p.APIKey = stringPointer("")
		p.Models = []domain.ProviderModelView{testModel("glm-4.5")}
	})
	blockedApps := providerSyncApps(stateOf([]domain.ProviderAppState{
		appState(func(s *domain.ProviderAppState) {
			s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolAnthropicMessages}
			s.Entries = []domain.ProviderAppEntry{testEntry("glm")}
		}),
	}, []domain.ProviderView{blockedTarget}), blockedTarget)
	if len(blockedApps) != 1 {
		t.Fatalf("blocked candidates = %+v", blockedApps)
	}
	joined := ""
	for _, b := range blockedApps[0].Blockers {
		joined += b
	}
	if !containsSubstring(joined, "不支持协议") || !containsSubstring(joined, "API Key") {
		t.Fatalf("blockers = %v", blockedApps[0].Blockers)
	}
	if got := providerSyncApps(stateOf([]domain.ProviderAppState{appState()}, []domain.ProviderView{target}), target); len(got) != 0 {
		t.Fatalf("not applied = %+v", got)
	}
}

func TestInitialSyncSelection(t *testing.T) {
	target := testProvider(func(p *domain.ProviderView) {
		p.ID = "glm"
		p.Models = []domain.ProviderModelView{testModel("glm-4.5"), testModel("glm-4.6")}
	})
	apps := []domain.ProviderAppState{
		appState(func(s *domain.ProviderAppState) {
			s.App = agents.ProviderCodex
			s.Entries = []domain.ProviderAppEntry{testEntry("glm", func(e *domain.ProviderAppEntry) { e.ModelIDs = []string{"glm-4.5", "glm-legacy"} })}
		}),
		appState(func(s *domain.ProviderAppState) {
			s.App = agents.ProviderClaude
			s.Entries = []domain.ProviderAppEntry{testEntry("glm", func(e *domain.ProviderAppEntry) { e.ModelIDs = []string{"glm-4.6"} })}
		}),
	}
	got := initialSyncSelection(stateOf(apps, []domain.ProviderView{target}), target, []domain.ProviderApp{agents.ProviderCodex, agents.ProviderClaude})
	if !slices.Equal(got, []string{"glm-4.5", "glm-4.6"}) {
		t.Fatalf("selection = %v", got)
	}
	fallbackTarget := testProvider(func(p *domain.ProviderView) {
		p.ID = "glm"
		p.Models = []domain.ProviderModelView{testModel("glm-4.6")}
	})
	fallbackApps := []domain.ProviderAppState{appState(func(s *domain.ProviderAppState) {
		s.Entries = []domain.ProviderAppEntry{testEntry("glm", func(e *domain.ProviderAppEntry) { e.ModelIDs = []string{"glm-legacy"} })}
	})}
	got = initialSyncSelection(stateOf(fallbackApps, []domain.ProviderView{fallbackTarget}), fallbackTarget, []domain.ProviderApp{agents.ProviderCodex})
	if !slices.Equal(got, []string{"glm-4.6"}) {
		t.Fatalf("fallback = %v", got)
	}
}

func TestProviderSyncInput(t *testing.T) {
	target := testProvider(func(p *domain.ProviderView) {
		p.ID = "glm"
		p.Models = []domain.ProviderModelView{testModel("glm-4.5"), testModel("glm-4.6")}
	})
	baseApps := []domain.ProviderAppState{appState(func(s *domain.ProviderAppState) {
		s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}
		s.DefaultReasoningLevel = levelPointer(domain.ReasoningHigh)
		s.Entries = []domain.ProviderAppEntry{testEntry("glm", func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"glm-4.5", "glm-4.6"}
			e.DefaultModelID = stringPointer("glm-4.5")
		})}
	})}
	input := providerSyncInput(stateOf(baseApps, []domain.ProviderView{target}), target, agents.ProviderCodex, []string{"glm-4.6"}, nil)
	if input.ProviderID != "glm" || input.App != agents.ProviderCodex || !slices.Equal(input.ModelIDs, []string{"glm-4.6"}) ||
		input.DefaultModelID != "glm-4.6" || input.DefaultReasoningLevel == nil || *input.DefaultReasoningLevel != domain.ReasoningHigh ||
		!input.PreserveDefaultModel {
		t.Fatalf("fallback default = %+v", input)
	}
	input = providerSyncInput(stateOf(baseApps, []domain.ProviderView{target}), target, agents.ProviderCodex, []string{"glm-4.5", "glm-4.6"}, nil)
	if input.DefaultModelID != "glm-4.5" || input.DefaultReasoningLevel == nil || *input.DefaultReasoningLevel != domain.ReasoningHigh {
		t.Fatalf("keep default = %+v", input)
	}

	narrow := testProvider(func(p *domain.ProviderView) {
		p.ID = "glm"
		p.Models = []domain.ProviderModelView{testModel("glm-4.5", func(m *domain.ProviderModelView) {
			m.ReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow}
		})}
	})
	narrowApps := []domain.ProviderAppState{appState(func(s *domain.ProviderAppState) {
		s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}
		s.DefaultReasoningLevel = levelPointer(domain.ReasoningHigh)
		s.Entries = []domain.ProviderAppEntry{testEntry("glm", func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"glm-4.5"}
			e.DefaultModelID = stringPointer("glm-4.5")
		})}
	})}
	input = providerSyncInput(stateOf(narrowApps, []domain.ProviderView{narrow}), narrow, agents.ProviderCodex, []string{"glm-4.5"}, nil)
	if input.DefaultReasoningLevel == nil || *input.DefaultReasoningLevel != domain.ReasoningHigh || input.DefaultModelID != "glm-4.5" {
		t.Fatalf("narrowed = %+v", input)
	}

	unsupported := []domain.ProviderAppState{appState(func(s *domain.ProviderAppState) {
		s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow}
		s.DefaultReasoningLevel = levelPointer(domain.ReasoningHigh)
		s.Entries = []domain.ProviderAppEntry{testEntry("glm", func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"glm-4.5"}
			e.DefaultModelID = stringPointer("glm-4.5")
		})}
	})}
	input = providerSyncInput(stateOf(unsupported, []domain.ProviderView{target}), target, agents.ProviderCodex, []string{"glm-4.5"}, nil)
	if input.DefaultReasoningLevel != nil {
		t.Fatalf("unsupported level should drop, got %v", *input.DefaultReasoningLevel)
	}

	additiveApps := []domain.ProviderAppState{appState(func(s *domain.ProviderAppState) {
		s.Additive = true
		s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningHigh}
		s.DefaultReasoningLevel = levelPointer(domain.ReasoningHigh)
		s.Entries = []domain.ProviderAppEntry{testEntry("glm", func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"glm-4.5"}
			e.DefaultModelID = stringPointer("glm-4.5")
		})}
	})}
	input = providerSyncInput(stateOf(additiveApps, []domain.ProviderView{target}), target, agents.ProviderCodex, []string{"glm-4.5"}, nil)
	if input.DefaultReasoningLevel == nil || *input.DefaultReasoningLevel != domain.ReasoningHigh {
		t.Fatalf("additive level = %+v", input)
	}
}

func TestProviderSyncTargets(t *testing.T) {
	if got := providerSyncTargets(nil); len(got.Targets) != 0 || len(got.SkipLines) != 0 || got.ButtonTitle != "尚未应用到任何工具。" {
		t.Fatalf("empty = %+v", got)
	}
	apps := []providerSyncApp{
		{App: agents.ProviderCodex, Blockers: []string{"协议不兼容。"}},
		{App: agents.ProviderClaude, Blockers: []string{"未设 API Key。", "协议不兼容。"}},
	}
	got := providerSyncTargets(apps)
	if len(got.Targets) != 0 {
		t.Fatalf("blocked targets = %v", got.Targets)
	}
	if !slices.Equal(got.SkipLines, []string{"Codex（协议不兼容）", "Claude Code（未设 API Key。协议不兼容）"}) {
		t.Fatalf("skip lines = %v", got.SkipLines)
	}
	if got.ButtonTitle != "无法同步：Codex（协议不兼容）；Claude Code（未设 API Key。协议不兼容）。" {
		t.Fatalf("button title = %q", got.ButtonTitle)
	}
	partial := providerSyncTargets([]providerSyncApp{
		{App: agents.ProviderCodex, Blockers: []string{}},
		{App: agents.ProviderClaude, Blockers: []string{"未设 API Key。"}},
	})
	if !slices.Equal(partial.Targets, []domain.ProviderApp{agents.ProviderCodex}) || !slices.Equal(partial.SkipLines, []string{"Claude Code（未设 API Key）"}) || partial.ButtonTitle != "" {
		t.Fatalf("partial = %+v", partial)
	}
}

func TestProviderSyncResultText(t *testing.T) {
	if got := providerSyncResultText([]string{"Codex"}, nil, nil, ""); got != "已同步到 Codex。" {
		t.Fatalf("synced only = %q", got)
	}
	got := providerSyncResultText([]string{"Codex", "ZCode"}, []string{"Grok Build：连接超时"}, []string{"Claude Code（未设 API Key）"}, "同步")
	if got != "已同步到 Codex、ZCode；未同步：Claude Code（未设 API Key）；失败：Grok Build：连接超时。" {
		t.Fatalf("full = %q", got)
	}
	if got := providerSyncResultText(nil, nil, []string{"Claude Code（未设 API Key）"}, "同步"); got != "没有可同步的工具；未同步：Claude Code（未设 API Key）。" {
		t.Fatalf("none = %q", got)
	}
	if got := providerSyncResultText([]string{"Codex"}, nil, nil, "应用"); got != "已应用到 Codex。" {
		t.Fatalf("apply verb = %q", got)
	}
	if got := providerSyncResultText(nil, nil, nil, "apply"); got != "没有可应用的工具。" {
		t.Fatalf("apply none = %q", got)
	}
}

func TestAppLabelsMirrorAgents(t *testing.T) {
	for _, app := range agents.ProviderApps() {
		spec := agents.SpecByProviderApp(app)
		if spec == nil {
			t.Fatalf("missing spec for %s", app)
		}
		if got := appLabel(app); got != spec.Label {
			t.Fatalf("appLabel(%s) = %q, want %q", app, got, spec.Label)
		}
	}
	if got := appLabel(""); got != "" {
		t.Fatalf("zero app label = %q", got)
	}
}

func TestValidateProviderForm(t *testing.T) {
	form := func(mut func(*ProviderFormState)) ProviderFormState {
		f := emptyProviderForm()
		f.ProviderID = "custom-gateway"
		f.Label = "Label"
		f.BaseURL = "https://a.test/v1"
		if mut != nil {
			mut(&f)
		}
		return f
	}
	errs := validateProviderForm(form(nil), providerFormValidation{AllowEmptyModels: true, ExistingProviderIDs: []string{"custom-gateway"}})
	if errs.ProviderID != "该提供商 ID 已存在，请换一个。" {
		t.Fatalf("duplicate = %+v", errs)
	}
	errs = validateProviderForm(form(func(f *ProviderFormState) { f.ProviderID = "Custom_Gateway" }), providerFormValidation{AllowEmptyModels: true, ExistingProviderIDs: []string{"custom-gateway"}})
	if errs.ProviderID == "" {
		t.Fatal("normalized id conflict expected")
	}
	errs = validateProviderForm(form(func(f *ProviderFormState) {
		id := "custom-gateway"
		f.OriginalProviderID = &id
		f.ProviderID = "custom-gateway"
	}), providerFormValidation{AllowEmptyModels: false, ExistingProviderIDs: []string{"custom-gateway"}})
	if errs.ProviderID != "" {
		t.Fatalf("edit own id = %q", errs.ProviderID)
	}
	if errs := validateProviderForm(form(func(f *ProviderFormState) { f.ProviderID = "new-one" }), providerFormValidation{AllowEmptyModels: true, ExistingProviderIDs: nil}); errs.Models != "" {
		t.Fatalf("step1 models error = %q", errs.Models)
	}
	if errs := validateProviderForm(form(func(f *ProviderFormState) { f.ProviderID = "new-one" }), providerFormValidation{AllowEmptyModels: false, ExistingProviderIDs: nil}); errs.Models != "至少添加一个模型。" {
		t.Fatalf("models error = %q", errs.Models)
	}
}

func TestFormToInput(t *testing.T) {
	state := emptyProviderForm()
	state.ProviderID = "p1"
	state.Label = "L"
	state.BaseURL = "https://a.test/v1"
	state.APIKey = "  secret  "
	if got := formToInput(state, domain.WriteModeCreate); got.Mode != domain.WriteModeCreate {
		t.Fatalf("mode = %q", got.Mode)
	}
	if got := formToInput(state, domain.WriteModeUpdate); got.Mode != domain.WriteModeUpdate {
		t.Fatalf("mode = %q", got.Mode)
	}
	row := emptyModelForm("m1")
	row.ID = "m1"
	row.ContextWindow = int64Pointer(128000)
	row.MaxOutputTokens = nil
	row.SupportsImages = boolPointer(false)
	row.Reasoning = boolPointer(true)
	row.ReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow}
	state.Models = []ProviderModelForm{row}
	input := formToInput(state, domain.WriteModeUpdate)
	if input.APIKey != "secret" {
		t.Fatalf("apiKey = %q", input.APIKey)
	}
	if len(input.Models) != 1 || input.Models[0].ContextWindow == nil || *input.Models[0].ContextWindow != 128000 || input.Models[0].MaxOutputTokens != nil ||
		input.Models[0].SupportsImages == nil || *input.Models[0].SupportsImages || input.Models[0].Reasoning == nil || !*input.Models[0].Reasoning ||
		!slices.Equal(input.Models[0].ReasoningLevels, []domain.ReasoningLevel{domain.ReasoningLow}) {
		t.Fatalf("model input = %+v", input.Models)
	}
	if n := numberOrNull("abc"); n != nil {
		t.Fatalf("non numeric = %v", *n)
	}
	if n := numberOrNull(" 1500 "); n == nil || *n != 1500 {
		t.Fatalf("numeric string = %v", n)
	}
	if n := numberOrNull(""); n != nil {
		t.Fatalf("empty string = %v", n)
	}
}

func TestDefaultModelInSelection(t *testing.T) {
	if got := defaultModelInSelection("model-a", []string{"model-a", "model-b"}); got != "model-a" {
		t.Fatalf("keep = %q", got)
	}
	if got := defaultModelInSelection("model-gone", []string{"model-a", "model-b"}); got != "model-a" {
		t.Fatalf("fallback = %q", got)
	}
	if got := defaultModelInSelection("model-a", nil); got != "" {
		t.Fatalf("empty = %q", got)
	}
}

func TestToolDefaultInputs(t *testing.T) {
	providers := []domain.ProviderView{testProvider(func(p *domain.ProviderView) {
		p.ID = "openrouter"
		p.Label = "OpenRouter"
		p.Models = []domain.ProviderModelView{
			testModel("model-a", func(m *domain.ProviderModelView) { m.Label = "Model A" }),
			testModel("model-b"),
		}
	})}
	app := appState(func(s *domain.ProviderAppState) {
		s.Entries = []domain.ProviderAppEntry{
			testEntry("openrouter", func(e *domain.ProviderAppEntry) {
				e.ModelIDs = []string{"model-a", "model-b"}
				e.DefaultModelID = stringPointer("model-a")
			}),
			testEntry("other-provider", func(e *domain.ProviderAppEntry) {
				e.ModelIDs = []string{"model-x"}
			}),
			testEntry("openrouter", func(e *domain.ProviderAppEntry) {
				e.ModelIDs = []string{}
			}),
		}
	})
	options := toolDefaultModelOptions(app, providers)
	if len(options) != 3 {
		t.Fatalf("options = %+v", options)
	}
	expected := []toolDefaultModelOption{
		{Value: `["openrouter","model-a"]`, Label: "OpenRouter · Model A", ProviderID: "openrouter", ModelID: "model-a", ModelIDs: []string{"model-a", "model-b"}},
		{Value: `["openrouter","model-b"]`, Label: "OpenRouter · model-b", ProviderID: "openrouter", ModelID: "model-b", ModelIDs: []string{"model-a", "model-b"}},
		{Value: `["other-provider","model-x"]`, Label: "other-provider · model-x", ProviderID: "other-provider", ModelID: "model-x", ModelIDs: []string{"model-x"}},
	}
	if !reflect.DeepEqual(options, expected) {
		t.Fatalf("options = %+v, want %+v", options, expected)
	}

	app = appState(func(s *domain.ProviderAppState) {
		s.Entries = []domain.ProviderAppEntry{testEntry("openrouter", func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"model-a", "model-b"}
			e.DefaultModelID = stringPointer("model-b")
		})}
		s.DefaultReasoningLevel = levelPointer(domain.ReasoningLow)
	})
	if got := toolDefaultModelValue(app); got != `["openrouter","model-b"]` {
		t.Fatalf("default value = %q", got)
	}
	if got := toolDefaultModelValue(appState()); got != "" {
		t.Fatalf("empty value = %q", got)
	}
	if got := toolDefaultReasoningValue(app); got != "low" {
		t.Fatalf("reasoning value = %q", got)
	}

	appWithDefault := appState(func(s *domain.ProviderAppState) { s.DefaultReasoningLevel = levelPointer(domain.ReasoningMedium) })
	option := toolDefaultModelOptions(appState(func(s *domain.ProviderAppState) {
		s.Entries = []domain.ProviderAppEntry{testEntry("openrouter", func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"model-a", "model-b"}
			e.DefaultModelID = stringPointer("model-a")
		})}
	}), providers)[1]
	input := toolDefaultModelInput(appWithDefault, option)
	if input.ProviderID != "openrouter" || !slices.Equal(input.ModelIDs, []string{"model-a", "model-b"}) ||
		input.DefaultModelID != "model-b" || input.DefaultReasoningLevel == nil || *input.DefaultReasoningLevel != domain.ReasoningMedium {
		t.Fatalf("model input = %+v", input)
	}

	app = appState(func(s *domain.ProviderAppState) {
		s.Entries = []domain.ProviderAppEntry{testEntry("openrouter", func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"model-a"}
			e.DefaultModelID = stringPointer("model-a")
		})}
	})
	in := toolDefaultReasoningInput(app, "high")
	if in == nil || in.ProviderID != "openrouter" || !slices.Equal(in.ModelIDs, []string{"model-a"}) || in.DefaultModelID != "model-a" ||
		in.DefaultReasoningLevel == nil || *in.DefaultReasoningLevel != domain.ReasoningHigh {
		t.Fatalf("reasoning input = %+v", in)
	}
	if in := toolDefaultReasoningInput(app, ""); in == nil || in.DefaultReasoningLevel != nil {
		t.Fatalf("clear reasoning = %+v", in)
	}
	if in := toolDefaultReasoningInput(appState(), "high"); in != nil {
		t.Fatalf("no default entry = %+v", in)
	}
}

func TestModelRowTristateAndChips(t *testing.T) {
	row := emptyModelForm("m")
	row.ContextWindow = int64Pointer(128000)
	row.MaxOutputTokens = int64Pointer(1500)
	row.SupportsImages = boolPointer(true)
	row.Reasoning = boolPointer(true)
	row.ReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}
	chips := modelCapabilityChips(row)
	want := []string{"上下文 128K", "输出 1.5K", "图像", "思考 低/高"}
	if !slices.Equal(chips, want) {
		t.Fatalf("chips = %v, want %v", chips, want)
	}

	// 已有非空等级保持不补默认
	applyReasoningTriState(&row, boolPointer(true))
	if !slices.Equal(row.ReasoningLevels, []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}) {
		t.Fatalf("existing levels preserved = %v", row.ReasoningLevels)
	}
	// 空数组保留，不补默认
	emptyRow := emptyModelForm("e")
	emptyRow.ReasoningLevels = []domain.ReasoningLevel{}
	applyReasoningTriState(&emptyRow, boolPointer(true))
	if emptyRow.ReasoningLevels == nil || len(emptyRow.ReasoningLevels) != 0 {
		t.Fatalf("empty slice should be preserved non-nil, got %#v", emptyRow.ReasoningLevels)
	}
	fresh := emptyModelForm("f")
	applyReasoningTriState(&fresh, boolPointer(true))
	if !slices.Equal(fresh.ReasoningLevels, []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}) {
		t.Fatalf("default levels = %v", fresh.ReasoningLevels)
	}
	// 支持 -> 未设置 保留等级
	applyReasoningTriState(&fresh, nil)
	if fresh.Reasoning != nil || len(fresh.ReasoningLevels) != 3 {
		t.Fatalf("supports -> undefined = %+v", fresh)
	}
	// 支持 -> 不支持 清空等级
	fresh.Reasoning = boolPointer(true)
	applyReasoningTriState(&fresh, boolPointer(false))
	if fresh.Reasoning == nil || *fresh.Reasoning || fresh.ReasoningLevels != nil {
		t.Fatalf("supports -> no = %+v", fresh)
	}
}

func TestDescribeAttemptFormats(t *testing.T) {
	attempt := domain.FetchModelsAttempt{URL: "https://x", Status: 0, Detail: ""}
	if got := describeAttempt(attempt); got != "未收到响应" {
		t.Fatalf("status 0 = %q", got)
	}
	attempt = domain.FetchModelsAttempt{URL: "https://x", Status: 0, Detail: "连接失败"}
	if got := describeAttempt(attempt); got != "连接失败" {
		t.Fatalf("status 0 detail = %q", got)
	}
	attempt = domain.FetchModelsAttempt{URL: "https://x", Status: 401, StatusText: "Unauthorized", Detail: "invalid key sk-probe"}
	if got := describeAttempt(attempt); got != "HTTP 401 Unauthorized · invalid key sk-probe" {
		t.Fatalf("http detail = %q", got)
	}
	attempt = domain.FetchModelsAttempt{URL: "https://x", Status: 404, StatusText: "Not Found"}
	if got := describeAttempt(attempt); got != "HTTP 404 Not Found" {
		t.Fatalf("http = %q", got)
	}
}

func TestFormatTokens(t *testing.T) {
	cases := []struct {
		in   *int64
		want string
	}{
		{nil, ""},
		{int64Pointer(0), ""},
		{int64Pointer(-1), ""},
		{int64Pointer(999), "999"},
		{int64Pointer(1000), "1K"},
		{int64Pointer(1500), "1.5K"},
		{int64Pointer(128000), "128K"},
		{int64Pointer(4000), "4K"},
	}
	for _, tc := range cases {
		if got := formatTokens(tc.in); got != tc.want {
			t.Fatalf("formatTokens(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestApplyModelsDevMetaOnlyFillsBlanks(t *testing.T) {
	target := emptyModelForm("m")
	zero := int64(0)
	falseValue := false
	emptyLevels := []domain.ReasoningLevel{}
	target.ContextWindow = &zero
	target.MaxOutputTokens = nil
	target.SupportsImages = &falseValue
	target.Reasoning = nil
	target.ReasoningLevels = emptyLevels
	meta := domain.ModelsDevMeta{
		ContextWindow:   int64Pointer(9999),
		MaxOutputTokens: int64Pointer(8192),
		SupportsImages:  boolPointer(true),
		Reasoning:       boolPointer(true),
		ReasoningLevels: []domain.ReasoningLevel{domain.ReasoningLow},
	}
	applyModelsDevMeta(&target, meta)
	if target.ContextWindow == nil || *target.ContextWindow != 0 {
		t.Fatalf("existing zero overwritten: %v", target.ContextWindow)
	}
	if target.SupportsImages == nil || *target.SupportsImages {
		t.Fatalf("existing false overwritten: %v", target.SupportsImages)
	}
	if target.ReasoningLevels == nil || len(target.ReasoningLevels) != 0 {
		t.Fatalf("existing empty levels overwritten: %#v", target.ReasoningLevels)
	}
	if target.MaxOutputTokens == nil || *target.MaxOutputTokens != 8192 {
		t.Fatalf("blank max output not filled: %v", target.MaxOutputTokens)
	}
	if target.Reasoning == nil || !*target.Reasoning {
		t.Fatalf("blank reasoning not filled: %v", target.Reasoning)
	}

	empty := emptyModelForm("e")
	applyModelsDevMeta(&empty, domain.ModelsDevMeta{ReasoningLevels: []domain.ReasoningLevel{}})
	if empty.ReasoningLevels == nil || len(empty.ReasoningLevels) != 0 {
		t.Fatalf("blank levels should accept explicit empty slice: %#v", empty.ReasoningLevels)
	}
	applyModelsDevMeta(&empty, domain.ModelsDevMeta{ContextWindow: nil, Reasoning: nil})
	if empty.ContextWindow != nil || empty.Reasoning != nil {
		t.Fatalf("nil meta should leave blanks nil: %+v", empty)
	}
}

func TestProtocolOptionsOrder(t *testing.T) {
	want := []domain.ProviderProtocol{
		domain.ProtocolOpenaiChatCompletions,
		domain.ProtocolOpenaiResponses,
		domain.ProtocolAnthropicMessages,
	}
	if len(protocolOptions) != len(want) {
		t.Fatalf("protocol options = %v", protocolOptions)
	}
	for i, protocol := range want {
		if protocolOptions[i].Value != protocol {
			t.Fatalf("option %d = %q, want %q", i, protocolOptions[i].Value, protocol)
		}
	}
}
