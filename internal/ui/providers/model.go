package providers

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"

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

var entryStatusLabels = map[domain.ProviderAppEntryStatus]string{
	domain.EntryStatusApplied:  "已应用",
	domain.EntryStatusDrifted:  "配置有偏差",
	domain.EntryStatusExternal: "外部配置",
	"":                         "",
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

func hasApiKey(provider domain.ProviderView) bool {
	return provider.APIKey != nil && strings.TrimSpace(*provider.APIKey) != ""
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

func unwrittenModelFieldsText(appState domain.ProviderAppState) *string {
	if len(appState.UnwrittenModelFields) == 0 {
		return nil
	}
	text := fmt.Sprintf("%s 不会写入这些模型元数据：%s；在模型里填写的对应值不会应用到该工具。",
		appLabel(appState.App), strings.Join(appState.UnwrittenModelFields, "、"))
	return &text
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

func containsReasoningLevel(levels []domain.ReasoningLevel, level domain.ReasoningLevel) bool {
	return slices.Contains(levels, level)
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

func appStatesForTargets(state *domain.ProvidersState, targets []providerTarget) []domain.ProviderAppState {
	out := make([]domain.ProviderAppState, 0, len(targets))
	for _, target := range targets {
		if appState := findAppState(state, target.App, target.Profile); appState != nil {
			out = append(out, *appState)
		}
	}
	return out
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

// ---------------------------------------------------------------------------
// 模型目录加入
// ---------------------------------------------------------------------------

func modelIDKey(id string) string {
	return strings.TrimSpace(id)
}

func hasModelId(ids []string, id string) bool {
	key := modelIDKey(id)
	for _, existing := range ids {
		if modelIDKey(existing) == key {
			return true
		}
	}
	return false
}

func mergeFetchedModels(existing []ProviderModelForm, fetched []domain.FetchedModel) ([]ProviderModelForm, []domain.FetchedModel) {
	seen := map[string]bool{}
	for _, model := range existing {
		seen[modelIDKey(model.ID)] = true
	}
	added := make([]ProviderModelForm, 0)
	skipped := make([]domain.FetchedModel, 0)
	for _, model := range fetched {
		key := modelIDKey(model.ID)
		if seen[key] {
			skipped = append(skipped, model)
			continue
		}
		seen[key] = true
		row := emptyModelForm(model.ID)
		row.ID = model.ID
		if model.Name != nil {
			row.Label = *model.Name
		} else {
			row.Label = model.ID
		}
		added = append(added, row)
	}
	return added, skipped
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

// ---------------------------------------------------------------------------
// 拉取请求描述
// ---------------------------------------------------------------------------

func describeAttempt(attempt domain.FetchModelsAttempt) string {
	if attempt.Status == 0 {
		if attempt.Detail != "" {
			return attempt.Detail
		}
		return "未收到响应"
	}
	status := fmt.Sprintf("HTTP %d", attempt.Status)
	if attempt.StatusText != "" {
		status += " " + attempt.StatusText
	}
	if attempt.Detail != "" {
		return status + " · " + attempt.Detail
	}
	return status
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
