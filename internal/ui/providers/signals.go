package providers

import (
	"github.com/nsgo-dev/nsgo/core"
)

func newSliceSignal[T any](cx *core.Scope, value []T) *core.Signal[[]T] {
	return core.NewSignalFunc(cx, value, nil)
}

func newMapSignal[K comparable, V any](cx *core.Scope, value map[K]V) *core.Signal[map[K]V] {
	return core.NewSignalFunc(cx, value, nil)
}
