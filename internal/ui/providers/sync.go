package providers

import (
	"fmt"
	"strings"

	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

// ---------------------------------------------------------------------------
// 同步模型 / 批量应用
// ---------------------------------------------------------------------------

func (w *pane) openSyncForProvider(providerID string) {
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

func (w *pane) openBatchApply(providerID string, targets []providerTarget) {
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

func (w *pane) openSyncDialog(providerID, mode string, targets []providerTarget, skipLines, initial []string) {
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

func (w *pane) closeSyncDialog() {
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

func (w *pane) runSyncPreview() {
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

func (w *pane) showWarningNotice(id string, lines []string) {
	text := strings.Join(mergeWarningLines(lines), "\n")
	if text == "" {
		w.notifier.Dismiss(id)
		return
	}
	w.notifier.Warning(id, text)
}

func (w *pane) setSyncSelection(ids []string) {
	if !w.syncOpen.GetUntracked() {
		return
	}
	copyIDs := make([]string, len(ids))
	copy(copyIDs, ids)
	w.syncSelected.Set(copyIDs)
	w.syncResultWarnings = nil
	w.runSyncPreview()
}

func (w *pane) setSyncModelLevel(modelID string, value string) {
	if !w.syncOpen.GetUntracked() {
		return
	}
	setModelReasoningLevelValue(w.syncModelLevels, modelID, value)
	w.syncResultWarnings = nil
	w.runSyncPreview()
}

func (w *pane) syncConfirmable() bool {
	return !w.runningAction.Get() && len(w.syncSelected.Get()) > 0 &&
		len(w.syncPreviews.Get()) > 0 && !w.syncPreviewLoading.Get()
}

type syncOutcome struct {
	synced   []string
	failures []string
	warnings []string
}

func (w *pane) confirmSync() {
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
