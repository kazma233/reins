package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

// 产品窗口契约：主窗口 1200x800，且不可缩小到该尺寸以下。
const (
	// WindowTitle 只用于自绘标题栏的品牌字；系统窗口标题来自 nsgo.yaml 的 name，
	// 两者是同一产品名的两处来源，改名必须同步。
	WindowTitle              = "Reins"
	WindowWidth  core.Points = 1200
	WindowHeight core.Points = 800
	// WindowTitleBarHeight 是自绘标题栏高度，平台窗口按钮在此高度内居中。
	WindowTitleBarHeight core.Points = 40
)

// MainWindowOptions 把主窗口契约交给 nsgo.Run：1200x800 内容尺寸，系统标题栏
// 隐藏、由应用自绘 40pt 标题栏替代（各平台原生窗口按钮仍由系统绘制），最小
// 尺寸与初始尺寸相同避免窗口启动后再被约束变形。选项走 nsgo.Run 而非
// desktop.OpenWindow，headless 测试模型读不到这些值，只能经窗口内容几何
// 间接验证。
func MainWindowOptions() []nsgo.Option {
	return []nsgo.Option{
		nsgo.WindowSize(WindowWidth, WindowHeight),
		nsgo.WindowTitleBar(core.TitleBarHidden, WindowTitleBarHeight),
		nsgo.WindowConstraints(core.WindowConstraints{MinWidth: WindowWidth, MinHeight: WindowHeight}),
	}
}

// App 是 NSGo 应用入口（nsgo.Run 的 main）：在应用自身 scope 里只运行一次，
// 把主视图交给 SetMainView。这里刻意传 nil，让 Root 在主视图 scope 上构建
// DefaultDeps：工作区 picker 的端口必须属于可见主窗口——绑到 app scope 时，
// Windows/Linux 后端会以隐藏的 backend root 窗口（app 自己的 surface）为
// owner 弹系统对话框，对话框不再对主窗口模态。
func App(app *core.Scope) {
	nsgo.SetMainView(app, func(cx *core.Scope) core.Node { return Root(cx, nil) })
}
