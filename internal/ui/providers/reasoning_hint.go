package providers

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"

	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

func modelReasoningSelectionItem(
	model domain.ProviderModelView,
	targetStates []domain.ProviderAppState,
	levels *core.Signal[map[string]domain.ReasoningLevel],
	onChange func(modelID, value string),
	testIDPrefix string,
) selectionItem {
	modelID := model.ID
	item := selectionItem{ID: modelID, Name: model.Label}
	options := modelReasoningOptionsForTargets(model, targetStates)
	if len(options) == 0 {
		return item
	}
	item.Reasoning = &reasoningSelectSpec{
		Levels: options,
		Value:  func() string { return string(levels.Get()[modelID]) },
		OnChange: func(value string) {
			onChange(modelID, value)
		},
		Label:  modelReasoningLevelLabel(modelID),
		TestID: testIDPrefix + modelID,
	}
	return item
}

func perModelReasoningHintText(targetStates []domain.ProviderAppState) string {
	supported, unsupported := perModelReasoningAppLabels(targetStates)
	if len(supported) == 0 {
		return ""
	}
	if len(unsupported) > 0 {
		return "每个模型的默认思考等级只对 " + strings.Join(supported, "、") + " 生效；" +
			strings.Join(unsupported, "、") + " 不支持按模型设置默认思考等级，设置对它们无效。"
	}
	return "每个模型的默认思考等级会写入 " + strings.Join(supported, "、") + "；默认取模型支持的最高档。"
}

func perModelReasoningHint(testID string, targetStates []domain.ProviderAppState) core.Node {
	hint := perModelReasoningHintText(targetStates)
	if hint == "" {
		return core.Group(nil)
	}
	return core.View{TestID: testID, Children: []core.Node{shared.Muted(hint)}}
}
