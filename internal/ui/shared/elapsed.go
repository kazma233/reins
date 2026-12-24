package shared

import (
	"fmt"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

const loadElapsedTick = 100 * time.Millisecond

func FormatElapsedSeconds(seconds float64) string {
	return fmt.Sprintf("%.1fs", seconds)
}

// LoadElapsed is the shared loading elapsed controller: inactive -> active
// resets to 0 and ticks every 100ms; active -> inactive freezes the final
// reading for display; scope disposal stops its timer.
type LoadElapsed struct {
	cx      *core.Scope
	Text    *core.Signal[string]
	Seconds *core.Signal[float64]
	active  bool
	started time.Time
	stop    func() bool
}

func NewLoadElapsed(cx *core.Scope) *LoadElapsed {
	return &LoadElapsed{
		cx:      cx,
		Text:    core.NewSignal(cx, FormatElapsedSeconds(0)),
		Seconds: core.NewSignal(cx, 0.0),
	}
}

func (e *LoadElapsed) Active() bool { return e.active }

func (e *LoadElapsed) SetActive(active bool) {
	if e.active == active {
		return
	}
	if active {
		e.cancel()
		e.active = true
		e.started = e.cx.Now()
		e.Seconds.Set(0)
		e.Text.Set(FormatElapsedSeconds(0))
		e.schedule()
		return
	}
	e.cancel()
	seconds := e.Seconds.GetUntracked()
	if !e.started.IsZero() {
		seconds = e.cx.Now().Sub(e.started).Seconds()
		e.started = time.Time{}
	}
	e.active = false
	e.Seconds.Set(seconds)
	e.Text.Set(FormatElapsedSeconds(seconds))
}

func (e *LoadElapsed) Start()  { e.SetActive(true) }
func (e *LoadElapsed) Finish() { e.SetActive(false) }

func (e *LoadElapsed) cancel() {
	if e.stop != nil {
		e.stop()
		e.stop = nil
	}
}

func (e *LoadElapsed) schedule() {
	e.cx.Run(func() {
		e.stop = e.cx.AfterFunc(loadElapsedTick, func() {
			e.stop = nil
			if !e.active {
				return
			}
			seconds := e.cx.Now().Sub(e.started).Seconds()
			e.Seconds.Set(seconds)
			e.Text.Set(FormatElapsedSeconds(seconds))
			e.schedule()
		})
	})
}

// Debouncer resets its timer on each Schedule; the timer lives on the passed
// scope so a mode switch does not interrupt pending debounce work.
type Debouncer struct {
	cx    *core.Scope
	delay time.Duration
	stop  func() bool
}

func NewDebouncer(cx *core.Scope, delay time.Duration) *Debouncer {
	return &Debouncer{cx: cx, delay: delay}
}

func (d *Debouncer) Schedule(fn func()) {
	d.Cancel()
	d.cx.Run(func() {
		d.stop = d.cx.AfterFunc(d.delay, func() {
			d.stop = nil
			fn()
		})
	})
}

func (d *Debouncer) Cancel() {
	if d.stop != nil {
		d.stop()
		d.stop = nil
	}
}
