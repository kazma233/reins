package shared

import (
	"testing"
)

func TestFormatTokenCount(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1.0k"},
		{1500, "1.5k"},
		{999999, "1000.0k"},
		{1000000, "1.0M"},
		{1400000, "1.4M"},
		{-1500, "-1.5k"},
	}
	for _, tc := range cases {
		if got := FormatTokenCount(tc.in); got != tc.want {
			t.Errorf("FormatTokenCount(%v)=%q want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatCacheHitRate(t *testing.T) {
	if got := FormatCacheHitRate(0, false); got != "—" {
		t.Fatalf("invalid rate = %q", got)
	}
	if got := FormatCacheHitRate(1, true); got != "100%" {
		t.Fatalf("exact 1 = %q", got)
	}
	cases := []struct {
		rate float64
		want string
	}{
		{0, "0%"},
		{0.456, "45.6%"},
		{0.5, "50%"},
		{0.996, "99.6%"},
		{0.9999, "99.9%"},
	}
	for _, tc := range cases {
		if got := FormatCacheHitRate(tc.rate, true); got != tc.want {
			t.Errorf("FormatCacheHitRate(%v)=%q want %q", tc.rate, got, tc.want)
		}
	}
}

func TestTokenUsageCompositionAndCacheRate(t *testing.T) {
	u := TokenUsage{InputTokens: 600, OutputTokens: 200, CacheReadTokens: 400, CacheWriteTokens: 100}
	if got := u.Total(); got != 1300 {
		t.Fatalf("total=%d want 1300", got)
	}
	rate, ok := CacheHitRate(u)
	if !ok || rate != 0.4 {
		t.Fatalf("rate=%v ok=%v", rate, ok)
	}
	if got := FormatSessionUsage(u); got != "⛁ 1.3k (40%)" {
		t.Fatalf("usage text=%q", got)
	}
	if _, ok := CacheHitRate(TokenUsage{OutputTokens: 3}); ok {
		t.Fatalf("prompt 0 must be invalid")
	}
	if got := FormatSessionUsage(TokenUsage{InputTokens: 1200}); got != "⛁ 1.2k (0%)" {
		t.Fatalf("zero cache read=%q", got)
	}
}

func TestFormatIntWithCommas(t *testing.T) {
	cases := map[uint64]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567"}
	for in, want := range cases {
		if got := FormatIntWithCommas(in); got != want {
			t.Errorf("FormatIntWithCommas(%d)=%q want %q", in, got, want)
		}
	}
}

func TestFormatTimestampUnknownAndLocal(t *testing.T) {
	if got := FormatTimestamp(nil); got != "未知" {
		t.Fatalf("nil timestamp=%q", got)
	}
	zero := int64(0)
	if got := FormatTimestamp(&zero); got != "未知" {
		t.Fatalf("zero timestamp=%q", got)
	}
	ms := int64(1788734400000)
	if got := FormatTimestamp(&ms); got == "未知" || got == "" {
		t.Fatalf("expected local formatted timestamp, got %q", got)
	}
}

func TestExtractErrorMessageFallback(t *testing.T) {
	if got := ExtractErrorMessage(nil, "兜底"); got != "兜底" {
		t.Fatalf("nil = %q", got)
	}
	if got := ExtractErrorMessage(errString("失败"), "兜底"); got != "失败" {
		t.Fatalf("error = %q", got)
	}
	if got := ExtractErrorMessageValue("  boom  ", "兜底"); got != "boom" {
		t.Fatalf("string = %q", got)
	}
	if got := ExtractErrorMessageValue("", "兜底"); got != "兜底" {
		t.Fatalf("empty = %q", got)
	}
	if got := ExtractErrorMessageValue(map[string]any{"message": "m"}, "兜底"); got != "m" {
		t.Fatalf("object message = %q", got)
	}
}

type errString string

func (e errString) Error() string { return string(e) }
