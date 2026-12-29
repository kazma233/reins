package providers

import (
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/agents"
	domain "reins/internal/providers"
	"reins/internal/ui/shared"
)

func TestMain(m *testing.M) {
	nsgotest.Main(m)
}

var desktopEnv = core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, Locale: "zh-CN"}

func startProvidersApp(t *testing.T, api API, env core.Environment) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, func(cx *core.Scope) core.Node {
		notifier := shared.NewNotifier(cx)
		return withTestNotifier(notifier, NewViewWithAPI(cx, api, notifier))
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop), nsgotest.Environment(env))
}

func withTestNotifier(notifier *shared.Notifier, content core.Node) core.Node {
	return core.View{Style: ui.FillRest, Children: []core.Node{content, notifier.Node()}}
}

func defaultTestEnv() core.Environment {
	return desktopEnv
}

type fakeAPI struct {
	mu    sync.Mutex
	calls []string

	getStateFn       func() (*domain.ProvidersState, error)
	getAppStateFn    func(app, profile string) (*domain.ProviderAppState, error)
	upsertFn         func(input domain.ProviderUpsertInput) (string, error)
	deleteFn         func(providerID string) (domain.ProviderMutationResult, error)
	fetchModelsFn    func(protocol, baseURL, apiKey string) (*domain.FetchedModelsResult, error)
	modelsDevFn      func(providerID, modelID string, forceRefresh *bool) (*domain.ModelsDevMatchResult, error)
	previewFn        func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error)
	applyFn          func(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error)
	removeProviderFn func(providerID, app, profile string) (domain.ProviderMutationResult, error)
	removeExternalFn func(app, profile, entryKey string) (domain.ProviderMutationResult, error)
}

func (f *fakeAPI) record(call string) {
	f.mu.Lock()
	f.calls = append(f.calls, call)
	f.mu.Unlock()
}

func (f *fakeAPI) Calls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string{}, f.calls...)
}

func (f *fakeAPI) GetProvidersState() (*domain.ProvidersState, error) {
	f.record("GetProvidersState")
	f.mu.Lock()
	fn := f.getStateFn
	f.mu.Unlock()
	if fn != nil {
		return fn()
	}
	return &domain.ProvidersState{ConfigPath: "providers.yaml", Providers: []domain.ProviderView{}, Apps: []domain.ProviderAppState{}}, nil
}

func targetCallKey(app, profile string) string {
	if profile == "" {
		return app
	}
	return app + ":" + profile
}

func (f *fakeAPI) GetProviderAppState(app string, profile string) (*domain.ProviderAppState, error) {
	f.record("GetProviderAppState:" + targetCallKey(app, profile))
	f.mu.Lock()
	fn := f.getAppStateFn
	f.mu.Unlock()
	if fn != nil {
		return fn(app, profile)
	}
	return nil, nil
}

func (f *fakeAPI) UpsertProvider(input domain.ProviderUpsertInput) (string, error) {
	f.record("UpsertProvider:" + string(input.Mode) + ":" + input.ProviderID)
	f.mu.Lock()
	fn := f.upsertFn
	f.mu.Unlock()
	if fn != nil {
		return fn(input)
	}
	id := normalizeProviderIdInput(input.ProviderID)
	return id, nil
}

func (f *fakeAPI) DeleteProvider(providerID string) (domain.ProviderMutationResult, error) {
	f.record("DeleteProvider:" + providerID)
	f.mu.Lock()
	fn := f.deleteFn
	f.mu.Unlock()
	if fn != nil {
		return fn(providerID)
	}
	return domain.ProviderMutationResult{Action: "delete", Detail: "平台 " + providerID + " 已删除。"}, nil
}

func (f *fakeAPI) FetchProviderModelsDirect(protocol, baseURL, apiKey string) (*domain.FetchedModelsResult, error) {
	f.record("FetchProviderModelsDirect:" + protocol + ":" + baseURL)
	f.mu.Lock()
	fn := f.fetchModelsFn
	f.mu.Unlock()
	if fn != nil {
		return fn(protocol, baseURL, apiKey)
	}
	return &domain.FetchedModelsResult{URL: baseURL + "/models", Models: []domain.FetchedModel{}, Attempts: []domain.FetchModelsAttempt{}}, nil
}

func (f *fakeAPI) FetchModelsdevCatalog(providerID, modelID string, forceRefresh *bool) (*domain.ModelsDevMatchResult, error) {
	f.record("FetchModelsdevCatalog:" + providerID + ":" + modelID)
	f.mu.Lock()
	fn := f.modelsDevFn
	f.mu.Unlock()
	if fn != nil {
		return fn(providerID, modelID, forceRefresh)
	}
	return &domain.ModelsDevMatchResult{Status: domain.MatchNotFound}, nil
}

func (f *fakeAPI) PreviewProviderApply(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
	f.record("PreviewProviderApply:" + input.ProviderID + ":" + targetCallKey(string(input.App), input.Profile))
	f.mu.Lock()
	fn := f.previewFn
	f.mu.Unlock()
	if fn != nil {
		return fn(input)
	}
	return &domain.ProviderApplyPreview{App: input.App, Profile: input.Profile, Files: []domain.ProviderFilePreview{}, Warnings: []string{}}, nil
}

func (f *fakeAPI) ApplyProviderToApp(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error) {
	f.record("ApplyProviderToApp:" + input.ProviderID + ":" + targetCallKey(string(input.App), input.Profile))
	f.mu.Lock()
	fn := f.applyFn
	f.mu.Unlock()
	if fn != nil {
		return fn(input)
	}
	return domain.ProviderMutationResult{Action: "apply", Profile: input.Profile, Detail: "已写入"}, nil
}

func (f *fakeAPI) RemoveProviderFromApp(providerID, app, profile string) (domain.ProviderMutationResult, error) {
	f.record("RemoveProviderFromApp:" + providerID + ":" + targetCallKey(app, profile))
	f.mu.Lock()
	fn := f.removeProviderFn
	f.mu.Unlock()
	if fn != nil {
		return fn(providerID, app, profile)
	}
	return domain.ProviderMutationResult{Action: "remove", Profile: profile, Detail: "已移除"}, nil
}

func (f *fakeAPI) RemoveExternalEntry(app, profile, entryKey string) (domain.ProviderMutationResult, error) {
	f.record("RemoveExternalEntry:" + targetCallKey(app, profile) + ":" + entryKey)
	f.mu.Lock()
	fn := f.removeExternalFn
	f.mu.Unlock()
	if fn != nil {
		return fn(app, profile, entryKey)
	}
	return domain.ProviderMutationResult{Action: "remove_external", Profile: profile, Detail: "已删除"}, nil
}

func targetOfApp(app domain.ProviderApp) providerTarget {
	return providerTarget{App: app}
}

func makeAppState(app agents.ProviderApp, mut ...func(*domain.ProviderAppState)) domain.ProviderAppState {
	s := domain.ProviderAppState{
		App: app, ConfigPaths: []string{"~/" + string(app) + "/config"},
		SupportedProtocols:       []domain.ProviderProtocol{domain.ProtocolOpenaiResponses, domain.ProtocolOpenaiChatCompletions, domain.ProtocolAnthropicMessages},
		SupportedReasoningLevels: []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh},
		ReasoningLevelWrites:     []domain.ReasoningEffortWrite{{Level: domain.ReasoningLow, Writes: "low"}, {Level: domain.ReasoningHigh, Writes: "high"}},
		Additive:                 true,
		PerModelReasoning:        app != agents.ProviderDsh && app != agents.ProviderZcode,
		Entries:                  []domain.ProviderAppEntry{}, BehaviorNotes: []string{},
	}
	if app == agents.ProviderCodex {
		s.ApplyNotes = []string{domain.CodexRestartHint}
	}
	for _, fn := range mut {
		fn(&s)
	}
	return s
}

func makeProvider(mut ...func(*domain.ProviderView)) domain.ProviderView {
	p := domain.ProviderView{
		ID: "openrouter", Label: "OpenRouter", Protocol: domain.ProtocolOpenaiChatCompletions,
		BaseURL: "https://openrouter.test/v1", APIKey: new("sk-secret"), Models: []domain.ProviderModelView{
			{ID: "model-a", Label: "Model A"},
			{ID: "model-b", Label: "Model B"},
		},
	}
	for _, fn := range mut {
		fn(&p)
	}
	return p
}

func TestSmokeProvidersPageLoads(t *testing.T) {
	state := &domain.ProvidersState{
		ConfigPath: "/tmp/providers.yaml",
		Providers:  []domain.ProviderView{makeProvider()},
		Apps:       []domain.ProviderAppState{makeAppState(agents.ProviderCodex)},
	}
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-openrouter", time.Second)
	if !app.Exists("text:模型配置") {
		t.Fatal("page title missing")
	}
	app.WaitFor("id:providers-search", time.Second)
	if got := app.Find("id:provider-edit-openrouter"); got.Props.Label != "编辑提供商：OpenRouter" {
		t.Fatalf("edit accessible label = %q", got.Props.Label)
	}
}
