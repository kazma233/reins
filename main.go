// Command reins is the desktop app entry point: NSGo owns the native window
// and event loop; business domains stay pure Go packages.
package main

import (
	"github.com/nsgo-dev/nsgo"

	"reins/internal/logger"
	"reins/internal/ui/app"
)

func main() {
	logger.Init()
	logger.Info("application start")
	nsgo.Run(app.OpenMainWindow)
}
