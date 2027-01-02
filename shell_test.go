package main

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
	app := nsgotest.StartApp(t, App, nsgotest.Size(WindowWidth, WindowHeight),
		nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	// 主窗口契约的可观测面只有两条：SurfaceConfig.Main（视图在 SetMainView 的
	// 主窗口里，而非应用自开的窗口）与窗口内容的实际几何；nsgo.Run 的窗口选项
	// （标题/尺寸/约束）不进 headless 模型的 SurfaceConfig。
	surfaces := app.Surfaces()
	// 先判空再取 surfaces[0]，避免空切片时 Fatalf 参数先越界 panic，吞掉数量信息。
	if len(surfaces) != 1 {
		t.Fatalf("main view must live in the main window SetMainView opens: got %d surfaces", len(surfaces))
	}
	if !surfaces[0].Config().Main {
		t.Fatalf("main view must live in the main window SetMainView opens: surfaces[0].Main = %v", surfaces[0].Config().Main)
	}
	surface := surfaces[0]
	rootFrame := app.Find("id:app-root").WindowFrame()
	if rootFrame.Size.Width < WindowWidth-0.5 || rootFrame.Size.Width > WindowWidth+0.5 ||
		rootFrame.Size.Height < WindowHeight-0.5 || rootFrame.Size.Height > WindowHeight+0.5 {
		t.Fatalf("app root must fill the %gx%g window: %+v", WindowWidth, WindowHeight, rootFrame)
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
