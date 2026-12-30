package shared

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// Notifier 是应用内通知的唯一入口：错误与警告常驻直到手动关闭，其他通知 3 秒后自动消失。
type Notifier struct {
	toaster *ui.Toaster
}

const notifyAutoDismiss = 3 * time.Second

func NewNotifier(cx *core.Scope) *Notifier {
	return &Notifier{toaster: ui.NewToaster(cx)}
}

func (n *Notifier) show(id string, content ui.ToastContent) {
	content.ID = id
	n.toaster.Show(content)
}

// Dismiss 关闭指定通知；不存在时无效果。
func (n *Notifier) Dismiss(id string) {
	n.toaster.Dismiss(id)
}

func (n *Notifier) Error(id, message string) {
	n.show(id, ui.ToastContent{
		Type:        ui.ToastError,
		Title:       "错误",
		Description: message,
		Duration:    -1,
	})
}

func (n *Notifier) Warning(id, message string) {
	n.show(id, ui.ToastContent{
		Type:        ui.ToastWarning,
		Title:       "警告",
		Description: message,
		Duration:    -1,
	})
}

func (n *Notifier) Info(id, message string) {
	n.show(id, ui.ToastContent{
		Type:     ui.ToastInfo,
		Title:    message,
		Duration: notifyAutoDismiss,
	})
}

func (n *Notifier) Success(id, message string) {
	n.show(id, ui.ToastContent{
		Type:     ui.ToastSuccess,
		Title:    message,
		Duration: notifyAutoDismiss,
	})
}

// topmostToasts 让 NSGo Toasts 的浮层带 Topmost：通知需要始终盖在 Modal 之上。
type topmostToasts struct {
	ui.Toasts
}

func (t topmostToasts) Render(cx *core.Scope) core.Node {
	node := t.Toasts.Render(cx)
	if overlay, ok := node.(core.Overlay); ok {
		overlay.Topmost = true
		overlay.TestID = "app-notifications-layer"
		return overlay
	}
	return node
}

// Node 渲染通知浮层；生产应用只在根视图挂载一次。
func (n *Notifier) Node() core.Node {
	return topmostToasts{ui.Toasts{
		Toaster:    n.toaster,
		Placement:  ui.ToastBottomEnd,
		CloseLabel: "关闭通知",
		TestID:     "app-notifications",
	}}
}
