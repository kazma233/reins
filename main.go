// reins 进程入口。窗口与事件循环由 NSGo 持有，业务域保持纯 Go、不导入 NSGo；
// 应用壳（模式栏、页面切换、自绘标题栏）见 shell.go。
package main

import (
	"github.com/nsgo-dev/nsgo"

	"reins/internal/logger"
)

func main() {
	logger.Init()
	logger.Info("application start")
	nsgo.Run(App, MainWindowOptions()...)
}
