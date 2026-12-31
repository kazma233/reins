package usage

import (
	"math"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/agents"
	"reins/internal/ui/shared"
)

type chartInput struct {
	Axis   func() []string
	Series func() []chartSeries
	Hour   func() bool
}

type chartSignature struct {
	hour   bool
	axis   []string
	series []chartSeries
}

func chartSignatureEqual(a, b chartSignature) bool {
	if a.hour != b.hour || len(a.axis) != len(b.axis) || len(a.series) != len(b.series) {
		return false
	}
	for i := range a.axis {
		if a.axis[i] != b.axis[i] {
			return false
		}
	}
	for i := range a.series {
		as, bs := a.series[i], b.series[i]
		if as.SourceApp != bs.SourceApp || as.Label != bs.Label || as.Color != bs.Color || len(as.Values) != len(bs.Values) {
			return false
		}
		for j := range as.Values {
			if as.Values[j] != bs.Values[j] {
				return false
			}
		}
	}
	return true
}

func sourceCoreColor(hex string) core.Color {
	if color, err := core.ParseColor(hex); err == nil {
		return color
	}
	color, _ := core.ParseColor(fallbackSourceColor)
	return color
}

func chartAriaLabel(hourMode bool) string {
	mode := "每日"
	if hourMode {
		mode = "每小时"
	}
	return "各 Agent " + mode + " token 消耗折线图；聚焦后可用左右方向键查看具体时间点"
}

func trendChart(cx *core.Scope, input chartInput) core.Node {
	hover := core.NewSignal(cx, -1)
	width := core.NewSignal(cx, 0.0)
	tooltipWidth := core.NewSignal(cx, 0.0)

	// 轴或序列变化后旧 hover 索引可能指向不存在的桶，先收起光标与浮层。
	core.WatchFunc(cx, func() chartSignature {
		return chartSignature{
			hour:   input.Hour(),
			axis:   input.Axis(),
			series: input.Series(),
		}
	}, chartSignatureEqual, func(chartSignature) {
		if hover.GetUntracked() != -1 {
			hover.Set(-1)
		}
	})

	legend := core.Dynamic(func(*core.Scope) core.Node {
		rows := chartLegend(input.Series())
		if len(rows) == 0 {
			return core.Group(nil)
		}
		items := make([]core.Node, 0, len(rows))
		for _, row := range rows {
			r := row
			// 每个 agent 的圆点、名称与消耗作为一个不可拆分的整体参与换行。
			items = append(items, core.View{
				TestID: "usage-chart-legend-item-" + string(r.SourceApp),
				Style: core.Style{
					Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6,
					FlexShrink: core.NoShrink, MinWidth: core.Pt(0),
				},
				Children: []core.Node{
					legendDot(func() core.Color { return sourceCoreColor(r.Color) }),
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, MinWidth: core.Pt(0)},
						Children: []core.Node{
							shared.SourceAppIcon(agents.SourceApp(r.SourceApp), 14),
							core.Text{
								Content:       r.Label,
								MaxLines:      1,
								EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorText}),
							},
						},
					},
					strongValue(core.Text{
						Content: shared.FormatTokenCount(r.Total), Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorText}),
					}),
				},
			})
		}
		return core.View{
			TestID: "usage-chart-legend",
			Style: core.Style{
				Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter,
				ColumnGap: 16, RowGap: 8, MinWidth: core.Pt(0),
			},
			Children: items,
		}
	})

	moveHover := func(delta int) {
		last := len(input.Axis()) - 1
		if last < 0 {
			return
		}
		current := hover.GetUntracked()
		if current < 0 {
			current = last
		}
		next := max(current+delta, 0)
		if next > last {
			next = last
		}
		hover.Set(next)
	}

	draw := func(d *core.Drawing, _ core.Size) {
		axis := input.Axis()
		series := input.Series()
		hourMode := input.Hour()
		viewWidth := chartViewWidth(width.Get())
		inner := chartInnerWidth(viewWidth)
		innerHeight := float64(chartInnerHeight)
		left := float64(chartPadLeft)
		top := float64(chartPadTop)
		height := float64(chartHeight)

		peak := 0.0
		for _, item := range series {
			for _, value := range item.Values {
				if value > peak {
					peak = value
				}
			}
		}
		maxY := niceCeil(peak)
		palette := ui.ColorsOf(cx).Now()
		gridColor := palette.Border
		labelColor := palette.Text
		dotStroke := palette.Surface
		font := core.Font{Size: ui.TypeCaption.FontSize, Weight: ui.TypeCaption.FontWeight}

		d.SetLineWidth(1).SetTextBaseline(core.BaselineMiddle)
		for _, tick := range chartGridTicks(maxY) {
			y := float32(tick.Y)
			d.SetStrokeColor(gridColor).BeginPath().
				MoveTo(float32(left), y).
				LineTo(float32(left+inner), y).
				Stroke()
			d.SetFillColor(labelColor).SetTextAlign(core.TextAlignEnd).
				FillText(tick.Label, float32(left-8), y, font)
		}

		d.SetTextAlign(core.TextAlignCenter)
		for _, tick := range chartXTicks(axis, hourMode, inner) {
			d.FillText(tick.Label, float32(tick.X), float32(height-8), font)
		}

		if len(axis) > 1 {
			for _, item := range series {
				if len(item.Values) == 0 {
					continue
				}
				d.SetStrokeColor(sourceCoreColor(item.Color)).SetLineWidth(2).
					SetLineCap(core.CapRound).SetLineJoin(core.JoinRound).BeginPath()
				if hourMode {
					d.MoveTo(float32(left), float32(chartYAt(item.Values[0], maxY, innerHeight)))
					for index, value := range item.Values {
						d.LineTo(
							float32(chartXAt(index, len(axis), true, inner)),
							float32(chartYAt(value, maxY, innerHeight)),
						)
					}
					last := len(item.Values) - 1
					d.LineTo(
						float32(left+inner),
						float32(chartYAt(item.Values[last], maxY, innerHeight)),
					)
				} else {
					for index, value := range item.Values {
						x := float32(chartXAt(index, len(axis), false, inner))
						y := float32(chartYAt(value, maxY, innerHeight))
						if index == 0 {
							d.MoveTo(x, y)
						} else {
							d.LineTo(x, y)
						}
					}
				}
				d.Stroke()
			}
		} else if len(axis) == 1 {
			for _, item := range series {
				value := 0.0
				if len(item.Values) > 0 {
					value = item.Values[0]
				}
				if value <= 0 {
					continue
				}
				d.SetFillColor(sourceCoreColor(item.Color)).BeginPath().
					Arc(
						float32(chartXAt(0, len(axis), hourMode, inner)),
						float32(chartYAt(value, maxY, innerHeight)),
						3.5, 0, float32(2*math.Pi), false,
					).Fill()
			}
		}

		index := hover.Get()
		if index >= 0 && index < len(axis) {
			hoverX := chartXAt(index, len(axis), hourMode, inner)
			cursorColor := palette.Text
			d.Save().SetLineDash(3, 3).SetStrokeColor(cursorColor).SetLineWidth(1).BeginPath().
				MoveTo(float32(hoverX), float32(top)).
				LineTo(float32(hoverX), float32(top+innerHeight)).
				Stroke().Restore()
			if len(axis) > 1 {
				for _, row := range chartHoverRows(series, index) {
					d.SetFillColor(sourceCoreColor(row.Color)).SetStrokeColor(dotStroke).SetLineWidth(1.5).BeginPath().
						Arc(
							float32(hoverX),
							float32(chartYAt(row.Value, maxY, innerHeight)),
							3.5, 0, float32(2*math.Pi), false,
						).Fill().Stroke()
				}
			}
		}
	}

	canvas := core.Canvas{
		TestID: "usage-chart",
		Style:  core.Style{Width: core.Pct(100), Height: core.Pt(chartHeight)},
		Draw:   draw,
	}

	tooltipBaseStyle := core.Style{
		Position:     core.Absolute,
		MinWidth:     core.Pt(148),
		MaxWidth:     core.Pct(100),
		Padding:      core.Symmetric(8, 10),
		Gap:          3,
		CornerRadius: ui.RadiusInset,
		BorderWidth:  1,
	}
	tooltip := core.Show{
		When: func() bool {
			index := hover.Get()
			axis := input.Axis()
			return index >= 0 && index < len(axis)
		},
		Then: func(*core.Scope) core.Node {
			return core.View{
				TestID:        "usage-chart-tooltip",
				Role:          core.RoleStatus,
				LiveRegion:    core.LiveRegionPolite,
				PointerEvents: core.PointerEventsNone,
				Style:         tooltipBaseStyle,
				StyleFunc: func() core.Style {
					index := hover.Get()
					axis := input.Axis()
					if index < 0 || index >= len(axis) {
						return tooltipBaseStyle
					}
					hourMode := input.Hour()
					viewWidth := chartViewWidth(width.Get())
					inner := chartInnerWidth(viewWidth)
					hoverX := chartXAt(index, len(axis), hourMode, inner)
					bubbleWidth := math.Max(tooltipWidth.Get(), 148)
					left := clampCenteredOffset(hoverX, bubbleWidth, viewWidth) - bubbleWidth/2
					return ui.FinOf(cx).Menu().Over(core.Style{
						Top:  core.Pt(8),
						Left: core.Pt(core.Points(left)),
					})
				},
				OnLayout: func(bounds core.Bounds) {
					tooltipWidth.Set(float64(bounds.Size.Width))
				},
				Children: []core.Node{
					core.Dynamic(func(*core.Scope) core.Node {
						index := hover.Get()
						axis := input.Axis()
						if index < 0 || index >= len(axis) {
							return core.Group(nil)
						}
						bucket := axis[index]
						hourMode := input.Hour()
						rows := chartHoverRows(input.Series(), index)
						children := []core.Node{
							mediumCaption(core.Text{
								TestID:        "usage-chart-tooltip-title",
								Content:       chartTooltipTitle(bucket, hourMode),
								MaxLines:      1,
								EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorText}),
							}),
						}
						if len(rows) == 0 {
							children = append(children, core.Text{
								TestID:  "usage-chart-tooltip-empty",
								Content: "无消耗", Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted}),
							})
							return shared.StackGap(3, children...)
						}
						for _, row := range rows {
							r := row
							children = append(children, shared.RowGap(6,
								legendDot(func() core.Color { return sourceCoreColor(r.Color) }),
								shared.SourceAppIcon(agents.SourceApp(r.SourceApp), 12),
								fillCaption(core.Text{
									Content:       r.Label,
									MaxLines:      1,
									EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorText}),
								}),
								strongValue(core.Text{
									Content: shared.FormatTokenCount(r.Value), Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorText}),
								}),
							))
						}
						children = append(children, shared.StackGap(6,
							shared.Divider(),
							core.View{
								TestID: "usage-chart-tooltip-total",
								Children: []core.Node{
									shared.Row(
										semiboldCaption(core.Text{
											Content: "合计", Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorText}),
										}),
										shared.Spacer(),
										strongValue(core.Text{
											Content: shared.FormatTokenCount(tooltipRowsTotal(rows)), Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorText}),
										}),
									),
								},
							},
						))
						return shared.StackGap(3, children...)
					}),
				},
			}
		},
	}

	interactive := core.View{
		TestID:     "usage-chart-interactive",
		Role:       core.RoleImage,
		LabelFunc:  func() string { return chartAriaLabel(input.Hour()) },
		Accessible: true,
		Focusable:  func() bool { return true },
		Style: core.Style{
			Width:  core.Pct(100),
			Height: core.Pt(chartHeight),
		},
		StyleFunc: func() core.Style {
			return core.Style{FocusVisible: ui.FocusRing(2)}
		},
		OnLayout: func(bounds core.Bounds) {
			width.Set(float64(bounds.Size.Width))
		},
		OnMouseMove: func(event core.MouseEvent) {
			axis := input.Axis()
			inner := chartInnerWidth(chartViewWidth(width.GetUntracked()))
			index := chartHoverIndex(float64(event.Position.X), len(axis), input.Hour(), inner)
			if index != hover.GetUntracked() {
				hover.Set(index)
			}
		},
		OnMouseLeave: func(core.MouseEvent) {
			hover.Set(-1)
		},
		OnFocus: func() {
			if hover.GetUntracked() < 0 {
				if count := len(input.Axis()); count > 0 {
					hover.Set(count - 1)
				}
			}
		},
		OnBlur: func() {
			hover.Set(-1)
		},
		OnKeyDown: func(event core.KeyEvent) bool {
			switch strings.ToLower(event.Key) {
			case "left", "arrowleft":
				moveHover(-1)
				return true
			case "right", "arrowright":
				moveHover(1)
				return true
			case "home":
				if len(input.Axis()) > 0 {
					hover.Set(0)
				} else {
					hover.Set(-1)
				}
				return true
			case "end":
				if count := len(input.Axis()); count > 0 {
					hover.Set(count - 1)
				} else {
					hover.Set(-1)
				}
				return true
			case "escape":
				hover.Set(-1)
				return false
			}
			return false
		},
		Children: []core.Node{canvas},
	}

	plot := core.View{
		TestID: "usage-chart-plot",
		Style: core.Style{
			Position: core.Relative,
			Width:    core.Pct(100),
			Height:   core.Pt(chartHeight),
			MinWidth: core.Pt(chartMinWidth),
		},
		Children: []core.Node{
			interactive,
			tooltip,
		},
	}

	return shared.StackGap(6, legend, plot)
}
