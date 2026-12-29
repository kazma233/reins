package providers

import (
	"errors"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/agents"
	domain "reins/internal/providers"
	"reins/internal/ui/shared"
)

type controllerEvent struct {
	phase        string
	running      bool
	loadingState bool
	result       string
	message      string
	configPath   string
	codexConfig  bool
	grokConfig   bool
	grokAppError string
	errorMsg     string
}

func startControllerApp(t *testing.T, api *fakeAPI) (*nsgotest.App, *workspace) {
	t.Helper()
	ready := make(chan *workspace, 1)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		notifier := shared.NewNotifier(cx)
		ws := newWorkspace(cx, api, notifier)
		ready <- ws
		cx.Post(func() { ws.reloadProvidersState() })
		return withTestNotifier(notifier, ws.render(cx))
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop), nsgotest.Environment(defaultTestEnv()))
	ws := <-ready
	app.WaitFor("id:provider-card-p1", time.Second)
	return app, ws
}

func controllerInitialState() *domain.ProvidersState {
	return &domain.ProvidersState{
		ConfigPath: "initial.yaml",
		Providers:  []domain.ProviderView{{ID: "p1", Label: "P1", Protocol: domain.ProtocolOpenaiResponses, BaseURL: "https://p1.test/v1", Models: []domain.ProviderModelView{}}},
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) { s.Additive = false; s.ConfigExists = false }),
			makeAppState(agents.ProviderGrokbuild, func(s *domain.ProviderAppState) { s.ConfigExists = false }),
		},
	}
}

func engineRead(t *testing.T, app *nsgotest.App, fn func() controllerEvent) controllerEvent {
	t.Helper()
	ch := make(chan controllerEvent, 1)
	app.Post(func() { ch <- fn() })
	var out controllerEvent
	app.WaitUntil(time.Second, func() bool {
		select {
		case out = <-ch:
			return true
		default:
			return false
		}
	})
	return out
}

func waitEngine(t *testing.T, app *nsgotest.App, ws *workspace, cond func() bool) {
	t.Helper()
	for range 100 {
		ch := make(chan bool, 1)
		app.Post(func() { ch <- cond() })
		var ok bool
		app.WaitUntil(time.Second, func() bool {
			select {
			case ok = <-ch:
				return true
			default:
				return false
			}
		})
		if ok {
			return
		}
		app.Settle()
	}
	t.Fatal("condition on engine did not become true")
}

func waitRecv[T any](t *testing.T, app *nsgotest.App, ch <-chan T) T {
	t.Helper()
	var out T
	app.WaitUntil(time.Second, func() bool {
		select {
		case out = <-ch:
			return true
		default:
			return false
		}
	})
	return out
}

func snapshotEvent(ws *workspace, phase string) controllerEvent {
	ev := controllerEvent{phase: phase, running: ws.runningAction.GetUntracked(), loadingState: ws.loadingState.GetUntracked()}
	ev.errorMsg = ws.errorMsg.GetUntracked()
	ev.grokAppError = ws.appErrors.GetUntracked()[targetOfApp(agents.ProviderGrokbuild)]
	if state := ws.state.GetUntracked(); state != nil {
		ev.configPath = state.ConfigPath
		if appState := findAppState(state, agents.ProviderCodex, ""); appState != nil {
			ev.codexConfig = appState.ConfigExists
		}
		if appState := findAppState(state, agents.ProviderGrokbuild, ""); appState != nil {
			ev.grokConfig = appState.ConfigExists
		}
	}
	return ev
}

func TestPROV19ActionWrapperReloadAppOnlySingleCard(t *testing.T) {
	state := controllerInitialState()
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	refreshed := makeAppState(agents.ProviderGrokbuild, func(s *domain.ProviderAppState) { s.ConfigExists = true })
	appStateCalls := make(chan string, 2)
	api.getAppStateFn = func(app, profile string) (*domain.ProviderAppState, error) {
		appStateCalls <- app
		cp := refreshed
		return &cp, nil
	}
	app, ws := startControllerApp(t, api)
	events := make(chan controllerEvent, 4)
	app.Post(func() {
		runProvidersAction(ws, actionOptions[string]{
			Action:       func() (string, error) { return "payload", nil },
			ReloadTarget: targetOfApp(agents.ProviderGrokbuild),
			OnSuccess: func(result string) {
				ev := snapshotEvent(ws, "success")
				ev.result = result
				events <- ev
				ws.cx.Post(func() { events <- snapshotEvent(ws, "after") })
			},
		})
		events <- snapshotEvent(ws, "start")
	})
	start := waitRecv(t, app, events)
	success := waitRecv(t, app, events)
	after := waitRecv(t, app, events)
	if !start.running || start.loadingState {
		t.Fatalf("start = %+v", start)
	}
	if success.result != "payload" || !success.running || !success.grokConfig || success.codexConfig || success.grokAppError != "" || success.loadingState {
		t.Fatalf("success state = %+v", success)
	}
	if after.running {
		t.Fatalf("runningAction should reset: %+v", after)
	}
	if got := waitRecv(t, app, appStateCalls); got != "grokbuild" {
		t.Fatalf("reloaded app = %q", got)
	}
	calls := api.Calls()
	getStateCount := 0
	for _, call := range calls {
		if call == "GetProvidersState" {
			getStateCount++
		}
	}
	if getStateCount != 1 {
		t.Fatalf("reloadApp must not reload whole page: %v", calls)
	}
	if got := engineRead(t, app, func() controllerEvent { return snapshotEvent(ws, "final") }); got.running || got.loadingState {
		t.Fatalf("final state = %+v", got)
	}
}

func TestPROV19ActionWrapperReloadAppFailureKeepsOldCardAndStillCallsOnSuccess(t *testing.T) {
	state := controllerInitialState()
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	api.getAppStateFn = func(app, profile string) (*domain.ProviderAppState, error) { return nil, errors.New("boom") }
	app, ws := startControllerApp(t, api)
	events := make(chan controllerEvent, 4)
	app.Post(func() {
		runProvidersAction(ws, actionOptions[string]{
			Action:       func() (string, error) { return "ok", nil },
			ReloadTarget: targetOfApp(agents.ProviderGrokbuild),
			OnSuccess: func(result string) {
				ev := snapshotEvent(ws, "success")
				ev.result = result
				events <- ev
				ws.cx.Post(func() { events <- snapshotEvent(ws, "after") })
			},
		})
	})
	success := waitRecv(t, app, events)
	after := waitRecv(t, app, events)
	if success.grokAppError != "boom" || success.grokConfig || success.codexConfig || success.result != "ok" || !success.running {
		t.Fatalf("failed refresh snapshot = %+v", success)
	}
	if after.running {
		t.Fatalf("after = %+v", after)
	}
	// 旧卡片仍在页面上。
	app.Find("id:provider-card-p1")
}

func TestPROV19ActionWrapperReloadWholeStateBeforeOnSuccess(t *testing.T) {
	state := controllerInitialState()
	nextState := *state
	nextState.ConfigPath = "next.yaml"
	api := &fakeAPI{}
	stateCalls := 0
	api.getStateFn = func() (*domain.ProvidersState, error) {
		stateCalls++
		if stateCalls == 1 {
			return state, nil
		}
		return &nextState, nil
	}
	appStateCalled := false
	api.getAppStateFn = func(app, profile string) (*domain.ProviderAppState, error) {
		appStateCalled = true
		return nil, nil
	}
	app, ws := startControllerApp(t, api)
	events := make(chan controllerEvent, 4)
	app.Post(func() {
		runProvidersAction(ws, actionOptions[string]{
			Action: func() (string, error) { return "payload", nil },
			Reload: true,
			OnSuccess: func(result string) {
				ev := snapshotEvent(ws, "success")
				ev.result = result
				events <- ev
				ws.cx.Post(func() { events <- snapshotEvent(ws, "after") })
			},
		})
	})
	success := waitRecv(t, app, events)
	after := waitRecv(t, app, events)
	if success.configPath != "next.yaml" || success.result != "payload" || !success.running || success.loadingState || success.errorMsg != "" {
		t.Fatalf("reload success snapshot = %+v", success)
	}
	if after.running {
		t.Fatalf("after = %+v", after)
	}
	if appStateCalled {
		t.Fatal("reload full state must not call single app refresh")
	}
	if got := stateCalls; got != 2 {
		t.Fatalf("GetProvidersState calls = %d", got)
	}
}

func TestPROV19ActionWrapperReloadFailureStillCallsOnSuccessAndNoReloadDeclaration(t *testing.T) {
	state := controllerInitialState()
	api := &fakeAPI{}
	stateCalls := 0
	api.getStateFn = func() (*domain.ProvidersState, error) {
		stateCalls++
		if stateCalls == 1 {
			return state, nil
		}
		return nil, errors.New("读取炸了")
	}
	app, ws := startControllerApp(t, api)
	events := make(chan controllerEvent, 4)
	app.Post(func() {
		runProvidersAction(ws, actionOptions[string]{
			Action: func() (string, error) { return "ok", nil },
			Reload: true,
			OnSuccess: func(result string) {
				ev := snapshotEvent(ws, "success")
				ev.result = result
				events <- ev
				ws.cx.Post(func() { events <- snapshotEvent(ws, "after") })
			},
		})
	})
	success := waitRecv(t, app, events)
	after := waitRecv(t, app, events)
	if success.errorMsg != "读取炸了" || success.configPath != "initial.yaml" || success.result != "ok" || !success.running {
		t.Fatalf("reload failure snapshot = %+v", success)
	}
	if after.running {
		t.Fatalf("after = %+v", after)
	}

	// 不声明刷新：不请求任何状态接口，仍调用 onSuccess。
	beforeCalls := len(api.Calls())
	sawSuccess := make(chan bool, 1)
	app.Post(func() {
		runProvidersAction(ws, actionOptions[string]{
			Action: func() (string, error) { return "done", nil },
			OnSuccess: func(result string) {
				sawSuccess <- result == "done"
			},
		})
	})
	if ok := waitRecv(t, app, sawSuccess); !ok {
		t.Fatal("onSuccess did not receive result")
	}
	app.Settle()
	if got := len(api.Calls()); got != beforeCalls {
		t.Fatalf("unexpected refresh calls: before=%d after=%d calls=%v", beforeCalls, got, api.Calls())
	}
	waitEngine(t, app, ws, func() bool { return !ws.runningAction.GetUntracked() })
}

func TestPROV19ActionWrapperErrorHandling(t *testing.T) {
	state := controllerInitialState()
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	app, ws := startControllerApp(t, api)
	baseCalls := len(api.Calls())

	events := make(chan controllerEvent, 4)
	successCalled := false
	app.Post(func() {
		runProvidersAction(ws, actionOptions[string]{
			Action: func() (string, error) { return "", errors.New("保存接口拒绝") },
			Error:  "保存失败。",
			OnError: func(message string) {
				events <- controllerEvent{phase: "error", message: message}
				ws.cx.Post(func() { events <- snapshotEvent(ws, "after") })
			},
			OnSuccess: func(string) { successCalled = true },
			Reload:    true,
		})
		events <- snapshotEvent(ws, "start")
	})
	start := waitRecv(t, app, events)
	errEv := waitRecv(t, app, events)
	after := waitRecv(t, app, events)
	if !start.running || errEv.message != "保存接口拒绝" || after.running {
		t.Fatalf("error handling events: start=%+v err=%+v after=%+v", start, errEv, after)
	}
	if successCalled {
		t.Fatal("onSuccess must be skipped on action error")
	}
	if got := len(api.Calls()); got != baseCalls {
		t.Fatalf("refresh must be skipped on error: %v", api.Calls())
	}

	// 空错误消息使用回退文案。
	fallback := make(chan string, 1)
	app.Post(func() {
		runProvidersAction(ws, actionOptions[string]{
			Action: func() (string, error) { return "", errors.New("") },
			Error:  "保存失败。",
			OnError: func(message string) {
				fallback <- message
			},
		})
	})
	if got := waitRecv(t, app, fallback); got != "保存失败。" {
		t.Fatalf("fallback message = %q", got)
	}
	waitEngine(t, app, ws, func() bool { return !ws.runningAction.GetUntracked() })

	// 没有 onError 时静默吞掉、不产生界面副作用、仍复位 runningAction。
	silentDone := make(chan struct{})
	app.Post(func() {
		runProvidersAction(ws, actionOptions[string]{
			Action: func() (string, error) {
				defer close(silentDone)
				return "", errors.New("boom")
			},
		})
	})
	waitRecv(t, app, silentDone)
	waitEngine(t, app, ws, func() bool { return !ws.runningAction.GetUntracked() })
	if got := engineRead(t, app, func() controllerEvent { return snapshotEvent(ws, "silent") }); got.errorMsg != "" || got.loadingState || got.running {
		t.Fatalf("silent error side effects = %+v", got)
	}
}

func TestPROV19StateControllerSingleCardReloadAndLoading(t *testing.T) {
	state := controllerInitialState()
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	api.getAppStateFn = func(app, profile string) (*domain.ProviderAppState, error) {
		return nil, errors.New("单卡刷新炸了")
	}
	app, ws := startControllerApp(t, api)
	// reloadProviderAppState 独立刷新：不切整页 loading、失败落 appErrors、保留旧卡片。
	done := make(chan controllerEvent, 1)
	app.Post(func() {
		ws.reloadProviderTargetStateAsync(targetOfApp(agents.ProviderCodex), func() {
			ev := snapshotEvent(ws, "done")
			ev.grokAppError = ws.appErrors.GetUntracked()[targetOfApp(agents.ProviderCodex)]
			done <- ev
		})
	})
	ev := waitRecv(t, app, done)
	if ev.loadingState || ev.running || ev.codexConfig || ev.grokAppError != "单卡刷新炸了" || ev.errorMsg != "" {
		t.Fatalf("single card failure = %+v", ev)
	}
	// 整页加载/重试：loading 置位复位，成功清 error；整页成功也清 error。
	api.getStateFn = func() (*domain.ProvidersState, error) {
		return nil, errors.New("整页炸了")
	}
	loaded := make(chan controllerEvent, 1)
	app.Post(func() {
		ws.retryProvidersState()
		ev := snapshotEvent(ws, "loading")
		loaded <- ev
	})
	start := waitRecv(t, app, loaded)
	if !start.loadingState || start.errorMsg != "" {
		t.Fatalf("retry should clear old error and set loading: %+v", start)
	}
	waitEngine(t, app, ws, func() bool { return !ws.loadingState.GetUntracked() })
	afterErr := engineRead(t, app, func() controllerEvent { return snapshotEvent(ws, "error") })
	if afterErr.errorMsg != "整页炸了" || afterErr.loadingState || afterErr.configPath != "initial.yaml" {
		t.Fatalf("full reload failure = %+v", afterErr)
	}
	// 重试成功清旧错误并更新 state。
	api.getStateFn = func() (*domain.ProvidersState, error) {
		next := *state
		next.ConfigPath = "recovered.yaml"
		return &next, nil
	}
	done2 := make(chan controllerEvent, 1)
	app.Post(func() {
		ws.retryProvidersState()
		ws.cx.Post(func() { done2 <- snapshotEvent(ws, "queued") })
	})
	waitRecv(t, app, done2)
	waitEngine(t, app, ws, func() bool { return !ws.loadingState.GetUntracked() })
	recovered := engineRead(t, app, func() controllerEvent { return snapshotEvent(ws, "recovered") })
	if recovered.errorMsg != "" || recovered.configPath != "recovered.yaml" || recovered.loadingState {
		t.Fatalf("recovered = %+v", recovered)
	}
	// 单卡成功刷新清 appErrors 并 patch 对应卡片，不进入整页 loading。
	api.getAppStateFn = func(app, profile string) (*domain.ProviderAppState, error) {
		cp := makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) { s.Additive = false; s.ConfigExists = true })
		return &cp, nil
	}
	done3 := make(chan controllerEvent, 1)
	app.Post(func() {
		during := ws.loadingState.GetUntracked()
		ws.reloadProviderTargetStateAsync(targetOfApp(agents.ProviderCodex), func() {
			ev := snapshotEvent(ws, "done")
			ev.grokAppError = ws.appErrors.GetUntracked()[targetOfApp(agents.ProviderCodex)]
			ev.loadingState = during
			done3 <- ev
		})
	})
	success := waitRecv(t, app, done3)
	if success.grokAppError != "" || !success.codexConfig || success.loadingState || success.errorMsg != "" {
		t.Fatalf("single card success = %+v", success)
	}
}
