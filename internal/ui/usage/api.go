package usage

import (
	"errors"

	"github.com/nsgo-dev/nsgo/core"

	"reins/internal/session"
)

// API 是用量页访问业务域的唯一入口：测试通过 NewViewWithAPI 注入 fake，
// 生产经下方 session 适配器调用。
type API interface {
	GetUsageStats() (session.UsageStats, error)
}

type sessionAPI struct {
	svc *session.SessionService
}

func (a sessionAPI) GetUsageStats() (session.UsageStats, error) {
	if a.svc == nil {
		return session.UsageStats{}, errors.New("")
	}
	return a.svc.GetUsageStats()
}

type emptyAPI struct{}

func (emptyAPI) GetUsageStats() (session.UsageStats, error) {
	return session.UsageStats{}, errors.New("")
}

// View 通过会话域服务渲染用量页，供应用壳调用。
func View(cx *core.Scope, svc *session.SessionService, prefs *Prefs) core.Node {
	return NewViewWithAPI(cx, sessionAPI{svc}, prefs)
}

// NewViewWithAPI 允许调用方显式传入 API 实现（测试 fake 或替代入口）。
func NewViewWithAPI(cx *core.Scope, api API, prefs *Prefs) core.Node {
	if api == nil {
		api = emptyAPI{}
	}
	page := newUsagePage(cx, api, normalizePrefs(prefs))
	node := page.render()
	page.loadUsageStats()
	return node
}
