package app

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"reins/internal/testsupport"
)

func TestSHELLCustomTitleBarReservesPlatformControls(t *testing.T) {
	testsupport.SetHome(t, testsupport.TestDir(t, "shell-titlebar-home"))
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return Root(cx, nil)
	}, nsgotest.Size(1200, 800), nsgotest.Environment(core.Environment{
		OS: core.OSMacOS, Idiom: core.IdiomDesktop,
		TitleBar: core.Edges{Top: WindowTitleBarHeight, Left: 78},
	}))
	brand := app.Find("id:app-titlebar >> role:header Reins").WindowFrame()
	if brand.Origin.X < 90 {
		t.Fatalf("macOS title bar brand must stay clear of traffic lights: %+v", brand)
	}
}

func TestSHELL01StartInSkillsMode(t *testing.T) {
	testsupport.SetHome(t, testsupport.TestDir(t, "shell01-home"))
	app := nsgotest.StartApp(t, OpenMainWindow, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	surface := app.Surface("title:" + WindowTitle)
	cfg := surface.Config()
	if cfg.Title != WindowTitle {
		t.Fatalf("window title = %q, want %q", cfg.Title, WindowTitle)
	}
	if cfg.TitleBar != core.TitleBarHidden || cfg.TitleBarHeight != WindowTitleBarHeight {
		t.Fatalf("window title bar = %v/%g, want TitleBarHidden/%g", cfg.TitleBar, cfg.TitleBarHeight, WindowTitleBarHeight)
	}
	bar := surface.Find("id:app-titlebar")
	if bar.Props.WindowDrag != core.WindowDragOn {
		t.Fatalf("custom title bar must drag the window: %v", bar.Props.WindowDrag)
	}
	surface.Find("id:app-titlebar >> role:header Reins")
	barFrame := bar.WindowFrame()
	if barFrame.Origin.Y != 0 || barFrame.Size.Width < 1199.5 || barFrame.Size.Height < WindowTitleBarHeight-0.5 {
		t.Fatalf("custom title bar must span the window top: %+v", barFrame)
	}
	railFrame := surface.Find("id:mode-rail").WindowFrame()
	if railFrame.Origin.Y < barFrame.Origin.Y+barFrame.Size.Height-0.5 {
		t.Fatalf("rail must sit below the custom title bar: rail=%+v bar=%+v", railFrame, barFrame)
	}
	if surface.Exists("id:mode-rail >> role:header Reins") {
		t.Fatal("brand must move from the rail into the custom title bar")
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
