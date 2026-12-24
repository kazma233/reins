package sessions

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// 以下辅助统一会话页的文本截断与语义样式，避免各视图重复拼装 core.Style。
func noWrap(base core.Style) core.Style {
	return base.Merge(core.Style{WhiteSpace: core.WhiteSpaceNoWrap})
}

// shrink 让行内可伸缩文本收缩，避免把兄弟控件挤出容器。
func shrink(base core.Style) core.Style {
	return base.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)})
}

// grow 让值占据行内剩余宽度，空间不足时可收缩。
func grow(base core.Style) core.Style {
	return base.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)})
}

// truncate 让单行文本占满、收缩并省略尾部。
func truncate(base core.Style) core.Style {
	return base.Merge(core.Style{
		FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), WhiteSpace: core.WhiteSpaceNoWrap,
	})
}

func mediumCaption() core.Style {
	return ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium})
}

func semiboldLabel() core.Style {
	return ui.TypeLabel.Merge(core.Style{FontWeight: ui.Semibold})
}

// inlineImageStyle 给 data URI 内容图片加纯黑/纯白 10% 的内嵌 1px 描边；
// 不用带色相的文本色，否则图片边缘会泛色。
func inlineImageStyle(cx *core.Scope) core.Style {
	outline := ui.Black(0.1)
	if cx.Dark() {
		outline = ui.White(0.1)
	}
	return core.Style{OutlineWidth: 1, OutlineOffset: -1, OutlineColor: outline}
}

// chipNode 是事件头部与子代理元数据行共用的紧凑 inset 标签+值条。
func chipNode(testID, label string, value core.Node) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		return core.View{
			TestID: testID,
			Style: core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4,
				Padding: core.Symmetric(2, 8), CornerRadius: ui.RadiusInset,
			},
			StyleFunc: ui.Filled(colors.Inset),
			Children: []core.Node{
				core.Text{Content: label, Style: mediumCaption(), StyleFunc: ui.Colored(colors.Muted)},
				value,
			},
		}
	})
}
