package providers

import (
	"strings"

	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

// ---------------------------------------------------------------------------
// models.dev 补全
// ---------------------------------------------------------------------------

func (w *pane) openModelsDevDialog(targetKey, providerID, modelID string) {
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

func (w *pane) retryModelsDevFetch() {
	if !w.modelsDevOpen.GetUntracked() {
		return
	}
	w.startModelsDevFetch()
}

func (w *pane) startModelsDevFetch() {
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

func (w *pane) applyModelsDevMetaToTarget(meta domain.ModelsDevMeta) {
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

func (w *pane) closeModelsDevDialog() {
	w.modelsDevOpen.Set(false)
	w.modelsDevSeq.Invalidate()
	w.modelsDevLoading.Set(false)
	w.modelsDevError.Set("")
	w.modelsDevCandidates.Set([]domain.ModelsDevCandidate{})
	w.modelsDevSelected.Set(0)
	w.modelsDevTargetKey.Set("")
}

func (w *pane) selectModelsDevCandidate(index int) {
	candidates := w.modelsDevCandidates.GetUntracked()
	if index < 0 || index >= len(candidates) {
		return
	}
	w.modelsDevSelected.Set(index)
}

func (w *pane) confirmModelsDevCandidate() {
	candidates := w.modelsDevCandidates.GetUntracked()
	selected := w.modelsDevSelected.GetUntracked()
	if selected < 0 || selected >= len(candidates) {
		return
	}
	meta := candidates[selected].Meta
	w.applyModelsDevMetaToTarget(meta)
	w.closeModelsDevDialog()
}
