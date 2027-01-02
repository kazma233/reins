package workspace

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
)

// pressableStateStyle adds NSGo hover/pressed/focus/disabled state styles to a
// custom pressable surface. NSGo reports hover only for hover-capable pointers,
// so touch devices never latch a hover state.
func pressableStateStyle(cx *core.Scope) func() core.Style {
	colors := ui.ColorsOf(cx)
	return func() core.Style {
		return core.Style{
			CornerRadius: ui.RadiusInset,
			Hover:        &core.Style{Background: colors.Hover()},
			Active:       &core.Style{Background: colors.Pressed()},
			FocusVisible: ui.FocusRing(-2),
			Disabled:     ui.Dimmed(),
		}
	}
}

// confirmFooter builds the standard cancel/confirm pair for confirmation
// dialogs that need dynamic labels or extra body content on top of
// shared.Dialog. It preserves the shared dialog-cancel / dialog-confirm IDs
// and blocks both actions while busy; the busy width is reserved so the
// button keeps its width when its label changes.
func confirmFooter(busy func() bool, danger bool, restingLabel func() string, busyLabel string, onCancel, onConfirm func()) []core.Node {
	isBusy := func() bool { return busy != nil && busy() }
	variant := ui.ButtonPrimary
	if danger {
		variant = ui.ButtonDanger
	}
	return []core.Node{
		ui.Button{
			Text: "取消", Variant: ui.ButtonSecondary,
			TestID:   "dialog-cancel",
			Disabled: isBusy,
			OnPress: func() {
				if !isBusy() && onCancel != nil {
					onCancel()
				}
			},
		},
		ui.Button{
			TextFunc: restingLabel, BusyLabel: busyLabel, Variant: variant,
			TestID:   "dialog-confirm",
			Disabled: isBusy,
			Busy:     isBusy,
			Style:    core.Style{MinWidth: shared.BusyButtonMinWidth(ui.SizeDefault, busyLabel)},
			OnPress: func() {
				if !isBusy() && onConfirm != nil {
					onConfirm()
				}
			},
		},
	}
}
