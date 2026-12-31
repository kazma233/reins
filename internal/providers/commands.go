// 命令层：providers 域的可测试 inner 核心（对应 providers/commands 的 *_inner），
// 环境视图由调用方注入。
package providers

import (
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"

	"reins/internal/agents"
	"reins/internal/support"
)

// providersStateInner：全量状态：providers.yaml 全部平台 + 7 个工具卡片；
// DSH 按发现的 profile 展开成多条独立目标状态，非 DSH 每个工具一条空
// profile 状态。
func providersStateInner(store *ProviderConfigStore, env *support.Environment) (*ProvidersState, error) {
	providers, err := store.Load()
	if err != nil {
		return nil, err
	}
	appSettings, err := store.AppSettings()
	if err != nil {
		return nil, err
	}
	apps := make([]ProviderAppState, 0, len(agents.ProviderApps()))
	for _, app := range agents.ProviderApps() {
		profiles, err := appProfiles(env, app)
		if err != nil {
			return nil, err
		}
		for _, profile := range profiles {
			apps = append(apps, *inspectApp(providers, env, app, profile, appSettings))
		}
	}

	views := make([]ProviderView, 0, len(providers))
	for _, id := range sortedProviderIDs(providers) {
		view, err := providerView(providers[id])
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}

	return &ProvidersState{
		ConfigPath: support.DisplayPath(store.ConfigPath()),
		Providers:  views,
		Apps:       apps,
	}, nil
}

// sortedProviderIDs：BTreeMap 迭代序（平台列表按 ID 字典序展示）。
func sortedProviderIDs(providers map[string]*ResolvedProvider) []string {
	ids := make([]string, 0, len(providers))
	for id := range providers {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// appStateInner：单个目标的定点反显：写操作只影响一个目标（DSH 的一个
// profile）的配置文件，据此只重读该目标，不重读其余目标，也不查密钥。
func appStateInner(store *ProviderConfigStore, env *support.Environment, app ProviderApp, profile string) (*ProviderAppState, error) {
	providers, err := store.Load()
	if err != nil {
		return nil, err
	}
	appSettings, err := store.AppSettings()
	if err != nil {
		return nil, err
	}
	normalized, err := normalizeTargetProfile(app, profile)
	if err != nil {
		return nil, err
	}
	return inspectApp(providers, env, app, normalized, appSettings), nil
}

// appProfiles：适配器声明 profile 维度时展开为实际存在的 profile；否则
// 只有一个空 profile 目标。目录缺失/没有可用 profile 时不生成目标，Reins
// 不创建或合成 profile；读取目录失败（非不存在）向上暴露，不静默当作空。
func appProfiles(env *support.Environment, app ProviderApp) ([]string, error) {
	adapter := AdapterFor(app)
	if profiler, ok := adapter.(ProfileAppAdapter); ok {
		profiles, err := profiler.Profiles(env)
		if err != nil {
			return nil, err
		}
		return profiles, nil
	}
	return []string{""}, nil
}

func inspectApp(
	providers map[string]*ResolvedProvider,
	env *support.Environment,
	app ProviderApp,
	profile string,
	appSettings map[ProviderApp]ProviderAppSetting,
) *ProviderAppState {
	adapter := AdapterFor(app)
	state, err := adapter.Inspect(env, providers, profile)
	if err != nil {
		// 单个目标配置损坏不拖垮整页；错误挂到对应卡片上。
		state = EmptyState(app, profile, AppConfigPaths(env, app, profile))
		message := err.Error()
		state.LoadError = &message
	}
	state.App = app
	state.Profile = profile
	if setting, has := appSettings[app]; has && setting.DefaultReasoningLevel != nil {
		level := *setting.DefaultReasoningLevel
		state.AppReasoningLevel = &level
		// 旧版 providers.yaml 的 app_settings 只作回退初值：工具配置反读不
		// 到默认档时沿用旧值，重新应用后由工具配置文件接管；配置里已有档位
		// 时以配置为准，旧设置不得覆盖。
		if state.DefaultReasoningLevel == nil {
			state.DefaultReasoningLevel = &level
		}
	}
	return state
}

// AppConfigPaths：inspect 失败的兜底展示与外部调用共用；路径解析失败由
// 调用方兜底为空列表。
func AppConfigPaths(env *support.Environment, app ProviderApp, profile string) []string {
	adapter := AdapterFor(app)
	if adapter == nil {
		return nil
	}
	paths, err := adapter.ConfigPaths(env, profile)
	if err != nil {
		return nil
	}
	return paths
}

func providerView(provider *ResolvedProvider) (ProviderView, error) {
	models := make([]ProviderModelView, 0, len(provider.Models))
	for i := range provider.Models {
		model := &provider.Models[i]
		models = append(models, ProviderModelView{
			ID:              model.ID,
			Label:           model.Label,
			ContextWindow:   model.ContextWindow,
			MaxOutputTokens: model.MaxOutputTokens,
			SupportsImages:  model.SupportsImages,
			Reasoning:       model.Reasoning,
			ReasoningLevels: model.ReasoningLevels,
		})
	}
	var apiKey *string
	if key, ok := provider.StoredAPIKey(); ok {
		apiKey = &key
	}
	return ProviderView{
		ID:       provider.ID,
		Label:    provider.Label,
		Protocol: provider.Protocol,
		BaseURL:  provider.BaseURL,
		APIKey:   apiKey,
		Models:   models,
	}, nil
}

// DeleteProviderInner：Claude 的写入没有结构化注册键，平台删掉后就无法
// 安全移除了，所以删除前强制先从 Claude Code 摘除；其他工具可按 reins-
// 前缀结构化移除，不阻断。
func deleteProviderInner(store *ProviderConfigStore, env *support.Environment, providerID string) (ProviderMutationResult, error) {
	providers, err := store.Load()
	if err != nil {
		return ProviderMutationResult{}, err
	}
	if _, exists := providers[providerID]; exists {
		claudeState, err := claudeAdapter.Inspect(env, providers, "")
		if err != nil {
			return ProviderMutationResult{}, err
		}
		referenced := false
		for _, entry := range claudeState.Entries {
			if entry.ProviderID != nil && *entry.ProviderID == providerID {
				referenced = true
				break
			}
		}
		if referenced {
			claudeLabel := ProviderAppLabel(agents.ProviderClaude)
			return ProviderMutationResult{}, fmt.Errorf(
				"%s 仍在引用该平台，请先从 %s 移除后再删除平台。", claudeLabel, claudeLabel)
		}
	}

	if err := store.Delete(providerID); err != nil {
		return ProviderMutationResult{}, err
	}
	return ProviderMutationResult{
		App:        nil,
		ProviderID: new(providerID),
		Action:     "delete",
		Detail:     fmt.Sprintf("平台 %s 已删除。", providerID),
	}, nil
}

// computeApply：生成应用产物。产物总是用真实密钥生成（仅内存）：预览直接
// 展示旧/新原文（不做脱敏），实际写入复用同一份产物。返回归一 profile 后
// 的有效计划，预览/结果据此带出目标身份。
func computeApply(store *ProviderConfigStore, env *support.Environment, input *ApplyProviderInput) ([]FileOutput, []string, *ApplyProviderInput, error) {
	providers, err := store.Load()
	if err != nil {
		return nil, nil, nil, err
	}
	provider, exists := providers[input.ProviderID]
	if !exists {
		return nil, nil, nil, fmt.Errorf("平台不存在：%s", input.ProviderID)
	}
	adapter := AdapterFor(input.App)
	if adapter == nil {
		return nil, nil, nil, fmt.Errorf("未知的工具：%s", input.App)
	}
	profile, err := normalizeTargetProfile(input.App, input.Profile)
	if err != nil {
		return nil, nil, nil, err
	}
	normalized := *input
	normalized.Profile = profile
	if err := EnsureProtocolSupported(adapter, provider); err != nil {
		return nil, nil, nil, err
	}
	effective, warnings, err := ValidatePlan(adapter, provider, &normalized)
	if err != nil {
		return nil, nil, nil, err
	}

	storedKey, hasKey := provider.StoredAPIKey()
	if !hasKey {
		return nil, nil, nil, fmt.Errorf("请先设置平台 %s 的 API Key。", input.ProviderID)
	}
	files, err := adapter.Apply(env, provider, effective, storedKey)
	if err != nil {
		return nil, nil, nil, err
	}
	return files, warnings, effective, nil
}

// writeAndRenderPaths：落盘 adapter 生成的文件并渲染展示路径列表——apply /
// remove / remove_external 三条命令共享的写入与 detail 渲染口径；受限清单
// （owner-only 权限）由调用方从 adapter 取。
func writeAndRenderPaths(files []FileOutput, restricted []string) ([]string, error) {
	if err := WriteFiles(files, restricted); err != nil {
		return nil, err
	}
	written := make([]string, 0, len(files))
	for _, file := range files {
		written = append(written, support.DisplayPath(file.Path))
	}
	return written, nil
}

// PreviewApplyInner：返回旧/新原文供 UI 的 NSGo diff 组件计算 diff；不做密钥
// 脱敏。旧文件读取失败仍让预览失败，而不是当空文件展示成全量新增。
func previewApplyInner(store *ProviderConfigStore, env *support.Environment, input *ApplyProviderInput) (*ProviderApplyPreview, error) {
	files, warnings, effective, err := computeApply(store, env, input)
	if err != nil {
		return nil, err
	}
	previews := make([]ProviderFilePreview, 0, len(files))
	for _, file := range files {
		exists := fileExists(file.Path)
		oldContent := ""
		if exists {
			raw, err := os.ReadFile(file.Path)
			if err != nil {
				return nil, fmt.Errorf("Failed to read %s", file.Path)
			}
			oldContent = string(raw)
		}
		previews = append(previews, ProviderFilePreview{
			Path:       support.DisplayPath(file.Path),
			Exists:     exists,
			OldContent: oldContent,
			NewContent: file.Content,
		})
	}
	return &ProviderApplyPreview{
		App:      effective.App,
		Profile:  effective.Profile,
		Files:    previews,
		Warnings: warnings,
	}, nil
}

// ApplyProviderInner：原子写逐个文件执行；中途失败时已写文件保持新内容，
// 靠预览 + 幂等重试收敛，不做跨文件回滚。敏感文件（如 dsh 凭据）强制
// owner-only 权限，按 adapter 的声明分发。
func applyProviderInner(store *ProviderConfigStore, env *support.Environment, input *ApplyProviderInput) (ProviderMutationResult, error) {
	files, warnings, effective, err := computeApply(store, env, input)
	if err != nil {
		return ProviderMutationResult{}, err
	}
	adapter := AdapterFor(effective.App)
	written, err := writeAndRenderPaths(files, adapter.RestrictedPaths(env))
	if err != nil {
		return ProviderMutationResult{}, err
	}
	detail := fmt.Sprintf("已写入：%s", strings.Join(written, "、"))
	if len(warnings) > 0 {
		detail += fmt.Sprintf("（%d 条能力警告）", len(warnings))
	}
	return ProviderMutationResult{
		App:        &effective.App,
		Profile:    effective.Profile,
		ProviderID: new(input.ProviderID),
		Action:     "apply",
		Detail:     detail,
		Warnings:   warnings,
	}, nil
}

func removeProviderFromAppInner(store *ProviderConfigStore, env *support.Environment, providerID string, app ProviderApp, profile string) (ProviderMutationResult, error) {
	providers, err := store.Load()
	if err != nil {
		return ProviderMutationResult{}, err
	}
	provider := providers[providerID]
	adapter := AdapterFor(app)
	if adapter == nil {
		return ProviderMutationResult{}, fmt.Errorf("未知的工具：%s", app)
	}
	profile, err = normalizeTargetProfile(app, profile)
	if err != nil {
		return ProviderMutationResult{}, err
	}
	files, err := adapter.Remove(env, providerID, provider, profile)
	if err != nil {
		return ProviderMutationResult{}, err
	}
	written, err := writeAndRenderPaths(files, adapter.RestrictedPaths(env))
	if err != nil {
		return ProviderMutationResult{}, err
	}
	return ProviderMutationResult{
		App:        &app,
		Profile:    profile,
		ProviderID: new(providerID),
		Action:     "remove",
		Detail:     fmt.Sprintf("已从 %s 移除：%s", ProviderAppTargetLabel(app, profile), strings.Join(written, "、")),
	}, nil
}

// RemoveExternalEntryInner：外部条目不属于 providers.yaml，按工具配置里的
// 原样键结构化删除；破坏性由界面确认弹窗承担，域入口只做键存在性检查；
// 默认模型/活动 Provider 仍指向被删条目时随删除清空，不再要求先切换。
func removeExternalEntryInner(env *support.Environment, app ProviderApp, profile string, entryKey string) (ProviderMutationResult, error) {
	adapter := AdapterFor(app)
	if adapter == nil {
		return ProviderMutationResult{}, fmt.Errorf("未知的工具：%s", app)
	}
	profile, err := normalizeTargetProfile(app, profile)
	if err != nil {
		return ProviderMutationResult{}, err
	}
	files, err := adapter.RemoveExternal(env, entryKey, profile)
	if err != nil {
		return ProviderMutationResult{}, err
	}
	written, err := writeAndRenderPaths(files, adapter.RestrictedPaths(env))
	if err != nil {
		return ProviderMutationResult{}, err
	}
	return ProviderMutationResult{
		App:        &app,
		Profile:    profile,
		ProviderID: nil,
		Action:     "remove_external",
		Detail:     fmt.Sprintf("已从 %s 删除外部条目 %s：%s", ProviderAppTargetLabel(app, profile), entryKey, strings.Join(written, "、")),
	}, nil
}

// FetchProviderModelsDirectInner：按表单当前值拉取模型列表：不读
// providers.yaml、不写任何持久状态，因此用户改了表单还没保存时，拉取也
// 按改后的值走。请求失败（含候选全部失败）体现在返回结果的 Error/Attempts
// 上，error 只用于入参校验。
func fetchProviderModelsDirectInner(injected *http.Client, protocol ProviderProtocol, baseURL string, apiKey string) (*FetchedModelsResult, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("请先填写 API Key，再拉取模型列表。")
	}
	if strings.TrimSpace(baseURL) == "" {
		return nil, fmt.Errorf("请先填写 Base URL，再拉取模型列表。")
	}
	provider := &ResolvedProvider{
		ID:       "",
		Label:    "",
		Protocol: protocol,
		BaseURL:  baseURL,
		APIKey:   nil,
		Models:   nil,
	}
	return fetchProviderModelsInner(injected, provider, strings.TrimSpace(apiKey)), nil
}
