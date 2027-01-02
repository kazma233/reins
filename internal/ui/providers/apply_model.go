package providers

import (
	"fmt"
	"slices"
	"strings"

	domain "reins/internal/providers"
)

func hasApiKey(provider domain.ProviderView) bool {
	return provider.APIKey != nil && strings.TrimSpace(*provider.APIKey) != ""
}

func unwrittenModelFieldsText(appState domain.ProviderAppState) *string {
	if len(appState.UnwrittenModelFields) == 0 {
		return nil
	}
	text := fmt.Sprintf("%s 不会写入这些模型元数据：%s；在模型里填写的对应值不会应用到该工具。",
		appLabel(appState.App), strings.Join(appState.UnwrittenModelFields, "、"))
	return &text
}

func applyPrerequisites(appState domain.ProviderAppState, provider domain.ProviderView) []string {
	blockers := make([]string, 0, 2)
	if !protocolCompatible(appState, provider) {
		blockers = append(blockers, fmt.Sprintf("%s 不支持协议 %s。", appLabel(appState.App), protocolLabel(provider.Protocol)))
	}
	if !hasApiKey(provider) {
		blockers = append(blockers, "尚未设置该提供商的 API Key。")
	}
	return blockers
}

func applyBlockers(appState domain.ProviderAppState, provider domain.ProviderView, selectedModelIDs []string) []string {
	blockers := applyPrerequisites(appState, provider)
	if len(selectedModelIDs) == 0 {
		blockers = append(blockers, "至少选择一个模型。")
	}
	return blockers
}

type providerApplyTargetStatus string

const (
	targetStatusApplied providerApplyTargetStatus = "applied"
	targetStatusDrifted providerApplyTargetStatus = "drifted"
	targetStatusNone    providerApplyTargetStatus = "none"
)

type providerApplyTarget struct {
	AppState               domain.ProviderAppState
	Status                 providerApplyTargetStatus
	Entry                  *domain.ProviderAppEntry
	Blockers               []string
	ReplacedProviderLabels []string
}

func providerApplyTargets(state domain.ProvidersState, provider domain.ProviderView) []providerApplyTarget {
	targets := make([]providerApplyTarget, 0, len(state.Apps))
	for _, appState := range state.Apps {
		if !protocolCompatible(appState, provider) {
			continue
		}
		entries := entriesForProvider(appState, provider.ID)
		var entry *domain.ProviderAppEntry
		if len(entries) > 0 {
			copyEntry := entries[0]
			entry = &copyEntry
		}
		status := targetStatusNone
		if entry != nil {
			if entry.Status == domain.EntryStatusDrifted {
				status = targetStatusDrifted
			} else {
				status = targetStatusApplied
			}
		}
		blockers := applyPrerequisites(appState, provider)
		if len(provider.Models) == 0 {
			blockers = append(blockers, "该提供商还没有模型。")
		}
		replaced := make([]string, 0)
		if !appState.Additive {
			seen := map[string]bool{}
			for _, item := range appState.Entries {
				if item.ProviderID == nil || *item.ProviderID == provider.ID || strings.TrimSpace(*item.ProviderID) == "" {
					continue
				}
				label := *item.ProviderID
				for _, candidate := range state.Providers {
					if candidate.ID == *item.ProviderID {
						label = candidate.Label
						break
					}
				}
				if !seen[label] {
					seen[label] = true
					replaced = append(replaced, label)
				}
			}
		}
		targets = append(targets, providerApplyTarget{
			AppState: appState, Status: status, Entry: entry, Blockers: blockers, ReplacedProviderLabels: replaced,
		})
	}
	return targets
}

func reasoningLevelChoices(appState domain.ProviderAppState, provider domain.ProviderView, selectedModelIDs []string, current *domain.ReasoningLevel) []domain.ReasoningLevel {
	if appState.Additive {
		levels := make([]domain.ReasoningLevel, len(appState.SupportedReasoningLevels))
		copy(levels, appState.SupportedReasoningLevels)
		if current != nil && !containsReasoningLevel(levels, *current) {
			levels = append(levels, *current)
		}
		return levels
	}
	selectedSet := map[string]bool{}
	for _, id := range selectedModelIDs {
		selectedSet[id] = true
	}
	var options []domain.ReasoningLevel
	hasOptions := false
	for _, model := range provider.Models {
		if !selectedSet[model.ID] {
			continue
		}
		modelOptions := reasoningLevelOptions(appState, model.ReasoningLevels)
		if !hasOptions {
			options = modelOptions
			hasOptions = true
			continue
		}
		allowed := map[domain.ReasoningLevel]bool{}
		for _, level := range modelOptions {
			allowed[level] = true
		}
		filtered := make([]domain.ReasoningLevel, 0, len(options))
		for _, level := range options {
			if allowed[level] {
				filtered = append(filtered, level)
			}
		}
		options = filtered
	}
	levels := make([]domain.ReasoningLevel, 0)
	if hasOptions {
		levels = options
	}
	if current != nil && !containsReasoningLevel(levels, *current) {
		levels = append(levels, *current)
	}
	return levels
}

func defaultModelInSelection(defaultModelID string, modelIDs []string) string {
	if slices.Contains(modelIDs, defaultModelID) {
		return defaultModelID
	}
	if len(modelIDs) > 0 {
		return modelIDs[0]
	}
	return ""
}

type applySelection struct {
	ModelIDs              []string
	DefaultModelID        string
	DefaultReasoningLevel *domain.ReasoningLevel
	ModelReasoningLevels  map[string]domain.ReasoningLevel
}

func initialApplySelection(appState *domain.ProviderAppState, provider domain.ProviderView) applySelection {
	applied := make([]domain.ProviderAppEntry, 0)
	if appState != nil {
		applied = entriesForProvider(*appState, provider.ID)
	}
	catalogIDs := make([]string, 0, len(provider.Models))
	catalogSet := map[string]bool{}
	for _, model := range provider.Models {
		catalogIDs = append(catalogIDs, model.ID)
		catalogSet[model.ID] = true
	}
	known := make([]string, 0)
	seen := map[string]bool{}
	for _, entry := range applied {
		for _, modelID := range entry.ModelIDs {
			if catalogSet[modelID] && !seen[modelID] {
				seen[modelID] = true
				known = append(known, modelID)
			}
		}
	}
	modelIDs := catalogIDs
	if len(known) > 0 {
		modelIDs = known
	}
	currentDefault := ""
	for _, entry := range applied {
		if entry.DefaultModelID != nil && *entry.DefaultModelID != "" {
			currentDefault = *entry.DefaultModelID
			break
		}
	}
	defaultModelID := defaultModelInSelection(currentDefault, modelIDs)
	var defaultReasoningLevel *domain.ReasoningLevel
	if appState != nil && appState.DefaultReasoningLevel != nil && containsReasoningLevel(appState.SupportedReasoningLevels, *appState.DefaultReasoningLevel) {
		v := *appState.DefaultReasoningLevel
		defaultReasoningLevel = &v
	}
	return applySelection{ModelIDs: modelIDs, DefaultModelID: defaultModelID, DefaultReasoningLevel: defaultReasoningLevel}
}

func providerApplyInput(appState *domain.ProviderAppState, provider domain.ProviderView, target providerTarget, selection applySelection) domain.ApplyProviderInput {
	var defaultReasoningLevel *domain.ReasoningLevel
	if appState != nil && appState.Additive {
		if appState.DefaultReasoningLevel != nil {
			v := *appState.DefaultReasoningLevel
			defaultReasoningLevel = &v
		}
	} else {
		chosen := selection.DefaultReasoningLevel
		if chosen != nil && appState != nil && containsReasoningLevel(reasoningLevelChoices(*appState, provider, selection.ModelIDs, chosen), *chosen) {
			v := *chosen
			defaultReasoningLevel = &v
		}
	}
	modelIDs := make([]string, len(selection.ModelIDs))
	copy(modelIDs, selection.ModelIDs)
	return domain.ApplyProviderInput{
		ProviderID: provider.ID, App: target.App, Profile: target.Profile, ModelIDs: modelIDs,
		DefaultModelID: selection.DefaultModelID, DefaultReasoningLevel: defaultReasoningLevel,
		ModelReasoningLevels: modelReasoningLevelsForIDs(selection.ModelReasoningLevels, modelIDs),
		PreserveDefaultModel: true,
	}
}
