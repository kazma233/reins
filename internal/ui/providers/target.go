package providers

import (
	"slices"
	"sort"
	"strings"

	"reins/internal/agents"
	domain "reins/internal/providers"
)

// 产品名唯一来源是 agents 清单；这里只按 providers 域键建索引。
var appLabels = func() map[domain.ProviderApp]string {
	out := map[domain.ProviderApp]string{}
	for _, app := range agents.ProviderApps() {
		if spec := agents.SpecByProviderApp(app); spec != nil {
			out[app] = spec.Label
		}
	}
	return out
}()

func appLabel(app domain.ProviderApp) string {
	return appLabels[app]
}

// providerTarget：providers 域目标身份 (app, profile)。profile 只有 DSH
// 使用，其余工具恒为空串；UI 状态、选择、刷新与 TestID 都按此区分。
type providerTarget struct {
	App     domain.ProviderApp
	Profile string
}

func targetOfState(state domain.ProviderAppState) providerTarget {
	return providerTarget{App: state.App, Profile: state.Profile}
}

func targetOfPreview(preview domain.ProviderApplyPreview) providerTarget {
	return providerTarget{App: preview.App, Profile: preview.Profile}
}

// key：TestID/通知后缀；无 profile 保持旧 app 拼写，有 profile 时追加
// `-<profile>`（如 dsh-web）。
func (t providerTarget) key() string {
	if t.Profile == "" {
		return string(t.App)
	}
	return string(t.App) + "-" + t.Profile
}

// label：用户可见/结果文案中的目标名称；DSH profile 用 ` · ` 连接。
func (t providerTarget) label() string {
	return agents.TargetLabel(appLabel(t.App), t.Profile)
}

var protocolLabels = map[domain.ProviderProtocol]string{
	domain.ProtocolOpenaiResponses:       "OpenAI Responses",
	domain.ProtocolOpenaiChatCompletions: "OpenAI Chat Completions",
	domain.ProtocolAnthropicMessages:     "Anthropic Messages",
	"":                                   "",
}

func protocolLabel(protocol domain.ProviderProtocol) string {
	return protocolLabels[protocol]
}

type protocolOption struct {
	Value domain.ProviderProtocol
	Label string
}

var protocolOptions = []protocolOption{
	{domain.ProtocolOpenaiChatCompletions, "OpenAI Chat Completions"},
	{domain.ProtocolOpenaiResponses, "OpenAI Responses"},
	{domain.ProtocolAnthropicMessages, "Anthropic Messages"},
}

type triStateOption struct {
	Value string
	Label string
}

var triStateOptions = []triStateOption{
	{"", "未设置"},
	{"true", "支持"},
	{"false", "不支持"},
}

func triStateValue(value *bool) string {
	if value == nil {
		return ""
	}
	if *value {
		return "true"
	}
	return "false"
}

func triStateFromValue(value string) *bool {
	if value == "" {
		return nil
	}
	v := value == "true"
	return &v
}

// findAppState：按 (app, profile) 精确匹配目标状态；非 DSH 的 profile 为空串。
func findAppState(state *domain.ProvidersState, app domain.ProviderApp, profile string) *domain.ProviderAppState {
	if state == nil {
		return nil
	}
	for i := range state.Apps {
		if state.Apps[i].App == app && state.Apps[i].Profile == profile {
			return &state.Apps[i]
		}
	}
	return nil
}

func protocolCompatible(appState domain.ProviderAppState, provider domain.ProviderView) bool {
	return slices.Contains(appState.SupportedProtocols, provider.Protocol)
}

func entriesForProvider(appState domain.ProviderAppState, providerID string) []domain.ProviderAppEntry {
	out := make([]domain.ProviderAppEntry, 0)
	for _, entry := range appState.Entries {
		if entry.ProviderID != nil && *entry.ProviderID == providerID {
			out = append(out, entry)
		}
	}
	return out
}

func providerAppliedTargets(state domain.ProvidersState, providerID string) []providerTarget {
	out := make([]providerTarget, 0)
	for _, appState := range state.Apps {
		if len(entriesForProvider(appState, providerID)) > 0 {
			out = append(out, targetOfState(appState))
		}
	}
	return out
}

func reapplyProvider(entry domain.ProviderAppEntry, providers []domain.ProviderView) *domain.ProviderView {
	if entry.ProviderID == nil || *entry.ProviderID == "" {
		return nil
	}
	for i := range providers {
		if providers[i].ID == *entry.ProviderID {
			copyProvider := providers[i]
			return &copyProvider
		}
	}
	return nil
}

func appStatesForTargets(state *domain.ProvidersState, targets []providerTarget) []domain.ProviderAppState {
	out := make([]domain.ProviderAppState, 0, len(targets))
	for _, target := range targets {
		if appState := findAppState(state, target.App, target.Profile); appState != nil {
			out = append(out, *appState)
		}
	}
	return out
}

func toolEntryModelsText(entry domain.ProviderAppEntry) string {
	ordered := append([]string{}, entry.ModelIDs...)
	seen := map[string]bool{}
	for _, modelID := range ordered {
		seen[modelID] = true
	}
	extras := make([]string, 0)
	for modelID := range entry.ModelReasoningLevels {
		if !seen[modelID] {
			extras = append(extras, modelID)
		}
	}
	sort.Strings(extras)
	ordered = append(ordered, extras...)
	if len(ordered) == 0 {
		return "—"
	}
	parts := make([]string, 0, len(ordered))
	for _, modelID := range ordered {
		text := modelID
		if level, ok := entry.ModelReasoningLevels[modelID]; ok && level != "" {
			label := reasoningLevelLabel(level)
			if label == "" {
				label = string(level)
			}
			text += "（" + label + "）"
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, "、")
}

// entryProviderLabel：当前 state.providers 的实时 label，找不到回退条目 label。
func entryProviderLabel(entry domain.ProviderAppEntry, providers []domain.ProviderView) *string {
	if entry.ProviderID == nil {
		return nil
	}
	for _, provider := range providers {
		if provider.ID == *entry.ProviderID {
			label := provider.Label
			return &label
		}
	}
	if entry.Label != nil {
		label := *entry.Label
		return &label
	}
	return nil
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
