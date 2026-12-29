package shared

import (
	"math"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type Tone int

const (
	ToneNeutral Tone = iota
	ToneAccent
	ToneSuccess
	ToneWarn
	ToneDanger
)

func badgeVariant(tone Tone) ui.BadgeVariant {
	switch tone {
	case ToneAccent:
		return ui.BadgeAccent
	case ToneSuccess:
		return ui.BadgeSuccess
	case ToneWarn:
		return ui.BadgeWarn
	case ToneDanger:
		return ui.BadgeDanger
	default:
		return ui.BadgeNeutral
	}
}

func Badge(text string, tone Tone) core.Node {
	return ui.Badge{Text: text, Variant: badgeVariant(tone)}
}

func BadgeFunc(text func() string, tone func() Tone, testID string) core.Node {
	return ui.Badge{TextFunc: text, VariantFunc: func() ui.BadgeVariant { return badgeVariant(tone()) }, TestID: testID}
}

func BadgeTestID(text string, tone Tone, testID string) core.Node {
	return ui.Badge{Text: text, Variant: badgeVariant(tone), TestID: testID}
}

// BusyButtonMinWidth 估算 Busy 态（spinner + gap + label）所需宽度；
// 作为 Style.MinWidth 传给带 BusyLabel 的按钮，避免忙碌标签更宽时按钮跳宽。
func BusyButtonMinWidth(size ui.Size, busyLabel string) core.Length {
	font, inset, glyph := 13.0, 14.0, 14.0
	switch size {
	case ui.SizeSmall:
		font, inset, glyph = 12, 10, 12
	case ui.SizeLarge:
		font, inset, glyph = 14, 18, 16
	}
	width := 2*inset + glyph + 6
	for _, r := range busyLabel {
		if r <= 0x7f {
			width += 0.62 * font
		} else {
			width += font
		}
	}
	return core.Pt(core.Points(math.Ceil(width)) + 1)
}

// ResultBadge 保留为共享组件供兼容/测试，生产界面不再使用（操作结果走应用内通知）。
func ResultBadge(text string, tone Tone, testID string) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		icon := lucide.Check
		iconTone := colors.Up
		if tone != ToneSuccess {
			icon = lucide.X
			iconTone = colors.Danger
		}
		trigger := core.View{
			TestID:    testID,
			Role:      core.RoleStatus,
			Label:     text,
			Focusable: func() bool { return true },
			Style:     core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
			StyleFunc: func() core.Style {
				return core.Style{FocusVisible: ui.FocusRing(2)}
			},
			Children: []core.Node{
				core.Icon{SVGFunc: icon, Style: core.Style{Width: core.Pt(12), Height: core.Pt(12)}, StyleFunc: func() core.Style { return core.Style{Color: iconTone()} }},
				ui.Badge{Text: text, Variant: badgeVariant(tone)},
			},
		}
		return Tooltip{
			Text: text, Placement: core.PlaceTop, Trigger: trigger,
			TestID: testID + "-tooltip", BubbleTestID: testID + "-tooltip-bubble",
		}
	})
}

func FieldError(message string, testID string) core.Node {
	if message == "" {
		return core.Group(nil)
	}
	return core.Text{TestID: testID, Role: core.RoleAlert, Content: message, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorDanger})}
}

func FieldErrorFunc(message func() string, testID string) core.Node {
	if message == nil {
		return core.Group(nil)
	}
	return core.Show{
		When: func() bool { return message() != "" },
		Then: func(*core.Scope) core.Node {
			return core.Text{TestID: testID, Role: core.RoleAlert, ContentFunc: message, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorDanger})}
		},
	}
}

// LoadErrorBox shows an inline error with an explicit retry.
func LoadErrorBox(message func() string, retrying func() bool, retryLabel string, onRetry func(), testID string) core.Node {
	if message == nil {
		return core.Group(nil)
	}
	if retryLabel == "" {
		retryLabel = "重试"
	}
	retryingFn := func() bool { return retrying != nil && retrying() }
	return core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		return core.Show{
			When: func() bool { return message() != "" },
			Then: func(cx *core.Scope) core.Node {
				messageText := core.Text{
					ContentFunc: message, Style: ui.TypeBody.Merge(core.Style{
						FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0),
					}).Merge(core.Style{Color: core.ColorDanger}),
				}
				children := []core.Node{messageText}
				if onRetry != nil {
					children = append(children, ui.Button{
						Text: retryLabel, Size: ui.SizeSmall, Variant: ui.ButtonDanger,
						Disabled:  retryingFn,
						Busy:      retryingFn,
						BusyLabel: "重试中…",
						Style:     core.Style{MinWidth: BusyButtonMinWidth(ui.SizeSmall, "重试中…")},
						OnPress:   onRetry,
						TestID:    testID + "-retry",
					})
				}
				return core.View{
					TestID: testID,
					Role:   core.RoleAlert,
					Style: core.Style{
						Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12,
						Padding: core.Symmetric(8, 12), CornerRadius: ui.RadiusControl, BorderWidth: 1,
					},
					StyleFunc: func() core.Style {
						return core.Style{Background: ui.TintsOf(cx).Danger(), BorderColor: colors.Danger()}
					},
					Children: children,
				}
			},
		}
	})
}

func InfoTip(text string) core.Node {
	return InfoTipFunc(func() string { return text })
}

func InfoTipFunc(text func() string) core.Node {
	if text == nil {
		return core.Group(nil)
	}
	return Tooltip{
		TextFunc: text,
		Trigger: TipIconButton(TipIconProps{
			Icon:      lucide.Info,
			LabelFunc: func() string { return "说明：" + text() },
			Size:      22,
			IconSize:  14,
		}),
	}
}

// TipIconProps configures the pressable icon placed inside a shared.Tooltip.
// 它不自带 tooltip：NSGo 0.8 只显示嵌套 tooltip 拥有者中最内层的那个，
// 内层 ui.IconButton tooltip 会遮住外层 shared.Tooltip 气泡。
type TipIconProps struct {
	Icon      func() *core.SVG
	LabelFunc func() string
	Size      core.Points
	IconSize  core.Points
	Tint      func() core.Color
	TestID    string
}

// TipIconButton renders a ghost icon button for use as a Tooltip trigger.
func TipIconButton(p TipIconProps) core.Node {
	size := p.Size
	if size == 0 {
		size = 28
	}
	iconSize := p.IconSize
	if iconSize == 0 {
		iconSize = size * 0.6
	}
	icon := core.Icon{
		SVGFunc: p.Icon,
		Style:   core.Style{Width: core.Pt(iconSize), Height: core.Pt(iconSize)},
	}
	if p.Tint != nil {
		icon.StyleFunc = func() core.Style { return core.Style{Color: p.Tint()} }
	}
	return base.Button{
		TestID:    p.TestID,
		LabelFunc: p.LabelFunc,
		Style: core.Style{
			Width: core.Pt(size), Height: core.Pt(size), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			CornerRadius: ui.RadiusControl, Color: core.ColorText, FocusVisible: ui.FocusRing(-2), Disabled: ui.Dimmed(),
			Hover:  &core.Style{Background: ui.Alpha(core.ColorText, 0.08)},
			Active: &core.Style{Background: ui.Alpha(core.ColorText, 0.14)},
		},
		Children: []core.Node{icon},
	}
}

// FieldProps configures a labeled input field with optional static tip and
// inline semantic error text.
type FieldProps struct {
	Label       string
	Tip         string
	Placeholder string
	TestID      string
	Value       func() string
	OnChange    func(string)
	OnBlur      func()
	OnSubmit    func(string)
	Error       func() string
	Disabled    func() bool
	Readonly    bool
	Multiline   bool
	MinHeight   core.Points
	// Height fixes a multiline field's height so overflow scrolls inside it.
	Height core.Points
	Hidden func() bool
}

// Field renders a label row (with optional InfoTip), a ui.Input and its
// inline FieldError. The error clears when the caller's state clears it.
func Field(p FieldProps) core.Node {
	build := func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		disabled := p.Disabled
		if disabled == nil {
			disabled = func() bool { return false }
		}
		children := make([]core.Node, 0, 3)
		if p.Label != "" || p.Tip != "" {
			labelChildren := make([]core.Node, 0, 2)
			if p.Label != "" {
				labelChildren = append(labelChildren, tokenText(p.Label, ui.TypeLabel, colors.Text))
			}
			if p.Tip != "" {
				labelChildren = append(labelChildren, InfoTip(p.Tip))
			}
			children = append(children, core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4}, Children: labelChildren})
		}
		input := ui.Input{
			Value: p.Value, OnChange: p.OnChange, Placeholder: p.Placeholder,
			Label: p.Label, TestID: p.TestID, Disabled: disabled,
			Readonly: p.Readonly, Multiline: p.Multiline, OnSubmit: p.OnSubmit, OnBlur: p.OnBlur,
			Invalid: func() bool { return p.Error != nil && p.Error() != "" },
		}
		if p.Multiline {
			style := core.Style{}
			if p.Height > 0 {
				style.Height = core.Pt(p.Height)
			} else {
				minHeight := p.MinHeight
				if minHeight == 0 {
					minHeight = 84
				}
				style.MinHeight = core.Pt(minHeight)
			}
			input.Style = style
		}
		children = append(children, input)
		if p.Error != nil {
			children = append(children, FieldErrorFunc(p.Error, p.TestID+"-error"))
		}
		return core.View{Style: core.Style{Gap: 4}, Children: children}
	}
	if p.Hidden != nil {
		return core.Show{When: func() bool { return !p.Hidden() }, Then: build}
	}
	return core.Func(build)
}

// LabeledInput wraps a field label, input and inline error.
func LabeledInput(label, placeholder string, value func() string, onChange func(string), errMsg func() string, disabled func() bool, testID string) core.Node {
	return Field(FieldProps{
		Label: label, Placeholder: placeholder, Value: value, OnChange: onChange,
		Error: errMsg, Disabled: disabled, TestID: testID,
	})
}

// SecretInput masks the value by default and offers an explicit reveal toggle.
func SecretInput(value func() string, onChange func(string), label, placeholder, testID string, disabled func() bool) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		shown := core.NewSignal(cx, false)
		colors := ui.ColorsOf(cx)
		children := make([]core.Node, 0, 2)
		if label != "" {
			children = append(children, tokenText(label, ui.TypeLabel, colors.Text))
		}
		children = append(children, core.View{
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
			Children: []core.Node{
				// MaskedFunc 让显隐切换原地更新输入框的遮蔽态，不重建节点，焦点与光标保持。
				ui.Input{
					Value: value, OnChange: onChange, MaskedFunc: func() bool { return !shown.Get() },
					Placeholder: placeholder, Label: label, Disabled: disabled, TestID: testID,
					Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0)},
				},
				ui.IconButton{
					Icon: func() *core.SVG {
						if shown.Get() {
							return lucide.EyeOff()
						}
						return lucide.Eye()
					},
					LabelFunc: func() string {
						if shown.Get() {
							return "隐藏密钥"
						}
						return "显示密钥"
					},
					Disabled: disabled,
					OnPress:  func() { shown.Set(!shown.GetUntracked()) },
					TestID:   testID + "-toggle",
				},
			},
		})
		return core.View{Style: core.Style{Gap: 4}, Children: children}
	})
}
