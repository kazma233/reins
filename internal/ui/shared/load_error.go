package shared

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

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
