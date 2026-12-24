package shared

import (
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// Dialog width presets. Widths are clamped to the current window, keeping a
// 20 pt inset on each side as NSGo dialogs do, so a preset always fits the
// 1200x800 minimum window.
const (
	DialogWidthNarrow core.Points = 440
	DialogWidthMedium core.Points = 720
	DialogWidthWide   core.Points = 920
)

const (
	dialogWindowInset   core.Points = 20
	dialogBodyMaxHeight core.Points = 560
	dialogChromeReserve core.Points = 280
	dialogBodyMinHeight core.Points = 200
	dialogMinimumWidth  core.Points = 240
	dialogHeaderPadX    core.Points = 18
	dialogHeaderPadY    core.Points = 14
	dialogFooterPadX    core.Points = 18
	dialogFooterPadY    core.Points = 12
	dialogBodyPadX      core.Points = 18
	dialogBodyPadY      core.Points = 14
)

func clampDialogWidth(windowWidth, requested core.Points) core.Points {
	if requested <= 0 {
		requested = DialogWidthNarrow
	}
	if windowWidth <= 0 {
		return requested
	}
	maxWidth := windowWidth - 2*dialogWindowInset
	if maxWidth < dialogMinimumWidth {
		maxWidth = dialogMinimumWidth
	}
	if requested > maxWidth {
		return maxWidth
	}
	return requested
}

func dialogBodyMaxHeightFor(windowHeight core.Points) core.Points {
	if windowHeight <= 0 {
		return dialogBodyMaxHeight
	}
	maxHeight := windowHeight - dialogChromeReserve
	if maxHeight < dialogBodyMinHeight {
		return dialogBodyMinHeight
	}
	if maxHeight > dialogBodyMaxHeight {
		return dialogBodyMaxHeight
	}
	return maxHeight
}

// DialogBody wraps dialog content in the dialog's single scroll region,
// capped so the header and footer stay visible in the window.
func DialogBody(children ...core.Node) core.Node {
	return DialogBodyWithTestID("", children...)
}

// DialogBodyWithTestID is DialogBody with a TestID on the scroll region for
// tests that scroll dialog content.
func DialogBodyWithTestID(testID string, children ...core.Node) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		return core.Scroll{
			TestID: testID,
			Style:  core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MinHeight: core.Pt(0)},
			StyleFunc: func() core.Style {
				return core.Style{MaxHeight: core.Pt(dialogBodyMaxHeightFor(cx.Env().Window().Height))}
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{
						Gap: 12,
						Padding: core.Edges{
							Top: dialogBodyPadY, Right: dialogBodyPadX, Bottom: dialogBodyPadY + 2, Left: dialogBodyPadX,
						},
					},
					Children: children,
				},
			},
		}
	})
}

// DialogCloseButton is the standard dialog close icon button. While busy
// returns true it is disabled and presses are ignored.
func DialogCloseButton(busy func() bool, onClose func(), testID string) core.Node {
	isBusy := func() bool { return busy != nil && busy() }
	return ui.IconButton{
		Icon:     lucide.X,
		Label:    "关闭弹窗",
		Disabled: isBusy,
		OnPress: func() {
			if !isBusy() && onClose != nil {
				onClose()
			}
		},
		TestID: testID,
	}
}

// Dialog transitions mirror NSGo's modal motion: the backdrop fades and the
// surface pops in, all skipped under reduced motion by the core.
var (
	dialogFade = core.Transition{Duration: 180 * time.Millisecond, Easing: core.EaseOut, Properties: core.TransitionOpacity}
	dialogPop  = core.Transition{
		Duration: 180 * time.Millisecond, Easing: core.EaseOut,
		Properties: core.TransitionOpacity | core.TransitionTransform,
	}
	dialogStarting = core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.96, TranslateY: 8}}
	dialogEnding   = core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.98}}
)

func dialogBandRadii(radius core.Points, top, bottom, all bool) core.Corners {
	r := radius - 1
	if all {
		return core.Corners{TopLeft: r, TopRight: r, BottomLeft: r, BottomRight: r}
	}
	radii := core.Corners{}
	if top {
		radii.TopLeft, radii.TopRight = r, r
	}
	if bottom {
		radii.BottomLeft, radii.BottomRight = r, r
	}
	return radii
}

// DialogProps configures the shared custom modal shell around NSGo's
// base.Dialog: a banded header (eyebrow/title/close), one scrollable body and
// a banded footer of actions. Focus, Esc/backdrop dismissal and busy blocking
// follow NSGo's modal behavior.
type DialogProps struct {
	Open            func() bool
	OnOpenChange    func(open bool)
	TestID          string
	Title           string
	TitleFunc       func() string
	Description     string
	DescriptionFunc func() string
	Eyebrow         string
	EyebrowFunc     func() string
	// Width is a DialogWidth* preset; zero uses DialogWidthNarrow. Values
	// are clamped to the window width.
	Width core.Points
	// Busy blocks dismissal (close button, Esc, backdrop press and close
	// requests) while it returns true.
	Busy func() bool
	Body []core.Node
	// BodyTestID names the generated scroll region. Optional.
	BodyTestID string
	// BackdropTestID names the dim layer behind the modal. Optional.
	BackdropTestID string
	// SurfaceTestID names the focusable dialog content wrapper. Optional.
	SurfaceTestID string
	// HeaderTestID and FooterTestID name the header/footer bands. Optional.
	HeaderTestID string
	FooterTestID string
	// Footer actions are laid out at the end of the footer band.
	Footer []core.Node
	// Trailing replaces the default close button when non-empty.
	Trailing []core.Node
	// NoCloseButton suppresses the default close button when Trailing is empty.
	NoCloseButton bool
	// CloseTestID overrides the default close button TestID (TestID+"-close",
	// or "dialog-close" when TestID is empty).
	CloseTestID string
	Role        core.Role
}

// Dialog renders the custom Reins modal: a Surface card with a semantic
// header band (eyebrow, title, trailing actions/close button), a single
// padded scrollable body and a semantic footer band for actions. Width and
// body height stay clamped inside the window and busy blocks dismissal.
func Dialog(p DialogProps) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		dialogSurface := &core.Ref{}
		var previousFocus *core.Ref
		wasOpen := false
		cx.Effect(func() {
			open := p.Open != nil && p.Open()
			if open && !wasOpen {
				previousFocus = core.FocusedRef(cx)
				wasOpen = true
				cx.Post(func() {
					// An AutoFocus control inside the dialog already took the
					// focus; otherwise focus the dialog surface itself.
					if dialogSurface.HoldsFocus() {
						return
					}
					dialogSurface.Focus()
				})
			} else if !open {
				wasOpen = false
			}
		})
		colors := ui.ColorsOf(cx)
		busy := func() bool { return p.Busy != nil && p.Busy() }
		closeDialog := func() {
			if busy() {
				return
			}
			if p.OnOpenChange != nil {
				p.OnOpenChange(false)
			}
		}
		trailing := p.Trailing
		if !p.NoCloseButton && len(trailing) == 0 {
			closeTestID := p.CloseTestID
			if closeTestID == "" {
				if p.TestID != "" {
					closeTestID = p.TestID + "-close"
				} else {
					closeTestID = "dialog-close"
				}
			}
			trailing = []core.Node{DialogCloseButton(busy, closeDialog, closeTestID)}
		}
		eyebrow := p.EyebrowFunc
		if eyebrow == nil && p.Eyebrow != "" {
			eyebrowText := p.Eyebrow
			eyebrow = func() string { return eyebrowText }
		}
		hasHeading := p.Title != "" || p.TitleFunc != nil || eyebrow != nil
		headingNodes := make([]core.Node, 0, 2)
		if eyebrow != nil {
			headingNodes = append(headingNodes, core.Show{
				When: func() bool { return eyebrow() != "" },
				Then: func(*core.Scope) core.Node {
					return core.Text{
						ContentFunc: eyebrow,
						Style:       ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium}),
						StyleFunc:   ui.Colored(colors.Muted),
					}
				},
			})
		}
		if p.Title != "" || p.TitleFunc != nil {
			titleText := core.Text{
				Content: p.Title, ContentFunc: p.TitleFunc, Role: core.RoleHeader,
				MaxLines: 2, EllipsizeMode: core.EllipsizeTail,
				Style: ui.TypeTitle, StyleFunc: ui.Colored(colors.Text),
			}
			headingNodes = append(headingNodes, Tooltip{
				Text: p.Title, TextFunc: p.TitleFunc,
				Style:   core.Style{MinWidth: core.Pt(0)},
				Trigger: titleText,
			})
		}
		headerRowChildren := make([]core.Node, 0, 2)
		if hasHeading {
			headerRowChildren = append(headerRowChildren, core.View{
				Style:    core.Style{Gap: 2, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Children: headingNodes,
			})
		}
		if len(trailing) > 0 {
			trailingStyle := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexShrink: core.NoShrink}
			if !hasHeading {
				trailingStyle = trailingStyle.Merge(core.Style{JustifyContent: core.JustifyEnd, FlexGrow: 1})
			}
			headerRowChildren = append(headerRowChildren, core.View{Style: trailingStyle, Children: trailing})
		}
		headerRow := core.View{
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, MinWidth: core.Pt(0)},
			Children: headerRowChildren,
		}

		bodyNodes := make([]core.Node, 0, len(p.Body)+1)
		if p.Description != "" || p.DescriptionFunc != nil {
			bodyNodes = append(bodyNodes, core.Text{
				Content: p.Description, ContentFunc: p.DescriptionFunc,
				Style: ui.TypeBody, StyleFunc: ui.Colored(colors.Muted),
			})
		}
		bodyNodes = append(bodyNodes, p.Body...)

		hasHeader := len(headerRowChildren) > 0
		hasBody := len(bodyNodes) > 0
		hasFooter := len(p.Footer) > 0
		shell := make([]core.Node, 0, 3)
		if hasHeader {
			// Stack a single header row so the header band owns the horizontal
			// band surface while its content stays a title/actions row.
			headerRadii := dialogBandRadii(ui.RadiusDialog, true, false, !hasBody && !hasFooter)
			shell = append(shell, headerBand(
				[]core.Node{headerRow},
				p.HeaderTestID,
				0,
				headerRadii,
				core.Edges{Top: dialogHeaderPadY, Right: dialogHeaderPadX, Bottom: dialogHeaderPadY, Left: dialogHeaderPadX},
			))
		}
		if hasBody {
			shell = append(shell, DialogBodyWithTestID(p.BodyTestID, bodyNodes...))
		}
		if hasFooter {
			footerRadii := dialogBandRadii(ui.RadiusDialog, false, true, !hasHeader && !hasBody)
			footerRow := core.View{
				Style: core.Style{
					Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap,
					JustifyContent: core.JustifyEnd, Gap: 8, FlexGrow: 1, MinWidth: core.Pt(0),
				},
				Children: p.Footer,
			}
			shell = append(shell, footerBand(
				[]core.Node{footerRow},
				p.FooterTestID,
				footerRadii,
				core.Edges{Top: dialogFooterPadY, Right: dialogFooterPadX, Bottom: dialogFooterPadY, Left: dialogFooterPadX},
			))
		}
		content := core.View{
			TestID:    p.SurfaceTestID,
			Ref:       dialogSurface,
			Focusable: func() bool { return true },
			Style:     core.Style{Direction: core.Column, MinWidth: core.Pt(0), Width: core.Pct(100)},
			Children:  shell,
		}

		// The modal mounts once for the lifetime of the Dialog node: busy and
		// window changes must update bindings/styles in place, because NSGo's
		// core.Dynamic clears and remounts its region (replaying the entrance
		// animation) whenever any signal it read changes.
		var onCancel func()
		if p.Busy != nil {
			// Keep base.Dialog's own escape/backdrop close disabled and decide
			// live in OnCancel, so toggling busy never rebuilds the modal.
			onCancel = func() {
				if busy() {
					return
				}
				if p.OnOpenChange != nil {
					p.OnOpenChange(false)
				}
			}
		}
		return base.Dialog{
			Open: p.Open,
			OnOpenChange: func(open bool, _ base.Reason) {
				if !open && busy() {
					return
				}
				if p.OnOpenChange != nil {
					p.OnOpenChange(open)
				}
			},
			Animation:                    core.ModalNone,
			NoCloseOnEscape:              p.Busy != nil,
			NoCloseOnBackdropPress:       p.Busy != nil,
			NoCloseOnSwipe:               p.Busy != nil,
			OnCancel:                     onCancel,
			Role:                         p.Role,
			Label:                        p.Title,
			LabelFunc:                    p.TitleFunc,
			AccessibilityDescription:     p.Description,
			AccessibilityDescriptionFunc: p.DescriptionFunc,
			TestID:                       p.TestID,
			BackdropTestID:               p.BackdropTestID,
			OnClose: func() {
				if previousFocus != nil {
					previousFocus.Focus()
				}
			},
			BackdropStyle: core.Style{Transition: dialogFade},
			BackdropStyleFunc: func() core.Style {
				return ui.FinOf(cx).Scrim().Style().Merge(core.Style{Transition: dialogFade})
			},
			BackdropStartingStyle: core.Style{Opacity: core.Alpha(0)},
			BackdropEndingStyle:   core.Style{Opacity: core.Alpha(0)},
			PopupStyle:            core.Style{Transition: dialogPop},
			StartingStyle:         dialogStarting,
			EndingStyle:           dialogEnding,
			PopupStyleFunc: func() core.Style {
				finish := ui.FinOf(cx).Dialog()
				surface := ui.CardStyle(cx)
				surface.Background = colors.Surface()
				surface.Color = colors.Text()
				surface.CornerRadius = ui.RadiusDialog
				surface.BorderColor = finish.Border
				surface.Shadows = finish.Shadows
				surface.Direction = core.Column
				window := cx.Env().Window()
				width := clampDialogWidth(window.Width, p.Width)
				maxWidth := window.Width - 2*dialogWindowInset
				if maxWidth < dialogMinimumWidth {
					maxWidth = dialogMinimumWidth
				}
				maxHeight := window.Height - 2*dialogWindowInset
				if maxHeight < dialogBodyMinHeight {
					maxHeight = dialogBodyMinHeight
				}
				surface.Width = core.Pt(width)
				surface.MaxWidth = core.Pt(maxWidth)
				surface.MaxHeight = core.Pt(maxHeight)
				surface.FlexShrink = core.NoShrink
				surface.Overflow = core.Hidden
				return surface
			},
			Children: []core.Node{content},
		}
	})
}

// ConfirmProps configures ConfirmDialog.
type ConfirmProps struct {
	Open         func() bool
	OnOpenChange func(bool)
	Title        string
	Description  string
	ConfirmLabel string
	CancelLabel  string
	Loading      func() bool
	Error        func() string
	Danger       bool
	OnConfirm    func()
	Eyebrow      string
	TestID       string
}

// ConfirmDialog wraps the shared Dialog with busy-blocked dismissal, inline
// error, loading-aware labels and the stable dialog-cancel/dialog-confirm
// TestIDs.
func ConfirmDialog(p ConfirmProps) core.Node {
	if p.ConfirmLabel == "" {
		p.ConfirmLabel = "确认"
	}
	if p.CancelLabel == "" {
		p.CancelLabel = "取消"
	}
	if p.TestID == "" {
		p.TestID = "confirm-dialog"
	}
	loading := func() bool { return p.Loading != nil && p.Loading() }
	var body []core.Node
	if p.Error != nil {
		body = append(body, FieldErrorFunc(p.Error, p.TestID+"-error"))
	}
	variant := ui.ButtonPrimary
	if p.Danger {
		variant = ui.ButtonDanger
	}
	footer := []core.Node{
		ui.Button{
			Text: p.CancelLabel, Variant: ui.ButtonSecondary, Disabled: loading,
			OnPress: func() {
				if !loading() && p.OnOpenChange != nil {
					p.OnOpenChange(false)
				}
			},
			TestID: "dialog-cancel",
		},
		ui.Button{
			TextFunc: func() string {
				if loading() {
					return "处理中..."
				}
				return p.ConfirmLabel
			},
			Variant: variant, Busy: loading, Disabled: loading,
			OnPress: func() {
				if !loading() && p.OnConfirm != nil {
					p.OnConfirm()
				}
			},
			TestID: "dialog-confirm",
		},
	}
	return Dialog(DialogProps{
		Open:         p.Open,
		OnOpenChange: p.OnOpenChange,
		TestID:       p.TestID,
		Title:        p.Title,
		Description:  p.Description,
		Eyebrow:      p.Eyebrow,
		Busy:         loading,
		Body:         body,
		Footer:       footer,
		Role:         core.RoleAlertDialog,
	})
}
