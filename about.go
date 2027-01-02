package main

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/agents"
	"reins/internal/ui/shared"
)

func aboutView(cx *core.Scope, clearCaches func() error, notifier *shared.Notifier) core.Node {
	version := core.App().Version
	if version == "" {
		version = "未知"
	}
	open := core.NewSignal(cx, false)
	clearing := core.NewSignal(cx, false)
	var names strings.Builder
	for i, spec := range agents.AgentSpecs {
		if i > 0 {
			names.WriteString(" / ")
		}
		names.WriteString(spec.Label)
	}
	colors := ui.ColorsOf(cx)
	const clearSuccessMessage = "缓存已清空，下次加载会话时将全量重建。"
	infoSection := core.View{
		TestID: "about-info-card",
		Style:  core.Style{Gap: 12, MinWidth: core.Pt(0)},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignBaseline, Gap: 10, MinWidth: core.Pt(0)},
				Children: []core.Node{
					core.Text{Content: "应用信息", Role: core.RoleHeader, Style: ui.TypeTitle.Merge(core.Style{Color: core.ColorText})},
					core.Text{TestID: "about-version", Content: "版本 " + version, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})},
				},
			},
			core.Text{
				Content: "本地桌面工具：浏览各 AI 编码工具的历史会话、把 Skills 与 MCP 配置分发到各个工具、集中管理聚合提供商的模型配置并一键应用。", Style: ui.TypeBody.Merge(core.Style{Color: core.ColorTextMuted}),
			},
			core.View{
				TestID: "about-tools",
				Style:  core.Style{Gap: 4, MinWidth: core.Pt(0)},
				Children: []core.Node{
					core.Text{
						Content: "支持的工具", Style: ui.TypeCaption.Merge(core.Style{FontWeight: ui.Medium}).Merge(core.Style{Color: core.ColorTextMuted}),
					},
					core.Text{Content: names.String(), Style: ui.TypeBody.Merge(core.Style{Color: core.ColorText})},
				},
			},
		},
	}
	cacheSection := core.View{
		TestID: "about-cache-card",
		Style:  core.Style{Gap: 12, MinWidth: core.Pt(0)},
		Children: []core.Node{
			core.Text{Content: "本地缓存", Role: core.RoleHeader, Style: ui.TypeTitle.Merge(core.Style{Color: core.ColorText})},
			core.Text{
				Content: "会话列表与会话统计依赖本地缓存加速。怀疑缓存结果不对时可以强制清空：下次加载会全量重建，转录多的话需要等待一段时间。", Style: ui.TypeBody.Merge(core.Style{Color: core.ColorTextMuted}),
			},
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter},
				Children: []core.Node{ui.Button{Text: "强制清空缓存", Variant: ui.ButtonOutline, TestID: "about-clear-caches", OnPress: func() {
					open.Set(true)
				}}},
			},
		},
	}
	content := core.View{
		TestID: "about-content",
		Style: core.Style{
			Width: core.Pct(100), AlignSelf: core.AlignStretch,
			Direction: core.Column, Gap: 32, MinWidth: core.Pt(0),
		},
		Children: []core.Node{cacheSection, infoSection},
	}
	children := []core.Node{
		shared.PageHeader("关于 Reins", "版本与本地缓存维护"),
		shared.PageBody(content),
		shared.ConfirmDialog(shared.ConfirmProps{
			Open: func() bool { return open.Get() },
			OnOpenChange: func(v bool) {
				open.Set(v)
			},
			Eyebrow:      "缓存清空",
			Title:        "强制清空会话缓存？",
			Description:  "会清空各来源的目录、摘要与用量缓存，原始会话文件不受影响；下次加载将全量重建，耗时随会话总量增长。",
			ConfirmLabel: "确认清空",
			Loading:      clearing.Get,
			Danger:       true,
			TestID:       "about-clear-cache-dialog",
			OnConfirm: func() {
				if clearing.GetUntracked() {
					return
				}
				clearing.Set(true)
				shared.RunWorker(cx, func() error {
					if clearCaches == nil {
						return nil
					}
					return clearCaches()
				}, func(err error) {
					clearing.Set(false)
					if err != nil {
						notifier.Error("about-clear-error", shared.ExtractErrorMessage(err, "清空缓存失败"))
						return
					}
					open.Set(false)
					notifier.Success("about-clear-notice", clearSuccessMessage)
				})
			},
		}),
	}
	return core.View{
		TestID: "about-page",
		Style:  ui.FillRest.Merge(core.Style{Direction: core.Column}),
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Background(), Color: colors.Text()}
		},
		Children: children,
	}
}
