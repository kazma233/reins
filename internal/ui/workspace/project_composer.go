package workspace

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

type projectComposer struct {
	cx       *core.Scope
	api      API
	scope    string // "skill" or "mcp"
	notifier *shared.Notifier

	projectRoot *core.Signal[string]
	presets     *core.Signal[[]domain.ProjectPathPreset]
	loading     *core.Signal[bool]
	rootErr     *core.Signal[string]
	loadedRoot  *core.Signal[string]
	// failedRoot 记录最近一次加载失败的项目根；只用于抑制“按 Enter 加载”提示，
	// 失败本身已经通过应用内通知表达。
	failedRoot *core.Signal[string]

	// onLoaded 在项目预设加载成功后触发；onCleared 在用户清空项目目录后触发。
	// 由所属弹窗用来按当前选中工具重新应用项目级/全局预设。
	onLoaded  func(root string, presets []domain.ProjectPathPreset)
	onCleared func()

	guard     shared.Guard
	pickGuard shared.Guard
	// hadProject 记录是否曾成功进入过项目级（即使随后输入被改写、loadedRoot 被清空）。
	hadProject bool
}

func newProjectComposer(cx *core.Scope, api API, scope string, notifier *shared.Notifier) *projectComposer {
	return &projectComposer{
		cx:          cx,
		api:         api,
		scope:       scope,
		notifier:    notifier,
		projectRoot: core.NewSignal(cx, ""),
		presets:     newAnySignal[[]domain.ProjectPathPreset](cx, nil),
		loading:     core.NewSignal(cx, false),
		rootErr:     core.NewSignal(cx, ""),
		loadedRoot:  core.NewSignal(cx, ""),
		failedRoot:  core.NewSignal(cx, ""),
	}
}

// errorID：项目内路径加载/选择失败走应用内通知的稳定 ID（skill-path/mcp-path 前缀）。
func (c *projectComposer) errorID(kind string) string {
	prefix := "skill-path"
	if c.scope == "mcp" {
		prefix = "mcp-path"
	}
	return prefix + "-project-" + kind
}

// active：项目目录是否已填写（进入项目级模式）。
func (c *projectComposer) active() bool {
	return strings.TrimSpace(c.projectRoot.Get()) != ""
}

func (c *projectComposer) reset() {
	c.guard.Invalidate()
	c.pickGuard.Invalidate()
	c.projectRoot.Set("")
	c.presets.Set(nil)
	c.loading.Set(false)
	c.rootErr.Set("")
	c.loadedRoot.Set("")
	c.failedRoot.Set("")
	c.hadProject = false
}

func (c *projectComposer) invalidate() {
	c.guard.Invalidate()
	c.presets.Set(nil)
	c.loading.Set(false)
	c.loadedRoot.Set("")
	c.failedRoot.Set("")
}

func (c *projectComposer) handleInput(value string) {
	if value != c.projectRoot.GetUntracked() {
		c.projectRoot.Set(value)
	}
	c.invalidate()
	if isValidProjectRoot(value) {
		c.rootErr.Set("")
	} else {
		c.rootErr.Set(invalidProjectRootMessage)
	}
}

func (c *projectComposer) load(after func()) {
	root := strings.TrimSpace(c.projectRoot.GetUntracked())
	if root == "" {
		wasProject := c.hadProject || c.loadedRoot.GetUntracked() != ""
		c.invalidate()
		c.rootErr.Set("")
		c.hadProject = false
		if wasProject && c.onCleared != nil {
			c.onCleared()
		}
		return
	}
	if !isValidProjectRoot(root) {
		c.invalidate()
		c.rootErr.Set(invalidProjectRootMessage)
		return
	}
	c.rootErr.Set("")
	seq := c.guard.Next()
	c.loading.Set(true)
	api := c.api
	scopedAction(c.cx, func() ([]domain.ProjectPathPreset, error) {
		return api.GetProjectPathPresets(root)
	}, func(presets []domain.ProjectPathPreset, err error) {
		if !c.guard.Is(seq) {
			return
		}
		c.loading.Set(false)
		if strings.TrimSpace(c.projectRoot.GetUntracked()) != root {
			return
		}
		if err != nil {
			c.presets.Set(nil)
			c.loadedRoot.Set("")
			c.failedRoot.Set(root)
			c.notifier.Error(c.errorID("error"), shared.ExtractErrorMessage(err, "读取项目内路径失败。"))
			return
		}
		c.notifier.Dismiss(c.errorID("error"))
		c.presets.Set(presets)
		c.loadedRoot.Set(root)
		c.failedRoot.Set("")
		c.hadProject = true
		if c.onLoaded != nil {
			c.onLoaded(root, presets)
		}
		if after != nil {
			after()
		}
	})
}

func (c *projectComposer) pick() {
	current := strings.TrimSpace(c.projectRoot.GetUntracked())
	var currentPtr *string
	if current != "" {
		copied := current
		currentPtr = &copied
	}
	seq := c.pickGuard.Next()
	api := c.api
	scopedAction(c.cx, func() (*domain.WorkspaceSelection, error) {
		return api.SelectProjectDirectory(currentPtr)
	}, func(selection *domain.WorkspaceSelection, err error) {
		if !c.pickGuard.Is(seq) {
			return
		}
		if err != nil {
			c.notifier.Error(c.errorID("pick-error"), shared.ExtractErrorMessage(err, "选择项目目录失败。"))
			return
		}
		if selection == nil || strings.TrimSpace(selection.WorkspaceDir) == "" {
			return
		}
		c.notifier.Dismiss(c.errorID("pick-error"))
		c.projectRoot.Set(selection.WorkspaceDir)
		c.rootErr.Set("")
		c.load(nil)
	})
}

func (c *projectComposer) applyAgent(agentKey string, onApply func(domain.ProjectPathPreset)) {
	root := strings.TrimSpace(c.projectRoot.GetUntracked())
	if root == "" {
		return
	}
	if c.loadedRoot.GetUntracked() != root {
		c.load(func() { c.applyLoaded(agentKey, root, onApply) })
		return
	}
	c.applyLoaded(agentKey, root, onApply)
}

func (c *projectComposer) applyLoaded(agentKey, root string, onApply func(domain.ProjectPathPreset)) {
	if c.loadedRoot.GetUntracked() != root {
		return
	}
	for _, preset := range c.presets.GetUntracked() {
		if preset.AgentKey == agentKey {
			if onApply != nil {
				onApply(preset)
			}
			return
		}
	}
	c.notifier.Error(c.errorID("error"), "该工具没有可用的项目内路径。")
}

// projectComposerView 渲染共享的“项目目录”控制器：选择/输入项目目录后，
// 下方工具选择改为项目级；不含工具按钮本身（工具列表由弹窗统一渲染）。
// blockedReason 非空时（当前选中工具不支持项目级）禁用项目目录输入与选择，
// 并通过 hover 提示原因（与工具选择双向互斥）。
func projectComposerView(c *projectComposer, onReset func(), testPrefix string, blockedReason func() string) core.Node {
	blocked := func() string {
		if blockedReason == nil {
			return ""
		}
		return blockedReason()
	}
	rootInput := shared.Field(shared.FieldProps{
		Label:       "项目目录（可选）",
		Tip:         "作为拼接起点，不写入配置。留空时点击工具回填全局路径；选择后点击工具回填项目内路径并绑定工具。",
		Placeholder: "选择项目目录（留空表示全局）",
		TestID:      testPrefix + "-project-root",
		Value:       c.projectRoot.Get,
		OnChange:    c.handleInput,
		Error:       func() string { return c.rootErr.Get() },
		OnSubmit:    func(string) { c.load(nil) },
		OnBlur:      func() { c.load(nil) },
		Disabled:    func() bool { return blocked() != "" },
	})
	hint := func() string {
		if reason := blocked(); reason != "" {
			return reason
		}
		if c.active() {
			return "项目级：点击工具回填项目内路径，名称固定为项目目录名并锁定字段。"
		}
		return "全局：点击工具回填全局路径，字段仍可编辑。"
	}
	content := []core.Node{
		rootInput,
		shared.ToolbarRow(
			fillStack(0, core.Dynamic(func(*core.Scope) core.Node { return shared.Muted(hint()) })),
			ui.Button{Text: "选择项目", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: testPrefix + "-project-pick", OnPress: c.pick,
				Disabled: func() bool { return c.loading.Get() || blocked() != "" }},
			core.Show{When: func() bool { return c.active() }, Then: func(*core.Scope) core.Node {
				return ui.Button{Text: "清除", Variant: ui.ButtonGhost, Size: ui.SizeSmall, TestID: testPrefix + "-project-clear", OnPress: func() {
					c.reset()
					if onReset != nil {
						onReset()
					}
				}}
			}},
		),
		core.Show{When: func() bool { return c.loading.Get() }, Then: func(*core.Scope) core.Node {
			return loadingNote(testPrefix+"-project-loading", "正在生成项目内路径...")
		}},
		core.Show{When: func() bool {
			root := strings.TrimSpace(c.projectRoot.Get())
			return !c.loading.Get() && c.active() && root != "" && c.rootErr.Get() == "" && c.loadedRoot.Get() != root && c.failedRoot.Get() != root
		}, Then: func(*core.Scope) core.Node {
			return shared.Muted("按 Enter 或离开输入框后加载可用工具。")
		}},
	}
	return shared.Tooltip{
		TextFunc:     blocked,
		BubbleTestID: testPrefix + "-project-blocked-tip",
		Trigger:      shared.Stack(content...),
	}
}
