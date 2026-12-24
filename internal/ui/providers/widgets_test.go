package providers

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	domain "reins/internal/providers"
)

func TestPROV17DiffPreviewPairingScrollAndSecrets(t *testing.T) {
	previews := []domain.ProviderApplyPreview{
		{
			App: "codex",
			Files: []domain.ProviderFilePreview{
				{Path: "settings.json", Exists: true, Diff: []domain.DiffLine{
					{Kind: domain.DiffContext, Text: "ctx"},
					{Kind: domain.DiffAdd, Text: "new-a"},
					{Kind: domain.DiffRemove, Text: "old-a"},
					{Kind: domain.DiffAdd, Text: "new-b"},
					{Kind: domain.DiffRemove, Text: "old-b"},
					{Kind: domain.DiffRemove, Text: "old-c"},
					{Kind: domain.DiffContext, Text: "end"},
				}},
				{Path: "models.json", Exists: false, Diff: []domain.DiffLine{{Kind: domain.DiffAdd, Text: "line"}}},
			},
			Warnings: []string{"模型 m 未填写上下文窗口。", "模型 m 未填写最大输出。"},
		},
		{
			App: "claude",
			Files: []domain.ProviderFilePreview{
				{Path: "settings.json", Exists: true, Diff: []domain.DiffLine{
					{Kind: domain.DiffRemove, Text: `"debug": true`},
					{Kind: domain.DiffAdd, Text: `"token": "******"`},
				}},
			},
			Warnings: []string{},
		},
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{FlexGrow: 1, Padding: core.All(16)}, Children: []core.Node{
			diffPreview{Previews: previews},
		}}
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop), nsgotest.Environment(defaultTestEnv()))

	app.Find("id:diff-preview-app-codex")
	app.Find("id:diff-preview-app-claude")
	if !app.Exists("text:Codex") || !app.Exists("text:Claude Code") {
		t.Fatal("app group labels missing")
	}
	if !app.Exists("id:diff-file-0-0 >> text:settings.json") || !app.Exists("id:diff-file-0-1 >> text:models.json") {
		t.Fatal("file path headers missing")
	}
	if !app.Exists("id:diff-file-0-0 >> text:当前") || !app.Exists("id:diff-file-0-0 >> text:应用后") {
		t.Fatal("side headers missing")
	}
	if app.Exists("text:当前文件读取失败") {
		t.Fatal("non-existent target file must not be shown as current-file read failure")
	}
	if app.Find("id:diff-file-toggle-0-0") == nil {
		t.Fatal("file toggle missing")
	}
	if !app.Exists(`id:diff-cell-right-0-1-0 >> text:"+ line"`) {
		t.Fatal("new file preview must render added content in right column")
	}
	// 展开的 diff 表格从文件名标题文字左缘开始。
	fileTitleFrame := app.Find("id:diff-file-0-0 >> text:settings.json").WindowFrame()
	cellFrame := app.Find("id:diff-cell-left-0-0-0").WindowFrame()
	if math.Abs(float64(cellFrame.Origin.X-fileTitleFrame.Origin.X)) > 0.5 {
		t.Fatalf("diff table x=%v does not align with file title x=%v", cellFrame.Origin.X, fileTitleFrame.Origin.X)
	}
	// context 左右同文本；add/remove 配对到同偏移，多出 remove 只留左栏。
	if got := len(app.Query(`text:"ctx"`)); got != 2 {
		t.Fatalf("ctx occurrences = %d", got)
	}
	if got := len(app.Query(`text:"end"`)); got != 2 {
		t.Fatalf("end occurrences = %d", got)
	}
	app.Find(`id:diff-cell-left-0-0-1 >> text:"- old-a"`)
	app.Find(`id:diff-cell-right-0-0-1 >> text:"+ new-a"`)
	app.Find(`id:diff-cell-left-0-0-2 >> text:"- old-b"`)
	app.Find(`id:diff-cell-right-0-0-2 >> text:"+ new-b"`)
	app.Find(`id:diff-cell-left-0-0-3 >> text:"- old-c"`)
	if app.Exists(`id:diff-cell-right-0-0-3 >> text:"- old-c"`) {
		t.Fatal("extra remove must not show on right")
	}
	if !app.Exists(`text:"+ new-a"`) || !app.Exists(`text:"- old-a"`) {
		t.Fatal("add/remove markers missing")
	}
	// warnings 在 preview 下方列出。
	app.Find("id:models-providers-warnings")
	app.Find("text:模型 m 未填写上下文窗口。")
	app.Find("text:模型 m 未填写最大输出。")
	// 文件折叠默认展开，点击 header 折叠后再展开。
	app.Press("id:diff-file-toggle-0-0")
	app.WaitForGone(`text:"ctx"`, time.Second)
	app.WaitForGone("id:diff-cell-left-0-0-1", time.Second)
	app.Press("id:diff-file-toggle-0-0")
	app.WaitUntil(time.Second, func() bool { return len(app.Query(`text:"ctx"`)) == 2 })
	// 当前/应用后 cell 带完整文本 tooltip：hover 或无障碍描述；这里断言 cell 内文本存在即可。
	// 脱敏占位由后端预览提供，前端原样展示且不渲染其他明文 Key。
	app.Find("id:diff-cell-right-1-0-0")
	if !strings.Contains(strings.Join(app.Texts(), "\n"), `+ "token": "******"`) {
		t.Fatalf("masked token text missing: %v", app.Texts())
	}
	if strings.Contains(strings.Join(app.Texts(), "\n"), "raw-secret") {
		t.Fatal("secret should never appear")
	}
}

func TestPROV18ModelSelectionListSearchSelectClearDisabledAndLoading(t *testing.T) {
	var selected *core.Signal[[]string]
	var loading *core.Signal[bool]
	items := []selectionItem{
		{ID: "m1", Name: "Model One"},
		{ID: "m2"},
		{ID: "m3", Name: "m3"},
		{ID: "m4", Disabled: true, DisabledText: "已在模型目录"},
		{ID: "m5", Disabled: true},
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		selected = core.NewSignalFunc(cx, []string{"m1", "m3"}, nil)
		loading = core.NewSignal(cx, false)
		return core.View{Style: core.Style{FlexGrow: 1, Padding: core.All(16), Gap: 8}, Children: []core.Node{
			modelSelectionList{
				Items:     items,
				Selected:  func() []string { return selected.Get() },
				OnChange:  func(ids []string) { selected.Set(append([]string{}, ids...)) },
				Loading:   func() bool { return loading.Get() },
				EmptyText: "空目录。",
				TestID:    "selection",
			},
			core.Text{TestID: "selected-debug", ContentFunc: func() string { return strings.Join(selected.Get(), ",") }},
		}}
	}, nsgotest.Size(900, 700), nsgotest.Idiom(core.IdiomDesktop), nsgotest.Environment(defaultTestEnv()))

	app.Find("text:已选 2 / 3")
	app.Find(`text:"m1 · Model One"`)
	app.Find(`text:"m2"`)
	app.Find(`text:"m3"`)
	disabledRow := app.Find("id:model-selection-item-m4")
	if !disabledRow.Props.Checked || !strings.Contains(disabledRow.Props.Label, " · 已在模型目录") {
		t.Fatalf("disabled row = checked:%v label:%q", disabledRow.Props.Checked, disabledRow.Props.Label)
	}
	if !strings.Contains(app.Find("id:model-selection-item-m5").Props.Label, " · 已存在") {
		t.Fatalf("fallback disabled text = %q", app.Find("id:model-selection-item-m5").Props.Label)
	}
	// 禁用行不可交互（Props.Disabled 且勾选态固定）。
	if !disabledRow.Props.Disabled {
		t.Fatal("disabled item must be disabled")
	}

	// 搜索大小写/trim 匹配 id 与 name；全选只加可见可选项；结果按 items 顺序归一。
	app.Type("id:model-selection-search", "  MODEL ONE ")
	app.WaitForGone("id:model-selection-item-m2", time.Second)
	app.Find("id:model-selection-item-m1")
	app.Find("text:已选 2 / 3")
	app.Press("id:model-selection-clear")
	app.WaitFor("text:已选 0 / 3", time.Second)
	app.Press("id:model-selection-select-all")
	app.WaitFor("text:已选 1 / 3", time.Second)
	if got := app.Find("id:selected-debug").Text; got != "m1" {
		t.Fatalf("select all visible = %q", got)
	}
	app.Clear("id:model-selection-search")
	app.WaitFor("id:model-selection-item-m2", time.Second)
	app.Press("id:model-selection-select-all")
	app.WaitFor("text:已选 3 / 3", time.Second)
	if got := app.Find("id:selected-debug").Text; got != "m1,m2,m3" {
		t.Fatalf("normalized order = %q", got)
	}
	if !app.Find("id:model-selection-select-all").Props.Disabled {
		t.Fatal("select all disabled when all visible selected")
	}
	// 搜索无结果文案。
	app.Type("id:model-selection-search", "zzz")
	app.WaitFor("text:没有匹配的模型。", time.Second)
	// 清空清掉全部（含搜索隐藏项）。
	app.Clear("id:model-selection-search")
	app.WaitFor("id:model-selection-item-m1", time.Second)
	app.Press("id:model-selection-clear")
	app.WaitFor("text:已选 0 / 3", time.Second)
	if got := app.Find("id:selected-debug").Text; got != "" {
		t.Fatalf("clear all = %q", got)
	}

	// loading 禁用勾选/全选/清空。
	app.Press("id:model-selection-item-m1")
	app.WaitFor("text:已选 1 / 3", time.Second)
	app.Post(func() { loading.Set(true) })
	app.WaitUntil(time.Second, func() bool { return app.Find("id:model-selection-select-all").Props.Disabled })
	if !app.Find("id:model-selection-item-m2").Props.Disabled {
		t.Fatal("checkbox should be disabled while loading")
	}

	if !app.Find("id:model-selection-clear").Props.Disabled {
		t.Fatal("clear disabled while loading")
	}
	app.Post(func() { loading.Set(false) })
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:model-selection-clear").Props.Disabled })

	// 空数据空态（单独 fixture），有搜索词时显示无匹配文本。
	app2 := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		sel := core.NewSignalFunc(cx, []string{}, nil)
		return core.View{Style: core.Style{FlexGrow: 1, Padding: core.All(16)}, Children: []core.Node{
			modelSelectionList{Items: nil, Selected: func() []string { return sel.Get() }, OnChange: func([]string) {}, EmptyText: "空目录。"},
		}}
	}, nsgotest.Size(900, 700), nsgotest.Idiom(core.IdiomDesktop), nsgotest.Environment(defaultTestEnv()))
	app2.Find("text:空目录。")
	app2.Type("id:model-selection-search", "x")
	app2.WaitFor("text:没有匹配的模型。", time.Second)
}
