package providers

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/agents"
	domain "reins/internal/providers"
	"reins/internal/ui/shared"
)

func startCapturedProvidersApp(t *testing.T, api API) (*nsgotest.App, *workspace) {
	t.Helper()
	ready := make(chan *workspace, 1)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		notifier := shared.NewNotifier(cx)
		ws := newWorkspace(cx, api, notifier)
		ready <- ws
		cx.Post(func() { ws.reloadProvidersState() })
		return withTestNotifier(notifier, ws.render(cx))
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop), nsgotest.Environment(defaultTestEnv()))
	return app, <-ready
}

func TestPROV02CardEditDeleteConfirmAndBackendError(t *testing.T) {
	var mu sync.Mutex
	current := &domain.ProvidersState{
		ConfigPath: "providers.yaml",
		Providers:  []domain.ProviderView{makeProvider(func(p *domain.ProviderView) { p.ID = "alpha"; p.Label = "Alpha" })},
		Apps:       []domain.ProviderAppState{},
	}
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) {
		mu.Lock()
		defer mu.Unlock()
		cp := *current
		cp.Providers = append([]domain.ProviderView{}, current.Providers...)
		return &cp, nil
	}
	removeOnSuccess := false
	api.deleteFn = func(providerID string) (domain.ProviderMutationResult, error) {
		mu.Lock()
		remove := removeOnSuccess
		mu.Unlock()
		if !remove {
			return domain.ProviderMutationResult{}, errors.New("Claude Code 仍在引用该平台，请先从 Claude Code 移除后再删除平台。")
		}
		mu.Lock()
		next := make([]domain.ProviderView, 0)
		for _, provider := range current.Providers {
			if provider.ID != providerID {
				next = append(next, provider)
			}
		}
		current.Providers = next
		mu.Unlock()
		return domain.ProviderMutationResult{Action: "delete", Detail: "平台 " + providerID + " 已删除。"}, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	// 整卡可点击打开编辑。
	app.Press("id:provider-card-alpha")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	app.Find(`id:provider-edit-dialog >> text:"编辑提供商"`)
	// 删除入口仅在编辑态；先关闭编辑再取消删除确认。
	app.Press("id:provider-delete-open")
	app.WaitFor("id:provider-delete-dialog", time.Second)
	app.WaitForGone("id:provider-edit-dialog", time.Second)
	if !app.Exists(`id:provider-delete-dialog >> text:"删除提供商"`) {
		t.Fatal("delete confirm title missing")
	}
	if !app.Exists("id:provider-delete-dialog >> text:将删除提供商 Alpha 的元数据与其中的明文 API Key。已写入工具的配置不会被自动清理；如 Claude Code 仍在引用该提供商，删除会被拒绝，请先在「工具配置」里移除。") {
		t.Fatal("delete description missing")
	}
	app.Press("id:dialog-cancel")
	app.WaitForGone("id:provider-delete-dialog", time.Second)
	if app.Exists("id:provider-edit-dialog") {
		t.Fatal("cancel delete must not reopen edit dialog")
	}
	for _, call := range api.Calls() {
		if strings.HasPrefix(call, "DeleteProvider") {
			t.Fatalf("cancel should not call DeleteProvider: %v", api.Calls())
		}
	}

	// Claude 引用被拒：错误文案透传留确认框，平台保留，可重试。
	app.Press("id:provider-card-alpha")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	app.Press("id:provider-delete-open")
	app.WaitFor("id:provider-delete-dialog", time.Second)
	app.Press("id:dialog-confirm")
	app.WaitFor("id:provider-delete-error", time.Second)
	if !app.Exists("id:provider-delete-error >> text:Claude Code 仍在引用该平台，请先从 Claude Code 移除后再删除平台。") {
		t.Fatal("delete failure notification missing backend message")
	}
	app.Find("id:provider-delete-dialog")
	app.Find("id:provider-card-alpha")
	if app.Exists("id:provider-delete-dialog >> id:provider-delete-error") {
		t.Fatal("delete failure must not use a confirm-dialog error slot")
	}

	// 后端成功后：先整页重读再关闭确认；只调用 DeleteProvider 后 GetProvidersState。
	mu.Lock()
	removeOnSuccess = true
	mu.Unlock()
	app.Press("id:dialog-confirm")
	app.WaitForGone("id:provider-delete-dialog", time.Second)
	app.WaitForGone("id:provider-card-alpha", time.Second)
	calls := api.Calls()
	deleteIndex, reloadIndex := -1, -1
	for i, call := range calls {
		if strings.HasPrefix(call, "DeleteProvider") && deleteIndex < 0 {
			deleteIndex = i
		}
		if call == "GetProvidersState" && deleteIndex >= 0 && i > deleteIndex {
			reloadIndex = i
		}
	}
	if deleteIndex < 0 || reloadIndex < 0 {
		t.Fatalf("expected delete then whole reload, calls=%v", calls)
	}
}

func TestPROV03UpsertBackendFormErrorStaysInDialog(t *testing.T) {
	current := &domain.ProvidersState{
		ConfigPath: "providers.yaml", Providers: []domain.ProviderView{}, Apps: []domain.ProviderAppState{},
	}
	fail := true
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return current, nil }
	api.upsertFn = func(input domain.ProviderUpsertInput) (string, error) {
		if fail {
			return "", errors.New("Base URL 必须以 http:// 或 https:// 开头：ftp://bad")
		}
		return normalizeProviderIdInput(input.ProviderID), nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:providers-empty", time.Second)
	app.Press("id:providers-add")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	app.Type("id:provider-id", "custom")
	app.Type("id:provider-label", "Custom")
	app.Type("id:provider-base-url", "ftp://bad")
	app.Press("id:provider-edit-confirm")
	app.WaitFor("id:provider-form-error", time.Second)
	app.Find("text:Base URL 必须以 http:// 或 https:// 开头：ftp://bad")
	app.Find("id:provider-edit-dialog")
	if app.Find("id:provider-id").Text != "custom" || app.Find("id:provider-label").Text != "Custom" || app.Find("id:provider-base-url").Text != "ftp://bad" {
		t.Fatal("form values should stay after backend error")
	}
	fail = false
	app.Press("id:provider-edit-confirm")
	app.WaitFor("text:新增提供商 · 模型目录", time.Second)
	if app.Exists("id:provider-form-error") {
		t.Fatal("form error should clear on resubmit")
	}
}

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

func TestPROV10AdditiveHintsAndSyncPreviewRetry(t *testing.T) {
	state := &domain.ProvidersState{
		ConfigPath: "providers.yaml",
		Providers: []domain.ProviderView{makeProvider(func(p *domain.ProviderView) {
			p.ID = "alpha"
			p.Label = "Alpha"
			p.Protocol = domain.ProtocolOpenaiChatCompletions
		})},
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderOpencode, func(s *domain.ProviderAppState) {
				s.Additive = true
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiChatCompletions, domain.ProtocolOpenaiResponses, domain.ProtocolAnthropicMessages}
				s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
					e.ModelIDs = []string{"model-a"}
					e.DefaultModelID = stringPointer("model-a")
				})}
			}),
		},
	}
	var mu sync.Mutex
	previewFail := true
	previewCalls := make(chan domain.ApplyProviderInput, 8)
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	api.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		mu.Lock()
		fail := previewFail
		mu.Unlock()
		previewCalls <- input
		if fail {
			return nil, errors.New("预览生成失败原因")
		}
		return previewFor(input), nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-apply-targets-alpha")
	app.WaitFor("id:provider-apply-target-dialog", time.Second)
	app.Press("id:apply-target-action-opencode")
	app.WaitFor("id:provider-apply-dialog", time.Second)
	if !app.Exists("id:provider-apply-dialog >> text:该工具支持多个聚合提供商并存，本次应用只新增/更新本提供商的条目。") {
		t.Fatal("additive hint missing")
	}
	waitInput(t, previewCalls, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderOpencode })
	app.WaitFor("id:provider-apply-preview-error", time.Second)
	app.Find("text:预览生成失败原因")
	if !app.Find("id:provider-apply-confirm").Props.Disabled {
		t.Fatal("confirm disabled on preview fail")
	}
	app.Press("id:provider-apply-close")
	app.WaitForGone("id:provider-apply-dialog", time.Second)
	app.Press("id:provider-target-close")
	app.WaitForGone("id:provider-apply-target-dialog", time.Second)

	// 同步预览失败重试。
	app.Press("id:provider-sync-alpha")
	app.WaitFor("id:provider-sync-dialog", time.Second)
	waitInput(t, previewCalls, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderOpencode })
	app.WaitFor("id:provider-sync-preview-error", time.Second)
	app.Find("text:预览生成失败原因")
	if !app.Find("id:provider-sync-confirm").Props.Disabled {
		t.Fatal("sync confirm disabled on preview fail")
	}
	mu.Lock()
	previewFail = false
	mu.Unlock()
	app.Press("id:provider-sync-preview-error-retry")
	app.WaitFor("id:provider-sync-diff", time.Second)
	app.WaitForGone("id:provider-sync-preview-error", time.Second)
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:provider-sync-confirm").Props.Disabled })
	app.Press("id:provider-sync-close")
	app.WaitForGone("id:provider-sync-dialog", time.Second)
}
