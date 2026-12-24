package app

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/testsupport"
)

func TestSHELL01StartInSkillsMode(t *testing.T) {
	testsupport.SetHome(t, testsupport.TestDir(t, "shell01-home"))
	app := nsgotest.StartApp(t, OpenMainWindow, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	surface := app.Surface("title:" + WindowTitle)
	cfg := surface.Config()
	if cfg.Title != WindowTitle {
		t.Fatalf("window title = %q, want %q", cfg.Title, WindowTitle)
	}
	if cfg.Width != WindowWidth || cfg.Height != WindowHeight {
		t.Fatalf("window size = %gx%g, want %gx%g", cfg.Width, cfg.Height, WindowWidth, WindowHeight)
	}
	if cfg.Constraints.MinWidth != WindowWidth || cfg.Constraints.MinHeight != WindowHeight {
		t.Fatalf("window minimum = %gx%g, want %gx%g", cfg.Constraints.MinWidth, cfg.Constraints.MinHeight, WindowWidth, WindowHeight)
	}
	surface.WaitFor("id:skills-page", time.Second)
	surface.Find("id:rail-skills")
	surface.Find("id:rail-mcp")
	if !surface.Find("id:rail-skills").Props.Selected {
		t.Fatal("skills must be selected by default")
	}
	if surface.Find("id:rail-mcp").Props.Selected {
		t.Fatal("mcp must not be selected by default")
	}
	if surface.Exists("id:rail-workspace") {
		t.Fatal("config shell rail item must be removed")
	}
}
