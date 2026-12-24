package sessions

import (
	"errors"
	"testing"
)

func TestTimelineLoaderRules(t *testing.T) {
	t.Run("null key no-ops", func(t *testing.T) {
		key := ""
		calls := 0
		loader := newTimelineLoader[int](func() (string, bool) { return key, key != "" }, "加载失败。", nil)
		loader.load(func(string, *timelineRequest[int]) { calls++ })
		if calls != 0 || loader.loading || len(loader.items) != 0 {
			t.Fatalf("calls=%d loading=%v items=%v", calls, loader.loading, loader.items)
		}
	})

	t.Run("concurrency guard drops second load", func(t *testing.T) {
		calls := 0
		var pending *timelineRequest[int]
		loader := newTimelineLoader[int](func() (string, bool) { return "k", true }, "加载失败。", nil)
		loader.load(func(_ string, req *timelineRequest[int]) { calls++; pending = req })
		loader.load(func(_ string, req *timelineRequest[int]) { calls++ })
		if calls != 1 || !loader.loading {
			t.Fatalf("calls=%d loading=%v", calls, loader.loading)
		}
		pending.Complete([]int{1}, nil)
		if loader.loading || len(loader.items) != 1 || loader.items[0] != 1 {
			t.Fatalf("after complete loading=%v items=%v", loader.loading, loader.items)
		}
	})

	t.Run("identity change drops result and keeps loading until reset", func(t *testing.T) {
		key := "codex:a"
		var pending *timelineRequest[int]
		loader := newTimelineLoader[int](func() (string, bool) { return key, key != "" }, "加载失败。", nil)
		loader.load(func(_ string, req *timelineRequest[int]) { pending = req })
		key = "claude_code:b"
		pending.Complete([]int{1, 2}, nil)
		if len(loader.items) != 0 || !loader.loading || loader.err != "" {
			t.Fatalf("after identity change items=%v loading=%v err=%q", loader.items, loader.loading, loader.err)
		}
	})

	t.Run("errors only recorded when identity matches", func(t *testing.T) {
		key := "codex:a"
		var pending *timelineRequest[int]
		loader := newTimelineLoader[int](func() (string, bool) { return key, key != "" }, "加载时间线失败。", nil)
		loader.load(func(_ string, req *timelineRequest[int]) { pending = req })
		key = "claude_code:b"
		pending.Complete(nil, errors.New("boom"))
		if loader.err != "" {
			t.Fatalf("stale error recorded: %q", loader.err)
		}
		steady := newTimelineLoader[int](func() (string, bool) { return "k", true }, "加载时间线失败。", nil)
		var steadyReq *timelineRequest[int]
		steady.load(func(_ string, req *timelineRequest[int]) { steadyReq = req })
		steadyReq.Complete(nil, errors.New("boom"))
		if steady.err != "boom" || steady.loading {
			t.Fatalf("error=%q loading=%v", steady.err, steady.loading)
		}
		fallback := newTimelineLoader[int](func() (string, bool) { return "k", true }, "加载时间线失败。", nil)
		var fallbackReq *timelineRequest[int]
		fallback.load(func(_ string, req *timelineRequest[int]) { fallbackReq = req })
		fallbackReq.Complete(nil, errors.New(" "))
		if fallback.err != "加载时间线失败。" {
			t.Fatalf("fallback = %q", fallback.err)
		}
	})

	t.Run("reset clears items loading and error", func(t *testing.T) {
		var pending *timelineRequest[int]
		loader := newTimelineLoader[int](func() (string, bool) { return "k", true }, "失败。", nil)
		loader.load(func(_ string, req *timelineRequest[int]) { pending = req })
		pending.Complete([]int{1}, nil)
		loader.load(func(_ string, req *timelineRequest[int]) { pending = req })
		loader.reset()
		if len(loader.items) != 0 || loader.loading || loader.err != "" {
			t.Fatalf("reset state = %+v", loader)
		}
		// Late response from the pre-reset load is stale.
		pending.Complete([]int{9}, nil)
		if len(loader.items) != 0 || loader.loading {
			t.Fatalf("late response after reset = %+v", loader)
		}
	})
}
