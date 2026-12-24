package shared

import (
	"errors"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestGuardLatestWinsSequence(t *testing.T) {
	var g Guard
	a := g.Next()
	b := g.Next()
	if a == b {
		t.Fatalf("sequence must advance: %d == %d", a, b)
	}
	if g.Is(a) {
		t.Fatal("stale sequence still current")
	}
	if !g.Is(b) || g.Current() != b {
		t.Fatal("latest sequence must be current")
	}
	g.Invalidate()
	if g.Is(b) {
		t.Fatal("invalidate must drop in-flight sequence")
	}
}

type latestWinsFixture struct {
	app     *nsgotest.App
	root    *core.Scope
	ctrl    *LatestWins[int]
	applied []int
	failed  []string
	changes int
}

func newLatestWinsFixture(t *testing.T) *latestWinsFixture {
	t.Helper()
	f := &latestWinsFixture{}
	f.app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		f.root = cx
		f.ctrl = NewLatestWins[int](func() { f.changes++ })
		return core.Text{Content: "latest-wins"}
	})
	return f
}

func waitLatestSignal(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
}

func (f *latestWinsFixture) run(fetch func() (int, error), failure string, isCurrent func() bool) {
	f.app.Post(func() {
		f.ctrl.Run(f.root, fetch, func(v int) { f.applied = append(f.applied, v) }, failure, isCurrent, func(msg string) {
			f.failed = append(f.failed, msg)
		})
	})
}

func TestLatestWinsControllerRules(t *testing.T) {
	t.Run("latest result applies and clears loading", func(t *testing.T) {
		f := newLatestWinsFixture(t)
		f.run(func() (int, error) { return 42, nil }, "加载失败。", nil)
		f.app.WaitUntil(time.Second, func() bool { return !f.ctrl.Loading() })
		if len(f.applied) != 1 || f.applied[0] != 42 || f.ctrl.Error() != "" {
			t.Fatalf("applied=%v error=%q", f.applied, f.ctrl.Error())
		}
	})

	t.Run("stale failure and result are discarded without clearing newer loading", func(t *testing.T) {
		f := newLatestWinsFixture(t)
		releaseFirst := make(chan struct{})
		firstStarted := make(chan struct{})
		f.run(func() (int, error) {
			close(firstStarted)
			<-releaseFirst
			return 1, errors.New("stale")
		}, "加载失败。", nil)
		f.app.Settle()
		waitLatestSignal(t, firstStarted, "first latest-wins request")
		releaseSecond := make(chan struct{})
		f.run(func() (int, error) {
			<-releaseSecond
			return 2, nil
		}, "加载失败。", nil)
		f.app.Settle()
		// The second request is latest and still loading; releasing the old
		// first request must not apply, report or clear loading.
		close(releaseFirst)
		select {
		case <-time.After(20 * time.Millisecond):
		}
		f.app.Settle()
		if len(f.applied) != 0 || len(f.failed) != 0 || !f.ctrl.Loading() {
			t.Fatalf("stale response leaked: applied=%v failed=%v loading=%v", f.applied, f.failed, f.ctrl.Loading())
		}
		close(releaseSecond)
		f.app.WaitUntil(time.Second, func() bool { return !f.ctrl.Loading() })
		if len(f.applied) != 1 || f.applied[0] != 2 {
			t.Fatalf("latest result missing: applied=%v", f.applied)
		}
	})

	t.Run("latest but no longer current drops result and error but clears loading", func(t *testing.T) {
		f := newLatestWinsFixture(t)
		f.run(func() (int, error) { return 7, nil }, "加载失败。", func() bool { return false })
		f.app.WaitUntil(time.Second, func() bool { return !f.ctrl.Loading() })
		if len(f.applied) != 0 || f.ctrl.Error() != "" {
			t.Fatalf("stale identity result applied: applied=%v error=%q", f.applied, f.ctrl.Error())
		}
		f.run(func() (int, error) { return 0, errors.New("boom") }, "加载失败。", func() bool { return false })
		f.app.WaitUntil(time.Second, func() bool { return !f.ctrl.Loading() })
		if len(f.failed) != 0 || f.ctrl.Error() != "" {
			t.Fatalf("stale identity error reported: failed=%v error=%q", f.failed, f.ctrl.Error())
		}
	})

	t.Run("failure applies fallback error and onFailed for current request", func(t *testing.T) {
		f := newLatestWinsFixture(t)
		f.run(func() (int, error) { return 0, errors.New("boom") }, "读取失败。", nil)
		f.app.WaitUntil(time.Second, func() bool { return !f.ctrl.Loading() })
		if f.ctrl.Error() != "boom" || len(f.failed) != 1 || f.failed[0] != "boom" {
			t.Fatalf("error=%q failed=%v", f.ctrl.Error(), f.failed)
		}
	})

	t.Run("invalidate resets state and late responses do not notify", func(t *testing.T) {
		f := newLatestWinsFixture(t)
		release := make(chan struct{})
		started := make(chan struct{})
		f.run(func() (int, error) {
			close(started)
			<-release
			return 9, nil
		}, "读取失败。", nil)
		f.app.Settle()
		waitLatestSignal(t, started, "request to invalidate")
		f.app.Post(func() { f.ctrl.Invalidate() })
		f.app.Settle()
		if f.ctrl.Loading() || f.ctrl.Error() != "" {
			t.Fatalf("invalidate state loading=%v err=%q", f.ctrl.Loading(), f.ctrl.Error())
		}
		changes := f.changes
		close(release)
		select {
		case <-time.After(20 * time.Millisecond):
		}
		f.app.Settle()
		if len(f.applied) != 0 || f.changes != changes || f.ctrl.Loading() {
			t.Fatalf("late invalidated response changed state: applied=%v changes=%d", f.applied, f.changes)
		}
	})
}
