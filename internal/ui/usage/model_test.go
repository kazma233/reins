package usage

import (
	"math"
	"reflect"
	"testing"

	"reins/internal/session"
)

func rawUsage(values [4]uint64) session.SessionTokenUsage {
	return session.SessionTokenUsage{
		InputTokens:      values[0],
		OutputTokens:     values[1],
		CacheReadTokens:  values[2],
		CacheWriteTokens: values[3],
	}
}

func rawSourceStats(
	sourceApp session.SourceApp,
	days []([2]any),
	todayHours []([2]any),
	modelDays []([3]any),
	modelTodayHours []([3]any),
) session.UsageSourceStats {
	stats := session.UsageSourceStats{
		SourceApp:       sourceApp,
		Days:            make([]session.UsageDayPoint, 0, len(days)),
		TodayHours:      make([]session.UsageHourPoint, 0, len(todayHours)),
		ModelDays:       make([]session.UsageModelDayPoint, 0, len(modelDays)),
		ModelTodayHours: make([]session.UsageModelHourPoint, 0, len(modelTodayHours)),
	}
	for _, item := range days {
		stats.Days = append(stats.Days, session.UsageDayPoint{Day: item[0].(string), Usage: rawUsage(item[1].([4]uint64))})
	}
	for _, item := range todayHours {
		stats.TodayHours = append(stats.TodayHours, session.UsageHourPoint{Hour: uint8(item[0].(int)), Usage: rawUsage(item[1].([4]uint64))})
	}
	for _, item := range modelDays {
		stats.ModelDays = append(stats.ModelDays, session.UsageModelDayPoint{
			Model: item[0].(string),
			Day:   item[1].(string),
			Usage: rawUsage(item[2].([4]uint64)),
		})
	}
	for _, item := range modelTodayHours {
		stats.ModelTodayHours = append(stats.ModelTodayHours, session.UsageModelHourPoint{
			Model: item[0].(string),
			Hour:  uint8(item[1].(int)),
			Usage: rawUsage(item[2].([4]uint64)),
		})
	}
	stats.SessionCount = len(stats.Days) + len(stats.TodayHours)
	stats.TodaySessionCount = len(stats.TodayHours)
	return stats
}

func TestUSAGE02TimeWindowsAndAxis(t *testing.T) {
	t.Run("buildDayAxis fills missing days and clips to window", func(t *testing.T) {
		got := buildDayAxis([]string{"2026-09-01", "2026-09-05"}, 7, "2026-09-07")
		want := []string{"2026-09-01", "2026-09-02", "2026-09-03", "2026-09-04", "2026-09-05", "2026-09-06", "2026-09-07"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("axis=%v want %v", got, want)
		}
	})
	t.Run("buildDayAxis clips dates before the window", func(t *testing.T) {
		got := buildDayAxis([]string{"2026-01-01", "2026-09-06"}, 7, "2026-09-07")
		if got[0] != "2026-09-01" || len(got) != 7 || got[len(got)-1] != "2026-09-07" {
			t.Fatalf("axis=%v", got)
		}
	})
	t.Run("all window starts at earliest record", func(t *testing.T) {
		got := buildDayAxis([]string{"2026-09-06", "2026-09-07"}, 0, "2026-09-07")
		if !reflect.DeepEqual(got, []string{"2026-09-06", "2026-09-07"}) {
			t.Fatalf("axis=%v", got)
		}
	})
	t.Run("ignores future dates and empty dates yield empty axis", func(t *testing.T) {
		if got := buildDayAxis([]string{"2026-09-09"}, 7, "2026-09-07"); len(got) != 0 {
			t.Fatalf("future axis=%v", got)
		}
		if got := buildDayAxis(nil, 7, "2026-09-07"); len(got) != 0 {
			t.Fatalf("empty axis=%v", got)
		}
	})
	t.Run("window 7 starts at today-6 even with earlier present data", func(t *testing.T) {
		got := buildDayAxis([]string{"2026-09-01", "2026-09-05", "2026-09-07"}, 7, "2026-09-07")
		if got[0] != "2026-09-01" || len(got) != 7 {
			t.Fatalf("axis=%v", got)
		}
	})
	t.Run("window 7 with data starting inside window starts at data", func(t *testing.T) {
		got := buildDayAxis([]string{"2026-09-06"}, 7, "2026-09-07")
		want := []string{"2026-09-06", "2026-09-07"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("axis=%v want %v", got, want)
		}
	})
	t.Run("buildHourAxis returns 24 padded hours", func(t *testing.T) {
		axis := buildHourAxis()
		if len(axis) != 24 || axis[0] != "00" || axis[9] != "09" || axis[23] != "23" {
			t.Fatalf("hour axis=%v", axis)
		}
	})
	t.Run("shiftDay crosses month, year and leap day", func(t *testing.T) {
		cases := []struct {
			day    string
			offset int
			want   string
		}{
			{"2026-09-01", -1, "2026-08-31"},
			{"2026-12-31", 1, "2027-01-01"},
			{"2024-02-28", 1, "2024-02-29"},
		}
		for _, tc := range cases {
			if got := shiftDay(tc.day, tc.offset); got != tc.want {
				t.Fatalf("shiftDay(%s,%d)=%q want %q", tc.day, tc.offset, got, tc.want)
			}
		}
	})
}

func TestUSAGE09WindowAndTodaySources(t *testing.T) {
	raw := rawSourceStats(
		session.SourceCodex,
		[][2]any{{"2026-09-01", [4]uint64{30, 0, 0, 0}}, {"2026-08-01", [4]uint64{100, 0, 0, 0}}},
		nil, nil, nil,
	)
	normalized := windowSources([]session.UsageSourceStats{raw}, []string{"2026-09-01"})
	if len(normalized[0].Points) != 1 || normalized[0].Points[0].Bucket != "2026-09-01" || normalized[0].Points[0].Usage.InputTokens != 30 {
		t.Fatalf("window sources=%+v", normalized)
	}

	rawToday := rawSourceStats(
		session.SourceCodex,
		[][2]any{{"2026-09-30", [4]uint64{9, 9, 9, 9}}},
		[][2]any{{9, [4]uint64{30, 3, 0, 0}}, {14, [4]uint64{5, 7, 0, 0}}},
		nil, nil,
	)
	normalizedToday := todaySources([]session.UsageSourceStats{rawToday})
	if len(normalizedToday[0].Points) != 2 ||
		normalizedToday[0].Points[0].Bucket != "09" || normalizedToday[0].Points[0].Usage.InputTokens != 30 ||
		normalizedToday[0].Points[1].Bucket != "14" || normalizedToday[0].Points[1].Usage.InputTokens != 5 {
		t.Fatalf("today sources=%+v", normalizedToday)
	}
}

func TestUSAGE09SourceSeriesAndSummaries(t *testing.T) {
	points := []bucketPoint{
		{Bucket: "2026-09-01", Usage: rawUsage([4]uint64{10, 5, 0, 0})},
		{Bucket: "2026-09-03", Usage: rawUsage([4]uint64{1, 1, 1, 1})},
	}
	got := sourceSeries(points, []string{"2026-09-01", "2026-09-02", "2026-09-03"})
	if !reflect.DeepEqual(got, []float64{15, 0, 4}) {
		t.Fatalf("series=%v", got)
	}

	normalized := windowSources([]session.UsageSourceStats{
		rawSourceStats(session.SourceCodex, [][2]any{
			{"2026-09-01", [4]uint64{30, 0, 0, 0}},
			{"2026-08-01", [4]uint64{100, 0, 0, 0}},
		}, nil, nil, nil),
		rawSourceStats(session.SourcePi, [][2]any{
			{"2026-09-02", [4]uint64{10, 10, 0, 0}},
		}, nil, nil, nil),
	}, []string{"2026-09-01", "2026-09-02"})
	summaries := windowSourceSummaries(normalized, []string{"2026-09-01", "2026-09-02"})
	if len(summaries) != 2 || summaries[0].SourceApp != session.SourceCodex || summaries[1].SourceApp != session.SourcePi {
		t.Fatalf("summaries=%+v", summaries)
	}
	if summaries[0].Tokens != 30 || summaries[1].Tokens != 20 || math.Abs(summaries[0].Share-0.6) > 1e-9 {
		t.Fatalf("summary values=%+v", summaries)
	}
	options := sourceOptionsFromSummaries(summaries)
	if options[0].Value != AllSources || options[0].Label != "全部" || options[1].Label != "Codex · 60%" || options[2].Label != "Pi · 40%" {
		t.Fatalf("source options=%+v", options)
	}

	empty := windowSourceSummaries(
		windowSources([]session.UsageSourceStats{
			rawSourceStats(session.SourceCodex, [][2]any{{"2026-08-01", [4]uint64{10, 0, 0, 0}}}, nil, nil, nil),
		}, []string{"2026-09-01"}),
		[]string{"2026-09-01"},
	)
	if len(empty) != 0 {
		t.Fatalf("empty summaries=%+v", empty)
	}
}

func TestUSAGE05And09MetricsCompositionCeil(t *testing.T) {
	normalized := windowSources([]session.UsageSourceStats{
		rawSourceStats(session.SourceCodex, [][2]any{
			{"2026-09-01", [4]uint64{100, 20, 1000, 50}},
			{"2026-09-03", [4]uint64{10, 5, 200, 0}},
		}, nil, nil, nil),
	}, []string{"2026-09-01", "2026-09-02", "2026-09-03"})
	axis := []string{"2026-09-01", "2026-09-02", "2026-09-03"}
	m := computeMetrics(normalized, axis)
	if m.TotalTokens != 1385 || m.InputTokens != 110 || m.OutputTokens != 25 || m.CacheReadTokens != 1200 || m.CacheWriteTokens != 50 {
		t.Fatalf("metrics=%+v", m)
	}
	if math.Abs(m.DailyAverage-1385.0/3) > 1e-9 || !m.HasCacheHitRate || math.Abs(m.CacheHitRate-1200.0/1310) > 1e-9 {
		t.Fatalf("metrics derived=%+v", m)
	}

	merged := windowSources([]session.UsageSourceStats{
		rawSourceStats(session.SourceCodex, [][2]any{{"2026-09-01", [4]uint64{60, 0, 0, 0}}}, nil, nil, nil),
		rawSourceStats(session.SourcePi, [][2]any{
			{"2026-09-01", [4]uint64{55, 0, 0, 0}},
			{"2026-09-02", [4]uint64{100, 0, 0, 0}},
		}, nil, nil, nil),
	}, []string{"2026-09-01", "2026-09-02"})
	if got := computeMetrics(merged, []string{"2026-09-01", "2026-09-02"}).TotalTokens; got != 215 {
		t.Fatalf("merged total=%d", got)
	}

	today := todaySources([]session.UsageSourceStats{
		rawSourceStats(
			session.SourceCodex,
			[][2]any{{"2026-09-30", [4]uint64{9, 9, 9, 9}}},
			[][2]any{{9, [4]uint64{30, 3, 0, 0}}, {14, [4]uint64{5, 7, 0, 0}}},
			nil, nil,
		),
	})
	todayMetrics := computeMetrics(today, buildHourAxis())
	if todayMetrics.TotalTokens != 45 || math.Abs(todayMetrics.DailyAverage-45.0/24) > 1e-9 {
		t.Fatalf("today metrics=%+v", todayMetrics)
	}

	empty := computeMetrics([]normalizedSource{{SourceApp: session.SourceCodex}}, nil)
	if empty.HasCacheHitRate || empty.TotalTokens != 0 {
		t.Fatalf("empty metrics=%+v", empty)
	}
	if got := formatMetricsCacheHitRate(empty); got != "—" {
		t.Fatalf("empty hit rate=%q", got)
	}

	single := windowSources([]session.UsageSourceStats{
		rawSourceStats(session.SourceCodex, [][2]any{{"2026-09-01", [4]uint64{100, 20, 1000, 50}}}, nil, nil, nil),
	}, []string{"2026-09-01"})
	parts := usageComposition(computeMetrics(single, []string{"2026-09-01"}))
	keys := []string{"input", "output", "cacheRead", "cacheWrite"}
	values := []uint64{100, 20, 1000, 50}
	sum := 0.0
	for i, part := range parts {
		if part.Key != keys[i] || part.Value != values[i] {
			t.Fatalf("part %d=%+v", i, part)
		}
		sum += part.Share
	}
	if math.Abs(sum-1) > 1e-9 || math.Abs(parts[2].Share-1000.0/1170) > 1e-9 {
		t.Fatalf("composition parts=%+v", parts)
	}
	zero := usageComposition(computeMetrics(nil, nil))
	for _, part := range zero {
		if part.Share != 0 {
			t.Fatalf("zero composition=%+v", zero)
		}
	}

	ceilCases := map[float64]float64{0: 1, 7: 10, 1_400_000: 2_000_000, 600_000: 1_000_000}
	for input, want := range ceilCases {
		if got := niceCeil(input); got != want {
			t.Fatalf("niceCeil(%v)=%v want %v", input, got, want)
		}
	}
}

func TestUSAGE03ModelSummariesAndFiltering(t *testing.T) {
	sources := []session.UsageSourceStats{
		rawSourceStats(
			session.SourceCodex,
			[][2]any{{"2026-09-01", [4]uint64{100, 10, 0, 0}}},
			nil,
			[][3]any{
				{"gpt-5.3", "2026-09-01", [4]uint64{60, 6, 0, 0}},
				{"gpt-5.3-codex", "2026-09-01", [4]uint64{40, 4, 0, 0}},
			},
			nil,
		),
		rawSourceStats(
			session.SourceClaudeCode,
			[][2]any{{"2026-09-01", [4]uint64{900, 0, 0, 0}}},
			nil,
			[][3]any{{"gpt-5.3", "2026-09-01", [4]uint64{100, 0, 0, 0}}},
			nil,
		),
	}
	summaries := windowModelSummaries(sources, []string{"2026-09-01"}, false)
	if len(summaries) != 2 || summaries[0].Model != "gpt-5.3" || summaries[0].Tokens != 166 || summaries[1].Model != "gpt-5.3-codex" || summaries[1].Tokens != 44 {
		t.Fatalf("model summaries=%+v", summaries)
	}
	if math.Abs(summaries[0].Share-166.0/210) > 1e-9 || math.Abs(summaries[1].Share-44.0/210) > 1e-9 {
		t.Fatalf("model shares=%+v", summaries)
	}
	options := modelOptionsFromSummaries(summaries)
	if options[0].Value != AllModels || options[0].Label != "全部" || options[1].Label != "gpt-5.3 · 79%" {
		t.Fatalf("model options=%+v", options)
	}

	outside := windowModelSummaries([]session.UsageSourceStats{
		rawSourceStats(session.SourceCodex, nil, nil, [][3]any{{"glm-5.3", "2026-08-01", [4]uint64{10, 0, 0, 0}}}, nil),
	}, []string{"2026-09-01"}, false)
	if len(outside) != 0 {
		t.Fatalf("outside summaries=%+v", outside)
	}

	filtered := modelFilteredSources([]session.UsageSourceStats{
		rawSourceStats(
			session.SourceCodex,
			[][2]any{{"2026-09-01", [4]uint64{100, 10, 0, 0}}, {"2026-09-02", [4]uint64{50, 5, 0, 0}}},
			nil,
			[][3]any{
				{"gpt-5.3", "2026-09-01", [4]uint64{60, 6, 0, 0}},
				{"gpt-5.3-codex", "2026-09-01", [4]uint64{40, 4, 0, 0}},
				{"gpt-5.3", "2026-09-02", [4]uint64{50, 5, 0, 0}},
			},
			nil,
		),
	}, []string{"2026-09-01", "2026-09-02"}, "gpt-5.3", false)
	wantUse := []bucketPoint{
		{Bucket: "2026-09-01", Usage: session.SessionTokenUsage{InputTokens: 60, OutputTokens: 6}},
		{Bucket: "2026-09-02", Usage: session.SessionTokenUsage{InputTokens: 50, OutputTokens: 5}},
	}
	if !reflect.DeepEqual(filtered[0].Points, wantUse) {
		t.Fatalf("filtered=%+v want %+v", filtered[0].Points, wantUse)
	}

	todayFiltered := modelFilteredSources([]session.UsageSourceStats{
		rawSourceStats(
			session.SourceCodex,
			nil,
			[][2]any{{9, [4]uint64{30, 3, 0, 0}}},
			nil,
			[][3]any{
				{"glm-5.3", 9, [4]uint64{20, 2, 0, 0}},
				{"glm-5.3-flash", 9, [4]uint64{10, 1, 0, 0}},
			},
		),
	}, buildHourAxis(), "glm-5.3", true)
	wantToday := []bucketPoint{{Bucket: "09", Usage: session.SessionTokenUsage{InputTokens: 20, OutputTokens: 2}}}
	if !reflect.DeepEqual(todayFiltered[0].Points, wantToday) {
		t.Fatalf("today filtered=%+v", todayFiltered[0].Points)
	}

	noSlice := modelFilteredSources([]session.UsageSourceStats{
		rawSourceStats(session.SourceDsh, [][2]any{{"2026-09-01", [4]uint64{100, 0, 0, 0}}}, nil, nil, nil),
	}, []string{"2026-09-01"}, "glm-5.3", false)
	if len(noSlice[0].Points) != 0 {
		t.Fatalf("no-slice source=%+v", noSlice)
	}
}

func TestUSAGE09SourceColorsAndChartDerivation(t *testing.T) {
	if got := sourceColor(session.SourceCodex); got != "#0052ff" {
		t.Fatalf("codex color=%q", got)
	}
	if got := sourceColor(session.SourceDsh); got != "#db2777" {
		t.Fatalf("dsh color=%q", got)
	}
	if got := sourceColor(session.SourceApp("unknown")); got != "#64748b" {
		t.Fatalf("unknown color=%q", got)
	}
	if got := formatSourceAppName(session.SourceClaudeCode); got != "Claude Code" {
		t.Fatalf("claude name=%q", got)
	}

	normalized := []normalizedSource{
		{SourceApp: session.SourceCodex, Points: []bucketPoint{{Bucket: "2026-09-01", Usage: rawUsage([4]uint64{10, 0, 0, 0})}}},
		{SourceApp: session.SourcePi, Points: nil},
	}
	series := buildChartSeries(normalized, []string{"2026-09-01"})
	if len(series) != 1 || series[0].SourceApp != session.SourceCodex || !reflect.DeepEqual(series[0].Values, []float64{10}) {
		t.Fatalf("chart series=%+v", series)
	}

	ordered := buildChartSeries([]normalizedSource{
		{SourceApp: session.SourcePi, Points: []bucketPoint{{Bucket: "a", Usage: rawUsage([4]uint64{5, 0, 0, 0})}}},
		{SourceApp: session.SourceCodex, Points: []bucketPoint{{Bucket: "a", Usage: rawUsage([4]uint64{20, 0, 0, 0})}}},
		{SourceApp: session.SourceDsh, Points: []bucketPoint{{Bucket: "a", Usage: rawUsage([4]uint64{0, 0, 0, 0})}}},
	}, []string{"a"})
	legend := chartLegend(ordered)
	if len(legend) != 2 || legend[0].SourceApp != session.SourceCodex || legend[1].SourceApp != session.SourcePi {
		t.Fatalf("legend=%+v", legend)
	}

	rows := chartHoverRows(ordered, 0)
	if len(rows) != 2 || rows[0].SourceApp != session.SourceCodex || rows[1].SourceApp != session.SourcePi || tooltipRowsTotal(rows) != 25 {
		t.Fatalf("hover rows=%+v", rows)
	}
	emptyRows := chartHoverRows(ordered, 1)
	if len(emptyRows) != 0 {
		t.Fatalf("missing index rows=%+v", emptyRows)
	}

	allSources := []session.UsageSourceStats{
		rawSourceStats(session.SourceCodex, [][2]any{{"2026-09-01", [4]uint64{10, 0, 0, 0}}}, nil, nil, nil),
		rawSourceStats(session.SourcePi, [][2]any{{"2026-09-02", [4]uint64{0, 0, 0, 0}}}, nil, nil, nil),
	}
	if !hasAnyUsage(windowing(allSources, []string{"2026-09-01"}, false)) {
		t.Fatal("expected window usage")
	}
	if hasAnyUsage(windowing(allSources, []string{"2026-09-02"}, false)) {
		t.Fatal("zero usage must not count")
	}
}

func TestUSAGE03ControllerPrefsAndFallbackRules(t *testing.T) {
	prefs := NewPrefs()
	if prefs.WindowDays != 1 || prefs.Source != AllSources || prefs.Model != AllModels {
		t.Fatalf("default prefs=%+v", prefs)
	}
	prefs.setWindowDays(30)
	prefs.setModel("gpt-5.3")
	prefs.setSource(string(session.SourceCodex))
	if prefs.WindowDays != 30 || prefs.Source != "codex" || prefs.Model != AllModels {
		t.Fatalf("source change prefs=%+v", prefs)
	}
	prefs.setModel("gpt-5.3")
	prefs.setSource(string(session.SourceCodex))
	if prefs.Model != AllModels {
		t.Fatalf("same-source setter must still clear model: %+v", prefs)
	}
	prefs.setModel("gpt-5.3")
	prefs.clearFilters()
	if prefs.Source != AllSources || prefs.Model != AllModels {
		t.Fatalf("clear filters prefs=%+v", prefs)
	}

	allOpts := []filterOption{{Value: AllSources, Label: "全部"}}
	codexOpts := []filterOption{{Value: AllSources, Label: "全部"}, {Value: "codex", Label: "Codex · 100%"}}
	modelOpts := []filterOption{{Value: AllModels, Label: "全部"}, {Value: "gpt-5.3", Label: "gpt-5.3 · 100%"}}
	source, model := filterFallback("codex", "gpt-5.3", allOpts, modelOpts)
	if source != AllSources || model != AllModels {
		t.Fatalf("vanished source fallback=(%q,%q)", source, model)
	}
	source, model = filterFallback("codex", "gpt-5.3", codexOpts, nil)
	if source != "codex" || model != AllModels {
		t.Fatalf("vanished model fallback=(%q,%q)", source, model)
	}

	normalized := normalizePrefs(&Prefs{WindowDays: 12, Source: "", Model: ""})
	if normalized.WindowDays != 1 || normalized.Source != AllSources || normalized.Model != AllModels {
		t.Fatalf("normalized prefs=%+v", normalized)
	}
	if got := usageWindowLabel(90); got != "90 天" {
		t.Fatalf("window label=%q", got)
	}
	if got := totalCardLabel(true, "今日"); got != "今日总消耗" {
		t.Fatalf("today total label=%q", got)
	}
	if got := totalCardLabel(false, "全部"); got != "累计总消耗" {
		t.Fatalf("all total label=%q", got)
	}
	if got := totalCardLabel(false, "7 天"); got != "7 天总消耗" {
		t.Fatalf("week total label=%q", got)
	}
}
