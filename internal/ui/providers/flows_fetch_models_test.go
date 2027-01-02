package providers

import (
	"errors"
	"testing"
	"time"

	domain "reins/internal/providers"
)

func TestPROV06FetchValidationErrorOnlyLoadErrorWithoutAttempts(t *testing.T) {
	provider := makeProvider(func(p *domain.ProviderView) { p.APIKey = nil; p.Models = []domain.ProviderModelView{} })
	state := &domain.ProvidersState{ConfigPath: "providers.yaml", Providers: []domain.ProviderView{provider}, Apps: []domain.ProviderAppState{}}
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	api.fetchModelsFn = func(protocol, baseURL, apiKey string) (*domain.FetchedModelsResult, error) {
		return nil, errors.New("请先填写 API Key，再拉取模型列表。")
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-openrouter", time.Second)
	app.Press("id:provider-edit-openrouter")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	app.Press("id:provider-open-fetch")
	app.WaitFor("id:provider-fetch-dialog", time.Second)
	app.WaitFor("id:provider-fetch-error", time.Second)
	app.Find("text:请先填写 API Key，再拉取模型列表。")
	if app.Exists("id:provider-fetch-attempts") {
		t.Fatal("validation rejection must not show attempts")
	}
	if !app.Find("id:provider-fetch-confirm").Props.Disabled {
		t.Fatal("confirm disabled on fetch error")
	}
	app.Press("id:provider-fetch-close")
	app.WaitForGone("id:provider-fetch-dialog", time.Second)
}
