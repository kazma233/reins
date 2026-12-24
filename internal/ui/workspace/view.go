package workspace

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

// SkillsView is the top-level Skills mode entry. It mounts fresh page state on
// every entry and loads workspace state once.
func SkillsView(cx *core.Scope, svc *domain.WorkspaceService) core.Node {
	return NewSkillsViewWithAPI(cx, &serviceAPI{svc: svc})
}

// McpView is the top-level MCP mode entry. It mounts fresh page state on every
// entry and loads workspace state once.
func McpView(cx *core.Scope, svc *domain.WorkspaceService) core.Node {
	return NewMcpViewWithAPI(cx, &serviceAPI{svc: svc})
}

// NewSkillsViewWithAPI builds the Skills page over a neutral API adapter,
// which tests use to drive the full UI with a fake backend.
func NewSkillsViewWithAPI(cx *core.Scope, api API) core.Node {
	vm := newWorkspaceVM(cx, api)
	cx.Effect(func() {
		vm.initialLoad()
	})
	return workspacePage(vm, "skills-page", buildSkillsPage)
}

// NewMcpViewWithAPI builds the MCP page over a neutral API adapter.
func NewMcpViewWithAPI(cx *core.Scope, api API) core.Node {
	vm := newWorkspaceVM(cx, api)
	cx.Effect(func() {
		vm.initialLoad()
	})
	return workspacePage(vm, "mcp-page", buildMcpPage)
}

type pageBuilder func(cx *core.Scope, vm *workspaceVM) (header core.Node, panel core.Node)

// workspacePage renders one top-level page. The whole header + panel tree is
// remounted when the page refresh key changes, so page actions and dialogs
// bound to panel-local state are recreated together.
func workspacePage(vm *workspaceVM, pageTestID string, build pageBuilder) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		_ = vm.resetKey.Get()
		header, panel := build(cx, vm)
		colors := ui.ColorsOf(cx)
		return core.View{
			TestID: pageTestID,
			Style:  ui.FillRest,
			StyleFunc: func() core.Style {
				return core.Style{Background: colors.Background(), Color: colors.Text()}
			},
			Children: []core.Node{header, panel},
		}
	})
}

// refreshButton is the page-header refresh control shared by Skills and MCP.
func refreshButton(vm *workspaceVM, testID string) ui.Button {
	return ui.Button{
		Text: "刷新", Variant: ui.ButtonSecondary, TestID: testID,
		Disabled: func() bool { return vm.refresh.Get() || vm.running.Get() || vm.loading.Get() },
		Busy:     func() bool { return vm.refresh.Get() },
		OnPress:  func() { vm.refreshPage() },
	}
}

// pageActions groups a page's actions in the single header row, keeping the
// page header as the only top bar.
func pageActions(testID string, children ...core.Node) core.Node {
	return core.View{
		TestID:   testID,
		Style:    core.Style{FlexShrink: core.NoShrink},
		Children: []core.Node{shared.ToolbarRow(children...)},
	}
}

func loadErrorBanner(vm *workspaceVM) core.Node {
	return shared.LoadErrorBox(
		func() string { return vm.loadErr.Get() },
		func() bool { return vm.loading.Get() },
		"重试",
		vm.retryLoad,
		"workspace-load-error",
	)
}

func busyPill(vm *workspaceVM) core.Node {
	return core.Show{
		When: func() bool { return vm.running.Get() },
		Then: func(cx *core.Scope) core.Node {
			colors := ui.ColorsOf(cx)
			return core.View{
				TestID: "workspace-running-action",
				Style:  core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, Padding: core.Symmetric(6, 2)},
				Children: []core.Node{
					ui.IconOf(lucide.RefreshCw, 14, colors.Muted),
					shared.Muted("正在检查状态..."),
				},
			}
		},
	}
}

func documentProblemCards(vm *workspaceVM) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		doc := vm.document()
		problems := problemsInKind(configProblemsOf(doc), "")
		if len(problems) == 0 {
			return core.Group(nil)
		}
		children := make([]core.Node, 0, len(problems))
		for _, problem := range problems {
			children = append(children, configProblemCard(problem, "config.yaml 读不出来，没有条目可以显示。请直接修改该文件；文件位置见下方原因。", nil, func() bool { return vm.running.Get() }))
		}
		return shared.StackGap(12, children...)
	})
}

func configProblemCard(problem domain.ConfigProblem, hint string, onDelete func(), disabled func() bool) core.Node {
	body := []core.Node{}
	if hint != "" {
		body = append(body, shared.Muted(hint))
	}
	body = append(body, core.Func(func(cx *core.Scope) core.Node {
		return core.Text{Content: problem.Message, Style: ui.TypeBody, StyleFunc: ui.Colored(ui.ColorsOf(cx).Danger)}
	}))
	footer := []core.Node{}
	if canDeleteConfigProblem(problem) && onDelete != nil {
		disabledFn := disabled
		if disabledFn == nil {
			disabledFn = func() bool { return false }
		}
		footer = append(footer, shared.Spacer(), ui.Button{
			Text: "删除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
			Label:    "删除问题条目：" + problem.ID,
			Disabled: disabledFn,
			OnPress:  onDelete,
			TestID:   "config-problem-delete",
		})
	}
	return shared.SectionCard(shared.SectionCardProps{
		Title:    problem.ID,
		Children: body,
		Footer:   footer,
		TestID:   "config-problem-card",
	})
}
