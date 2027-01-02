package providers

import (
	"strings"

	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

// ---------------------------------------------------------------------------
// 从提供商拉取模型
// ---------------------------------------------------------------------------

func (w *pane) openFetchModelsDialog() {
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

func (w *pane) startFetchModels() {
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

func (w *pane) retryFetchModels() {
	w.startFetchModels()
}

func (w *pane) closeFetchModelsDialog() {
	w.fetchOpen.Set(false)
	w.fetchSeq.Invalidate()
	w.fetchLoading.Set(false)
	w.fetchError.Set("")
	w.fetchModels.Set([]domain.FetchedModel{})
	w.fetchURL.Set("")
	w.fetchAttempts.Set([]domain.FetchModelsAttempt{})
	w.fetchSelected.Set([]string{})
}

func (w *pane) setFetchSelected(ids []string) {
	copyIDs := make([]string, len(ids))
	copy(copyIDs, ids)
	w.fetchSelected.Set(copyIDs)
}

func (w *pane) selectedFetchedModels() []domain.FetchedModel {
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

func (w *pane) confirmFetchModels() {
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

func (w *pane) closeSkippedDialog() {
	w.skippedIDs.Set([]string{})
}
