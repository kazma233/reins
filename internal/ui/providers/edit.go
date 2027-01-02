package providers

import (
	"strings"

	domain "reins/internal/providers"
)

func (w *pane) closeEditSubdialogs() {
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

func (w *pane) openCreateProvider() {
	w.closeEditSubdialogs()
	form := emptyProviderForm()
	w.editForm.Set(&form)
	w.editCreating.Set(true)
	w.editStep.Set(1)
	w.editKeyPresent.Set(false)
	w.editOpen.Set(true)
}

func (w *pane) openEditProvider(providerID string) {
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

func (w *pane) closeEditDialog() {
	w.editOpen.Set(false)
	w.closeEditSubdialogs()
}

func (w *pane) confirmEditProvider() {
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

func (w *pane) requestDeleteProviderFromEdit() {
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

func (w *pane) closeDeleteDialog() {
	w.deleteOpen.Set(false)
}

func (w *pane) confirmDeleteProvider() {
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
