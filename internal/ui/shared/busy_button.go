package shared

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// BusyButtonMinWidth 估算 Busy 态（spinner + gap + label）所需宽度；
// 作为 Style.MinWidth 传给带 BusyLabel 的按钮，避免忙碌标签更宽时按钮跳宽。
func BusyButtonMinWidth(size ui.Size, busyLabel string) core.Length {
	font, inset, glyph := 13.0, 14.0, 14.0
	switch size {
	case ui.SizeSmall:
		font, inset, glyph = 12, 10, 12
	case ui.SizeLarge:
		font, inset, glyph = 14, 18, 16
	}
	width := 2*inset + glyph + 6
	for _, r := range busyLabel {
		if r <= 0x7f {
			width += 0.62 * font
		} else {
			width += font
		}
	}
	return core.Pt(core.Points(math.Ceil(width)) + 1)
}
