package usage

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/session"
)

func hasCanvasDescendant(view *nsgotest.View) bool {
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

// 会话统计 Agent 下拉选项在文字前加工具图标；「全部」不加。趋势图图例与
// tooltip 的每个来源文字前也带图标。
func TestUSAGESourceIconsInSelectAndLegend(t *testing.T) {
	stats := fixtureStats()
	stats.Sources = append(stats.Sources, session.UsageSourceStats{
		SourceApp:  session.SourceApp("unknown"),
		Days:       []session.UsageDayPoint{{Day: "2026-09-07", Usage: usageOf(1, 1, 0, 0)}},
		TodayHours: []session.UsageHourPoint{{Hour: 9, Usage: usageOf(1, 1, 0, 0)}},
	})
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) { return stats, nil })
	prefs := NewPrefs()
	app := startUsage(t, api, prefs)
	app.WaitFor("id:usage-metrics", 2*time.Second)

	app.Press("id:usage-source-select")
	allOption := app.Find("role:option 全部")
	if hasCanvasDescendant(allOption) {
		t.Fatal("「全部」选项不应显示工具图标")
	}
	codexOption := app.Find("role:option /Codex · /")
	if !hasCanvasDescendant(codexOption) {
		t.Fatal("来源选项应在文字前显示工具图标")
	}
	unknownOption := app.Find("role:option /unknown · /")
	if unknownOption == nil {
		t.Fatal("未知来源选项缺失")
	}
	if hasCanvasDescendant(unknownOption) {
		t.Fatal("未知来源不应渲染工具图标")
	}
	app.Press("role:option /Codex · /")
	app.Settle()
	if !hasCanvasDescendant(app.Find("id:usage-source-select")) {
		t.Fatal("来源下拉选中值应显示工具图标")
	}

	legendItem := app.Find("id:usage-chart-legend-item-codex")
	if !hasCanvasDescendant(legendItem) {
		t.Fatal("图例项应在文字前显示工具图标")
	}
	iconFrame, ok := firstCanvasFrame(legendItem)
	if !ok {
		t.Fatal("图例项工具图标缺失")
	}
	labelText := app.Find("id:usage-chart-legend-item-codex >> text:Codex")
	if labelText == nil {
		t.Fatal("图例项来源文字缺失")
	}
	if iconFrame.Origin.X > labelText.WindowFrame().Origin.X {
		t.Fatalf("图例图标应在来源文字前：icon=%+v text=%+v", iconFrame, labelText.WindowFrame())
	}

	plot := app.Find("id:usage-chart-plot")
	plotWidth := float64(plot.Bounds().Size.Width)
	inner := chartInnerWidth(chartViewWidth(plotWidth))
	left := float64(chartPadLeft)
	app.HoverAt("id:usage-chart", core.Point{X: core.Points(left + inner*9.5/24), Y: 120})
	app.WaitFor("id:usage-chart-tooltip", 2*time.Second)
	if !hasCanvasDescendant(app.Find("id:usage-chart-tooltip")) {
		t.Fatal("tooltip 来源行应显示工具图标")
	}
}
