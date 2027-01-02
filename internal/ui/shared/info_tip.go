package shared

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

func InfoTip(text string) core.Node {
	return InfoTipFunc(func() string { return text })
}

func InfoTipFunc(text func() string) core.Node {
	if text == nil {
		return core.Group(nil)
	}
	return Tooltip{
		TextFunc: text,
		Trigger: TipIconButton(TipIconProps{
			Icon:      lucide.Info,
			LabelFunc: func() string { return "说明：" + text() },
			Size:      22,
			IconSize:  14,
		}),
	}
}
