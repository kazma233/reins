package providers

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	domain "reins/internal/providers"
	"reins/internal/ui/shared"
)

func startCapturedProvidersApp(t *testing.T, api API) (*nsgotest.App, *pane) {
	t.Helper()
	ready := make(chan *pane, 1)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		notifier := shared.NewNotifier(cx)
		ws := newPane(cx, api, notifier)
		ready <- ws
		cx.Post(func() { ws.reloadProvidersState() })
		return withTestNotifier(notifier, ws.render(cx))
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop), nsgotest.Environment(defaultTestEnv()))
	return app, <-ready
}

func TestPROV08ModelsDevStaleCloseAndDeletedTargetRow(t *testing.T) {
	provider := makeProvider(func(p *domain.ProviderView) {
		p.Models = []domain.ProviderModelView{{ID: "model-a", Label: "Model A"}}
	})
	state := &domain.ProvidersState{ConfigPath: "providers.yaml", Providers: []domain.ProviderView{provider}, Apps: []domain.ProviderAppState{}}
	var mu sync.Mutex
	call := 0
	gates := []chan struct{}{make(chan struct{}), make(chan struct{})}
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	api.modelsDevFn = func(providerID, modelID string, forceRefresh *bool) (*domain.ModelsDevMatchResult, error) {
		mu.Lock()
		n := call
		call++
		gate := gates[n]
		mu.Unlock()
		<-gate
		meta := domain.ModelsDevMeta{ContextWindow: int64Pointer(3000)}
		return &domain.ModelsDevMatchResult{Status: domain.MatchExact, Meta: &meta}, nil
	}
	app, ws := startCapturedProvidersApp(t, api)
	app.WaitFor("id:provider-card-openrouter", time.Second)
	app.Press("id:provider-edit-openrouter")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	rowToggle := app.Find("role:button model-a")
	rowKey := strings.TrimPrefix(rowToggle.Props.TestID, "provider-model-row-toggle-")
	app.Press("role:button model-a")
	app.WaitFor("id:provider-model-modelsdev-"+rowKey, time.Second)
	app.Press("id:provider-model-modelsdev-" + rowKey)
	app.WaitFor("id:modelsdev-loading", time.Second)
	// 关闭弹窗后迟到响应丢弃：不回填、不弹错误。
	app.Press("id:modelsdev-close")
	app.WaitForGone("id:modelsdev-complete-dialog", time.Second)
	mu.Lock()
	close(gates[0])
	mu.Unlock()
	app.Settle()
	if app.Exists("id:provider-model-chips-"+rowKey+" >> text:上下文 2K") || app.Exists("text:上下文 3K") {
		t.Fatal("stale models.dev response must not fill row after close")
	}
	// 目标行在补全期间被删除：关闭弹窗且不回填。
	app.Press("id:provider-model-modelsdev-" + rowKey)
	app.WaitFor("id:modelsdev-loading", time.Second)
	app.Post(func() { ws.removeModelRow(rowKey) })
	app.WaitUntil(time.Second, func() bool { return !app.Exists("id:provider-model-row-" + rowKey) })
	mu.Lock()
	close(gates[1])
	mu.Unlock()
	app.Settle()
	app.WaitForGone("id:modelsdev-complete-dialog", time.Second)
	if app.Exists("id:provider-model-row-" + rowKey) {
		t.Fatal("removed target row must stay removed")
	}
}
