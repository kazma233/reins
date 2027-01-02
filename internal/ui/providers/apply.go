package providers

import (
	"maps"

	"github.com/nsgo-dev/nsgo/core"

	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

// ---------------------------------------------------------------------------
// 应用到工具目标选择
// ---------------------------------------------------------------------------

func (w *pane) openApplyTargets(providerID string) {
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

func (w *pane) closeApplyTargetsDialog() {
	w.targetOpen.Set(false)
	w.targetSelected.Set([]providerTarget{})
	if w.applyOpen.GetUntracked() {
		w.closeApplyDialog()
	}
	if w.syncOpen.GetUntracked() {
		w.closeSyncDialog()
	}
}

func (w *pane) applyTargetProvider() *domain.ProviderView {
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

func (w *pane) toggleTarget(target providerTarget, checked bool) {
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

func (w *pane) batchSelectedTargets() []providerTarget {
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

func (w *pane) openBatchApplyFromTargets() {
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

func (w *pane) openApplyDialog(target providerTarget, providerID string) {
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

func (w *pane) closeApplyDialog() {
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

func (w *pane) currentApplyInputSnapshot() (domain.ApplyProviderInput, bool) {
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

func (w *pane) runApplyPreview() {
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

func (w *pane) setApplySelection(ids []string) {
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

func (w *pane) setApplyModelLevel(modelID string, value string) {
	if !w.applyOpen.GetUntracked() {
		return
	}
	setModelReasoningLevelValue(w.applyModelLevels, modelID, value)
	w.runApplyPreview()
}

func (w *pane) applyCurrentBlockers() []string {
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

func (w *pane) applyConfirmable() bool {
	if w.runningAction.Get() || w.applyPreviewLoading.Get() || w.applyPreview.Get() == nil {
		return false
	}
	return len(w.applyCurrentBlockers()) == 0
}

func (w *pane) confirmApply() {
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
