package providers

import (
	"strings"

	domain "reins/internal/providers"
)

const manualModelsDevTarget = "__manual__"

// ---------------------------------------------------------------------------
// 手工新增模型
// ---------------------------------------------------------------------------

func (w *pane) openManualModelDialog() {
	if w.runningAction.GetUntracked() {
		return
	}
	draft := emptyModelForm("")
	w.manualDraft.Set(&draft)
	w.manualIDError.Set("")
	w.manualDuplicateID.Set("")
	w.manualOpen.Set(true)
}

func (w *pane) closeManualModelDialog() {
	w.manualOpen.Set(false)
	w.manualIDError.Set("")
	w.manualDuplicateID.Set("")
	if w.modelsDevOpen.GetUntracked() && w.modelsDevTargetKey.GetUntracked() == manualModelsDevTarget {
		w.closeModelsDevDialog()
	}
}

func (w *pane) updateManualDraft(fn func(*ProviderModelForm)) {
	current := w.manualDraft.GetUntracked()
	if current == nil {
		return
	}
	next := current.clone()
	fn(&next)
	w.manualDraft.Set(&next)
}

func (w *pane) setManualID(value string) {
	w.updateManualDraft(func(m *ProviderModelForm) { m.ID = value })
	w.manualIDError.Set("")
}

func (w *pane) setManualLabel(value string) {
	w.updateManualDraft(func(m *ProviderModelForm) { m.Label = value })
}

func (w *pane) setManualContextWindow(value *int64) {
	w.updateManualDraft(func(m *ProviderModelForm) { m.ContextWindow = cloneInt64Ptr(value) })
}

func (w *pane) setManualMaxOutputTokens(value *int64) {
	w.updateManualDraft(func(m *ProviderModelForm) { m.MaxOutputTokens = cloneInt64Ptr(value) })
}

func (w *pane) setManualSupportsImages(value *bool) {
	w.updateManualDraft(func(m *ProviderModelForm) { m.SupportsImages = value })
}

func (w *pane) setManualReasoning(value *bool) {
	w.updateManualDraft(func(m *ProviderModelForm) { applyReasoningTriState(m, value) })
}

func (w *pane) setManualReasoningLevels(levels []domain.ReasoningLevel) {
	w.updateManualDraft(func(m *ProviderModelForm) { m.ReasoningLevels = cloneReasoningLevels(levels) })
}

func (w *pane) closeManualDuplicateDialog() {
	w.manualDuplicateID.Set("")
}

func (w *pane) manualModelsDevProviderID() string {
	form := w.editForm.GetUntracked()
	if form == nil {
		return ""
	}
	if form.OriginalProviderID != nil {
		return strings.TrimSpace(*form.OriginalProviderID)
	}
	return strings.TrimSpace(form.ProviderID)
}

func (w *pane) confirmManualModel() {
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
