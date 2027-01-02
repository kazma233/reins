package workspace

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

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
