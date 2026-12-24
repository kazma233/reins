package providers

import (
	"math"
	"strings"
	"testing"
	"time"

	domain "reins/internal/providers"
)

func TestPROV05ModelDirectoryCollapsedSummaryTristateAndSave(t *testing.T) {
	provider := domain.ProviderView{
		ID: "alpha", Label: "Alpha", Protocol: domain.ProtocolOpenaiChatCompletions,
		BaseURL: "https://alpha.test/v1",
		Models: []domain.ProviderModelView{
			{ID: "model-a", Label: "Model A", ContextWindow: int64Pointer(128000), MaxOutputTokens: int64Pointer(1500), SupportsImages: boolPointer(true), Reasoning: boolPointer(true), ReasoningLevels: []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}},
			{ID: "model-b", Label: "Model B"},
		},
	}
	state := &domain.ProvidersState{ConfigPath: "providers.yaml", Providers: []domain.ProviderView{provider}, Apps: []domain.ProviderAppState{}}
	upserts := make(chan domain.ProviderUpsertInput, 2)
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	api.upsertFn = func(input domain.ProviderUpsertInput) (string, error) {
		upserts <- input
		return input.ProviderID, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	app.Press("id:provider-edit-alpha")
	app.WaitFor("id:provider-edit-dialog", time.Second)

	// 默认全部收起，折叠摘要按规则显示；null 不显示。
	app.Find("role:button model-a")
	app.Find("role:button model-b")
	if app.Exists("role:combobox 推理能力") {
		t.Fatal("model rows should start collapsed")
	}
	if !app.Exists("text:上下文 128K") || !app.Exists("text:输出 1.5K") || !app.Exists(`text:"图像"`) || !app.Exists(`text:"思考 低/高"`) {
		t.Fatal("model-a summary chips missing")
	}

	modelBToggle := app.Find("role:button model-b")
	modelBKey := strings.TrimPrefix(modelBToggle.Props.TestID, "provider-model-row-toggle-")
	app.Press("role:button model-b")
	reasoningSelectID := "provider-model-reasoning-" + modelBKey
	imagesSelectID := "provider-model-images-" + modelBKey
	levelsID := "provider-model-levels-" + modelBKey + "-popover"
	app.WaitFor("id:"+reasoningSelectID, time.Second)
	// 展开的编辑器从模型 ID 标题文字左缘开始，而不是贴齐行/箭头左缘。
	titleFrame := app.Find("id:provider-model-row-toggle-" + modelBKey + " >> text:model-b").WindowFrame()
	inputFrame := app.Find("id:provider-model-id-" + modelBKey).WindowFrame()
	if math.Abs(float64(inputFrame.Origin.X-titleFrame.Origin.X)) > 0.5 {
		t.Fatalf("expanded model editor x=%v does not align with title x=%v", inputFrame.Origin.X, titleFrame.Origin.X)
	}
	if !app.Find("id:" + levelsID).Props.Disabled {
		t.Fatal("reasoning levels should be disabled when reasoning is unset")
	}

	// 未设置 -> 支持：补默认等级 [low, medium, high]。
	app.Press("id:" + reasoningSelectID)
	app.Press("id:" + reasoningSelectID + "-1")
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:" + levelsID).Props.Disabled })
	if !app.Exists("id:" + levelsID + " >> text:低 / 中 / 高") {
		t.Fatal("default levels missing after reasoning=true")
	}

	// 支持 -> 未设置：保留已有等级，控件禁用。
	app.Press("id:" + reasoningSelectID)
	app.Press("id:" + reasoningSelectID + "-0")
	app.WaitUntil(time.Second, func() bool { return app.Find("id:" + levelsID).Props.Disabled })
	if !app.Exists("id:" + levelsID + " >> text:低 / 中 / 高") {
		t.Fatal("levels should be kept after supports -> unset")
	}

	// 未设置 -> 不支持：清空等级。
	app.Press("id:" + reasoningSelectID)
	app.Press("id:" + reasoningSelectID + "-2")
	app.WaitUntil(time.Second, func() bool {
		return app.Find("id:"+levelsID).Props.Disabled && app.Exists("id:"+levelsID+" >> text:未设置")
	})
	// 不支持 -> 支持：再次填默认等级。
	app.Press("id:" + reasoningSelectID)
	app.Press("id:" + reasoningSelectID + "-1")
	app.WaitUntil(time.Second, func() bool { return app.Exists("id:" + levelsID + " >> text:低 / 中 / 高") })

	// 图像三态：未设置 -> 不支持 -> 支持（折叠摘要同步出现）。
	modelBRow := "id:provider-model-row-" + modelBKey
	app.Press("id:" + imagesSelectID)
	app.Press("id:" + imagesSelectID + "-2")
	app.WaitFor(modelBRow+` >> text:"不支持图像"`, time.Second)
	app.Press("id:" + imagesSelectID)
	app.Press("id:" + imagesSelectID + "-1")
	app.WaitFor(modelBRow+` >> text:"图像"`, time.Second)
	if app.Exists(modelBRow + ` >> text:"不支持图像"`) {
		t.Fatal("不支持图像 should disappear")
	}

	// 数字输入：非法文本保留原文并就地报错，修正前不能保存。
	app.Type("id:provider-model-context-"+modelBKey, "abc")
	if got := app.Find("id:provider-model-context-" + modelBKey).Text; got != "abc" {
		t.Fatalf("invalid context input = %q, want abc", got)
	}
	app.WaitFor("id:provider-model-context-"+modelBKey+"-error", time.Second)
	app.Find("text:请输入有效的整数。")
	app.Press("id:provider-edit-confirm")
	app.Settle()
	if !app.Exists("id:provider-edit-dialog") {
		t.Fatal("invalid numeric input must keep edit dialog open")
	}
	app.Clear("id:provider-model-context-" + modelBKey)
	app.WaitForGone("id:provider-model-context-"+modelBKey+"-error", time.Second)
	// 数字输入：上下文 128000，最大输出留空收敛 null。
	app.Type("id:provider-model-context-"+modelBKey, "128000")
	if got := app.Find("id:provider-model-context-" + modelBKey).Text; got != "128000" {
		t.Fatalf("context input = %q", got)
	}

	// 改模型 ID：行 key 保持稳定（编辑器仍展开且同 rowKey）。
	app.Clear("id:provider-model-id-" + modelBKey)
	app.Type("id:provider-model-id-"+modelBKey, "model-renamed")
	app.WaitFor("role:button model-renamed", time.Second)
	app.Find("id:provider-model-editor-" + modelBKey)

	// 展开 model-a 再收起，不改变 model-b 展开态？这里直接保存。
	app.Press("id:provider-edit-confirm")
	input := <-upserts
	if input.ProviderID != "alpha" || input.Mode != domain.WriteModeUpdate {
		t.Fatalf("input = %+v", input)
	}
	if len(input.Models) != 2 {
		t.Fatalf("models count = %d: %+v", len(input.Models), input.Models)
	}
	var savedA, savedB *domain.ProviderModelInput
	for i := range input.Models {
		switch input.Models[i].ID {
		case "model-a":
			savedA = &input.Models[i]
		case "model-renamed":
			savedB = &input.Models[i]
		}
	}
	if savedA == nil || savedB == nil {
		t.Fatalf("saved models = %+v", input.Models)
	}
	if savedA.ContextWindow == nil || *savedA.ContextWindow != 128000 || savedA.MaxOutputTokens == nil || *savedA.MaxOutputTokens != 1500 ||
		savedA.SupportsImages == nil || !*savedA.SupportsImages || savedA.Reasoning == nil || !*savedA.Reasoning ||
		!slicesEqualLevels(savedA.ReasoningLevels, []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh}) {
		t.Fatalf("model-a saved = %+v", savedA)
	}
	if savedB.ContextWindow == nil || *savedB.ContextWindow != 128000 || savedB.MaxOutputTokens != nil ||
		savedB.SupportsImages == nil || !*savedB.SupportsImages || savedB.Reasoning == nil || !*savedB.Reasoning ||
		!slicesEqualLevels(savedB.ReasoningLevels, []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningMedium, domain.ReasoningHigh}) {
		t.Fatalf("model-b saved = %+v", savedB)
	}
	app.WaitForGone("id:provider-edit-dialog", time.Second)

	// 再次打开：移除行立即生效（无确认），空目录提示；模型错误随新增行清除。
	app.Press("id:provider-edit-alpha")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	aKey := strings.TrimPrefix(app.Find("role:button model-a").Props.TestID, "provider-model-row-toggle-")
	bKey := strings.TrimPrefix(app.Find("role:button model-b").Props.TestID, "provider-model-row-toggle-")
	app.Press("role:button model-a")
	app.WaitFor("id:provider-model-remove-"+aKey, time.Second)
	app.Press("id:provider-model-remove-" + aKey)
	app.WaitForGone("role:button model-a", time.Second)
	app.Press("role:button model-b")
	app.WaitFor("id:provider-model-remove-"+bKey, time.Second)
	app.Press("id:provider-model-remove-" + bKey)
	app.WaitForGone("role:button model-b", time.Second)
	app.WaitFor("id:provider-models-empty", time.Second)
	app.Find("text:还没有模型。可以从提供商拉取，或手工新增。")
	app.Press("id:provider-edit-confirm")
	app.WaitFor("id:provider-models-error", time.Second)
	app.Find("text:至少添加一个模型。")
	app.Press("id:provider-open-manual")
	app.WaitFor("id:provider-model-dialog", time.Second)
	app.Type("id:manual-model-id", "temp-model")
	app.Press("id:manual-model-confirm")
	app.WaitForGone("id:provider-model-dialog", time.Second)
	app.WaitForGone("id:provider-models-error", time.Second)
	app.Find("role:button temp-model")
}

func slicesEqualLevels(a, b []domain.ReasoningLevel) bool {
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
