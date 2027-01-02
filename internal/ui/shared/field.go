package shared

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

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
