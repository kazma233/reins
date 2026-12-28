package providers

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	domain "reins/internal/providers"
	shared "reins/internal/ui/shared"
)

type reasoningSelectSpec struct {
	Levels   []domain.ReasoningLevel
	Value    func() string
	OnChange func(string)
	Label    string
	TestID   string
}

type selectionItem struct {
	ID           string
	Name         string
	Disabled     bool
	DisabledText string
	Reasoning    *reasoningSelectSpec
}

type modelSelectionList struct {
	Items     []selectionItem
	Selected  func() []string
	OnChange  func([]string)
	Loading   func() bool
	EmptyText string
	TestID    string
}

func selectionItemLabel(item selectionItem) string {
	label := item.ID
	if item.Name != "" && item.Name != item.ID {
		label += " · " + item.Name
	}
	if item.Disabled {
		text := item.DisabledText
		if text == "" {
			text = "已存在"
		}
		label += " · " + text
	}
	return label
}

func (l modelSelectionList) Render(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	query := core.NewSignal(cx, "")
	loading := func() bool { return l.Loading != nil && l.Loading() }
	emptyText := l.EmptyText
	if emptyText == "" {
		emptyText = "还没有模型。"
	}
	normalizedQuery := func() string { return strings.TrimSpace(strings.ToLower(query.Get())) }
	visibleItems := func() []selectionItem {
		q := normalizedQuery()
		if q == "" {
			return l.Items
		}
		out := make([]selectionItem, 0)
		for _, item := range l.Items {
			haystack := strings.ToLower(item.ID + " " + item.Name)
			if strings.Contains(haystack, q) {
				out = append(out, item)
			}
		}
		return out
	}
	enabledVisible := func() []selectionItem {
		out := make([]selectionItem, 0)
		for _, item := range visibleItems() {
			if !item.Disabled {
				out = append(out, item)
			}
		}
		return out
	}
	selectedList := func() []string {
		if l.Selected == nil {
			return []string{}
		}
		return l.Selected()
	}
	selectedSet := func() map[string]bool {
		set := map[string]bool{}
		for _, id := range selectedList() {
			set[id] = true
		}
		return set
	}
	selectedCount := func() int {
		set := selectedSet()
		n := 0
		for _, item := range l.Items {
			if !item.Disabled && set[item.ID] {
				n++
			}
		}
		return n
	}
	selectableCount := func() int {
		n := 0
		for _, item := range l.Items {
			if !item.Disabled {
				n++
			}
		}
		return n
	}
	allVisibleSelected := func() bool {
		enabled := enabledVisible()
		if len(enabled) == 0 {
			return false
		}
		set := selectedSet()
		for _, item := range enabled {
			if !set[item.ID] {
				return false
			}
		}
		return true
	}
	applySelection := func(set map[string]bool) {
		next := make([]string, 0)
		for _, item := range l.Items {
			if set[item.ID] {
				next = append(next, item.ID)
			}
		}
		if l.OnChange != nil {
			l.OnChange(next)
		}
	}
	toggle := func(item selectionItem, checked bool) {
		if item.Disabled || loading() {
			return
		}
		set := selectedSet()
		if checked {
			set[item.ID] = true
		} else {
			delete(set, item.ID)
		}
		applySelection(set)
	}
	selectVisible := func() {
		if loading() {
			return
		}
		set := selectedSet()
		for _, item := range enabledVisible() {
			set[item.ID] = true
		}
		applySelection(set)
	}
	clearAll := func() {
		if loading() {
			return
		}
		if l.OnChange != nil {
			l.OnChange([]string{})
		}
	}

	toolbar := shared.ToolbarRow(
		ui.Input{
			Value: query.Get, OnChange: query.Set, Placeholder: "搜索模型 ID 或名称", Label: "搜索模型",
			Disabled: loading, TestID: "model-selection-search",
			Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(140)},
		},
		core.Text{TestID: "model-selection-count", ContentFunc: func() string {
			return "已选 " + itoa(selectedCount()) + " / " + itoa(selectableCount())
		}, MaxLines: 1, Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)},
		ui.Button{
			Text: "全选", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "model-selection-select-all",
			Disabled: func() bool { return loading() || len(enabledVisible()) == 0 || allVisibleSelected() },
			OnPress:  selectVisible,
		},
		ui.Button{
			Text: "清空", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "model-selection-clear",
			Disabled: func() bool { return loading() || selectedCount() == 0 },
			OnPress:  clearAll,
		},
	)
	list := core.Dynamic(func(cx *core.Scope) core.Node {
		visible := visibleItems()
		if len(visible) == 0 {
			text := emptyText
			if normalizedQuery() != "" {
				text = "没有匹配的模型。"
			}
			return shared.EmptyState(text, "model-selection-empty")
		}
		rows := make([]core.Node, 0, len(visible))
		for _, item := range visible {
			it := item
			rowChildren := []core.Node{ui.Checkbox{
				Text: selectionItemLabel(it),
				Checked: func() bool {
					if it.Disabled {
						return true
					}
					return selectedSet()[it.ID]
				},
				Disabled: func() bool { return loading() || it.Disabled },
				OnChange: func(checked bool) { toggle(it, checked) },
				TestID:   "model-selection-item-" + it.ID,
				Style:    core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
			}}
			if reasoning := it.Reasoning; reasoning != nil && len(reasoning.Levels) > 0 && reasoning.Value != nil {
				options := make([]ui.Option[string], 0, len(reasoning.Levels))
				for _, level := range reasoning.Levels {
					options = append(options, ui.Option[string]{
						Value: string(level),
						Label: reasoningLevelOptionLabel(level),
					})
				}
				label := reasoning.Label
				if label == "" {
					label = modelReasoningLevelLabel(it.ID)
				}
				rowChildren = append(rowChildren, ui.Select[string]{
					Options:  options,
					Value:    reasoning.Value,
					OnChange: reasoning.OnChange,
					Disabled: func() bool { return loading() || it.Disabled },
					Label:    label,
					TestID:   reasoning.TestID,
					Style:    core.Style{Width: core.Pt(180), FlexShrink: core.NoShrink},
				})
			}
			rows = append(rows, core.View{
				Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, MinWidth: core.Pt(0)},
				Children: rowChildren,
			})
		}
		return shared.StackGap(4, rows...)
	})
	testID := l.TestID
	if testID == "" {
		testID = "model-selection"
	}
	return shared.FlatCard([]core.Node{toolbar, list}, testID)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
