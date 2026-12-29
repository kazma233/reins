package providers

import (
	"fmt"
	"maps"
	"sort"
	"strings"

	"github.com/nsgo-dev/nsgo/core"

	domain "reins/internal/providers"
	"reins/internal/ui/shared"
)

const manualModelsDevTarget = "__manual__"

// listRowTitleIndent is the offset from a ui.ListRow's leading edge to its
// title text: ListRow padding 8 + leading slot 18 + line gap 8. Expanded
// content below a ListRow indents by the same amount so fields and tables
// align under the row title instead of the chevron.
const listRowTitleIndent core.Points = 34

type workspace struct {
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

func newSliceSignal[T any](cx *core.Scope, value []T) *core.Signal[[]T] {
	return core.NewSignalFunc(cx, value, nil)
}

func newMapSignal[K comparable, V any](cx *core.Scope, value map[K]V) *core.Signal[map[K]V] {
	return core.NewSignalFunc(cx, value, nil)
}

func newWorkspace(cx *core.Scope, api API, notifier *shared.Notifier) *workspace {
	w := &workspace{cx: cx, api: api, notifier: notifier}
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

func (w *workspace) setState(next *domain.ProvidersState) {
	w.state.Set(next)
	w.errorMsg.Set("")
}

func (w *workspace) setAppError(target providerTarget, message string) {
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

func (w *workspace) patchAppState(appState *domain.ProviderAppState) {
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

func (w *workspace) reloadProvidersState() {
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

func (w *workspace) retryProvidersState() {
	w.errorMsg.Set("")
	w.reloadProvidersState()
}

func (w *workspace) refreshProvidersStateSilentAsync(done func()) {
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

func (w *workspace) reloadProviderTargetStateAsync(target providerTarget, done func()) {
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

func (w *workspace) reloadProviderTargetState(target providerTarget) {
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

func runProvidersAction[T any](w *workspace, opts actionOptions[T]) {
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

// ---------------------------------------------------------------------------
// 编辑提供商表单
// ---------------------------------------------------------------------------

func (w *workspace) updateEditForm(fn func(*ProviderFormState)) {
	current := w.editForm.GetUntracked()
	if current == nil {
		return
	}
	next := current.clone()
	fn(&next)
	w.editForm.Set(&next)
}

func (w *workspace) setProviderIDInput(value string) {
	normalized := normalizeProviderIdInput(value)
	w.updateEditForm(func(f *ProviderFormState) {
		f.ProviderID = normalized
		f.Errors.ProviderID = ""
	})
}

func (w *workspace) setProviderLabelInput(value string) {
	w.updateEditForm(func(f *ProviderFormState) {
		f.Label = value
		f.Errors.Label = ""
	})
}

func (w *workspace) setProviderProtocolInput(value domain.ProviderProtocol) {
	w.updateEditForm(func(f *ProviderFormState) { f.Protocol = value })
}

func (w *workspace) setProviderBaseURLInput(value string) {
	w.updateEditForm(func(f *ProviderFormState) {
		f.BaseURL = value
		f.Errors.BaseURL = ""
	})
}

func (w *workspace) setProviderAPIKeyInput(value string) {
	w.updateEditForm(func(f *ProviderFormState) { f.APIKey = value })
}

func findModelRow(models []ProviderModelForm, rowKey string) *ProviderModelForm {
	for i := range models {
		if models[i].RowKey == rowKey {
			copyRow := models[i]
			return &copyRow
		}
	}
	return nil
}

func (w *workspace) updateModelRow(rowKey string, fn func(*ProviderModelForm)) {
	w.updateEditForm(func(f *ProviderFormState) {
		for i := range f.Models {
			if f.Models[i].RowKey != rowKey {
				continue
			}
			f.Models[i] = f.Models[i].clone()
			fn(&f.Models[i])
			break
		}
		if len(f.Models) > 0 {
			f.Errors.Models = ""
		}
	})
}

func (w *workspace) addModelRows(rows []ProviderModelForm) {
	w.updateEditForm(func(f *ProviderFormState) {
		for _, row := range rows {
			f.Models = append(f.Models, row.clone())
		}
		if len(f.Models) > 0 {
			f.Errors.Models = ""
		}
	})
}

func (w *workspace) toggleModelRowExpanded(rowKey string) {
	current := w.editExpanded.GetUntracked()
	next := make(map[string]bool, len(current)+1)
	maps.Copy(next, current)
	next[rowKey] = !next[rowKey]
	w.editExpanded.Set(next)
}

func (w *workspace) isModelRowExpanded(rowKey string) bool {
	return w.editExpanded.Get()[rowKey]
}

func (w *workspace) removeModelRow(rowKey string) {
	if w.modelsDevOpen.GetUntracked() && w.modelsDevTargetKey.GetUntracked() == rowKey {
		w.closeModelsDevDialog()
	}
	w.updateEditForm(func(f *ProviderFormState) {
		next := make([]ProviderModelForm, 0, len(f.Models))
		for _, row := range f.Models {
			if row.RowKey != rowKey {
				next = append(next, row)
			}
		}
		f.Models = next
		if len(f.Models) > 0 {
			f.Errors.Models = ""
		}
	})
}

func (w *workspace) closeEditSubdialogs() {
	w.fetchSeq.Invalidate()
	w.fetchOpen.Set(false)
	w.fetchLoading.Set(false)
	w.fetchError.Set("")
	w.manualOpen.Set(false)
	w.manualIDError.Set("")
	w.manualDuplicateID.Set("")
	w.modelsDevSeq.Invalidate()
	w.modelsDevOpen.Set(false)
	w.modelsDevLoading.Set(false)
	w.modelsDevError.Set("")
	w.skippedIDs.Set([]string{})
	w.editExpanded.Set(map[string]bool{})
}

func (w *workspace) openCreateProvider() {
	w.closeEditSubdialogs()
	form := emptyProviderForm()
	w.editForm.Set(&form)
	w.editCreating.Set(true)
	w.editStep.Set(1)
	w.editKeyPresent.Set(false)
	w.editOpen.Set(true)
}

func (w *workspace) openEditProvider(providerID string) {
	if w.runningAction.GetUntracked() {
		return
	}
	state := w.state.GetUntracked()
	if state == nil {
		return
	}
	for _, provider := range state.Providers {
		if provider.ID != providerID {
			continue
		}
		w.closeEditSubdialogs()
		form := formFromProvider(provider)
		w.editForm.Set(&form)
		w.editKeyPresent.Set(hasApiKey(provider))
		w.editCreating.Set(false)
		w.editStep.Set(2)
		w.editOpen.Set(true)
		return
	}
}

func (w *workspace) closeEditDialog() {
	w.editOpen.Set(false)
	w.closeEditSubdialogs()
}

func (w *workspace) confirmEditProvider() {
	if w.runningAction.GetUntracked() || !w.editOpen.GetUntracked() {
		return
	}
	form := w.editForm.GetUntracked()
	if form == nil {
		return
	}
	isCreateStepOne := w.editCreating.GetUntracked() && w.editStep.GetUntracked() == 1
	existingIDs := make([]string, 0)
	if state := w.state.GetUntracked(); state != nil {
		for _, provider := range state.Providers {
			existingIDs = append(existingIDs, provider.ID)
		}
	}
	errors := validateProviderForm(*form, providerFormValidation{
		AllowEmptyModels: isCreateStepOne, ExistingProviderIDs: existingIDs,
	})
	if !errors.empty() {
		w.updateEditForm(func(f *ProviderFormState) { f.Errors = errors })
		return
	}
	mode := domain.WriteModeUpdate
	if form.OriginalProviderID == nil {
		mode = domain.WriteModeCreate
	}
	input := formToInput(*form, mode)
	w.updateEditForm(func(f *ProviderFormState) { f.Errors = ProviderFormErrors{} })
	runProvidersAction(w, actionOptions[string]{
		Action: func() (string, error) { return w.api.UpsertProvider(input) },
		Reload: true,
		Error:  "保存失败。",
		OnError: func(message string) {
			w.updateEditForm(func(f *ProviderFormState) { f.Errors = ProviderFormErrors{Form: message} })
		},
		OnSuccess: func(providerID string) {
			if isCreateStepOne {
				savedID := providerID
				w.updateEditForm(func(f *ProviderFormState) {
					f.OriginalProviderID = &savedID
					f.Errors = ProviderFormErrors{}
				})
				w.editKeyPresent.Set(strings.TrimSpace(input.APIKey) != "")
				w.editStep.Set(2)
				return
			}
			w.closeEditDialog()
		},
	})
}

func (w *workspace) requestDeleteProviderFromEdit() {
	form := w.editForm.GetUntracked()
	if form == nil || form.OriginalProviderID == nil {
		return
	}
	providerID := *form.OriginalProviderID
	label := providerID
	if state := w.state.GetUntracked(); state != nil {
		for _, provider := range state.Providers {
			if provider.ID == providerID {
				label = provider.Label
				break
			}
		}
	} else if form.Label != "" {
		label = form.Label
	}
	w.editOpen.Set(false)
	w.closeEditSubdialogs()
	w.deleteProviderID.Set(providerID)
	w.deleteProviderLabel.Set(label)
	w.deleteOpen.Set(true)
}

func (w *workspace) closeDeleteDialog() {
	w.deleteOpen.Set(false)
}

func (w *workspace) confirmDeleteProvider() {
	if w.runningAction.GetUntracked() || !w.deleteOpen.GetUntracked() {
		return
	}
	providerID := w.deleteProviderID.GetUntracked()
	runProvidersAction(w, actionOptions[domain.ProviderMutationResult]{
		Action: func() (domain.ProviderMutationResult, error) { return w.api.DeleteProvider(providerID) },
		Reload: true,
		Error:  "删除失败。",
		OnError: func(message string) {
			w.notifier.Error("provider-delete-error", message)
		},
		OnSuccess: func(domain.ProviderMutationResult) {
			w.deleteOpen.Set(false)
		},
	})
}

// ---------------------------------------------------------------------------
// 从提供商拉取模型
// ---------------------------------------------------------------------------

func (w *workspace) openFetchModelsDialog() {
	if w.runningAction.GetUntracked() {
		return
	}
	form := w.editForm.GetUntracked()
	if form == nil {
		return
	}
	existing := make([]string, 0, len(form.Models))
	for _, model := range form.Models {
		existing = append(existing, model.ID)
	}
	w.fetchProtocol.Set(form.Protocol)
	w.fetchBaseURL.Set(strings.TrimSpace(form.BaseURL))
	w.fetchAPIKey.Set(strings.TrimSpace(form.APIKey))
	w.fetchExistingIDs.Set(existing)
	w.fetchSelected.Set([]string{})
	w.fetchOpen.Set(true)
	w.startFetchModels()
}

func (w *workspace) startFetchModels() {
	if !w.fetchOpen.GetUntracked() {
		return
	}
	protocol := w.fetchProtocol.GetUntracked()
	baseURL := w.fetchBaseURL.GetUntracked()
	apiKey := w.fetchAPIKey.GetUntracked()
	w.fetchLoading.Set(true)
	w.fetchError.Set("")
	w.fetchModels.Set([]domain.FetchedModel{})
	w.fetchURL.Set("")
	w.fetchAttempts.Set([]domain.FetchModelsAttempt{})
	w.fetchSelected.Set([]string{})
	seq := w.fetchSeq.Next()
	go func() {
		result, err := w.api.FetchProviderModelsDirect(string(protocol), baseURL, apiKey)
		w.cx.Post(func() {
			if !w.fetchOpen.GetUntracked() || !w.fetchSeq.Is(seq) {
				return
			}
			w.fetchLoading.Set(false)
			if err != nil {
				w.fetchAttempts.Set([]domain.FetchModelsAttempt{})
				w.fetchError.Set(shared.ExtractErrorMessage(err, "拉取模型列表失败。"))
				return
			}
			if result == nil {
				w.fetchAttempts.Set([]domain.FetchModelsAttempt{})
				w.fetchError.Set("拉取模型列表失败。")
				return
			}
			attempts := make([]domain.FetchModelsAttempt, len(result.Attempts))
			copy(attempts, result.Attempts)
			w.fetchAttempts.Set(attempts)
			if result.Error != nil && *result.Error != "" {
				w.fetchError.Set(*result.Error)
				w.fetchModels.Set([]domain.FetchedModel{})
				w.fetchURL.Set("")
				return
			}
			models := make([]domain.FetchedModel, len(result.Models))
			copy(models, result.Models)
			w.fetchModels.Set(models)
			w.fetchURL.Set(result.URL)
		})
	}()
}

func (w *workspace) retryFetchModels() {
	w.startFetchModels()
}

func (w *workspace) closeFetchModelsDialog() {
	w.fetchOpen.Set(false)
	w.fetchSeq.Invalidate()
	w.fetchLoading.Set(false)
	w.fetchError.Set("")
	w.fetchModels.Set([]domain.FetchedModel{})
	w.fetchURL.Set("")
	w.fetchAttempts.Set([]domain.FetchModelsAttempt{})
	w.fetchSelected.Set([]string{})
}

func (w *workspace) setFetchSelected(ids []string) {
	copyIDs := make([]string, len(ids))
	copy(copyIDs, ids)
	w.fetchSelected.Set(copyIDs)
}

func (w *workspace) selectedFetchedModels() []domain.FetchedModel {
	models := w.fetchModels.Get()
	selected := w.fetchSelected.Get()
	existing := w.fetchExistingIDs.Get()
	out := make([]domain.FetchedModel, 0)
	for _, model := range models {
		if containsString(selected, model.ID) && !hasModelId(existing, model.ID) {
			out = append(out, model)
		}
	}
	return out
}

func (w *workspace) confirmFetchModels() {
	if w.fetchLoading.GetUntracked() {
		return
	}
	chosen := w.selectedFetchedModels()
	if len(chosen) == 0 {
		return
	}
	var skipped []domain.FetchedModel
	w.updateEditForm(func(f *ProviderFormState) {
		added, skippedModels := mergeFetchedModels(f.Models, chosen)
		f.Models = append(f.Models, added...)
		if len(f.Models) > 0 {
			f.Errors.Models = ""
		}
		skipped = skippedModels
	})
	skippedIDs := make([]string, 0, len(skipped))
	for _, model := range skipped {
		skippedIDs = append(skippedIDs, model.ID)
	}
	w.fetchOpen.Set(false)
	w.fetchSeq.Invalidate()
	w.fetchLoading.Set(false)
	w.skippedIDs.Set(skippedIDs)
}

func (w *workspace) closeSkippedDialog() {
	w.skippedIDs.Set([]string{})
}

// ---------------------------------------------------------------------------
// 手工新增模型
// ---------------------------------------------------------------------------

func (w *workspace) openManualModelDialog() {
	if w.runningAction.GetUntracked() {
		return
	}
	draft := emptyModelForm("")
	w.manualDraft.Set(&draft)
	w.manualIDError.Set("")
	w.manualDuplicateID.Set("")
	w.manualOpen.Set(true)
}

func (w *workspace) closeManualModelDialog() {
	w.manualOpen.Set(false)
	w.manualIDError.Set("")
	w.manualDuplicateID.Set("")
	if w.modelsDevOpen.GetUntracked() && w.modelsDevTargetKey.GetUntracked() == manualModelsDevTarget {
		w.closeModelsDevDialog()
	}
}

func (w *workspace) updateManualDraft(fn func(*ProviderModelForm)) {
	current := w.manualDraft.GetUntracked()
	if current == nil {
		return
	}
	next := current.clone()
	fn(&next)
	w.manualDraft.Set(&next)
}

func (w *workspace) setManualID(value string) {
	w.updateManualDraft(func(m *ProviderModelForm) { m.ID = value })
	w.manualIDError.Set("")
}

func (w *workspace) setManualLabel(value string) {
	w.updateManualDraft(func(m *ProviderModelForm) { m.Label = value })
}

func (w *workspace) setManualContextWindow(value *int64) {
	w.updateManualDraft(func(m *ProviderModelForm) { m.ContextWindow = cloneInt64Ptr(value) })
}

func (w *workspace) setManualMaxOutputTokens(value *int64) {
	w.updateManualDraft(func(m *ProviderModelForm) { m.MaxOutputTokens = cloneInt64Ptr(value) })
}

func (w *workspace) setManualSupportsImages(value *bool) {
	w.updateManualDraft(func(m *ProviderModelForm) { m.SupportsImages = value })
}

func (w *workspace) setManualReasoning(value *bool) {
	w.updateManualDraft(func(m *ProviderModelForm) { applyReasoningTriState(m, value) })
}

func (w *workspace) setManualReasoningLevels(levels []domain.ReasoningLevel) {
	w.updateManualDraft(func(m *ProviderModelForm) { m.ReasoningLevels = cloneReasoningLevels(levels) })
}

func (w *workspace) closeManualDuplicateDialog() {
	w.manualDuplicateID.Set("")
}

func (w *workspace) editFormExistingIDs() []string {
	form := w.editForm.GetUntracked()
	if form == nil {
		return []string{}
	}
	out := make([]string, 0, len(form.Models))
	for _, model := range form.Models {
		out = append(out, model.ID)
	}
	return out
}

func (w *workspace) manualModelsDevProviderID() string {
	form := w.editForm.GetUntracked()
	if form == nil {
		return ""
	}
	if form.OriginalProviderID != nil {
		return strings.TrimSpace(*form.OriginalProviderID)
	}
	return strings.TrimSpace(form.ProviderID)
}

func (w *workspace) confirmManualModel() {
	draft := w.manualDraft.GetUntracked()
	if draft == nil {
		return
	}
	id := strings.TrimSpace(draft.ID)
	if id == "" {
		w.manualIDError.Set("请先填写模型 ID。")
		return
	}
	if hasModelId(w.editFormExistingIDs(), id) {
		w.manualDuplicateID.Set(id)
		return
	}
	row := emptyModelForm(id)
	row.ID = id
	row.Label = strings.TrimSpace(draft.Label)
	row.ContextWindow = cloneInt64Ptr(draft.ContextWindow)
	row.MaxOutputTokens = cloneInt64Ptr(draft.MaxOutputTokens)
	row.SupportsImages = cloneBoolPtr(draft.SupportsImages)
	row.Reasoning = cloneBoolPtr(draft.Reasoning)
	row.ReasoningLevels = cloneReasoningLevels(draft.ReasoningLevels)
	w.addModelRows([]ProviderModelForm{row})
	w.manualOpen.Set(false)
	w.manualIDError.Set("")
	w.manualDuplicateID.Set("")
	if w.modelsDevOpen.GetUntracked() && w.modelsDevTargetKey.GetUntracked() == manualModelsDevTarget {
		w.closeModelsDevDialog()
	}
}

// ---------------------------------------------------------------------------
// models.dev 补全
// ---------------------------------------------------------------------------

func (w *workspace) openModelsDevDialog(targetKey, providerID, modelID string) {
	targetKey = strings.TrimSpace(targetKey)
	providerID = strings.TrimSpace(providerID)
	modelID = strings.TrimSpace(modelID)
	if targetKey == "" || providerID == "" || modelID == "" {
		return
	}
	w.modelsDevTargetKey.Set(targetKey)
	w.modelsDevProviderID.Set(providerID)
	w.modelsDevModelID.Set(modelID)
	w.modelsDevOpen.Set(true)
	w.startModelsDevFetch()
}

func (w *workspace) retryModelsDevFetch() {
	if !w.modelsDevOpen.GetUntracked() {
		return
	}
	w.startModelsDevFetch()
}

func (w *workspace) startModelsDevFetch() {
	if !w.modelsDevOpen.GetUntracked() {
		return
	}
	providerID := w.modelsDevProviderID.GetUntracked()
	modelID := w.modelsDevModelID.GetUntracked()
	w.modelsDevLoading.Set(true)
	w.modelsDevError.Set("")
	w.modelsDevCandidates.Set([]domain.ModelsDevCandidate{})
	w.modelsDevSelected.Set(0)
	seq := w.modelsDevSeq.Next()
	forceRefresh := false
	go func() {
		result, err := w.api.FetchModelsdevCatalog(providerID, modelID, &forceRefresh)
		w.cx.Post(func() {
			if !w.modelsDevOpen.GetUntracked() || !w.modelsDevSeq.Is(seq) {
				return
			}
			w.modelsDevLoading.Set(false)
			if err != nil {
				w.modelsDevCandidates.Set([]domain.ModelsDevCandidate{})
				w.modelsDevError.Set(shared.ExtractErrorMessage(err, "models.dev 查询失败。"))
				return
			}
			if result == nil {
				w.modelsDevCandidates.Set([]domain.ModelsDevCandidate{})
				w.modelsDevError.Set("models.dev 查询失败。")
				return
			}
			if result.Status == domain.MatchExact && result.Meta != nil {
				meta := *result.Meta
				w.applyModelsDevMetaToTarget(meta)
				w.closeModelsDevDialog()
				return
			}
			if len(result.Candidates) > 0 {
				candidates := make([]domain.ModelsDevCandidate, len(result.Candidates))
				copy(candidates, result.Candidates)
				w.modelsDevCandidates.Set(candidates)
				w.modelsDevSelected.Set(0)
				w.modelsDevError.Set("")
				return
			}
			w.modelsDevCandidates.Set([]domain.ModelsDevCandidate{})
			w.modelsDevError.Set("")
		})
	}()
}

func (w *workspace) applyModelsDevMetaToTarget(meta domain.ModelsDevMeta) {
	targetKey := w.modelsDevTargetKey.GetUntracked()
	if targetKey == manualModelsDevTarget {
		if w.manualOpen.GetUntracked() {
			w.updateManualDraft(func(m *ProviderModelForm) { applyModelsDevMeta(m, meta) })
		}
		return
	}
	w.updateEditForm(func(f *ProviderFormState) {
		for i := range f.Models {
			if f.Models[i].RowKey == targetKey {
				f.Models[i] = f.Models[i].clone()
				applyModelsDevMeta(&f.Models[i], meta)
				return
			}
		}
	})
}

func (w *workspace) closeModelsDevDialog() {
	w.modelsDevOpen.Set(false)
	w.modelsDevSeq.Invalidate()
	w.modelsDevLoading.Set(false)
	w.modelsDevError.Set("")
	w.modelsDevCandidates.Set([]domain.ModelsDevCandidate{})
	w.modelsDevSelected.Set(0)
	w.modelsDevTargetKey.Set("")
}

func (w *workspace) selectModelsDevCandidate(index int) {
	candidates := w.modelsDevCandidates.GetUntracked()
	if index < 0 || index >= len(candidates) {
		return
	}
	w.modelsDevSelected.Set(index)
}

func (w *workspace) confirmModelsDevCandidate() {
	candidates := w.modelsDevCandidates.GetUntracked()
	selected := w.modelsDevSelected.GetUntracked()
	if selected < 0 || selected >= len(candidates) {
		return
	}
	meta := candidates[selected].Meta
	w.applyModelsDevMetaToTarget(meta)
	w.closeModelsDevDialog()
}

// ---------------------------------------------------------------------------
// 应用到工具目标选择
// ---------------------------------------------------------------------------

func (w *workspace) openApplyTargets(providerID string) {
	if w.runningAction.GetUntracked() {
		return
	}
	state := w.state.GetUntracked()
	if state == nil {
		return
	}
	found := false
	for _, provider := range state.Providers {
		if provider.ID == providerID {
			found = true
			break
		}
	}
	if !found {
		return
	}
	w.closeToolsDrawer()
	if w.applyOpen.GetUntracked() {
		w.closeApplyDialog()
	}
	if w.syncOpen.GetUntracked() {
		w.closeSyncDialog()
	}
	w.targetSelected.Set([]providerTarget{})
	w.targetProviderID.Set(providerID)
	w.targetOpen.Set(true)
}

func (w *workspace) closeApplyTargetsDialog() {
	w.targetOpen.Set(false)
	w.targetSelected.Set([]providerTarget{})
	if w.applyOpen.GetUntracked() {
		w.closeApplyDialog()
	}
	if w.syncOpen.GetUntracked() {
		w.closeSyncDialog()
	}
}

func (w *workspace) applyTargetProvider() *domain.ProviderView {
	state := w.state.Get()
	if state == nil {
		return nil
	}
	providerID := w.targetProviderID.Get()
	for i := range state.Providers {
		if state.Providers[i].ID == providerID {
			copyProvider := state.Providers[i]
			return &copyProvider
		}
	}
	return nil
}

func (w *workspace) toggleTarget(target providerTarget, checked bool) {
	state := w.state.GetUntracked()
	provider := w.applyTargetProvider()
	if state == nil || provider == nil {
		return
	}
	current := w.targetSelected.GetUntracked()
	set := map[providerTarget]bool{}
	for _, item := range current {
		set[item] = true
	}
	if checked {
		allowed := false
		for _, row := range providerApplyTargets(*state, *provider) {
			if targetOfState(row.AppState) == target && len(row.Blockers) == 0 {
				allowed = true
				break
			}
		}
		if !allowed {
			return
		}
		set[target] = true
	} else {
		delete(set, target)
	}
	next := make([]providerTarget, 0, len(set))
	for _, appState := range state.Apps {
		if target := targetOfState(appState); set[target] {
			next = append(next, target)
		}
	}
	w.targetSelected.Set(next)
}

func (w *workspace) batchSelectedTargets() []providerTarget {
	state := w.state.Get()
	provider := w.applyTargetProvider()
	if state == nil || provider == nil {
		return []providerTarget{}
	}
	selected := w.targetSelected.Get()
	set := map[providerTarget]bool{}
	for _, target := range selected {
		set[target] = true
	}
	out := make([]providerTarget, 0)
	for _, row := range providerApplyTargets(*state, *provider) {
		if target := targetOfState(row.AppState); len(row.Blockers) == 0 && set[target] {
			out = append(out, target)
		}
	}
	return out
}

func (w *workspace) openBatchApplyFromTargets() {
	targets := w.batchSelectedTargets()
	if len(targets) == 0 {
		return
	}
	w.openBatchApply(w.targetProviderID.GetUntracked(), targets)
}

// ---------------------------------------------------------------------------
// 单工具应用弹窗
// ---------------------------------------------------------------------------

func providerById(state *domain.ProvidersState, providerID string) *domain.ProviderView {
	if state == nil {
		return nil
	}
	for i := range state.Providers {
		if state.Providers[i].ID == providerID {
			copyProvider := state.Providers[i]
			return &copyProvider
		}
	}
	return nil
}

func (w *workspace) openApplyDialog(target providerTarget, providerID string) {
	if w.runningAction.GetUntracked() {
		return
	}
	state := w.state.GetUntracked()
	if state == nil {
		return
	}
	provider := providerById(state, providerID)
	if provider == nil {
		return
	}
	appState := findAppState(state, target.App, target.Profile)
	selection := initialApplySelection(appState, *provider)
	w.syncSeq.Invalidate()
	w.applyProviderID.Set(providerID)
	w.applyTarget.Set(target)
	w.showWarningNotice("provider-apply-warnings", nil)
	w.applyPreview.Set(nil)
	w.applyPreviewError.Set("")
	w.applyPreviewLoading.Set(false)
	modelIDs := make([]string, len(selection.ModelIDs))
	copy(modelIDs, selection.ModelIDs)
	w.applySelected.Set(modelIDs)
	w.applyDefaultModel.Set(selection.DefaultModelID)
	targetStates := []domain.ProviderAppState{}
	if appState != nil {
		targetStates = append(targetStates, *appState)
	}
	w.applyModelLevels.Set(initialModelReasoningLevels(*provider, targetStates))
	level := ""
	if selection.DefaultReasoningLevel != nil {
		level = string(*selection.DefaultReasoningLevel)
	}
	w.applyDefaultLevel.Set(level)
	w.applyOpen.Set(true)
	w.runApplyPreview()
}

func (w *workspace) closeApplyDialog() {
	w.applyOpen.Set(false)
	w.applySeq.Invalidate()
	w.applyPreviewLoading.Set(false)
	w.applyPreview.Set(nil)
	w.applyPreviewError.Set("")
	w.applySelected.Set([]string{})
	w.applyDefaultModel.Set("")
	w.applyDefaultLevel.Set("")
	w.applyModelLevels.Set(map[string]domain.ReasoningLevel{})
	w.showWarningNotice("provider-apply-warnings", nil)
}

func levelFromString(value string) *domain.ReasoningLevel {
	if value == "" {
		return nil
	}
	level := domain.ReasoningLevel(value)
	return &level
}

func (w *workspace) currentApplyInputSnapshot() (domain.ApplyProviderInput, bool) {
	state := w.state.GetUntracked()
	provider := providerById(state, w.applyProviderID.GetUntracked())
	if state == nil || provider == nil {
		return domain.ApplyProviderInput{}, false
	}
	target := w.applyTarget.GetUntracked()
	appState := findAppState(state, target.App, target.Profile)
	selection := applySelection{
		ModelIDs:              w.applySelected.GetUntracked(),
		DefaultModelID:        w.applyDefaultModel.GetUntracked(),
		DefaultReasoningLevel: levelFromString(w.applyDefaultLevel.GetUntracked()),
		ModelReasoningLevels:  w.applyModelLevels.GetUntracked(),
	}
	return providerApplyInput(appState, *provider, target, selection), true
}

func (w *workspace) runApplyPreview() {
	if !w.applyOpen.GetUntracked() {
		return
	}
	input, ok := w.currentApplyInputSnapshot()
	if !ok {
		w.applyPreview.Set(nil)
		w.applyPreviewError.Set("生成预览失败。")
		w.applyPreviewLoading.Set(false)
		w.showWarningNotice("provider-apply-warnings", nil)
		return
	}
	seq := w.applySeq.Next()
	w.applyPreviewLoading.Set(true)
	w.applyPreviewError.Set("")
	go func() {
		result, err := w.api.PreviewProviderApply(input)
		w.cx.Post(func() {
			if !w.applyOpen.GetUntracked() || !w.applySeq.Is(seq) {
				return
			}
			w.applyPreviewLoading.Set(false)
			if err != nil {
				w.applyPreview.Set(nil)
				w.applyPreviewError.Set(shared.ExtractErrorMessage(err, "生成预览失败。"))
				w.showWarningNotice("provider-apply-warnings", nil)
				return
			}
			if result == nil {
				w.applyPreview.Set(nil)
				w.applyPreviewError.Set("生成预览失败。")
				w.showWarningNotice("provider-apply-warnings", nil)
				return
			}
			w.applyPreview.Set(result)
			w.applyPreviewError.Set("")
			w.showWarningNotice("provider-apply-warnings", result.Warnings)
		})
	}()
}

func (w *workspace) setApplySelection(ids []string) {
	if !w.applyOpen.GetUntracked() {
		return
	}
	copyIDs := make([]string, len(ids))
	copy(copyIDs, ids)
	w.applySelected.Set(copyIDs)
	w.applyDefaultModel.Set(defaultModelInSelection(w.applyDefaultModel.GetUntracked(), copyIDs))
	w.runApplyPreview()
}

func setModelReasoningLevelValue(levels *core.Signal[map[string]domain.ReasoningLevel], modelID, value string) {
	next := map[string]domain.ReasoningLevel{}
	maps.Copy(next, levels.GetUntracked())
	next[modelID] = domain.ReasoningLevel(value)
	levels.Set(next)
}

func (w *workspace) setApplyModelLevel(modelID string, value string) {
	if !w.applyOpen.GetUntracked() {
		return
	}
	setModelReasoningLevelValue(w.applyModelLevels, modelID, value)
	w.runApplyPreview()
}

func (w *workspace) applyCurrentBlockers() []string {
	state := w.state.Get()
	provider := providerById(state, w.applyProviderID.Get())
	if state == nil || provider == nil {
		return []string{}
	}
	target := w.applyTarget.Get()
	appState := findAppState(state, target.App, target.Profile)
	if appState == nil {
		return []string{}
	}
	return applyBlockers(*appState, *provider, w.applySelected.Get())
}

func (w *workspace) applyConfirmable() bool {
	if w.runningAction.Get() || w.applyPreviewLoading.Get() || w.applyPreview.Get() == nil {
		return false
	}
	return len(w.applyCurrentBlockers()) == 0
}

func (w *workspace) confirmApply() {
	if !w.applyConfirmable() {
		return
	}
	input, ok := w.currentApplyInputSnapshot()
	if !ok {
		return
	}
	target := providerTarget{App: input.App, Profile: input.Profile}
	previewWarnings := []string{}
	if preview := w.applyPreview.GetUntracked(); preview != nil {
		previewWarnings = preview.Warnings
	}
	runProvidersAction(w, actionOptions[domain.ProviderMutationResult]{
		Action:       func() (domain.ProviderMutationResult, error) { return w.api.ApplyProviderToApp(input) },
		ReloadTarget: target,
		Error:        "应用失败。",
		OnSuccess: func(result domain.ProviderMutationResult) {
			merged := mergeWarningLines(previewWarnings, result.Warnings)
			w.closeApplyDialog()
			w.showWarningNotice("provider-apply-warnings", merged)
		},
		OnError: func(message string) { w.notifier.Error("provider-apply-error", message) },
	})
}

// ---------------------------------------------------------------------------
// 同步模型 / 批量应用
// ---------------------------------------------------------------------------

func (w *workspace) openSyncForProvider(providerID string) {
	if w.runningAction.GetUntracked() {
		return
	}
	state := w.state.GetUntracked()
	if state == nil {
		return
	}
	provider := providerById(state, providerID)
	if provider == nil {
		return
	}
	targets := providerSyncTargets(providerSyncApps(*state, *provider))
	if len(targets.Targets) == 0 {
		return
	}
	initial := initialSyncSelection(*state, *provider, targets.Targets)
	w.openSyncDialog(providerID, "sync", targets.Targets, targets.SkipLines, initial)
}

func (w *workspace) openBatchApply(providerID string, targets []providerTarget) {
	if w.runningAction.GetUntracked() {
		return
	}
	state := w.state.GetUntracked()
	if state == nil {
		return
	}
	provider := providerById(state, providerID)
	if provider == nil || len(targets) == 0 {
		return
	}
	initial := make([]string, 0, len(provider.Models))
	for _, model := range provider.Models {
		initial = append(initial, model.ID)
	}
	w.openSyncDialog(providerID, "apply", targets, []string{}, initial)
}

func (w *workspace) openSyncDialog(providerID, mode string, targets []providerTarget, skipLines, initial []string) {
	w.syncSeq.Invalidate()
	w.syncProviderID.Set(providerID)
	w.syncMode.Set(mode)
	targetsCopy := make([]providerTarget, len(targets))
	copy(targetsCopy, targets)
	w.syncTargets.Set(targetsCopy)
	skipCopy := make([]string, len(skipLines))
	copy(skipCopy, skipLines)
	w.syncSkipLines.Set(skipCopy)
	selectedCopy := make([]string, len(initial))
	copy(selectedCopy, initial)
	w.syncSelected.Set(selectedCopy)
	state := w.state.GetUntracked()
	if provider := providerById(state, providerID); provider != nil {
		w.syncModelLevels.Set(initialModelReasoningLevels(*provider, appStatesForTargets(state, targets)))
	} else {
		w.syncModelLevels.Set(map[string]domain.ReasoningLevel{})
	}
	w.syncPreviews.Set([]domain.ProviderApplyPreview{})
	w.syncPreviewError.Set("")
	w.syncPreviewLoading.Set(false)
	w.syncResultWarnings = nil
	w.syncOpen.Set(true)
	w.runSyncPreview()
}

func (w *workspace) closeSyncDialog() {
	if len(w.syncResultWarnings) == 0 {
		w.showWarningNotice("provider-sync-warnings", nil)
	}
	w.syncOpen.Set(false)
	w.syncSeq.Invalidate()
	w.syncPreviewLoading.Set(false)
	w.syncPreviewError.Set("")
	w.syncPreviews.Set([]domain.ProviderApplyPreview{})
	w.syncSelected.Set([]string{})
	w.syncModelLevels.Set(map[string]domain.ReasoningLevel{})
	w.syncResultWarnings = nil
}

func (w *workspace) runSyncPreview() {
	if !w.syncOpen.GetUntracked() {
		return
	}
	state := w.state.GetUntracked()
	provider := providerById(state, w.syncProviderID.GetUntracked())
	targets := w.syncTargets.GetUntracked()
	selected := w.syncSelected.GetUntracked()
	if state == nil || provider == nil || len(targets) == 0 || len(selected) == 0 {
		w.syncSeq.Invalidate()
		w.syncPreviewLoading.Set(false)
		w.syncPreviewError.Set("")
		w.syncPreviews.Set([]domain.ProviderApplyPreview{})
		w.showWarningNotice("provider-sync-warnings", w.syncResultWarnings)
		return
	}
	modelLevels := w.syncModelLevels.GetUntracked()
	inputs := make([]domain.ApplyProviderInput, 0, len(targets))
	for _, target := range targets {
		inputs = append(inputs, providerSyncInput(*state, *provider, target, selected, modelLevels))
	}
	resultWarnings := append([]string(nil), w.syncResultWarnings...)
	seq := w.syncSeq.Next()
	w.syncPreviewLoading.Set(true)
	w.syncPreviewError.Set("")
	go func() {
		results := make([]domain.ProviderApplyPreview, 0, len(inputs))
		var err error
		for _, input := range inputs {
			var result *domain.ProviderApplyPreview
			result, err = w.api.PreviewProviderApply(input)
			if err != nil {
				break
			}
			if result == nil {
				err = fmt.Errorf("生成预览失败。")
				break
			}
			results = append(results, *result)
		}
		w.cx.Post(func() {
			if !w.syncOpen.GetUntracked() || !w.syncSeq.Is(seq) {
				return
			}
			w.syncPreviewLoading.Set(false)
			if err != nil {
				w.syncPreviews.Set([]domain.ProviderApplyPreview{})
				w.syncPreviewError.Set(shared.ExtractErrorMessage(err, "生成预览失败。"))
				w.showWarningNotice("provider-sync-warnings", resultWarnings)
				return
			}
			w.syncPreviews.Set(results)
			w.syncPreviewError.Set("")
			w.showWarningNotice("provider-sync-warnings", mergeWarningLines(previewWarningLines(results), resultWarnings))
		})
	}()
}

func mergeWarningLines(groups ...[]string) []string {
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, group := range groups {
		for _, line := range group {
			if line == "" || seen[line] {
				continue
			}
			seen[line] = true
			out = append(out, line)
		}
	}
	return out
}

func previewWarningLines(previews []domain.ProviderApplyPreview) []string {
	lines := make([]string, 0)
	prefixTarget := len(previews) > 1
	for _, preview := range previews {
		label := targetOfPreview(preview).label()
		for _, warning := range preview.Warnings {
			if prefixTarget {
				lines = append(lines, label+"："+warning)
			} else {
				lines = append(lines, warning)
			}
		}
	}
	return mergeWarningLines(lines)
}

func (w *workspace) showWarningNotice(id string, lines []string) {
	text := strings.Join(mergeWarningLines(lines), "\n")
	if text == "" {
		w.notifier.Dismiss(id)
		return
	}
	w.notifier.Warning(id, text)
}

func (w *workspace) setSyncSelection(ids []string) {
	if !w.syncOpen.GetUntracked() {
		return
	}
	copyIDs := make([]string, len(ids))
	copy(copyIDs, ids)
	w.syncSelected.Set(copyIDs)
	w.syncResultWarnings = nil
	w.runSyncPreview()
}

func (w *workspace) setSyncModelLevel(modelID string, value string) {
	if !w.syncOpen.GetUntracked() {
		return
	}
	setModelReasoningLevelValue(w.syncModelLevels, modelID, value)
	w.syncResultWarnings = nil
	w.runSyncPreview()
}

func (w *workspace) syncConfirmable() bool {
	return !w.runningAction.Get() && len(w.syncSelected.Get()) > 0 &&
		len(w.syncPreviews.Get()) > 0 && !w.syncPreviewLoading.Get()
}

type syncOutcome struct {
	synced   []string
	failures []string
	warnings []string
}

func (w *workspace) confirmSync() {
	if !w.syncConfirmable() {
		return
	}
	state := w.state.GetUntracked()
	providerID := w.syncProviderID.GetUntracked()
	provider := providerById(state, providerID)
	if state == nil || provider == nil {
		return
	}
	providerCopy := *provider
	targets := make([]providerTarget, len(w.syncTargets.GetUntracked()))
	copy(targets, w.syncTargets.GetUntracked())
	skipLines := make([]string, len(w.syncSkipLines.GetUntracked()))
	copy(skipLines, w.syncSkipLines.GetUntracked())
	selected := make([]string, len(w.syncSelected.GetUntracked()))
	copy(selected, w.syncSelected.GetUntracked())
	modelLevels := w.syncModelLevels.GetUntracked()
	mode := w.syncMode.GetUntracked()
	verb := "同步"
	if mode == "apply" {
		verb = "应用"
	}
	inputs := make([]domain.ApplyProviderInput, 0, len(targets))
	for _, target := range targets {
		inputs = append(inputs, providerSyncInput(*state, providerCopy, target, selected, modelLevels))
	}
	previewLines := previewWarningLines(w.syncPreviews.GetUntracked())
	multiTarget := len(targets) > 1
	runProvidersAction(w, actionOptions[syncOutcome]{
		Action: func() (syncOutcome, error) {
			synced := make([]string, 0, len(targets))
			failures := make([]string, 0)
			resultWarnings := make([]string, 0)
			for i, input := range inputs {
				target := targets[i]
				label := target.label()
				result, err := w.api.ApplyProviderToApp(input)
				if err != nil {
					failures = append(failures, fmt.Sprintf("%s：%s", label, shared.ExtractErrorMessage(err, verb+"失败。")))
					continue
				}
				synced = append(synced, label)
				for _, warning := range result.Warnings {
					if multiTarget {
						resultWarnings = append(resultWarnings, label+"："+warning)
					} else {
						resultWarnings = append(resultWarnings, warning)
					}
				}
			}
			return syncOutcome{synced: synced, failures: failures, warnings: resultWarnings}, nil
		},
		Reload: true,
		Error:  verb + "失败。",
		OnError: func(message string) {
			w.notifier.Error("provider-sync-error", message)
		},
		OnSuccess: func(outcome syncOutcome) {
			merged := mergeWarningLines(previewLines, outcome.warnings)
			if len(outcome.failures) == 0 {
				w.closeSyncDialog()
				w.showWarningNotice("provider-sync-warnings", merged)
				return
			}
			w.syncResultWarnings = append([]string(nil), outcome.warnings...)
			w.showWarningNotice("provider-sync-warnings", merged)
			w.notifier.Error("provider-sync-error", providerSyncResultText(outcome.synced, outcome.failures, skipLines, verb))
			w.runSyncPreview()
		},
	})
}

// ---------------------------------------------------------------------------
// 工具配置抽屉
// ---------------------------------------------------------------------------

func (w *workspace) openToolsDrawer(focus providerTarget) {
	w.toolsQuery.Set("")
	w.toolsStatus.Set("all")
	w.removeOpen.Set(false)
	w.removeEntryKey.Set("")
	w.removeProviderID.Set("")
	w.removeTarget.Set(providerTarget{})
	w.toolsFocus.Set(focus)
	w.toolsOpen.Set(true)
}

func (w *workspace) closeToolsDrawer() {
	w.toolsOpen.Set(false)
	w.toolsFocus.Set(providerTarget{})
	w.toolsQuery.Set("")
	w.toolsStatus.Set("all")
	w.removeOpen.Set(false)
	w.removeEntryKey.Set("")
	w.removeProviderID.Set("")
	w.removeTarget.Set(providerTarget{})
}

func (w *workspace) setToolsQuery(value string) {
	w.toolsQuery.Set(value)
}

func (w *workspace) setToolsStatus(value string) {
	w.toolsStatus.Set(value)
}

func (w *workspace) saveToolDefault(target providerTarget, input toolDefaultInput) {
	full := domain.ApplyProviderInput{
		ProviderID: input.ProviderID, App: target.App, Profile: target.Profile, ModelIDs: input.ModelIDs,
		DefaultModelID: input.DefaultModelID, DefaultReasoningLevel: input.DefaultReasoningLevel,
	}
	key := target.key()
	runProvidersAction(w, actionOptions[domain.ProviderMutationResult]{
		Action:       func() (domain.ProviderMutationResult, error) { return w.api.ApplyProviderToApp(full) },
		ReloadTarget: target,
		Error:        "保存失败。",
		OnSuccess: func(result domain.ProviderMutationResult) {
			if len(result.Warnings) > 0 {
				w.notifier.Warning("provider-tool-default-warnings-"+key, strings.Join(result.Warnings, "\n"))
			}
		},
		OnError: func(message string) {
			w.notifier.Error("provider-tool-default-error-"+key, message)
		},
	})
}

func (w *workspace) setToolDefaultModel(target providerTarget, value string) {
	state := w.state.GetUntracked()
	if state == nil {
		return
	}
	appState := findAppState(state, target.App, target.Profile)
	if appState == nil {
		return
	}
	options := toolDefaultModelOptions(*appState, state.Providers)
	for _, option := range options {
		if option.Value == value {
			w.saveToolDefault(target, toolDefaultModelInput(*appState, option))
			return
		}
	}
}

func (w *workspace) setToolDefaultReasoning(target providerTarget, value string) {
	state := w.state.GetUntracked()
	if state == nil {
		return
	}
	appState := findAppState(state, target.App, target.Profile)
	if appState == nil {
		return
	}
	input := toolDefaultReasoningInput(*appState, value)
	if input == nil {
		return
	}
	w.saveToolDefault(target, *input)
}

func (w *workspace) requestRemoveManaged(target providerTarget, providerID, entryKey string) {
	w.removeExternal.Set(false)
	w.removeTarget.Set(target)
	w.removeProviderID.Set(providerID)
	w.removeEntryKey.Set(entryKey)
	w.removeOpen.Set(true)
}

func (w *workspace) requestRemoveExternal(target providerTarget, entryKey string) {
	w.removeExternal.Set(true)
	w.removeTarget.Set(target)
	w.removeProviderID.Set("")
	w.removeEntryKey.Set(entryKey)
	w.removeOpen.Set(true)
}

func (w *workspace) closeRemoveDialog() {
	w.removeOpen.Set(false)
	w.removeEntryKey.Set("")
	w.removeProviderID.Set("")
	w.removeTarget.Set(providerTarget{})
	w.removeExternal.Set(false)
}

func (w *workspace) confirmRemove() {
	if w.runningAction.GetUntracked() || !w.removeOpen.GetUntracked() {
		return
	}
	external := w.removeExternal.GetUntracked()
	target := w.removeTarget.GetUntracked()
	providerID := w.removeProviderID.GetUntracked()
	entryKey := w.removeEntryKey.GetUntracked()
	action := func() (domain.ProviderMutationResult, error) {
		if external {
			return w.api.RemoveExternalEntry(string(target.App), target.Profile, entryKey)
		}
		return w.api.RemoveProviderFromApp(providerID, string(target.App), target.Profile)
	}
	runProvidersAction(w, actionOptions[domain.ProviderMutationResult]{
		Action:       action,
		ReloadTarget: target,
		Error:        "删除失败。",
		OnError:      func(message string) { w.notifier.Error("provider-remove-error", message) },
		OnSuccess:    func(domain.ProviderMutationResult) { w.closeRemoveDialog() },
	})
}

func sortedProvidersFiltered(state *domain.ProvidersState, query string) []domain.ProviderView {
	if state == nil {
		return nil
	}
	providers := make([]domain.ProviderView, len(state.Providers))
	copy(providers, state.Providers)
	sort.SliceStable(providers, func(i, j int) bool { return providers[i].ID < providers[j].ID })
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return providers
	}
	out := make([]domain.ProviderView, 0, len(providers))
	for _, provider := range providers {
		haystack := strings.ToLower(strings.Join([]string{
			provider.Label, provider.ID, provider.BaseURL, protocolLabel(provider.Protocol),
		}, " "))
		if strings.Contains(haystack, q) {
			out = append(out, provider)
		}
	}
	return out
}

// 供测试与工具抽屉复用：当前工具卡片里 provider 的展示标签。
func entryPrimaryLabel(entry domain.ProviderAppEntry, providers []domain.ProviderView) string {
	if entry.Status == domain.EntryStatusExternal {
		if entry.Label != nil {
			return *entry.Label
		}
		return "外部配置"
	}
	if label := entryProviderLabel(entry, providers); label != nil {
		return *label
	}
	return entry.Key
}
