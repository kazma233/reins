package shared

import (
	"github.com/nsgo-dev/nsgo/core"
)

// RunWorker starts work off the engine goroutine and delivers its error back
// on the engine through cx.Post. Callers must snapshot signal values with
// GetUntracked on the engine goroutine before calling it; work must never
// read or write signals, memos, scopes or refs.
func RunWorker(cx *core.Scope, work func() error, done func(error)) {
	go func() {
		err := work()
		cx.Post(func() {
			done(err)
		})
	}()
}

// RunWorkerValue is RunWorker for a value and error result.
func RunWorkerValue[T any](cx *core.Scope, work func() (T, error), done func(T, error)) {
	go func() {
		v, err := work()
		cx.Post(func() {
			done(v, err)
		})
	}()
}

// Guard is a latest-wins counter used on the engine goroutine only.
type Guard struct{ seq uint64 }

func (g *Guard) Next() uint64       { g.seq++; return g.seq }
func (g *Guard) Current() uint64    { return g.seq }
func (g *Guard) Invalidate()        { g.seq++ }
func (g *Guard) Is(seq uint64) bool { return g.seq == seq }

// LatestWins is the shared single-flight latest-wins fetch controller: it
// owns the loading and error state, drops stale responses by request token,
// and additionally drops a latest response whose optional isCurrent check is
// false (e.g. identity changed) while still clearing loading for that token.
type LatestWins[T any] struct {
	guard    Guard
	loading  bool
	errMsg   string
	onChange func()
}

func NewLatestWins[T any](onChange func()) *LatestWins[T] {
	return &LatestWins[T]{onChange: onChange}
}

func (l *LatestWins[T]) Loading() bool { return l.loading }
func (l *LatestWins[T]) Error() string { return l.errMsg }

func (l *LatestWins[T]) notify() {
	if l.onChange != nil {
		l.onChange()
	}
}

func (l *LatestWins[T]) Run(
	cx *core.Scope,
	fetch func() (T, error),
	apply func(T),
	failureText string,
	isCurrent func() bool,
	onFailed func(string),
) {
	seq := l.guard.Next()
	l.loading = true
	l.errMsg = ""
	l.notify()
	RunWorkerValue(cx, fetch, func(value T, err error) {
		if !l.guard.Is(seq) {
			// A newer request owns loading and error state.
			return
		}
		current := isCurrent == nil || isCurrent()
		if err != nil {
			if current {
				l.errMsg = ExtractErrorMessage(err, failureText)
				if onFailed != nil {
					onFailed(l.errMsg)
				}
			}
			l.loading = false
			l.notify()
			return
		}
		if current {
			apply(value)
		}
		l.loading = false
		l.notify()
	})
}

// Invalidate discards any in-flight request and resets loading/error now.
func (l *LatestWins[T]) Invalidate() {
	l.guard.Invalidate()
	l.loading = false
	l.errMsg = ""
	l.notify()
}
