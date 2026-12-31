package providers

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"reins/internal/agents"
	domain "reins/internal/providers"
)

func syncTestState() *domain.ProvidersState {
	alpha := domain.ProviderView{
		ID: "alpha", Label: "Alpha", Protocol: domain.ProtocolOpenaiResponses,
		BaseURL: "https://alpha.test/v1", APIKey: new("sk-alpha"),
		Models: []domain.ProviderModelView{
			{ID: "model-a", Label: "Model A"},
			{ID: "model-b", Label: "Model B"},
			{ID: "model-c", Label: "Model C"},
		},
	}
	return &domain.ProvidersState{
		ConfigPath: "providers.yaml", Providers: []domain.ProviderView{alpha},
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiResponses}
				s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningMinimal, domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}
				s.DefaultReasoningLevel = levelPointer(domain.ReasoningHigh)
				s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
					e.ModelIDs = []string{"model-b"}
					e.DefaultModelID = new("model-b")
				})}
			}),
			makeAppState(agents.ProviderClaude, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolAnthropicMessages}
				s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusDrifted, func(e *domain.ProviderAppEntry) {
					e.Notes = []string{"base_url 与平台 alpha 当前配置不一致。"}
				})}
			}),
			makeAppState(agents.ProviderOpencode, func(s *domain.ProviderAppState) {
				s.Additive = true
				s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}
				s.DefaultReasoningLevel = levelPointer(domain.ReasoningMedium)
				s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
					e.ModelIDs = []string{"model-a"}
					e.DefaultModelID = new("model-a")
				})}
			}),
			makeAppState(agents.ProviderPi, func(s *domain.ProviderAppState) {
				s.Additive = true
				s.Entries = []domain.ProviderAppEntry{entryFor("", domain.EntryStatusExternal, func(e *domain.ProviderAppEntry) {
					e.ProviderID = nil
					e.Label = new("Manual")
				})}
			}),
		},
	}
}

func TestPROV11SyncModelsDialogPreviewPartialFailureNotification(t *testing.T) {
	state := syncTestState()
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) {
		cp := *state
		cp.Providers = append([]domain.ProviderView{}, state.Providers...)
		cp.Apps = append([]domain.ProviderAppState{}, state.Apps...)
		return &cp, nil
	}
	previewInputs := make(chan domain.ApplyProviderInput, 16)
	api.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		previewInputs <- input
		if input.App == agents.ProviderCodex {
			return previewFor(input, "默认思考等级 xhigh 不在模型 model-a 的菜单内（可选：low、high、max），已降为 high。"), nil
		}
		return previewFor(input), nil
	}
	applyInputs := make(chan domain.ApplyProviderInput, 8)
	var openAttemptsMu sync.Mutex
	openAttempts := 0
	api.applyFn = func(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error) {
		applyInputs <- input
		if input.App == agents.ProviderOpencode {
			openAttemptsMu.Lock()
			openAttempts++
			attempt := openAttempts
			openAttemptsMu.Unlock()
			if attempt == 1 {
				return domain.ProviderMutationResult{}, errors.New("连接超时")
			}
		}
		return domain.ProviderMutationResult{Action: "apply", Detail: "已写入", Warnings: []string{"同步执行警告。"}}, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-sync-alpha")
	app.WaitFor("id:provider-sync-dialog", time.Second)
	app.Find("text:同步 Alpha 的模型目录")
	app.Find("id:provider-sync-dialog >> text:同步到工具")
	for _, key := range []string{"codex", "opencode"} {
		if !app.Exists("id:provider-sync-target-"+key) || !hasIconDescendant(app.Find("id:provider-sync-target-agent-icon-"+key)) {
			t.Fatalf("sync target %s chip missing agent icon", key)
		}
	}
	if !app.Exists("id:provider-sync-target-codex >> text:Codex") || !app.Exists("id:provider-sync-target-opencode >> text:OpenCode") {
		t.Fatal("sync target chips missing tool names")
	}
	if app.Exists("id:provider-sync-target-claude") {
		t.Fatal("skipped tool must not appear as a sync target chip")
	}
	if !app.Exists("id:provider-sync-hint >> text:勾选的模型会写入并保留在各工具的本提供商条目里，未勾选的会被移除；各工具的默认模型保持当前值，默认思考等级按下方模型设置写入。每个模型的默认思考等级会写入 Codex、OpenCode；默认取模型支持的最高档。") {
		t.Fatal("combined sync hint missing")
	}
	if app.Exists("id:provider-sync-model-reasoning") {
		t.Fatal("sync reasoning hint must be merged into provider-sync-hint below the model list")
	}
	if app.Exists("id:provider-sync-dialog >> text:变更预览会自动生成；确认前请先核对与当前选择一致的 diff。") {
		t.Fatal("preview hint must be removed")
	}
	if !app.Exists("id:provider-sync-dialog >> text:未同步：Claude Code（Claude Code 不支持协议 OpenAI Responses）。") {
		t.Fatal("skip line missing")
	}
	app.Find("text:已选 2 / 3")
	// 预览按目标顺序请求：Codex -> OpenCode；input 使用 providerSyncInput。
	first := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderCodex })
	if !slicesEqual(first.ModelIDs, []string{"model-b", "model-a"}) || first.DefaultModelID != "model-b" ||
		first.DefaultReasoningLevel == nil || *first.DefaultReasoningLevel != domain.ReasoningHigh || !first.PreserveDefaultModel {
		t.Fatalf("codex preview input = %+v", first)
	}
	second := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderOpencode })
	if !slicesEqual(second.ModelIDs, []string{"model-b", "model-a"}) || second.DefaultModelID != "model-a" ||
		second.DefaultReasoningLevel == nil || *second.DefaultReasoningLevel != domain.ReasoningMedium {
		t.Fatalf("opencode preview input = %+v", second)
	}
	app.WaitFor("id:provider-sync-diff", time.Second)
	if !app.Exists("id:provider-sync-diff >> id:diff-preview-app-codex >> id:diff-apply-note-codex >> text:" + domain.CodexRestartHint) {
		t.Fatal("codex restart hint should render after the preview agent name")
	}
	if app.Exists("id:provider-sync-diff >> id:diff-preview-app-opencode >> id:diff-apply-note-opencode") {
		t.Fatal("apply notes must only attach to the matching agent group")
	}
	app.WaitFor("id:provider-sync-warnings", time.Second)
	if !app.Exists("id:provider-sync-warnings >> text:Codex：默认思考等级 xhigh 不在模型 model-a 的菜单内（可选：low、high、max），已降为 high。") {
		t.Fatal("sync warnings must be rendered in the in-app notification")
	}
	if app.Exists("id:provider-sync-dialog >> id:provider-sync-warnings") {
		t.Fatal("sync warnings must not occupy a slot inside the dialog")
	}
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:provider-sync-confirm").Props.Disabled })

	// 取消 model-b：只留 model-a，默认模型顺延为 model-a，各工具重新预览。
	app.Press("id:model-selection-item-model-b")
	app.WaitFor("text:已选 1 / 3", time.Second)
	codexNext := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderCodex && len(v.ModelIDs) == 1
	})
	if !slicesEqual(codexNext.ModelIDs, []string{"model-a"}) || codexNext.DefaultModelID != "model-a" {
		t.Fatalf("codex reselected = %+v", codexNext)
	}
	openNext := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderOpencode && len(v.ModelIDs) == 1
	})
	if !slicesEqual(openNext.ModelIDs, []string{"model-a"}) || openNext.DefaultModelID != "model-a" {
		t.Fatalf("opencode reselected = %+v", openNext)
	}
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:provider-sync-confirm").Props.Disabled })

	app.Press("id:provider-sync-confirm")
	appliedCodex := waitInput(t, applyInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderCodex })
	appliedOpen := waitInput(t, applyInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderOpencode })
	if !slicesEqual(appliedCodex.ModelIDs, []string{"model-a"}) || appliedCodex.DefaultModelID != "model-a" ||
		appliedCodex.DefaultReasoningLevel == nil || *appliedCodex.DefaultReasoningLevel != domain.ReasoningHigh {
		t.Fatalf("applied codex = %+v", appliedCodex)
	}
	if !slicesEqual(appliedOpen.ModelIDs, []string{"model-a"}) || appliedOpen.DefaultModelID != "model-a" ||
		appliedOpen.DefaultReasoningLevel == nil || *appliedOpen.DefaultReasoningLevel != domain.ReasoningMedium {
		t.Fatalf("applied opencode = %+v", appliedOpen)
	}
	// 部分失败：保持弹窗打开，结果句走应用内错误通知（手动关闭）；列表行不渲染结果徽标。
	app.WaitFor("id:provider-sync-dialog", time.Second)
	message := "已同步到 Codex；未同步：Claude Code（Claude Code 不支持协议 OpenAI Responses）；失败：OpenCode：连接超时。"
	app.WaitFor("id:provider-sync-error", time.Second)
	if !app.Exists("id:provider-sync-error >> text:" + message) {
		t.Fatalf("sync error notification missing %q", message)
	}
	app.WaitFor("id:provider-sync-warnings >> text:Codex：同步执行警告。", time.Second)
	if app.Exists("id:provider-sync-dialog >> id:provider-sync-error") {
		t.Fatal("partial failure must not use a dialog error slot")
	}
	if app.Exists("id:provider-sync-result-alpha") {
		t.Fatal("sync result must not be rendered as a list row badge")
	}
	// 部分失败后重读整页状态并刷新预览；确认按钮在预览落地后恢复，可直接重试。
	refreshCodex := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderCodex })
	refreshOpen := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderOpencode })
	if !slicesEqual(refreshCodex.ModelIDs, []string{"model-a"}) || !slicesEqual(refreshOpen.ModelIDs, []string{"model-a"}) {
		t.Fatalf("refreshed preview inputs = codex:%+v opencode:%+v", refreshCodex, refreshOpen)
	}
	app.WaitFor("id:provider-sync-diff", time.Second)
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:provider-sync-confirm").Props.Disabled })
	calls := api.Calls()
	// Apply 串行顺序 Codex -> OpenCode，随后整页重读，不调用单卡刷新。
	getStateCount := 0
	for _, call := range calls {
		if call == "GetProvidersState" {
			getStateCount++
		}
		if strings.HasPrefix(call, "GetProviderAppState") {
			t.Fatalf("sync should reload whole state, got %q", call)
		}
	}
	if getStateCount != 2 {
		t.Fatalf("GetProvidersState calls = %d, calls=%v", getStateCount, calls)
	}
	// 重试：第二次全部成功，弹窗关闭且错误句清除，仍不写列表行结果徽标。
	app.Press("id:provider-sync-confirm")
	retryCodex := waitInput(t, applyInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderCodex })
	retryOpen := waitInput(t, applyInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderOpencode })
	if !slicesEqual(retryCodex.ModelIDs, []string{"model-a"}) || !slicesEqual(retryOpen.ModelIDs, []string{"model-a"}) {
		t.Fatalf("retried apply inputs = codex:%+v opencode:%+v", retryCodex, retryOpen)
	}
	app.WaitForGone("id:provider-sync-dialog", time.Second)
	if app.Exists("id:provider-sync-result-alpha") {
		t.Fatal("closing sync dialog must not write a list row result badge")
	}
	// 错误通知按规则常驻到手动关闭；关闭重开不会留下旧错误提示。
	if !app.Exists("id:provider-sync-error") {
		t.Fatal("error notification must stay until dismissed")
	}
	app.Press("id:provider-sync-error-close")
	app.WaitForGone("id:provider-sync-error", time.Second)
	app.Press("id:provider-sync-warnings-close")
	app.WaitForGone("id:provider-sync-warnings", time.Second)
	app.Press("id:provider-sync-alpha")
	app.WaitFor("id:provider-sync-dialog", time.Second)
	app.Find("text:已选 2 / 3")
	if app.Exists("id:provider-sync-error") {
		t.Fatal("reopened sync dialog must not keep old error")
	}
	_ = waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderCodex })
	app.Press("id:provider-sync-close")
	app.WaitForGone("id:provider-sync-dialog", time.Second)
}

func TestPROV11AllBlockedButtonAndSuccessClosesWithoutResultBadge(t *testing.T) {
	state := syncTestState()
	// 只在一个被协议阻断的工具里应用：同步按钮显示但禁用。
	blocked := &domain.ProvidersState{
		ConfigPath: "providers.yaml", Providers: state.Providers,
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderClaude, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolAnthropicMessages}
				s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied)}
			}),
		},
	}
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return blocked, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	btn := app.Find("id:provider-sync-alpha")
	if !btn.Props.Disabled {
		t.Fatal("sync button must be disabled when all candidates blocked")
	}
	if btn.Props.Label != "同步模型" {
		t.Fatalf("sync button label = %q", btn.Props.Label)
	}
	app.Hover("id:provider-sync-alpha")
	app.Advance(600 * time.Millisecond)
	app.WaitUntil(time.Second, func() bool {
		return len(app.Query("text:无法同步：Claude Code（Claude Code 不支持协议 OpenAI Responses）。")) > 0
	})

	// 成功同步：关闭弹窗，状态由整页重读表达，列表行不出现结果徽标。
	appliedState := &domain.ProvidersState{
		ConfigPath: "providers.yaml", Providers: state.Providers,
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiResponses}
				s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
					e.ModelIDs = []string{"model-a"}
					e.DefaultModelID = new("model-a")
				})}
			}),
		},
	}
	api2 := &fakeAPI{}
	api2.getStateFn = func() (*domain.ProvidersState, error) { return appliedState, nil }
	api2.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		return previewFor(input), nil
	}
	api2.applyFn = func(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error) {
		return domain.ProviderMutationResult{Action: "apply", Detail: "已写入", Warnings: []string{"同步执行警告。"}}, nil
	}
	app2 := startProvidersApp(t, api2, defaultTestEnv())
	app2.WaitFor("id:provider-card-alpha", time.Second)
	app2.Press("id:provider-sync-alpha")
	app2.WaitFor("id:provider-sync-dialog", time.Second)
	app2.WaitUntil(time.Second, func() bool { return !app2.Find("id:provider-sync-confirm").Props.Disabled })
	app2.Press("id:provider-sync-confirm")
	app2.WaitForGone("id:provider-sync-dialog", time.Second)
	app2.WaitFor("id:provider-card-alpha", time.Second)
	app2.WaitFor("id:provider-sync-warnings >> text:同步执行警告。", time.Second)
	if app2.Exists("id:provider-sync-result-alpha") {
		t.Fatal("successful sync must not render a list row result badge")
	}
	if app2.Exists("id:provider-sync-error") {
		t.Fatal("successful sync must not leave a dialog error")
	}
	getStateCount := 0
	for _, call := range api2.Calls() {
		if call == "GetProvidersState" {
			getStateCount++
		}
	}
	if getStateCount != 2 {
		t.Fatalf("GetProvidersState calls = %d, want 2 (initial + reload)", getStateCount)
	}
}

func TestPROV12BatchApplyModeAndTargetRemains(t *testing.T) {
	state := syncTestState()
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	api.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		return previewFor(input), nil
	}
	applyInputs := make(chan domain.ApplyProviderInput, 4)
	api.applyFn = func(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error) {
		applyInputs <- input
		return domain.ProviderMutationResult{Action: "apply", Detail: "已写入"}, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-apply-targets-alpha")
	app.WaitFor("id:provider-apply-target-dialog", time.Second)
	app.Press("id:apply-target-check-pi")
	app.Press("id:apply-target-check-codex")
	app.Find("text:批量应用所选（2）")
	app.Press("id:provider-target-batch")
	app.WaitFor("id:provider-sync-dialog", time.Second)
	if !app.Exists("id:provider-apply-target-dialog") {
		t.Fatal("target dialog should stay under batch dialog")
	}
	app.Find("text:应用 Alpha 到所选工具")
	if !app.Exists(`id:provider-sync-dialog >> text:"应用到工具"`) {
		t.Fatal("apply eyebrow missing")
	}
	for _, key := range []string{"codex", "pi"} {
		if !app.Exists("id:provider-sync-target-"+key) || !hasIconDescendant(app.Find("id:provider-sync-target-agent-icon-"+key)) {
			t.Fatalf("apply target %s chip missing agent icon", key)
		}
	}
	if !app.Exists("id:provider-sync-hint >> text:勾选的模型会写入并保留在所选工具的本提供商条目里，未勾选的会被移除；所选工具的默认模型保持当前值，默认思考等级按下方模型设置写入。每个模型的默认思考等级会写入 Codex、Pi；默认取模型支持的最高档。") {
		t.Fatal("combined apply hint missing")
	}
	app.Find("text:确认应用")
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:provider-sync-confirm").Props.Disabled })
	app.Press("id:provider-sync-confirm")
	appliedCodex := waitInput(t, applyInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderCodex })
	appliedPi := waitInput(t, applyInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderPi })
	if !slicesEqual(appliedCodex.ModelIDs, []string{"model-a", "model-b", "model-c"}) || appliedCodex.DefaultModelID != "model-b" ||
		appliedCodex.DefaultReasoningLevel == nil || *appliedCodex.DefaultReasoningLevel != domain.ReasoningHigh {
		t.Fatalf("batch codex input = %+v", appliedCodex)
	}
	if !slicesEqual(appliedPi.ModelIDs, []string{"model-a", "model-b", "model-c"}) || appliedPi.DefaultModelID != "model-a" {
		t.Fatalf("batch pi input = %+v", appliedPi)
	}
	app.WaitForGone("id:provider-sync-dialog", time.Second)
	if app.Exists("id:provider-sync-result-alpha") {
		t.Fatal("batch apply success must not render a list row result badge")
	}
	if app.Exists("id:provider-sync-error") {
		t.Fatal("batch apply success must not leave a dialog error")
	}
	app.Find("id:provider-apply-target-dialog")
	app.Press("id:provider-target-close")
	app.WaitForGone("id:provider-apply-target-dialog", time.Second)
}

func TestPROV13ApplyBlockersAndEmptyCatalog(t *testing.T) {
	state := syncTestState()
	provider := state.Providers[0]
	provider.APIKey = nil
	provider.Models = []domain.ProviderModelView{}
	provider.Protocol = domain.ProtocolAnthropicMessages
	state.Providers[0] = provider
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-apply-targets-alpha")
	app.WaitFor("id:provider-apply-target-dialog", time.Second)
	// Codex 协议不兼容，直接不展示；Claude 协议兼容但无 Key + 空目录，保持禁用并列出阻断。
	if app.Exists("id:apply-target-row-codex") {
		t.Fatal("协议不兼容的 Codex 不应展示")
	}
	action := app.Find("id:apply-target-action-claude")
	if !action.Props.Disabled || strings.Contains(action.Props.Label, "不支持协议") || !strings.Contains(action.Props.Label, "API Key") || !strings.Contains(action.Props.Label, "还没有模型") {
		t.Fatalf("blocked label = %q disabled=%v", action.Props.Label, action.Props.Disabled)
	}
	if !app.Find("id:apply-target-check-claude").Props.Disabled {
		t.Fatal("checkbox should be disabled for blockers")
	}
	if !app.Find("id:provider-target-batch").Props.Disabled {
		t.Fatal("batch disabled with no selected")
	}
	app.Press("id:provider-target-cancel")
	app.WaitForGone("id:provider-apply-target-dialog", time.Second)
}
