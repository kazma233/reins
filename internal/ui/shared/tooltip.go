package shared

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

const (
	tooltipShowDelay = 500 * time.Millisecond
	tooltipHideDelay = 120 * time.Millisecond
)

// Tooltip is the shared hover/focus hint around a trigger. It keeps NSGo's
// core hint hooks (hover delay, focus, accessibility description and Escape)
// but draws an interactive floating bubble of its own, so the pointer can move
// into the bubble to keep reading and a tooltip inside a dialog consumes the
// first Escape before the dialog does.
type Tooltip struct {
	Text      string
	TextFunc  func() string
	Trigger   core.Node
	Placement core.Placement
	Style     core.Style
	TestID    string
	// BubbleTestID names the floating bubble for layout/accessibility tests.
	BubbleTestID string
}

// Render implements core.Node.
func (t Tooltip) Render(*core.Scope) core.Node {
	return core.View{TestID: t.TestID, Style: t.Style, Tooltip: t, Children: []core.Node{t.Trigger}}
}

// Hint implements core.HintTooltip, mounting the bubble overlay alongside the
// trigger's core hint hooks.
func (t Tooltip) Hint(cx *core.Scope, anchor *core.Ref) (core.Node, func(core.HintChange)) {
	shown := core.NewSignal(cx, false)
	hovered, focused, bubbleHovered := false, false, false
	var showStop, hideStop func() bool
	var lastPosition core.OverlayPosition
	placed := false
	cancelShow := func() {
		if showStop != nil {
			showStop()
			showStop = nil
		}
	}
	cancelHide := func() {
		if hideStop != nil {
			hideStop()
			hideStop = nil
		}
	}
	currentText := func() string {
		if t.TextFunc != nil {
			return t.TextFunc()
		}
		return t.Text
	}
	hideNow := func() {
		cancelShow()
		cancelHide()
		if shown.GetUntracked() {
			shown.Set(false)
		}
		placed = false
	}
	showNow := func() {
		if currentText() == "" {
			return
		}
		cancelShow()
		cancelHide()
		placed = false
		if !shown.GetUntracked() {
			shown.Set(true)
		}
	}
	scheduleHide := func() {
		cancelShow()
		if !shown.GetUntracked() {
			return
		}
		cancelHide()
		cx.Run(func() {
			hideStop = cx.AfterFunc(tooltipHideDelay, func() {
				hideStop = nil
				if !focused && !hovered && !bubbleHovered {
					hideNow()
				}
			})
		})
	}
	cx.Cleanup(func() {
		cancelShow()
		cancelHide()
	})
	placement := t.Placement
	if placement == core.PlaceDefault {
		placement = core.PlaceTop
	}
	bubble := core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		return core.View{
			TestID: t.BubbleTestID,
			Style: core.Style{
				Padding: core.Symmetric(6, 10), MaxWidth: core.Pt(280),
				CornerRadius: ui.RadiusInset, BorderCurve: core.BorderCurveContinuous, BorderWidth: 1,
			},
			StyleFunc: func() core.Style {
				return core.Style{
					Background: colors.Surface(), BorderColor: colors.Border(), Color: colors.Text(),
					Shadows: ui.FinOf(cx).Menu().Shadows,
				}
			},
			OnMouseEnter: func(core.MouseEvent) {
				bubbleHovered = true
				cancelHide()
			},
			OnMouseLeave: func(core.MouseEvent) {
				bubbleHovered = false
				if !focused && !hovered {
					scheduleHide()
				}
			},
			Children: []core.Node{
				core.Text{
					Content: t.Text, ContentFunc: t.TextFunc,
					Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Text),
				},
			},
		}
	})
	overlay := core.Overlay{
		Anchor:        anchor,
		Placement:     placement,
		Offset:        4,
		Margin:        4,
		PointerEvents: core.PointerEventsBoxNone,
		OnCancel:      func() { hideNow() },
		OnPressOutside: func(core.Point) {
			hideNow()
		},
		OnPosition: func(pos core.OverlayPosition) {
			if !shown.GetUntracked() {
				return
			}
			if !placed {
				placed = true
				lastPosition = pos
				return
			}
			if pos.Anchor != lastPosition.Anchor || pos.Bounds != lastPosition.Bounds {
				hideNow()
				return
			}
			lastPosition = pos
		},
		StyleFunc: func() core.Style {
			if !shown.Get() {
				return core.Style{Display: core.DisplayNone}
			}
			return core.Style{}
		},
		Children: []core.Node{bubble},
	}
	return overlay, func(change core.HintChange) {
		switch change {
		case core.HintHover:
			hovered = true
			bubbleHovered = false
			cancelHide()
			if currentText() == "" || focused || shown.GetUntracked() {
				return
			}
			cancelShow()
			cx.Run(func() {
				showStop = cx.AfterFunc(tooltipShowDelay, func() {
					showStop = nil
					if hovered && !focused {
						showNow()
					}
				})
			})
		case core.HintLeave:
			hovered = false
			if !focused && !bubbleHovered {
				scheduleHide()
			}
		case core.HintFocus:
			focused = true
			cancelHide()
			showNow()
		case core.HintBlur:
			focused = false
			if !hovered && !bubbleHovered {
				scheduleHide()
			}
		}
	}
}
