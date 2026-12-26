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
		BaseURL: "https://alpha.test/v1", APIKey: stringPointer("sk-alpha"),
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
					e.DefaultModelID = stringPointer("model-b")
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
					e.DefaultModelID = stringPointer("model-a")
				})}
			}),
			makeAppState(agents.ProviderPi, func(s *domain.ProviderAppState) {
				s.Additive = true
				s.Entries = []domain.ProviderAppEntry{entryFor("", domain.EntryStatusExternal, func(e *domain.ProviderAppEntry) {
					e.ProviderID = nil
					e.Label = stringPointer("Manual")
				})}
			}),
		},
	}
}

func TestPROV11SyncModelsDialogPreviewPartialFailureAndResultBadge(t *testing.T) {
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
	applyInputs := make(chan domain.ApplyProviderInput, 4)
	api.applyFn = func(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error) {
		applyInputs <- input
		if input.App == agents.ProviderOpencode {
			return domain.ProviderMutationResult{}, errors.New("连接超时")
		}
		return domain.ProviderMutationResult{Action: "apply", Detail: "已写入"}, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-sync-alpha")
	app.WaitFor("id:provider-sync-dialog", time.Second)
	app.Find("text:同步 Alpha 的模型目录")
	app.Find("id:provider-sync-dialog >> text:同步到工具")
	if !app.Exists("id:provider-sync-dialog >> text:参与同步：Codex、OpenCode。勾选的模型会写入并保留在各工具的本提供商条目里，未勾选的会被移除；各工具的默认模型与思考等级保持当前值。") {
		t.Fatal("sync hint missing")
	}
	if !app.Exists("id:provider-sync-dialog >> text:未同步：Claude Code（Claude Code 不支持协议 OpenAI Responses）。") {
		t.Fatal("skip line missing")
	}
	if !app.Exists("id:provider-sync-dialog >> text:" + domain.CodexRestartHint) {
		t.Fatal("codex restart hint missing")
	}
	app.Find("text:已选 2 / 3")
	// 预览按目标顺序请求：Codex -> OpenCode；input 使用 providerSyncInput。
	first := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderCodex })
	if !slicesEqual(first.ModelIDs, []string{"model-b", "model-a"}) || first.DefaultModelID != "model-b" ||
		first.DefaultReasoningLevel == nil || *first.DefaultReasoningLevel != domain.ReasoningHigh {
		t.Fatalf("codex preview input = %+v", first)
	}
	second := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderOpencode })
	if !slicesEqual(second.ModelIDs, []string{"model-b", "model-a"}) || second.DefaultModelID != "model-a" ||
		second.DefaultReasoningLevel == nil || *second.DefaultReasoningLevel != domain.ReasoningMedium {
		t.Fatalf("opencode preview input = %+v", second)
	}
	app.WaitFor("id:provider-sync-diff", time.Second)
	app.WaitFor("id:provider-sync-warnings", time.Second)
	app.Find("text:Codex：默认思考等级 xhigh 不在模型 model-a 的菜单内（可选：low、high、max），已降为 high。")
	syncWarningsFrame := app.Find("id:provider-sync-warnings").WindowFrame()
	syncPreviewFrame := app.Find("id:provider-sync-preview").WindowFrame()
	if syncWarningsFrame.Origin.Y >= syncPreviewFrame.Origin.Y {
		t.Fatalf("sync warnings must sit above the change preview: warnings=%+v preview=%+v", syncWarningsFrame, syncPreviewFrame)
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
	app.WaitForGone("id:provider-sync-dialog", time.Second)
	message := "已同步到 Codex；未同步：Claude Code（Claude Code 不支持协议 OpenAI Responses）；失败：OpenCode：连接超时。"
	app.WaitFor("id:provider-sync-result-alpha", time.Second)
	badge := app.Find("id:provider-sync-result-alpha")
	if badge.Props.Label != message {
		t.Fatalf("result badge label = %q, want %q", badge.Props.Label, message)
	}
	if !strings.Contains(strings.Join(app.Texts(), " "), "!") {
		t.Fatal("danger badge symbol missing")
	}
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
	// 关闭重开：重新取最新目标与初始选择，预览再次自动发起。
	app.Press("id:provider-sync-alpha")
	app.WaitFor("id:provider-sync-dialog", time.Second)
	app.Find("text:已选 2 / 3")
	_ = waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderCodex })
	app.Press("id:provider-sync-close")
	app.WaitForGone("id:provider-sync-dialog", time.Second)
}

func TestPROV11SyncClearsOldResultWhileRunningAndAllBlockedButton(t *testing.T) {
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

	// 结果徽标在开始新同步时立即清掉（用阻塞 apply 观察运行中状态）。
	blockedErr := &domain.ProvidersState{
		ConfigPath: "providers.yaml", Providers: state.Providers,
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiResponses}
				s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
					e.ModelIDs = []string{"model-a"}
					e.DefaultModelID = stringPointer("model-a")
				})}
			}),
		},
	}
	var mu sync.Mutex
	gate := make(chan struct{})
	started := make(chan struct{})
	api2 := &fakeAPI{}
	api2.getStateFn = func() (*domain.ProvidersState, error) {
		mu.Lock()
		defer mu.Unlock()
		return blockedErr, nil
	}
	api2.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		return previewFor(input), nil
	}
	applyCount := 0
	api2.applyFn = func(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error) {
		mu.Lock()
		applyCount++
		n := applyCount
		mu.Unlock()
		if n == 2 {
			close(started)
			<-gate
		}
		return domain.ProviderMutationResult{Action: "apply", Detail: "已写入"}, nil
	}
	app2 := startProvidersApp(t, api2, defaultTestEnv())
	app2.WaitFor("id:provider-card-alpha", time.Second)
	// 先跑一次同步写入结果徽标。
	app2.Press("id:provider-sync-alpha")
	app2.WaitFor("id:provider-sync-dialog", time.Second)
	app2.WaitUntil(time.Second, func() bool { return !app2.Find("id:provider-sync-confirm").Props.Disabled })
	app2.Press("id:provider-sync-confirm")
	app2.WaitForGone("id:provider-sync-dialog", time.Second)
	app2.WaitFor("id:provider-sync-result-alpha", time.Second)
	// 第二次同步：运行中旧徽标应该被清理。
	app2.Press("id:provider-sync-alpha")
	app2.WaitFor("id:provider-sync-dialog", time.Second)
	app2.WaitUntil(time.Second, func() bool { return !app2.Find("id:provider-sync-confirm").Props.Disabled })
	app2.Press("id:provider-sync-confirm")
	<-started
	app2.WaitUntil(time.Second, func() bool { return !app2.Exists("id:provider-sync-result-alpha") })
	close(gate)
	app2.WaitForGone("id:provider-sync-dialog", time.Second)
	app2.WaitFor("id:provider-sync-result-alpha", time.Second)
}

func TestPROV12BatchApplyModeResultTextAndTargetRemains(t *testing.T) {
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
	if !app.Exists("id:provider-sync-dialog >> text:参与应用：Codex、Pi。勾选的模型会写入并保留在所选工具的本提供商条目里，未勾选的会被移除；所选工具的默认模型与思考等级保持当前值。") {
		t.Fatal("apply hint missing")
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
	app.WaitFor("id:provider-sync-result-alpha", time.Second)
	if got := app.Find("id:provider-sync-result-alpha").Props.Label; got != "已应用到 Codex、Pi。" {
		t.Fatalf("apply result text = %q", got)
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
	row := app.Find("id:apply-target-row-codex")
	_ = row
	// Codex 协议不兼容 + 无 Key + 空目录；按钮禁用且无障碍名列出阻断。
	action := app.Find("id:apply-target-action-codex")
	if !action.Props.Disabled || !strings.Contains(action.Props.Label, "不支持协议") || !strings.Contains(action.Props.Label, "API Key") || !strings.Contains(action.Props.Label, "还没有模型") {
		t.Fatalf("blocked label = %q disabled=%v", action.Props.Label, action.Props.Disabled)
	}
	if !app.Find("id:apply-target-check-codex").Props.Disabled {
		t.Fatal("checkbox should be disabled for blockers")
	}
	if !app.Find("id:provider-target-batch").Props.Disabled {
		t.Fatal("batch disabled with no selected")
	}
	app.Press("id:provider-target-cancel")
	app.WaitForGone("id:provider-apply-target-dialog", time.Second)
}
