package shared

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// TokenUsage mirrors the four token buckets both session and usage display.
type TokenUsage struct {
	InputTokens      uint64
	OutputTokens     uint64
	CacheReadTokens  uint64
	CacheWriteTokens uint64
}

func (u TokenUsage) Total() uint64 {
	return u.InputTokens + u.OutputTokens + u.CacheReadTokens + u.CacheWriteTokens
}

func TotalConsumedTokens(u TokenUsage) uint64 { return u.Total() }

// CacheHitRate returns cacheRead / (input + cacheRead), invalid when the
// prompt side is zero.
func CacheHitRate(u TokenUsage) (float64, bool) {
	prompt := u.InputTokens + u.CacheReadTokens
	if prompt == 0 {
		return 0, false
	}
	return float64(u.CacheReadTokens) / float64(prompt), true
}

// FormatCacheHitRate floors to one decimal instead of rounding so 99.6%
// never reads as a false 100%. Exact 1 stays 100%.
func FormatCacheHitRate(rate float64, valid bool) string {
	if !valid {
		return "—"
	}
	if rate == 1 {
		return "100%"
	}
	percent := math.Floor(rate*1000) / 10
	if percent == math.Trunc(percent) {
		return strconv.FormatInt(int64(percent), 10) + "%"
	}
	return strconv.FormatFloat(percent, 'f', 1, 64) + "%"
}

func FormatSessionUsage(u TokenUsage) string {
	rate, ok := CacheHitRate(u)
	return fmt.Sprintf("⛁ %s (%s)", FormatTokenCount(float64(u.Total())), FormatCacheHitRate(rate, ok))
}

// FormatTokenCount uses k/M abbreviations for compact chips.
func FormatTokenCount(count float64) string {
	if math.Abs(count) >= 1_000_000 {
		return fmt.Sprintf("%.1fM", count/1_000_000)
	}
	if math.Abs(count) >= 1_000 {
		return fmt.Sprintf("%.1fk", count/1_000)
	}
	return strconv.FormatFloat(count, 'f', -1, 64)
}

func FormatTokenCountUint(count uint64) string {
	return FormatTokenCount(float64(count))
}

// FormatIntWithCommas renders exact counts with zh-CN thousands separators.
func FormatIntWithCommas(value uint64) string {
	s := strconv.FormatUint(value, 10)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	first := len(s) % 3
	if first == 0 {
		first = 3
	}
	b.WriteString(s[:first])
	for i := first; i < len(s); i += 3 {
		b.WriteByte(',')
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// FormatTimestamp mirrors zh-CN medium date + short time; zero or nil is
// "未知".
func FormatTimestamp(ms *int64) string {
	if ms == nil || *ms == 0 {
		return "未知"
	}
	return FormatTimestampValue(*ms)
}

func FormatTimestampValue(ms int64) string {
	t := time.UnixMilli(ms).Local()
	return fmt.Sprintf("%d年%d月%d日 %02d:%02d", t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute())
}
