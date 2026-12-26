package app

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

// Product window contract: the main window opens as Reins at 1200x800 and
// cannot shrink below that size.
const (
	WindowTitle              = "Reins"
	WindowWidth  core.Points = 1200
	WindowHeight core.Points = 800
	// WindowTitleBarHeight 是自绘标题栏高度，平台窗口按钮在此高度内居中。
	WindowTitleBarHeight core.Points = 40
)

// OpenMainWindow is the NSGo app entry: it opens the single main window with
// the product title, initial size and minimum size, rooted at Root.
func OpenMainWindow(cx *core.Scope) {
	desktop.OpenWindow(cx, desktop.WindowOptions{
		Title:  WindowTitle,
		Width:  WindowWidth,
		Height: WindowHeight,
		// 隐藏系统标题栏由应用自绘，同时保留各平台原生窗口按钮。
		TitleBar:       desktop.TitleBarHidden,
		TitleBarHeight: WindowTitleBarHeight,
		Constraints: core.WindowConstraints{
			MinWidth:  WindowWidth,
			MinHeight: WindowHeight,
		},
	}, func(cx *core.Scope) core.Node {
		return Root(cx, nil)
	})
}
