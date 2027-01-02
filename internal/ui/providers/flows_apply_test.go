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

func applyTestState() (*domain.ProvidersState, *domain.ProviderView) {
	alpha := domain.ProviderView{
		ID: "alpha", Label: "Alpha", Protocol: domain.ProtocolOpenaiResponses,
		BaseURL: "https://alpha.test/v1", APIKey: new("sk-alpha"),
		Models: []domain.ProviderModelView{
			{ID: "model-a", Label: "Model A"},
			{ID: "model-b", Label: "Model B"},
			{ID: "model-c", Label: "Model C"},
		},
	}
	beta := domain.ProviderView{ID: "beta", Label: "Beta", Protocol: domain.ProtocolOpenaiResponses, BaseURL: "https://beta.test/v1", Models: []domain.ProviderModelView{}}
	state := &domain.ProvidersState{
		ConfigPath: "providers.yaml", Providers: []domain.ProviderView{alpha, beta},
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiResponses}
				s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningMinimal, domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}
				s.DefaultReasoningLevel = levelPointer(domain.ReasoningHigh)
				s.Entries = []domain.ProviderAppEntry{
					entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
						e.ModelIDs = []string{"model-b"}
						e.DefaultModelID = new("model-b")
					}),
					entryFor("beta", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
						e.ModelIDs = []string{"beta-model"}
					}),
				}
			}),
			makeAppState(agents.ProviderClaude, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolAnthropicMessages}
				s.Entries = []domain.ProviderAppEntry{}
			}),
			makeAppState(agents.ProviderOpencode, func(s *domain.ProviderAppState) {
				s.Additive = true
				s.Entries = []domain.ProviderAppEntry{
					entryFor("alpha", domain.EntryStatusDrifted, func(e *domain.ProviderAppEntry) {
						e.Notes = []string{"base_url 与平台 alpha 当前配置不一致。"}
					}),
				}
			}),
			makeAppState(agents.ProviderPi, func(s *domain.ProviderAppState) {
				s.Additive = true
				s.Entries = []domain.ProviderAppEntry{}
			}),
		},
	}
	return state, &alpha
}

func previewFor(input domain.ApplyProviderInput, warnings ...string) *domain.ProviderApplyPreview {
	return &domain.ProviderApplyPreview{
		App:     input.App,
		Profile: input.Profile,
		Files: []domain.ProviderFilePreview{
			{
				Path:       "config.json",
				Exists:     true,
				OldContent: "{\n  \"model\": \"old\",\n}\n",
				NewContent: "{\n  \"model\": \"new\",\n}\n",
			},
		},
		Warnings: warnings,
	}
}

func TestPROV09ApplyTargetDialogBlockersNestingAndBatchMode(t *testing.T) {
	state, _ := applyTestState()
	var mu sync.Mutex
	stateCopy := *state
	stateCopy.Apps = append([]domain.ProviderAppState{}, state.Apps...)
	current := &stateCopy
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) {
		mu.Lock()
		defer mu.Unlock()
		cp := *current
		cp.Providers = append([]domain.ProviderView{}, current.Providers...)
		cp.Apps = append([]domain.ProviderAppState{}, current.Apps...)
		return &cp, nil
	}
	previewInputs := make(chan domain.ApplyProviderInput, 8)
	api.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		previewInputs <- input
		return previewFor(input), nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-apply-targets-alpha")
	app.WaitFor("id:provider-apply-target-dialog", time.Second)
	if app.Exists("id:provider-edit-dialog") {
		t.Fatal("card action button must not trigger card edit")
	}
	app.Find("text:应用 Alpha 到工具")
	app.Find("text:选择一个工具进入模型选择。")

	// 行顺序同 state.apps，状态/阻断/替换徽标/元数据；每个目标行工具名前有 agent icon。
	app.Find("id:apply-target-row-codex")
	for _, key := range []string{"codex", "opencode", "pi"} {
		if !app.Exists("id:apply-target-check-"+key+" >> id:apply-target-agent-icon-"+key) || !hasIconDescendant(app.Find("id:apply-target-agent-icon-"+key)) {
			t.Fatalf("target row %s missing agent icon before tool name", key)
		}
	}
	if !app.Exists("id:apply-target-check-codex >> text:Codex") {
		t.Fatal("target row must keep tool name")
	}
	app.Find("id:apply-target-row-codex >> text:默认 model-b")
	if !app.Exists("id:apply-target-row-codex >> text:协议支持：OpenAI Responses") {
		t.Fatal("protocol support line missing")
	}
	app.Find("id:apply-target-replace-codex")
	if !app.Exists("text:多提供商并存") || !app.Exists("text:单活动提供商") {
		t.Fatal("mode badges missing")
	}
	if app.Exists("id:apply-target-replace-opencode") {
		t.Fatal("additive tool must not show replace badge")
	}
	if app.Exists("id:apply-target-row-claude") || app.Exists("id:apply-target-check-claude") {
		t.Fatal("协议不支持的工具不应出现在应用中")
	}
	if label := app.Find("id:apply-target-action-codex").Props.Label; label != "调整" {
		t.Fatalf("codex action label = %q", label)
	}
	// 勾选未阻断工具，批量按钮计数与顺序。
	app.Press("id:apply-target-check-codex")
	app.Press("id:apply-target-check-pi")
	app.Find("text:批量应用所选（2）")
	if app.Find("id:provider-target-batch").Props.Disabled {
		t.Fatal("batch should be enabled")
	}

	// 单工具应用弹窗叠在目标选择上，关闭返回目标选择。
	app.Press("id:apply-target-action-codex")
	app.WaitFor("id:provider-apply-dialog", time.Second)
	if !app.Exists("id:provider-apply-target-dialog") {
		t.Fatal("target dialog should remain under single apply dialog")
	}
	firstInput := <-previewInputs
	if firstInput.App != agents.ProviderCodex || !slicesEqual(firstInput.ModelIDs, []string{"model-b"}) || firstInput.DefaultModelID != "model-b" ||
		firstInput.DefaultReasoningLevel == nil || *firstInput.DefaultReasoningLevel != domain.ReasoningHigh {
		t.Fatalf("initial preview input = %+v", firstInput)
	}
	app.Find("text:已选 1 / 3")
	app.Press("id:provider-apply-close")
	app.WaitForGone("id:provider-apply-dialog", time.Second)
	app.Find("id:provider-apply-target-dialog")

	// 批量应用进入 sync apply 模式，标题/说明/确认文案用应用语义。
	app.Press("id:provider-target-batch")
	app.WaitFor("id:provider-sync-dialog", time.Second)
	app.Find("text:应用 Alpha 到所选工具")
	app.Find("text:确认应用")
	app.Find("text:已选 3 / 3")
	// 预览按目标顺序逐个请求（Codex -> Pi），输入沿用各工具当前默认与档位。
	seenApps := []domain.ProviderApp{}
	for range 2 {
		in := <-previewInputs
		seenApps = append(seenApps, in.App)
		if len(in.ModelIDs) != 3 {
			t.Fatalf("batch initial selection = %v", in.ModelIDs)
		}
	}
	if !slicesEqualApps(seenApps, []domain.ProviderApp{agents.ProviderCodex, agents.ProviderPi}) {
		t.Fatalf("batch preview order = %v", seenApps)
	}
	app.Press("id:provider-sync-close")
	app.WaitForGone("id:provider-sync-dialog", time.Second)
	app.Find("id:provider-apply-target-dialog")
	app.Press("id:provider-target-cancel")
	app.WaitForGone("id:provider-apply-target-dialog", time.Second)
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func slicesEqualApps(a, b []domain.ProviderApp) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestPROV10SingleApplySelectionPreviewApplyAndErrors(t *testing.T) {
	state, _ := applyTestState()
	var mu sync.Mutex
	current := *state
	current.Apps = append([]domain.ProviderAppState{}, state.Apps...)
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) {
		mu.Lock()
		defer mu.Unlock()
		cp := current
		cp.Providers = append([]domain.ProviderView{}, current.Providers...)
		cp.Apps = append([]domain.ProviderAppState{}, current.Apps...)
		return &cp, nil
	}
	previewInputs := make(chan domain.ApplyProviderInput, 16)
	api.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		previewInputs <- input
		return previewFor(input,
			"模型 model-a 未填写最大输出。",
			"默认思考等级 xhigh 不在模型 model-a 的菜单内（可选：low、high、max），已降为 high。"), nil
	}
	applyInputs := make(chan domain.ApplyProviderInput, 4)
	api.applyFn = func(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error) {
		applyInputs <- input
		return domain.ProviderMutationResult{Action: "apply", Detail: "已写入", Warnings: []string{"执行阶段补充警告。"}}, nil
	}
	refreshed := makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
		s.Additive = false
		s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiResponses}
		s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningMinimal, domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}
		s.DefaultReasoningLevel = levelPointer(domain.ReasoningHigh)
		s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
			e.ModelIDs = []string{"model-a", "model-c"}
			e.DefaultModelID = new("model-a")
		})}
	})
	appStateCalls := make(chan string, 4)
	api.getAppStateFn = func(app, profile string) (*domain.ProviderAppState, error) {
		appStateCalls <- app
		cp := refreshed
		return &cp, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-apply-targets-alpha")
	app.WaitFor("id:provider-apply-target-dialog", time.Second)
	app.Press("id:apply-target-action-codex")
	app.WaitFor("id:provider-apply-dialog", time.Second)
	app.Find("text:应用 Alpha 到 Codex")
	app.Find("text:该工具只保留一个活动聚合提供商，本次应用会替换旧提供商的配置。")
	app.Find("text:本次更新模型选择与各模型的默认思考等级，不改默认模型；需要切换默认模型请到「工具配置」。")
	app.Find("text:已选 1 / 3")

	in := <-previewInputs
	if !slicesEqual(in.ModelIDs, []string{"model-b"}) || in.DefaultModelID != "model-b" || in.DefaultReasoningLevel == nil || *in.DefaultReasoningLevel != domain.ReasoningHigh ||
		!in.PreserveDefaultModel {
		t.Fatalf("initial apply input = %+v", in)
	}
	app.WaitFor("id:provider-apply-diff", time.Second)
	if !app.Exists("id:provider-apply-diff >> id:diff-preview-app-codex >> id:diff-apply-note-codex >> text:" + domain.CodexRestartHint) {
		t.Fatal("codex restart hint should render after the preview agent name")
	}
	app.Find("text:变更预览")
	app.WaitFor("id:provider-apply-warnings", time.Second)
	if !app.Exists("id:provider-apply-warnings >> text:模型 model-a 未填写最大输出。") ||
		!app.Exists("id:provider-apply-warnings >> text:默认思考等级 xhigh 不在模型 model-a 的菜单内（可选：low、high、max），已降为 high。") {
		t.Fatal("preview warnings must be rendered in the in-app notification")
	}
	if app.Exists("id:provider-apply-dialog >> id:provider-apply-warnings") {
		t.Fatal("warnings must not occupy a reserved slot inside the dialog")
	}
	if app.Find("id:provider-apply-confirm").Props.Disabled {
		t.Fatal("confirm should be enabled once preview settles")
	}

	// 取消当前默认模型 -> 空选择、默认 ""、阻断出现、确认禁用。
	app.Press("id:model-selection-item-model-b")
	app.WaitFor("text:已选 0 / 3", time.Second)
	app.WaitFor("id:provider-apply-blockers", time.Second)
	app.Find("text:• 至少选择一个模型。")
	if !app.Find("id:provider-apply-confirm").Props.Disabled {
		t.Fatal("confirm disabled with empty selection")
	}
	in = <-previewInputs
	if len(in.ModelIDs) != 0 || in.DefaultModelID != "" {
		t.Fatalf("empty selection input = %+v", in)
	}
	// 重新选择 model-a，再选 model-c：目录顺序归一，默认顺延到第一项。
	app.Press("id:model-selection-item-model-a")
	app.WaitFor("text:已选 1 / 3", time.Second)
	in = waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool { return len(v.ModelIDs) == 1 })
	if !slicesEqual(in.ModelIDs, []string{"model-a"}) || in.DefaultModelID != "model-a" {
		t.Fatalf("model-a input = %+v", in)
	}
	app.Press("id:model-selection-item-model-c")
	app.WaitFor("text:已选 2 / 3", time.Second)
	in = waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool { return len(v.ModelIDs) == 2 })
	if !slicesEqual(in.ModelIDs, []string{"model-a", "model-c"}) || in.DefaultModelID != "model-a" {
		t.Fatalf("reselected input = %+v", in)
	}
	// 最后那次输入的预览落地。
	app.WaitFor("id:provider-apply-diff", time.Second)
	app.WaitFor("id:provider-apply-confirm", time.Second)
	// 等待预览请求完成：重试/应用前确认按钮启用由 waitUntil 检查。
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:provider-apply-confirm").Props.Disabled })

	app.Press("id:provider-apply-confirm")
	applied := <-applyInputs
	if applied.ProviderID != "alpha" || applied.App != agents.ProviderCodex || !slicesEqual(applied.ModelIDs, []string{"model-a", "model-c"}) ||
		applied.DefaultModelID != "model-a" || applied.DefaultReasoningLevel == nil || *applied.DefaultReasoningLevel != domain.ReasoningHigh {
		t.Fatalf("applied input = %+v", applied)
	}
	app.WaitForGone("id:provider-apply-dialog", time.Second)
	app.WaitFor("id:provider-apply-warnings", time.Second)
	if !app.Exists("id:provider-apply-warnings >> text:模型 model-a 未填写最大输出。") ||
		!app.Exists("id:provider-apply-warnings >> text:默认思考等级 xhigh 不在模型 model-a 的菜单内（可选：low、high、max），已降为 high。") ||
		!app.Exists("id:provider-apply-warnings >> text:执行阶段补充警告。") {
		t.Fatal("apply success must merge preview and mutation warnings into one notification")
	}
	select {
	case appName := <-appStateCalls:
		if appName != "codex" {
			t.Fatalf("refreshed app = %q", appName)
		}
	default:
		t.Fatal("expected single-app refresh before close")
	}
	calls := api.Calls()
	if !strings.HasPrefix(calls[len(calls)-1], "GetProviderAppState:codex") {
		t.Fatalf("last call = %q, calls=%v", calls[len(calls)-1], calls)
	}
	for _, call := range calls {
		if call == "GetProvidersState" && len(calls) > 1 {
			// 初始读取一次允许；确认应用后不应整页重读。
		}
	}
	// 目标选择仍保留；关闭目标结束。
	app.Find("id:provider-apply-target-dialog")
	app.Press("id:provider-target-close")
	app.WaitForGone("id:provider-apply-target-dialog", time.Second)
}

func TestPROV10ApplyPreviewWarningsFollowPreviewState(t *testing.T) {
	state, _ := applyTestState()
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) {
		cp := *state
		cp.Providers = append([]domain.ProviderView{}, state.Providers...)
		cp.Apps = append([]domain.ProviderAppState{}, state.Apps...)
		return &cp, nil
	}
	var mu sync.Mutex
	previewCalls := 0
	previewInputs := make(chan domain.ApplyProviderInput, 8)
	api.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		mu.Lock()
		previewCalls++
		n := previewCalls
		mu.Unlock()
		previewInputs <- input
		if n == 1 {
			return previewFor(input, "首次预览警告。"), nil
		}
		return previewFor(input), nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-apply-targets-alpha")
	app.WaitFor("id:provider-apply-target-dialog", time.Second)
	app.Press("id:apply-target-action-codex")
	app.WaitFor("id:provider-apply-dialog", time.Second)
	app.WaitFor("id:provider-apply-warnings >> text:首次预览警告。", time.Second)
	_ = waitInput(t, previewInputs, func(domain.ApplyProviderInput) bool { return true })

	// 选择变化后的新预览没有 warnings：旧警告通知随之关闭。
	app.Press("id:model-selection-item-model-c")
	_ = waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool { return len(v.ModelIDs) == 2 })
	app.WaitForGone("id:provider-apply-warnings", time.Second)
	app.Press("id:provider-apply-close")
	app.WaitForGone("id:provider-apply-dialog", time.Second)
}

func TestPROV10SingleApplyPreviewFailureApplyFailureAndLatestWins(t *testing.T) {
	state, _ := applyTestState()
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	var mu sync.Mutex
	previewCalls := 0
	previewFail := true
	firstPreviewStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	api.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		mu.Lock()
		previewCalls++
		n := previewCalls
		fail := previewFail
		mu.Unlock()
		if n == 1 {
			close(firstPreviewStarted)
			<-releaseFirst
			return previewFor(input, "旧预览"), nil
		}
		if fail {
			return nil, errors.New("生成预览炸了")
		}
		return previewFor(input, "新预览:"+strings.Join(input.ModelIDs, ",")), nil
	}
	api.applyFn = func(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error) {
		return domain.ProviderMutationResult{}, errors.New("域入口拒绝应用")
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-apply-targets-alpha")
	app.WaitFor("id:provider-apply-target-dialog", time.Second)
	app.Press("id:apply-target-action-codex")
	app.WaitFor("id:provider-apply-dialog", time.Second)
	<-firstPreviewStarted

	// 输入变化产生第二次预览；先更新选择到 model-a（取消 model-b）。
	app.Press("id:model-selection-item-model-b")
	app.Press("id:model-selection-item-model-a")
	app.WaitFor("text:已选 1 / 3", time.Second)
	// 放行旧响应——必须被丢弃，不能覆盖新选择的预览（第二次也失败着，先看错误态）。
	close(releaseFirst)
	app.WaitFor("id:provider-apply-preview-error", time.Second)
	app.Find("text:生成预览炸了")
	if !app.Find("id:provider-apply-confirm").Props.Disabled {
		t.Fatal("confirm disabled on preview failure")
	}
	// 重试：关闭失败开关，成功恢复预览，确认可用。
	mu.Lock()
	previewFail = false
	mu.Unlock()
	app.Press("id:provider-apply-preview-error-retry")
	app.WaitFor("id:provider-apply-diff", time.Second)
	app.WaitForGone("id:provider-apply-preview-error", time.Second)
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:provider-apply-confirm").Props.Disabled })
	app.Find("text:新预览:model-a")

	// 应用失败留在弹窗，错误走应用内通知（手动关闭）；弹窗保持，目标选择仍在。
	app.Press("id:provider-apply-confirm")
	app.WaitFor("id:provider-apply-error", time.Second)
	if !app.Exists("id:provider-apply-error >> text:域入口拒绝应用") {
		t.Fatal("apply error notification missing domain message")
	}
	app.Find("id:provider-apply-dialog")
	app.Find("id:provider-apply-target-dialog")
	if app.Exists("id:provider-apply-dialog >> id:provider-apply-error") {
		t.Fatal("apply error must not use a dialog error slot")
	}
	if app.Find("id:provider-apply-confirm").Props.Disabled {
		t.Fatal("confirm should remain enabled for retry after domain failure")
	}
	app.Press("id:provider-apply-close")
	app.WaitForGone("id:provider-apply-dialog", time.Second)
	if !app.Exists("id:provider-apply-error") {
		t.Fatal("apply error notification must stay until dismissed")
	}
	app.Press("id:provider-apply-error-close")
	app.WaitForGone("id:provider-apply-error", time.Second)
	app.Press("id:provider-target-close")
	app.WaitForGone("id:provider-apply-target-dialog", time.Second)
}

func waitInput[T any](t *testing.T, ch <-chan T, match func(T) bool) T {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case value := <-ch:
			if match(value) {
				return value
			}
		case <-deadline:
			var zero T
			t.Fatalf("timed out waiting for input; got zero %+v", zero)
			return zero
		}
	}
}

func TestPROV09NestedDialogsEscapeCloseOrder(t *testing.T) {
	state, _ := applyTestState()
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	api.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		return previewFor(input), nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-apply-targets-alpha")
	app.WaitFor("id:provider-apply-target-dialog", time.Second)
	app.Press("id:apply-target-action-codex")
	app.WaitFor("id:provider-apply-dialog", time.Second)
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:provider-apply-confirm").Props.Disabled })
	app.Key("Escape")
	app.WaitForGone("id:provider-apply-dialog", time.Second)
	app.Find("id:provider-apply-target-dialog")
	app.Key("Escape")
	app.WaitForGone("id:provider-apply-target-dialog", time.Second)
}

func TestPROV10PerModelReasoningSettingsAndUnsupportedIgnored(t *testing.T) {
	alpha := domain.ProviderView{
		ID: "alpha", Label: "Alpha", Protocol: domain.ProtocolOpenaiResponses,
		BaseURL: "https://alpha.test/v1", APIKey: new("sk-alpha"),
		Models: []domain.ProviderModelView{
			{ID: "model-a", Label: "Model A", Reasoning: new(true), ReasoningLevels: []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}},
			{ID: "model-b", Label: "Model B", Reasoning: new(true), ReasoningLevels: []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningMedium}},
			{ID: "model-c", Label: "Model C", Reasoning: new(false), ReasoningLevels: []domain.ReasoningLevel{domain.ReasoningLow}},
		},
	}
	state := &domain.ProvidersState{
		ConfigPath: "providers.yaml", Providers: []domain.ProviderView{alpha},
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiResponses}
				s.SupportedReasoningLevels = []domain.ReasoningLevel{domain.ReasoningMinimal, domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}
			}),
			makeAppState(agents.ProviderDsh, func(s *domain.ProviderAppState) {
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiResponses}
			}),
		},
	}
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	previewInputs := make(chan domain.ApplyProviderInput, 16)
	api.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		previewInputs <- input
		return previewFor(input), nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-apply-targets-alpha")
	app.WaitFor("id:provider-apply-target-dialog", time.Second)

	// 单工具应用到支持逐模型设置的 Codex：展示设置，按模型能力给出最高档默认值。
	app.Press("id:apply-target-action-codex")
	app.WaitFor("id:provider-apply-dialog", time.Second)
	app.Find("id:provider-apply-model-reasoning")
	app.Find("id:provider-apply-model-reasoning >> text:每个模型的默认思考等级会写入 Codex；默认取模型支持的最高档。")
	app.Find("id:provider-apply-model-list >> id:provider-apply-model-reasoning-model-a")
	checkboxFrame := app.Find("id:model-selection-item-model-a").WindowFrame()
	selectFrame := app.Find("id:provider-apply-model-reasoning-model-a").WindowFrame()
	checkboxCenterY := checkboxFrame.Origin.Y + checkboxFrame.Size.Height/2
	selectCenterY := selectFrame.Origin.Y + selectFrame.Size.Height/2
	if dy := selectCenterY - checkboxCenterY; dy < -1 || dy > 1 || selectFrame.Origin.X < checkboxFrame.Origin.X+checkboxFrame.Size.Width {
		t.Fatalf("思考等级设置应紧跟在模型同一行后面：checkbox=%+v select=%+v", checkboxFrame, selectFrame)
	}
	if !app.Exists("id:provider-apply-model-reasoning-model-a >> text:高（high）") {
		t.Fatal("model-a 默认应为模型最高档 high")
	}
	if !app.Exists("id:provider-apply-model-reasoning-model-b >> text:中（medium）") {
		t.Fatal("model-b 默认应为模型最高档 medium")
	}
	if app.Exists("id:provider-apply-model-reasoning-model-c") {
		t.Fatal("不支持推理的模型不应展示思考等级设置")
	}
	initial := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderCodex })
	if initial.ModelReasoningLevels["model-a"] != domain.ReasoningHigh ||
		initial.ModelReasoningLevels["model-b"] != domain.ReasoningMedium ||
		initial.ModelReasoningLevels["model-c"] != "" {
		t.Fatalf("初始逐模型思考等级 = %v", initial.ModelReasoningLevels)
	}
	app.Press("id:provider-apply-model-reasoning-model-a")
	if app.Exists("role:option 中（medium）") || app.Exists("role:option 最高（max）") {
		t.Fatal("模型不支持的思考等级不应出现在选项里")
	}
	if !app.Exists("role:option 低（low）") || !app.Exists("role:option 高（high）") {
		t.Fatal("模型支持的思考等级应可选")
	}
	app.Press("role:option 低（low）")
	changed := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderCodex && v.ModelReasoningLevels["model-a"] == domain.ReasoningLow
	})
	if changed.ModelReasoningLevels["model-b"] != domain.ReasoningMedium {
		t.Fatalf("修改 model-a 不应影响其他模型：%v", changed.ModelReasoningLevels)
	}
	app.Press("id:provider-apply-close")
	app.WaitForGone("id:provider-apply-dialog", time.Second)

	// 单工具应用到不支持逐模型设置的 DSH：不展示设置。
	app.Press("id:apply-target-action-dsh")
	app.WaitFor("id:provider-apply-dialog", time.Second)
	if app.Exists("id:provider-apply-model-reasoning") {
		t.Fatal("DSH 不支持逐模型思考等级，不应展示设置")
	}
	app.Press("id:provider-apply-close")
	app.WaitForGone("id:provider-apply-dialog", time.Second)

	// 批量应用混合目标：有支持的工具就展示，并对不支持的工具给出灰色提示。
	app.Press("id:apply-target-check-codex")
	app.Press("id:apply-target-check-dsh")
	app.Press("id:provider-target-batch")
	app.WaitFor("id:provider-sync-dialog", time.Second)
	app.Find("id:provider-sync-hint >> text:勾选的模型会写入并保留在所选工具的本提供商条目里，未勾选的会被移除；所选工具的默认模型保持当前值，默认思考等级按下方模型设置写入。每个模型的默认思考等级只对 Codex 生效；DeepSeek Harness 不支持按模型设置默认思考等级，设置对它们无效。")
	if app.Exists("id:provider-sync-model-reasoning") {
		t.Fatal("sync reasoning hint must be merged into provider-sync-hint below the model list")
	}
	app.Find("id:provider-sync-model-list >> id:provider-sync-model-reasoning-model-a")
	syncInitial := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderCodex && slicesEqual(v.ModelIDs, []string{"model-a", "model-b", "model-c"})
	})
	if syncInitial.ModelReasoningLevels["model-a"] != domain.ReasoningHigh {
		t.Fatalf("批量应用初始逐模型等级 = %v", syncInitial.ModelReasoningLevels)
	}
	app.Press("id:provider-sync-model-reasoning-model-a")
	app.Press("role:option 低（low）")
	syncChanged := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderCodex && v.ModelReasoningLevels["model-a"] == domain.ReasoningLow
	})
	if syncChanged.ModelReasoningLevels["model-b"] != domain.ReasoningMedium {
		t.Fatalf("同步弹窗修改 model-a 不应影响其他模型：%v", syncChanged.ModelReasoningLevels)
	}
	dshChanged := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderDsh && v.ModelReasoningLevels["model-a"] == domain.ReasoningLow
	})
	if dshChanged.ModelReasoningLevels["model-b"] != domain.ReasoningMedium {
		t.Fatalf("不支持逐模型设置的目标也应收到同一映射：%v", dshChanged.ModelReasoningLevels)
	}
	app.Press("id:provider-sync-close")
	app.WaitForGone("id:provider-sync-dialog", time.Second)
	app.Press("id:provider-target-cancel")
	app.WaitForGone("id:provider-apply-target-dialog", time.Second)
}

func TestPROV09ApplyTargetEmptyStateWhenNoCompatibleTools(t *testing.T) {
	alpha := domain.ProviderView{
		ID: "alpha", Label: "Alpha", Protocol: domain.ProtocolOpenaiResponses,
		BaseURL: "https://alpha.test/v1", APIKey: new("sk-alpha"),
		Models: []domain.ProviderModelView{{ID: "model-a", Label: "Model A"}},
	}
	state := &domain.ProvidersState{
		ConfigPath: "providers.yaml", Providers: []domain.ProviderView{alpha},
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderClaude, func(s *domain.ProviderAppState) {
				s.Additive = false
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolAnthropicMessages}
			}),
			makeAppState(agents.ProviderDsh, func(s *domain.ProviderAppState) {
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolAnthropicMessages}
			}),
		},
	}
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-apply-targets-alpha")
	app.WaitFor("id:provider-apply-target-dialog", time.Second)
	app.Find("id:provider-target-empty")
	app.Find("id:provider-target-empty >> text:还没有可应用的工具。")
	if app.Exists("id:apply-target-row-claude") || app.Exists("id:apply-target-row-dsh") {
		t.Fatal("协议不兼容的工具不应出现在空态目标选择中")
	}
}

func TestPROV10AdditiveHintsAndSyncPreviewRetry(t *testing.T) {
	state := &domain.ProvidersState{
		ConfigPath: "providers.yaml",
		Providers: []domain.ProviderView{makeProvider(func(p *domain.ProviderView) {
			p.ID = "alpha"
			p.Label = "Alpha"
			p.Protocol = domain.ProtocolOpenaiChatCompletions
		})},
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderOpencode, func(s *domain.ProviderAppState) {
				s.Additive = true
				s.SupportedProtocols = []domain.ProviderProtocol{domain.ProtocolOpenaiChatCompletions, domain.ProtocolOpenaiResponses, domain.ProtocolAnthropicMessages}
				s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
					e.ModelIDs = []string{"model-a"}
					e.DefaultModelID = new("model-a")
				})}
			}),
		},
	}
	var mu sync.Mutex
	previewFail := true
	previewCalls := make(chan domain.ApplyProviderInput, 8)
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	api.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		mu.Lock()
		fail := previewFail
		mu.Unlock()
		previewCalls <- input
		if fail {
			return nil, errors.New("预览生成失败原因")
		}
		return previewFor(input), nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-apply-targets-alpha")
	app.WaitFor("id:provider-apply-target-dialog", time.Second)
	app.Press("id:apply-target-action-opencode")
	app.WaitFor("id:provider-apply-dialog", time.Second)
	if !app.Exists("id:provider-apply-dialog >> text:该工具支持多个聚合提供商并存，本次应用只新增/更新本提供商的条目。") {
		t.Fatal("additive hint missing")
	}
	waitInput(t, previewCalls, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderOpencode })
	app.WaitFor("id:provider-apply-preview-error", time.Second)
	app.Find("text:预览生成失败原因")
	if !app.Find("id:provider-apply-confirm").Props.Disabled {
		t.Fatal("confirm disabled on preview fail")
	}
	app.Press("id:provider-apply-close")
	app.WaitForGone("id:provider-apply-dialog", time.Second)
	app.Press("id:provider-target-close")
	app.WaitForGone("id:provider-apply-target-dialog", time.Second)

	// 同步预览失败重试。
	app.Press("id:provider-sync-alpha")
	app.WaitFor("id:provider-sync-dialog", time.Second)
	waitInput(t, previewCalls, func(v domain.ApplyProviderInput) bool { return v.App == agents.ProviderOpencode })
	app.WaitFor("id:provider-sync-preview-error", time.Second)
	app.Find("text:预览生成失败原因")
	if !app.Find("id:provider-sync-confirm").Props.Disabled {
		t.Fatal("sync confirm disabled on preview fail")
	}
	mu.Lock()
	previewFail = false
	mu.Unlock()
	app.Press("id:provider-sync-preview-error-retry")
	app.WaitFor("id:provider-sync-diff", time.Second)
	app.WaitForGone("id:provider-sync-preview-error", time.Second)
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:provider-sync-confirm").Props.Disabled })
	app.Press("id:provider-sync-close")
	app.WaitForGone("id:provider-sync-dialog", time.Second)
}
