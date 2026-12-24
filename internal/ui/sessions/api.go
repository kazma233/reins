package sessions

import (
	"errors"

	"reins/internal/session"
)

var errNoSessionService = errors.New("会话服务未初始化")

// API 是界面调用的 session 域入口面；抽成接口便于测试用确定性夹具替换真实域。
type API interface {
	DetectSources() ([]session.SourceStatus, error)
	ListSessions(sourceApp string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error)
	RefreshSessions(sourceApp string, offset, limit int, query string, reverse bool) (session.SessionRefreshResult, error)
	GetSessionOverview(sourceApp, sourceSessionID string) (session.SessionOverview, error)
	GetSessionMessages(sourceApp, sourceSessionID string) ([]session.SessionMessage, error)
	GetSessionEvents(sourceApp, sourceSessionID string) ([]session.SessionEvent, error)
	GetSessionAgentMessages(sourceApp, sourceSessionID, agentSessionID string) ([]session.SessionMessage, error)
}

type serviceAPI struct{ svc *session.SessionService }

func (a serviceAPI) DetectSources() ([]session.SourceStatus, error) {
	if a.svc == nil {
		return nil, errNoSessionService
	}
	return a.svc.DetectSources()
}

func (a serviceAPI) ListSessions(sourceApp string, offset, limit int, query string, reverse, refresh bool) (session.SessionPage, error) {
	if a.svc == nil {
		return session.SessionPage{}, errNoSessionService
	}
	return a.svc.ListSessions(sourceApp, &offset, &limit, &query, &reverse, &refresh)
}

func (a serviceAPI) RefreshSessions(sourceApp string, offset, limit int, query string, reverse bool) (session.SessionRefreshResult, error) {
	if a.svc == nil {
		return session.SessionRefreshResult{}, errNoSessionService
	}
	return a.svc.RefreshSessions(sourceApp, &offset, &limit, &query, &reverse)
}

func (a serviceAPI) GetSessionOverview(sourceApp, sourceSessionID string) (session.SessionOverview, error) {
	if a.svc == nil {
		return session.SessionOverview{}, errNoSessionService
	}
	return a.svc.GetSessionOverview(sourceApp, sourceSessionID)
}

func (a serviceAPI) GetSessionMessages(sourceApp, sourceSessionID string) ([]session.SessionMessage, error) {
	if a.svc == nil {
		return nil, errNoSessionService
	}
	return a.svc.GetSessionMessages(sourceApp, sourceSessionID)
}

func (a serviceAPI) GetSessionEvents(sourceApp, sourceSessionID string) ([]session.SessionEvent, error) {
	if a.svc == nil {
		return nil, errNoSessionService
	}
	return a.svc.GetSessionEvents(sourceApp, sourceSessionID)
}

func (a serviceAPI) GetSessionAgentMessages(sourceApp, sourceSessionID, agentSessionID string) ([]session.SessionMessage, error) {
	if a.svc == nil {
		return nil, errNoSessionService
	}
	return a.svc.GetSessionAgentMessages(sourceApp, sourceSessionID, agentSessionID)
}
