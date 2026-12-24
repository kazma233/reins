package sessions

import "reins/internal/ui/shared"

type timelineRequest[T any] struct {
	loader *timelineLoader[T]
	key    string
	seq    uint64
}

func (r *timelineRequest[T]) Complete(items []T, err error) {
	l := r.loader
	if l.seq != r.seq {
		return
	}
	currentKey, ok := l.requestKey()
	if !ok || currentKey != r.key {
		return
	}
	if err != nil {
		l.err = shared.ExtractErrorMessage(err, l.failureText)
	} else {
		if items == nil {
			items = []T{}
		}
		l.items = items
	}
	l.loading = false
	if l.onChange != nil {
		l.onChange()
	}
}

// timelineLoader 对齐 createTimelineLoader：按当前详情身份一次性全量拉取时间线；
// 空 key 或在途时 no-op，过期响应不落盘，reset 清空。
type timelineLoader[T any] struct {
	requestKey  func() (string, bool)
	failureText string
	onChange    func()

	items   []T
	loading bool
	err     string
	seq     uint64
}

func newTimelineLoader[T any](requestKey func() (string, bool), failureText string, onChange func()) *timelineLoader[T] {
	return &timelineLoader[T]{
		requestKey:  requestKey,
		failureText: failureText,
		onChange:    onChange,
		items:       []T{},
	}
}

func (l *timelineLoader[T]) load(fetch func(key string, request *timelineRequest[T])) {
	key, ok := l.requestKey()
	if !ok || l.loading {
		return
	}
	l.loading = true
	l.err = ""
	l.seq++
	seq := l.seq
	if l.onChange != nil {
		l.onChange()
	}
	request := &timelineRequest[T]{loader: l, key: key, seq: seq}
	fetch(key, request)
}

func (l *timelineLoader[T]) reset() {
	l.seq++
	l.items = []T{}
	l.loading = false
	l.err = ""
	if l.onChange != nil {
		l.onChange()
	}
}
