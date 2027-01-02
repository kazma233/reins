package workspace

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
)

// choiceChip renders a compact single-choice option used by option panels
// (format, transport, import kind): selected uses accent tint, accent border
// and text with a filled dot, while unselected stays on surface with a line
// border and hollow dot. Pressed gives it toggle semantics for assistive
// technology.
func choiceChip(testID, label string, selected, disabled func() bool, onSelect func()) core.Node {
	if disabled == nil {
		disabled = func() bool { return false }
	}
	return core.Func(func(cx *core.Scope) core.Node {
		return core.View{
			TestID:   testID,
			Role:     core.RoleButton,
			Label:    label,
			Pressed:  selected,
			Disabled: disabled,
			OnPress: func(core.PressEvent) {
				if disabled() {
					return
				}
				onSelect()
			},
			Style:     choiceChipBaseStyle(),
			StyleFunc: choiceChipStyleFunc(cx, selected),
			Children:  choiceChipChildren(cx, label, selected),
		}
	})
}

// choiceChipFace 只渲染 choiceChip 的外观，供 base.Popover 等自带语义的
// 触发器作为内容使用，避免复制样式。
func choiceChipFace(label string, selected func() bool) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		return core.View{
			Style:     choiceChipBaseStyle(),
			StyleFunc: choiceChipStyleFunc(cx, selected),
			Children:  choiceChipChildren(cx, label, selected),
		}
	})
}

func choiceChipBaseStyle() core.Style {
	return core.Style{
		Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6,
		Height: core.Pt(28), Padding: core.Symmetric(0, 10),
		CornerRadius: ui.RadiusControl, BorderCurve: core.BorderCurveContinuous,
		BorderWidth: 1, Cursor: core.CursorPointer, MinWidth: core.Pt(0),
	}
}

func choiceChipStyleFunc(cx *core.Scope, selected func() bool) func() core.Style {
	return func() core.Style {
		c := ui.ColorsOf(cx)
		if selected() {
			tint := ui.TintsOf(cx).Accent()
			return core.Style{
				Background: tint, BorderColor: c.Accent(),
				Hover:        &core.Style{Background: tint, BorderColor: c.Accent()},
				Active:       &core.Style{Background: tint, BorderColor: c.Accent()},
				FocusVisible: ui.FocusRing(2),
				Disabled:     ui.Dimmed(),
			}
		}
		return core.Style{
			Background:   c.Surface(),
			BorderColor:  c.Line(),
			Hover:        &core.Style{Background: c.Hover(), BorderColor: c.Border()},
			Active:       &core.Style{Background: c.Pressed()},
			FocusVisible: ui.FocusRing(2),
			Disabled:     ui.Dimmed(),
		}
	}
}

func choiceChipChildren(cx *core.Scope, label string, selected func() bool) []core.Node {
	return []core.Node{
		core.View{
			Style: core.Style{Width: core.Pt(6), Height: core.Pt(6), CornerRadius: ui.RadiusFull, BorderWidth: 1},
			StyleFunc: func() core.Style {
				c := ui.ColorsOf(cx)
				if selected() {
					return core.Style{Background: c.Accent(), BorderColor: c.Accent()}
				}
				return core.Style{Background: core.Transparent, BorderColor: c.Border()}
			},
		},
		core.Text{
			Content: label, MaxLines: 1, Style: ui.TypeLabel,
			StyleFunc: func() core.Style {
				if selected() {
					return core.Style{Color: ui.ColorsOf(cx).Accent()}
				}
				return core.Style{Color: ui.ColorsOf(cx).Text()}
			},
		},
	}
}

// toolChoiceChip wraps a tool choice chip with its hover tip (disabled reason
// or preset path) and the shared tool-tip TestID convention.
func toolChoiceChip(testPrefix, key, label string, selected, disabled func() bool, tip string, onSelect func()) core.Node {
	return shared.Tooltip{
		Text:         tip,
		BubbleTestID: testPrefix + "-tool-tip-" + key,
		Trigger:      choiceChip(testPrefix+"-tool-"+key, label, selected, disabled, onSelect),
	}
}

// choiceGroup lays choice chips in a wrapping row and names the set for
// assistive technology.
func choiceGroup(label string, children ...core.Node) core.Node {
	return core.View{
		Role:     core.RoleGroup,
		Label:    label,
		Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8, MinWidth: core.Pt(0)},
		Children: children,
	}
}
