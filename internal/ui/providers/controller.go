package providers

import (
	"fmt"
	"maps"

	"github.com/nsgo-dev/nsgo/core"

	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

type pane struct {
	cx  *core.Scope
	api API

	notifier      *shared.Notifier
	state         *core.Signal[*domain.ProvidersState]
	errorMsg      *core.Signal[string]
	appErrors     *core.Signal[map[providerTarget]string]
	loadingState  *core.Signal[bool]
	runningAction *core.Signal[bool]
	searchQuery   *core.Signal[string]

	toolsOpen        *core.Signal[bool]
	toolsFocus       *core.Signal[providerTarget]
	toolsQuery       *core.Signal[string]
	toolsStatus      *core.Signal[string]
	removeOpen       *core.Signal[bool]
	removeExternal   *core.Signal[bool]
	removeTarget     *core.Signal[providerTarget]
	removeProviderID *core.Signal[string]
	removeEntryKey   *core.Signal[string]

	editOpen            *core.Signal[bool]
	editCreating        *core.Signal[bool]
	editStep            *core.Signal[int]
	editKeyPresent      *core.Signal[bool]
	editForm            *core.Signal[*ProviderFormState]
	editExpanded        *core.Signal[map[string]bool]
	deleteOpen          *core.Signal[bool]
	deleteProviderID    *core.Signal[string]
	deleteProviderLabel *core.Signal[string]
	fetchOpen           *core.Signal[bool]
	fetchProtocol       *core.Signal[domain.ProviderProtocol]
	fetchBaseURL        *core.Signal[string]
	fetchAPIKey         *core.Signal[string]
	fetchExistingIDs    *core.Signal[[]string]
	fetchLoading        *core.Signal[bool]
	fetchError          *core.Signal[string]
	fetchModels         *core.Signal[[]domain.FetchedModel]
	fetchURL            *core.Signal[string]
	fetchAttempts       *core.Signal[[]domain.FetchModelsAttempt]
	fetchSelected       *core.Signal[[]string]
	fetchSeq            shared.Guard
	skippedIDs          *core.Signal[[]string]
	manualOpen          *core.Signal[bool]
	manualDraft         *core.Signal[*ProviderModelForm]
	manualIDError       *core.Signal[string]
	manualDuplicateID   *core.Signal[string]
	modelsDevOpen       *core.Signal[bool]
	modelsDevProviderID *core.Signal[string]
	modelsDevModelID    *core.Signal[string]
	modelsDevTargetKey  *core.Signal[string]
	modelsDevLoading    *core.Signal[bool]
	modelsDevError      *core.Signal[string]
	modelsDevCandidates *core.Signal[[]domain.ModelsDevCandidate]
	modelsDevSelected   *core.Signal[int]
	modelsDevSeq        shared.Guard
	targetOpen          *core.Signal[bool]
	targetProviderID    *core.Signal[string]
	targetSelected      *core.Signal[[]providerTarget]
	applyOpen           *core.Signal[bool]
	applyProviderID     *core.Signal[string]
	applyTarget         *core.Signal[providerTarget]
	applySelected       *core.Signal[[]string]
	applyDefaultModel   *core.Signal[string]
	applyDefaultLevel   *core.Signal[string]
	applyModelLevels    *core.Signal[map[string]domain.ReasoningLevel]
	applyPreview        *core.Signal[*domain.ProviderApplyPreview]
	applyPreviewLoading *core.Signal[bool]
	applyPreviewError   *core.Signal[string]
	applySeq            shared.Guard
	syncOpen            *core.Signal[bool]
	syncProviderID      *core.Signal[string]
	syncMode            *core.Signal[string]
	syncTargets         *core.Signal[[]providerTarget]
	syncSkipLines       *core.Signal[[]string]
	syncSelected        *core.Signal[[]string]
	syncModelLevels     *core.Signal[map[string]domain.ReasoningLevel]
	syncPreviews        *core.Signal[[]domain.ProviderApplyPreview]
	syncPreviewLoading  *core.Signal[bool]
	syncPreviewError    *core.Signal[string]
	syncResultWarnings  []string
	syncSeq             shared.Guard
}

func newPane(cx *core.Scope, api API, notifier *shared.Notifier) *pane {
	w := &pane{cx: cx, api: api, notifier: notifier}
	w.state = core.NewSignal(cx, (*domain.ProvidersState)(nil))
	w.errorMsg = core.NewSignal(cx, "")
	w.appErrors = newMapSignal(cx, map[providerTarget]string{})
	w.loadingState = core.NewSignal(cx, true)
	w.runningAction = core.NewSignal(cx, false)
	w.searchQuery = core.NewSignal(cx, "")

	w.toolsOpen = core.NewSignal(cx, false)
	w.toolsFocus = core.NewSignal(cx, providerTarget{})
	w.toolsQuery = core.NewSignal(cx, "")
	w.toolsStatus = core.NewSignal(cx, "all")
	w.removeOpen = core.NewSignal(cx, false)
	w.removeExternal = core.NewSignal(cx, false)
	w.removeTarget = core.NewSignal(cx, providerTarget{})
	w.removeProviderID = core.NewSignal(cx, "")
	w.removeEntryKey = core.NewSignal(cx, "")

	w.editOpen = core.NewSignal(cx, false)
	w.editCreating = core.NewSignal(cx, false)
	w.editStep = core.NewSignal(cx, 1)
	w.editKeyPresent = core.NewSignal(cx, false)
	emptyForm := emptyProviderForm()
	w.editForm = core.NewSignal(cx, &emptyForm)
	w.editExpanded = newMapSignal(cx, map[string]bool{})
	w.deleteOpen = core.NewSignal(cx, false)
	w.deleteProviderID = core.NewSignal(cx, "")
	w.deleteProviderLabel = core.NewSignal(cx, "")
	w.fetchOpen = core.NewSignal(cx, false)
	w.fetchProtocol = core.NewSignal(cx, domain.ProtocolOpenaiChatCompletions)
	w.fetchBaseURL = core.NewSignal(cx, "")
	w.fetchAPIKey = core.NewSignal(cx, "")
	w.fetchExistingIDs = newSliceSignal(cx, []string{})
	w.fetchLoading = core.NewSignal(cx, false)
	w.fetchError = core.NewSignal(cx, "")
	w.fetchModels = newSliceSignal(cx, []domain.FetchedModel{})
	w.fetchURL = core.NewSignal(cx, "")
	w.fetchAttempts = newSliceSignal(cx, []domain.FetchModelsAttempt{})
	w.fetchSelected = newSliceSignal(cx, []string{})
	w.skippedIDs = newSliceSignal(cx, []string{})
	w.manualOpen = core.NewSignal(cx, false)
	draft := emptyModelForm("")
	w.manualDraft = core.NewSignal(cx, &draft)
	w.manualIDError = core.NewSignal(cx, "")
	w.manualDuplicateID = core.NewSignal(cx, "")
	w.modelsDevOpen = core.NewSignal(cx, false)
	w.modelsDevProviderID = core.NewSignal(cx, "")
	w.modelsDevModelID = core.NewSignal(cx, "")
	w.modelsDevTargetKey = core.NewSignal(cx, "")
	w.modelsDevLoading = core.NewSignal(cx, false)
	w.modelsDevError = core.NewSignal(cx, "")
	w.modelsDevCandidates = newSliceSignal(cx, []domain.ModelsDevCandidate{})
	w.modelsDevSelected = core.NewSignal(cx, 0)
	w.targetOpen = core.NewSignal(cx, false)
	w.targetProviderID = core.NewSignal(cx, "")
	w.targetSelected = newSliceSignal(cx, []providerTarget{})
	w.applyOpen = core.NewSignal(cx, false)
	w.applyProviderID = core.NewSignal(cx, "")
	w.applyTarget = core.NewSignal(cx, providerTarget{})
	w.applySelected = newSliceSignal(cx, []string{})
	w.applyDefaultModel = core.NewSignal(cx, "")
	w.applyDefaultLevel = core.NewSignal(cx, "")
	w.applyModelLevels = newMapSignal(cx, map[string]domain.ReasoningLevel{})
	w.applyPreview = core.NewSignal(cx, (*domain.ProviderApplyPreview)(nil))
	w.applyPreviewLoading = core.NewSignal(cx, false)
	w.applyPreviewError = core.NewSignal(cx, "")
	w.syncOpen = core.NewSignal(cx, false)
	w.syncProviderID = core.NewSignal(cx, "")
	w.syncMode = core.NewSignal(cx, "sync")
	w.syncTargets = newSliceSignal(cx, []providerTarget{})
	w.syncSkipLines = newSliceSignal(cx, []string{})
	w.syncSelected = newSliceSignal(cx, []string{})
	w.syncModelLevels = newMapSignal(cx, map[string]domain.ReasoningLevel{})
	w.syncPreviews = newSliceSignal(cx, []domain.ProviderApplyPreview{})
	w.syncPreviewLoading = core.NewSignal(cx, false)
	w.syncPreviewError = core.NewSignal(cx, "")
	return w
}

// ---------------------------------------------------------------------------
// 状态读取与动作包装
// ---------------------------------------------------------------------------

func (w *pane) setState(next *domain.ProvidersState) {
	w.state.Set(next)
	w.errorMsg.Set("")
}

func (w *pane) setAppError(target providerTarget, message string) {
	current := w.appErrors.GetUntracked()
	next := make(map[providerTarget]string, len(current)+1)
	maps.Copy(next, current)
	if message == "" {
		delete(next, target)
	} else {
		next[target] = message
	}
	w.appErrors.Set(next)
}

func (w *pane) patchAppState(appState *domain.ProviderAppState) {
	if appState == nil {
		return
	}
	current := w.state.GetUntracked()
	if current == nil {
		return
	}
	next := *current
	next.Apps = make([]domain.ProviderAppState, len(current.Apps))
	copy(next.Apps, current.Apps)
	target := targetOfState(*appState)
	replaced := false
	for i := range next.Apps {
		if targetOfState(next.Apps[i]) == target {
			next.Apps[i] = *appState
			replaced = true
			break
		}
	}
	if !replaced {
		return
	}
	w.state.Set(&next)
	w.setAppError(target, "")
}

func (w *pane) reloadProvidersState() {
	w.loadingState.Set(true)
	go func() {
		next, err := w.api.GetProvidersState()
		w.cx.Post(func() {
			w.loadingState.Set(false)
			if err != nil {
				w.errorMsg.Set(shared.ExtractErrorMessage(err, "读取模型配置失败。"))
				return
			}
			w.setState(next)
		})
	}()
}

func (w *pane) retryProvidersState() {
	w.errorMsg.Set("")
	w.reloadProvidersState()
}

func (w *pane) refreshProvidersStateSilentAsync(done func()) {
	go func() {
		next, err := w.api.GetProvidersState()
		w.cx.Post(func() {
			if err != nil {
				w.errorMsg.Set(shared.ExtractErrorMessage(err, "读取模型配置失败。"))
			} else {
				w.setState(next)
			}
			if done != nil {
				done()
			}
		})
	}()
}

func (w *pane) reloadProviderTargetStateAsync(target providerTarget, done func()) {
	go func() {
		next, err := w.api.GetProviderAppState(string(target.App), target.Profile)
		w.cx.Post(func() {
			if err != nil {
				w.setAppError(target, shared.ExtractErrorMessage(err, "读取模型配置失败。"))
			} else {
				w.patchAppState(next)
			}
			if done != nil {
				done()
			}
		})
	}()
}

func (w *pane) reloadProviderTargetState(target providerTarget) {
	w.reloadProviderTargetStateAsync(target, nil)
}

type actionOptions[T any] struct {
	Action       func() (T, error)
	Error        string
	OnError      func(string)
	OnSuccess    func(T)
	Reload       bool
	ReloadTarget providerTarget
}

func runProvidersAction[T any](w *pane, opts actionOptions[T]) {
	if w.runningAction.GetUntracked() {
		return
	}
	w.runningAction.Set(true)
	fallback := opts.Error
	if fallback == "" {
		fallback = "操作失败。"
	}
	go func() {
		var result T
		var err error
		func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					err = fmt.Errorf("%v", recovered)
				}
			}()
			result, err = opts.Action()
		}()
		w.cx.Post(func() {
			if err != nil {
				message := shared.ExtractErrorMessage(err, fallback)
				if opts.OnError != nil {
					opts.OnError(message)
				}
				w.runningAction.Set(false)
				return
			}
			finish := func() {
				if opts.OnSuccess != nil {
					opts.OnSuccess(result)
				}
				w.runningAction.Set(false)
			}
			if opts.ReloadTarget.App != "" {
				w.reloadProviderTargetStateAsync(opts.ReloadTarget, finish)
				return
			}
			if opts.Reload {
				w.refreshProvidersStateSilentAsync(finish)
				return
			}
			finish()
		})
	}()
}
