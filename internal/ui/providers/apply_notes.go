package providers

import (
	domain "reins/internal/providers"
)

// providerApplyNotesByTarget：按目标 key 汇总 appState.applyNotes，供变更预览
// 在各 agent 分组名后贴身展示（不放在弹窗顶部）。
func providerApplyNotesByTarget(state *domain.ProvidersState, targets []providerTarget) map[string][]string {
	notes := map[string][]string{}
	if state == nil {
		return notes
	}
	for _, target := range targets {
		if appState := findAppState(state, target.App, target.Profile); appState != nil && len(appState.ApplyNotes) > 0 {
			notes[target.key()] = append([]string(nil), appState.ApplyNotes...)
		}
	}
	return notes
}
