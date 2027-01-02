package providers

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	domain "reins/internal/providers"
)

func reasoningLevelsRowChip(levels []domain.ReasoningLevel) string {
	var labels []string
	for _, l := range levels {
		if label := reasoningLevelLabel(l); label != "" {
			labels = append(labels, label)
		}
	}
	return strings.Join(labels, "/")
}

func formatTokens(value *int64) string {
	if value == nil || *value <= 0 {
		return ""
	}
	v := *value
	if v < 1000 {
		return strconv.FormatInt(v, 10)
	}
	thousands := float64(v) / 1000
	if thousands == math.Trunc(thousands) {
		return fmt.Sprintf("%.0fK", thousands)
	}
	return fmt.Sprintf("%.1fK", math.Round(thousands*10)/10)
}

func modelCapabilityChips(row ProviderModelForm) []string {
	chips := make([]string, 0, 5)
	if text := formatTokens(row.ContextWindow); text != "" {
		chips = append(chips, "上下文 "+text)
	}
	if text := formatTokens(row.MaxOutputTokens); text != "" {
		chips = append(chips, "输出 "+text)
	}
	if row.SupportsImages != nil {
		if *row.SupportsImages {
			chips = append(chips, "图像")
		} else {
			chips = append(chips, "不支持图像")
		}
	}
	if row.Reasoning != nil {
		if *row.Reasoning {
			if text := reasoningLevelsRowChip(row.ReasoningLevels); text != "" {
				chips = append(chips, "思考 "+text)
			} else {
				chips = append(chips, "推理")
			}
		} else {
			chips = append(chips, "无推理")
		}
	}
	return chips
}

func toggleReasoning(model *ProviderModelForm, value bool) {
	model.Reasoning = &value
	if !value {
		model.ReasoningLevels = nil
	} else if model.ReasoningLevels == nil {
		model.ReasoningLevels = []domain.ReasoningLevel{
			domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh,
		}
	}
}

// applyReasoningTriState 保留旧 toggleReasoning 的三态切换语义：未设置保留
// 已有等级，支持时仅缺省补默认集（空数组不覆盖），不支持清空等级。
func applyReasoningTriState(model *ProviderModelForm, value *bool) {
	if value == nil {
		model.Reasoning = nil
		return
	}
	toggleReasoning(model, *value)
}

// ---------------------------------------------------------------------------
// 编辑表单
// ---------------------------------------------------------------------------

type ProviderFormErrors struct {
	ProviderID string
	Label      string
	BaseURL    string
	Models     string
	Form       string
}

func (e ProviderFormErrors) empty() bool {
	return e.ProviderID == "" && e.Label == "" && e.BaseURL == "" && e.Models == "" && e.Form == ""
}

type ProviderModelForm struct {
	RowKey          string
	ID              string
	Label           string
	ContextWindow   *int64
	MaxOutputTokens *int64
	SupportsImages  *bool
	Reasoning       *bool
	ReasoningLevels []domain.ReasoningLevel
}

type ProviderFormState struct {
	OriginalProviderID *string
	ProviderID         string
	Label              string
	Protocol           domain.ProviderProtocol
	BaseURL            string
	APIKey             string
	Models             []ProviderModelForm
	Errors             ProviderFormErrors
}

var modelRowSeq atomic.Int64

func emptyModelForm(modelID string) ProviderModelForm {
	seq := modelRowSeq.Add(1)
	return ProviderModelForm{RowKey: fmt.Sprintf("model-%d", seq), ID: modelID}
}

func cloneInt64Ptr(p *int64) *int64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneBoolPtr(p *bool) *bool {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneStringPtr(p *string) *string {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneReasoningLevels(levels []domain.ReasoningLevel) []domain.ReasoningLevel {
	if levels == nil {
		return nil
	}
	out := make([]domain.ReasoningLevel, len(levels))
	copy(out, levels)
	return out
}

func (m ProviderModelForm) clone() ProviderModelForm {
	m.ContextWindow = cloneInt64Ptr(m.ContextWindow)
	m.MaxOutputTokens = cloneInt64Ptr(m.MaxOutputTokens)
	m.SupportsImages = cloneBoolPtr(m.SupportsImages)
	m.Reasoning = cloneBoolPtr(m.Reasoning)
	m.ReasoningLevels = cloneReasoningLevels(m.ReasoningLevels)
	return m
}

func (f *ProviderFormState) clone() ProviderFormState {
	if f == nil {
		return emptyProviderForm()
	}
	out := *f
	out.OriginalProviderID = cloneStringPtr(f.OriginalProviderID)
	out.Models = make([]ProviderModelForm, len(f.Models))
	for i, model := range f.Models {
		out.Models[i] = model.clone()
	}
	return out
}

func applyModelsDevMeta(target *ProviderModelForm, meta domain.ModelsDevMeta) {
	if target.ContextWindow == nil && meta.ContextWindow != nil {
		target.ContextWindow = cloneInt64Ptr(meta.ContextWindow)
	}
	if target.MaxOutputTokens == nil && meta.MaxOutputTokens != nil {
		target.MaxOutputTokens = cloneInt64Ptr(meta.MaxOutputTokens)
	}
	if target.SupportsImages == nil && meta.SupportsImages != nil {
		target.SupportsImages = cloneBoolPtr(meta.SupportsImages)
	}
	if target.Reasoning == nil && meta.Reasoning != nil {
		target.Reasoning = cloneBoolPtr(meta.Reasoning)
	}
	if target.ReasoningLevels == nil && meta.ReasoningLevels != nil {
		target.ReasoningLevels = cloneReasoningLevels(meta.ReasoningLevels)
	}
}

func emptyProviderForm() ProviderFormState {
	return ProviderFormState{Protocol: domain.ProtocolOpenaiChatCompletions, Models: make([]ProviderModelForm, 0)}
}

func formFromProvider(provider domain.ProviderView) ProviderFormState {
	original := provider.ID
	apiKey := ""
	if provider.APIKey != nil {
		apiKey = *provider.APIKey
	}
	models := make([]ProviderModelForm, 0, len(provider.Models))
	for _, model := range provider.Models {
		row := emptyModelForm(model.ID)
		row.ID = model.ID
		row.Label = model.Label
		row.ContextWindow = cloneInt64Ptr(model.ContextWindow)
		row.MaxOutputTokens = cloneInt64Ptr(model.MaxOutputTokens)
		row.SupportsImages = cloneBoolPtr(model.SupportsImages)
		row.Reasoning = cloneBoolPtr(model.Reasoning)
		row.ReasoningLevels = cloneReasoningLevels(model.ReasoningLevels)
		models = append(models, row)
	}
	return ProviderFormState{
		OriginalProviderID: &original, ProviderID: provider.ID, Label: provider.Label,
		Protocol: provider.Protocol, BaseURL: provider.BaseURL, APIKey: apiKey, Models: models,
	}
}

func numberOrNull(value any) *int64 {
	switch v := value.(type) {
	case nil:
		return nil
	case int:
		n := int64(v)
		return &n
	case int64:
		return &v
	case int32:
		n := int64(v)
		return &n
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) {
			return nil
		}
		n := int64(v)
		return &n
	case *int64:
		return cloneInt64Ptr(v)
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return nil
		}
		if n, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
			return &n
		}
		f, err := strconv.ParseFloat(trimmed, 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) {
			return nil
		}
		n := int64(f)
		return &n
	default:
		return nil
	}
}

// int64PtrToFloatPtr 与 numberInputFloatToInt64 适配 base.NumberInput 的可空浮点值。
func int64PtrToFloatPtr(value *int64) *float64 {
	if value == nil {
		return nil
	}
	v := float64(*value)
	return &v
}

func numberInputFloatToInt64(value *float64) *int64 {
	if value == nil {
		return nil
	}
	v := max(int64(math.Round(*value)), 0)
	return &v
}

func normalizeProviderIdInput(value string) string {
	lower := strings.ToLower(value)
	var b strings.Builder
	for _, r := range lower {
		if r == '_' {
			r = '-'
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

type providerFormValidation struct {
	AllowEmptyModels    bool
	ExistingProviderIDs []string
}

func validateProviderForm(form ProviderFormState, validation providerFormValidation) ProviderFormErrors {
	var errors ProviderFormErrors
	providerID := normalizeProviderIdInput(strings.TrimSpace(form.ProviderID))
	if providerID == "" {
		errors.ProviderID = "请填写提供商 ID。"
	} else if form.OriginalProviderID == nil && containsString(validation.ExistingProviderIDs, providerID) {
		errors.ProviderID = "该提供商 ID 已存在，请换一个。"
	}
	if strings.TrimSpace(form.Label) == "" {
		errors.Label = "请填写名称。"
	}
	if strings.TrimSpace(form.BaseURL) == "" {
		errors.BaseURL = "请填写 Base URL。"
	}
	if !validation.AllowEmptyModels && len(form.Models) == 0 {
		errors.Models = "至少添加一个模型。"
	}
	return errors
}

func containsString(values []string, target string) bool {
	return slices.Contains(values, target)
}

func formToInput(form ProviderFormState, mode domain.ProviderWriteMode) domain.ProviderUpsertInput {
	models := make([]domain.ProviderModelInput, 0, len(form.Models))
	for _, model := range form.Models {
		var levels []domain.ReasoningLevel
		if model.ReasoningLevels != nil {
			levels = make([]domain.ReasoningLevel, len(model.ReasoningLevels))
			copy(levels, model.ReasoningLevels)
		}
		models = append(models, domain.ProviderModelInput{
			ID: model.ID, Label: model.Label,
			ContextWindow: numberOrNull(model.ContextWindow), MaxOutputTokens: numberOrNull(model.MaxOutputTokens),
			SupportsImages: cloneBoolPtr(model.SupportsImages), Reasoning: cloneBoolPtr(model.Reasoning),
			ReasoningLevels: levels,
		})
	}
	return domain.ProviderUpsertInput{
		ProviderID: form.ProviderID, Mode: mode, Label: form.Label, Protocol: form.Protocol,
		BaseURL: form.BaseURL, APIKey: strings.TrimSpace(form.APIKey), Models: models,
	}
}
