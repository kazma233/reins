package providers

import (
	"encoding/json"
	"fmt"
	"strings"

	domain "reins/internal/providers"
)

func reasoningEffortWrite(appState domain.ProviderAppState, level domain.ReasoningLevel) string {
	for _, item := range appState.ReasoningLevelWrites {
		if item.Level == level {
			return item.Writes
		}
	}
	return string(level)
}

func reasoningEffortMappingText(appState domain.ProviderAppState) *string {
	var parts []string
	for _, item := range appState.ReasoningLevelWrites {
		if item.Writes != string(item.Level) {
			parts = append(parts, fmt.Sprintf("%s→%s", item.Level, item.Writes))
		}
	}
	if len(parts) == 0 {
		return nil
	}
	text := strings.Join(parts, "、")
	return &text
}

type levelOption struct {
	Value    string
	Label    string
	Disabled bool
}

func currentDefaultModel(appState domain.ProviderAppState, providers []domain.ProviderView) (domain.ProviderModelView, bool) {
	entry := currentDefaultEntry(appState)
	if entry == nil || entry.ProviderID == nil || entry.DefaultModelID == nil {
		return domain.ProviderModelView{}, false
	}
	for _, provider := range providers {
		if provider.ID != *entry.ProviderID {
			continue
		}
		for _, model := range provider.Models {
			if model.ID == *entry.DefaultModelID {
				return model, true
			}
		}
		return domain.ProviderModelView{}, false
	}
	return domain.ProviderModelView{}, false
}

func toolLevelOptions(appState domain.ProviderAppState, providers []domain.ProviderView) []levelOption {
	allowed := appState.SupportedReasoningLevels
	if model, ok := currentDefaultModel(appState, providers); ok {
		if model.Reasoning != nil && !*model.Reasoning {
			allowed = nil
		} else {
			allowed = reasoningLevelOptions(appState, model.ReasoningLevels)
		}
	}
	allowedSet := map[domain.ReasoningLevel]bool{}
	for _, level := range allowed {
		allowedSet[level] = true
	}
	options := make([]levelOption, 0, len(appState.SupportedReasoningLevels)+2)
	options = append(options, levelOption{Value: "", Label: "不设置（应用不改档位）"})
	for _, level := range appState.SupportedReasoningLevels {
		writes := reasoningEffortWrite(appState, level)
		base := fmt.Sprintf("%s（%s）", reasoningLevelLabel(level), level)
		label := base
		if writes != string(level) {
			label = fmt.Sprintf("%s（%s，写入 %s）", reasoningLevelLabel(level), level, writes)
		}
		options = append(options, levelOption{Value: string(level), Label: label, Disabled: !allowedSet[level]})
	}
	// 配置文件反读出的当前档位可能超出工具支持集（如 Codex 的 none→off）：
	// 追加为禁用项，让下拉框如实显示当前值且不可重新选择。
	if appState.DefaultReasoningLevel != nil {
		current := *appState.DefaultReasoningLevel
		if current != "" && !containsReasoningLevel(appState.SupportedReasoningLevels, current) {
			label := reasoningLevelOptionLabel(current)
			if reasoningLevelLabel(current) == "" {
				label = string(current)
			}
			options = append(options, levelOption{Value: string(current), Label: label, Disabled: true})
		}
	}
	return options
}

// ---------------------------------------------------------------------------
// 工具默认模型 / 默认思考等级
// ---------------------------------------------------------------------------

type toolDefaultModelOption struct {
	Value      string
	Label      string
	ProviderID string
	ModelID    string
	ModelIDs   []string
}

func modelOptionValue(providerID, modelID string) string {
	data, err := json.Marshal([]string{providerID, modelID})
	if err != nil {
		return "[]"
	}
	return string(data)
}

func toolDefaultModelOptions(appState domain.ProviderAppState, providers []domain.ProviderView) []toolDefaultModelOption {
	options := make([]toolDefaultModelOption, 0)
	for _, entry := range appState.Entries {
		if entry.ProviderID == nil || *entry.ProviderID == "" || len(entry.ModelIDs) == 0 {
			continue
		}
		var provider *domain.ProviderView
		for i := range providers {
			if providers[i].ID == *entry.ProviderID {
				copyProvider := providers[i]
				provider = &copyProvider
				break
			}
		}
		for _, modelID := range entry.ModelIDs {
			providerLabel := *entry.ProviderID
			modelLabel := modelID
			if provider != nil {
				providerLabel = provider.Label
				for _, model := range provider.Models {
					if model.ID == modelID {
						modelLabel = model.Label
						break
					}
				}
			}
			modelIDs := make([]string, len(entry.ModelIDs))
			copy(modelIDs, entry.ModelIDs)
			options = append(options, toolDefaultModelOption{
				Value: modelOptionValue(*entry.ProviderID, modelID), Label: providerLabel + " · " + modelLabel,
				ProviderID: *entry.ProviderID, ModelID: modelID, ModelIDs: modelIDs,
			})
		}
	}
	return options
}

func currentDefaultEntry(appState domain.ProviderAppState) *domain.ProviderAppEntry {
	for i := range appState.Entries {
		entry := appState.Entries[i]
		if entry.ProviderID != nil && *entry.ProviderID != "" && entry.DefaultModelID != nil && *entry.DefaultModelID != "" {
			copyEntry := entry
			return &copyEntry
		}
	}
	return nil
}

func toolDefaultModelValue(appState domain.ProviderAppState) string {
	entry := currentDefaultEntry(appState)
	if entry == nil || entry.ProviderID == nil || entry.DefaultModelID == nil {
		return ""
	}
	return modelOptionValue(*entry.ProviderID, *entry.DefaultModelID)
}

func toolDefaultReasoningValue(appState domain.ProviderAppState) string {
	if appState.DefaultReasoningLevel == nil {
		return ""
	}
	return string(*appState.DefaultReasoningLevel)
}

type toolDefaultInput struct {
	ProviderID            string
	ModelIDs              []string
	DefaultModelID        string
	DefaultReasoningLevel *domain.ReasoningLevel
}

func toolDefaultModelInput(appState domain.ProviderAppState, option toolDefaultModelOption) toolDefaultInput {
	var level *domain.ReasoningLevel
	if appState.DefaultReasoningLevel != nil {
		v := *appState.DefaultReasoningLevel
		level = &v
	}
	modelIDs := make([]string, len(option.ModelIDs))
	copy(modelIDs, option.ModelIDs)
	return toolDefaultInput{
		ProviderID: option.ProviderID, ModelIDs: modelIDs, DefaultModelID: option.ModelID,
		DefaultReasoningLevel: level,
	}
}

func toolDefaultReasoningInput(appState domain.ProviderAppState, value string) *toolDefaultInput {
	entry := currentDefaultEntry(appState)
	if entry == nil || entry.ProviderID == nil || entry.DefaultModelID == nil {
		return nil
	}
	var level *domain.ReasoningLevel
	if value != "" {
		v := domain.ReasoningLevel(value)
		level = &v
	}
	modelIDs := make([]string, len(entry.ModelIDs))
	copy(modelIDs, entry.ModelIDs)
	return &toolDefaultInput{
		ProviderID: *entry.ProviderID, ModelIDs: modelIDs, DefaultModelID: *entry.DefaultModelID,
		DefaultReasoningLevel: level,
	}
}
