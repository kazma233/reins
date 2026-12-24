package shared

import (
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// MultiSelectOption 是多选下拉的一项；Summary 仅供触发区摘要展示，空时回退 Label。
type MultiSelectOption[T comparable] struct {
	Value    T
	Label    string
	Summary  string
	Disabled func() bool
	TestID   string
}

// MultiSelectProps 配置共享多选下拉：选中集合受控，回调始终按选项顺序回写。
type MultiSelectProps[T comparable] struct {
	Options     []MultiSelectOption[T]
	Value       func() []T
	OnChange    func([]T)
	Placeholder string
	Label       string
	TestID      string
	Disabled    func() bool
	Placement   core.Placement
	Align       core.Align
	Style       core.Style
}

// MultiSelect 是触发区摘要 + 勾选面板的多选下拉，面板交互与翻转交给 NSGo Popover。
type MultiSelect[T comparable] struct{ MultiSelectProps[T] }

func optionSelected[T comparable](selected []T, value T) bool {
	for _, item := range selected {
		if item == value {
			return true
		}
	}
	return false
}

func optionDisabled[T comparable](option MultiSelectOption[T]) bool {
	return option.Disabled != nil && option.Disabled()
}

// Render implements core.Node.
func (m MultiSelect[T]) Render(cx *core.Scope) core.Node {
	open := core.NewSignal(cx, false)
	placeholder := strings.TrimSpace(m.Placeholder)
	if placeholder == "" {
		placeholder = "未设置"
	}
	label := strings.TrimSpace(m.Label)
	if label == "" {
		label = placeholder
	}
	disabled := func() bool {
		return (m.Disabled != nil && m.Disabled()) || len(m.Options) == 0
	}
	value := func() []T {
		if m.Value == nil {
			return nil
		}
		return m.Value()
	}
	summary := func() string {
		selected := value()
		if len(selected) == 0 {
			return placeholder
		}
		parts := make([]string, 0, len(selected))
		for _, option := range m.Options {
			if !optionSelected(selected, option.Value) {
				continue
			}
			text := strings.TrimSpace(option.Summary)
			if text == "" {
				text = option.Label
			}
			if text != "" {
				parts = append(parts, text)
			}
		}
		if len(parts) == 0 {
			return placeholder
		}
		return strings.Join(parts, " / ")
	}
	trigger := ui.Button{
		TextFunc: summary, Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
		Label: label, Disabled: disabled, TestID: m.TestID, Style: m.Style,
	}
	options := make([]core.Node, 0, len(m.Options))
	for index, option := range m.Options {
		optionCopy := option
		optionIndex := index
		optionID := optionCopy.TestID
		if optionID == "" {
			optionID = m.TestID + "-option-" + strconv.Itoa(optionIndex)
		}
		options = append(options, ui.Checkbox{
			Text:     optionCopy.Label,
			Label:    optionCopy.Label,
			Checked:  func() bool { return optionSelected(value(), optionCopy.Value) },
			Disabled: func() bool { return disabled() || optionDisabled(optionCopy) },
			OnChange: func(checked bool) {
				if disabled() || optionDisabled(optionCopy) {
					return
				}
				selected := value()
				set := make(map[T]bool, len(selected))
				for _, item := range selected {
					set[item] = true
				}
				if checked {
					set[optionCopy.Value] = true
				} else {
					delete(set, optionCopy.Value)
				}
				ordered := make([]T, 0, len(set))
				for _, item := range m.Options {
					if set[item.Value] {
						ordered = append(ordered, item.Value)
					}
				}
				if m.OnChange != nil {
					m.OnChange(ordered)
				}
			},
			TestID: optionID,
		})
	}
	return ui.Popover{
		Open: open.Get,
		OnOpenChange: func(next bool, _ base.Reason) {
			if next && disabled() {
				return
			}
			open.Set(next)
		},
		Trigger:   trigger,
		Placement: m.Placement,
		Align:     m.Align,
		TestID:    m.TestID + "-popover",
		Children:  options,
	}
}
