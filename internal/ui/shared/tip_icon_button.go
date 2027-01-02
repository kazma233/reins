package shared

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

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
