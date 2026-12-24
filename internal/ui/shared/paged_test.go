package shared

import (
	"errors"
	"sync"
	"testing"
)

func intPtrValue(v int) *int { return &v }

func testPage(items []int, nextOffset *int, total int) PagedResult[int] {
	hasMore := nextOffset != nil
	if total == 0 {
		total = len(items)
	}
	return PagedResult[int]{
		Items: items, NextOffset: nextOffset, HasMore: hasMore, TotalCount: total, HasTotal: true,
	}
}

type pagedHarness struct {
	mu       sync.Mutex
	fetches  []pagedFetch
	machine  *PagedMachine[int]
	applied  []pagedApplied
	errors   []pagedError
	key      string
	keyValid bool
	empty    bool
}

type pagedFetch struct {
	offset int
	mode   PagedMode
	req    *PagedRequest[int]
}

type pagedApplied struct {
	ids  []int
	mode PagedMode
}

type pagedError struct {
	message string
	mode    PagedMode
}

func newPagedTestHarness() *pagedHarness {
	h := &pagedHarness{key: "source-a", keyValid: true, empty: true}
	h.machine = NewPagedMachine(
		func() (string, bool) { return h.key, h.keyValid },
		func(offset int, mode PagedMode, req *PagedRequest[int]) {
			h.mu.Lock()
			h.fetches = append(h.fetches, pagedFetch{offset: offset, mode: mode, req: req})
			h.mu.Unlock()
		},
		func(result PagedResult[int], mode PagedMode) {
			h.mu.Lock()
			h.applied = append(h.applied, pagedApplied{ids: append([]int{}, result.Items...), mode: mode})
			h.mu.Unlock()
		},
		func(err error, mode PagedMode) {
			h.mu.Lock()
			h.errors = append(h.errors, pagedError{message: err.Error(), mode: mode})
			h.mu.Unlock()
		},
		func() bool { return h.empty },
		func() {},
	)
	return h
}

func (h *pagedHarness) lastFetch() pagedFetch {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.fetches[len(h.fetches)-1]
}

func (h *pagedHarness) fetchCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.fetches)
}

func (h *pagedHarness) appliedList() []pagedApplied {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]pagedApplied{}, h.applied...)
}

func (h *pagedHarness) errorList() []pagedError {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]pagedError{}, h.errors...)
}

func TestPagedListControllerRules(t *testing.T) {
	t.Run("gates loadMore before ready or without more", func(t *testing.T) {
		h := newPagedTestHarness()
		if h.machine.LoadMore() != nil || h.fetchCount() != 0 || h.machine.CanLoadMore() {
			t.Fatal("unready machine should not load more")
		}
	})

	t.Run("loading blocks append", func(t *testing.T) {
		h := newPagedTestHarness()
		h.machine.Prime()
		if req := h.machine.LoadMore(); req == nil {
			t.Fatal("prime should make loadMore runnable")
		}
		if !h.machine.Loading() {
			t.Fatal("loading should be true")
		}
		if h.machine.CanLoadMore() {
			t.Fatal("loading should block canLoadMore")
		}
		if h.machine.LoadMore() != nil || h.fetchCount() != 1 {
			t.Fatalf("second loadMore while loading should no-op, fetch=%d", h.fetchCount())
		}
		req := h.lastFetch()
		if req.offset != 0 || req.mode != PagedReplace {
			t.Fatalf("prime loadMore = %+v", req)
		}
	})

	t.Run("null requestKey blocks loading", func(t *testing.T) {
		h := newPagedTestHarness()
		h.machine.Prime()
		h.keyValid = false
		if h.machine.LoadMore() != nil || h.fetchCount() != 0 {
			t.Fatal("invalid key should block loadMore")
		}
	})

	t.Run("prime first loadMore replaces empty data", func(t *testing.T) {
		h := newPagedTestHarness()
		h.machine.Prime()
		req := h.machine.LoadMore()
		req.Complete(testPage([]int{1}, intPtrValue(1), 2), nil)
		if len(h.appliedList()) != 1 || h.appliedList()[0].mode != PagedReplace {
			t.Fatalf("applied = %+v", h.appliedList())
		}
		if h.machine.Loading() || !h.machine.HasMore() {
			t.Fatalf("machine = %+v", h.machine)
		}
		if off, ok := h.machine.NextOffset(); !ok || off != 1 || !h.machine.CanLoadMore() {
			t.Fatalf("machine offset = %d,%v", off, ok)
		}
	})

	t.Run("append advances offset and clears hasMore", func(t *testing.T) {
		h := newPagedTestHarness()
		h.machine.Prime()
		h.machine.LoadMore().Complete(testPage([]int{1}, intPtrValue(1), 3), nil)
		h.empty = false
		req := h.machine.LoadMore()
		if req == nil {
			t.Fatal("append request nil")
		}
		fetch := h.lastFetch()
		if fetch.offset != 1 || fetch.mode != PagedAppend {
			t.Fatalf("append fetch = %+v", fetch)
		}
		req.Complete(testPage([]int{2, 3}, nil, 3), nil)
		applied := h.appliedList()
		if len(applied) != 2 || applied[1].mode != PagedAppend || len(applied[1].ids) != 2 {
			t.Fatalf("applied = %+v", applied)
		}
		if h.machine.HasMore() || h.machine.CanLoadMore() || h.machine.LoadingMore() || h.machine.Loading() {
			t.Fatalf("machine after done = %+v", h.machine)
		}
	})

	t.Run("replace forces replace mode and updates resultKey", func(t *testing.T) {
		h := newPagedTestHarness()
		h.machine.Replace().Complete(testPage([]int{9}, nil, 1), nil)
		applied := h.appliedList()
		if len(applied) != 1 || applied[0].mode != PagedReplace || h.lastFetch().offset != 0 {
			t.Fatalf("replace = %+v fetch=%+v", applied, h.lastFetch())
		}
		if key, ok := h.machine.ResultKey(); key != "source-a::1" || !ok {
			t.Fatalf("resultKey = %q,%v", key, ok)
		}
	})

	t.Run("without isEmpty loadMore always appends", func(t *testing.T) {
		h := &pagedHarness{key: "k", keyValid: true, empty: true}
		applied := []PagedMode{}
		fetches := []pagedFetch{}
		m := NewPagedMachine(
			func() (string, bool) { return h.key, h.keyValid },
			func(offset int, mode PagedMode, req *PagedRequest[int]) {
				fetches = append(fetches, pagedFetch{offset: offset, mode: mode, req: req})
			},
			func(_ PagedResult[int], mode PagedMode) { applied = append(applied, mode) },
			func(error, PagedMode) {},
			nil,
			func() {},
		)
		m.Prime()
		req := m.LoadMore()
		req.Complete(testPage([]int{1}, nil, 1), nil)
		if len(fetches) != 1 || fetches[0].offset != 0 || fetches[0].mode != PagedAppend || len(applied) != 1 || applied[0] != PagedAppend {
			t.Fatalf("fetch=%+v applied=%v", fetches, applied)
		}
	})

	t.Run("replace invalidates in-flight append", func(t *testing.T) {
		h := newPagedTestHarness()
		h.machine.Prime()
		h.machine.LoadMore().Complete(testPage([]int{1}, intPtrValue(1), 3), nil)
		h.empty = false
		appendReq := h.machine.LoadMore()
		if !h.machine.LoadingMore() {
			t.Fatal("append should set loadingMore")
		}
		replaceReq := h.machine.Replace()
		if !h.machine.Loading() || h.machine.LoadingMore() {
			t.Fatalf("replace flags loading=%v loadingMore=%v", h.machine.Loading(), h.machine.LoadingMore())
		}
		appendReq.Complete(testPage([]int{2}, intPtrValue(2), 3), nil)
		for _, entry := range h.appliedList() {
			for _, id := range entry.ids {
				if id == 2 {
					t.Fatal("stale append applied")
				}
			}
		}
		if !h.machine.Loading() {
			t.Fatal("stale append cleared loading")
		}
		replaceReq.Complete(testPage([]int{9}, nil, 1), nil)
		applied := h.appliedList()
		if applied[len(applied)-1].ids[0] != 9 || h.machine.Loading() {
			t.Fatalf("replace result = %+v loading=%v", applied, h.machine.Loading())
		}
	})

	t.Run("reset invalidates in-flight and clears ready state", func(t *testing.T) {
		h := newPagedTestHarness()
		h.machine.Prime()
		req := h.machine.LoadMore()
		h.machine.Reset()
		if _, ok := h.machine.NextOffset(); h.machine.Loading() || h.machine.LoadingMore() || ok || h.machine.HasMore() {
			t.Fatalf("reset state = %+v", h.machine)
		}
		req.Complete(testPage([]int{1}, intPtrValue(1), 1), nil)
		if len(h.appliedList()) != 0 {
			t.Fatalf("reset should discard result: %+v", h.appliedList())
		}
	})

	t.Run("invalidate changes request key for stale checks", func(t *testing.T) {
		h := newPagedTestHarness()
		h.machine.Invalidate()
		first, _ := h.machine.CurrentRequestKey()
		h.machine.Invalidate()
		second, _ := h.machine.CurrentRequestKey()
		if first == second {
			t.Fatalf("invalidate did not change key: %q", first)
		}
	})

	t.Run("errors split by mode and clear loading", func(t *testing.T) {
		h := newPagedTestHarness()
		h.machine.Prime()
		req := h.machine.LoadMore()
		req.Complete(PagedResult[int]{}, errors.New("boom-1"))
		if errs := h.errorList(); len(errs) != 1 || errs[0] != (pagedError{"boom-1", PagedReplace}) || h.machine.Loading() {
			t.Fatalf("errors=%+v loading=%v", errs, h.machine.Loading())
		}
		h.machine.Replace().Complete(testPage([]int{1}, intPtrValue(1), 2), nil)
		h.empty = false
		req = h.machine.LoadMore()
		req.Complete(PagedResult[int]{}, errors.New("boom-2"))
		errs := h.errorList()
		if len(errs) != 2 || errs[1] != (pagedError{"boom-2", PagedAppend}) || h.machine.LoadingMore() {
			t.Fatalf("errors=%+v loadingMore=%v", errs, h.machine.LoadingMore())
		}
	})

	t.Run("stale errors never call onError", func(t *testing.T) {
		h := newPagedTestHarness()
		h.machine.Prime()
		req := h.machine.LoadMore()
		h.machine.Replace()
		req.Complete(PagedResult[int]{}, errors.New("stale"))
		if len(h.errorList()) != 0 {
			t.Fatalf("stale error reported: %+v", h.errorList())
		}
	})

	t.Run("takeover begin commit and settle bookkeeping", func(t *testing.T) {
		h := newPagedTestHarness()
		h.machine.Prime()
		h.machine.LoadMore().Complete(testPage([]int{1}, intPtrValue(1), 2), nil)
		request := h.machine.Takeover()
		if request.IsStale() {
			t.Fatal("fresh takeover should not be stale")
		}
		request.Begin()
		if !h.machine.Loading() || h.machine.LoadingMore() {
			t.Fatal("begin flags wrong")
		}
		request.Commit(testPage([]int{9}, nil, 1))
		applied := h.appliedList()
		if applied[len(applied)-1].ids[0] != 9 || applied[len(applied)-1].mode != PagedReplace {
			t.Fatalf("commit applied = %+v", applied)
		}
		if _, ok := h.machine.NextOffset(); ok || h.machine.HasMore() || h.machine.CanLoadMore() {
			t.Fatalf("commit bookkeeping = %+v", h.machine)
		}
		if key, _ := h.machine.ResultKey(); key != request.Key() {
			t.Fatalf("commit resultKey = %q, want %q", key, request.Key())
		}
		request.Settle()
		if h.machine.Loading() {
			t.Fatal("settle should clear loading")
		}
	})

	t.Run("stale takeover commit and settle are no-ops", func(t *testing.T) {
		h := newPagedTestHarness()
		request := h.machine.Takeover()
		h.machine.Replace()
		request.Begin()
		if !h.machine.Loading() {
			t.Fatal("begin sets loading even for stale takeover")
		}
		request.Commit(testPage([]int{7}, intPtrValue(5), 7))
		for _, entry := range h.appliedList() {
			if len(entry.ids) > 0 && entry.ids[0] == 7 {
				t.Fatal("stale commit applied")
			}
		}
		if key, _ := h.machine.ResultKey(); key == request.Key() {
			t.Fatal("stale commit changed resultKey")
		}
		request.Settle()
		if !h.machine.Loading() {
			t.Fatal("stale settle cleared newer loading")
		}
	})

	t.Run("takeover with null request key skips commit", func(t *testing.T) {
		h := newPagedTestHarness()
		h.keyValid = false
		request := h.machine.Takeover()
		request.Begin()
		request.Commit(testPage([]int{7}, nil, 1))
		if len(h.appliedList()) != 0 {
			t.Fatal("null-key commit should skip apply")
		}
		request.Settle()
		if h.machine.Loading() {
			t.Fatal("null-key settle should clear loading")
		}
	})
}
