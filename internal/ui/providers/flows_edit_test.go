package providers

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	domain "reins/internal/providers"
)

func TestPROV02CardEditDeleteConfirmAndDomainError(t *testing.T) {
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
		t.Fatal("delete failure notification missing domain message")
	}
	app.Find("id:provider-delete-dialog")
	app.Find("id:provider-card-alpha")
	if app.Exists("id:provider-delete-dialog >> id:provider-delete-error") {
		t.Fatal("delete failure must not use a confirm-dialog error slot")
	}

	// 域入口成功后：先整页重读再关闭确认；只调用 DeleteProvider 后 GetProvidersState。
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

func TestPROV03UpsertDomainFormErrorStaysInDialog(t *testing.T) {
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
		t.Fatal("form values should stay after domain error")
	}
	fail = false
	app.Press("id:provider-edit-confirm")
	app.WaitFor("text:新增提供商 · 模型目录", time.Second)
	if app.Exists("id:provider-form-error") {
		t.Fatal("form error should clear on resubmit")
	}
}
