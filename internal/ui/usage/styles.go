package usage

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// 指标、图例与 tooltip 的文本样式都由语义字体令牌派生，统一口径后再复用。

func centerText(t core.Text) core.Text {
	t.Style.TextAlign = core.TextAlignCenter
	return t
}

func monoText(t core.Text) core.Text {
	t.Style.FontFamily = ui.Mono
	t.Style.FontVariant = core.FontTabularNums
	return t
}

func mediumCaption(t core.Text) core.Text {
	t.Style.FontVariant = core.FontTabularNums
	t.Style.FontWeight = ui.Medium
	return t
}

func strongValue(t core.Text) core.Text {
	t.Style.FontVariant = core.FontTabularNums
	t.Style.FontWeight = ui.Semibold
	t.Style.FlexShrink = core.NoShrink
	return t
}

func fillCaption(t core.Text) core.Text {
	t.Style.FlexGrow = 1
	t.Style.FlexShrink = core.Shrink(1)
	t.Style.MinWidth = core.Pt(0)
	return t
}

func semiboldCaption(t core.Text) core.Text {
	t.Style.FontWeight = ui.Semibold
	return t
}

// legendDot 是图例与 tooltip 里的固定数据色圆点，颜色来自来源调色板。
func legendDot(fill func() core.Color) core.Node {
	return core.View{
		Style: core.Style{Width: core.Pt(8), Height: core.Pt(8), CornerRadius: ui.RadiusFull, FlexShrink: core.NoShrink},
		StyleFunc: func() core.Style {
			return core.Style{Background: fill()}
		},
	}
}
