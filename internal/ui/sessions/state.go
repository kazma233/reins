package sessions

import (
	"errors"
	"strings"

	"github.com/nsgo-dev/nsgo/core"

	"reins/internal/session"
	"reins/internal/ui/shared"
)

const (
	viewList   = "list"
	viewDetail = "detail"

	tabMessages = "messages"
	tabEvents   = "events"
)

type subagentPanelInfo struct {
	SessionID string
	Label     string
}

// State 在 app root scope 上持有会话工作区状态以跨模式切换保留；
// 所有控制器写入都发生在 engine goroutine，worker 结果经 cx.Post 回写。
type State struct {
	cx  *core.Scope
	api API

	sources        *core.Signal[[]session.SourceStatus]
	selectedSource *core.Signal[string]
	sessionQuery   *core.Signal[string]
	debouncedQuery *core.Signal[string]
	reverse        *core.Signal[bool]

	sessions    *core.Signal[[]session.SessionSummary]
	totalCount  *core.Signal[int]
	hasMore     *core.Signal[bool]
	selectedKey *core.Signal[string]
	overview    *core.Signal[*session.SessionOverview]
	view        *core.Signal[string]

	loadingSources  *core.Signal[bool]
	loadingSessions *core.Signal[bool]
	loadingMore     *core.Signal[bool]
	refreshing      *core.Signal[bool]
	loadingDetail   *core.Signal[bool]

	sourceError   *core.Signal[string]
	listError     *core.Signal[string]
	loadMoreError *core.Signal[string]
	detailError   *core.Signal[string]

	timelineTab            *core.Signal[string]
	timelineFilter         *core.Signal[string]
	deferredTimelineFilter *core.Signal[string]

	messages        *core.Signal[[]session.SessionMessage]
	messagesLoading *core.Signal[bool]
	messageError    *core.Signal[string]
	events          *core.Signal[[]session.SessionEvent]
	eventsLoading   *core.Signal[bool]
	eventError      *core.Signal[string]

	subagentPanel   *core.Signal[*subagentPanelInfo]
	subagentItems   *core.Signal[[]timelineItem]
	subagentLoading *core.Signal[bool]
	subagentError   *core.Signal[string]

	list *shared.PagedMachine[session.SessionSummary]

	active          bool
	started         bool
	listInterrupted bool

	messagesLoader *timelineLoader[session.SessionMessage]
	eventsLoader   *timelineLoader[session.SessionEvent]

	detailGuard   shared.Guard
	subagentGuard shared.Guard

	sourceElapsed *shared.LoadElapsed
	listElapsed   *shared.LoadElapsed
	detailElapsed *shared.LoadElapsed

	queryDebounce  *shared.Debouncer
	filterDebounce *shared.Debouncer

	listResetToken *core.Signal[int]

	listScrollY   float64
	detailScrollY float64

	timelineItems       *core.Memo[[]timelineItem]
	visibleMessageItems *core.Memo[[]timelineItem]
	displayMessages     *core.Memo[[]timelineItem]
	preparedEvents      *core.Memo[[]preparedEvent]
	filteredEvents      *core.Memo[[]preparedEvent]
}

func NewState(cx *core.Scope, svc *session.SessionService) *State {
	return NewStateWithAPI(cx, serviceAPI{svc: svc})
}

func NewStateWithAPI(cx *core.Scope, api API) *State {
	st := &State{cx: cx, api: api}
	cx.Run(func() {
		st.init()
	})
	return st
}

func newSliceSignal[T any](cx *core.Scope, initial []T) *core.Signal[[]T] {
	if initial == nil {
		initial = []T{}
	}
	return core.NewSignalFunc[[]T](cx, initial, nil)
}

func (st *State) init() {
	cx := st.cx
	st.sources = newSliceSignal(cx, []session.SourceStatus{})
	st.selectedSource = core.NewSignal(cx, allSources)
	st.sessionQuery = core.NewSignal(cx, "")
	st.debouncedQuery = core.NewSignal(cx, "")
	st.reverse = core.NewSignal(cx, false)

	st.sessions = newSliceSignal(cx, []session.SessionSummary{})
	st.totalCount = core.NewSignal(cx, 0)
	st.hasMore = core.NewSignal(cx, false)
	st.selectedKey = core.NewSignal(cx, "")
	st.overview = core.NewSignal[*session.SessionOverview](cx, nil)
	st.view = core.NewSignal(cx, viewList)

	st.loadingSources = core.NewSignal(cx, false)
	st.loadingSessions = core.NewSignal(cx, false)
	st.loadingMore = core.NewSignal(cx, false)
	st.refreshing = core.NewSignal(cx, false)
	st.loadingDetail = core.NewSignal(cx, false)

	st.sourceError = core.NewSignal(cx, "")
	st.listError = core.NewSignal(cx, "")
	st.loadMoreError = core.NewSignal(cx, "")
	st.detailError = core.NewSignal(cx, "")

	st.timelineTab = core.NewSignal(cx, tabMessages)
	st.timelineFilter = core.NewSignal(cx, "")
	st.deferredTimelineFilter = core.NewSignal(cx, "")

	st.messages = newSliceSignal(cx, []session.SessionMessage{})
	st.messagesLoading = core.NewSignal(cx, false)
	st.messageError = core.NewSignal(cx, "")
	st.events = newSliceSignal(cx, []session.SessionEvent{})
	st.eventsLoading = core.NewSignal(cx, false)
	st.eventError = core.NewSignal(cx, "")

	st.subagentPanel = core.NewSignal[*subagentPanelInfo](cx, nil)
	st.subagentItems = newSliceSignal(cx, []timelineItem{})
	st.subagentLoading = core.NewSignal(cx, false)
	st.subagentError = core.NewSignal(cx, "")

	st.listResetToken = core.NewSignal(cx, 0)

	st.sourceElapsed = shared.NewLoadElapsed(cx)
	st.listElapsed = shared.NewLoadElapsed(cx)
	st.detailElapsed = shared.NewLoadElapsed(cx)
	st.queryDebounce = shared.NewDebouncer(cx, sessionQueryDebounce)
	st.filterDebounce = shared.NewDebouncer(cx, timelineFilterDebounce)

	st.messagesLoader = newTimelineLoader[session.SessionMessage](
		func() (string, bool) { return st.detailKey() },
		"加载会话时间线失败。",
		func() {
			st.messages.Set(copySlice(st.messagesLoader.items))
			st.messagesLoading.Set(st.messagesLoader.loading)
			st.messageError.Set(st.messagesLoader.err)
		},
	)
	st.eventsLoader = newTimelineLoader[session.SessionEvent](
		func() (string, bool) { return st.detailKey() },
		"加载会话记录失败。",
		func() {
			st.events.Set(copySlice(st.eventsLoader.items))
			st.eventsLoading.Set(st.eventsLoader.loading)
			st.eventError.Set(st.eventsLoader.err)
		},
	)

	st.list = shared.NewPagedMachine(
		func() (string, bool) {
			if !st.active {
				return "", false
			}
			order := "asc"
			if st.reverse.GetUntracked() {
				order = "desc"
			}
			return st.selectedSource.GetUntracked() + "::" + st.debouncedQuery.GetUntracked() + "::" + order, true
		},
		st.fetchSessionPage,
		st.applySessionPage,
		st.onSessionPageError,
		func() bool { return len(st.sessions.GetUntracked()) == 0 },
		st.syncListSignals,
	)

	st.timelineItems = core.NewMemoFunc(cx, func() []timelineItem {
		return buildTimelineItems(st.messages.Get())
	}, nil)
	st.visibleMessageItems = core.NewMemoFunc(cx, func() []timelineItem {
		items := st.timelineItems.Get()
		filter := normalizeFilterValue(st.deferredTimelineFilter.Get())
		if filter == "" {
			return items
		}
		visible := make([]timelineItem, 0, len(items))
		for _, item := range items {
			if strings.Contains(itemSearchText(item), filter) {
				visible = append(visible, item)
			}
		}
		return visible
	}, nil)
	st.displayMessages = core.NewMemoFunc(cx, func() []timelineItem {
		visible := st.visibleMessageItems.Get()
		if normalizeFilterValue(st.deferredTimelineFilter.Get()) == "" {
			return groupProcessItems(visible)
		}
		return visible
	}, nil)
	st.preparedEvents = core.NewMemoFunc(cx, func() []preparedEvent {
		events := st.events.Get()
		prepared := make([]preparedEvent, len(events))
		for i := range events {
			prepared[i] = prepareTimelineEvent(events[i])
		}
		return prepared
	}, nil)
	st.filteredEvents = core.NewMemoFunc(cx, func() []preparedEvent {
		prepared := st.preparedEvents.Get()
		filter := normalizeFilterValue(st.deferredTimelineFilter.Get())
		if filter == "" {
			return prepared
		}
		out := make([]preparedEvent, 0, len(prepared))
		for _, event := range prepared {
			if strings.Contains(event.searchText, filter) {
				out = append(out, event)
			}
		}
		return out
	}, nil)

}

// Enter 在会话页真正挂载时调用：首次进入才探测来源，旧状态保留时不重复加载。
func (st *State) Enter() {
	if st.active {
		return
	}
	st.active = true
	if !st.started {
		st.started = true
		st.detectSources(true)
		return
	}
	if st.listInterrupted {
		st.listInterrupted = false
		st.reloadSessionList()
	}
}

// Leave 在会话页卸载时调用：作废在途列表请求，避免迟到结果写回根状态。
func (st *State) Leave() {
	if !st.active {
		return
	}
	st.active = false
	if st.list.Loading() || st.list.LoadingMore() || st.refreshing.GetUntracked() {
		st.listInterrupted = true
		st.list.Reset()
		st.refreshing.Set(false)
		st.loadMoreError.Set("")
	}
	st.list.Invalidate()
}

func copySlice[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	out := make([]T, len(items))
	copy(out, items)
	return out
}

func splitIdentityKey(key string) (string, string, bool) {
	source, id, ok := strings.Cut(key, ":")
	if !ok || source == "" || id == "" {
		return "", "", false
	}
	return source, id, true
}

func (st *State) detailKey() (string, bool) {
	overview := st.overview.GetUntracked()
	if overview == nil {
		return "", false
	}
	return sessionIdentityKey(overview.Summary.SourceApp, overview.Summary.SourceSessionID), true
}

// --- 来源探测 -----------------------------------------------------------------

func (st *State) retryDetectSources() {
	st.detectSources(false)
}

func (st *State) detectSources(reloadListAfter bool) {
	if st.loadingSources.GetUntracked() {
		return
	}
	st.loadingSources.Set(true)
	st.sourceError.Set("")
	st.sourceElapsed.SetActive(true)
	shared.RunWorkerValue(st.cx,
		func() ([]session.SourceStatus, error) { return st.api.DetectSources() },
		func(sources []session.SourceStatus, err error) {
			st.loadingSources.Set(false)
			st.sourceElapsed.SetActive(false)
			if err != nil {
				st.sourceError.Set(shared.ExtractErrorMessage(err, "加载来源失败。"))
			} else {
				st.sources.Set(copyStatuses(sources))
			}
			if reloadListAfter {
				if st.active {
					st.reloadSessionList()
				} else {
					st.listInterrupted = true
				}
			}
		},
	)
}

// --- 列表状态机 ---------------------------------------------------------------

func (st *State) syncListSignals() {
	st.loadingSessions.Set(st.list.Loading())
	st.listElapsed.SetActive(st.list.Loading())
	st.loadingMore.Set(st.list.LoadingMore())
	st.hasMore.Set(st.list.HasMore())
}

func (st *State) fetchSessionPage(offset int, mode shared.PagedMode, request *shared.PagedRequest[session.SessionSummary]) {
	source := st.selectedSource.GetUntracked()
	query := st.debouncedQuery.GetUntracked()
	reverse := st.reverse.GetUntracked()
	shared.RunWorkerValue(st.cx,
		func() (session.SessionPage, error) {
			return st.api.ListSessions(source, offset, sessionPageSize, query, reverse, false)
		},
		func(page session.SessionPage, err error) {
			if err != nil {
				request.Complete(shared.PagedResult[session.SessionSummary]{}, err)
				return
			}
			items := nonNilSummaries(page.Sessions)
			next := offset + len(items)
			if page.NextOffset != nil {
				next = *page.NextOffset
			}
			total := page.TotalCount
			if total == 0 && len(items) > 0 {
				total = len(items)
			}
			request.Complete(shared.PagedResult[session.SessionSummary]{
				Items:      items,
				NextOffset: &next,
				HasMore:    page.HasMore,
				TotalCount: total,
				HasTotal:   true,
			}, nil)
		},
	)
}

func (st *State) applySessionPage(result shared.PagedResult[session.SessionSummary], mode shared.PagedMode) {
	items := nonNilSummaries(result.Items)
	if mode == shared.PagedReplace {
		st.sessions.Set(copySlice(items))
		st.resetListScroll()
	} else {
		st.sessions.Set(appendSessionSummaries(st.sessions.GetUntracked(), items))
	}
	total := len(items)
	if result.HasTotal {
		total = result.TotalCount
	}
	st.totalCount.Set(total)
}

func (st *State) onSessionPageError(err error, mode shared.PagedMode) {
	if mode == shared.PagedReplace {
		st.listError.Set(shared.ExtractErrorMessage(err, "加载会话列表失败。"))
	} else {
		st.loadMoreError.Set(shared.ExtractErrorMessage(err, "加载更多会话失败。"))
	}
}

func (st *State) reloadSessionList() {
	st.listError.Set("")
	st.loadMoreError.Set("")
	st.list.Replace()
}

func (st *State) resetListScroll() {
	st.listScrollY = 0
	st.listResetToken.Set(st.listResetToken.GetUntracked() + 1)
}

func (st *State) OnListScroll(y float64) {
	if y < 0 {
		y = 0
	}
	st.listScrollY = y
}

func (st *State) OnDetailScroll(y float64) {
	if y < 0 {
		y = 0
	}
	st.detailScrollY = y
}

func (st *State) setQuery(value string) {
	st.sessionQuery.Set(value)
	st.queryDebounce.Schedule(func() {
		latest := st.sessionQuery.GetUntracked()
		if latest == st.debouncedQuery.GetUntracked() {
			return
		}
		st.debouncedQuery.Set(latest)
		st.reloadSessionList()
	})
}

func (st *State) toggleReverse() {
	st.reverse.Set(!st.reverse.GetUntracked())
	st.reloadSessionList()
}

func (st *State) selectSource(next string) {
	if st.selectedSource.GetUntracked() == next {
		return
	}
	st.switchSource(next)
}

func (st *State) switchSource(next string) {
	st.selectedSource.Set(next)
	st.sessions.Set([]session.SessionSummary{})
	st.selectedKey.Set("")
	st.detailGuard.Invalidate()
	st.loadingDetail.Set(false)
	st.detailError.Set("")
	st.detailElapsed.SetActive(false)
	if st.overview.GetUntracked() != nil {
		st.overview.Set(nil)
	}
	st.resetDetailUi()
	st.reloadSessionList()
}

func (st *State) autoLoadMore() {
	if !st.list.CanLoadMore() || st.loadMoreError.GetUntracked() != "" {
		return
	}
	st.list.LoadMore()
}

func (st *State) retryLoadMore() {
	if !st.list.CanLoadMore() {
		return
	}
	st.loadMoreError.Set("")
	st.list.LoadMore()
}

func (st *State) handleRefresh() {
	if st.loadingSources.GetUntracked() || st.list.Loading() || st.list.LoadingMore() || st.refreshing.GetUntracked() {
		return
	}
	request := st.list.Takeover()
	st.refreshing.Set(true)
	request.Begin()
	st.listError.Set("")
	st.loadMoreError.Set("")
	st.loadDetail()

	source := st.selectedSource.GetUntracked()
	query := st.debouncedQuery.GetUntracked()
	reverse := st.reverse.GetUntracked()
	shared.RunWorkerValue(st.cx,
		func() (session.SessionRefreshResult, error) {
			return st.api.RefreshSessions(source, 0, sessionPageSize, query, reverse)
		},
		func(result session.SessionRefreshResult, err error) {
			if request.IsStale() {
				st.refreshing.Set(false)
				return
			}
			if err != nil {
				st.listError.Set(shared.ExtractErrorMessage(err, "刷新会话失败。"))
				request.Settle()
				st.refreshing.Set(false)
				return
			}
			st.sources.Set(copyStatuses(result.Sources))
			nextSelection := allSources
			if result.SelectedSource != nil {
				nextSelection = string(*result.SelectedSource)
			}
			if nextSelection != st.selectedSource.GetUntracked() {
				st.switchSource(nextSelection)
				st.refreshing.Set(false)
				return
			}
			page := result.Page
			items := nonNilSummaries(page.Sessions)
			next := len(items)
			if page.NextOffset != nil {
				next = *page.NextOffset
			}
			total := page.TotalCount
			if total == 0 && len(items) > 0 {
				total = len(items)
			}
			request.Commit(shared.PagedResult[session.SessionSummary]{
				Items:      items,
				NextOffset: &next,
				HasMore:    page.HasMore,
				TotalCount: total,
				HasTotal:   true,
			})
			request.Settle()
			st.refreshing.Set(false)
		},
	)
}

// --- 详情与时间线 -------------------------------------------------------------

func (st *State) openSession(key string) {
	if key == "" {
		return
	}
	current := st.selectedKey.GetUntracked()
	if current == key && st.overview.GetUntracked() != nil {
		st.view.Set(viewDetail)
		return
	}
	st.selectedKey.Set(key)
	st.detailScrollY = 0
	st.timelineTab.Set(tabMessages)
	st.resetFilterState()
	st.closeSubagentDialog()
	st.loadDetail()
	st.view.Set(viewDetail)
}

func (st *State) backToList() {
	st.view.Set(viewList)
}

func (st *State) retryLoadDetail() {
	st.loadDetail()
}

func (st *State) applyOverview(next *session.SessionOverview, loadTimelines bool) {
	if st.overview.GetUntracked() == next {
		return
	}
	st.overview.Set(next)
	st.onOverviewChanged(loadTimelines)
}

func (st *State) onOverviewChanged(loadTimelines bool) {
	st.resetFilterState()
	st.closeSubagentDialog()
	st.messagesLoader.reset()
	st.eventsLoader.reset()
	if loadTimelines {
		if _, ok := st.detailKey(); ok {
			st.loadTimelines()
		}
	}
}

func (st *State) resetDetailUi() {
	st.resetFilterState()
	st.closeSubagentDialog()
	st.messagesLoader.reset()
	st.eventsLoader.reset()
}

func (st *State) resetFilterState() {
	st.filterDebounce.Cancel()
	st.timelineFilter.Set("")
	st.deferredTimelineFilter.Set("")
}

func (st *State) loadDetail() {
	st.detailGuard.Invalidate()
	st.loadingDetail.Set(false)
	st.detailError.Set("")
	st.detailElapsed.SetActive(false)

	summary := resolveSelectedSummary(st.sessions.GetUntracked(), st.overview.GetUntracked(), st.selectedKey.GetUntracked())
	selectedKey := st.selectedKey.GetUntracked()
	selectedSource := st.selectedSource.GetUntracked()
	if selectedKey == "" || !canLoadDetail(summary, selectedSource) {
		if st.overview.GetUntracked() != nil {
			st.overview.Set(nil)
			st.resetDetailUi()
		}
		return
	}
	placeholder := placeholderOverview(*summary)
	// 占位 overview 渲染时立刻清过滤/弹窗/时间线状态，但真正时间线取数等正式 overview 到达后再发。
	st.applyOverview(&placeholder, false)
	st.loadingDetail.Set(true)
	st.detailElapsed.SetActive(true)
	seq := st.detailGuard.Next()
	sourceApp := string(summary.SourceApp)
	sessionID := summary.SourceSessionID
	shared.RunWorkerValue(st.cx,
		func() (session.SessionOverview, error) {
			return st.api.GetSessionOverview(sourceApp, sessionID)
		},
		func(overview session.SessionOverview, err error) {
			if !st.detailGuard.Is(seq) {
				return
			}
			st.loadingDetail.Set(false)
			st.detailElapsed.SetActive(false)
			if err != nil {
				st.detailError.Set(shared.ExtractErrorMessage(err, "加载会话详情失败。"))
				return
			}
			st.applyOverview(&overview, true)
		},
	)
}

func (st *State) loadTimelines() {
	st.messagesLoader.load(func(key string, request *timelineRequest[session.SessionMessage]) {
		sourceApp, sessionID, ok := splitIdentityKey(key)
		if !ok {
			request.Complete(nil, errors.New("时间线加载缺少会话详情。"))
			return
		}
		shared.RunWorkerValue(st.cx,
			func() ([]session.SessionMessage, error) {
				return st.api.GetSessionMessages(sourceApp, sessionID)
			},
			func(messages []session.SessionMessage, err error) {
				request.Complete(messages, err)
			},
		)
	})
	st.eventsLoader.load(func(key string, request *timelineRequest[session.SessionEvent]) {
		sourceApp, sessionID, ok := splitIdentityKey(key)
		if !ok {
			request.Complete(nil, errors.New("记录加载缺少会话详情。"))
			return
		}
		shared.RunWorkerValue(st.cx,
			func() ([]session.SessionEvent, error) {
				return st.api.GetSessionEvents(sourceApp, sessionID)
			},
			func(events []session.SessionEvent, err error) {
				request.Complete(events, err)
			},
		)
	})
}

func (st *State) setTimelineTab(tab string) {
	if tab != tabMessages && tab != tabEvents {
		return
	}
	st.timelineTab.Set(tab)
}

func (st *State) setTimelineFilter(value string) {
	st.timelineFilter.Set(value)
	st.filterDebounce.Schedule(func() {
		st.deferredTimelineFilter.Set(st.timelineFilter.GetUntracked())
	})
}

func (st *State) openSubagentForSession(sessionID string) {
	overview := st.overview.GetUntracked()
	if overview == nil {
		return
	}
	label := ""
	found := false
	for _, agent := range overview.Agents {
		if agent.SessionID == sessionID {
			label = agent.Label
			found = true
			break
		}
	}
	if !found {
		label = agentLabel(sessionID, nonRootAgents(overview.Agents))
	}
	st.openSubagentDialog(sessionID, label)
}

func (st *State) openSubagentDialog(sessionID, label string) {
	overview := st.overview.GetUntracked()
	if overview == nil {
		return
	}
	seq := st.subagentGuard.Next()
	st.subagentPanel.Set(&subagentPanelInfo{SessionID: sessionID, Label: label})
	st.subagentItems.Set([]timelineItem{})
	st.subagentError.Set("")
	st.subagentLoading.Set(true)
	sourceApp := string(overview.Summary.SourceApp)
	rootID := overview.Summary.SourceSessionID
	shared.RunWorkerValue(st.cx,
		func() ([]session.SessionMessage, error) {
			return st.api.GetSessionAgentMessages(sourceApp, rootID, sessionID)
		},
		func(messages []session.SessionMessage, err error) {
			if !st.subagentGuard.Is(seq) || st.subagentPanel.GetUntracked() == nil {
				return
			}
			if err != nil {
				st.subagentLoading.Set(false)
				st.subagentError.Set(shared.ExtractErrorMessage(err, "加载子代理内容失败。"))
				return
			}
			items := []timelineItem{}
			for _, item := range buildTimelineItems(messages) {
				if item.Kind == kindSubagentGroup {
					items = item.Items
					break
				}
			}
			if items == nil {
				items = []timelineItem{}
			}
			st.subagentItems.Set(items)
			st.subagentLoading.Set(false)
		},
	)
}

func (st *State) closeSubagentDialog() {
	st.subagentGuard.Invalidate()
	st.subagentPanel.Set(nil)
	st.subagentItems.Set([]timelineItem{})
	st.subagentLoading.Set(false)
	st.subagentError.Set("")
}
