package workspace

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

type projectComposer struct {
	cx    *core.Scope
	api   API
	scope string // "skill" or "mcp"

	projectRoot *core.Signal[string]
	presets     *core.Signal[[]domain.ProjectPathPreset]
	loading     *core.Signal[bool]
	err         *core.Signal[string]
	rootErr     *core.Signal[string]
	loadedRoot  *core.Signal[string]

	guard     shared.Guard
	pickGuard shared.Guard
}

func newProjectComposer(cx *core.Scope, api API, scope string) *projectComposer {
	return &projectComposer{
		cx:          cx,
		api:         api,
		scope:       scope,
		projectRoot: core.NewSignal(cx, ""),
		presets:     newAnySignal[[]domain.ProjectPathPreset](cx, nil),
		loading:     core.NewSignal(cx, false),
		err:         core.NewSignal(cx, ""),
		rootErr:     core.NewSignal(cx, ""),
		loadedRoot:  core.NewSignal(cx, ""),
	}
}

func (c *projectComposer) reset() {
	c.guard.Invalidate()
	c.pickGuard.Invalidate()
	c.projectRoot.Set("")
	c.presets.Set(nil)
	c.loading.Set(false)
	c.err.Set("")
	c.rootErr.Set("")
	c.loadedRoot.Set("")
}

func (c *projectComposer) invalidate() {
	c.guard.Invalidate()
	c.presets.Set(nil)
	c.loading.Set(false)
	c.err.Set("")
	c.loadedRoot.Set("")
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
		c.invalidate()
		c.rootErr.Set("")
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
	c.err.Set("")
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
			c.err.Set(shared.ExtractErrorMessage(err, "读取项目内路径失败。"))
			return
		}
		c.presets.Set(presets)
		c.loadedRoot.Set(root)
		c.err.Set("")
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
	c.err.Set("")
	api := c.api
	scopedAction(c.cx, func() (*domain.WorkspaceSelection, error) {
		return api.SelectProjectDirectory(currentPtr)
	}, func(selection *domain.WorkspaceSelection, err error) {
		if !c.pickGuard.Is(seq) {
			return
		}
		if err != nil {
			c.err.Set(shared.ExtractErrorMessage(err, "选择项目目录失败。"))
			return
		}
		if selection == nil || strings.TrimSpace(selection.WorkspaceDir) == "" {
			return
		}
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
	c.err.Set("该工具没有可用的项目内路径。")
}

func (c *projectComposer) hasPath(preset domain.ProjectPathPreset) bool {
	if c.scope == "skill" {
		return preset.SkillDir != ""
	}
	return preset.McpConfigPath != ""
}

func (c *projectComposer) pathOf(preset domain.ProjectPathPreset) string {
	if c.scope == "skill" {
		return preset.SkillDir
	}
	return preset.McpConfigPath
}

func (c *projectComposer) loaded() bool {
	root := strings.TrimSpace(c.projectRoot.GetUntracked())
	return root != "" && c.loadedRoot.Get() == root
}

// quickFillHeader labels the shared quick-fill area once instead of repeating
// the title and InfoTip inside every dialog and composer section.
func quickFillHeader() core.Node {
	return shared.ToolbarRow(
		shared.Badge("快捷填充（可选）", shared.ToneNeutral),
		shared.InfoTip("选工具预设或项目内路径，自动回填下方字段；所有值仍可修改。"),
	)
}

func projectComposerView(c *projectComposer, onApply func(domain.ProjectPathPreset), testPrefix string) core.Node {
	hint := "技能名与技能目录会一并填入，仍可修改。"
	if c.scope == "mcp" {
		hint = "配置文件、格式与 configPrefix 会一并填入，仍可在下方修改。"
	}
	rootInput := shared.Field(shared.FieldProps{
		Label:       "项目根目录",
		Tip:         "作为拼接起点，不写入配置。",
		Placeholder: "选择或输入项目根目录",
		TestID:      testPrefix + "-project-root",
		Value:       c.projectRoot.Get,
		OnChange:    c.handleInput,
		Error:       func() string { return c.rootErr.Get() },
		OnSubmit:    func(string) { c.load(nil) },
		OnBlur:      func() { c.load(nil) },
	})
	content := []core.Node{
		rootInput,
		shared.ToolbarRow(
			fillStack(0, shared.Muted(hint)),
			ui.Button{Text: "选择项目", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: testPrefix + "-project-pick", OnPress: c.pick,
				Disabled: func() bool { return c.loading.Get() }},
			core.Show{When: func() bool { return strings.TrimSpace(c.projectRoot.Get()) != "" }, Then: func(*core.Scope) core.Node {
				return ui.Button{Text: "清除", Variant: ui.ButtonGhost, Size: ui.SizeSmall, TestID: testPrefix + "-project-clear", OnPress: c.reset}
			}},
		),
		core.Show{When: func() bool { return c.loading.Get() }, Then: func(*core.Scope) core.Node {
			return loadingNote(testPrefix+"-project-loading", "正在生成项目内路径...")
		}},
		shared.LoadErrorBox(func() string { return c.err.Get() }, c.loading.Get, "重试", func() { c.load(nil) }, testPrefix+"-project-error"),
		core.Show{When: func() bool {
			return !c.loading.Get() && c.err.Get() == "" && c.loadedRoot.Get() != "" && strings.TrimSpace(c.projectRoot.Get()) == c.loadedRoot.Get()
		}, Then: func(*core.Scope) core.Node {
			presets := c.presets.Get()
			visible := make([]domain.ProjectPathPreset, 0, len(presets))
			for _, preset := range presets {
				if c.hasPath(preset) {
					visible = append(visible, preset)
				}
			}
			if len(visible) == 0 {
				return shared.Muted("该工具没有可用的项目内路径。")
			}
			buttons := make([]core.Node, 0, len(visible))
			for _, preset := range visible {
				item := preset
				buttons = append(buttons, shared.Tooltip{
					Text: c.pathOf(item),
					Trigger: ui.Button{
						Text: item.Label, Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
						TestID:  testPrefix + "-project-agent-" + item.AgentKey,
						OnPress: func() { c.applyAgent(item.AgentKey, onApply) },
					},
				})
			}
			return shared.Stack(
				shared.Muted("已加载项目内工具路径，点击回填："),
				shared.Toolbar(buttons...),
			)
		}},
		core.Show{When: func() bool {
			root := strings.TrimSpace(c.projectRoot.Get())
			return !c.loading.Get() && c.err.Get() == "" && root != "" && c.rootErr.Get() == "" && c.loadedRoot.Get() != root
		}, Then: func(*core.Scope) core.Node {
			return shared.Muted("按 Enter 或离开输入框后加载可用工具。")
		}},
	}
	return shared.Stack(content...)
}
