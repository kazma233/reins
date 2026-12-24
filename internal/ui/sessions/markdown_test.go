package sessions

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func inlineContainsBreak(inlines []textview.Inline) bool {
	for _, inline := range inlines {
		switch value := inline.(type) {
		case textview.Break:
			return true
		case textview.Strong:
			if inlineContainsBreak(value.Content) {
				return true
			}
		case textview.Emphasis:
			if inlineContainsBreak(value.Content) {
				return true
			}
		case textview.Strikethrough:
			if inlineContainsBreak(value.Content) {
				return true
			}
		}
	}
	return false
}

func inlinePlainText(inlines []textview.Inline) string {
	var builder strings.Builder
	var walk func([]textview.Inline)
	walk = func(items []textview.Inline) {
		for _, item := range items {
			switch value := item.(type) {
			case textview.Text:
				builder.WriteString(value.Text)
			case textview.Strong:
				walk(value.Content)
			case textview.Emphasis:
				walk(value.Content)
			case textview.Strikethrough:
				walk(value.Content)
			case textview.Code:
				builder.WriteString(value.Code)
			}
		}
	}
	walk(inlines)
	return builder.String()
}

func TestMarkdownGFMBreaksAndRawHTML(t *testing.T) {
	source := "| a |\n| - |\n| 1 |\n\n~~s~~\n\n- [x] done\n\n一\n二\n\n<b>x</b>\n\n<script>alert(1)</script>"
	doc := textview.ParseWith(prepareMarkdown(source), textview.Options{NoHTML: true})

	var hasTable, hasStrike, hasTaskDone, hasBreak bool
	var allText strings.Builder
	for _, block := range doc.Blocks {
		switch value := block.(type) {
		case textview.Table:
			hasTable = true
		case textview.List:
			for _, item := range value.Items {
				if item.Task && item.Done {
					hasTaskDone = true
				}
			}
		case textview.Paragraph:
			if inlineContainsBreak(value.Content) {
				hasBreak = true
			}
			var walkStrike func([]textview.Inline)
			walkStrike = func(items []textview.Inline) {
				for _, item := range items {
					switch in := item.(type) {
					case textview.Strikethrough:
						hasStrike = true
					case textview.Strong:
						walkStrike(in.Content)
					}
				}
			}
			walkStrike(value.Content)
			allText.WriteString(inlinePlainText(value.Content))
			allText.WriteByte('\n')
		}
	}
	if !hasTable {
		t.Fatal("markdown table not parsed")
	}
	if !hasStrike {
		t.Fatal("markdown strikethrough not parsed")
	}
	if !hasTaskDone {
		t.Fatal("markdown task list checkbox not parsed")
	}
	if !hasBreak {
		t.Fatal("single newline did not produce a hard break")
	}
	text := allText.String()
	if !strings.Contains(text, "<b>x</b>") || !strings.Contains(text, "<script>alert(1)</script>") {
		t.Fatalf("raw html should remain visible text, got %q", text)
	}
	if strings.Contains(text, "<b>x") && !strings.Contains(text, "<b>x</b>") {
		t.Fatalf("html text corrupted: %q", text)
	}
	if isMarkdownBlock("tool_result") || isMarkdownBlock("thinking") {
		t.Fatal("only conversation blocks should use markdown")
	}
	if !isMarkdownBlock("text") || !isMarkdownBlock("input_text") || !isMarkdownBlock("output_text") {
		t.Fatal("conversation kinds should use markdown")
	}
}

func TestMarkdownSafeLinksAndRemoteImages(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{Children: []core.Node{
			core.Text{TestID: "probe", Content: "probe"},
			markdownView(cx, "![alt](https://example.com/a.png) [link](https://example.com/doc) [bad](javascript:alert(1))"),
		}}
	})
	if !containsText(app, "[图片] alt") {
		t.Fatalf("remote markdown image should render as reference: %v", app.Texts())
	}
	for _, iv := range app.QueryMounted("role:image") {
		if iv.Kind == nsgotest.KindImage {
			t.Fatalf("remote markdown image must not mount a loading Image view: %+v", iv.Props)
		}
	}
	app.Post(func() {
		openSafeLink(scope, "javascript:alert(1)")
		openSafeLink(scope, "https://example.com/doc")
	})
	app.Settle()
	if len(app.OpenedURLs) != 1 || app.OpenedURLs[0] != "https://example.com/doc" {
		t.Fatalf("opened URLs = %v", app.OpenedURLs)
	}
}
