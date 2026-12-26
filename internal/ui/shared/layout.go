package shared

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// Shared layout spacing. Keep page gutters, card padding and section gaps
// consistent across feature pages. Section gaps stay at least twice the
// within-card gap so space carries grouping before borders do.
const (
	pageGutter       core.Points = 20
	pageHeaderTop    core.Points = 16
	pageHeaderBottom core.Points = 14
	pageBodyTop      core.Points = 16
	pageBodyBottom   core.Points = 32
	sectionGap       core.Points = 24
	cardPadding      core.Points = 16
	cardGap          core.Points = 12
	cardHeaderPadX   core.Points = 16
	cardHeaderPadY   core.Points = 12
	cardFooterPadX   core.Points = 16
	cardFooterPadY   core.Points = 10
)

func tokenText(content string, style core.Style, color func() core.Color) core.Text {
	return core.Text{Content: content, Style: style, StyleFunc: ui.Colored(color)}
}

// cardSurfaceStyle is the single card finish used by cards and panels: the
// card surface with a transparent 1pt border and the better-ui layered
// shadow ring, so cards lift off the page like a hairline card in both
// appearances while forced-colors still has an edge to draw. Dark mode keeps
// only the white alpha ring because black lift disappears on dark surfaces.
func cardSurfaceStyle(cx *core.Scope) core.Style {
	base := ui.CardStyle(cx)
	base.BorderColor = core.Transparent
	if cx.Dark() {
		base.Shadows = []core.BoxShadow{ui.Shadow(0, 0, 0, 1, ui.White(0.08))}
	} else {
		base.Shadows = []core.BoxShadow{
			ui.Shadow(0, 0, 0, 1, ui.Black(0.06)),
			ui.Shadow(0, 1, 2, -1, ui.Black(0.06)),
			ui.Shadow(0, 2, 4, 0, ui.Black(0.04)),
		}
	}
	return base
}

// flatCardSurfaceStyle is the quiet card finish for surfaces nested inside a
// dialog or panel: the semantic surface and border without a second elevation
// shadow, so only the containing dialog or panel floats.
func flatCardSurfaceStyle(cx *core.Scope) core.Style {
	return ui.CardStyle(cx)
}

// CardSurfaceStyle exposes the shared card finish to custom pressable cards
// (such as session list cards) that merge hover/selected state on top.
func CardSurfaceStyle(cx *core.Scope) core.Style { return cardSurfaceStyle(cx) }

// cardBandColor is the header/footer band color: the recessed inset in light
// mode and the raised surface in dark mode, where a darker inset would vanish
// against the card body.
func cardBandColor(cx *core.Scope) core.Color {
	colors := ui.ColorsOf(cx)
	if cx.Dark() {
		return colors.Raised()
	}
	return colors.Inset()
}

func topBandRadii() core.Corners {
	r := ui.RadiusCard - 1
	return core.Corners{TopLeft: r, TopRight: r}
}

func bottomBandRadii() core.Corners {
	r := ui.RadiusCard - 1
	return core.Corners{BottomLeft: r, BottomRight: r}
}

func allBandRadii() core.Corners {
	r := ui.RadiusCard - 1
	return core.Corners{TopLeft: r, TopRight: r, BottomLeft: r, BottomRight: r}
}

func headerBand(children []core.Node, testID string, gap core.Points, radii core.Corners, padding core.Edges) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		return core.View{
			TestID: testID,
			Style: core.Style{
				Direction:    core.Column,
				AlignItems:   core.AlignStretch,
				Gap:          gap,
				Padding:      padding,
				Borders:      core.Edges{Bottom: 1},
				FlexShrink:   core.NoShrink,
				CornerRadii:  radii,
				BorderCurve:  core.BorderCurveContinuous,
				BorderColors: core.EdgeColors{Bottom: ui.ColorsOf(cx).Line()},
			},
			StyleFunc: func() core.Style {
				colors := ui.ColorsOf(cx)
				return core.Style{
					Background:   cardBandColor(cx),
					BorderColors: core.EdgeColors{Bottom: colors.Line()},
				}
			},
			Children: children,
		}
	})
}

func footerBand(children []core.Node, testID string, radii core.Corners, padding core.Edges) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		return core.View{
			TestID: testID,
			Style: core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap, Gap: 8,
				Padding:     padding,
				Borders:     core.Edges{Top: 1},
				FlexShrink:  core.NoShrink,
				CornerRadii: radii,
				BorderCurve: core.BorderCurveContinuous,
			},
			StyleFunc: func() core.Style {
				colors := ui.ColorsOf(cx)
				return core.Style{
					Background:   cardBandColor(cx),
					BorderColors: core.EdgeColors{Top: colors.Line()},
				}
			},
			Children: children,
		}
	})
}

func cardHeaderBand(children []core.Node, testID string, gap core.Points, radii core.Corners) core.Node {
	return headerBand(children, testID, gap, radii, core.Edges{
		Top: cardHeaderPadY, Right: cardHeaderPadX, Bottom: cardHeaderPadY, Left: cardHeaderPadX,
	})
}

func cardFooterBand(children []core.Node, testID string, radii core.Corners) core.Node {
	return footerBand(children, testID, radii, core.Edges{
		Top: cardFooterPadY, Right: cardFooterPadX, Bottom: cardFooterPadY, Left: cardFooterPadX,
	})
}

func titleBlock(colors ui.Colors, title, meta string, tip func() string) core.Node {
	line := make([]core.Node, 0, 2)
	if title != "" {
		line = append(line, core.Text{
			Content: title, Role: core.RoleHeader, Style: ui.TypeTitle, StyleFunc: ui.Colored(colors.Text),
		})
	}
	if tip != nil {
		line = append(line, InfoTipFunc(tip))
	}
	children := make([]core.Node, 0, 2)
	if len(line) > 0 {
		children = append(children, core.View{
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
			Children: line,
		})
	}
	if meta != "" {
		children = append(children, core.Text{
			Content: meta, Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted),
		})
	}
	return core.View{
		Style:    core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 2},
		Children: children,
	}
}

func headerRowNode(colors ui.Colors, title, meta string, tip func() string, actions []core.Node) core.Node {
	children := []core.Node{titleBlock(colors, title, meta, tip)}
	if len(actions) > 0 {
		children = append(children, core.View{
			Style: core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap,
				JustifyContent: core.JustifyEnd, Gap: 8, FlexShrink: core.NoShrink,
			},
			Children: actions,
		})
	}
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12}, Children: children}
}

// BackButton is the shared page-level return control: an icon-only ghost
// button with a leading arrow, placed at the leading edge of a PageHeader.
// The label stays as the accessible name and tooltip.
func BackButton(label, testID string, onPress func()) core.Node {
	return ui.IconButton{
		Icon: lucide.ArrowLeft, Label: label,
		Variant: ui.IconButtonGhost,
		OnPress: onPress, TestID: testID,
	}
}

// PageHeader is the plain system-style header at the top of a feature page:
// title and optional meta on the left, page-level actions on the right. It
// has no colored band, only a hairline separating it from the page body.
func PageHeader(title, meta string, actions ...core.Node) core.Node {
	return pageHeader(nil, title, meta, actions...)
}

// PageHeaderWithBack is PageHeader with the shared return control before the
// title, for subpages inside a top-level feature.
func PageHeaderWithBack(back core.Node, title, meta string, actions ...core.Node) core.Node {
	return pageHeader(back, title, meta, actions...)
}

func pageHeader(back core.Node, title, meta string, actions ...core.Node) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		titleNode := core.Text{Content: title, Role: core.RoleHeader, Style: ui.TypeHeading, StyleFunc: ui.Colored(colors.Text)}
		var metaNode core.Node
		if meta != "" {
			metaNode = core.Text{Content: meta, Style: ui.TypeCaption, StyleFunc: ui.Colored(colors.Muted)}
		}
		return renderPageHeader(colors, back, titleNode, metaNode, actions)
	})
}

// PageHeaderNodes is PageHeader with caller-built title and meta nodes, so a
// page can attach reactive content and accessibility metadata to them.
func PageHeaderNodes(back core.Node, title core.Node, meta core.Node, actions ...core.Node) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		return renderPageHeader(ui.ColorsOf(cx), back, title, meta, actions)
	})
}

func renderPageHeader(colors ui.Colors, back core.Node, titleNode, metaNode core.Node, actions []core.Node) core.Node {
	titleChildren := make([]core.Node, 0, 2)
	if titleNode != nil {
		titleChildren = append(titleChildren, titleNode)
	}
	if metaNode != nil {
		titleChildren = append(titleChildren, metaNode)
	}
	children := make([]core.Node, 0, 3)
	if back != nil {
		children = append(children, back)
	}
	children = append(children, core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 2}, Children: titleChildren})
	if len(actions) > 0 {
		children = append(children, core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap, JustifyContent: core.JustifyEnd, Gap: 8}, Children: actions})
	}
	return core.View{
		TestID: "page-header",
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, FlexShrink: core.NoShrink,
			Padding: core.Edges{Top: pageHeaderTop, Right: pageGutter, Bottom: pageHeaderBottom, Left: pageGutter},
			Borders: core.Edges{Bottom: 1},
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Background(), BorderColors: core.EdgeColors{Bottom: colors.Line()}}
		},
		Children: children,
	}
}

// PageBody is the standard vertical page body below PageHeader: one scroll
// region filling the remaining height, with the page gutter and a gap
// between sections.
func PageBody(children ...core.Node) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		return core.Scroll{
			Style: core.Style{
				FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MinHeight: core.Pt(0),
			},
			StyleFunc: ui.Filled(colors.Background),
			Children: []core.Node{
				core.View{
					Style: core.Style{
						Padding: core.Edges{Top: pageBodyTop, Right: pageGutter, Bottom: pageBodyBottom, Left: pageGutter},
						Gap:     sectionGap,
					},
					Children: children,
				},
			},
		}
	})
}

// SectionTitle is a section heading inside a page or card.
func SectionTitle(text string) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		return core.Text{Content: text, Role: core.RoleHeader, Style: ui.TypeTitle, StyleFunc: ui.Colored(colors.Text)}
	})
}

// Muted is a small muted single-line text.
func Muted(text string) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		return tokenText(text, ui.TypeCaption, ui.ColorsOf(cx).Muted)
	})
}

// Body is standard body text.
func Body(text string) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		return tokenText(text, ui.TypeBody, ui.ColorsOf(cx).Text)
	})
}

// EmptyState is the centered muted placeholder for an empty region.
func EmptyState(text string, testID string) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		return core.View{
			TestID: testID,
			Style:  core.Style{Padding: core.All(24), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
			Children: []core.Node{
				tokenText(text, ui.TypeBody, colors.Muted),
			},
		}
	})
}

// EmptyStateFill is the full-area muted placeholder for an empty list or
// page region. Unlike EmptyState it grows into the remaining space so its
// message sits centered vertically as well as horizontally.
func EmptyStateFill(text string, testID string) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		label := tokenText(text, ui.TypeBody, colors.Muted)
		label.Style = label.Style.Merge(core.Style{TextAlign: core.TextAlignCenter})
		return core.View{
			TestID: testID,
			Style: core.Style{
				FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0),
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Padding: core.All(24),
			},
			Children: []core.Node{label},
		}
	})
}

// FormGroupProps configures a labeled group of related dialog form fields.
type FormGroupProps struct {
	Title    string
	Children []core.Node
	TestID   string
	// Gap is the spacing between fields; 10 when zero.
	Gap core.Points
}

// FormGroup groups related dialog form fields under a muted caption heading.
func FormGroup(p FormGroupProps) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		gap := p.Gap
		if gap == 0 {
			gap = 10
		}
		children := make([]core.Node, 0, 2)
		if p.Title != "" {
			colors := ui.ColorsOf(cx)
			children = append(children, core.Text{
				Content: p.Title, Role: core.RoleHeader,
				Style:     ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium}),
				StyleFunc: ui.Colored(colors.Muted),
			})
		}
		if len(p.Children) > 0 {
			children = append(children, core.View{Style: core.Style{Gap: gap}, Children: p.Children})
		}
		if len(children) == 0 {
			return core.Group(nil)
		}
		return core.View{TestID: p.TestID, Style: core.Style{Gap: 6, MinWidth: core.Pt(0)}, Children: children}
	})
}

// Toolbar lays controls out left to right and wraps them onto another line
// when the row runs out of room. It adds no background band.
func Toolbar(children ...core.Node) core.Node {
	return ui.Wrap{Children: children}
}

// ToolbarRow lays controls out in one horizontal row without wrapping.
func ToolbarRow(children ...core.Node) core.Node {
	return ui.HStack{Gap: 8, Children: children}
}

// Card is the standard card surface for content without a header/footer band.
// Cards with title/actions/footer use SectionCard; column or page containers
// use Panel.
func Card(children []core.Node, testID string) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		return core.View{
			TestID: testID,
			Style: core.Style{
				Direction: core.Column, Padding: core.All(cardPadding), Gap: cardGap, MinWidth: core.Pt(0),
			},
			StyleFunc: func() core.Style { return cardSurfaceStyle(cx) },
			Children:  children,
		}
	})
}

// FlatCard is Card without elevation for content nested inside a dialog or
// panel where the parent already provides the floating surface.
func FlatCard(children []core.Node, testID string) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		return core.View{
			TestID: testID,
			Style: core.Style{
				Direction: core.Column, Padding: core.All(cardPadding), Gap: cardGap, MinWidth: core.Pt(0),
			},
			StyleFunc: func() core.Style { return flatCardSurfaceStyle(cx) },
			Children:  children,
		}
	})
}

// SectionCardProps configures the standard three-part card: header band
// (custom Header nodes and/or title/meta/actions), body content and footer
// band actions. Card body uses the card surface; bands use a recessed/raised
// semantic color separated by hairlines.
type SectionCardProps struct {
	// Header holds custom header content rows. When Title/Meta/Actions are also
	// set, the title row is placed first.
	Header   []core.Node
	Title    string
	Meta     string
	Actions  []core.Node
	Children []core.Node
	Footer   []core.Node
	TestID   string
	// HeaderTestID and FooterTestID name the optional header/footer bands.
	HeaderTestID string
	FooterTestID string
	// Style merges onto the outer card (for example flex size on metric cards).
	Style core.Style
	// BodyGap overrides the default 12pt gap between body children.
	BodyGap core.Points
	// Flat drops the card's elevation shadow for content nested inside a
	// dialog or panel; the Surface and Border remain.
	Flat bool
}

// SectionCard renders the standard banded card with a consistent
// header/body/footer hierarchy. Use Card for content-only cards.
func SectionCard(p SectionCardProps) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		children := make([]core.Node, 0, 3)
		headerNodes := append([]core.Node{}, p.Header...)
		if p.Title != "" || p.Meta != "" || len(p.Actions) > 0 {
			headerNodes = append([]core.Node{headerRowNode(colors, p.Title, p.Meta, nil, p.Actions)}, headerNodes...)
		}
		hasBody := len(p.Children) > 0
		hasFooter := len(p.Footer) > 0
		hasHeader := len(headerNodes) > 0
		if hasHeader {
			radii := topBandRadii()
			if !hasBody && !hasFooter {
				radii = allBandRadii()
			}
			children = append(children, cardHeaderBand(headerNodes, p.HeaderTestID, 8, radii))
		}
		if hasBody {
			gap := p.BodyGap
			if gap == 0 {
				gap = cardGap
			}
			children = append(children, core.View{
				Style:    core.Style{Padding: core.All(cardPadding), Gap: gap, MinWidth: core.Pt(0)},
				Children: p.Children,
			})
		}
		if hasFooter {
			radii := bottomBandRadii()
			if !hasHeader && !hasBody {
				radii = allBandRadii()
			}
			children = append(children, cardFooterBand(p.Footer, p.FooterTestID, radii))
		}
		outerStyle := core.Style{Direction: core.Column, MinWidth: core.Pt(0)}.Merge(p.Style)
		flat := p.Flat
		return core.View{
			TestID: p.TestID,
			Style:  outerStyle,
			StyleFunc: func() core.Style {
				if flat {
					return flatCardSurfaceStyle(cx)
				}
				return cardSurfaceStyle(cx)
			},
			Children: children,
		}
	})
}

// InsetProps configures a recessed surface inside a card or dialog for local
// metadata, previews or grouped rows.
type InsetProps struct {
	Children []core.Node
	TestID   string
	Gap      core.Points
	Style    core.Style
}

// Inset renders a recessed well inside a card/panel/dialog: semantic inset
// fill, hairline border and the smaller nested radius.
func Inset(p InsetProps) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		gap := p.Gap
		if gap == 0 {
			gap = 8
		}
		style := core.Style{
			Padding: core.All(12), Gap: gap, CornerRadius: ui.RadiusInset,
			BorderCurve: core.BorderCurveContinuous, BorderWidth: 1, MinWidth: core.Pt(0),
		}.Merge(p.Style)
		return core.View{
			TestID: p.TestID,
			Style:  style,
			StyleFunc: func() core.Style {
				colors := ui.ColorsOf(cx)
				return core.Style{Background: colors.Inset(), BorderColor: colors.Line()}
			},
			Children: p.Children,
		}
	})
}

// InsetBox is Inset with the default gap for a plain child list.
func InsetBox(children []core.Node, testID string) core.Node {
	return Inset(InsetProps{Children: children, TestID: testID})
}

// SectionProps configures a page-level section: an unboxed title row
// (title, optional InfoTip and right-side actions) above grouped content.
type SectionProps struct {
	Title        string
	Meta         string
	Tip          string
	TipFunc      func() string
	Actions      []core.Node
	Header       []core.Node
	Children     []core.Node
	TestID       string
	HeaderTestID string
}

// Section groups a page region with clear space between the header and its
// content; the section itself adds no card border so cards/panels inside stay
// the primary surfaces.
func Section(p SectionProps) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		children := make([]core.Node, 0, 2)
		tip := p.TipFunc
		if tip == nil && p.Tip != "" {
			tipText := p.Tip
			tip = func() string { return tipText }
		}
		headerNodes := append([]core.Node{}, p.Header...)
		if p.Title != "" || p.Meta != "" || tip != nil || len(p.Actions) > 0 {
			headerNodes = append([]core.Node{headerRowNode(colors, p.Title, p.Meta, tip, p.Actions)}, headerNodes...)
		}
		if len(headerNodes) > 0 {
			children = append(children, core.View{
				TestID:   p.HeaderTestID,
				Style:    core.Style{Direction: core.Column, Gap: 8, MinWidth: core.Pt(0)},
				Children: headerNodes,
			})
		}
		if len(p.Children) > 0 {
			children = append(children, core.View{Style: core.Style{Gap: 12, MinWidth: core.Pt(0)}, Children: p.Children})
		}
		return core.View{TestID: p.TestID, Style: core.Style{Gap: 12, MinWidth: core.Pt(0)}, Children: children}
	})
}

// PanelProps configures a column/section container panel with a header band,
// padded body and optional footer band. Panels can fill the remaining height
// so a body child such as a core.Scroll scrolls independently.
type PanelProps struct {
	Title        string
	Meta         string
	Actions      []core.Node
	Header       []core.Node
	HeaderTestID string
	Children     []core.Node
	Footer       []core.Node
	FooterTestID string
	TestID       string
	Fill         bool
	// BodyPadding defaults to 16 when zero.
	BodyPadding core.Points
	// BodyGap defaults to 12 when zero.
	BodyGap core.Points
}

// Panel renders a card-surfaced container with a header band, body and
// optional footer. Use it for page regions and independently scrolling
// columns; cards inside keep their own flat card surface.
func Panel(p PanelProps) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		children := make([]core.Node, 0, 3)
		headerNodes := append([]core.Node{}, p.Header...)
		if p.Title != "" || p.Meta != "" || len(p.Actions) > 0 {
			headerNodes = append([]core.Node{headerRowNode(colors, p.Title, p.Meta, nil, p.Actions)}, headerNodes...)
		}
		hasBody := len(p.Children) > 0
		hasFooter := len(p.Footer) > 0
		hasHeader := len(headerNodes) > 0
		if hasHeader {
			radii := topBandRadii()
			if !hasBody && !hasFooter {
				radii = allBandRadii()
			}
			children = append(children, cardHeaderBand(headerNodes, p.HeaderTestID, 8, radii))
		}
		if hasBody {
			padding := p.BodyPadding
			if padding == 0 {
				padding = cardPadding
			}
			gap := p.BodyGap
			if gap == 0 {
				gap = cardGap
			}
			bodyStyle := core.Style{Padding: core.All(padding), Gap: gap, MinWidth: core.Pt(0)}
			if p.Fill {
				bodyStyle = bodyStyle.Merge(core.Style{
					FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0),
				})
			}
			children = append(children, core.View{Style: bodyStyle, Children: p.Children})
		}
		if hasFooter {
			radii := bottomBandRadii()
			if !hasHeader && !hasBody {
				radii = allBandRadii()
			}
			children = append(children, cardFooterBand(p.Footer, p.FooterTestID, radii))
		}
		outerStyle := core.Style{Direction: core.Column, MinWidth: core.Pt(0)}
		if p.Fill {
			outerStyle = outerStyle.Merge(core.Style{
				FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0),
			})
		}
		return core.View{
			TestID:    p.TestID,
			Style:     outerStyle,
			StyleFunc: func() core.Style { return cardSurfaceStyle(cx) },
			Children:  children,
		}
	})
}

// Divider is a hairline separator using the theme's line token.
func Divider() core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Height: core.Pt(1)}, StyleFunc: ui.Filled(ui.ColorsOf(cx).Line)}
	})
}

// Spacer expands to take the remaining space in a row or column.
func Spacer() core.Node {
	return core.View{Style: core.Style{FlexGrow: 1}}
}

// Row is a standard horizontal stack of controls (NSGo ui.HStack, 8pt gap,
// centered across the row).
func Row(children ...core.Node) core.Node {
	return ui.HStack{Gap: 8, Children: children}
}

// RowGap is Row with a caller-chosen gap for compact metadata or dense rows.
func RowGap(gap core.Points, children ...core.Node) core.Node {
	return ui.HStack{Gap: gap, Children: children}
}

// Wrap lays children left to right in wrapping rows, 8pt apart.
func Wrap(children ...core.Node) core.Node {
	return ui.Wrap{Children: children}
}

// Stack is a vertical flow with the standard section rhythm (8pt gap).
func Stack(children ...core.Node) core.Node {
	return core.View{Style: core.Style{Gap: 8}, Children: children}
}

// StackGap is Stack with a caller-chosen gap for compact metadata or dense
// rows inside cards and dialogs.
func StackGap(gap core.Points, children ...core.Node) core.Node {
	return core.View{Style: core.Style{Gap: gap}, Children: children}
}

// Grid lays children in a responsive equal-width grid using NSGo's grid
// layout. minColumn is the minimum width of a column; columns beyond the
// available width wrap onto the next line thanks to auto-fill.
func Grid(minColumn core.Points, gap core.Points, children ...core.Node) core.Node {
	return core.View{
		Style: core.Style{
			Display:             core.DisplayGrid,
			GridTemplateColumns: core.GridTracks(fmt.Sprintf("repeat(auto-fill, minmax(%.0fpx, 1fr))", float64(minColumn))),
			Gap:                 gap,
		},
		Children: children,
	}
}
