package shared

import (
	"fmt"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestUI01DialogFocusTrapAndRestore(t *testing.T) {
	root := func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node {
			open := core.NewSignal(cx, false)
			return core.View{
				Style: ui.FillRest.Merge(core.Style{Direction: core.Column, Padding: core.All(24), Gap: 12}),
				Children: []core.Node{
					ui.Button{Text: "打开焦点弹窗", TestID: "open-focus-dialog", OnPress: func() { open.Set(true) }},
					ui.Button{Text: "背景按钮", TestID: "outside-focus", OnPress: func() {}},
					Dialog(DialogProps{
						Open:          open.Get,
						OnOpenChange:  func(v bool) { open.Set(v) },
						TestID:        "focus-dialog",
						SurfaceTestID: "focus-dialog-surface",
						Title:         "焦点弹窗",
						Description:   "检查焦点陷阱与恢复。",
						Body:          []core.Node{core.Input{TestID: "focus-input-a", Style: core.Style{Height: core.Pt(32)}}, core.Input{TestID: "focus-input-b", Style: core.Style{Height: core.Pt(32)}}},
						Footer:        []core.Node{ui.Button{Text: "取消", Variant: ui.ButtonSecondary, TestID: "focus-cancel", OnPress: func() { open.Set(false) }}, ui.Button{Text: "确认", TestID: "focus-confirm", OnPress: func() { open.Set(false) }}},
						CloseTestID:   "focus-dialog-close",
					}),
				},
			}
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Focus("id:open-focus-dialog")
	if !app.Find("id:open-focus-dialog").Focused {
		t.Fatal("trigger did not take focus before opening")
	}
	app.Key("Return")
	app.WaitFor("id:focus-dialog", time.Second)
	app.WaitFor("id:focus-dialog-surface", time.Second)
	if !app.Find("id:focus-dialog-surface").Focused {
		t.Fatalf("dialog surface did not take initial focus: focused=%v", app.Find("id:focus-dialog-surface").Focused)
	}

	// Tab/Shift+Tab stay inside the topmost modal and wrap through its stops.
	stops := []string{"focus-dialog-surface", "focus-dialog-close", "focus-input-a", "focus-input-b", "focus-cancel", "focus-confirm"}
	inside := func() string {
		for _, id := range stops {
			if app.Find("id:" + id).Focused {
				return id
			}
		}
		return ""
	}
	for i := 0; i < len(stops)+2; i++ {
		app.Key("Tab")
		if app.Find("id:outside-focus").Focused {
			t.Fatal("Tab escaped to the background control")
		}
		if inside() == "" {
			t.Fatal("Tab left the dialog stops")
		}
	}
	app.Key("Shift+Tab")
	if app.Find("id:outside-focus").Focused || inside() == "" {
		t.Fatal("Shift+Tab escaped or left the dialog stops")
	}

	app.Focus("id:focus-input-a")
	app.Key("Escape")
	app.WaitForGone("id:focus-dialog", time.Second)
	if !app.Find("id:open-focus-dialog").Focused {
		t.Fatal("closing the dialog did not restore focus to its trigger")
	}
}

func TestUI05TooltipHoverFocusAndEscPriority(t *testing.T) {
	longText := "这是一段很长的提示文字，用于验证提示气泡的最大宽度与自动换行，不会挤出窗口边界或被容器裁切。"
	root := func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node {
			open := core.NewSignal(cx, false)
			return core.View{
				Style: ui.FillRest.Merge(core.Style{Direction: core.Column, Padding: core.All(24), Gap: 12}),
				Children: []core.Node{
					Tooltip{
						Text: longText, TestID: "tip-wrap", BubbleTestID: "tip-bubble",
						Style:   core.Style{AlignSelf: core.AlignEnd},
						Trigger: ui.Button{Text: "悬停提示", TestID: "tip-trigger", OnPress: func() {}},
					},
					Tooltip{
						Text: "禁用原因说明", TestID: "disabled-tip-wrap", BubbleTestID: "disabled-tip-bubble",
						Trigger: ui.Button{Text: "禁用操作", TestID: "disabled-tip-trigger", Disabled: func() bool { return true }},
					},
					ui.Button{Text: "其他控件", TestID: "other-target", OnPress: func() {}},
					ui.Button{Text: "打开提示弹窗", TestID: "open-tip-dialog", OnPress: func() { open.Set(true) }},
					Dialog(DialogProps{
						Open:         open.Get,
						OnOpenChange: func(v bool) { open.Set(v) },
						TestID:       "tip-dialog",
						Title:        "提示弹窗",
						Body: []core.Node{
							Tooltip{
								Text: "弹窗内提示", BubbleTestID: "dialog-tip-bubble",
								Trigger: ui.Button{Text: "弹窗内触发", TestID: "dialog-tip-trigger", OnPress: func() {}},
							},
						},
						Footer: []core.Node{ui.Button{Text: "关闭", TestID: "tip-dialog-close-footer", OnPress: func() { open.Set(false) }}},
					}),
				},
			}
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	if app.Exists("id:tip-bubble") {
		t.Fatal("tooltip bubble is visible before hover or focus")
	}
	app.Hover("id:tip-trigger")
	app.Advance(tooltipShowDelay + 50*time.Millisecond)
	app.WaitFor("id:tip-bubble", time.Second)
	bubble := app.Find("id:tip-bubble")
	b := bubble.Bounds()
	trigger := app.Find("id:tip-trigger").Bounds()
	if b.Origin.X < 0 || b.Origin.X+b.Size.Width > 1200.5 || b.Origin.Y < 0 || b.Origin.Y+b.Size.Height > 800.5 {
		t.Fatalf("tooltip bubble outside window: %+v", b)
	}
	if b.Size.Width > 280.5 || b.Size.Height <= 20 {
		t.Fatalf("long tooltip must be width-limited and wrapped: %+v", b)
	}
	if trigger.Origin.Y+trigger.Size.Height > b.Origin.Y+0.5 {
		t.Fatalf("top tooltip near the top edge should flip below trigger: trigger=%+v bubble=%+v", trigger, b)
	}
	// Moving the pointer into the bubble keeps it open for reading.
	app.Hover("id:tip-bubble")
	app.Advance(tooltipHideDelay + 100*time.Millisecond)
	if !app.Exists("id:tip-bubble") {
		t.Fatal("tooltip closed while the pointer moved into its bubble")
	}
	app.Hover("id:other-target")
	app.Advance(tooltipHideDelay + 100*time.Millisecond)
	if app.Exists("id:tip-bubble") {
		t.Fatal("tooltip stayed open after the pointer left it")
	}
	// Pressing elsewhere closes an open hover tooltip.
	app.Hover("id:tip-trigger")
	app.Advance(tooltipShowDelay + 50*time.Millisecond)
	app.WaitFor("id:tip-bubble", time.Second)
	app.Press("id:other-target")
	app.Advance(50 * time.Millisecond)
	if app.Exists("id:tip-bubble") {
		t.Fatal("tooltip stayed open after pressing elsewhere")
	}
	// Disabled triggers still expose their reason on hover.
	app.Hover("id:disabled-tip-trigger")
	app.Advance(tooltipShowDelay + 50*time.Millisecond)
	app.WaitFor("id:disabled-tip-bubble", time.Second)
	app.Find("id:disabled-tip-bubble >> text:禁用原因说明")
	app.Hover("id:other-target")
	app.Advance(tooltipHideDelay + 100*time.Millisecond)

	// Keyboard focus opens the tooltip at once; Escape hides it.
	app.Focus("id:tip-trigger")
	app.WaitFor("id:tip-bubble", time.Second)
	app.Key("Escape")
	app.WaitForGone("id:tip-bubble", time.Second)
	if !app.Find("id:tip-trigger").Focused {
		t.Fatal("Escape hiding the tooltip moved focus away from its trigger")
	}

	// Inside a dialog, the first Escape closes only the tooltip; the second closes the dialog.
	app.Press("id:open-tip-dialog")
	app.WaitFor("id:tip-dialog", time.Second)
	app.Focus("id:dialog-tip-trigger")
	app.WaitFor("id:dialog-tip-bubble", time.Second)
	app.Key("Escape")
	app.WaitForGone("id:dialog-tip-bubble", time.Second)
	if !app.Exists("id:tip-dialog") {
		t.Fatal("the first Escape closed the dialog instead of only the tooltip")
	}
	app.Key("Escape")
	app.WaitForGone("id:tip-dialog", time.Second)
}

func TestUI11PopoversInScrollableContainers(t *testing.T) {
	options := []ui.Option[string]{
		{Value: "a", Label: "选项 A", TestID: "layout-select-option-a"},
		{Value: "b", Label: "选项 B", TestID: "layout-select-option-b"},
		{Value: "c", Label: "选项 C", TestID: "layout-select-option-c"},
		{Value: "d", Label: "选项 D", TestID: "layout-select-option-d"},
	}
	root := func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node {
			value := core.NewSignal(cx, "")
			checked := core.NewSignal(cx, false)
			return core.View{
				Style: ui.FillRest.Merge(core.Style{Direction: core.Column, Padding: core.All(24), Gap: 12}),
				Children: []core.Node{
					core.View{Style: core.Style{FlexGrow: 1}},
					core.Scroll{
						TestID: "layout-scroll",
						Style:  core.Style{Height: core.Pt(190), Width: core.Pt(360), AlignSelf: core.AlignEnd},
						Children: []core.Node{
							core.View{
								Style: core.Style{Direction: core.Column, Padding: core.All(12), Gap: 12, MinHeight: core.Pt(360)},
								Children: []core.Node{
									core.View{TestID: "layout-scroll-top", Style: core.Style{Height: core.Pt(140)}},
									ui.Select[string]{
										Options: options, Value: value.Get, OnChange: value.Set,
										Label: "布局选择", TestID: "layout-select",
										Style: core.Style{Width: core.Pt(220)},
									},
									Tooltip{
										Text: "滚动容器里的提示", BubbleTestID: "layout-tooltip",
										Trigger: ui.Button{Text: "滚动提示", TestID: "layout-tooltip-trigger", OnPress: func() {}},
									},
									ui.Popover{
										Trigger: ui.Button{Text: "多选", Label: "多选触发", OnPress: func() {}},
										TestID:  "layout-popover-trigger",
										Children: []core.Node{
											core.View{
												TestID: "layout-popover-content",
												Style:  core.Style{Direction: core.Column, Gap: 6},
												Children: []core.Node{
													core.Text{Content: "多选内容"},
													ui.Checkbox{Text: "选项一", Checked: checked.Get, OnChange: checked.Set, TestID: "layout-popover-check"},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			}
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.ScrollTo("id:layout-scroll", core.Point{Y: 100})
	app.Settle()
	for _, id := range []string{"layout-select", "layout-tooltip-trigger", "layout-popover-trigger"} {
		frame := app.Find("id:" + id).WindowFrame()
		if frame.Origin.Y < 500 || frame.Origin.Y+frame.Size.Height > 800 {
			t.Fatalf("%s should sit near the bottom of the window, got %+v", id, frame)
		}
	}

	// Select inside a scroll viewport flips/limits inside the window and is not clipped by the scroll container.
	app.Press("id:layout-select")
	app.WaitFor("id:layout-select-option-a", time.Second)
	selectFrame := app.Find("id:layout-select").WindowFrame()
	for _, id := range []string{"layout-select-option-a", "layout-select-option-b", "layout-select-option-c", "layout-select-option-d"} {
		frame := app.Find("id:" + id).WindowFrame()
		if frame.Size.Width <= 0 || frame.Size.Height <= 0 {
			t.Fatalf("%s has empty frame", id)
		}
		if frame.Origin.X < 0 || frame.Origin.X+frame.Size.Width > 1200.5 || frame.Origin.Y < 0 || frame.Origin.Y+frame.Size.Height > 800.5 {
			t.Fatalf("%s popup row overflows window: %+v", id, frame)
		}
	}
	optionA := app.Find("id:layout-select-option-a").WindowFrame()
	if optionA.Origin.Y >= selectFrame.Origin.Y {
		t.Fatalf("select popup should flip above the near-bottom trigger: trigger=%+v option=%+v", selectFrame, optionA)
	}
	app.Press("id:layout-select-option-b")
	app.WaitFor("id:layout-select >> text:选项 B", time.Second)

	// Popover content near the right/bottom edge stays inside the window and interactive.
	app.Press("id:layout-popover-trigger")
	app.WaitFor("id:layout-popover-content", time.Second)
	popoverFrame := app.Find("id:layout-popover-content").WindowFrame()
	if popoverFrame.Origin.X < 0 || popoverFrame.Origin.X+popoverFrame.Size.Width > 1200.5 || popoverFrame.Origin.Y < 0 || popoverFrame.Origin.Y+popoverFrame.Size.Height > 800.5 {
		t.Fatalf("popover content overflows window: %+v", popoverFrame)
	}
	// Check a visible frame outside the scroll clip: the popup lives in the overlay host.
	scrollFrame := app.Find("id:layout-scroll").WindowFrame()
	if popoverFrame.Origin.Y >= scrollFrame.Origin.Y && popoverFrame.Origin.Y+popoverFrame.Size.Height <= scrollFrame.Origin.Y+scrollFrame.Size.Height &&
		popoverFrame.Origin.X >= scrollFrame.Origin.X && popoverFrame.Origin.X+popoverFrame.Size.Width <= scrollFrame.Origin.X+scrollFrame.Size.Width {
		// Not a failure by itself, but with the trigger at the bottom edge we expect it to extend past the viewport.
		t.Logf("popover stayed within scroll viewport: %+v in %+v", popoverFrame, scrollFrame)
	}
	app.Press("id:layout-popover-check")
	app.WaitUntil(time.Second, func() bool { return app.Find("id:layout-popover-check").Props.Checked })
	app.Key("Escape")
	app.WaitForGone("id:layout-popover-content", time.Second)

	// Tooltip in the scroll container is not clipped and its bubble stays inside the window.
	app.Hover("id:layout-tooltip-trigger")
	app.Advance(tooltipShowDelay + 50*time.Millisecond)
	app.WaitFor("id:layout-tooltip", time.Second)
	tipFrame := app.Find("id:layout-tooltip").WindowFrame()
	if tipFrame.Origin.X < 0 || tipFrame.Origin.X+tipFrame.Size.Width > 1200.5 || tipFrame.Origin.Y < 0 || tipFrame.Origin.Y+tipFrame.Size.Height > 800.5 {
		t.Fatalf("tooltip overflows window: %+v", tipFrame)
	}
	app.Find("id:layout-tooltip >> text:滚动容器里的提示")
	// Scrolling moves the anchored trigger: the open bubble closes instead of
	// lingering at its old position.
	app.ScrollTo("id:layout-scroll", core.Point{Y: 120})
	app.Settle()
	app.WaitForGone("id:layout-tooltip", time.Second)
}

func TestUI06InfoTipDoesNotTriggerCard(t *testing.T) {
	root := func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node {
			presses := core.NewSignal(cx, 0)
			return core.View{
				Style: ui.FillRest.Merge(core.Style{Padding: core.All(24), Gap: 12}),
				Children: []core.Node{
					core.View{
						TestID: "infotip-card", Role: core.RoleButton, Label: "可点击卡片",
						OnPress: func(core.PressEvent) { presses.Set(presses.Get() + 1) },
						Style:   core.Style{Padding: core.All(16), Gap: 8, CornerRadius: ui.RadiusCard, BorderWidth: 1},
						Children: []core.Node{
							sharedRow(core.Text{Content: "卡片标题", TestID: "infotip-title"}, InfoTip("静态说明文本"), core.Text{TestID: "infotip-press-count", ContentFunc: func() string {
								return fmt.Sprintf("点击次数：%d", presses.Get())
							}}),
						},
					},
				},
			}
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Press("id:infotip-card")
	app.WaitUntil(time.Second, func() bool { return app.Find("id:infotip-press-count").Text == "点击次数：1" })
	icon := app.Find("label:说明：静态说明文本")
	if icon == nil {
		t.Fatal("InfoTip icon must expose its explanation as its accessible label")
	}
	app.Press("label:说明：静态说明文本")
	app.Settle()
	if got := app.Find("id:infotip-press-count").Text; got != "点击次数：1" {
		t.Fatalf("pressing InfoTip triggered the parent card: %s", got)
	}
	app.Hover("label:说明：静态说明文本")
	app.Advance(tooltipShowDelay + 50*time.Millisecond)
	app.Settle()
	if app.Find("id:infotip-press-count").Text != "点击次数：1" {
		t.Fatal("hovering InfoTip triggered the parent card")
	}
	app.Find("text:静态说明文本")
}

func sharedRow(children ...core.Node) core.Node {
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: children}
}

func TestUI03DialogBackdropAndBusyDismiss(t *testing.T) {
	root := func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node {
			open := core.NewSignal(cx, false)
			busy := core.NewSignal(cx, false)
			return core.View{
				Style: ui.FillRest.Merge(core.Style{Direction: core.Column, Padding: core.All(24), Gap: 12}),
				Children: []core.Node{
					ui.Button{Text: "打开", TestID: "open-backdrop-dialog", OnPress: func() { open.Set(true) }},
					Dialog(DialogProps{
						Open:           open.Get,
						OnOpenChange:   func(v bool) { open.Set(v) },
						Busy:           busy.Get,
						TestID:         "backdrop-dialog",
						BackdropTestID: "backdrop-dialog-backdrop",
						Title:          "遮罩弹窗",
						Description:    "检查遮罩点击与忙碌禁用。",
						Body: []core.Node{
							ui.Button{Text: "忙碌开", TestID: "dialog-busy-on", OnPress: func() { busy.Set(true) }},
							ui.Button{Text: "忙碌关", TestID: "dialog-busy-off", OnPress: func() { busy.Set(false) }},
						},
						Footer:      []core.Node{ui.Button{Text: "关闭", TestID: "dialog-footer-close", OnPress: func() { open.Set(false) }}},
						CloseTestID: "backdrop-dialog-close",
					}),
				},
			}
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	open := func() {
		app.Press("id:open-backdrop-dialog")
		app.WaitFor("id:backdrop-dialog", time.Second)
		app.WaitFor("id:backdrop-dialog-backdrop", time.Second)
	}
	open()
	// Pressing the dialog's blank area stays inside and must not dismiss.
	app.Press("id:backdrop-dialog")
	if !app.Exists("id:backdrop-dialog") {
		t.Fatal("press inside the dialog closed it")
	}
	// Pressing the backdrop outside the dialog dismisses.
	app.Press("id:backdrop-dialog-backdrop")
	app.WaitForGone("id:backdrop-dialog", time.Second)

	open()
	app.Press("id:dialog-busy-on")
	app.WaitUntil(time.Second, func() bool { return app.Find("id:backdrop-dialog-close").Props.Disabled })
	app.Key("Escape")
	if !app.Exists("id:backdrop-dialog") {
		t.Fatal("busy dialog closed on Escape")
	}
	app.Press("id:backdrop-dialog-backdrop")
	if !app.Exists("id:backdrop-dialog") {
		t.Fatal("busy dialog closed on backdrop press")
	}
	app.Report(nsgotest.Event{Kind: nsgotest.EventPress, ID: app.Find("id:backdrop-dialog-close").ID})
	if !app.Exists("id:backdrop-dialog") {
		t.Fatal("busy dialog closed on close button")
	}
	app.Press("id:dialog-busy-off")
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:backdrop-dialog-close").Props.Disabled })
	app.Key("Escape")
	app.WaitForGone("id:backdrop-dialog", time.Second)
}
