package shared

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

// SecretInput 切换显隐只改输入框的 Masked 状态，节点本身不重建（焦点与输入保持）。
func TestSecretInputToggleKeepsField(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node {
			value := core.NewSignal(cx, "sk-secret")
			return core.View{
				Style: ui.FillRest.Merge(core.Style{Padding: core.All(24)}),
				Children: []core.Node{
					SecretInput(value.Get, value.Set, "API Key", "输入密钥", "secret-field", func() bool { return false }),
				},
			}
		})
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	field := app.Find("id:secret-field")
	if !field.Input.Masked || field.Text != "sk-secret" {
		t.Fatalf("initial secret = masked:%v value:%q", field.Input.Masked, field.Text)
	}
	app.Focus("id:secret-field")
	nodeID := field.ID
	app.Press("id:secret-field-toggle")
	app.Settle()
	field = app.Find("id:secret-field")
	if field.Input.Masked || field.Text != "sk-secret" {
		t.Fatalf("revealed secret = masked:%v value:%q", field.Input.Masked, field.Text)
	}
	if field.ID != nodeID {
		t.Fatalf("reveal rebuilt the input field: id %v -> %v", nodeID, field.ID)
	}
	if !field.Focused {
		t.Fatal("reveal moved focus away from the input")
	}
	app.Press("id:secret-field-toggle")
	app.Settle()
	field = app.Find("id:secret-field")
	if !field.Input.Masked || field.ID != nodeID || !field.Focused {
		t.Fatalf("hide secret = masked:%v id:%v focused:%v", field.Input.Masked, field.ID, field.Focused)
	}
}

func TestResultBadgeAccessibilityAndTooltip(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: ui.FillRest.Merge(core.Style{Direction: core.Column, Padding: core.All(24), Gap: 8}), Children: []core.Node{
			ResultBadge("已同步", ToneSuccess, "result-ok"),
			ResultBadge("同步失败", ToneDanger, "result-fail"),
		}}
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	for _, item := range []struct{ id, message string }{{"result-ok", "已同步"}, {"result-fail", "同步失败"}} {
		view := app.Find("id:" + item.id)
		if view == nil || view.Props.Role != core.RoleStatus || view.Props.Label != item.message {
			t.Fatalf("result badge %s a11y = %+v", item.id, view)
		}
	}
	app.Focus("id:result-ok")
	app.WaitFor("id:result-ok-tooltip-bubble", time.Second)
	app.Find("id:result-ok-tooltip-bubble >> text:已同步")
}

func TestConfirmDialogFlow(t *testing.T) {
	var opened, confirmed, closed int
	var loading *core.Signal[bool]
	root := func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node {
			open := core.NewSignal(cx, false)
			loading = core.NewSignal(cx, false)
			return core.View{Style: ui.FillRest.Merge(core.Style{Direction: core.Column}), Children: []core.Node{
				PageBody(
					ui.Button{Text: "打开", TestID: "open-dialog", OnPress: func() { opened++; open.Set(true) }},
				),
				ConfirmDialog(ConfirmProps{
					Open: open.Get,
					OnOpenChange: func(v bool) {
						if !v {
							closed++
						}
						open.Set(v)
					},
					Title:        "删除确认",
					Description:  "会删除条目。",
					ConfirmLabel: "确认删除",
					Loading:      loading.Get,
					Danger:       true,
					OnConfirm: func() {
						confirmed++
						if confirmed == 1 {
							loading.Set(true)
							return
						}
						if confirmed >= 2 {
							open.Set(false)
						}
					},
				}),
			}}
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	app.Press("id:open-dialog")
	if opened != 1 {
		t.Fatalf("open count=%d", opened)
	}
	app.Find("text:删除确认")
	app.Press("id:dialog-cancel")
	app.WaitForGone("text:删除确认", time.Second)
	if confirmed != 0 {
		t.Fatalf("cancel must not confirm")
	}
	app.Press("id:open-dialog")
	confirmWidth := app.Find("id:dialog-confirm").WindowFrame().Size.Width
	cancelWidth := app.Find("id:dialog-cancel").WindowFrame().Size.Width
	app.Press("id:dialog-confirm")
	if confirmed != 1 {
		t.Fatalf("confirm count=%d", confirmed)
	}
	app.WaitFor("text:处理中...", time.Second)
	if !app.Find("id:dialog-confirm").Props.Disabled || !app.Find("id:dialog-cancel").Props.Disabled {
		t.Fatal("loading must disable confirm and cancel")
	}
	if got := app.Find("id:dialog-confirm").WindowFrame().Size.Width; got != confirmWidth {
		t.Fatalf("busy label must keep confirm width: before=%v after=%v", confirmWidth, got)
	}
	if got := app.Find("id:dialog-cancel").WindowFrame().Size.Width; got != cancelWidth {
		t.Fatalf("cancel width changed while busy: before=%v after=%v", cancelWidth, got)
	}
	app.Key("Escape")
	if app.Enabled("id:confirm-dialog-close") {
		t.Fatal("loading dialog must disable close")
	}
	if !app.Exists("text:删除确认") {
		t.Fatal("loading dialog must stay open")
	}
	app.Post(func() { loading.Set(false) })
	app.Settle()
	if app.Find("id:dialog-confirm").Props.Disabled || app.Find("id:dialog-cancel").Props.Disabled {
		t.Fatal("controls must re-enable after loading")
	}
	if !app.Exists("text:删除确认") {
		t.Fatalf("dialog must stay open until caller closes it")
	}
	app.Press("id:dialog-confirm")
	app.WaitForGone("text:删除确认", time.Second)
	if confirmed != 2 {
		t.Fatalf("retry confirm count=%d", confirmed)
	}
	app.Press("id:open-dialog")
	app.Press("id:dialog-confirm")
	app.WaitForGone("text:删除确认", time.Second)
	if closed == 0 {
		t.Fatal("dialog must report close")
	}
}
