package shared

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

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
