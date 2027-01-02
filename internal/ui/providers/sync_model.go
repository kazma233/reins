package providers

import (
	"fmt"
	"strings"

	domain "reins/internal/providers"
)

type providerSyncApp struct {
	Target   providerTarget
	Blockers []string
}

func providerSyncApps(state domain.ProvidersState, provider domain.ProviderView) []providerSyncApp {
	apps := make([]providerSyncApp, 0)
	for _, appState := range state.Apps {
		if len(entriesForProvider(appState, provider.ID)) == 0 {
			continue
		}
		apps = append(apps, providerSyncApp{Target: targetOfState(appState), Blockers: applyPrerequisites(appState, provider)})
	}
	return apps
}

func initialSyncSelection(state domain.ProvidersState, provider domain.ProviderView, targets []providerTarget) []string {
	catalog := provider.Models
	catalogSet := map[string]bool{}
	for _, model := range catalog {
		catalogSet[model.ID] = true
	}
	seen := map[string]bool{}
	selected := make([]string, 0)
	for _, target := range targets {
		appState := findAppState(&state, target.App, target.Profile)
		if appState == nil {
			continue
		}
		for _, entry := range entriesForProvider(*appState, provider.ID) {
			for _, modelID := range entry.ModelIDs {
				if catalogSet[modelID] && !seen[modelID] {
					seen[modelID] = true
					selected = append(selected, modelID)
				}
			}
		}
	}
	if len(selected) > 0 {
		return selected
	}
	out := make([]string, 0, len(catalog))
	for _, model := range catalog {
		out = append(out, model.ID)
	}
	return out
}

func providerSyncInput(state domain.ProvidersState, provider domain.ProviderView, target providerTarget, modelIDs []string, modelLevels map[string]domain.ReasoningLevel) domain.ApplyProviderInput {
	appState := findAppState(&state, target.App, target.Profile)
	current := initialApplySelection(appState, provider)
	copyIDs := make([]string, len(modelIDs))
	copy(copyIDs, modelIDs)
	var level *domain.ReasoningLevel
	if current.DefaultReasoningLevel != nil {
		v := *current.DefaultReasoningLevel
		level = &v
	}
	return domain.ApplyProviderInput{
		ProviderID: provider.ID, App: target.App, Profile: target.Profile, ModelIDs: copyIDs,
		DefaultModelID:        defaultModelInSelection(current.DefaultModelID, modelIDs),
		DefaultReasoningLevel: level,
		ModelReasoningLevels:  modelReasoningLevelsForIDs(modelLevels, copyIDs),
		PreserveDefaultModel:  true,
	}
}

type providerSyncTargetsResult struct {
	Targets     []providerTarget
	SkipLines   []string
	ButtonTitle string
}

func providerSyncTargets(apps []providerSyncApp) providerSyncTargetsResult {
	targets := make([]providerTarget, 0)
	skipLines := make([]string, 0)
	for _, item := range apps {
		if len(item.Blockers) == 0 {
			targets = append(targets, item.Target)
			continue
		}
		reason := strings.TrimRight(strings.Join(item.Blockers, ""), "。")
		skipLines = append(skipLines, fmt.Sprintf("%s（%s）", item.Target.label(), reason))
	}
	if len(apps) == 0 {
		return providerSyncTargetsResult{Targets: targets, SkipLines: skipLines, ButtonTitle: "尚未应用到任何工具。"}
	}
	if len(targets) == 0 {
		return providerSyncTargetsResult{Targets: targets, SkipLines: skipLines, ButtonTitle: fmt.Sprintf("无法同步：%s。", strings.Join(skipLines, "；"))}
	}
	return providerSyncTargetsResult{Targets: targets, SkipLines: skipLines, ButtonTitle: ""}
}

func providerSyncResultText(synced, failures, skipLines []string, verb string) string {
	apply := verb == "apply" || verb == "应用"
	done, none, skipped := "已同步到", "没有可同步的工具", "未同步"
	if apply {
		done, none, skipped = "已应用到", "没有可应用的工具", "未应用"
	}
	parts := make([]string, 0, 3)
	if len(synced) > 0 {
		parts = append(parts, done+" "+strings.Join(synced, "、"))
	} else {
		parts = append(parts, none)
	}
	if len(skipLines) > 0 {
		parts = append(parts, skipped+"："+strings.Join(skipLines, "；"))
	}
	if len(failures) > 0 {
		parts = append(parts, "失败："+strings.Join(failures, "；"))
	}
	return strings.Join(parts, "；") + "。"
}
