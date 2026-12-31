package providers

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// profileTag：DSH 目标条目的 profile name tag，只显示 profile 名。非 DSH/空
// profile 不渲染节点（各调用点仍可把它直接拼进 children）。
func profileTag(target providerTarget, testID string) core.Node {
	if target.Profile == "" {
		return core.Group(nil)
	}
	return core.View{
		TestID: testID,
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter,
			Padding: core.Symmetric(2, 8), CornerRadius: ui.RadiusCard, BorderWidth: 1,
			Background: core.ColorSurface, BorderColor: ui.ColorLine,
			FlexShrink: core.NoShrink,
		},
		Children: []core.Node{
			core.Text{
				Content: target.Profile, Style: ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium}).Merge(core.Style{Color: core.ColorText}),
			},
		},
	}
}
