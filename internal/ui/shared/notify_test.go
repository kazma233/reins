package shared

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func startNotifierFixture(t *testing.T) (*nsgotest.App, *Notifier) {
	t.Helper()
	var notifier *Notifier
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		notifier = NewNotifier(cx)
		return core.View{
			TestID: "notifier-fixture",
			Style:  core.Style{Direction: core.Column, Gap: 8, Padding: core.All(16)},
			Children: []core.Node{
				ui.Button{Text: "触发", OnPress: func() {}},
				notifier.Node(),
			},
		}
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	return app, notifier
}

func TestUI12InAppNotifierLifecycleAndAccessibility(t *testing.T) {
	app, notifier := startNotifierFixture(t)
	before := app.Find("id:notifier-fixture").WindowFrame()

	notifier.Error("notice-error", "同步失败：连接超时")
	notifier.Warning("notice-warning", "默认思考等级已降级")
	notifier.Info("notice-info", "已取消拉取")
	app.Settle()

	frames := []struct {
		id   string
		text string
	}{
		{"notice-error", "同步失败：连接超时"},
		{"notice-warning", "默认思考等级已降级"},
		{"notice-info", "已取消拉取"},
	}
	for _, item := range frames {
		view := app.Find("id:" + item.id)
		if view.Props.Role != core.RoleAlert {
			t.Fatalf("%s role = %v, want alert", item.id, view.Props.Role)
		}
		if !app.Exists("id:" + item.id + " >> text:" + item.text) {
			t.Fatalf("%s text missing", item.id)
		}
		closeView := app.Find("id:" + item.id + "-close")
		if closeView == nil {
			t.Fatalf("%s close button missing", item.id)
		}
		if closeView.Props.Label != "关闭通知" {
			t.Fatalf("%s close label = %q, want 关闭通知", item.id, closeView.Props.Label)
		}
	}
	if after := app.Find("id:notifier-fixture").WindowFrame(); after.Size != before.Size || after.Origin != before.Origin {
		t.Fatalf("notifications must not shift layout: before=%+v after=%+v", before, after)
	}

	// 普通通知 3 秒后自动消失；错误与警告常驻直到手动关闭。
	app.Advance(2 * time.Second)
	if !app.Exists("id:notice-info") {
		t.Fatal("info notification should stay visible before 3s")
	}
	if !app.Exists("id:notice-error") || !app.Exists("id:notice-warning") {
		t.Fatal("error and warning notifications must stay until dismissed")
	}
	app.Press("id:notice-error-close")
	app.Press("id:notice-warning-close")
	app.Advance(2 * time.Second)
	if app.Exists("id:notice-info") {
		t.Fatal("info notification should expire after 3s")
	}
	if app.Exists("id:notice-error") || app.Exists("id:notice-warning") {
		t.Fatal("manual close must dismiss sticky notifications")
	}
}

func TestUI12InAppNotifierStaysAboveModal(t *testing.T) {
	var notifier *Notifier
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		notifier = NewNotifier(cx)
		return core.View{
			Style: ui.FillRest,
			Children: []core.Node{
				notifier.Node(),
				core.Modal{
					TestID: "blocking-modal",
					Children: []core.Node{
						core.Text{Content: "模态内容"},
					},
				},
			},
		}
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	app.WaitFor("id:blocking-modal", time.Second)
	notifier.Error("notice-modal", "显示在弹窗之上")
	app.Settle()
	if !app.Find("id:app-notifications-layer").Props.Topmost {
		t.Fatal("notification overlay must be Topmost so modals cannot cover it")
	}
	app.WaitFor("id:notice-modal >> text:显示在弹窗之上", time.Second)
	// Modal 打开时通知的关闭按钮仍可点击（未被 Modal 盖住）。
	app.Press("id:notice-modal-close")
	app.Advance(time.Second)
	app.WaitForGone("id:notice-modal", time.Second)
}

func TestUI12InAppNotifierSameIDReplacementSuccessEscAndDismiss(t *testing.T) {
	app, notifier := startNotifierFixture(t)

	notifier.Info("notice-info", "旧消息")
	app.Settle()
	if !app.Exists("id:notice-info >> text:旧消息") {
		t.Fatal("initial info notification missing")
	}
	app.Advance(2 * time.Second)
	if !app.Exists("id:notice-info >> text:旧消息") {
		t.Fatal("info notification should stay visible before 3s")
	}
	notifier.Info("notice-info", "新消息")
	app.Settle()
	if !app.Exists("id:notice-info >> text:新消息") || app.Exists("id:notice-info >> text:旧消息") {
		t.Fatal("same-ID notification must replace the previous content")
	}
	// 同 ID 替换后重新计时：旧通知已过 2s，替换后再过 2s 仍在展示，再过 2s 才消失。
	app.Advance(2 * time.Second)
	if !app.Exists("id:notice-info") {
		t.Fatal("same-ID replacement must restart the 3s timer")
	}
	app.Advance(2 * time.Second)
	app.WaitForGone("id:notice-info", time.Second)

	notifier.Success("notice-success", "已复制")
	app.Settle()
	success := app.Find("id:notice-success")
	if success == nil || success.Props.Role != core.RoleAlert || !app.Exists("id:notice-success >> text:已复制") {
		t.Fatalf("success notification = %+v", success)
	}
	app.Advance(2 * time.Second)
	if !app.Exists("id:notice-success") {
		t.Fatal("success notification should stay visible before 3s")
	}
	app.Advance(2 * time.Second)
	app.WaitForGone("id:notice-success", time.Second)

	notifier.Error("notice-esc", "按 Esc 关闭")
	app.Settle()
	app.WaitFor("id:notice-esc", time.Second)
	app.Key("Escape")
	app.WaitForGone("id:notice-esc", time.Second)

	notifier.Error("notice-dismiss", "由代码关闭")
	app.Settle()
	app.WaitFor("id:notice-dismiss", time.Second)
	notifier.Dismiss("notice-dismiss")
	app.Settle()
	app.Advance(2 * time.Second)
	app.WaitForGone("id:notice-dismiss", time.Second)
}

// 长内容通知：卡片最大宽 520pt，正文高度受限，超出在卡片内滚动。
func TestUI12InAppNotifierLongDescriptionWraps(t *testing.T) {
	app, notifier := startNotifierFixture(t)
	lines := ""
	for i := 0; i < 30; i++ {
		if i > 0 {
			lines += "\n"
		}
		lines += "失败项 " + string(rune('A'+i%26)) + "：目标配置读取失败，权限不足。"
	}
	notifier.Error("notice-long", lines)
	app.Settle()
	view := app.Find("id:notice-long")
	if view == nil {
		t.Fatal("long notification missing")
	}
	if view.Props.Label == "" {
		t.Fatal("long notification must expose its label for assistive technology")
	}
	if !app.Exists("id:notice-long-close") {
		t.Fatal("long notification must keep its close button reachable")
	}
	frame := view.WindowFrame()
	if frame.Size.Width <= 360 || frame.Size.Width > 520.5 {
		t.Fatalf("notification width = %v, want wider than 360 and at most 520", frame.Size.Width)
	}
	if frame.Size.Height > 280 {
		t.Fatalf("notification height = %v, want capped", frame.Size.Height)
	}
	scroll := app.Find("id:notice-long-body")
	if scroll.Kind != nsgotest.KindScroll {
		t.Fatalf("long notification body kind = %v, want scroll", scroll.Kind)
	}
	if scroll.Frame.Size.Height > 220.5 {
		t.Fatalf("notification body height = %v, want <= 220", scroll.Frame.Size.Height)
	}
	if scroll.Content.Height <= scroll.Frame.Size.Height {
		t.Fatalf("long notification content height = %v, viewport = %v, want overflow", scroll.Content.Height, scroll.Frame.Size.Height)
	}
	app.Scroll("id:notice-long-body", 100)
	if app.Find("id:notice-long-body").Offset.Y <= 0 {
		t.Fatal("long notification body must scroll")
	}
}
