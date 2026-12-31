package workspace

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
)

// Shared styles for the repeated workspace page and dialog layouts. Keeping
// them here makes spacing and truncation consistent across Skills and MCP.
var (
	// halfFillStyle gives a form field one share of a two-column row.
	halfFillStyle = ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0)})
	// wideFieldStyle gives a form field two shares of a two-column row.
	wideFieldStyle = ui.FillRest.Merge(core.Style{FlexGrow: 2, FlexBasis: core.Pt(0)})
	// previewListStyle is one of the two discovery preview lists.
	previewListStyle = ui.FillRest.Merge(core.Style{FlexBasis: core.Pt(0), Gap: 4})
	// truncatingCaptionStyle lets a status caption fill a footer row without
	// squeezing the action buttons beside it.
	truncatingCaptionStyle = ui.TypeCaption.Merge(core.Style{FlexGrow: 1, MinWidth: core.Pt(0)})
)

// tableRowStyle is the shared grid template used by a table header and its
// rows; reusing one column template keeps cells aligned across different rows.
func tableRowStyle(columns string) core.Style {
	return core.Style{
		Display:             core.DisplayGrid,
		GridTemplateColumns: core.GridTracks(columns),
		AlignItems:          core.AlignCenter,
		ColumnGap:           12,
		MinWidth:            core.Pt(0),
	}
}

func tableHeaderCell(text string, style core.Style) core.Node {
	return core.Text{
		Content: text, Style: ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium}).Merge(style).Merge(core.Style{Color: core.ColorTextMuted}),
	}
}

// tableHeaderRow builds the caption row above a table: same grid tracks as
// the data rows plus a hairline bottom border.
func tableHeaderRow(cx *core.Scope, testID, columns string, labels []string, rightLast bool) core.Node {
	colors := ui.ColorsOf(cx)
	cells := make([]core.Node, 0, len(labels))
	for i, label := range labels {
		style := core.Style{}
		if rightLast && i == len(labels)-1 {
			style = core.Style{TextAlign: core.TextAlignRight}
		}
		cells = append(cells, tableHeaderCell(label, style))
	}
	return core.View{
		TestID: testID,
		Style:  tableRowStyle(columns).Merge(core.Style{Padding: core.Symmetric(6, 8), Borders: core.Edges{Bottom: 1}}),
		StyleFunc: func() core.Style {
			return core.Style{BorderColors: core.EdgeColors{Bottom: colors.Line()}}
		},
		Children: cells,
	}
}

// tableRowStyleTokens applies the shared row finish: padding, bottom hairline
// and hover/pressed fills for the whole row.
func tableRowStyleTokens(cx *core.Scope) func() core.Style {
	colors := ui.ColorsOf(cx)
	return func() core.Style {
		return core.Style{
			Hover:        &core.Style{Background: colors.Hover()},
			Active:       &core.Style{Background: colors.Pressed()},
			BorderColors: core.EdgeColors{Bottom: colors.Line()},
		}
	}
}

// emptyCell renders a muted placeholder in a table cell.
func emptyCell(testID string) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		return core.View{
			TestID: testID,
			Style:  core.Style{MinWidth: core.Pt(0)},
			Children: []core.Node{core.Text{
				Content: "—", Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted}),
			}},
		}
	})
}

// panelBody is the padded display area below a page's header.
func panelBody(testID string, children ...core.Node) core.Node {
	return core.View{
		TestID: testID,
		Style: ui.FillRest.Merge(core.Style{
			Gap:     12,
			Padding: core.Edges{Top: 12, Right: 20, Bottom: 16, Left: 20},
		}),
		Children: children,
	}
}

// loadingNote is the inline loading line used while a section loads.
func loadingNote(testID, text string) core.Node {
	return core.View{
		TestID:   testID,
		Style:    core.Style{Padding: core.Symmetric(6, 2)},
		Children: []core.Node{shared.Muted(text)},
	}
}

// disclosureBodyIndent aligns expanded card content with the card header's
// title text: header button padding 4 + chevron 14 + gap 8, offset inside the
// card/band's own 16pt padding.
const disclosureBodyIndent core.Points = 26

// choiceChip renders a compact single-choice option used by option panels
// (format, transport, import kind): selected uses accent tint, accent border
// and text with a filled dot, while unselected stays on surface with a line
// border and hollow dot. Pressed gives it toggle semantics for assistive
// technology.
func choiceChip(testID, label string, selected, disabled func() bool, onSelect func()) core.Node {
	if disabled == nil {
		disabled = func() bool { return false }
	}
	return core.Func(func(cx *core.Scope) core.Node {
		return core.View{
			TestID:   testID,
			Role:     core.RoleButton,
			Label:    label,
			Pressed:  selected,
			Disabled: disabled,
			OnPress: func(core.PressEvent) {
				if disabled() {
					return
				}
				onSelect()
			},
			Style:     choiceChipBaseStyle(),
			StyleFunc: choiceChipStyleFunc(cx, selected),
			Children:  choiceChipChildren(cx, label, selected),
		}
	})
}

// choiceChipFace 只渲染 choiceChip 的外观，供 base.Popover 等自带语义的
// 触发器作为内容使用，避免复制样式。
func choiceChipFace(label string, selected func() bool) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		return core.View{
			Style:     choiceChipBaseStyle(),
			StyleFunc: choiceChipStyleFunc(cx, selected),
			Children:  choiceChipChildren(cx, label, selected),
		}
	})
}

func choiceChipBaseStyle() core.Style {
	return core.Style{
		Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6,
		Height: core.Pt(28), Padding: core.Symmetric(0, 10),
		CornerRadius: ui.RadiusControl, BorderCurve: core.BorderCurveContinuous,
		BorderWidth: 1, Cursor: core.CursorPointer, MinWidth: core.Pt(0),
	}
}

func choiceChipStyleFunc(cx *core.Scope, selected func() bool) func() core.Style {
	return func() core.Style {
		c := ui.ColorsOf(cx)
		if selected() {
			tint := ui.TintsOf(cx).Accent()
			return core.Style{
				Background: tint, BorderColor: c.Accent(),
				Hover:        &core.Style{Background: tint, BorderColor: c.Accent()},
				Active:       &core.Style{Background: tint, BorderColor: c.Accent()},
				FocusVisible: ui.FocusRing(2),
				Disabled:     ui.Dimmed(),
			}
		}
		return core.Style{
			Background:   c.Surface(),
			BorderColor:  c.Line(),
			Hover:        &core.Style{Background: c.Hover(), BorderColor: c.Border()},
			Active:       &core.Style{Background: c.Pressed()},
			FocusVisible: ui.FocusRing(2),
			Disabled:     ui.Dimmed(),
		}
	}
}

func choiceChipChildren(cx *core.Scope, label string, selected func() bool) []core.Node {
	return []core.Node{
		core.View{
			Style: core.Style{Width: core.Pt(6), Height: core.Pt(6), CornerRadius: ui.RadiusFull, BorderWidth: 1},
			StyleFunc: func() core.Style {
				c := ui.ColorsOf(cx)
				if selected() {
					return core.Style{Background: c.Accent(), BorderColor: c.Accent()}
				}
				return core.Style{Background: core.Transparent, BorderColor: c.Border()}
			},
		},
		core.Text{
			Content: label, MaxLines: 1, Style: ui.TypeLabel,
			StyleFunc: func() core.Style {
				if selected() {
					return core.Style{Color: ui.ColorsOf(cx).Accent()}
				}
				return core.Style{Color: ui.ColorsOf(cx).Text()}
			},
		},
	}
}

// toolChoiceChip wraps a tool choice chip with its hover tip (disabled reason
// or preset path) and the shared tool-tip TestID convention.
func toolChoiceChip(testPrefix, key, label string, selected, disabled func() bool, tip string, onSelect func()) core.Node {
	return shared.Tooltip{
		Text:         tip,
		BubbleTestID: testPrefix + "-tool-tip-" + key,
		Trigger:      choiceChip(testPrefix+"-tool-"+key, label, selected, disabled, onSelect),
	}
}

// choiceGroup lays choice chips in a wrapping row and names the set for
// assistive technology.
func choiceGroup(label string, children ...core.Node) core.Node {
	return core.View{
		Role:     core.RoleGroup,
		Label:    label,
		Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8, MinWidth: core.Pt(0)},
		Children: children,
	}
}

// pathCountText renders a skill path's installed/external count as a compact
// colored number, matching the legacy count-only presentation; the meaning
// stays in the surrounding Tooltip.
func pathCountText(count int, color func() core.Color) core.Text {
	return core.Text{
		Content:   itoa(count),
		Style:     core.Style{FontSize: 14, FontWeight: ui.Semibold, FontFamily: ui.Mono, FontVariant: core.FontTabularNums},
		StyleFunc: func() core.Style { return core.Style{Color: color()} },
	}
}

// boundedBadge keeps a long pattern/tag from overflowing its row by
// truncating the capsule text and offering the full value in a Tooltip.
func boundedBadge(text string) core.Node {
	runes := []rune(text)
	shown := text
	if len(runes) > 32 {
		shown = string(runes[:31]) + "…"
	}
	badge := shared.Badge(shown, shared.ToneNeutral)
	if shown == text {
		return badge
	}
	return shared.Tooltip{Text: text, Trigger: badge}
}

// truncatedCodeLine renders a machine value (path, URL, identifier) as one
// ellipsized monospace line with a Tooltip carrying the full value.
func truncatedCodeLine(text string, color func() core.Color) core.Node {
	return shared.Tooltip{
		Text:  text,
		Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
		Trigger: core.Text{
			Content: text, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
			Style: ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}),
			StyleFunc: func() core.Style {
				return core.Style{Color: color()}
			},
		},
	}
}

// paddedStack is a dense vertical block inset inside a card or row.
func paddedStack(gap, vertical, horizontal core.Points, children ...core.Node) core.Node {
	return core.View{Style: core.Style{Gap: gap, Padding: core.Symmetric(vertical, horizontal)}, Children: children}
}

// centeredArea is the centered placeholder or error block inside a dialog body.
func centeredArea(testID string, children ...core.Node) core.Node {
	return core.View{
		TestID:   testID,
		Style:    core.Style{Gap: 8, AlignItems: core.AlignCenter, Padding: core.All(20)},
		Children: children,
	}
}

// startRow aligns fields or card content to the top of a horizontal row.
func startRow(gap core.Points, children ...core.Node) core.Node {
	return core.View{
		Style:    core.Style{Direction: core.Row, AlignItems: core.AlignStart, Gap: gap},
		Children: children,
	}
}

// halfField constrains a field to one half of a two-column form row.
func halfField(child core.Node) core.Node {
	return core.View{Style: halfFillStyle, Children: []core.Node{child}}
}

// wideField gives the primary field in a two-column form row the wider share.
func wideField(child core.Node) core.Node {
	return core.View{Style: wideFieldStyle, Children: []core.Node{child}}
}

// fillStackStyle is the growing, shrinking text block style shared by rows
// whose long path or description text must not squeeze adjacent buttons.
func fillStackStyle(gap core.Points) core.Style {
	return core.Style{Gap: gap, FlexGrow: 1, MinWidth: core.Pt(0)}
}

// fillStack wraps content in fillStackStyle.
func fillStack(gap core.Points, children ...core.Node) core.Node {
	return core.View{Style: fillStackStyle(gap), Children: children}
}

// withTestID gives a non-interactive wrapper a TestID without adding layout
// styles, for shared helpers that do not accept one.
func withTestID(testID string, child core.Node) core.Node {
	return core.View{TestID: testID, Children: []core.Node{child}}
}

// marqueeSpeed 是跑马灯颜色沿边框滚动的速度（圈/秒）。
const marqueeSpeed = 1.5

// marqueeRainbow：五颜六色跑马灯的固定装饰色契约，不随主题变化。
var marqueeRainbow = [...]struct{ r, g, b float64 }{
	{1.00, 0.23, 0.19}, // 红
	{1.00, 0.58, 0.00}, // 橙
	{1.00, 0.80, 0.00}, // 黄
	{0.20, 0.78, 0.35}, // 绿
	{0.00, 0.78, 0.75}, // 青
	{0.00, 0.48, 1.00}, // 蓝
	{0.69, 0.32, 0.87}, // 紫
}

// marqueeRainbowColor 在 [0,1) 上线性插值彩虹色，首尾相接保证无缝循环。
func marqueeRainbowColor(t float64) core.Color {
	n := len(marqueeRainbow)
	t = math.Mod(math.Mod(t, 1)+1, 1)
	scaled := t * float64(n)
	i := int(scaled) % n
	j := (i + 1) % n
	f := scaled - float64(int(scaled))
	a, b := marqueeRainbow[i], marqueeRainbow[j]
	r := uint32(math.Round((a.r + (b.r-a.r)*f) * 255))
	g := uint32(math.Round((a.g + (b.g-a.g)*f) * 255))
	bl := uint32(math.Round((a.b + (b.b-a.b)*f) * 255))
	return core.RGB(r<<16 | g<<8 | bl)
}

// marqueeBorderPhase：跑马灯的时间源与路径缓存。只在边框处于拉取中状态时用
// RequestAnimationFrame 每帧推进秒数信号；Canvas 的 Draw 读取该信号后按绝对
// 时间计算颜色相位，沿圆角矩形周长以恒定线速度滚动连续彩虹色带（无断线）。
// 不限帧率，跟随显示刷新率（120Hz 屏幕即 120fps）。reduced motion 时停止
// 推进，保持静态彩虹边框。
type marqueeBorderPhase struct {
	cx           *core.Scope
	seconds      *core.Signal[float64]
	reduceMotion bool
	active       bool
	stop         func()
	started      time.Time
	paths        map[core.Size]*marqueePathCache
}

type marqueePathCache struct {
	length   float32
	segments []*core.Path
}

func newMarqueeBorderPhase(cx *core.Scope) *marqueeBorderPhase {
	p := &marqueeBorderPhase{
		cx:           cx,
		seconds:      core.NewSignal(cx, 0.0),
		reduceMotion: ui.ReduceMotion(cx),
		paths:        map[core.Size]*marqueePathCache{},
	}
	cx.Cleanup(p.stopLoop)
	return p
}

// setActive 按拉取状态启停动画循环；由边框 Dynamic 在状态变化时调用。
func (p *marqueeBorderPhase) setActive(active bool) {
	if active == p.active {
		return
	}
	p.active = active
	if active {
		p.startLoop()
		return
	}
	p.stopLoop()
}

func (p *marqueeBorderPhase) startLoop() {
	if p.reduceMotion || p.stop != nil {
		return
	}
	p.started = time.Time{}
	var loop func(at time.Time)
	loop = func(at time.Time) {
		if !p.active {
			p.stop = nil
			return
		}
		if p.started.IsZero() {
			p.started = at
			p.seconds.Set(0)
		} else if elapsed := at.Sub(p.started).Seconds(); elapsed > 0 {
			// 用帧时间戳的绝对差计算相位，跳过/抖动的帧也不会改变角速度。
			p.seconds.Set(elapsed)
		}
		p.stop = p.cx.RequestAnimationFrame(loop)
	}
	p.stop = p.cx.RequestAnimationFrame(loop)
}

func (p *marqueeBorderPhase) stopLoop() {
	if p.stop != nil {
		p.stop()
		p.stop = nil
	}
}

// marqueePathFor 缓存当前尺寸的圆角矩形路径，并按周长切成首尾相接的小段：
// 每段带 0.5pt 重叠并配圆头线帽，相邻色段之间不留缝，整圈看起来是一条连续
// 的彩虹线。
func (p *marqueeBorderPhase) marqueePathFor(size core.Size) *marqueePathCache {
	if cached, ok := p.paths[size]; ok {
		return cached
	}
	inset := float32(1)
	width, height := float32(size.Width)-2*inset, float32(size.Height)-2*inset
	path := (&core.Path{}).RoundRect(inset, inset, width, height, float32(ui.RadiusControl))
	length := path.Length()
	count := int(math.Round(float64(length) / 2))
	count = max(24, min(count, 240))
	const overlap float32 = 0.5
	segments := make([]*core.Path, 0, count)
	for i := range count {
		from := float32(i) * length / float32(count)
		to := float32(i+1) * length / float32(count)
		if i == count-1 {
			to = length
		} else {
			to = min(to+overlap, length)
		}
		if to <= from {
			continue
		}
		segments = append(segments, path.Trim(from, to))
	}
	cached := &marqueePathCache{length: length, segments: segments}
	p.paths[size] = cached
	return cached
}

// buttonActivityBorder 叠在按钮外围的边框状态层：拉取中画四边连续彩虹渐变
// 线条，颜色沿边框匀速滚动；有错误但不在拉取中画警告色实线边框；其余不占位。
// Canvas 不接收指针事件，不影响按钮点击与焦点。
func buttonActivityBorder(phase *marqueeBorderPhase, testID string, marquee, warning func() bool) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		active := marquee()
		if phase != nil {
			phase.setActive(active)
		}
		if active {
			return borderCanvas(cx, phase, testID+"-marquee", true)
		}
		if warning() {
			return borderCanvas(cx, phase, testID+"-warning", false)
		}
		return core.Group(nil)
	})
}

func borderCanvas(cx *core.Scope, phase *marqueeBorderPhase, testID string, animated bool) core.Node {
	draw := func(d *core.Drawing, size core.Size) {
		if size.Width <= 0 || size.Height <= 0 {
			return
		}
		if !animated {
			inset := float32(1)
			width, height := float32(size.Width)-2*inset, float32(size.Height)-2*inset
			if width <= 0 || height <= 0 {
				return
			}
			d.BeginPath().RoundRect(inset, inset, width, height, float32(ui.RadiusControl))
			d.SetStrokeColor(cx.ResolveColor(ui.ColorsOf(cx).Warn())).SetLineWidth(2).Stroke()
			return
		}
		if phase == nil {
			return
		}
		inset := float32(1)
		if float32(size.Width) <= 2*inset || float32(size.Height) <= 2*inset {
			return
		}
		cached := phase.marqueePathFor(size)
		if cached.length <= 0 || len(cached.segments) == 0 {
			return
		}
		// 匀速：颜色相位 = 时间 × 固定速度（圈/秒），每段颜色按其在周长上
		// 的位置取色，整体沿边框线性滚动。
		elapsed := phase.seconds.Get()
		phaseOffset := -elapsed * marqueeSpeed
		d.SetLineWidth(2).SetLineCap(core.CapRound).SetLineJoin(core.JoinRound)
		for i, segment := range cached.segments {
			pos := float64(i) / float64(len(cached.segments))
			color := cx.ResolveColor(marqueeRainbowColor(pos + phaseOffset))
			d.SetStrokeColor(color).StrokePath(segment)
		}
	}
	return core.View{
		PointerEvents: core.PointerEventsNone,
		Style: core.Style{
			Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
		},
		Children: []core.Node{core.Canvas{
			TestID: testID, ElementsHidden: true, Style: ui.FillRest, Draw: draw,
		}},
	}
}

// wrapWithActivityBorder 给按钮套一层不改变自身布局盒与按压目标的状态边框；
// 边框 Canvas 不拦截指针事件，reduced motion 时只画静态虚线。
func wrapWithActivityBorder(phase *marqueeBorderPhase, button core.Node, testID string, marquee, warning func() bool) core.Node {
	return core.View{
		Style: core.Style{Position: core.Relative, FlexShrink: core.NoShrink, MinWidth: core.Pt(0)},
		Children: []core.Node{
			button,
			buttonActivityBorder(phase, testID, marquee, warning),
		},
	}
}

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
