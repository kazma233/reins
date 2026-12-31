package usage

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/session"
)

func TestUSAGE11LayoutFitsMainPane(t *testing.T) {
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) { return fixtureStats(), nil })
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return NewViewWithAPI(cx, api, NewPrefs())
	},
		nsgotest.Size(1016, 800),
		nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}),
		nsgotest.WallTime(time.Date(2026, 9, 7, 12, 0, 0, 0, time.Local)),
	)
	app.WaitFor("id:usage-metrics", 2*time.Second)
	if chart := app.Find("id:usage-chart-interactive"); chart == nil || chart.Style.Outline.Width != 0 {
		t.Fatalf("unfocused chart must not paint its focus ring: %+v", chart)
	}

	page := app.Find("id:usage-page").Bounds()
	centerY := func(id string) float64 {
		v := app.Find("id:" + id)
		if v == nil {
			t.Fatalf("%s missing", id)
			return 0
		}
		b := v.Bounds()
		if b.Origin.X < page.Origin.X || b.Origin.X+b.Size.Width > page.Origin.X+page.Size.Width+0.5 {
			t.Fatalf("%s bounds %+v overflow page %+v", id, b, page)
		}
		return float64(b.Origin.Y + b.Size.Height/2)
	}
	controls := []string{"usage-source-select", "usage-model-select", "usage-window-tabs", "usage-refresh"}
	var wantY float64
	for i, id := range controls {
		y := centerY(id)
		if i == 0 {
			wantY = y
			continue
		}
		if diff := y - wantY; diff > 1 || diff < -1 {
			t.Fatalf("toolbar control %s centerY=%v want %v", id, y, wantY)
		}
	}

	app.Press("id:usage-window-7")
	app.WaitUntil(2*time.Second, func() bool { return app.Exists("id:usage-metric-daily") })
	for _, id := range []string{"usage-metric-total", "usage-metric-daily", "usage-metric-cache-rate", "usage-chart-card"} {
		centerY(id)
	}
	plot := app.Find("id:usage-chart-plot").Bounds()
	if plot.Size.Height != chartHeight || plot.Size.Width < chartMinWidth {
		t.Fatalf("chart plot bounds=%+v", plot)
	}
	app.Focus("id:usage-chart")
	app.WaitFor("id:usage-chart-tooltip", 2*time.Second)
	assertTooltipInside(t, app)
}

func TestUSAGE11AgentLegendIsCompactAndWrapsAsUnits(t *testing.T) {
	sources := []session.SourceApp{
		session.SourceCodex, session.SourceClaudeCode, session.SourceOpenCode,
		session.SourcePi, session.SourceGrokBuild, session.SourceZcode, session.SourceDsh,
	}
	stats := session.UsageStats{}
	for i, source := range sources {
		stats.Sources = append(stats.Sources, session.UsageSourceStats{
			SourceApp: source,
			Days: []session.UsageDayPoint{
				{Day: "2026-09-07", Usage: usageOf(uint64(100*(i+1)), 0, 0, 0)},
			},
		})
	}
	api := &fakeUsageAPI{}
	api.SetHandler(func(int) (session.UsageStats, error) { return stats, nil })
	prefs := NewPrefs()
	prefs.WindowDays = 7
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return NewViewWithAPI(cx, api, prefs)
	}, testEnvs()...)
	app.WaitFor("id:usage-chart-legend", 2*time.Second)
	app.WaitUntil(2*time.Second, func() bool { return app.Exists("id:usage-chart-legend-item-codex") })

	assertLegendUnits := func(width float64, expectWrap bool) {
		t.Helper()
		legend := app.Find("id:usage-chart-legend").WindowFrame()
		rows := map[int]int{}
		for _, source := range sources {
			item := app.Find("id:usage-chart-legend-item-" + string(source))
			if item == nil {
				t.Fatalf("legend item for %s missing", source)
			}
			if len(item.Children) != 3 {
				t.Fatalf("legend item %s should keep dot, icon+name and value together: children=%d", source, len(item.Children))
			}
			nameNode := item.Children[1]
			if len(nameNode.Children) != 2 || nameNode.Children[0].Kind != nsgotest.KindCanvas {
				t.Fatalf("legend item %s should lead its name with the agent icon: %+v", source, nameNode)
			}
			frame := item.WindowFrame()
			if frame.Origin.X < legend.Origin.X-0.5 || frame.Origin.X+frame.Size.Width > legend.Origin.X+legend.Size.Width+0.5 {
				t.Fatalf("legend item %s overflows legend: item=%+v legend=%+v", source, frame, legend)
			}
			nameFrame := nameNode.WindowFrame()
			valueFrame := item.Children[2].WindowFrame()
			if centerDiff(nameFrame, valueFrame) > 0.5 {
				t.Fatalf("legend item %s name/value must share a line: name=%+v value=%+v", source, nameFrame, valueFrame)
			}
			if valueFrame.Origin.X < nameFrame.Origin.X+nameFrame.Size.Width-0.5 {
				t.Fatalf("legend item %s value overlaps name: name=%+v value=%+v", source, nameFrame, valueFrame)
			}
			rows[int(math.Round(float64(frame.Origin.Y)))]++
		}
		if expectWrap {
			if len(rows) < 2 {
				t.Fatalf("legend should wrap at width %.0f: rows=%v", width, rows)
			}
		} else if len(rows) != 1 {
			t.Fatalf("legend should stay on one line at width %.0f: rows=%v", width, rows)
		}
		// 同一行的条目应彼此紧凑相邻，而不是均匀撑满整行。
		first := app.Find("id:usage-chart-legend-item-" + string(sources[0])).WindowFrame()
		second := app.Find("id:usage-chart-legend-item-" + string(sources[1])).WindowFrame()
		if rst := app.Find("id:usage-chart-legend"); rst != nil {
			if second.Origin.Y == first.Origin.Y && second.Origin.X-(first.Origin.X+first.Size.Width) > 24 {
				t.Fatalf("legend items should be compact, gap=%v", second.Origin.X-(first.Origin.X+first.Size.Width))
			}
		}
	}

	assertLegendUnits(1200, false)
	app.Resize(520, 800)
	app.Settle()
	assertLegendUnits(520, true)
}

func centerDiff(a, b core.Bounds) float64 {
	ay := a.Origin.Y + a.Size.Height/2
	by := b.Origin.Y + b.Size.Height/2
	if ay > by {
		return float64(ay - by)
	}
	return float64(by - ay)
}
