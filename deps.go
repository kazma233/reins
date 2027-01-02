package main

import (
	"net/http"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/systemproxy"

	"reins/internal/providers"
	"reins/internal/session"
	domainws "reins/internal/workspace"
)

// Deps carries the process domain services injected into the root view.
type Deps struct {
	Sessions  *session.SessionService
	Workspace *domainws.WorkspaceService
	Providers *providers.ProvidersService
	// ClearCaches overrides ClearSessionCaches in tests; production leaves nil.
	ClearCaches func() error
}

// DefaultDeps 在 cx 上构建进程级域服务；工作区 picker 端口随之绑定 cx，
// 所以生产路径传入的是主视图 scope 而不是 app scope（原因见 App）。
func DefaultDeps(cx *core.Scope) *Deps {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// 系统代理跟随 macOS/Windows/Linux 系统设置；环境变量在桌面端优先（见 NSGo systemproxy）。
	transport.Proxy = systemproxy.ForRequest
	return &Deps{
		Sessions: session.NewSessionService(session.NewSessionIndexState()),
		Workspace: domainws.NewWorkspaceService(
			domainws.NewWorkspaceConfigStore(),
			&domainws.SkillDiscoveryState{},
			NewDialogPort(cx),
		),
		Providers: providers.NewProvidersService(providers.NewProviderConfigStore()).
			WithHTTPClient(&http.Client{Transport: transport}),
	}
}
