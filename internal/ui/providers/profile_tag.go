package providers

import (
	_ "embed"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// dsWhaleSVGMarkup：DeepSeek 官方文档站 favicon
// （https://api-docs.deepseek.com/zh-cn/img/favicon.svg）的原样 SVG 资产。
// 它是 ui-design-language 登记的固定品牌色例外（#4D6BFE），不随主题/按钮前景色重着色。
//
//go:embed dsh_favicon.svg
var dsWhaleSVGMarkup string

var (
	dsWhaleOnce sync.Once
	dsWhale     *core.SVG
)

// dsWhaleIcon 返回共享解析结果；SVG 自带固定品牌蓝色，不随按钮/主题前景色变化。
func dsWhaleIcon() *core.SVG {
	dsWhaleOnce.Do(func() {
		dsWhale = core.MustParseSVG([]byte(dsWhaleSVGMarkup))
	})
	return dsWhale
}

// profileTag：DSH 目标条目固定显示的小鲸鱼 + profile name tag。非 DSH/空
// profile 不渲染节点（各调用点仍可把它直接拼进 children）。
func profileTag(target providerTarget, testID string) core.Node {
	if target.Profile == "" {
		return core.Group(nil)
	}
	return core.View{
		TestID: testID,
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4,
			Padding: core.Symmetric(2, 8), CornerRadius: ui.RadiusCard, BorderWidth: 1,
			Background: core.ColorSurface, BorderColor: ui.ColorLine,
			FlexShrink: core.NoShrink,
		},
		Children: []core.Node{
			core.Icon{SVGFunc: dsWhaleIcon, Style: core.Style{Width: core.Pt(16), Height: core.Pt(12)}},
			core.Text{
				Content: target.Profile, Style: ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium}).Merge(core.Style{Color: core.ColorText}),
			},
		},
	}
}
