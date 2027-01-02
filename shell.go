// 本文件是应用壳：模式栏、页面切换与自绘标题栏。根 main 包是唯一允许导入
// 全部 feature 包的地方。
package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	providersui "reins/internal/ui/providers"
	"reins/internal/ui/sessions"
	"reins/internal/ui/shared"
	"reins/internal/ui/usage"
	"reins/internal/ui/workspace"
)

type Mode string

const (
	ModeSkills    Mode = "skills"
	ModeMCP       Mode = "mcp"
	ModeProviders Mode = "providers"
	ModeSessions  Mode = "sessions"
	ModeUsage     Mode = "usage"
	ModeAbout     Mode = "about"
)

const railWidth core.Points = 184

type appState struct {
	deps       *Deps
	mode       *core.Signal[Mode]
	usagePrefs *usage.Prefs
}

// Root 把整个应用渲染进 1200x800 主窗口。生产路径由 App 经 SetMainView 传 nil，
// 在此以主视图 scope 构建 DefaultDeps（picker 端口必须属于可见主窗口，原因见
// App）；测试可直接注入隔离的域服务。
func Root(cx *core.Scope, deps *Deps) core.Node {
	if deps == nil {
		deps = DefaultDeps(cx)
	}
	st := &appState{
		deps:       deps,
		mode:       core.NewSignal(cx, ModeSkills),
		usagePrefs: usage.NewPrefs(),
	}
	notifications := shared.NewNotifier(cx)
	colors := ui.ColorsOf(cx)
	return core.View{
		TestID: "app-root",
		Style: core.Style{
			Width: core.Pct(100), Height: core.Pct(100),
			Direction: core.Column, AlignItems: core.AlignStretch,
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Background(), Color: colors.Text()}
		},
		Children: []core.Node{
			titleBar(cx),
			core.View{
				TestID: "app-body",
				Style:  ui.FillRest.Merge(core.Style{Direction: core.Row, AlignItems: core.AlignStretch, MinWidth: core.Pt(0)}),
				Children: []core.Node{
					rail(cx, st),
					mainPane(cx, st, notifications),
				},
			},
			notifications.Node(),
		},
	}
}

// titleBar 是应用自绘标题栏：整条可拖动窗口，并用 TitleBar/Insets 避让平台
// 窗口按钮与安全区；系统标题栏隐藏时各平台窗口按钮仍由系统绘制。
func titleBar(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		TestID:  "app-titlebar",
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
		StyleFunc: func() core.Style {
			safe := core.Insets(cx)
			controls := desktop.TitleBar(cx)
			return core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexShrink: core.NoShrink,
				Height: core.Pt(WindowTitleBarHeight + safe.Top),
				Padding: core.Edges{
					Top: safe.Top, Left: 12 + safe.Left + controls.Left,
					Right: 12 + safe.Right + controls.Right,
				},
				Background:   colors.Inset(),
				Color:        colors.Text(),
				Borders:      core.Edges{Bottom: 1},
				BorderColors: core.EdgeColors{Bottom: colors.Line()},
			}
		},
		Children: []core.Node{
			core.Text{Content: WindowTitle, Role: core.RoleHeader, Style: ui.TypeTitle.Merge(core.Style{Color: core.ColorText})},
		},
	}
}

func railButton(st *appState, mode Mode, text, testID string, icon func() *core.SVG) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		selected := func() bool { return st.mode.Get() == mode }
		return core.View{
			TestID:   testID,
			Role:     core.RoleButton,
			Label:    text,
			Selected: selected,
			OnPress:  func(core.PressEvent) { st.setMode(mode) },
			Style: core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
				MinHeight: core.Pt(32), Padding: core.Symmetric(0, 10),
				CornerRadius: ui.RadiusControl, BorderCurve: core.BorderCurveContinuous,
				BorderWidth: 1, MinWidth: core.Pt(0), Cursor: core.CursorDefault,
			},
			StyleFunc: func() core.Style {
				c := ui.ColorsOf(cx)
				if selected() {
					tint := ui.TintsOf(cx).Accent()
					return core.Style{
						Background: tint, BorderColor: c.Accent(),
						Hover:        &core.Style{Background: tint, BorderColor: c.Accent()},
						Active:       &core.Style{Background: tint, BorderColor: c.Accent()},
						FocusVisible: ui.FocusRing(-2),
					}
				}
				return core.Style{
					Background:   core.Transparent,
					BorderColor:  core.Transparent,
					Hover:        &core.Style{Background: c.Hover()},
					Active:       &core.Style{Background: c.Pressed()},
					FocusVisible: ui.FocusRing(-2),
				}
			},
			Children: []core.Node{
				core.Icon{SVGFunc: icon, Style: core.Style{Width: core.Pt(16), Height: core.Pt(16)}, StyleFunc: func() core.Style {
					if selected() {
						return core.Style{Color: ui.ColorsOf(cx).Accent()}
					}
					return core.Style{Color: ui.ColorsOf(cx).Muted()}
				}},
				core.Text{
					Content: text, MaxLines: 1,
					Style: ui.TypeLabel.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
					StyleFunc: func() core.Style {
						if selected() {
							return core.Style{Color: ui.ColorsOf(cx).Accent()}
						}
						return core.Style{Color: ui.ColorsOf(cx).Text()}
					},
				},
			},
		}
	})
}

func rail(cx *core.Scope, st *appState) core.Node {
	colors := ui.ColorsOf(cx)
	list := core.View{
		TestID: "mode-rail-list",
		Style:  core.Style{Direction: core.Column, Gap: 4, Padding: core.Edges{Top: 4, Right: 8, Bottom: 8, Left: 8}, FlexGrow: 1, MinWidth: core.Pt(0)},
		Children: []core.Node{
			railButton(st, ModeSkills, "Skills", "rail-skills", lucide.Sparkles),
			railButton(st, ModeMCP, "MCP", "rail-mcp", lucide.Plug),
			railButton(st, ModeProviders, "模型配置", "rail-providers", lucide.Cpu),
			railButton(st, ModeSessions, "历史会话", "rail-sessions", lucide.MessageSquare),
			railButton(st, ModeUsage, "会话统计", "rail-usage", lucide.TrendingUp),
		},
	}
	about := railButton(st, ModeAbout, "关于", "rail-about", lucide.Info)
	footer := core.View{
		Style: core.Style{
			Padding: core.Edges{Top: 8, Right: 10, Bottom: 12, Left: 10},
			Borders: core.Edges{Top: 1}, Gap: 4,
		},
		StyleFunc: func() core.Style {
			return core.Style{BorderColors: core.EdgeColors{Top: colors.Line()}}
		},
		Children: []core.Node{about},
	}
	return core.View{
		TestID: "mode-rail",
		Style:  core.Style{Width: core.Pt(railWidth), FlexShrink: core.NoShrink, Direction: core.Column},
		StyleFunc: func() core.Style {
			return core.Style{
				Background:   colors.Inset(),
				Color:        colors.Text(),
				Borders:      core.Edges{Right: 1},
				BorderColors: core.EdgeColors{Right: colors.Line()},
			}
		},
		Children: []core.Node{list, footer},
	}
}

func (st *appState) setMode(next Mode) {
	if next == st.mode.GetUntracked() {
		return
	}
	st.mode.Set(next)
}

func mainPane(cx *core.Scope, st *appState, notifications *shared.Notifier) core.Node {
	return core.View{
		TestID: "main-pane", Style: (ui.FillRest.Merge(core.Style{Direction: core.Column})).Merge(core.Style{Background: core.ColorBackground}), Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				switch st.mode.Get() {
				case ModeMCP:
					return workspace.McpView(cx, st.deps.Workspace, notifications)
				case ModeProviders:
					return providersui.View(cx, st.deps.Providers, notifications)
				case ModeSessions:
					// 会话页状态随当前模式分支 scope 生命周期：离开模式即销毁，重进重建并重新加载。
					return sessions.View(cx, sessions.NewState(cx, st.deps.Sessions))
				case ModeUsage:
					return usage.View(cx, st.deps.Sessions, st.usagePrefs)
				case ModeAbout:
					clearCaches := st.deps.ClearCaches
					if clearCaches == nil && st.deps.Sessions != nil {
						clearCaches = st.deps.Sessions.ClearSessionCaches
					}
					return aboutView(cx, clearCaches, notifications)
				default:
					return workspace.SkillsView(cx, st.deps.Workspace, notifications)
				}
			}),
		},
	}
}
