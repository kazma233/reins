package sessions

import (
	"strings"
	"unicode"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// prepareMarkdown 给普通文本行的单换行补硬换行：NSGo 默认 CommonMark 软换行会合并成空格，
// 会话正文需要像 marked 的 breaks 选项一样把单换行显示为换行。
func prepareMarkdown(source string) string {
	source = strings.ReplaceAll(source, "\r\n", "\n")
	source = strings.ReplaceAll(source, "\r", "\n")
	lines := strings.Split(source, "\n")
	inFence := false
	fenceChar := byte(0)
	for i := range lines {
		trimmed := strings.TrimSpace(lines[i])
		if inFence {
			if len(trimmed) >= 3 && trimmed[0] == fenceChar && strings.Count(trimmed, string(fenceChar)) >= 3 {
				inFence = false
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = true
			fenceChar = trimmed[0]
			continue
		}
		if i == len(lines)-1 {
			continue
		}
		rawLine := lines[i]
		if trimmed == "" || strings.TrimSpace(lines[i+1]) == "" {
			continue
		}
		// 结构块边界保持各自行，不能追加硬换行破坏语义。
		if markdownLineStartsBlock(trimmed) || markdownLineStartsBlock(strings.TrimSpace(lines[i+1])) {
			continue
		}
		if strings.HasSuffix(rawLine, "  ") || strings.HasSuffix(strings.TrimRight(rawLine, " \t"), `\`) {
			continue
		}
		lines[i] = strings.TrimRight(rawLine, " \t") + "  "
	}
	return strings.Join(lines, "\n")
}

func markdownLineStartsBlock(trimmed string) bool {
	if trimmed == "" {
		return false
	}
	switch trimmed[0] {
	case '#', '>', '|', '`', '~':
		return true
	}
	if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "+ ") {
		return true
	}
	if strings.HasPrefix(trimmed, "---") || strings.HasPrefix(trimmed, "***") || strings.HasPrefix(trimmed, "___") {
		return true
	}
	// 有序列表标记如 "1. " 或 "1) "。
	j := 0
	for j < len(trimmed) && unicode.IsDigit(rune(trimmed[j])) {
		j++
	}
	if j > 0 && j+1 < len(trimmed) && (trimmed[j] == '.' || trimmed[j] == ')') && trimmed[j+1] == ' ' {
		return true
	}
	return false
}

func openSafeLink(cx *core.Scope, target string) {
	if core.CheckLinkURL(target) != nil {
		return
	}
	cx.OpenURL(target, nil)
}

// markdownView 渲染对话正文（GFM 表格/任务列表/删除线）。原始 HTML 按可见文本展示
// （NoHTML），链接经安全 URL 检查才打开，Markdown 图片不在渲染阶段拉取外链。
func markdownView(cx *core.Scope, content string) core.Node {
	return ui.TextView{
		Markdown: prepareMarkdown(content),
		Options:  textview.Options{NoHTML: true},
		OnLinkPress: func(event textview.LinkPressEvent) {
			openSafeLink(cx, event.URL)
		},
		RenderImage: func(cx *core.Scope, image textview.Image) core.Node {
			colors := ui.ColorsOf(cx)
			if strings.HasPrefix(image.Src, "data:image/") {
				return core.Image{
					Source: core.Src(image.Src),
					Style:  core.Style{MaxWidth: core.Pct(100), MaxHeight: core.Pt(320), CornerRadius: ui.RadiusInset},
					StyleFunc: func() core.Style {
						return inlineImageStyle(cx)
					},
				}
			}
			return core.Text{
				Content:   "[图片] " + image.Alt,
				Style:     ui.TypeCaption,
				StyleFunc: ui.Colored(colors.Muted),
			}
		},
	}
}

func codeSurfaceStyle(cx *core.Scope) core.Style {
	colors := ui.ColorsOf(cx)
	return core.Style{
		Background:   colors.Inset(),
		BorderColor:  colors.Line(),
		BorderWidth:  1,
		CornerRadius: ui.RadiusInset,
	}
}

func codeBlock(cx *core.Scope, maxHeight core.Points, padding core.Edges, scrollable bool, children ...core.Node) core.Node {
	style := core.Style{Padding: padding}
	if maxHeight > 0 {
		style.MaxHeight = core.Pt(maxHeight)
	}
	styleFunc := func() core.Style { return codeSurfaceStyle(cx) }
	if scrollable {
		return core.Scroll{Style: style, StyleFunc: styleFunc, Children: children}
	}
	return core.View{Style: style, StyleFunc: styleFunc, Children: children}
}

func preformattedBlock(cx *core.Scope, content string, scrollable bool) core.Node {
	colors := ui.ColorsOf(cx)
	return codeBlock(cx, 320, core.Symmetric(8, 10), scrollable, core.Text{
		Content:   content,
		Style:     ui.TypeCode,
		StyleFunc: ui.Colored(colors.Code),
	})
}

func messageBlockContent(cx *core.Scope, kind, content string, scrollable bool) core.Node {
	if isMarkdownBlock(kind) {
		return markdownView(cx, content)
	}
	return preformattedBlock(cx, content, scrollable)
}
