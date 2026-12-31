package workspace

import (
	"maps"
	"strings"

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

	// Skills 来源拉取状态挂在 VM 上：首页↔来源子页切换保留；切换顶层 tab
	// 卸载页面后随 VM 一起清空。
	skillSourcesSyncing  *core.Signal[bool]
	skillSourceSyncing   *core.Signal[map[string]bool]
	skillSourceErrors    *core.Signal[map[string]string]
	skillSourcesError    *core.Signal[string]
	autoSyncSkills       bool
	autoSkillSyncChecked bool

	stateGuard shared.Guard
}

func newWorkspaceVM(cx *core.Scope, api API, notifier *shared.Notifier, autoSyncSkills bool) *workspaceVM {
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

		skillSourcesSyncing: core.NewSignal(cx, false),
		skillSourceSyncing:  newAnySignal[map[string]bool](cx, map[string]bool{}),
		skillSourceErrors:   newAnySignal[map[string]string](cx, map[string]string{}),
		skillSourcesError:   core.NewSignal(cx, ""),
		autoSyncSkills:      autoSyncSkills,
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
				vm.pruneStaleSkillSourceErrors(state)
				vm.loadErr.Set("")
			}
		}
		// Foreground loads are mutually exclusive (retry/refresh ignore while
		// loading), so a later background reload superseding one must still
		// release the page loading state.
		if !background {
			vm.loading.Set(false)
		}
		if current && err == nil && !background && !vm.autoSkillSyncChecked && vm.autoSyncSkills {
			vm.autoSkillSyncChecked = true
			vm.maybeAutoSyncSkillSources()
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

func (vm *workspaceVM) gitSkillSources() []domain.SkillSourceConfigView {
	state := vm.state.Get()
	return gitSkillSourcesOf(state)
}

func (vm *workspaceVM) gitSkillSourcesUntracked() []domain.SkillSourceConfigView {
	return gitSkillSourcesOf(vm.state.GetUntracked())
}

func gitSkillSourcesOf(state *domain.WorkspaceState) []domain.SkillSourceConfigView {
	if state == nil || state.Document == nil || state.Document.Config == nil {
		return nil
	}
	out := make([]domain.SkillSourceConfigView, 0)
	for _, source := range state.Document.Config.SkillSources {
		if source.Type == "git" {
			out = append(out, source)
		}
	}
	return out
}

func (vm *workspaceVM) hasGitSkillSources() bool {
	return len(vm.gitSkillSources()) > 0
}

func (vm *workspaceVM) hasGitSkillSourcesUntracked() bool {
	return len(vm.gitSkillSourcesUntracked()) > 0
}

func (vm *workspaceVM) skillSourcesBusy() bool {
	return anySourceBusy(vm.skillSourcesSyncing.Get(), vm.skillSourceSyncing.Get())
}

func (vm *workspaceVM) skillSourcesBusyNow() bool {
	return anySourceBusy(vm.skillSourcesSyncing.GetUntracked(), vm.skillSourceSyncing.GetUntracked())
}

func anySourceBusy(global bool, perSource map[string]bool) bool {
	if global {
		return true
	}
	for _, busy := range perSource {
		if busy {
			return true
		}
	}
	return false
}

func (vm *workspaceVM) skillSourceBusy(sourceID string) bool {
	return vm.skillSourceSyncing.Get()[sourceID]
}

// skillSourceLocked：该来源是否因 Git 拉取而锁定。全局拉取锁定全部 Git
// 来源；单来源强制更新只锁定该来源自身，其他来源的操作不受影响。
func (vm *workspaceVM) skillSourceLocked(sourceID string) bool {
	return vm.skillSourcesSyncing.Get() || vm.skillSourceBusy(sourceID)
}

func (vm *workspaceVM) skillSourceLockedNow(sourceID string) bool {
	return vm.skillSourcesSyncing.GetUntracked() || vm.skillSourceSyncing.GetUntracked()[sourceID]
}

func (vm *workspaceVM) skillSourceError(sourceID string) string {
	return vm.skillSourceErrors.Get()[sourceID]
}

func (vm *workspaceVM) hasSkillSourceErrors() bool {
	return vm.skillSourcesError.Get() != "" || len(vm.skillSourceErrors.Get()) > 0
}

// pruneStaleSkillSourceErrors：来源被删除/改名后，旧错误不再有对应行可展示，
// 不能继续让首页「管理来源」保持警告边框。
func (vm *workspaceVM) pruneStaleSkillSourceErrors(state *domain.WorkspaceState) {
	current := vm.skillSourceErrors.GetUntracked()
	if len(current) == 0 {
		return
	}
	known := map[string]bool{}
	if state != nil && state.Document != nil && state.Document.Config != nil {
		for _, source := range state.Document.Config.SkillSources {
			known[source.ID] = true
		}
	}
	next := make(map[string]string, len(current))
	for id, message := range current {
		if known[id] {
			next[id] = message
		}
	}
	if len(next) != len(current) {
		vm.skillSourceErrors.Set(next)
	}
}

func (vm *workspaceVM) skillSourceLabelForID(sourceID string) string {
	state := vm.state.GetUntracked()
	if state != nil && state.Document != nil && state.Document.Config != nil {
		for _, source := range state.Document.Config.SkillSources {
			if source.ID == sourceID {
				return skillSourceRowTitle(source)
			}
		}
	}
	return sourceID
}

func (vm *workspaceVM) setSkillSourceBusy(sourceID string, busy bool) {
	current := vm.skillSourceSyncing.GetUntracked()
	next := map[string]bool{}
	maps.Copy(next, current)
	if busy {
		next[sourceID] = true
	} else {
		delete(next, sourceID)
	}
	vm.skillSourceSyncing.Set(next)
}

func (vm *workspaceVM) setSkillSourceError(sourceID, message string) {
	current := vm.skillSourceErrors.GetUntracked()
	next := map[string]string{}
	maps.Copy(next, current)
	if message == "" {
		delete(next, sourceID)
	} else {
		next[sourceID] = message
	}
	vm.skillSourceErrors.Set(next)
}

func (vm *workspaceVM) setSkillSourcesLastFetchedAt(at *int64) {
	state := vm.state.GetUntracked()
	if state == nil {
		state = &domain.WorkspaceState{}
	}
	copied := *state
	copied.SkillSourcesLastFetchedAt = at
	vm.state.Set(&copied)
}

func (vm *workspaceVM) maybeAutoSyncSkillSources() {
	state := vm.state.GetUntracked()
	if state == nil || state.Document == nil || state.Document.Config == nil {
		return
	}
	if len(gitSkillSourcesOf(state)) == 0 {
		return
	}
	if !domain.SkillSourcesRefreshDue(state.SkillSourcesLastFetchedAt, vm.cx.Now()) {
		return
	}
	vm.startSkillSourcesSync(false)
}

func (vm *workspaceVM) startSkillSourcesSync(force bool) {
	if vm.skillSourcesBusyNow() {
		return
	}
	if !vm.hasGitSkillSourcesUntracked() {
		return
	}
	// 拉取期间允许新增来源，成功数必须按启动时的配置快照计算，不能用完成时的来源数反推。
	total := len(vm.gitSkillSourcesUntracked())
	vm.skillSourcesSyncing.Set(true)
	api := vm.api
	shared.RunWorkerValue(vm.cx, func() (*domain.SkillSourceSyncResult, error) {
		return api.SyncSkillSources(force)
	}, func(result *domain.SkillSourceSyncResult, err error) {
		vm.skillSourcesSyncing.Set(false)
		if err != nil {
			message := shared.ExtractErrorMessage(err, "同步 Skills 源失败。")
			vm.skillSourcesError.Set(message)
			vm.notifier.Error("skills-sources-sync-error", message)
			return
		}
		// 非错误返回（含未到期/已被并发拉取刷新）都要清掉旧的命令级错误，
		// 否则旧错误会一直占着首页警告边框。
		vm.skillSourcesError.Set("")
		if result == nil || !result.Refreshed {
			return
		}
		if result.FetchedAt != nil {
			vm.setSkillSourcesLastFetchedAt(result.FetchedAt)
		}
		nextErrors := map[string]string{}
		for _, failure := range result.Failed {
			nextErrors[failure.SourceID] = failure.Error
		}
		vm.skillSourceErrors.Set(nextErrors)
		vm.notifySkillSourcesSyncSummary(result, total)
		vm.reload(vm.cx, true, nil)
	})
}

func (vm *workspaceVM) notifySkillSourcesSyncSummary(result *domain.SkillSourceSyncResult, total int) {
	failed := len(result.Failed)
	success := total - failed
	if success < 0 {
		success = 0
	}
	if failed == 0 {
		vm.notifier.Success("skills-sources-sync", "Skills 源更新完成：成功更新 "+itoa(success)+" 个来源。")
		return
	}
	lines := make([]string, 0, failed)
	for _, failure := range result.Failed {
		lines = append(lines, vm.skillSourceLabelForID(failure.SourceID)+"："+failure.Error)
	}
	vm.notifier.Warning("skills-sources-sync", "Skills 源更新完成：成功 "+itoa(success)+" 个，失败 "+itoa(failed)+" 个。\n"+strings.Join(lines, "\n"))
}

func (vm *workspaceVM) refreshSkillSource(source domain.SkillSourceConfigView) {
	if vm.running.GetUntracked() || vm.skillSourceLockedNow(source.ID) {
		return
	}
	sourceID := source.ID
	label := skillSourceRowTitle(source)
	vm.setSkillSourceError(sourceID, "")
	vm.setSkillSourceBusy(sourceID, true)
	api := vm.api
	shared.RunWorkerValue(vm.cx, func() (bool, error) {
		return true, api.RefreshGitSkillSource(sourceID)
	}, func(_ bool, err error) {
		vm.setSkillSourceBusy(sourceID, false)
		if err != nil {
			message := shared.ExtractErrorMessage(err, "更新来源失败。")
			vm.setSkillSourceError(sourceID, message)
			vm.notifier.Warning("skills-source-refresh", "来源「"+label+"」更新失败："+message)
			return
		}
		vm.setSkillSourceError(sourceID, "")
		vm.notifier.Info("skills-source-refresh", "来源「"+label+"」已更新。")
		vm.reload(vm.cx, true, nil)
	})
}

type actionOptions[T any] struct {
	pageLock      bool
	reload        bool
	errorFallback string
	onError       func(message string, err error)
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
				opts.onError(message, err)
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
