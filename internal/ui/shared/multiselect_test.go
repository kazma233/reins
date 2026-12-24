package shared

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestUI08SelectAndMultiSelectBehavior(t *testing.T) {
	var selectValue *core.Signal[string]
	var selectDisabled *core.Signal[bool]
	var multiValue *core.Signal[[]string]
	var multiDisabled *core.Signal[bool]
	root := func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node {
			selectValue = core.NewSignal(cx, "")
			selectDisabled = core.NewSignal(cx, false)
			multiValue = core.NewSignalFunc(cx, []string{}, nil)
			multiDisabled = core.NewSignal(cx, false)
			return core.View{
				Style: ui.FillRest.Merge(core.Style{Direction: core.Column, Padding: core.All(24), Gap: 12}),
				Children: []core.Node{
					ui.Select[string]{
						Options: []ui.Option[string]{
							{Value: "a", Label: "A", TestID: "ui08-select-option-a"},
							{Value: "b", Label: "B", Disabled: func() bool { return true }, TestID: "ui08-select-option-b"},
						},
						Value: selectValue.Get, OnChange: selectValue.Set,
						Placeholder: "请选择", Label: "单选测试", TestID: "ui08-select",
						Disabled: selectDisabled.Get,
						Style:    core.Style{Width: core.Pt(220)},
					},
					core.Text{TestID: "ui08-select-value", ContentFunc: func() string { return "value=" + selectValue.Get() }},
					MultiSelect[string]{
						Options: []MultiSelectOption[string]{
							{Value: "a", Label: "A", Summary: "a", TestID: "ui08-multi-option-a"},
							{Value: "b", Label: "B", TestID: "ui08-multi-option-b"},
							{Value: "c", Label: "C", TestID: "ui08-multi-option-c"},
						},
						Value: multiValue.Get, OnChange: multiValue.Set,
						Placeholder: "未设置", Label: "多选测试", TestID: "ui08-multi",
						Disabled: multiDisabled.Get, Style: core.Style{AlignSelf: core.AlignStart},
					},
					MultiSelect[string]{
						Options: []MultiSelectOption[string]{
							{Value: "a", Label: "A", TestID: "ui08-disabled-option-a"},
						},
						Value: func() []string { return nil }, OnChange: func([]string) {},
						Placeholder: "未设置", Label: "禁用多选", TestID: "ui08-multi-disabled",
						Disabled: multiDisabled.Get, Style: core.Style{AlignSelf: core.AlignStart},
					},
					ui.Button{Text: "面板外", TestID: "ui08-outside", OnPress: func() {}},
				},
			}
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	// Select：选中更新、禁用项不可选、disabled 整体不可打开。
	app.Press("id:ui08-select")
	app.WaitFor("id:ui08-select-option-a", time.Second)
	options := app.Query("role:option")
	if len(options) != 2 || !options[1].Props.Disabled || options[0].Props.Disabled {
		t.Fatalf("select option disabled props = %+v", options)
	}
	app.Press("id:ui08-select-option-a")
	app.WaitFor("id:ui08-select >> text:A", time.Second)
	if got := app.Find("id:ui08-select-value").Text; got != "value=a" {
		t.Fatalf("select value = %q", got)
	}
	app.Post(func() { selectDisabled.Set(true) })
	app.Settle()
	if !app.Find("id:ui08-select").Props.Disabled {
		t.Fatal("disabled Select must report disabled")
	}

	// MultiSelect：摘要按 options 顺序、勾选立即生效、面板内点击不关闭、外点关闭。
	if !app.Exists("id:ui08-multi-popover >> text:未设置") {
		t.Fatal("MultiSelect placeholder missing")
	}
	app.Press("id:ui08-multi-popover")
	app.WaitFor("id:ui08-multi-option-a", time.Second)
	app.Press("id:ui08-multi-option-c")
	app.WaitUntil(time.Second, func() bool { return app.Exists("id:ui08-multi-popover >> text:C") })
	if !app.Exists("id:ui08-multi-option-a") {
		t.Fatal("pressing a panel checkbox closed the MultiSelect panel")
	}
	app.Press("id:ui08-multi-option-a")
	app.WaitUntil(time.Second, func() bool { return app.Exists("id:ui08-multi-popover >> text:a / C") })
	app.Press("id:ui08-multi-option-b")
	app.WaitUntil(time.Second, func() bool { return app.Exists("id:ui08-multi-popover >> text:a / B / C") })
	app.Press("id:ui08-multi-option-a")
	app.WaitUntil(time.Second, func() bool { return app.Exists("id:ui08-multi-popover >> text:B / C") })
	if !app.Exists("id:ui08-multi-option-b") {
		t.Fatal("panel should stay open while toggling options")
	}
	app.Press("id:ui08-outside")
	app.WaitForGone("id:ui08-multi-option-b", time.Second)
	if app.Exists("id:ui08-multi-popover >> text:B / C") != true {
		t.Fatal("selection summary should survive closing the panel")
	}

	// Disabled MultiSelect 不可打开/勾选。
	app.Post(func() { multiDisabled.Set(true) })
	app.Settle()
	if !app.Find("id:ui08-multi-disabled-popover").Props.Disabled {
		t.Fatal("disabled MultiSelect trigger must report disabled")
	}
	if app.Exists("id:ui08-disabled-option-a") {
		t.Fatal("disabled MultiSelect must not expose options")
	}
}

func TestUI09CheckboxIndeterminate(t *testing.T) {
	var checked *core.Signal[bool]
	var mixed *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node {
			checked = core.NewSignal(cx, false)
			mixed = core.NewSignal(cx, true)
			return core.View{Style: ui.FillRest.Merge(core.Style{Padding: core.All(24)}), Children: []core.Node{
				ui.Checkbox{
					Text: "全选", Label: "全选",
					Checked: checked.Get, Indeterminate: mixed.Get,
					OnChange: func(next bool) {
						checked.Set(next)
						mixed.Set(false)
					},
					TestID: "ui09-checkbox",
				},
			}}
		})
	}, nsgotest.Size(1200, 800), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	view := app.Find("id:ui09-checkbox")
	if view == nil || view.Props.Checked || !view.Props.Indeterminate || view.Props.Label != "全选" {
		t.Fatalf("indeterminate checkbox props = %+v", view)
	}
	app.Press("id:ui09-checkbox")
	app.WaitUntil(time.Second, func() bool {
		v := app.Find("id:ui09-checkbox")
		return v != nil && v.Props.Checked && !v.Props.Indeterminate
	})
}
