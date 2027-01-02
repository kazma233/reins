package providers

import (
	domain "reins/internal/providers"
)

func (w *pane) requestRemoveManaged(target providerTarget, providerID, entryKey string) {
	w.removeExternal.Set(false)
	w.removeTarget.Set(target)
	w.removeProviderID.Set(providerID)
	w.removeEntryKey.Set(entryKey)
	w.removeOpen.Set(true)
}

func (w *pane) requestRemoveExternal(target providerTarget, entryKey string) {
	w.removeExternal.Set(true)
	w.removeTarget.Set(target)
	w.removeProviderID.Set("")
	w.removeEntryKey.Set(entryKey)
	w.removeOpen.Set(true)
}

func (w *pane) closeRemoveDialog() {
	w.removeOpen.Set(false)
	w.removeEntryKey.Set("")
	w.removeProviderID.Set("")
	w.removeTarget.Set(providerTarget{})
	w.removeExternal.Set(false)
}

func (w *pane) confirmRemove() {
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
