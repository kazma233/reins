package usage

import (
	"math"
	"testing"
)

func TestUSAGE05ChartGeometryAndTicks(t *testing.T) {
	if got := chartViewWidth(200); got != 320 {
		t.Fatalf("min width=%v", got)
	}
	if got := chartViewWidth(600); got != 600 {
		t.Fatalf("view width=%v", got)
	}
	inner := chartInnerWidth(600) // 524
	if inner != 524 {
		t.Fatalf("inner width=%v", inner)
	}
	if got := chartXAt(0, 7, false, inner); got != 60 {
		t.Fatalf("day first x=%v", got)
	}
	if got := chartXAt(6, 7, false, inner); got != 584 {
		t.Fatalf("day last x=%v", got)
	}
	if got := chartXAt(0, 1, false, inner); got != 60+inner/2 {
		t.Fatalf("single point x=%v", got)
	}
	if got := chartXAt(0, 24, true, inner); got != 60+inner/48 {
		t.Fatalf("hour first x=%v", got)
	}
	if math.Abs(chartXAt(23, 24, true, inner)-(60+inner*23.5/24)) > 1e-9 {
		t.Fatalf("hour last x=%v", chartXAt(23, 24, true, inner))
	}
	if math.Abs(chartYAt(5, 10, 214)-(16+214-107)) > 1e-9 {
		t.Fatalf("yAt=%v", chartYAt(5, 10, 214))
	}

	grid := chartGridTicks(10)
	if len(grid) != 5 || grid[0].Label != "0" || grid[1].Label != "2.5" || grid[4].Label != "10" {
		t.Fatalf("grid=%+v", grid)
	}
	if grid[0].Y != 230 || grid[4].Y != 16 {
		t.Fatalf("grid y=%v..%v", grid[0].Y, grid[4].Y)
	}

	// Hour ticks are boundary hours 0..24; step must be a factor of 24.
	hourTicks := chartXTicks(buildHourAxis(), true, inner)
	if hourTicks[0].Label != "0" || hourTicks[len(hourTicks)-1].Label != "24" {
		t.Fatalf("hour ticks endpoints=%+v", hourTicks)
	}
	if len(hourTicks) != 13 {
		t.Fatalf("hour ticks at 524px = %d (%+v), want 13 (step 2)", len(hourTicks), hourTicks)
	}
	if hourTicks[1].Label != "2" {
		t.Fatalf("hour tick step=%q", hourTicks[1].Label)
	}
	if hourTicks[len(hourTicks)-1].X != 60+inner {
		t.Fatalf("hour last tick x=%v", hourTicks[len(hourTicks)-1].X)
	}
	wideTicks := chartXTicks(buildHourAxis(), true, 1124)
	if len(wideTicks) != 25 || wideTicks[1].Label != "1" {
		t.Fatalf("wide hour ticks=%d", len(wideTicks))
	}

	dayAxis := []string{"2026-09-01", "2026-09-02", "2026-09-03", "2026-09-04", "2026-09-05", "2026-09-06", "2026-09-07"}
	dayTicks := chartXTicks(dayAxis, false, inner)
	if len(dayTicks) != 7 || dayTicks[0].Label != "09-01" || dayTicks[6].Label != "09-07" {
		t.Fatalf("day ticks=%+v", dayTicks)
	}
	manyDays := make([]string, 90)
	for i := range manyDays {
		manyDays[i] = shiftDay("2026-09-07", i-89)
	}
	thin := chartXTicks(manyDays, false, 824) // maxLabels=21, step=ceil(90/21)=5
	if len(thin) != 18 || thin[1].Label != manyDays[5][5:] {
		t.Fatalf("thinned day ticks=%d %q", len(thin), thin[1].Label)
	}
}

func TestUSAGE06HoverIndexGeometry(t *testing.T) {
	inner := chartInnerWidth(600)
	if got := chartHoverIndex(60+inner/2, 7, false, inner); got != 3 {
		t.Fatalf("day midpoint hover=%d", got)
	}
	if got := chartHoverIndex(60, 7, false, inner); got != 0 {
		t.Fatalf("day left hover=%d", got)
	}
	if got := chartHoverIndex(60+inner, 7, false, inner); got != 6 {
		t.Fatalf("day right hover=%d", got)
	}
	if got := chartHoverIndex(-100, 7, false, inner); got != 0 {
		t.Fatalf("day clamped left hover=%d", got)
	}

	// Hour mode maps by bucket interval, not nearest midpoint: ratio 0.5 in
	// a 24-bucket axis is floor(0.5*24)=12.
	if got := chartHoverIndex(60+inner/2, 24, true, inner); got != 12 {
		t.Fatalf("hour midpoint hover=%d", got)
	}
	// First interval starts at ratio 0; a point just before midpoint is 0.
	if got := chartHoverIndex(60+inner/24*0.1, 24, true, inner); got != 0 {
		t.Fatalf("hour early hover=%d", got)
	}
	if got := chartHoverIndex(60+inner, 24, true, inner); got != 23 {
		t.Fatalf("hour right hover=%d", got)
	}
	if got := chartHoverIndex(60+inner, 1, false, inner); got != 0 {
		t.Fatalf("single axis hover=%d", got)
	}
	if got := chartHoverIndex(60, 0, true, inner); got != -1 {
		t.Fatalf("empty axis hover=%d", got)
	}
}

func TestUSAGE06TooltipTitleAndClamp(t *testing.T) {
	if got := chartTooltipTitle("2026-09-07", false); got != "2026-09-07" {
		t.Fatalf("day title=%q", got)
	}
	if got := chartTooltipTitle("09", true); got != "09:00–10:00" {
		t.Fatalf("hour title=%q", got)
	}
	if got := chartTooltipTitle("23", true); got != "23:00–24:00" {
		t.Fatalf("last hour title=%q", got)
	}
	if got := clampCenteredOffset(400, 150, 900); got != 400 {
		t.Fatalf("center=%v", got)
	}
	if got := clampCenteredOffset(890, 150, 900); got != 825 {
		t.Fatalf("right clamp=%v", got)
	}
	if got := clampCenteredOffset(4, 150, 900); got != 75 {
		t.Fatalf("left clamp=%v", got)
	}
	if got := clampCenteredOffset(100, 1200, 900); got != 600 {
		t.Fatalf("wider than container=%v", got)
	}
}
