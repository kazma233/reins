package providers

import (
	"strings"

	domain "reins/internal/providers"
)

// ---------------------------------------------------------------------------
// 工具配置抽屉
// ---------------------------------------------------------------------------

func (w *pane) openToolsDrawer(focus providerTarget) {
	w.toolsQuery.Set("")
	w.toolsStatus.Set("all")
	w.removeOpen.Set(false)
	w.removeEntryKey.Set("")
	w.removeProviderID.Set("")
	w.removeTarget.Set(providerTarget{})
	w.toolsFocus.Set(focus)
	w.toolsOpen.Set(true)
}

func (w *pane) closeToolsDrawer() {
	w.toolsOpen.Set(false)
	w.toolsFocus.Set(providerTarget{})
	w.toolsQuery.Set("")
	w.toolsStatus.Set("all")
	w.removeOpen.Set(false)
	w.removeEntryKey.Set("")
	w.removeProviderID.Set("")
	w.removeTarget.Set(providerTarget{})
}

func (w *pane) setToolsQuery(value string) {
	w.toolsQuery.Set(value)
}

func (w *pane) setToolsStatus(value string) {
	w.toolsStatus.Set(value)
}

func (w *pane) saveToolDefault(target providerTarget, input toolDefaultInput) {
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

func (w *pane) setToolDefaultModel(target providerTarget, value string) {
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

func (w *pane) setToolDefaultReasoning(target providerTarget, value string) {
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
