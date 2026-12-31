package shared

import (
	"slices"
	"strconv"
	"time"

	"github.com/nsgo-dev/nsgo/base/toast"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// Notifier 是应用内通知的唯一入口：错误与警告常驻直到手动关闭，其他通知 3 秒后自动消失。
//
// 直接用 base/toast 拼通知卡片而不用 ui.Toasts：ui.Toasts 把宽度写死为 360pt，
// 且正文不提供最大高度/滚动；这里需要更宽的最大宽度（520pt）并限制正文高度，
// 超出后在卡片内滚动（2026-12-30 决策）。
type Notifier struct {
	cx      *core.Scope
	manager toast.Manager[string, notice]
	shown   *core.Signal[[]noticeEntry]
	// expanded 由通知栈的 hover/触摸展开状态驱动：展开时暂停自动消失计时。
	expanded *core.Signal[bool]
	ticking  bool
	count    int
	shows    uint64
}

type notice struct {
	Type        ui.ToastType
	Title       string
	Description string
	Duration    time.Duration
	shown       uint64
}

type noticeEntry = toast.Entry[string, notice]

const (
	notifyAutoDismiss = 3 * time.Second
	notifyTick        = 50 * time.Millisecond
	// notifyLimit 与旧 ui.Toaster 默认同时展示上限保持一致（3 条）。
	notifyLimit = 3
	notifyWidth = core.Points(520)
	// 正文（标题 + 描述）最大高度；更长的批量失败汇总在卡片内滚动。
	notifyTextMaxHeight = core.Points(220)
)

func NewNotifier(cx *core.Scope) *Notifier {
	return &Notifier{
		cx:       cx,
		shown:    core.NewSignalFunc(cx, []noticeEntry(nil), func(a, b []noticeEntry) bool { return false }),
		expanded: core.NewSignal(cx, false),
	}
}

func (n *Notifier) motion() toast.Motion {
	m := toast.SonnerMotion()
	m.ExpandedGap = 8
	if core.Untracked(n.cx, n.cx.Env().ReduceMotion) {
		m.Duration = -1
		m.ExitDuration = -1
	}
	return m
}

func (n *Notifier) show(id string, content notice) {
	if id == "" {
		n.count++
		id = "toast-" + strconv.Itoa(n.count)
	}
	n.shows++
	content.shown = n.shows
	priority := toast.PriorityNormal
	if content.Type == ui.ToastError || content.Duration < 0 {
		priority = toast.PriorityHigh
	}
	n.manager.Limit = notifyLimit
	n.manager.Motion = n.motion()
	n.manager.PushPriority(id, content, max(content.Duration, 0), priority, n.cx.Now())
	n.run()
}

// Dismiss 关闭指定通知；不存在时无效果。
func (n *Notifier) Dismiss(id string) {
	n.manager.Limit = notifyLimit
	if n.manager.Dismiss(id, n.cx.Now()) {
		n.run()
	}
}

func (n *Notifier) run() {
	n.manager.Limit = notifyLimit
	n.shown.Set(n.manager.Visible())
	if !n.ticking {
		n.ticking = true
		// 定时器归属 Notifier 的 scope，而不是触发它的弹窗。
		n.cx.Post(func() { n.cx.AfterFunc(notifyTick, n.tick) })
	}
}

func (n *Notifier) tick() {
	n.manager.Limit = notifyLimit
	n.manager.Motion = n.motion()
	paused := n.expanded.GetUntracked() || core.Untracked(n.cx, n.cx.Env().Lifecycle) == core.LifecycleBackground
	a := n.manager.Advance(n.cx.Now(), paused)
	if a.Changed {
		n.shown.Set(n.manager.Visible())
	}
	if n.manager.Len() == 0 {
		n.ticking = false
		return
	}
	// tick 已运行在 Notifier 的 scope 内，直接续排下一次推进。
	n.cx.AfterFunc(notifyTick, n.tick)
}

func (n *Notifier) Error(id, message string) {
	n.show(id, notice{Type: ui.ToastError, Title: "错误", Description: message, Duration: -1})
}

func (n *Notifier) Warning(id, message string) {
	n.show(id, notice{Type: ui.ToastWarning, Title: "警告", Description: message, Duration: -1})
}

func (n *Notifier) Info(id, message string) {
	n.show(id, notice{Type: ui.ToastInfo, Title: message, Duration: notifyAutoDismiss})
}

func (n *Notifier) Success(id, message string) {
	n.show(id, notice{Type: ui.ToastSuccess, Title: message, Duration: notifyAutoDismiss})
}

// Node 渲染通知浮层；生产应用只在根视图挂载一次。
func (n *Notifier) Node() core.Node {
	return notifierView{n: n}
}

type notifierView struct {
	n *Notifier
}

// Render 实现 core.Node：右下角 Topmost 浮层，通知卡片最大宽 520pt。
func (v notifierView) Render(cx *core.Scope) core.Node {
	n := v.n
	motion := n.motion()
	// 右下角定位与 ui.ToastBottomEnd 一致：整窗宽、靠右、底部安全区留白。
	place := core.Style{Left: core.Pt(0), Width: core.Pct(100), AlignItems: core.AlignEnd, Padding: core.All(16), Bottom: core.Pt(0)}
	place.PaddingEnv = core.EnvEdges{Bottom: core.EnvSafeArea}
	return core.Overlay{
		Topmost:       true,
		PointerEvents: core.PointerEventsBoxNone,
		TestID:        "app-notifications-layer",
		Style:         place,
		Children: []core.Node{toast.Stack[noticeEntry, string]{
			TestID:           "app-notifications",
			Placement:        toast.AnchorBottomRight,
			Motion:           motion,
			Toasts:           n.shown.Get,
			Key:              func(e noticeEntry) string { return e.ID },
			Toast:            func(cx *core.Scope, e func() noticeEntry) core.Node { return v.item(cx, e) },
			Style:            core.Style{Width: core.Pt(notifyWidth), MaxWidth: core.Pct(100)},
			OnExpandedChange: n.expanded.Set,
			OnCancel: func() {
				shown := n.shown.GetUntracked()
				for _, s := range slices.Backward(shown) {
					if s.Status != toast.Ending {
						n.Dismiss(s.ID)
						return
					}
				}
			},
		}},
	}
}

func (v notifierView) item(cx *core.Scope, e func() noticeEntry) core.Node {
	n := v.n
	id := core.Untracked(cx, e).ID
	content := core.NewMemoFunc(cx, func() notice { return e().Value }, func(a, b notice) bool { return a.shown == b.shown })
	label := func() string {
		c := content.Get()
		switch {
		case c.Title == "":
			return c.Description
		case c.Description == "":
			return c.Title
		default:
			return c.Title + ". " + c.Description
		}
	}
	leading := core.Dynamic(func(*core.Scope) core.Node {
		if lead := noticeLeading(content.Get()); lead != nil {
			return core.View{Style: core.Style{FlexShrink: core.NoShrink}, Children: []core.Node{lead}}
		}
		return nil
	})
	// 正文放进有最大高度的 Scroll：长错误/批量失败汇总不撑高卡片，超出滚动。
	body := core.Dynamic(func(*core.Scope) core.Node {
		c := content.Get()
		texts := []core.Node{core.Text{Content: c.Title, Style: ui.TypeLabel.Merge(core.Style{Color: core.ColorText})}}
		if c.Description != "" {
			texts = append(texts, core.Text{Content: c.Description, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})})
		}
		return core.Scroll{
			TestID: id + "-body",
			Style: core.Style{
				FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0),
				MaxHeight: core.Pt(notifyTextMaxHeight),
			},
			Children: []core.Node{core.View{
				Style:    core.Style{Gap: 2, MinWidth: core.Pt(0)},
				Children: texts,
			}},
		}
	})
	closeButton := ui.IconButton{
		Icon: lucide.X, Label: "关闭通知", Size: 24, TestID: id + "-close",
		OnPress: func() { n.Dismiss(id) },
	}
	motion := n.motion()
	var starting core.Style
	if motion.Duration > 0 {
		starting = core.Style{Opacity: core.Alpha(0), Transform: core.Transform{TranslateY: 16}}
	}
	return toast.Toast{
		TestID:           id,
		SwipeDirection:   toast.SwipeDown,
		Status:           func() toast.Status { return e().Status },
		LabelFunc:        label,
		OnDismissRequest: func() { n.Dismiss(id) },
		StartingStyle:    starting,
		EndingStyle:      core.Style{Opacity: core.Alpha(0), Transform: core.Transform{Scale: 0.96}},
		SwipingStyle:     core.Style{Transition: core.Transition{}},
		StyleFunc: func() core.Style {
			c := content.Get()
			align := core.AlignCenter
			if c.Description != "" {
				align = core.AlignStart
			}
			glass := ui.FinOf(cx).Glass()
			d := motion.Duration
			if e().Status == toast.Ending {
				d = motion.ExitDuration
			}
			if cx.Env().ReduceMotion() {
				d = 0
			}
			return core.Style{
				Direction: core.Row, AlignItems: align, Gap: 12,
				Padding:      core.Edges{Top: 12, Right: 8, Bottom: 12, Left: 16},
				CornerRadius: ui.RadiusCard, BorderCurve: core.BorderCurveContinuous,
				BorderWidth: 1, BorderColor: core.ColorBorder,
				Background: ui.Alpha(core.ColorBackground, 0.92), Color: core.ColorText,
				Shadows: glass.Shadows, BackdropFilters: glass.Backdrop,
				Transition: core.Transition{Duration: d, Easing: core.EaseOut},
			}
		},
		Children: []core.Node{leading, body, closeButton},
	}
}

func noticeLeading(c notice) core.Node {
	var name func() *core.SVG
	var tint core.Color
	switch c.Type {
	case ui.ToastInfo:
		name, tint = lucide.Info, core.ColorAccent
	case ui.ToastSuccess:
		name, tint = lucide.CircleCheck, core.ColorSuccess
	case ui.ToastWarning:
		name, tint = lucide.TriangleAlert, core.ColorWarning
	case ui.ToastError:
		name, tint = lucide.CircleX, core.ColorDanger
	default:
		return nil
	}
	return core.View{
		Style: core.Style{Height: core.Pt(18), JustifyContent: core.JustifyCenter},
		Children: []core.Node{core.Icon{
			SVGFunc: name,
			Style:   core.Style{Width: core.Pt(18), Height: core.Pt(18), Color: tint},
		}},
	}
}
