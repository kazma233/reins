package workspace

import (
	"github.com/nsgo-dev/nsgo/core"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

func newAnySignal[T any](cx *core.Scope, initial T) *core.Signal[T] {
	return core.NewSignalFunc(cx, initial, nil)
}

type workspaceVM struct {
	cx       *core.Scope
	api      API
	notifier *shared.Notifier
	resetKey *core.Signal[int]
	state    *core.Signal[*domain.WorkspaceState]
	loading  *core.Signal[bool]
	refresh  *core.Signal[bool]
	running  *core.Signal[bool]
	loadErr  *core.Signal[string]

	// 二级页开关保存在 VM 上而不是面板结构里，刷新重建面板时仍停留在当前页。
	skillsSourcesOpen *core.Signal[bool]
	mcpServersOpen    *core.Signal[bool]

	stateGuard shared.Guard
}

func newWorkspaceVM(cx *core.Scope, api API, notifier *shared.Notifier) *workspaceVM {
	vm := &workspaceVM{
		cx:       cx,
		api:      api,
		notifier: notifier,
		resetKey: core.NewSignal(cx, 0),
		state:    newAnySignal[*domain.WorkspaceState](cx, &domain.WorkspaceState{}),
		loading:  core.NewSignal(cx, false),
		refresh:  core.NewSignal(cx, false),
		running:  core.NewSignal(cx, false),
		loadErr:  core.NewSignal(cx, ""),

		skillsSourcesOpen: core.NewSignal(cx, false),
		mcpServersOpen:    core.NewSignal(cx, false),
	}
	return vm
}

func (vm *workspaceVM) document() *domain.WorkspaceConfigDocument {
	return vm.state.Get().Document
}

func (vm *workspaceVM) inspection() *domain.WorkspaceInspection {
	return vm.state.Get().Inspection
}

func (vm *workspaceVM) configView() *domain.WorkspaceConfigView {
	if doc := vm.document(); doc != nil {
		return doc.Config
	}
	return nil
}

func (vm *workspaceVM) reload(cx *core.Scope, background bool, done func()) {
	if !background {
		if vm.loading.GetUntracked() {
			if done != nil {
				done()
			}
			return
		}
		vm.loading.Set(true)
	}
	seq := vm.stateGuard.Next()
	api := vm.api
	shared.RunWorkerValue(cx, func() (*domain.WorkspaceState, error) {
		return api.GetWorkspaceState()
	}, func(state *domain.WorkspaceState, err error) {
		current := vm.stateGuard.Is(seq)
		if current {
			if err != nil {
				vm.loadErr.Set(shared.ExtractErrorMessage(err, "读取配置失败。"))
			} else {
				if state == nil {
					state = &domain.WorkspaceState{}
				}
				vm.state.Set(state)
				vm.loadErr.Set("")
			}
		}
		// Foreground loads are mutually exclusive (retry/refresh ignore while
		// loading), so a later background reload superseding one must still
		// release the page loading state.
		if !background {
			vm.loading.Set(false)
		}
		if done != nil {
			done()
		}
	})
}

func (vm *workspaceVM) initialLoad() {
	if vm.loading.GetUntracked() {
		return
	}
	vm.reload(vm.cx, false, nil)
}

func (vm *workspaceVM) retryLoad() {
	if vm.loading.GetUntracked() || vm.running.GetUntracked() {
		return
	}
	vm.reload(vm.cx, false, nil)
}

func (vm *workspaceVM) refreshPage() {
	if vm.refresh.GetUntracked() || vm.running.GetUntracked() || vm.loading.GetUntracked() {
		return
	}
	vm.refresh.Set(true)
	vm.resetKey.Update(func(value int) int { return value + 1 })
	vm.reload(vm.cx, false, func() {
		vm.refresh.Set(false)
	})
}

type actionOptions[T any] struct {
	pageLock      bool
	reload        bool
	errorFallback string
	onError       func(string)
	onSuccess     func(T)
	work          func() (T, error)
}

func runAction[T any](vm *workspaceVM, panelCx *core.Scope, opts actionOptions[T]) {
	pageLock := opts.pageLock
	if pageLock && vm.running.GetUntracked() {
		return
	}
	if pageLock {
		vm.running.Set(true)
	}
	// Post through the page scope so a panel remount that disposes the dialog
	// still resets the page lock and finishes the background reload; dialog
	// callbacks are skipped once their panel scope is gone.
	alive := func() bool { return panelCx == nil || !panelCx.Disposed() }
	shared.RunWorkerValue(vm.cx, opts.work, func(result T, err error) {
		if err != nil {
			fallback := opts.errorFallback
			if fallback == "" {
				fallback = "操作失败。"
			}
			message := shared.ExtractErrorMessage(err, fallback)
			if alive() && opts.onError != nil {
				opts.onError(message)
			}
			if pageLock {
				vm.running.Set(false)
			}
			return
		}
		finish := func() {
			if alive() && opts.onSuccess != nil {
				opts.onSuccess(result)
			}
			if pageLock {
				vm.running.Set(false)
			}
		}
		if opts.reload {
			vm.reload(vm.cx, true, finish)
		} else {
			finish()
		}
	})
}

// scopedAction runs without the page-level lock; the dialog or section owns
// its local busy signal instead.
func scopedAction[T any](
	cx *core.Scope,
	work func() (T, error),
	onDone func(T, error),
) {
	shared.RunWorkerValue(cx, work, onDone)
}

func (vm *workspaceVM) pageLocked() bool { return vm.running.Get() }
