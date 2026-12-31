package workspace

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

func TestWS08WorkspaceLeaveDiscardsInFlight(t *testing.T) {
	state := emptyState()
	state.Document.Config.SkillPaths = []domain.SkillPathView{{ID: "clean-path", Name: "clean-path", Dir: "/tmp/clean-path"}}
	state.Document.Config.Mcps = []domain.McpConfigView{
		{Name: "alpha", Transport: domain.TransportStdio, Command: new("npx"), Args: []string{}, Env: map[string]string{}, Headers: map[string]string{}},
	}
	api := newFakeAPI(state)
	started := make(chan struct{})
	release := make(chan struct{})
	staleReturned := make(chan struct{})
	var startOnce, returnOnce sync.Once
	api.onGetWorkspaceState = func(call int) (*domain.WorkspaceState, error) {
		if call == 1 {
			startOnce.Do(func() { close(started) })
			<-release
			returnOnce.Do(func() { close(staleReturned) })
			return nil, errors.New("stale failure")
		}
		return state, nil
	}
	var mode *core.Signal[string]
	root := func(cx *core.Scope) core.Node {
		notifier := shared.NewNotifier(cx)
		return core.Func(func(cx *core.Scope) core.Node {
			mode = core.NewSignal(cx, "skills")
			return workspaceTestRoot(notifier, core.Dynamic(func(cx *core.Scope) core.Node {
				switch mode.Get() {
				case "mcp":
					return NewMcpViewWithAPI(cx, api, notifier)
				case "other":
					return core.View{
						TestID: "other-page",
						Style:  ui.FillRest,
						Children: []core.Node{
							core.Text{Content: "other"},
						},
					}
				default:
					return NewSkillsViewWithAPI(cx, api, notifier)
				}
			}))
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	app.WaitFor("id:skills-page", time.Second)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first Skills load did not start")
	}

	// Leave while the first load is still blocked.
	app.Post(func() { mode.Set("other") })
	app.Settle()
	app.WaitFor("id:other-page", time.Second)
	app.WaitForGone("id:skills-page", time.Second)

	// Let the stale request finish while the page is unmounted.
	close(release)
	select {
	case <-staleReturned:
	case <-time.After(time.Second):
		t.Fatal("stale request did not finish")
	}
	app.Settle()
	if app.Exists("id:workspace-load-error") {
		t.Fatal("stale failure surfaced while the page was unmounted")
	}

	// Re-entering Skills mounts fresh page state and reloads.
	app.Post(func() { mode.Set("skills") })
	app.Settle()
	app.WaitFor("id:skills-page", time.Second)
	app.WaitFor("id:skills-panel", time.Second)
	app.WaitFor("id:skill-path-card-0", time.Second)
	if got := api.count("GetWorkspaceState"); got != 2 {
		t.Fatalf("GetWorkspaceState calls = %d, want 2 (one stale, one fresh)", got)
	}
	if app.Exists("id:workspace-load-error") {
		t.Fatal("stale error leaked into re-entered page")
	}

	// Switching to MCP mounts its own top-level page and loads fresh state.
	app.Post(func() { mode.Set("mcp") })
	app.Settle()
	app.WaitFor("id:mcp-page", time.Second)
	app.WaitFor("id:mcp-panel", time.Second)
	app.WaitFor("id:mcp-paths-table-header", time.Second)
	app.WaitForGone("id:skills-page", time.Second)
	if got := api.count("GetWorkspaceState"); got != 3 {
		t.Fatalf("GetWorkspaceState calls = %d, want 3 after entering MCP", got)
	}
	// Give any late stale post a chance; the disposed old scope must drop it.
	select {
	case <-time.After(20 * time.Millisecond):
	}
	app.Settle()
	if app.Exists("id:workspace-load-error") || !app.Exists("id:mcp-paths-table-header") {
		t.Fatal("late stale response changed the active page")
	}
}
