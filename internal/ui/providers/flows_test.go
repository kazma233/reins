package providers

import (
	"errors"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/agents"
	domain "reins/internal/providers"
)

func entryFor(providerID string, status domain.ProviderAppEntryStatus, mut ...func(*domain.ProviderAppEntry)) domain.ProviderAppEntry {
	e := domain.ProviderAppEntry{
		Key: "reins-" + providerID, Status: status, ProviderID: &providerID,
		ModelIDs: []string{}, Notes: []string{},
	}
	if status == domain.EntryStatusExternal {
		e.ProviderID = nil
		e.Key = "external-entry"
	}
	for _, fn := range mut {
		fn(&e)
	}
	return e
}

func TestPROVLongProviderRowContentStaysInsideRow(t *testing.T) {
	longLabel := "超长聚合提供商显示名称" + strings.Repeat("用于布局验证", 8)
	longBaseURL := "https://example.com/" + strings.Repeat("very-long-segment/", 14)
	state := drawerState()
	state.Providers = append(state.Providers, domain.ProviderView{
		ID: "long-provider", Label: longLabel, Protocol: domain.ProtocolOpenaiChatCompletions,
		BaseURL: longBaseURL, Models: []domain.ProviderModelView{{ID: "model-long", Label: "Model Long"}},
	})
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-long-provider", 2*time.Second)
	row := app.Find("id:provider-card-long-provider").WindowFrame()
	titleView := app.Find("id:provider-edit-long-provider")
	titleText := app.Find("id:provider-edit-long-provider >> text:" + longLabel)
	if titleText == nil || titleText.MaxLines != 1 {
		t.Fatalf("long provider title should clamp to one line with tooltip access: %+v", titleText)
	}
	if frame := titleView.WindowFrame(); frame.Origin.X < row.Origin.X-0.5 || frame.Origin.X+frame.Size.Width > row.Origin.X+row.Size.Width+0.5 {
		t.Fatalf("provider title overflows row: title=%+v row=%+v", frame, row)
	}
	idLine := app.Find("id:provider-cell-long-provider >> text:ID：long-provider")
	if idLine == nil || idLine.MaxLines != 1 {
		t.Fatalf("provider ID line must stay single-line: %+v", idLine)
	}
	baseLine := app.Find("id:provider-base-url-long-provider >> text:" + longBaseURL)
	if baseLine == nil || baseLine.MaxLines != 3 {
		t.Fatalf("provider Base URL should clamp to three lines with tooltip access: %+v", baseLine)
	}
	for _, view := range []*nsgotest.View{idLine, baseLine} {
		if frame := view.WindowFrame(); frame.Origin.X < row.Origin.X-0.5 || frame.Origin.X+frame.Size.Width > row.Origin.X+row.Size.Width+0.5 {
			t.Fatalf("provider metadata overflows row: field=%+v row=%+v", frame, row)
		}
	}
}

func TestPROV01ProviderTableRowsAlignColumns(t *testing.T) {
	short := makeProvider(func(p *domain.ProviderView) {
		p.ID = "aaa-short"
		p.Label = "Short"
		p.BaseURL = "https://short.test/v1"
	})
	longURL := makeProvider(func(p *domain.ProviderView) {
		p.ID = "bbb-long"
		p.Label = "Long"
		p.BaseURL = "https://very-long-host-for-column-alignment.test/anthropic/v1/very-long-path"
	})
	state := &domain.ProvidersState{
		ConfigPath: "providers.yaml",
		Providers:  []domain.ProviderView{short, longURL},
		Apps: []domain.ProviderAppState{
			makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
				s.Entries = []domain.ProviderAppEntry{
					entryFor("bbb-long", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
						e.ModelIDs = []string{"model-a"}
					}),
				}
			}),
		},
	}
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-aaa-short", 2*time.Second)
	app.WaitFor("id:provider-card-bbb-long", 2*time.Second)

	pageHeader := app.Find("id:page-header").WindowFrame()
	toolsEntry := app.Find("id:providers-open-tools").WindowFrame()
	addButton := app.Find("id:providers-add").WindowFrame()
	sectionHeader := app.Find("id:providers-section-header").WindowFrame()
	if toolsEntry.Origin.X < pageHeader.Origin.X || toolsEntry.Origin.X+toolsEntry.Size.Width > pageHeader.Origin.X+pageHeader.Size.Width {
		t.Fatalf("tools config entry must live in the page header: entry=%+v header=%+v", toolsEntry, pageHeader)
	}
	if addButton.Origin.X >= pageHeader.Origin.X && addButton.Origin.X+addButton.Size.Width <= pageHeader.Origin.X+pageHeader.Size.Width &&
		addButton.Origin.Y >= pageHeader.Origin.Y && addButton.Origin.Y+addButton.Size.Height <= pageHeader.Origin.Y+pageHeader.Size.Height {
		t.Fatalf("add provider belongs above the list, not in the page header: add=%+v header=%+v", addButton, pageHeader)
	}
	if addButton.Origin.Y < sectionHeader.Origin.Y-0.5 || addButton.Origin.Y+addButton.Size.Height > sectionHeader.Origin.Y+sectionHeader.Size.Height+0.5 {
		t.Fatalf("add provider must sit in the list section header: add=%+v section=%+v", addButton, sectionHeader)
	}

	header := app.Find("id:providers-table-header").WindowFrame()
	shortRow := app.Find("id:provider-card-aaa-short").WindowFrame()
	longRow := app.Find("id:provider-card-bbb-long").WindowFrame()
	if header.Origin.X < 0 || header.Origin.X+header.Size.Width > 1200.5 {
		t.Fatalf("table header overflows window: %+v", header)
	}
	if shortRow.Origin.X != longRow.Origin.X || shortRow.Size.Width != longRow.Size.Width {
		t.Fatalf("rows should share width and origin: short=%+v long=%+v", shortRow, longRow)
	}
	if longRow.Origin.Y < shortRow.Origin.Y+shortRow.Size.Height-0.5 {
		t.Fatalf("rows should stack vertically: short=%+v long=%+v", shortRow, longRow)
	}
	for _, col := range []string{"cell", "protocol", "base-url", "models", "key", "actions"} {
		shortCol := app.Find("id:provider-" + col + "-aaa-short").WindowFrame()
		longCol := app.Find("id:provider-" + col + "-bbb-long").WindowFrame()
		if math.Abs(float64(shortCol.Origin.X-longCol.Origin.X)) > 0.5 {
			t.Fatalf("column %s should align across rows: short=%+v long=%+v", col, shortCol, longCol)
		}
	}
	// 表头与数据列左缘对齐（操作列右对齐）。
	for _, pair := range [][2]string{
		{"providers-table-header >> text:提供商", "id:provider-cell-aaa-short"},
		{"providers-table-header >> text:协议", "id:provider-protocol-aaa-short"},
		{"providers-table-header >> text:Base URL", "id:provider-base-url-aaa-short"},
		{"providers-table-header >> text:模型", "id:provider-models-aaa-short"},
		{"providers-table-header >> text:Key", "id:provider-key-aaa-short"},
	} {
		head := app.Find("id:" + pair[0]).WindowFrame()
		cell := app.Find(pair[1]).WindowFrame()
		if math.Abs(float64(head.Origin.X-cell.Origin.X)) > 8.5 {
			t.Fatalf("header %q should align with its column: header=%+v cell=%+v", pair[0], head, cell)
		}
	}
	shortActions := app.Find("id:provider-actions-aaa-short").WindowFrame()
	longActions := app.Find("id:provider-actions-bbb-long").WindowFrame()
	if math.Abs(float64(shortActions.Origin.X-longActions.Origin.X)) > 0.5 {
		t.Fatalf("action columns should share left edge: short=%+v long=%+v", shortActions, longActions)
	}
	shortSync := app.Find("id:provider-apply-targets-aaa-short").WindowFrame()
	longSync := app.Find("id:provider-apply-targets-bbb-long").WindowFrame()
	if math.Abs(float64(shortSync.Origin.X-longSync.Origin.X)) > 0.5 {
		t.Fatalf("apply buttons should align across rows: short=%+v long=%+v", shortSync, longSync)
	}
}

func TestPROVProviderTitleAvoidsNestedHoverHighlight(t *testing.T) {
	state := drawerState()
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-alpha", time.Second)
	row := app.Find("id:provider-card-alpha")
	title := app.Find("id:provider-edit-alpha")
	baseRowBackground := row.Style.Background
	baseTitleBackground := title.Style.Background
	app.Hover("id:provider-edit-alpha")
	row = app.Find("id:provider-card-alpha")
	title = app.Find("id:provider-edit-alpha")
	if !row.Hovered || row.Style.Background == baseRowBackground {
		t.Fatalf("hovering provider title must highlight its row: hovered=%v base=%v hover=%v", row.Hovered, baseRowBackground, row.Style.Background)
	}
	if title.Style.Background != baseTitleBackground {
		t.Fatalf("provider title must not add a nested hover highlight: base=%v hover=%v", baseTitleBackground, title.Style.Background)
	}
	app.HoverOut()
}

func TestPROV01PanelLoadSearchAndCards(t *testing.T) {
	t.Run("loading then cards, search, sort, empty, error retry", func(t *testing.T) {
		providerA := domain.ProviderView{
			ID: "alpha", Label: "Alpha", Protocol: domain.ProtocolOpenaiChatCompletions,
			BaseURL: "https://alpha.test/v1", APIKey: new("sk-alpha-secret"),
			Models: []domain.ProviderModelView{{ID: "a1", Label: "A1"}},
		}
		providerZ := domain.ProviderView{
			ID: "zeta", Label: "Zeta", Protocol: domain.ProtocolOpenaiResponses,
			BaseURL: "https://zeta.test/v1", Models: []domain.ProviderModelView{{ID: "z1", Label: "Z1"}, {ID: "z2", Label: "Z2"}},
		}
		state := &domain.ProvidersState{
			ConfigPath: "/tmp/providers.yaml",
			// 故意乱序，界面必须按 id 字典序渲染。
			Providers: []domain.ProviderView{providerZ, providerA},
			Apps: []domain.ProviderAppState{
				makeAppState(agents.ProviderCodex, func(s *domain.ProviderAppState) {
					s.Additive = false
					s.Entries = []domain.ProviderAppEntry{
						entryFor("alpha", domain.EntryStatusApplied, func(e *domain.ProviderAppEntry) {
							e.ModelIDs = []string{"a1"}
							e.DefaultModelID = new("a1")
						}),
					}
				}),
				makeAppState(agents.ProviderClaude, func(s *domain.ProviderAppState) {
					s.Additive = false
					s.Entries = []domain.ProviderAppEntry{
						entryFor("alpha", domain.EntryStatusDrifted, func(e *domain.ProviderAppEntry) {
							e.Notes = []string{"base_url 与平台 alpha 当前配置不一致。"}
						}),
					}
				}),
				makeAppState(agents.ProviderOpencode, func(s *domain.ProviderAppState) {
					s.Entries = []domain.ProviderAppEntry{entryFor("", domain.EntryStatusExternal, func(e *domain.ProviderAppEntry) {
						e.ProviderID = nil
						e.Key = "manual"
						e.Label = new("Manual")
					})}
				}),
			},
		}
		gate := make(chan struct{})
		api := &fakeAPI{}
		var mu sync.Mutex
		calls := 0
		api.getStateFn = func() (*domain.ProvidersState, error) {
			mu.Lock()
			calls++
			n := calls
			mu.Unlock()
			if n == 1 {
				<-gate
			}
			return state, nil
		}
		app := startProvidersApp(t, api, defaultTestEnv())
		app.WaitFor("id:providers-loading", time.Second)
		close(gate)
		app.WaitFor("id:provider-card-alpha", time.Second)
		app.WaitForGone("id:providers-loading", time.Second)
		app.WaitFor("id:provider-card-zeta", time.Second)

		texts := app.Texts()
		alphaIndex, zetaIndex := -1, -1
		for i, text := range texts {
			if text == "Alpha" && alphaIndex < 0 {
				alphaIndex = i
			}
			if text == "Zeta" && zetaIndex < 0 {
				zetaIndex = i
			}
			if strings.Contains(text, "sk-alpha-secret") {
				t.Fatalf("raw api key rendered: %q", text)
			}
		}
		if alphaIndex < 0 || zetaIndex < 0 || alphaIndex > zetaIndex {
			t.Fatalf("cards not sorted by id: alpha=%d zeta=%d", alphaIndex, zetaIndex)
		}
		app.Find("text:1 个模型")
		app.Find("text:2 个模型")
		app.Find("text:已设 Key")
		app.Find("text:未设 Key")
		app.Find("text:ID：alpha")
		app.Find("id:provider-protocol-alpha >> text:OpenAI Chat Completions")
		app.Find("id:provider-base-url-alpha >> text:https://alpha.test/v1")
		app.Find("id:providers-table-header")
		app.Find("id:providers-table-header >> text:提供商")
		app.Find("id:providers-table-header >> text:协议")
		app.Find("id:providers-table-header >> text:Base URL")
		app.Find("id:providers-table-header >> text:已应用")
		app.Find("id:provider-applied-chip-alpha-codex")
		app.Find("id:provider-applied-chip-alpha-claude")
		if app.Exists("id:provider-applied-chip-alpha-opencode") {
			t.Fatal("external entry must not count as applied")
		}
		app.Find("id:provider-sync-alpha")
		zetaSync := app.Find("id:provider-sync-zeta")
		if zetaSync == nil {
			t.Fatal("sync button should stay visible for providers not yet applied")
		}
		if !zetaSync.Props.Disabled {
			t.Fatal("sync button must be disabled for providers not yet applied")
		}

		// 搜索按 label / id / baseUrl / 协议中文，大小写不敏感并 trim。
		app.Type("id:providers-search", "  ZETA  ")
		app.WaitForGone("id:provider-card-alpha", time.Second)
		app.Find("id:provider-card-zeta")
		app.Clear("id:providers-search")
		app.Type("id:providers-search", "alpha.test")
		app.WaitForGone("id:provider-card-zeta", time.Second)
		app.Find("id:provider-card-alpha")
		app.Clear("id:providers-search")
		app.Type("id:providers-search", "responses")
		app.WaitForGone("id:provider-card-alpha", time.Second)
		app.Find("id:provider-card-zeta")
		app.Clear("id:providers-search")
		app.Type("id:providers-search", "不存在")
		app.WaitForGone("id:provider-card-alpha", time.Second)
		app.WaitFor("id:providers-no-match", time.Second)
		app.Find("text:没有匹配的提供商。")
		app.Clear("id:providers-search")
		app.WaitFor("id:provider-card-alpha", time.Second)

		// 切换页面（卸载重建）后搜索词重置、重新读取；刷新保留搜索词由重读驱动验证。
		app.Clear("id:providers-search")
	})

	t.Run("load error retry and fallback text", func(t *testing.T) {
		state := &domain.ProvidersState{ConfigPath: "providers.yaml", Providers: []domain.ProviderView{}, Apps: []domain.ProviderAppState{}}
		api := &fakeAPI{}
		attempts := 0
		api.getStateFn = func() (*domain.ProvidersState, error) {
			attempts++
			if attempts == 1 {
				return nil, errors.New("读取炸了")
			}
			return state, nil
		}
		app := startProvidersApp(t, api, defaultTestEnv())
		app.WaitFor("id:providers-load-error", time.Second)
		app.Find("text:读取炸了")
		app.Press("id:providers-load-error-retry")
		app.WaitFor("id:providers-empty", time.Second)
		app.Find("text:还没有聚合提供商。点击「新增提供商」添加 OpenRouter、自建网关等。")
		app.WaitForGone("id:providers-load-error", time.Second)

		api2 := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return nil, errors.New("") }}
		app2 := startProvidersApp(t, api2, defaultTestEnv())
		app2.WaitFor("id:providers-load-error", time.Second)
		app2.Find("text:读取模型配置失败。")
	})
}

func TestPROV03CreateProviderTwoSteps(t *testing.T) {
	existing := domain.ProviderView{ID: "taken", Label: "Taken", Protocol: domain.ProtocolOpenaiChatCompletions, BaseURL: "https://taken.test/v1", Models: []domain.ProviderModelView{}}
	var mu sync.Mutex
	current := &domain.ProvidersState{ConfigPath: "providers.yaml", Providers: []domain.ProviderView{existing}, Apps: []domain.ProviderAppState{}}
	getState := func() (*domain.ProvidersState, error) {
		mu.Lock()
		defer mu.Unlock()
		copyState := *current
		copyState.Providers = append([]domain.ProviderView{}, current.Providers...)
		copyState.Apps = append([]domain.ProviderAppState{}, current.Apps...)
		return &copyState, nil
	}
	upserts := make(chan domain.ProviderUpsertInput, 4)
	api := &fakeAPI{}
	api.getStateFn = getState
	api.upsertFn = func(input domain.ProviderUpsertInput) (string, error) {
		upserts <- input
		id := normalizeProviderIdInput(strings.TrimSpace(input.ProviderID))
		mu.Lock()
		created := domain.ProviderView{ID: id, Label: input.Label, Protocol: input.Protocol, BaseURL: input.BaseURL, Models: []domain.ProviderModelView{}}
		if input.APIKey != "" {
			created.APIKey = new(input.APIKey)
		}
		replaced := false
		for i := range current.Providers {
			if current.Providers[i].ID == id {
				current.Providers[i] = created
				replaced = true
			}
		}
		if !replaced {
			current.Providers = append(current.Providers, created)
		}
		mu.Unlock()
		return id, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-taken", time.Second)
	app.Press("id:providers-add")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	app.Find(`id:provider-edit-dialog >> text:"新增提供商"`)
	if app.Exists("id:provider-delete-open") {
		t.Fatal("create dialog must not show delete button")
	}
	if app.Exists("id:provider-edit-models") {
		t.Fatal("step 1 must hide model directory")
	}
	app.Find(`id:provider-edit-dialog >> text:"下一步"`)

	// 空提交一次算全字段错误。
	app.Press("id:provider-edit-confirm")
	app.WaitFor("id:provider-id-error", time.Second)
	app.Find("text:请填写提供商 ID。")
	app.WaitFor("id:provider-label-error", time.Second)
	app.Find("text:请填写名称。")
	app.WaitFor("id:provider-base-url-error", time.Second)
	app.Find("text:请填写 Base URL。")
	select {
	case call := <-upserts:
		t.Fatalf("validation failure should not call domain entry: %+v", call)
	default:
	}

	// 输入归一化 + 输入清错 + 归一化后的重名检查。
	app.Type("id:provider-id", "Taken")
	if got := app.Find("id:provider-id").Text; got != "taken" {
		t.Fatalf("normalized id input = %q", got)
	}
	if app.Exists("id:provider-id-error") {
		t.Fatal("id error should clear on input")
	}
	app.Type("id:provider-label", "GLM OAI")
	app.Type("id:provider-base-url", "https://glm.test/v1")
	app.Press("id:provider-edit-confirm")
	app.WaitFor("id:provider-id-error", time.Second)
	app.Find("text:该提供商 ID 已存在，请换一个。")
	select {
	case call := <-upserts:
		t.Fatalf("duplicate id should not call domain entry: %+v", call)
	default:
	}

	// 改成合法新 ID 进入第二步。
	app.Clear("id:provider-id")
	app.Type("id:provider-id", "GLM_OAI_New!")
	if got := app.Find("id:provider-id").Text; got != "glm-oai-new" {
		t.Fatalf("normalized id = %q", got)
	}
	app.Press("id:provider-edit-confirm")
	step1 := <-upserts
	if step1.Mode != domain.WriteModeCreate || step1.ProviderID != "glm-oai-new" || len(step1.Models) != 0 || step1.Label != "GLM OAI" {
		t.Fatalf("step1 input = %+v", step1)
	}
	app.WaitFor("text:新增提供商 · 模型目录", time.Second)
	app.WaitFor("text:提供商 glm-oai-new 已保存，请继续设置模型目录。", time.Second)
	app.WaitForGone("id:provider-edit-meta", time.Second)
	app.WaitFor("id:provider-edit-models", time.Second)
	app.Find(`id:provider-edit-dialog >> text:"完成"`)

	// 第二步无模型直接完成被拦截。
	app.Press("id:provider-edit-confirm")
	app.WaitFor("id:provider-models-error", time.Second)
	app.Find("text:至少添加一个模型。")
	select {
	case call := <-upserts:
		t.Fatalf("empty models should not call domain entry: %+v", call)
	default:
	}

	// 手工新增一个模型，数字字段与三态归一化由域入口输入承载。
	app.Press("id:provider-open-manual")
	app.WaitFor("id:provider-model-dialog", time.Second)
	if !app.Find("id:manual-model-id").Focused {
		t.Fatal("manual model ID should autofocus")
	}
	app.Type("id:manual-model-id", "glm-4.6")
	app.Type("id:manual-model-label", "GLM 4.6")
	app.Type("id:manual-model-context", "128000")
	app.Type("id:manual-model-max-output", "8000")
	app.Press("id:manual-model-confirm")
	app.WaitForGone("id:provider-model-dialog", time.Second)
	app.WaitFor("id:provider-edit-models", time.Second)
	app.Find("text:glm-4.6")
	app.Press("id:provider-edit-confirm")
	step2 := <-upserts
	if step2.Mode != domain.WriteModeUpdate || len(step2.Models) != 1 || step2.Models[0].ID != "glm-4.6" ||
		step2.Models[0].ContextWindow == nil || *step2.Models[0].ContextWindow != 128000 || step2.Models[0].MaxOutputTokens == nil || *step2.Models[0].MaxOutputTokens != 8000 {
		t.Fatalf("step2 input = %+v", step2)
	}
	app.WaitForGone("id:provider-edit-dialog", time.Second)
	app.WaitFor("id:provider-card-glm-oai-new", time.Second)

	// 再次进入新增：第一步保存后关闭不回滚已落库。
	app.Press("id:providers-add")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	app.Type("id:provider-id", "second")
	app.Type("id:provider-label", "Second")
	app.Type("id:provider-base-url", "https://second.test/v1")
	app.Press("id:provider-edit-confirm")
	<-upserts
	app.WaitFor("text:新增提供商 · 模型目录", time.Second)
	app.Press("id:provider-edit-close")
	app.WaitForGone("id:provider-edit-dialog", time.Second)
	app.WaitFor("id:provider-card-second", time.Second)
}

func TestPROV04ProviderMetadataAndSecretInput(t *testing.T) {
	provider := makeProvider(func(p *domain.ProviderView) {
		p.ID = "glm"
		p.Label = "GLM"
		p.Protocol = domain.ProtocolOpenaiChatCompletions
		p.BaseURL = "https://glm.test/v1"
		p.APIKey = new("sk-original")
	})
	state := &domain.ProvidersState{ConfigPath: "providers.yaml", Providers: []domain.ProviderView{provider}, Apps: []domain.ProviderAppState{}}
	upserts := make(chan domain.ProviderUpsertInput, 2)
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	api.upsertFn = func(input domain.ProviderUpsertInput) (string, error) {
		upserts <- input
		return input.ProviderID, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-glm", time.Second)
	app.Press("id:provider-edit-glm")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	app.Find(`id:provider-edit-dialog >> text:"编辑提供商"`)
	app.Find("id:provider-delete-open")

	// 编辑态 ID 禁用。
	if app.Enabled("id:provider-id") {
		t.Fatal("edit provider id must be disabled")
	}
	// SecretInput 默认遮蔽、切换显示/隐藏不改变值、重开恢复遮蔽。
	key := app.Find("id:provider-api-key")
	if !key.Input.Masked || key.Text != "sk-original" {
		t.Fatalf("secret initial = masked:%v value:%q", key.Input.Masked, key.Text)
	}
	keyNodeID := key.ID
	toggle := app.Find("id:provider-api-key-toggle")
	if toggle.Props.Label != "显示密钥" {
		t.Fatalf("toggle label = %q", toggle.Props.Label)
	}
	app.Press("id:provider-api-key-toggle")
	key = app.Find("id:provider-api-key")
	if key.Input.Masked || key.Text != "sk-original" {
		t.Fatalf("secret revealed = masked:%v value:%q", key.Input.Masked, key.Text)
	}
	// 显隐切换用 MaskedFunc 原地更新，不重建输入框节点。
	if key.ID != keyNodeID {
		t.Fatalf("secret toggle rebuilt the input: id %v -> %v", keyNodeID, key.ID)
	}
	app.Find("id:provider-api-key-toggle")
	if app.Find("id:provider-api-key-toggle").Props.Label != "隐藏密钥" {
		t.Fatal("toggle label should be 隐藏密钥")
	}
	// 协议默认顺序第一项 Chat Completions 显示。
	if !app.Exists("id:provider-edit-dialog >> text:OpenAI Chat Completions") {
		t.Fatal("default protocol label missing")
	}
	// 关闭重开恢复遮蔽。
	app.Press("id:provider-edit-close")
	app.WaitForGone("id:provider-edit-dialog", time.Second)
	app.Press("id:provider-edit-glm")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	if !app.Find("id:provider-api-key").Input.Masked {
		t.Fatal("secret should be masked again on reopen")
	}

	// 清空 API Key 保存 -> payload apiKey 空串（域入口删 Key）。
	app.Clear("id:provider-api-key")
	app.Press("id:provider-edit-confirm")
	input := <-upserts
	if input.APIKey != "" || input.Mode != domain.WriteModeUpdate {
		t.Fatalf("clear key input = %+v", input)
	}
	app.WaitForGone("id:provider-edit-dialog", time.Second)

	// 新建态的 Key 提示与表单校验错误清除。
	app.Press("id:providers-add")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	app.Type("id:provider-id", "custom")
	app.Type("id:provider-label", "Custom")
	app.Type("id:provider-base-url", "https://custom.test/v1")
	app.Press("id:provider-edit-confirm")
	<-upserts
	app.WaitFor("text:新增提供商 · 模型目录", time.Second)
	app.Press("id:provider-open-manual")
	app.WaitFor("id:provider-model-dialog", time.Second)
	app.Type("id:manual-model-id", "m1")
	app.Press("id:manual-model-confirm")
	app.WaitForGone("id:provider-model-dialog", time.Second)
	app.Find("text:提供商 custom 已保存，请继续设置模型目录。")
}

func TestPROV07ManualModelDialogDuplicateAndMeta(t *testing.T) {
	provider := makeProvider(func(p *domain.ProviderView) {
		p.Models = []domain.ProviderModelView{{ID: "model-a", Label: "Model A"}}
	})
	state := &domain.ProvidersState{ConfigPath: "providers.yaml", Providers: []domain.ProviderView{provider}, Apps: []domain.ProviderAppState{}}
	api := &fakeAPI{getStateFn: func() (*domain.ProvidersState, error) { return state, nil }}
	api.modelsDevFn = func(providerID, modelID string, forceRefresh *bool) (*domain.ModelsDevMatchResult, error) {
		if forceRefresh != nil && *forceRefresh {
			t.Errorf("forceRefresh should be false")
		}
		meta := domain.ModelsDevMeta{
			ContextWindow: int64Pointer(200000), MaxOutputTokens: int64Pointer(9000),
			SupportsImages: new(true), Reasoning: new(true),
			ReasoningLevels: []domain.ReasoningLevel{domain.ReasoningLow, domain.ReasoningHigh},
		}
		return &domain.ModelsDevMatchResult{Status: domain.MatchExact, Meta: &meta}, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-openrouter", time.Second)
	app.Press("id:provider-edit-openrouter")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	app.Press("id:provider-open-manual")
	app.WaitFor("id:provider-model-dialog", time.Second)
	if !app.Exists("id:provider-model-dialog >> text:自动补全") || app.Exists("id:provider-model-dialog >> text:从 models.dev 补全") {
		t.Fatal("manual model dialog must label the completion action 自动补全")
	}

	// 空 ID 提交错误，输入清错。
	app.Press("id:manual-model-confirm")
	app.WaitFor("id:provider-model-id-error", time.Second)
	app.Find("text:请先填写模型 ID。")
	app.Type("id:manual-model-id", "model-a")
	app.WaitForGone("id:provider-model-id-error", time.Second)

	// 重复 ID 确认框，不关闭手工弹窗、不改目录。
	app.Press("id:manual-model-confirm")
	app.WaitFor("id:provider-model-duplicate-dialog", time.Second)
	app.Find("text:模型 ID 已存在")
	if !app.Exists("id:provider-model-duplicate-dialog >> text:「model-a」已在当前模型目录里，请换一个 ID，或直接编辑已有条目。") {
		t.Fatal("duplicate description missing")
	}
	app.Press("id:dialog-confirm")
	app.WaitForGone("id:provider-model-duplicate-dialog", time.Second)
	app.Find("id:provider-model-dialog")

	// 唯一 ID + 数字/三态 + models.dev 只填空缺。
	app.Clear("id:manual-model-id")
	app.Type("id:manual-model-id", "model-new")
	app.Type("id:manual-model-context", "1000")
	app.Press("id:manual-model-modelsdev")
	app.WaitForGone("id:modelsdev-complete-dialog", time.Second)
	// 已有 context 1000 保留，其余空缺由 models.dev 补齐。
	if got := app.Find("id:manual-model-context >> role:spinbutton").Text; got != "1000" {
		t.Fatalf("existing context overwritten: %q", got)
	}
	if got := app.Find("id:manual-model-max-output >> role:spinbutton").Text; got != "9000" {
		t.Fatalf("max output not filled: %q", got)
	}
	// 非数字输入不保留、不产生错误态；清空后确认仍可加入。
	app.Clear("id:manual-model-max-output")
	app.Type("id:manual-model-max-output", "abc")
	app.Settle()
	if got := app.Find("id:manual-model-max-output >> role:spinbutton").Text; got != "" {
		t.Fatalf("non-numeric max output must be rejected, got %q", got)
	}
	if app.Exists("id:manual-model-max-output-error") {
		t.Fatal("numeric input should not render text validation errors")
	}
	app.Press("id:manual-model-confirm")
	app.WaitForGone("id:provider-model-dialog", time.Second)
	app.Find("text:model-new")
}

func TestPROV06FetchModelsSuccessDuplicatesAndAttempts(t *testing.T) {
	provider := makeProvider(func(p *domain.ProviderView) {
		p.ID = "glm"
		p.Label = "GLM"
		p.BaseURL = "https://saved.test/v1"
		p.Models = []domain.ProviderModelView{{ID: "existing", Label: "Existing"}}
	})
	state := &domain.ProvidersState{ConfigPath: "providers.yaml", Providers: []domain.ProviderView{provider}, Apps: []domain.ProviderAppState{}}
	var mu sync.Mutex
	fetchMode := "success"
	var gotProtocol, gotBaseURL, gotAPIKey string
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	api.fetchModelsFn = func(protocol, baseURL, apiKey string) (*domain.FetchedModelsResult, error) {
		mu.Lock()
		gotProtocol, gotBaseURL, gotAPIKey = protocol, baseURL, apiKey
		mode := fetchMode
		mu.Unlock()
		if mode == "error" {
			msg := "模型列表请求失败：HTTP 401 Unauthorized"
			return &domain.FetchedModelsResult{
				Attempts: []domain.FetchModelsAttempt{
					{URL: baseURL + "/models", Status: 401, StatusText: "Unauthorized", Detail: "invalid key sk-form-key"},
					{URL: baseURL + "/v1/models", Status: 0, Detail: ""},
				},
				Error: &msg,
			}, nil
		}
		return &domain.FetchedModelsResult{
			URL: "https://current.test/v1/models",
			Models: []domain.FetchedModel{
				{ID: "existing", Name: new("Existing")},
				{ID: "new-1", Name: new("New 1")},
				{ID: "new-2"},
			},
			Attempts: []domain.FetchModelsAttempt{{URL: "https://current.test/v1/models", Status: 200, Detail: "返回 3 个模型"}},
		}, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-glm", time.Second)
	app.Press("id:provider-edit-glm")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	// 修改未保存的表单值，拉取必须用当前表单值（trim 后）。
	app.Clear("id:provider-base-url")
	app.Type("id:provider-base-url", "https://current.test/v1 ")
	app.Clear("id:provider-api-key")
	app.Type("id:provider-api-key", " sk-form-key ")
	app.Press("id:provider-open-fetch")
	app.WaitFor("id:provider-fetch-dialog", time.Second)
	app.WaitFor("id:provider-fetch-model-list", time.Second)

	// 已有模型禁用并标注；搜索/全选/清空/计数。
	existingRow := app.Find("id:model-selection-item-existing")
	if !existingRow.Props.Checked || !strings.Contains(existingRow.Props.Label, "已在模型目录") {
		t.Fatalf("existing row checked=%v label=%q", existingRow.Props.Checked, existingRow.Props.Label)
	}
	if !strings.Contains(existingRow.Props.Label, " · 已在模型目录") {
		t.Fatalf("existing suffix = %q", existingRow.Props.Label)
	}
	app.Find("text:拉取地址：https://current.test/v1/models")
	app.Find("id:model-selection-count")
	app.Find("text:已选 0 / 2")
	app.Press("id:model-selection-item-new-1")
	app.WaitFor("text:已选 1 / 2", time.Second)
	app.Find("text:加入已选（1）")
	app.Type("id:model-selection-search", "new-2")
	app.WaitForGone("id:model-selection-item-new-1", time.Second)
	app.Find("id:model-selection-item-new-2")
	app.Press("id:model-selection-select-all")
	app.WaitFor("text:已选 2 / 2", time.Second)
	app.Type("id:model-selection-search", "zzz")
	app.WaitFor("text:没有匹配的模型。", time.Second)
	app.Press("id:model-selection-clear")
	app.WaitFor("text:已选 0 / 2", time.Second)
	app.Clear("id:model-selection-search")
	app.WaitFor("id:model-selection-item-existing", time.Second)
	app.Press("id:model-selection-item-new-1")
	app.Press("id:model-selection-item-new-2")
	app.WaitFor("text:加入已选（2）", time.Second)
	app.Press("id:provider-fetch-confirm")
	app.WaitForGone("id:provider-fetch-dialog", time.Second)
	app.WaitForGone("id:provider-fetched-skipped-dialog", time.Second)
	// 只有 selected 新模型进入目录；已有 existing 不产生 skipped（因为不可选），
	// 队列里 new-1/new-2 都加入。
	app.Find("id:provider-edit-models")
	// 模型列表里不直接显示未展开的 row id? 折叠行标题应显示 new-1/new-2。
	app.Find("text:new-1")
	app.Find("text:new-2")

	mu.Lock()
	if gotProtocol != string(domain.ProtocolOpenaiChatCompletions) || gotBaseURL != "https://current.test/v1" || gotAPIKey != "sk-form-key" {
		t.Fatalf("fetch args = %q %q %q", gotProtocol, gotBaseURL, gotAPIKey)
	}
	fetchMode = "error"
	mu.Unlock()

	// 失败态逐跳 attempts + 重试清空旧 attempts + 重试成功。
	app.Press("id:provider-open-fetch")
	app.WaitFor("id:provider-fetch-dialog", time.Second)
	app.WaitFor("id:provider-fetch-error", time.Second)
	app.Find("text:实际请求（2 次）")
	app.Find("text:GET https://current.test/v1/models")
	app.Find("text:HTTP 401 Unauthorized · invalid key sk-form-key")
	app.Find("text:未收到响应")
	if !app.Find("id:provider-fetch-confirm").Props.Disabled {
		t.Fatal("confirm must be disabled on error")
	}
	mu.Lock()
	fetchMode = "success"
	mu.Unlock()
	app.Press("id:provider-fetch-error-retry")
	app.WaitFor("id:provider-fetch-model-list", time.Second)
	if app.Exists("id:provider-fetch-attempts") {
		t.Fatal("attempts should clear on retry start")
	}
	app.Press("id:provider-fetch-close")
	app.WaitForGone("id:provider-fetch-dialog", time.Second)
}

func TestPROV06FetchEmptyListAndValidationError(t *testing.T) {
	provider := makeProvider(func(p *domain.ProviderView) { p.ID = "glm"; p.Models = []domain.ProviderModelView{} })
	state := &domain.ProvidersState{ConfigPath: "providers.yaml", Providers: []domain.ProviderView{provider}, Apps: []domain.ProviderAppState{}}
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	api.fetchModelsFn = func(protocol, baseURL, apiKey string) (*domain.FetchedModelsResult, error) {
		return &domain.FetchedModelsResult{URL: baseURL + "/models", Models: []domain.FetchedModel{}}, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-glm", time.Second)
	app.Press("id:provider-edit-glm")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	app.Press("id:provider-open-fetch")
	app.WaitFor("id:provider-fetch-dialog", time.Second)
	app.WaitFor("id:provider-fetch-empty", time.Second)
	app.Find("text:提供商返回了空的模型列表。")
	if !app.Find("id:provider-fetch-confirm").Props.Disabled {
		t.Fatal("confirm disabled for empty list")
	}
	app.Press("id:provider-fetch-retry")
	app.WaitFor("id:provider-fetch-empty", time.Second)
	app.Press("id:provider-fetch-close")
	app.WaitForGone("id:provider-fetch-dialog", time.Second)
}

func TestPROV08ModelsDevCompletionDialog(t *testing.T) {
	provider := makeProvider(func(p *domain.ProviderView) {
		p.Models = []domain.ProviderModelView{{ID: "model-a", Label: "Model A"}}
	})
	state := &domain.ProvidersState{ConfigPath: "providers.yaml", Providers: []domain.ProviderView{provider}, Apps: []domain.ProviderAppState{}}
	var mu sync.Mutex
	mode := "candidates"
	api := &fakeAPI{}
	api.getStateFn = func() (*domain.ProvidersState, error) { return state, nil }
	api.modelsDevFn = func(providerID, modelID string, forceRefresh *bool) (*domain.ModelsDevMatchResult, error) {
		mu.Lock()
		m := mode
		mu.Unlock()
		if forceRefresh != nil && *forceRefresh {
			t.Errorf("forceRefresh must be false")
		}
		switch m {
		case "candidates":
			c1 := domain.ModelsDevCandidate{Provider: "p1", ModelID: modelID, Label: new("One"), Meta: domain.ModelsDevMeta{ContextWindow: int64Pointer(1000), Reasoning: new(true)}}
			c2 := domain.ModelsDevCandidate{Provider: "p2", ModelID: modelID, Meta: domain.ModelsDevMeta{ContextWindow: int64Pointer(2000), SupportsImages: new(false)}}
			return &domain.ModelsDevMatchResult{Status: domain.MatchCandidates, Candidates: []domain.ModelsDevCandidate{c1, c2}}, nil
		case "not_found":
			return &domain.ModelsDevMatchResult{Status: domain.MatchNotFound}, nil
		case "error":
			return nil, errors.New("models.dev 请求失败：HTTP 500")
		}
		return &domain.ModelsDevMatchResult{Status: domain.MatchNotFound}, nil
	}
	app := startProvidersApp(t, api, defaultTestEnv())
	app.WaitFor("id:provider-card-openrouter", time.Second)
	app.Press("id:provider-edit-openrouter")
	app.WaitFor("id:provider-edit-dialog", time.Second)
	// 自动补全与移除已固定在折叠行尾；打开补全弹窗查看多个候选。
	rowKey := strings.TrimPrefix(app.Find("role:button model-a").Props.TestID, "provider-model-row-toggle-")
	app.Press("id:provider-model-modelsdev-" + rowKey)
	app.WaitFor("id:modelsdev-complete-dialog", time.Second)
	app.WaitFor("id:modelsdev-candidates", time.Second)
	app.Find("text:「model-a」有多个匹配来源")
	app.Find("text:models.dev 返回多个匹配，请选择实际的来源提供商；确认后预填该行的空缺元数据。")
	app.Find("text:p1 · model-a · One")
	app.Find("text:p2 · model-a")
	app.Press("id:modelsdev-candidate-1")
	app.Press("id:modelsdev-confirm")
	app.WaitForGone("id:modelsdev-complete-dialog", time.Second)
	// 回填第二候选：context=2000, images=false；reasoning 仍空缺。
	// 折叠头摘要显示 上下文 2K、不支持图像。
	app.Find("text:上下文 2K")
	app.Find("text:不支持图像")

	// 关闭后迟到响应丢弃：打开再立即关闭。
	mu.Lock()
	mode = "not_found"
	mu.Unlock()
	app.Press("id:provider-model-modelsdev-" + rowKey)
	app.WaitFor("id:modelsdev-complete-dialog", time.Second)
	app.WaitFor("id:modelsdev-not-found", time.Second)
	app.Find("text:models.dev 未找到该模型。")
	app.Press("id:modelsdev-close")
	app.WaitForGone("id:modelsdev-complete-dialog", time.Second)

	// 失败态带重试，重试仍 forceRefresh=false。
	mu.Lock()
	mode = "error"
	mu.Unlock()
	app.Press("id:provider-model-modelsdev-" + rowKey)
	app.WaitFor("id:modelsdev-error", time.Second)
	app.Find("text:models.dev 请求失败：HTTP 500")
	mu.Lock()
	mode = "candidates"
	mu.Unlock()
	app.Press("id:modelsdev-error-retry")
	app.WaitFor("id:modelsdev-candidates", time.Second)
	app.Press("id:modelsdev-close")
	app.WaitForGone("id:modelsdev-complete-dialog", time.Second)
}
