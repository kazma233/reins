package usage

import (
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
