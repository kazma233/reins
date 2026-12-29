package shared

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// NumberFieldProps configures a nullable numeric field with the same label and
// inline error layout as Field. The value is nil while the field is empty.
type NumberFieldProps struct {
	Label       string
	Tip         string
	Placeholder string
	TestID      string
	Value       func() *float64
	OnChange    func(*float64)
	Min         func() *float64
	Max         func() *float64
	Step        float64
	// Snap rounds committed values to Precision (or Step when Precision is 0).
	Snap      bool
	Precision float64
	Disabled  func() bool
	Error     func() string
}

// NumberField renders shared.Field's label/error layout around base.NumberInput,
// which keeps nullable values; ui.NumberInput always maps empty to zero.
func NumberField(p NumberFieldProps) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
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
		step := p.Step
		if step <= 0 {
			step = 1
		}
		input := base.NumberInput{
			Value: p.Value, OnChange: p.OnChange, Min: p.Min, Max: p.Max,
			Step: func() float64 { return step }, Snap: p.Snap, Precision: p.Precision,
			Placeholder: func() string { return p.Placeholder },
			Disabled:    disabled,
			Invalid:     func() bool { return p.Error != nil && p.Error() != "" },
			Label:       p.Label, TestID: p.TestID,
			ControlsRight: true,
			InputStyle: ui.TypeBody.Merge(core.Style{
				FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(32), Padding: core.Symmetric(0, 10),
			}),
		}
		input.InputStyleFunc = func() core.Style {
			return core.Style{
				Color: colors.Text(), PlaceholderColor: colors.Faint(),
				SelectionColor: cx.Palette().Selection, CaretColor: colors.Accent(),
			}
		}
		input.Style = core.Style{
			Direction: core.Row, AlignItems: core.AlignStretch, Width: core.Pct(100),
			Height: core.Pt(ui.ButtonHeight), CornerRadius: ui.RadiusControl, BorderWidth: 1, Overflow: core.Hidden,
		}
		input.StyleFunc = func() core.Style {
			return core.Style{
				Background: colors.Field(), BorderColor: colors.FieldBorder(),
				Hover:    &core.Style{BorderColor: ui.Mix(colors.FieldBorder(), colors.Text(), 0.25)},
				Focus:    &core.Style{BorderColor: colors.Accent()},
				Disabled: &core.Style{Opacity: core.Alpha(0.5), Background: colors.Inset(), BorderColor: colors.Border()},
			}
		}
		face := core.Style{
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			FlexGrow: 1, FlexBasis: core.Pt(0), Width: core.Pt(22), Borders: core.Edges{Left: 1},
		}
		input.IncrementButton = core.Icon{SVGFunc: lucide.ChevronUp, Style: core.Style{Width: core.Pt(14), Height: core.Pt(14)}}
		input.DecrementButton = core.Icon{SVGFunc: lucide.ChevronDown, Style: core.Style{Width: core.Pt(14), Height: core.Pt(14)}}
		input.IncrementButtonStyle = face
		input.DecrementButtonStyle = face.Merge(core.Style{Borders: core.Edges{Left: 1, Top: 1}})
		input.ButtonLook = func() core.Style {
			now := colors.Now()
			return core.Style{
				Color: now.Muted, BorderColors: core.EdgeColors{Left: now.Line, Top: now.Line},
				Hover: &core.Style{Background: now.Hover, Color: now.Text}, Active: &core.Style{Background: now.Pressed},
				FocusVisible: ui.FocusRing(-2), Disabled: &core.Style{Color: now.Faint, Background: core.Transparent},
			}
		}
		children = append(children, input)
		if p.Error != nil {
			children = append(children, FieldErrorFunc(p.Error, p.TestID+"-error"))
		}
		return core.View{Style: core.Style{Gap: 4}, Children: children}
	})
}
