package shared

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestDialogWidthsAndBodyHeightClampToWindow(t *testing.T) {
	if got := clampDialogWidth(0, 0); got != DialogWidthNarrow {
		t.Fatalf("zero width=%v want %v", got, DialogWidthNarrow)
	}
	if got := clampDialogWidth(1200, 0); got != DialogWidthNarrow {
		t.Fatalf("default width=%v want %v", got, DialogWidthNarrow)
	}
	if got := clampDialogWidth(1200, DialogWidthWide); got != DialogWidthWide {
		t.Fatalf("wide width at 1200=%v want %v", got, DialogWidthWide)
	}
	if got := clampDialogWidth(800, DialogWidthWide); got != 760 {
		t.Fatalf("wide width at 800=%v want 760", got)
	}
	if got := clampDialogWidth(240, DialogWidthMedium); got != dialogMinimumWidth {
		t.Fatalf("narrow window width=%v want %v", got, dialogMinimumWidth)
	}
	if got := dialogBodyMaxHeightFor(800); got != 520 {
		t.Fatalf("body height at 800=%v want 520", got)
	}
	if got := dialogBodyMaxHeightFor(0); got != dialogBodyMaxHeight {
		t.Fatalf("unknown window height=%v want %v", got, dialogBodyMaxHeight)
	}
	if got := dialogBodyMaxHeightFor(300); got != dialogBodyMinHeight {
		t.Fatalf("small window height=%v want %v", got, dialogBodyMinHeight)
	}
}

func TestDialogBusyBlocksCloseAndEscape(t *testing.T) {
	root := func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node {
			open := core.NewSignal(cx, false)
			busy := core.NewSignal(cx, false)
			props := DialogProps{
				Open: open.Get, OnOpenChange: func(v bool) { open.Set(v) },
				TestID: "busy-dialog", Title: "测试弹窗", Description: "说明",
				Busy: busy.Get,
				Body: []core.Node{core.Text{Content: "内容"}},
				Footer: []core.Node{
					ui.Button{Text: "开始忙碌", TestID: "busy-on", OnPress: func() { busy.Set(true) }},
					ui.Button{Text: "结束忙碌", TestID: "busy-off", OnPress: func() { busy.Set(false) }},
				},
			}
			return core.View{
				Style: ui.FillRest.Merge(core.Style{Direction: core.Column}),
				Children: []core.Node{
					PageHeader("测试页", "共享组件测试"),
					PageBody(ui.Button{Text: "打开弹窗", TestID: "open-dialog", OnPress: func() { open.Set(true) }}),
					Dialog(props),
				},
			}
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	app.Press("id:open-dialog")
	app.WaitFor("id:busy-dialog-close", time.Second)
	app.Find("text:测试弹窗")
	app.Press("id:busy-dialog-close")
	app.WaitForGone("id:busy-dialog-close", time.Second)

	// 忙碌时关闭按钮禁用，Esc 不关闭；结束忙碌后 Esc 恢复关闭。
	app.Press("id:open-dialog")
	app.WaitFor("id:busy-dialog-close", time.Second)
	app.Press("id:busy-on")
	app.WaitUntil(time.Second, func() bool { return app.Find("id:busy-dialog-close").Props.Disabled })
	app.Key("Escape")
	app.WaitUntil(150*time.Millisecond, func() bool { return app.Exists("id:busy-dialog-close") })
	app.Press("id:busy-off")
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:busy-dialog-close").Props.Disabled })
	app.Key("Escape")
	app.WaitForGone("id:busy-dialog-close", time.Second)
}

func TestUI03DialogStableMountAcrossBusyAndWindowChanges(t *testing.T) {
	root := func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node {
			open := core.NewSignal(cx, false)
			busy := core.NewSignal(cx, false)
			content := core.NewSignal(cx, "初始内容")
			return core.View{
				Style: ui.FillRest,
				Children: []core.Node{
					ui.Button{Text: "打开", TestID: "open-stable-dialog", OnPress: func() { open.Set(true) }},
					Dialog(DialogProps{
						Open: open.Get, OnOpenChange: func(v bool) { open.Set(v) },
						TestID: "stable-dialog", Title: "稳定弹窗", Width: DialogWidthWide,
						Busy: busy.Get,
						Body: []core.Node{
							core.Text{TestID: "stable-dialog-body-text", ContentFunc: content.Get},
							ui.Button{Text: "忙碌开", TestID: "stable-busy-on", OnPress: func() { busy.Set(true) }},
							ui.Button{Text: "忙碌关", TestID: "stable-busy-off", OnPress: func() { busy.Set(false) }},
							ui.Button{Text: "改内容", TestID: "stable-content-change", OnPress: func() { content.Set("更新内容") }},
						},
					}),
				},
			}
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	app.Press("id:open-stable-dialog")
	app.WaitFor("id:stable-dialog-close", time.Second)
	app.Settle()
	modalID := app.Find("id:stable-dialog").ID
	width := app.Find("id:stable-dialog").WindowFrame().Size.Width
	if width <= 0 || width > DialogWidthWide+0.5 {
		t.Fatalf("dialog width=%v want (0,%v]", width, DialogWidthWide)
	}

	// busy 开关与内容更新只改绑定，不得卸载重挂弹窗（旧实现会重播入场动画）。
	app.Press("id:stable-busy-on")
	app.WaitUntil(time.Second, func() bool { return app.Find("id:stable-dialog-close").Props.Disabled })
	if got := app.Find("id:stable-dialog").ID; got != modalID {
		t.Fatalf("busy on remounted dialog: id %v -> %v", modalID, got)
	}
	app.Press("id:stable-content-change")
	app.WaitFor("text:更新内容", time.Second)
	if got := app.Find("id:stable-dialog").ID; got != modalID {
		t.Fatalf("content update remounted dialog: id %v -> %v", modalID, got)
	}
	app.Press("id:stable-busy-off")
	app.WaitUntil(time.Second, func() bool { return !app.Find("id:stable-dialog-close").Props.Disabled })
	if got := app.Find("id:stable-dialog").ID; got != modalID {
		t.Fatalf("busy off remounted dialog: id %v -> %v", modalID, got)
	}

	// 窗口变窄时重新夹取宽度，同样不重挂弹窗。
	app.Resize(800, 760)
	app.Settle()
	if got := app.Find("id:stable-dialog").ID; got != modalID {
		t.Fatalf("window resize remounted dialog: id %v -> %v", modalID, got)
	}
	if frame := app.Find("id:stable-dialog").WindowFrame(); frame.Size.Width > 760.5 {
		t.Fatalf("resized dialog width=%v want <=760", frame.Size.Width)
	}
}

func TestDialogBodyScrollsTallContent(t *testing.T) {
	root := func(cx *core.Scope) core.Node {
		return core.View{
			Style: ui.FillRest,
			Children: []core.Node{
				Dialog(DialogProps{
					Open:   func() bool { return true },
					TestID: "tall-dialog", Title: "长内容弹窗", Width: DialogWidthWide,
					BodyTestID: "tall-dialog-body",
					Body: []core.Node{
						core.View{TestID: "tall-content", Style: core.Style{Height: core.Pt(1200)}},
					},
					Footer: []core.Node{ui.Button{Text: "关闭", Variant: ui.ButtonSecondary, OnPress: func() {}, TestID: "tall-close"}},
				}),
			},
		}
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	app.WaitFor("id:tall-dialog-body", time.Second)
	app.Find("id:tall-dialog-close")
	body := app.Find("id:tall-dialog-body")
	if h := body.Bounds().Size.Height; h <= 0 || h > dialogBodyMaxHeight {
		t.Fatalf("dialog body height=%v want (0,%v]", h, dialogBodyMaxHeight)
	}
}

func TestPageHeaderToolbarAndCardsFitAt1200x800(t *testing.T) {
	root := func(cx *core.Scope) core.Node {
		return core.View{
			Style: ui.FillRest.Merge(core.Style{Direction: core.Column}),
			Children: []core.Node{
				PageHeader("测试页", "说明文字",
					ui.Button{Text: "动作一", TestID: "header-action-1", OnPress: func() {}},
					ui.Button{Text: "动作二", Variant: ui.ButtonSecondary, TestID: "header-action-2", OnPress: func() {}},
				),
				PageBody(
					SectionCard(SectionCardProps{
						Title: "卡片", Meta: "说明",
						Actions:  []core.Node{ui.Button{Text: "卡片动作", Variant: ui.ButtonSecondary, TestID: "card-action", OnPress: func() {}}},
						Children: []core.Node{core.Text{Content: "正文"}},
						Footer:   []core.Node{ui.Button{Text: "底部动作", TestID: "card-footer-action", OnPress: func() {}}},
						TestID:   "test-card",
					}),
					Toolbar(
						ui.Button{Text: "工具一", TestID: "toolbar-one", OnPress: func() {}},
						ui.Button{Text: "工具二", TestID: "toolbar-two", OnPress: func() {}},
					),
				),
			},
		}
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	app.Find("id:page-header")
	app.Find("text:测试页")
	app.Find("text:说明文字")
	app.Find("id:test-card")
	for _, id := range []string{
		"header-action-1", "header-action-2",
		"card-action", "card-footer-action",
		"toolbar-one", "toolbar-two",
	} {
		view := app.Find("id:" + id)
		frame := view.WindowFrame()
		if frame.Size.Width <= 0 || frame.Size.Height <= 0 {
			t.Fatalf("%s has empty frame %+v", id, frame)
		}
		if frame.Origin.X < -0.5 || frame.Origin.Y < -0.5 || frame.Origin.X+frame.Size.Width > 1200.5 || frame.Origin.Y+frame.Size.Height > 800.5 {
			t.Fatalf("%s frame %+v outside 1200x800", id, frame)
		}
	}
}

func TestDialogHasCustomBandedHeaderBodyFooter(t *testing.T) {
	root := func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node {
			open := core.NewSignal(cx, false)
			return core.View{
				Style: ui.FillRest.Merge(core.Style{Direction: core.Column}),
				Children: []core.Node{
					PageBody(ui.Button{Text: "打开弹窗", TestID: "open-custom-dialog", OnPress: func() { open.Set(true) }}),
					Dialog(DialogProps{
						Open:         open.Get,
						OnOpenChange: func(v bool) { open.Set(v) },
						TestID:       "custom-dialog",
						HeaderTestID: "custom-dialog-header",
						FooterTestID: "custom-dialog-footer",
						BodyTestID:   "custom-dialog-body",
						Title:        "自定义弹窗",
						Eyebrow:      "操作",
						Description:  "这是弹窗说明。",
						Body:         []core.Node{core.View{TestID: "custom-dialog-content", Style: core.Style{Height: core.Pt(120)}}},
						Footer:       []core.Node{ui.Button{Text: "确定", TestID: "custom-dialog-confirm", OnPress: func() { open.Set(false) }}},
						CloseTestID:  "custom-dialog-close",
					}),
				},
			}
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	app.Press("id:open-custom-dialog")
	app.WaitFor("id:custom-dialog", time.Second)
	app.WaitFor("id:custom-dialog-header", time.Second)
	app.WaitFor("id:custom-dialog-footer", time.Second)
	dialog := app.Find("id:custom-dialog")
	header := app.Find("id:custom-dialog-header")
	body := app.Find("id:custom-dialog-body")
	footer := app.Find("id:custom-dialog-footer")
	if body == nil || body.Kind != nsgotest.KindScroll {
		t.Fatalf("dialog body must be the single scroll region, got %+v", body)
	}
	if header.Style.Background == dialog.Style.Background || footer.Style.Background != header.Style.Background {
		t.Fatalf("dialog bands must use a distinct surface: dialog=%v header=%v footer=%v",
			dialog.Style.Background, header.Style.Background, footer.Style.Background)
	}
	if header.Style.Corners.TopLeft != ui.RadiusDialog-1 || header.Style.Corners.BottomLeft != 0 ||
		footer.Style.Corners.BottomLeft != ui.RadiusDialog-1 || footer.Style.Corners.TopLeft != 0 {
		t.Fatalf("dialog bands must follow the concentric dialog radius: header=%+v footer=%+v",
			header.Style.Corners, footer.Style.Corners)
	}
	hf, bf, ff := header.Bounds(), body.Bounds(), footer.Bounds()
	if hf.Origin.Y+hf.Size.Height > bf.Origin.Y+0.5 || bf.Origin.Y+bf.Size.Height > ff.Origin.Y+0.5 {
		t.Fatalf("dialog sections out of order: header=%+v body=%+v footer=%+v", hf, bf, ff)
	}
	app.Find("id:custom-dialog >> text:这是弹窗说明。")
	app.Find("id:custom-dialog-content")
	if app.Exists("id:custom-dialog >> text:操作") == false {
		t.Fatal("dialog eyebrow missing")
	}
	app.Press("id:custom-dialog-confirm")
	app.WaitForGone("id:custom-dialog", time.Second)
}

func TestCardPanelAndInsetHaveDistinctBandedHierarchy(t *testing.T) {
	root := func(cx *core.Scope) core.Node {
		return core.View{
			Style: ui.FillRest.Merge(core.Style{Direction: core.Column, Gap: 24, Padding: core.All(24)}),
			Children: []core.Node{
				SectionCard(SectionCardProps{
					Title: "卡片", Meta: "说明",
					HeaderTestID: "banded-card-header",
					FooterTestID: "banded-card-footer",
					TestID:       "banded-card",
					Children: []core.Node{
						Inset(InsetProps{
							TestID: "banded-card-inset",
							Children: []core.Node{
								core.View{TestID: "banded-card-body", Style: core.Style{Height: core.Pt(24)}},
							},
						}),
					},
					Footer: []core.Node{core.Text{Content: "底部动作"}},
				}),
				Panel(PanelProps{
					Title:        "分区",
					TestID:       "banded-panel",
					HeaderTestID: "banded-panel-header",
					FooterTestID: "banded-panel-footer",
					Children:     []core.Node{core.View{TestID: "banded-panel-body", Style: core.Style{Height: core.Pt(24)}}},
					Footer:       []core.Node{core.Text{Content: "面板底部"}},
				}),
			},
		}
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	card := app.Find("id:banded-card")
	header := app.Find("id:banded-card-header")
	body := app.Find("id:banded-card-body")
	footer := app.Find("id:banded-card-footer")
	if header == nil || body == nil || footer == nil {
		t.Fatal("banded card must render header, body and footer")
	}
	if card.Style.BorderWidth != 1 || card.Style.BorderColor == 0 {
		t.Fatalf("card surface lost semantic border: %+v", card.Style)
	}
	if header.Style.Background == card.Style.Background || footer.Style.Background != header.Style.Background {
		t.Fatalf("card bands must use a distinct surface: card=%v header=%v footer=%v",
			card.Style.Background, header.Style.Background, footer.Style.Background)
	}
	if header.Bounds().Origin.Y >= body.Bounds().Origin.Y || body.Bounds().Origin.Y >= footer.Bounds().Origin.Y {
		t.Fatalf("card sections out of order: header=%+v body=%+v footer=%+v",
			header.Bounds(), body.Bounds(), footer.Bounds())
	}
	if header.Style.Corners.TopLeft != ui.RadiusCard-1 || footer.Style.Corners.BottomLeft != ui.RadiusCard-1 {
		t.Fatalf("card bands must follow concentric outer radius: header=%+v footer=%+v", header.Style.Corners, footer.Style.Corners)
	}
	inset := app.Find("id:banded-card-inset")
	if inset == nil || inset.Style.Background == card.Style.Background || inset.Style.BorderWidth != 1 {
		t.Fatalf("inset must read as a separate recessed surface: inset=%+v", inset)
	}

	panel := app.Find("id:banded-panel")
	panelHeader := app.Find("id:banded-panel-header")
	panelFooter := app.Find("id:banded-panel-footer")
	if panel == nil || panelHeader == nil || panelFooter == nil {
		t.Fatal("panel must render header, body and footer bands")
	}
	if panelHeader.Style.Background == panel.Style.Background || panelFooter.Style.Background != panelHeader.Style.Background {
		t.Fatalf("panel bands must use a distinct surface: panel=%v header=%v footer=%v",
			panel.Style.Background, panelHeader.Style.Background, panelFooter.Style.Background)
	}
}

func TestFieldLabelErrorAndHidden(t *testing.T) {
	root := func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node {
			value := core.NewSignal(cx, "abc")
			errMsg := core.NewSignal(cx, "")
			hidden := core.NewSignal(cx, false)
			return core.View{
				Style: ui.FillRest,
				Children: []core.Node{
					Field(FieldProps{
						Label: "名称", Placeholder: "输入名称", TestID: "field-name",
						Value: value.Get, OnChange: value.Set,
						Error: errMsg.Get, Hidden: hidden.Get,
					}),
					ui.Button{Text: "出错", TestID: "field-error-on", OnPress: func() { errMsg.Set("名称必填") }},
					ui.Button{Text: "隐藏", TestID: "field-hide", OnPress: func() { hidden.Set(true) }},
				},
			}
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	app.Find("id:field-name")
	app.Find("text:名称")
	if app.Exists("id:field-name-error") {
		t.Fatal("error must stay hidden while empty")
	}
	app.Press("id:field-error-on")
	app.WaitFor("id:field-name-error", time.Second)
	app.Find("text:名称必填")
	app.Press("id:field-hide")
	app.WaitForGone("id:field-name", time.Second)
	if app.Exists("id:field-name-error") {
		t.Fatal("hidden field must hide its error")
	}
}

func TestFlatCardAndFormGroupHierarchy(t *testing.T) {
	root := func(cx *core.Scope) core.Node {
		return core.View{
			Style: ui.FillRest.Merge(core.Style{Direction: core.Column, Padding: core.All(20), Gap: 16}),
			Children: []core.Node{
				SectionCard(SectionCardProps{
					Title: "弹窗内卡片", TestID: "flat-card", Flat: true,
					Children: []core.Node{core.View{TestID: "flat-card-body", Style: core.Style{Height: core.Pt(20)}}},
				}),
				SectionCard(SectionCardProps{
					Title: "页面卡片", TestID: "raised-card",
					Children: []core.Node{core.View{TestID: "raised-card-body", Style: core.Style{Height: core.Pt(20)}}},
				}),
				FormGroup(FormGroupProps{
					Title: "基本信息", TestID: "form-group",
					Children: []core.Node{core.View{TestID: "form-group-field", Style: core.Style{Height: core.Pt(24)}}},
				}),
			},
		}
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	flat := app.Find("id:flat-card")
	raised := app.Find("id:raised-card")
	if flat.Style.BorderWidth != 1 || flat.Style.Background == 0 {
		t.Fatalf("flat card must keep surface and border: %+v", flat.Style)
	}
	if flat.Style.Effects != nil {
		t.Fatalf("flat card must not carry elevation effects: %+v", flat.Style.Effects)
	}
	if raised.Style.BorderWidth != 1 || raised.Style.Effects == nil {
		t.Fatalf("page card should keep surface border and elevation: %+v", raised.Style)
	}
	heading := app.Find("id:form-group >> text:基本信息")
	field := app.Find("id:form-group-field")
	headingFrame := heading.WindowFrame()
	fieldFrame := field.WindowFrame()
	if headingFrame.Origin.Y+headingFrame.Size.Height > fieldFrame.Origin.Y+0.5 {
		t.Fatalf("form group heading must sit above its fields: heading=%+v field=%+v", headingFrame, fieldFrame)
	}
}

func TestEmptyStateFillCentersInRemainingArea(t *testing.T) {
	root := func(cx *core.Scope) core.Node {
		return core.View{
			Style:    ui.FillRest.Merge(core.Style{Direction: core.Column}),
			Children: []core.Node{PageHeader("空态测试", "说明"), EmptyStateFill("暂无内容", "empty-fill")},
		}
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	host := app.Find("id:empty-fill").WindowFrame()
	header := app.Find("id:page-header").WindowFrame()
	text := app.Find("text:暂无内容").WindowFrame()
	if host.Origin.Y < header.Origin.Y+header.Size.Height-0.5 || host.Size.Height < 500 {
		t.Fatalf("empty fill should cover the content area below the header: host=%+v header=%+v", host, header)
	}
	hostCenterX := host.Origin.X + host.Size.Width/2
	hostCenterY := host.Origin.Y + host.Size.Height/2
	textCenterX := text.Origin.X + text.Size.Width/2
	textCenterY := text.Origin.Y + text.Size.Height/2
	if math.Abs(float64(hostCenterX-textCenterX)) > 2 || math.Abs(float64(hostCenterY-textCenterY)) > 2 {
		t.Fatalf("empty fill text must center in its area: host=%+v text=%+v", host, text)
	}
}
