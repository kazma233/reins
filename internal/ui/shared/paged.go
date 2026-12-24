package shared

// PagedResult mirrors the old createPagedList PagedResult contract.
type PagedResult[T any] struct {
	Items      []T
	NextOffset *int
	HasMore    bool
	TotalCount int
	HasTotal   bool
}

type PagedMode int

const (
	PagedReplace PagedMode = iota
	PagedAppend
)

// PagedRequest is one list request completion handle: only a completion whose
// request identity still matches the machine may write results or clear
// loading flags.
type PagedRequest[T any] struct {
	m        *PagedMachine[T]
	key      string
	keyValid bool
	Mode     PagedMode
	Offset   int
}

func (r *PagedRequest[T]) Complete(result PagedResult[T], err error) {
	m := r.m
	key, valid := m.CurrentRequestKey()
	if key != r.key || valid != r.keyValid {
		return
	}
	if err != nil {
		m.errorFn(err, r.Mode)
	} else {
		m.apply(result, r.Mode)
		m.nextOffset = result.NextOffset
		m.hasMore = result.HasMore
		m.resultKey = key
		m.resultKeyOK = valid
	}
	finalKey, finalValid := m.CurrentRequestKey()
	if finalKey == r.key && finalValid == r.keyValid {
		m.loading = false
		m.loadingMore = false
		m.notify()
	}
}

// PagedTakeover is a refresh-style takeover handle: loading/result bookkeeping
// stays in the machine while the caller supplies the refreshed data.
type PagedTakeover[T any] struct {
	m        *PagedMachine[T]
	key      string
	keyValid bool
}

// Key is the request key this takeover captured when it began.
func (t *PagedTakeover[T]) Key() string { return t.key }

func (t *PagedTakeover[T]) IsStale() bool {
	key, valid := t.m.CurrentRequestKey()
	return key != t.key || valid != t.keyValid
}

func (t *PagedTakeover[T]) Begin() {
	t.m.loading = true
	t.m.loadingMore = false
	t.m.notify()
}

func (t *PagedTakeover[T]) Commit(result PagedResult[T]) {
	key, valid := t.m.CurrentRequestKey()
	if !t.keyValid || key != t.key || valid != t.keyValid {
		return
	}
	t.m.apply(result, PagedReplace)
	t.m.nextOffset = result.NextOffset
	t.m.hasMore = result.HasMore
	t.m.resultKey = t.key
	t.m.resultKeyOK = t.keyValid
	t.m.notify()
}

func (t *PagedTakeover[T]) Settle() {
	key, valid := t.m.CurrentRequestKey()
	if key == t.key && valid == t.keyValid {
		t.m.loading = false
		t.m.notify()
	}
}

// PagedMachine is the shared paged-list state controller migrated from the
// old createPagedList.ts. It runs on the engine goroutine only; fetch stores
// a request handle whose Complete is called after a worker result posts back.
type PagedMachine[T any] struct {
	requestKey func() (string, bool)
	fetch      func(offset int, mode PagedMode, request *PagedRequest[T])
	apply      func(result PagedResult[T], mode PagedMode)
	errorFn    func(err error, mode PagedMode)
	isEmpty    func() bool
	notify     func()

	loading     bool
	loadingMore bool
	hasMore     bool
	nextOffset  *int
	resultKey   string
	resultKeyOK bool
	version     uint64
}

func NewPagedMachine[T any](
	requestKey func() (string, bool),
	fetch func(offset int, mode PagedMode, request *PagedRequest[T]),
	apply func(result PagedResult[T], mode PagedMode),
	onError func(err error, mode PagedMode),
	isEmpty func() bool,
	notify func(),
) *PagedMachine[T] {
	return &PagedMachine[T]{
		requestKey: requestKey,
		fetch:      fetch,
		apply:      apply,
		errorFn:    onError,
		isEmpty:    isEmpty,
		notify:     notify,
	}
}

func (m *PagedMachine[T]) CurrentRequestKey() (string, bool) {
	base, ok := m.requestKey()
	if !ok {
		return "", false
	}
	return base + "::" + formatPagedVersion(m.version), true
}

func formatPagedVersion(v uint64) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}

func (m *PagedMachine[T]) Loading() bool     { return m.loading }
func (m *PagedMachine[T]) LoadingMore() bool { return m.loadingMore }
func (m *PagedMachine[T]) HasMore() bool     { return m.hasMore }

func (m *PagedMachine[T]) NextOffset() (int, bool) {
	if m.nextOffset == nil {
		return 0, false
	}
	return *m.nextOffset, true
}

func (m *PagedMachine[T]) ResultKey() (string, bool) { return m.resultKey, m.resultKeyOK }

func (m *PagedMachine[T]) CanLoadMore() bool {
	return m.nextOffset != nil && m.hasMore && !m.loading && !m.loadingMore
}

func (m *PagedMachine[T]) run(mode PagedMode, offset int) *PagedRequest[T] {
	key, valid := m.CurrentRequestKey()
	if !valid {
		return nil
	}
	if mode == PagedReplace {
		m.loading = true
		m.loadingMore = false
	} else {
		m.loadingMore = true
	}
	m.notify()
	req := &PagedRequest[T]{m: m, key: key, keyValid: valid, Mode: mode, Offset: offset}
	m.fetch(offset, mode, req)
	return req
}

func (m *PagedMachine[T]) Replace() *PagedRequest[T] {
	m.version++
	return m.run(PagedReplace, 0)
}

func (m *PagedMachine[T]) Prime() {
	zero := 0
	m.nextOffset = &zero
	m.hasMore = true
	m.notify()
}

func (m *PagedMachine[T]) LoadMore() *PagedRequest[T] {
	if !m.CanLoadMore() {
		return nil
	}
	offset := 0
	if m.nextOffset != nil {
		offset = *m.nextOffset
	}
	initialLoad := offset == 0 && m.isEmpty != nil && m.isEmpty()
	mode := PagedAppend
	if initialLoad {
		mode = PagedReplace
	}
	return m.run(mode, offset)
}

func (m *PagedMachine[T]) Reset() {
	m.version++
	m.loading = false
	m.loadingMore = false
	m.nextOffset = nil
	m.hasMore = false
	m.notify()
}

func (m *PagedMachine[T]) Invalidate() {
	m.version++
}

func (m *PagedMachine[T]) Takeover() *PagedTakeover[T] {
	m.Invalidate()
	key, valid := m.CurrentRequestKey()
	return &PagedTakeover[T]{m: m, key: key, keyValid: valid}
}
