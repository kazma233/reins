package providers

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/agents"
	domain "reins/internal/providers"
)

func dshProfileFlowState() *domain.ProvidersState {
	alpha := domain.ProviderView{
		ID: "alpha", Label: "Alpha", Protocol: domain.ProtocolOpenaiResponses,
		BaseURL: "https://alpha.test/v1", APIKey: new("sk-alpha"),
		Models: []domain.ProviderModelView{
			{ID: "model-a", Label: "Model A"},
			{ID: "model-b", Label: "Model B"},
		},
	}
	stateFor := func(profile string, defaultModel string, external bool) domain.ProviderAppState {
		return makeAppState(agents.ProviderDsh, func(s *domain.ProviderAppState) {
			s.Profile = profile
			s.Additive = true
			s.PerModelReasoning = false
			s.ConfigPaths = []string{
				"~/.dsh/profiles/" + profile + "/cordis.patch.yml",
				"~/.dsh/.credentials.yaml",
			}
			s.SupportedProtocols = []domain.ProviderProtocol{
				domain.ProtocolOpenaiResponses, domain.ProtocolOpenaiChatCompletions, domain.ProtocolAnthropicMessages,
			}
			s.SupportedReasoningLevels = []domain.ReasoningLevel{
				domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh,
			}
			s.Entries = []domain.ProviderAppEntry{entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
				e.ModelIDs = []string{"model-a", "model-b"}
				e.DefaultModelID = new(defaultModel)
				e.BaseURL = new("https://alpha.test/v1")
				e.Protocol = protocolPointer(domain.ProtocolOpenaiResponses)
			})}
			if external {
				s.Entries = append(s.Entries, entryFor("", domain.EntryStatusExternal, func(e *domain.ProviderAppEntry) {
					e.Key = "other-gw"
					e.ProviderID = nil
					e.Label = new("Other")
					e.BaseURL = new("https://other.test/v1")
					e.Protocol = protocolPointer(domain.ProtocolAnthropicMessages)
					e.ModelIDs = []string{"other-model"}
				}))
			}
		})
	}
	return &domain.ProvidersState{
		ConfigPath: "providers.yaml", Providers: []domain.ProviderView{alpha},
		Apps: []domain.ProviderAppState{
			stateFor("desktop", "model-a", false),
			stateFor("web", "model-b", true),
		},
	}
}

func copyProfileFlowState(state *domain.ProvidersState) *domain.ProvidersState {
	cp := *state
	cp.Providers = append([]domain.ProviderView{}, state.Providers...)
	cp.Apps = make([]domain.ProviderAppState, len(state.Apps))
	for i := range state.Apps {
		cp.Apps[i] = state.Apps[i]
		cp.Apps[i].Entries = make([]domain.ProviderAppEntry, len(state.Apps[i].Entries))
		copy(cp.Apps[i].Entries, state.Apps[i].Entries)
	}
	return &cp
}

func hasIconDescendant(view *nsgotest.View) bool {
	if view == nil {
		return false
	}
	for _, child := range view.Children {
		if child.Kind == nsgotest.KindCanvas || hasIconDescendant(child) {
			return true
		}
	}
	return false
}

func waitProfileCall[T any](t *testing.T, ch <-chan T, match func(T) bool) T {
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
			t.Fatalf("timed out waiting for call; zero %+v", zero)
			return zero
		}
	}
}

func TestPROV22DshProfileTargetsApplySyncAndDrawer(t *testing.T) {
	state := dshProfileFlowState()
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return copyProfileFlowState(state), nil }
	previewInputs := make(chan domain.ApplyProviderInput, 32)
	api.previewFn = func(input domain.ApplyProviderInput) (*domain.ProviderApplyPreview, error) {
		previewInputs <- input
		return previewFor(input), nil
	}
	applyInputs := make(chan domain.ApplyProviderInput, 16)
	api.applyFn = func(input domain.ApplyProviderInput) (domain.ProviderMutationResult, error) {
		applyInputs <- input
		return domain.ProviderMutationResult{Action: "apply", Profile: input.Profile, Detail: "已写入"}, nil
	}
	appStateCalls := make(chan [2]string, 16)
	api.getAppStateFn = func(app, profile string) (*domain.ProviderAppState, error) {
		appStateCalls <- [2]string{app, profile}
		for i := range state.Apps {
			if string(state.Apps[i].App) == app && state.Apps[i].Profile == profile {
				cp := state.Apps[i]
				cp.Entries = append([]domain.ProviderAppEntry{}, state.Apps[i].Entries...)
				return &cp, nil
			}
		}
		return nil, nil
	}
	removeCalls := make(chan [3]string, 4)
	api.removeProviderFn = func(providerID, app, profile string) (domain.ProviderMutationResult, error) {
		removeCalls <- [3]string{providerID, app, profile}
		return domain.ProviderMutationResult{Action: "remove", Profile: profile, Detail: "已移除"}, nil
	}
	externalCalls := make(chan [3]string, 4)
	api.removeExternalFn = func(app, profile, entryKey string) (domain.ProviderMutationResult, error) {
		externalCalls <- [3]string{app, profile, entryKey}
		return domain.ProviderMutationResult{Action: "remove_external", Profile: profile, Detail: "已删除"}, nil
	}

	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)

	// provider 行已应用 chip 按 profile 拆开，只显示 profile 文本、不带图标。
	if !app.Exists("id:provider-applied-chip-alpha-dsh-desktop") || !app.Exists("id:provider-applied-chip-alpha-dsh-web") {
		t.Fatal("dsh profile applied chips missing")
	}
	if !app.Exists("id:provider-applied-chip-alpha-dsh-web >> text:DeepSeek Harness · web") ||
		!app.Exists("id:provider-applied-chip-alpha-dsh-desktop >> text:DeepSeek Harness · desktop") {
		t.Fatal("applied chip labels must include profile")
	}
	for _, selector := range []string{
		"id:provider-applied-chip-alpha-dsh-web", "id:provider-applied-chip-alpha-dsh-desktop",
	} {
		if hasIconDescendant(app.Find(selector)) {
			t.Fatalf("%s must not render the whale logo", selector)
		}
	}

	// 应用目标：两个 profile 各一行，带仅含 profile 名的 tag；每个工具名前有 agent icon；选中/批量按目标独立。
	app.Press("id:provider-apply-targets-alpha")
	app.WaitFor("id:provider-apply-target-dialog", time.Second)
	app.Find("id:apply-target-row-dsh-desktop")
	app.Find("id:apply-target-row-dsh-web")
	app.Find("id:apply-target-check-dsh-desktop")
	app.Find("id:apply-target-check-dsh-web")
	if !app.Exists("id:apply-target-profile-tag-dsh-desktop >> text:desktop") ||
		!app.Exists("id:apply-target-profile-tag-dsh-web >> text:web") {
		t.Fatal("dsh target profile tags missing")
	}
	if !hasIconDescendant(app.Find("id:apply-target-check-dsh-web")) ||
		!hasIconDescendant(app.Find("id:apply-target-agent-icon-dsh-desktop")) {
		t.Fatal("apply target rows must show agent icons before tool names")
	}
	if !app.Exists("id:apply-target-check-dsh-web >> text:DeepSeek Harness") {
		t.Fatal("apply target checkboxes must keep tool names")
	}
	// 非 DSH 目标无 profile tag；DSH tag 只保留 profile 文本，不带图标。
	if app.Exists("id:apply-target-profile-tag-codex") {
		t.Fatal("non-dsh target must not render a profile tag")
	}
	if hasIconDescendant(app.Find("id:apply-target-profile-tag-dsh-web")) {
		t.Fatal("dsh profile tag must not render an icon")
	}
	app.Press("id:apply-target-check-dsh-web")
	app.Find("text:批量应用所选（1）")
	app.Press("id:apply-target-action-dsh-web")
	app.WaitFor("id:provider-apply-dialog", time.Second)
	app.Find("id:provider-apply-dialog >> text:应用 Alpha 到 DeepSeek Harness · web")
	app.Find("id:apply-dialog-profile-tag-dsh-web")
	preview := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderDsh && v.Profile == "web"
	})
	if preview.DefaultModelID != "model-b" {
		t.Fatalf("web apply preview default = %q", preview.DefaultModelID)
	}
	app.WaitFor("id:diff-preview-app-dsh-web", time.Second)
	app.Find("id:diff-profile-tag-dsh-web")
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:provider-apply-confirm").Props.Disabled })
	app.Press("id:provider-apply-confirm")
	applied := waitInput(t, applyInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderDsh && v.Profile == "web"
	})
	if applied.DefaultModelID != "model-b" || !applied.PreserveDefaultModel {
		t.Fatalf("web apply input = %+v", applied)
	}
	if call := waitProfileCall(t, appStateCalls, func(v [2]string) bool { return v[0] == "dsh" && v[1] == "web" }); call != ([2]string{"dsh", "web"}) {
		t.Fatalf("refresh call = %v", call)
	}
	app.WaitForGone("id:provider-apply-dialog", time.Second)
	app.Find("id:provider-apply-target-dialog")

	// 批量应用：两个 profile 同时勾选后进入 apply 模式，预览按目标分别带 profile。
	app.Press("id:apply-target-check-dsh-desktop")
	app.Find("text:批量应用所选（2）")
	app.Press("id:provider-target-batch")
	app.WaitFor("id:provider-sync-dialog", time.Second)
	batchDesktop := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderDsh && v.Profile == "desktop" && v.PreserveDefaultModel
	})
	batchWeb := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderDsh && v.Profile == "web" && v.PreserveDefaultModel
	})
	if batchDesktop.DefaultModelID != "model-a" || batchWeb.DefaultModelID != "model-b" {
		t.Fatalf("batch preview defaults desktop=%q web=%q", batchDesktop.DefaultModelID, batchWeb.DefaultModelID)
	}
	app.Press("id:provider-sync-close")
	app.WaitForGone("id:provider-sync-dialog", time.Second)
	app.Find("id:provider-apply-target-dialog")
	app.Press("id:provider-target-cancel")
	app.WaitForGone("id:provider-apply-target-dialog", time.Second)

	// 工具抽屉：DSH 按 profile 拆分卡片，卡片头/条目/默认设置 TestID 均按目标 key。
	app.Press("id:provider-applied-chip-alpha-dsh-web")
	app.WaitFor("id:provider-tools-drawer", time.Second)
	app.WaitFor("id:tool-card-dsh-web", time.Second)
	app.Find("id:tool-card-dsh-desktop")
	if !app.Exists("id:tool-profile-tag-dsh-web >> text:web") || !app.Exists("id:tool-profile-tag-dsh-desktop >> text:desktop") {
		t.Fatal("tool card profile tags missing")
	}
	for _, key := range []string{"dsh-web", "dsh-desktop"} {
		if !app.Exists("id:tool-card-"+key+" >> id:tool-agent-icon-"+key) || !hasIconDescendant(app.Find("id:tool-agent-icon-"+key)) {
			t.Fatalf("tool card %s missing agent icon before tool name", key)
		}
	}
	if hasIconDescendant(app.Find("id:tool-profile-tag-dsh-web")) {
		t.Fatal("tool card dsh profile tag must not render an icon")
	}
	app.Find("id:tool-entry-dsh-web-reins-alpha")
	app.Find("id:tool-entry-dsh-desktop-reins-alpha")
	app.Find("id:tool-entry-dsh-web-other-gw")
	app.Find("id:tool-default-model-dsh-web")
	app.Find("id:tool-default-model-dsh-desktop")
	if !app.Exists("id:tool-default-model-dsh-web >> text:Alpha · Model B") {
		t.Fatal("web default model should show profile-local default")
	}

	// 搜索匹配 profile 字段本身：query=web 只留 web 卡片（即使 configPaths 不含 web 也能命中）。
	stateSearch := dshProfileFlowState()
	for i := range stateSearch.Apps {
		stateSearch.Apps[i].ConfigPaths = []string{"~/.dsh/profiles/x/cordis.patch.yml"}
	}
	searchAPI := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return stateSearch, nil }}
	searchApp := startProvidersApp(t, searchAPI, defaultTestEnv())
	searchApp.WaitFor("id:provider-card-alpha", time.Second)
	searchApp.Press("id:providers-open-tools")
	searchApp.WaitFor("id:provider-tools-drawer", time.Second)
	searchApp.Type("id:tools-search", "desktop")
	searchApp.WaitForGone("id:tool-card-dsh-web", time.Second)
	searchApp.Find("id:tool-card-dsh-desktop")
	searchApp.Clear("id:tools-search")
	searchApp.WaitFor("id:tool-card-dsh-web", time.Second)
	searchApp.Type("id:tools-search", "web")
	searchApp.WaitForGone("id:tool-card-dsh-desktop", time.Second)
	searchApp.Find("id:tool-card-dsh-web")

	// 搜索匹配 profile：query=web 只留 web 卡片。
	app.Type("id:tools-search", "web")
	app.WaitForGone("id:tool-card-dsh-desktop", time.Second)
	app.Find("id:tool-card-dsh-web")
	app.Clear("id:tools-search")
	app.WaitFor("id:tool-card-dsh-desktop", time.Second)

	// 工具默认模型保存携带 profile。
	app.Press("id:tool-default-model-dsh-web")
	app.Press("role:option Alpha · Model A")
	defaultInput := waitInput(t, applyInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderDsh && v.Profile == "web" && v.PreserveDefaultModel == false
	})
	if defaultInput.DefaultModelID != "model-a" {
		t.Fatalf("web default model input = %+v", defaultInput)
	}
	waitProfileCall(t, appStateCalls, func(v [2]string) bool { return v[0] == "dsh" && v[1] == "web" })

	// 重新应用：内嵌应用弹窗保留目标 profile；关闭回抽屉。
	app.Press("id:tool-reapply-dsh-web-reins-alpha")
	app.WaitFor("id:provider-apply-dialog", time.Second)
	app.Find("id:provider-apply-dialog >> text:应用 Alpha 到 DeepSeek Harness · web")
	waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderDsh && v.Profile == "web"
	})
	app.Press("id:provider-apply-close")
	app.WaitForGone("id:provider-apply-dialog", time.Second)
	app.Find("id:provider-tools-drawer")
	app.Press("id:tools-close")
	app.WaitForGone("id:provider-tools-drawer", time.Second)

	// 同步：两个 profile 都为独立目标，提示/预览/确认输入都带 profile。
	app.Press("id:provider-sync-alpha")
	app.WaitFor("id:provider-sync-dialog", time.Second)
	app.Find("id:provider-sync-hint >> text:勾选的模型会写入并保留在各工具的本提供商条目里，未勾选的会被移除；各工具的默认模型与思考等级保持当前值。")
	for _, key := range []string{"dsh-desktop", "dsh-web"} {
		if !app.Exists("id:provider-sync-target-"+key) || !hasIconDescendant(app.Find("id:provider-sync-target-agent-icon-"+key)) {
			t.Fatalf("sync target %s chip missing agent icon", key)
		}
	}
	if !app.Exists("id:provider-sync-target-dsh-web >> text:DeepSeek Harness · web") {
		t.Fatal("sync target chip must show profile label")
	}
	syncPreviewDesktop := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderDsh && v.Profile == "desktop" && v.PreserveDefaultModel
	})
	syncPreviewWeb := waitInput(t, previewInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderDsh && v.Profile == "web" && v.PreserveDefaultModel
	})
	if syncPreviewDesktop.DefaultModelID != "model-a" || syncPreviewWeb.DefaultModelID != "model-b" {
		t.Fatalf("sync preview defaults desktop=%q web=%q", syncPreviewDesktop.DefaultModelID, syncPreviewWeb.DefaultModelID)
	}
	app.WaitFor("id:provider-sync-diff", time.Second)
	app.Find("id:diff-preview-app-dsh-desktop")
	app.Find("id:diff-preview-app-dsh-web")
	app.Find("id:diff-profile-tag-dsh-web")
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:provider-sync-confirm").Props.Disabled })
	app.Press("id:provider-sync-confirm")
	syncedDesktop := waitInput(t, applyInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderDsh && v.Profile == "desktop" && v.DefaultModelID == "model-a"
	})
	syncedWeb := waitInput(t, applyInputs, func(v domain.ApplyProviderInput) bool {
		return v.App == agents.ProviderDsh && v.Profile == "web" && v.DefaultModelID == "model-b"
	})
	if !syncedDesktop.PreserveDefaultModel || !syncedWeb.PreserveDefaultModel {
		t.Fatalf("sync apply inputs should preserve defaults: %+v / %+v", syncedDesktop, syncedWeb)
	}
	app.WaitForGone("id:provider-sync-dialog", time.Second)

	// 工具抽屉操作：删除 external 与移除 managed 都携带目标 profile，刷新也按目标。
	app.Press("id:provider-applied-chip-alpha-dsh-web")
	app.WaitFor("id:provider-tools-drawer", time.Second)
	app.WaitFor("id:tool-card-dsh-web", time.Second)
	app.Press("id:tool-delete-dsh-web-other-gw")
	app.WaitFor("id:provider-remove-dialog", time.Second)
	app.Find(`id:provider-remove-dialog >> text:将从 DeepSeek Harness · web 的配置文件中直接删除外部条目「other-gw」。这是工具配置中手工添加的内容，删除后无法从 Reins 恢复。`)
	app.Press("id:dialog-confirm")
	if got := waitProfileCall(t, externalCalls, func(v [3]string) bool { return v[0] == "dsh" && v[1] == "web" }); got != ([3]string{"dsh", "web", "other-gw"}) {
		t.Fatalf("remove external args = %v", got)
	}
	waitProfileCall(t, appStateCalls, func(v [2]string) bool { return v[0] == "dsh" && v[1] == "web" })
	app.WaitForGone("id:provider-remove-dialog", time.Second)

	app.Press("id:tool-remove-dsh-web-reins-alpha")
	app.WaitFor("id:provider-remove-dialog", time.Second)
	app.Find(`id:provider-remove-dialog >> text:将从 DeepSeek Harness · web 的配置文件中移除 reins-alpha 相关条目（默认模型仍引用时随移除清空）。`)
	app.Press("id:dialog-confirm")
	if got := waitProfileCall(t, removeCalls, func(v [3]string) bool { return v[0] == "alpha" && v[1] == "dsh" }); got != ([3]string{"alpha", "dsh", "web"}) {
		t.Fatalf("remove provider args = %v", got)
	}
	waitProfileCall(t, appStateCalls, func(v [2]string) bool { return v[0] == "dsh" && v[1] == "web" })
	app.WaitForGone("id:provider-remove-dialog", time.Second)
	app.Find("id:provider-tools-drawer")
	app.Press("id:tools-close")
	app.WaitForGone("id:provider-tools-drawer", time.Second)
}
