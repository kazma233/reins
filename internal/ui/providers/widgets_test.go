package providers

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	domain "reins/internal/providers"
)

func TestPROV17DiffPreviewNSGoViewAndRawContent(t *testing.T) {
	var oldBuilder strings.Builder
	for i := range 40 {
		fmt.Fprintf(&oldBuilder, "line %02d\n", i)
	}
	oldText := oldBuilder.String()
	newText := strings.Replace(oldText, "line 02\n", "line 02 changed\n", 1)
	newText = strings.Replace(newText, "line 36\n", "line 36 changed\n", 1)

	previews := []domain.ProviderApplyPreview{
		{
			App: "codex",
			Files: []domain.ProviderFilePreview{
				{Path: "config.txt", Exists: true, OldContent: oldText, NewContent: newText},
				{Path: "models.json", Exists: false, OldContent: "", NewContent: "{\"models\":[]}\n"},
			},
		},
		{
			App: "claude",
			Files: []domain.ProviderFilePreview{
				{
					Path:       "settings.json",
					Exists:     true,
					OldContent: "{\n  \"debug\": true,\n}\n",
					NewContent: "{\n  \"token\": \"sk-live-raw-key\",\n}\n",
				},
			},
		},
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{FlexGrow: 1, Padding: core.All(16)}, Children: []core.Node{
			diffPreview{Previews: previews},
		}}
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop), nsgotest.Environment(defaultTestEnv()))
	app.Settle()

	app.Find("id:diff-preview-app-codex")
	app.Find("id:diff-preview-app-claude")
	if !app.Exists("text:Codex") || !app.Exists("text:Claude Code") {
		t.Fatal("app group labels missing")
	}
	if !app.Exists("id:diff-file-0-0 >> text:config.txt") || !app.Exists("id:diff-file-0-1 >> text:models.json") {
		t.Fatal("file path headers missing")
	}
	app.Find("id:diff-file-path-0-0")
	if app.Exists("id:diff-file-toggle-0-0") {
		t.Fatal("file preview must not render a collapse/expand toggle")
	}
	pathFrame := app.Find("id:diff-file-path-0-0").WindowFrame()
	diffFrame := app.Find("id:diff-view-0-0").WindowFrame()
	if math.Abs(float64(pathFrame.Origin.X-diffFrame.Origin.X)) > 0.5 {
		t.Fatalf("diff must not be indented from file path: path.x=%v diff.x=%v", pathFrame.Origin.X, diffFrame.Origin.X)
	}

	// NSGo diff 默认 split 双栏 + 行号/gutter；FitContent 不渲染内部纵向滚动。
	app.Find("id:diff-view-0-0")
	if got := len(app.Query("id:diff-view-0-0 >> id:diff-rows")); got != 2 {
		t.Fatalf("split diff rows = %d, want 2", got)
	}
	if app.Exists("id:diff-view-0-0 >> id:diff-scroll") {
		t.Fatal("FitContent view must not render its own vertical scroll")
	}
	app.Find("id:diff-view-0-0 >> text:/line 02 changed/")
	if len(app.Query("id:diff-view-0-0 >> text:/line 02/")) == 0 {
		t.Fatal("deleted line context missing")
	}
	if app.Exists("id:diff-view-0-0 >> text:/line 17/") {
		t.Fatal("unchanged gap should be collapsed by default")
	}
	// 目标文件不存在：旧原文为空，展示新增内容，不显示读取失败。
	app.Find("id:diff-view-0-1")
	if app.Exists("text:当前文件读取失败") {
		t.Fatal("non-existent target file must not be shown as current-file read failure")
	}
	if !strings.Contains(strings.Join(app.Texts(), "\n"), "models") {
		t.Fatalf("new file raw content missing: %v", app.Texts())
	}

	// 预览不做密钥脱敏：原文 Key 直接出现，不出现 ****** 占位。
	app.Find("id:diff-view-1-0")
	texts := strings.Join(app.Texts(), "\n")
	if !strings.Contains(texts, "sk-live-raw-key") {
		t.Fatalf("raw key missing from preview: %s", texts)
	}
	if strings.Contains(texts, "******") {
		t.Fatal("secret placeholder must not appear")
	}

	// NSGo 默认折叠分隔条（英文默认文案原样接受），展开后隐藏行出现。
	if len(app.Query("id:diff-view-0-0 >> role:button Expand all")) == 0 {
		t.Fatalf("NSGo default collapsed separator missing\n%s", app.Dump())
	}
	app.Press("id:diff-view-0-0 >> role:button Expand all >> nth=0")
	app.Settle()
	if len(app.Query("id:diff-view-0-0 >> text:/line 17/")) == 0 {
		t.Fatal("expanded unchanged line missing")
	}

	// 所有文件直接铺开，不存在文件级收起/展开交互（初始即全部可见）。
	if app.Exists("id:diff-file-toggle-0-0") || app.Exists("id:diff-file-toggle-0-1") || app.Exists("id:diff-file-toggle-1-0") {
		t.Fatal("file previews must stay fully expanded without toggles")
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
