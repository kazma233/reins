package sessions

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/session"
)

func hasCanvasNode(view *nsgotest.View) bool {
	_, ok := firstCanvasFrame(view)
	return ok
}

func firstCanvasFrame(view *nsgotest.View) (core.Bounds, bool) {
	if view == nil {
		return core.Bounds{}, false
	}
	if view.Kind == nsgotest.KindCanvas {
		return view.WindowFrame(), true
	}
	for _, child := range view.Children {
		if frame, ok := firstCanvasFrame(child); ok {
			return frame, true
		}
	}
	return core.Bounds{}, false
}

// 会话来源下拉选项与选中值、列表行的来源文字、详情概览的来源字段都在
// 文字前显示对应工具图标；「全部」不加工具图标。
func TestSESSourceIconsInSelectListAndDetail(t *testing.T) {
	api := immediateFakeAPI()
	api.detect = func() ([]session.SourceStatus, error) {
		sources := testSources()
		sources = append(sources, session.SourceStatus{App: session.SourceApp("unknown"), Available: true, SessionCount: 1})
		return sources, nil
	}
	app, _ := startSessionsApp(t, api)
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)

	app.Press("id:sessions-source-select")
	allOption := app.Find("id:sessions-source-select-0")
	if hasCanvasNode(allOption) {
		t.Fatal("「全部」选项不应带工具图标")
	}
	codexOption := app.Find("id:sessions-source-select-1")
	if !hasCanvasNode(codexOption) {
		t.Fatal("来源选项应在文字前显示工具图标")
	}
	if !hasCanvasNode(app.Find("id:sessions-source-select-3")) {
		t.Fatal("不可用来源也应显示工具图标（保持对齐）")
	}
	if hasCanvasNode(app.Find("id:sessions-source-select-4")) {
		t.Fatal("未知来源不应渲染工具图标")
	}
	app.Press("id:sessions-source-select-1")
	app.WaitUntil(2*time.Second, func() bool {
		return !app.Exists("id:sessions-source-select-1")
	})
	if !hasCanvasNode(app.Find("id:sessions-source-select")) {
		t.Fatal("来源下拉选中值应显示工具图标")
	}

	// 切回全部后查看列表行来源图标与详情来源字段。
	app.Press("id:sessions-source-select")
	app.Press("id:sessions-source-select-0")
	app.WaitFor("id:session-card-codex:alpha", 2*time.Second)
	card := app.Find("id:session-card-codex:alpha")
	if !hasCanvasNode(card) {
		t.Fatal("列表行的来源文字应显示工具图标")
	}
	cardIcon, ok := firstCanvasFrame(card)
	if !ok {
		t.Fatal("列表行来源图标缺失")
	}
	sourceText := app.Find("id:session-card-codex:alpha >> text:Codex")
	if sourceText == nil {
		t.Fatal("列表行来源文字缺失")
	}
	if cardIcon.Origin.X > sourceText.WindowFrame().Origin.X {
		t.Fatalf("列表行图标应在来源文字前：icon=%+v text=%+v", cardIcon, sourceText.WindowFrame())
	}
	app.Press("id:session-card-codex:alpha")
	app.WaitFor("id:sessions-detail-page", 2*time.Second)
	app.WaitFor("id:session-detail-panel", 2*time.Second)
	overview := app.Find("id:sessions-overview-card")
	if !hasCanvasNode(overview) {
		t.Fatal("详情概览的来源字段应显示工具图标")
	}
	overviewIcon, ok := firstCanvasFrame(overview)
	if !ok {
		t.Fatal("详情概览来源图标缺失")
	}
	overviewText := app.Find("id:sessions-overview-card >> text:Codex")
	if overviewText == nil {
		t.Fatal("详情概览来源文字缺失")
	}
	if overviewIcon.Origin.X > overviewText.WindowFrame().Origin.X {
		t.Fatalf("详情概览图标应在来源文字前：icon=%+v text=%+v", overviewIcon, overviewText.WindowFrame())
	}
}
