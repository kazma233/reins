package usage

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"reins/internal/agents"
	"reins/internal/session"
	"reins/internal/ui/shared"
)

// 来源固定配色让同一 agent 在图例、曲线与 tooltip 中保持一致；这是组件
// 不写死 hex 的唯一业务例外，未知来源回退中性灰。
var sourceColors = map[session.SourceApp]string{
	session.SourceCodex:      "#0052ff",
	session.SourceClaudeCode: "#d97706",
	session.SourceOpenCode:   "#16a34a",
	session.SourcePi:         "#9333ea",
	session.SourceGrokBuild:  "#dc2626",
	session.SourceZcode:      "#0e7490",
	session.SourceDsh:        "#db2777",
}

const fallbackSourceColor = "#64748b"

func sourceColor(sourceApp session.SourceApp) string {
	if color, ok := sourceColors[sourceApp]; ok {
		return color
	}
	return fallbackSourceColor
}

func formatSourceAppName(sourceApp session.SourceApp) string {
	if spec := agents.SpecBySourceApp(sourceApp); spec != nil && spec.Label != "" {
		return spec.Label
	}
	return string(sourceApp)
}

func totalConsumedTokens(usage session.SessionTokenUsage) uint64 {
	return usage.InputTokens + usage.OutputTokens + usage.CacheReadTokens + usage.CacheWriteTokens
}

type bucketPoint struct {
	Bucket string
	Usage  session.SessionTokenUsage
}

type normalizedSource struct {
	SourceApp session.SourceApp
	Points    []bucketPoint
}

func windowSources(sources []session.UsageSourceStats, axis []string) []normalizedSource {
	inAxis := make(map[string]struct{}, len(axis))
	for _, bucket := range axis {
		inAxis[bucket] = struct{}{}
	}
	out := make([]normalizedSource, 0, len(sources))
	for _, source := range sources {
		points := make([]bucketPoint, 0)
		for _, point := range source.Days {
			if _, ok := inAxis[point.Day]; ok {
				points = append(points, bucketPoint{Bucket: point.Day, Usage: point.Usage})
			}
		}
		out = append(out, normalizedSource{SourceApp: source.SourceApp, Points: points})
	}
	return out
}

func todaySources(sources []session.UsageSourceStats) []normalizedSource {
	out := make([]normalizedSource, 0, len(sources))
	for _, source := range sources {
		points := make([]bucketPoint, 0, len(source.TodayHours))
		for _, point := range source.TodayHours {
			points = append(points, bucketPoint{
				Bucket: fmt.Sprintf("%02d", point.Hour),
				Usage:  point.Usage,
			})
		}
		out = append(out, normalizedSource{SourceApp: source.SourceApp, Points: points})
	}
	return out
}

func windowing(allSources []session.UsageSourceStats, axis []string, isToday bool) []normalizedSource {
	if isToday {
		return todaySources(allSources)
	}
	return windowSources(allSources, axis)
}

func buildHourAxis() []string {
	axis := make([]string, 24)
	for hour := 0; hour < 24; hour++ {
		axis[hour] = fmt.Sprintf("%02d", hour)
	}
	return axis
}

func shiftDay(day string, offsetDays int) string {
	parsed, err := time.Parse("2006-01-02", day)
	if err != nil {
		return day
	}
	return parsed.UTC().Add(time.Duration(offsetDays) * 24 * time.Hour).Format("2006-01-02")
}

func dayString(t time.Time) string {
	return t.Format("2006-01-02")
}

func buildDayAxis(days []string, windowDays int, today string) []string {
	presentSet := make(map[string]struct{}, len(days))
	for _, day := range days {
		if day <= today {
			presentSet[day] = struct{}{}
		}
	}
	if len(presentSet) == 0 {
		return []string{}
	}
	present := make([]string, 0, len(presentSet))
	for day := range presentSet {
		present = append(present, day)
	}
	sort.Strings(present)

	windowStart := present[0]
	if windowDays > 1 {
		windowStart = shiftDay(today, -(windowDays - 1))
	}
	start := windowStart
	if present[0] > start {
		start = present[0]
	}
	axis := make([]string, 0)
	for day := start; day <= today; day = shiftDay(day, 1) {
		axis = append(axis, day)
	}
	return axis
}

func sourceSeries(points []bucketPoint, axis []string) []float64 {
	byBucket := make(map[string]float64, len(points))
	for _, point := range points {
		byBucket[point.Bucket] = float64(totalConsumedTokens(point.Usage))
	}
	values := make([]float64, len(axis))
	for i, bucket := range axis {
		values[i] = byBucket[bucket]
	}
	return values
}

type modelSlice struct {
	Model  string
	Bucket string
	Usage  session.SessionTokenUsage
}

type modelSourceSlices struct {
	SourceApp session.SourceApp
	Slices    []modelSlice
}

func windowModelSlices(sources []session.UsageSourceStats, axis []string, isToday bool) []modelSourceSlices {
	inAxis := make(map[string]struct{}, len(axis))
	for _, bucket := range axis {
		inAxis[bucket] = struct{}{}
	}
	out := make([]modelSourceSlices, 0, len(sources))
	for _, source := range sources {
		slices := make([]modelSlice, 0)
		if isToday {
			slices = make([]modelSlice, 0, len(source.ModelTodayHours))
			for _, point := range source.ModelTodayHours {
				slices = append(slices, modelSlice{
					Model:  point.Model,
					Bucket: fmt.Sprintf("%02d", point.Hour),
					Usage:  point.Usage,
				})
			}
		} else {
			for _, point := range source.ModelDays {
				if _, ok := inAxis[point.Day]; ok {
					slices = append(slices, modelSlice{
						Model:  point.Model,
						Bucket: point.Day,
						Usage:  point.Usage,
					})
				}
			}
		}
		out = append(out, modelSourceSlices{SourceApp: source.SourceApp, Slices: slices})
	}
	return out
}

type sourceSummary struct {
	SourceApp session.SourceApp
	Tokens    uint64
	Share     float64
}

func windowSourceSummaries(sources []normalizedSource, axis []string) []sourceSummary {
	inAxis := make(map[string]struct{}, len(axis))
	for _, bucket := range axis {
		inAxis[bucket] = struct{}{}
	}
	summaries := make([]sourceSummary, 0, len(sources))
	var total uint64
	for _, source := range sources {
		var tokens uint64
		for _, point := range source.Points {
			if _, ok := inAxis[point.Bucket]; ok {
				tokens += totalConsumedTokens(point.Usage)
			}
		}
		total += tokens
		summaries = append(summaries, sourceSummary{SourceApp: source.SourceApp, Tokens: tokens})
	}
	out := make([]sourceSummary, 0, len(summaries))
	for _, item := range summaries {
		if item.Tokens == 0 {
			continue
		}
		if total > 0 {
			item.Share = float64(item.Tokens) / float64(total)
		}
		out = append(out, item)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Tokens > out[j].Tokens })
	return out
}

type modelSummary struct {
	Model  string
	Tokens uint64
	Share  float64
}

func windowModelSummaries(sources []session.UsageSourceStats, axis []string, isToday bool) []modelSummary {
	order := make([]string, 0)
	totals := make(map[string]uint64)
	for _, source := range windowModelSlices(sources, axis, isToday) {
		for _, slice := range source.Slices {
			if _, seen := totals[slice.Model]; !seen {
				order = append(order, slice.Model)
			}
			totals[slice.Model] += totalConsumedTokens(slice.Usage)
		}
	}
	var total uint64
	for _, model := range order {
		total += totals[model]
	}
	out := make([]modelSummary, 0, len(order))
	for _, model := range order {
		tokens := totals[model]
		if tokens == 0 {
			continue
		}
		share := 0.0
		if total > 0 {
			share = float64(tokens) / float64(total)
		}
		out = append(out, modelSummary{Model: model, Tokens: tokens, Share: share})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Tokens > out[j].Tokens })
	return out
}

func modelFilteredSources(sources []session.UsageSourceStats, axis []string, model string, isToday bool) []normalizedSource {
	allSlices := windowModelSlices(sources, axis, isToday)
	out := make([]normalizedSource, 0, len(allSlices))
	for _, source := range allSlices {
		buckets := make([]string, 0)
		sums := make(map[string]session.SessionTokenUsage)
		for _, slice := range source.Slices {
			if slice.Model != model {
				continue
			}
			if sum, ok := sums[slice.Bucket]; ok {
				sum.Accumulate(&slice.Usage)
				sums[slice.Bucket] = sum
			} else {
				sums[slice.Bucket] = slice.Usage
				buckets = append(buckets, slice.Bucket)
			}
		}
		points := make([]bucketPoint, 0, len(buckets))
		for _, bucket := range buckets {
			points = append(points, bucketPoint{Bucket: bucket, Usage: sums[bucket]})
		}
		out = append(out, normalizedSource{SourceApp: source.SourceApp, Points: points})
	}
	return out
}

type metrics struct {
	TotalTokens      uint64
	InputTokens      uint64
	OutputTokens     uint64
	CacheReadTokens  uint64
	CacheWriteTokens uint64
	DailyAverage     float64
	CacheHitRate     float64
	HasCacheHitRate  bool
}

func computeMetrics(sources []normalizedSource, axis []string) metrics {
	var input, output, cacheRead, cacheWrite uint64
	for _, source := range sources {
		for _, point := range source.Points {
			input += point.Usage.InputTokens
			output += point.Usage.OutputTokens
			cacheRead += point.Usage.CacheReadTokens
			cacheWrite += point.Usage.CacheWriteTokens
		}
	}
	total := input + output + cacheRead + cacheWrite
	result := metrics{
		TotalTokens:      total,
		InputTokens:      input,
		OutputTokens:     output,
		CacheReadTokens:  cacheRead,
		CacheWriteTokens: cacheWrite,
	}
	if len(axis) > 0 {
		result.DailyAverage = float64(total) / float64(len(axis))
	}
	rate, ok := shared.CacheHitRate(shared.TokenUsage{
		InputTokens:      input,
		OutputTokens:     output,
		CacheReadTokens:  cacheRead,
		CacheWriteTokens: cacheWrite,
	})
	if ok {
		result.CacheHitRate = rate
		result.HasCacheHitRate = true
	}
	return result
}

func formatMetricsCacheHitRate(m metrics) string {
	return shared.FormatCacheHitRate(m.CacheHitRate, m.HasCacheHitRate)
}

type compositionPart struct {
	Key   string
	Label string
	Value uint64
	Share float64
}

var compositionDefinitions = []struct {
	Key   string
	Label string
}{
	{Key: "input", Label: "输入"},
	{Key: "output", Label: "输出"},
	{Key: "cacheRead", Label: "缓存读"},
	{Key: "cacheWrite", Label: "缓存写"},
}

func usageComposition(m metrics) []compositionPart {
	denominator := math.Max(float64(m.TotalTokens), 1)
	values := map[string]uint64{
		"input":      m.InputTokens,
		"output":     m.OutputTokens,
		"cacheRead":  m.CacheReadTokens,
		"cacheWrite": m.CacheWriteTokens,
	}
	parts := make([]compositionPart, 0, len(compositionDefinitions))
	for _, def := range compositionDefinitions {
		value := values[def.Key]
		parts = append(parts, compositionPart{
			Key:   def.Key,
			Label: def.Label,
			Value: value,
			Share: float64(value) / denominator,
		})
	}
	return parts
}

func niceCeil(value float64) float64 {
	if value <= 0 {
		return 1
	}
	exponent := math.Floor(math.Log10(value))
	base := math.Pow10(int(exponent))
	for _, multiplier := range []float64{1, 2, 5, 10} {
		if value <= multiplier*base {
			return multiplier * base
		}
	}
	return 10 * base
}

func hasAnyUsage(sources []normalizedSource) bool {
	for _, source := range sources {
		for _, point := range source.Points {
			if totalConsumedTokens(point.Usage) > 0 {
				return true
			}
		}
	}
	return false
}

type chartSeries struct {
	SourceApp session.SourceApp
	Label     string
	Color     string
	Values    []float64
}

func buildChartSeries(sources []normalizedSource, axis []string) []chartSeries {
	out := make([]chartSeries, 0, len(sources))
	for _, source := range sources {
		values := sourceSeries(source.Points, axis)
		total := 0.0
		for _, value := range values {
			total += value
		}
		if total <= 0 {
			continue
		}
		out = append(out, chartSeries{
			SourceApp: source.SourceApp,
			Label:     formatSourceAppName(source.SourceApp),
			Color:     sourceColor(source.SourceApp),
			Values:    values,
		})
	}
	return out
}

type legendRow struct {
	SourceApp session.SourceApp
	Label     string
	Color     string
	Total     float64
}

func chartLegend(series []chartSeries) []legendRow {
	rows := make([]legendRow, 0, len(series))
	for _, item := range series {
		total := 0.0
		for _, value := range item.Values {
			total += value
		}
		if total <= 0 {
			continue
		}
		rows = append(rows, legendRow{
			SourceApp: item.SourceApp,
			Label:     item.Label,
			Color:     item.Color,
			Total:     total,
		})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Total > rows[j].Total })
	return rows
}

type tooltipRow struct {
	SourceApp session.SourceApp
	Label     string
	Color     string
	Value     float64
}

func chartHoverRows(series []chartSeries, index int) []tooltipRow {
	rows := make([]tooltipRow, 0, len(series))
	for _, item := range series {
		if index < 0 || index >= len(item.Values) {
			continue
		}
		value := item.Values[index]
		if value <= 0 {
			continue
		}
		rows = append(rows, tooltipRow{
			SourceApp: item.SourceApp,
			Label:     item.Label,
			Color:     item.Color,
			Value:     value,
		})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Value > rows[j].Value })
	return rows
}

func tooltipRowsTotal(rows []tooltipRow) float64 {
	total := 0.0
	for _, row := range rows {
		total += row.Value
	}
	return total
}

type filterOption struct {
	Value string
	Label string
}

func sourceOptionsFromSummaries(summaries []sourceSummary) []filterOption {
	options := make([]filterOption, 1, len(summaries)+1)
	options[0] = filterOption{Value: AllSources, Label: "全部"}
	for _, item := range summaries {
		options = append(options, filterOption{
			Value: string(item.SourceApp),
			Label: fmt.Sprintf("%s · %d%%", formatSourceAppName(item.SourceApp), roundedPercent(item.Share)),
		})
	}
	return options
}

func modelOptionsFromSummaries(summaries []modelSummary) []filterOption {
	options := make([]filterOption, 1, len(summaries)+1)
	options[0] = filterOption{Value: AllModels, Label: "全部"}
	for _, item := range summaries {
		options = append(options, filterOption{
			Value: item.Model,
			Label: fmt.Sprintf("%s · %d%%", item.Model, roundedPercent(item.Share)),
		})
	}
	return options
}

func filterOptionContains(options []filterOption, value string) bool {
	for _, option := range options {
		if option.Value == value {
			return true
		}
	}
	return false
}

// filterFallback 处理已选项失效：来源消失回落「全部」并按 setSource 规则
// 清模型；模型消失只回落「全部」，不改来源。
func filterFallback(selectedSource, selectedModel string, sourceOptions, modelOptions []filterOption) (string, string) {
	if !filterOptionContains(sourceOptions, selectedSource) {
		selectedSource = AllSources
		selectedModel = AllModels
	}
	if !filterOptionContains(modelOptions, selectedModel) {
		selectedModel = AllModels
	}
	return selectedSource, selectedModel
}

func roundedPercent(share float64) int {
	return int(math.Round(share * 100))
}

func parseHourBucket(bucket string) (int, bool) {
	value, err := strconv.Atoi(strings.TrimSpace(bucket))
	if err != nil || value < 0 || value > 23 {
		return 0, false
	}
	return value, true
}
