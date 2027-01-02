package shared

import (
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
