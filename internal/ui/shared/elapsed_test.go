package shared

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestLoadElapsedControllerRules(t *testing.T) {
	var elapsed *LoadElapsed
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		elapsed = NewLoadElapsed(cx)
		return core.Text{TestID: "elapsed", ContentFunc: func() string { return elapsed.Text.Get() }}
	})
	read := func() string { return app.Find("id:elapsed").Text }
	if got := read(); got != "0.0s" {
		t.Fatalf("initial = %q", got)
	}
	app.Post(func() { elapsed.SetActive(true) })
	app.Settle()
	app.Advance(100 * time.Millisecond)
	if got := read(); got != "0.1s" {
		t.Fatalf("after 100ms = %q", got)
	}
	app.Advance(100 * time.Millisecond)
	if got := read(); got != "0.2s" {
		t.Fatalf("after 200ms = %q", got)
	}
	app.Advance(100 * time.Millisecond)
	if got := read(); got != "0.3s" {
		t.Fatalf("after 300ms = %q", got)
	}
	if got := elapsed.Seconds.Get(); got < 0.299 || got > 0.301 {
		t.Fatalf("seconds at 300ms = %v", got)
	}
	app.Post(func() { elapsed.SetActive(false) })
	app.Settle()
	app.Advance(500 * time.Millisecond)
	if got := read(); got != "0.3s" {
		t.Fatalf("stopped reading = %q, want frozen 0.3s", got)
	}
	app.Post(func() { elapsed.SetActive(true) })
	app.Settle()
	if got := read(); got != "0.0s" {
		t.Fatalf("restart = %q", got)
	}
	app.Advance(100 * time.Millisecond)
	if got := read(); got != "0.1s" {
		t.Fatalf("restart after 100ms = %q", got)
	}
	// Start/Finish are the usage-page aliases for the same controller.
	app.Post(func() { elapsed.Finish(); elapsed.Start() })
	app.Settle()
	if got := read(); got != "0.0s" {
		t.Fatalf("start alias = %q", got)
	}
	app.Advance(100 * time.Millisecond)
	app.Post(func() { elapsed.Finish() })
	app.Settle()
	if got := read(); got != "0.1s" {
		t.Fatalf("finish alias froze %q, want 0.1s", got)
	}
}

func TestDebouncerResetsAndCancels(t *testing.T) {
	var fired []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		d := NewDebouncer(cx, 200*time.Millisecond)
		cx.OnKey("a", func() { d.Schedule(func() { fired = append(fired, "first") }) })
		cx.OnKey("b", func() { d.Schedule(func() { fired = append(fired, "second") }) })
		cx.OnKey("c", func() { d.Cancel() })
		return core.Text{Content: "debounce"}
	})
	app.Key("a")
	app.Advance(100 * time.Millisecond)
	app.Key("b")
	app.Advance(150 * time.Millisecond)
	if len(fired) != 0 {
		t.Fatalf("debounce fired early: %v", fired)
	}
	app.Advance(100 * time.Millisecond)
	if len(fired) != 1 || fired[0] != "second" {
		t.Fatalf("debounce fired %v, want [second]", fired)
	}
	app.Key("a")
	app.Advance(100 * time.Millisecond)
	app.Key("c")
	app.Advance(200 * time.Millisecond)
	if len(fired) != 1 {
		t.Fatalf("cancelled debounce fired: %v", fired)
	}
}
