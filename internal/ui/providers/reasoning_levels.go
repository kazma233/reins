package providers

import (
	"fmt"
	"slices"

	domain "reins/internal/providers"
)

var reasoningLevelLabels = map[domain.ReasoningLevel]string{
	domain.ReasoningOff:     "无",
	domain.ReasoningMinimal: "最低",
	domain.ReasoningLow:     "低",
	domain.ReasoningMedium:  "中",
	domain.ReasoningHigh:    "高",
	domain.ReasoningXhigh:   "超高",
	domain.ReasoningMax:     "最高",
	"":                      "",
}

func reasoningLevelLabel(level domain.ReasoningLevel) string {
	return reasoningLevelLabels[level]
}

func haveReasoningLevels(levels []domain.ReasoningLevel) []domain.ReasoningLevel {
	seen := map[domain.ReasoningLevel]bool{}
	for _, l := range levels {
		seen[l] = true
	}
	out := make([]domain.ReasoningLevel, 0, len(levels))
	for _, l := range domain.AllReasoningLevels() {
		if seen[l] {
			out = append(out, l)
		}
	}
	return out
}

func reasoningLevelOptionLabel(level domain.ReasoningLevel) string {
	return fmt.Sprintf("%s（%s）", reasoningLevelLabel(level), string(level))
}

func modelReasoningLevelLabel(modelID string) string {
	return modelID + " 默认思考等级"
}

func reasoningLevelOptions(appState domain.ProviderAppState, levels []domain.ReasoningLevel) []domain.ReasoningLevel {
	supported := appState.SupportedReasoningLevels
	if levels == nil {
		out := make([]domain.ReasoningLevel, len(supported))
		copy(out, supported)
		return out
	}
	wanted := map[domain.ReasoningLevel]bool{}
	for _, level := range levels {
		wanted[level] = true
	}
	out := make([]domain.ReasoningLevel, 0, len(supported))
	for _, level := range supported {
		if wanted[level] {
			out = append(out, level)
		}
	}
	return out
}

func containsReasoningLevel(levels []domain.ReasoningLevel, level domain.ReasoningLevel) bool {
	return slices.Contains(levels, level)
}

func perModelReasoningAppLabels(states []domain.ProviderAppState) (supported []string, unsupported []string) {
	seenSupported := map[string]bool{}
	seenUnsupported := map[string]bool{}
	for _, appState := range states {
		label := targetOfState(appState).label()
		if appState.PerModelReasoning {
			if !seenSupported[label] {
				seenSupported[label] = true
				supported = append(supported, label)
			}
		} else if !seenUnsupported[label] {
			seenUnsupported[label] = true
			unsupported = append(unsupported, label)
		}
	}
	return supported, unsupported
}

func modelReasoningOptionsForTargets(model domain.ProviderModelView, states []domain.ProviderAppState) []domain.ReasoningLevel {
	if model.Reasoning != nil && !*model.Reasoning {
		return nil
	}
	supportedSet := map[domain.ReasoningLevel]bool{}
	anySupported := false
	for _, appState := range states {
		if !appState.PerModelReasoning {
			continue
		}
		current := map[domain.ReasoningLevel]bool{}
		for _, level := range appState.SupportedReasoningLevels {
			current[level] = true
		}
		if !anySupported {
			supportedSet = current
			anySupported = true
			continue
		}
		for level := range supportedSet {
			if !current[level] {
				delete(supportedSet, level)
			}
		}
	}
	if !anySupported {
		return nil
	}
	var base []domain.ReasoningLevel
	if model.ReasoningLevels != nil {
		for _, level := range model.ReasoningLevels {
			if supportedSet[level] {
				base = append(base, level)
			}
		}
	} else {
		for _, level := range domain.AllReasoningLevels() {
			if supportedSet[level] {
				base = append(base, level)
			}
		}
	}
	return haveReasoningLevels(base)
}

func initialModelReasoningLevels(provider domain.ProviderView, states []domain.ProviderAppState) map[string]domain.ReasoningLevel {
	if supported, _ := perModelReasoningAppLabels(states); len(supported) == 0 {
		return nil
	}
	levels := map[string]domain.ReasoningLevel{}
	for _, model := range provider.Models {
		options := modelReasoningOptionsForTargets(model, states)
		if len(options) > 0 {
			levels[model.ID] = options[len(options)-1]
		} else {
			levels[model.ID] = ""
		}
	}
	return levels
}

func modelReasoningLevelsForIDs(levels map[string]domain.ReasoningLevel, ids []string) map[string]domain.ReasoningLevel {
	if levels == nil {
		return nil
	}
	out := make(map[string]domain.ReasoningLevel, len(ids))
	for _, id := range ids {
		out[id] = levels[id]
	}
	return out
}
