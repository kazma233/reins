package providers

import (
	domain "reins/internal/providers"
	"reins/internal/ui/shared"

	"github.com/nsgo-dev/nsgo/core"
)

// API 是界面层唯一域调用面；测试用 fake 替换，避免触碰 providers.yaml 或网络。
type API interface {
	GetProvidersState() (*domain.ProvidersState, error)
	GetProviderAppState(app string, profile string) (*domain.ProviderAppState, error)
	UpsertProvider(input domain.ProviderUpsertInput) (string, error)
	DeleteProvider(providerID string) (domain.ProviderMutationResult, error)
	FetchProviderModelsDirect(protocol string, baseURL string, apiKey string) (*domain.FetchedModelsResult, error)
	FetchModelsdevCatalog(providerID string, modelID string, forceRefresh *bool) (*domain.ModelsDevMatchResult, error)
	PreviewProviderApply(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error)
	ApplyProviderToApp(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error)
	RemoveProviderFromApp(providerID string, app string, profile string) (domain.ProviderMutationResult, error)
	RemoveExternalEntry(app string, profile string, entryKey string) (domain.ProviderMutationResult, error)
}

type serviceAPI struct {
	svc *domain.ProvidersService
}

func (s *serviceAPI) GetProvidersState() (*domain.ProvidersState, error) {
	return s.svc.GetProvidersState()
}

func (s *serviceAPI) GetProviderAppState(app string, profile string) (*domain.ProviderAppState, error) {
	return s.svc.GetProviderAppState(app, profile)
}

func (s *serviceAPI) UpsertProvider(input domain.ProviderUpsertInput) (string, error) {
	return s.svc.UpsertProvider(input)
}

func (s *serviceAPI) DeleteProvider(providerID string) (domain.ProviderMutationResult, error) {
	return s.svc.DeleteProvider(providerID)
}

func (s *serviceAPI) FetchProviderModelsDirect(protocol string, baseURL string, apiKey string) (*domain.FetchedModelsResult, error) {
	return s.svc.FetchProviderModelsDirect(protocol, baseURL, apiKey)
}

func (s *serviceAPI) FetchModelsdevCatalog(providerID string, modelID string, forceRefresh *bool) (*domain.ModelsDevMatchResult, error) {
	return s.svc.FetchModelsdevCatalog(providerID, modelID, forceRefresh)
}

func (s *serviceAPI) PreviewProviderApply(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
	return s.svc.PreviewProviderApply(input)
}

func (s *serviceAPI) ApplyProviderToApp(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error) {
	return s.svc.ApplyProviderToApp(input)
}

func (s *serviceAPI) RemoveProviderFromApp(providerID string, app string, profile string) (domain.ProviderMutationResult, error) {
	return s.svc.RemoveProviderFromApp(providerID, app, profile)
}

func (s *serviceAPI) RemoveExternalEntry(app string, profile string, entryKey string) (domain.ProviderMutationResult, error) {
	return s.svc.RemoveExternalEntry(app, profile, entryKey)
}

// View 在进入模型配置模式时创建一次；页面状态与子弹窗随该 scope 生命周期。
func View(cx *core.Scope, svc *domain.ProvidersService, notifier *shared.Notifier) core.Node {
	return NewViewWithAPI(cx, &serviceAPI{svc: svc}, notifier)
}

// NewViewWithAPI 构造带注入 API 的页面，供 nsgotest/控制器测试使用。
func NewViewWithAPI(cx *core.Scope, api API, notifier *shared.Notifier) core.Node {
	ws := newWorkspace(cx, api, notifier)
	// 初始加载等首帧提交后再发起，让「读取中…」先挂载。
	cx.Post(func() {
		ws.reloadProvidersState()
	})
	return ws.render(cx)
}
