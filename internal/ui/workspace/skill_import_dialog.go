package workspace

import (
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

const batchImportPlaceholder = `[
  {
    "repo": "https://github.com/anthropics/skills.git",
    "ref": "main",
    "description": "Anthropic 官方技能库",
    "include_name_patterns": ["agent-*"],
    "include_path_patterns": ["python/*"]
  }
]`

type skillImportDialog struct {
	cx  *core.Scope
	vm  *workspaceVM
	api API

	open        *core.Signal[bool]
	loading     *core.Signal[bool]
	scopedBusy  *core.Signal[bool]
	kind        *core.Signal[string] // git | local | batch-git
	repo        *core.Signal[string]
	ref         *core.Signal[string]
	description *core.Signal[string]
	rootPath    *core.Signal[string]

	preview *skillPreview

	batchJsonText *core.Signal[string]
	batchFilePath *core.Signal[string]
	batchResult   *core.Signal[*domain.BatchGitSkillImportResult]
	pickGuard     shared.Guard
}

func newSkillImportDialog(cx *core.Scope, vm *workspaceVM) *skillImportDialog {
	return &skillImportDialog{
		cx:            cx,
		vm:            vm,
		api:           vm.api,
		open:          core.NewSignal(cx, false),
		loading:       core.NewSignal(cx, false),
		scopedBusy:    core.NewSignal(cx, false),
		kind:          core.NewSignal(cx, "git"),
		repo:          core.NewSignal(cx, ""),
		ref:           core.NewSignal(cx, "main"),
		description:   core.NewSignal(cx, ""),
		rootPath:      core.NewSignal(cx, ""),
		preview:       newSkillPreview(cx, vm.api),
		batchJsonText: core.NewSignal(cx, ""),
		batchFilePath: core.NewSignal(cx, ""),
		batchResult:   newAnySignal[*domain.BatchGitSkillImportResult](cx, nil),
	}
}

func (d *skillImportDialog) busy() bool {
	return d.loading.Get() || d.scopedBusy.Get() || d.vm.running.Get()
}

func (d *skillImportDialog) formBusy() bool {
	return d.loading.Get() || d.vm.running.Get()
}

func (d *skillImportDialog) resetExceptKind() {
	kind := d.kind.GetUntracked()
	d.preview.reset()
	d.loading.Set(false)
	d.scopedBusy.Set(false)
	d.pickGuard.Invalidate()
	d.repo.Set("")
	d.description.Set("")
	d.rootPath.Set("")
	if kind == "local" {
		d.ref.Set("")
	} else {
		d.ref.Set("main")
	}
	d.batchJsonText.Set("")
	d.batchFilePath.Set("")
	d.batchResult.Set(nil)
}

func (d *skillImportDialog) openDialog() {
	if d.vm.running.GetUntracked() {
		return
	}
	d.resetExceptKind()
	d.open.Set(true)
}

func (d *skillImportDialog) close() {
	if d.busy() {
		return
	}
	d.resetExceptKind()
	d.open.Set(false)
}

func (d *skillImportDialog) setKind(kind string) {
	if d.busy() {
		return
	}
	d.kind.Set(kind)
	if kind == "git" && strings.TrimSpace(d.ref.GetUntracked()) == "" {
		d.ref.Set("main")
	}
}

func (d *skillImportDialog) setRepo(value string) {
	d.repo.Set(value)
}

func (d *skillImportDialog) setRef(value string) {
	d.ref.Set(value)
}

func (d *skillImportDialog) setDescription(value string) {
	d.description.Set(value)
}

func (d *skillImportDialog) setBatchJson(value string) {
	d.batchJsonText.Set(value)
	d.batchResult.Set(nil)
}

func (d *skillImportDialog) updatePatterns(nameText, pathText string) {
	d.preview.nameText.Set(nameText)
	d.preview.pathText.Set(pathText)
	d.preview.patternsChanged()
}

func (d *skillImportDialog) canConfirm() bool {
	if d.kind.Get() == "batch-git" {
		return strings.TrimSpace(d.batchJsonText.Get()) != ""
	}
	discovery := d.preview.discovery.Get()
	return discovery != nil && len(discovery.Skills) > 0
}

func (d *skillImportDialog) scanGit() {
	if d.busy() || d.preview.loading.GetUntracked() {
		return
	}
	source := skillDiscoverSource{
		Kind: "git", Repo: d.repo.GetUntracked(), Ref: d.ref.GetUntracked(),
	}
	d.scopedBusy.Set(true)
	d.preview.discover(source, "发现 git skills 失败。", func() {
		d.scopedBusy.Set(false)
	})
}

func (d *skillImportDialog) pickLocalDirectory() {
	if d.busy() || d.preview.loading.GetUntracked() {
		return
	}
	root := strings.TrimSpace(d.rootPath.GetUntracked())
	var rootPtr *string
	if root != "" {
		copied := root
		rootPtr = &copied
	}
	d.scopedBusy.Set(true)
	api := d.api
	scopedAction(d.cx, func() (*domain.WorkspaceSelection, error) {
		return api.SelectLocalSkillSourceDirectory(rootPtr)
	}, func(selection *domain.WorkspaceSelection, err error) {
		if err != nil {
			d.scopedBusy.Set(false)
			d.preview.err.Set(shared.ExtractErrorMessage(err, "选择本地目录失败。"))
			return
		}
		if selection == nil || strings.TrimSpace(selection.WorkspaceDir) == "" {
			d.scopedBusy.Set(false)
			return
		}
		d.rootPath.Set(selection.WorkspaceDir)
		discovery := d.preview.discovery.GetUntracked()
		if discovery != nil {
			d.preview.discovery.Set(nil)
		}
		source := skillDiscoverSource{Kind: "local", RootPath: selection.WorkspaceDir}
		d.preview.discover(source, "选择本地目录失败。", func() {
			d.scopedBusy.Set(false)
		})
	})
}

func (d *skillImportDialog) pickBatchFile() {
	if d.busy() {
		return
	}
	seq := d.pickGuard.Next()
	d.scopedBusy.Set(true)
	api := d.api
	scopedAction(d.cx, func() (*domain.SkillBatchImportFile, error) {
		return api.SelectSkillBatchImportFile()
	}, func(file *domain.SkillBatchImportFile, err error) {
		if !d.pickGuard.Is(seq) {
			return
		}
		d.scopedBusy.Set(false)
		if err != nil {
			d.preview.err.Set(shared.ExtractErrorMessage(err, "选择批量导入文件失败。"))
			return
		}
		if file == nil {
			return
		}
		d.preview.err.Set("")
		d.batchFilePath.Set(file.Path)
		d.batchJsonText.Set(file.Content)
		d.batchResult.Set(nil)
	})
}

func stringPtrOrNil(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func (d *skillImportDialog) submit() {
	if d.busy() || !d.canConfirm() {
		return
	}
	kind := d.kind.GetUntracked()
	api := d.api
	if kind == "batch-git" {
		content := d.batchJsonText.GetUntracked()
		d.loading.Set(true)
		d.preview.err.Set("")
		runAction(d.vm, d.cx, actionOptions[*domain.BatchGitSkillImportResult]{
			pageLock: true, reload: true, errorFallback: "导入 skills 失败。",
			work: func() (*domain.BatchGitSkillImportResult, error) {
				return api.ImportBatchGitSkills(domain.BatchGitSkillImportInput{JSONContent: content})
			},
			onError: func(message string) {
				d.loading.Set(false)
				d.preview.err.Set(message)
			},
			onSuccess: func(result *domain.BatchGitSkillImportResult) {
				d.loading.Set(false)
				d.preview.err.Set("")
				d.batchResult.Set(result)
			},
		})
		return
	}
	if kind == "local" && strings.TrimSpace(d.rootPath.GetUntracked()) == "" {
		d.preview.err.Set("缺少本地来源目录。")
		return
	}
	discovery := d.preview.discovery.GetUntracked()
	if discovery == nil || len(discovery.Skills) == 0 {
		return
	}
	discoveryID := discovery.DiscoveryID
	description := stringPtrOrNil(d.description.GetUntracked())
	namePatterns := parseCommaSeparatedList(d.preview.nameText.GetUntracked())
	pathPatterns := parseCommaSeparatedList(d.preview.pathText.GetUntracked())
	d.loading.Set(true)
	d.preview.err.Set("")
	runAction(d.vm, d.cx, actionOptions[bool]{
		pageLock: true, reload: true, errorFallback: "导入 skills 失败。",
		work: func() (bool, error) {
			_, err := api.ImportDiscoveredSkills(discoveryID, description, namePatterns, pathPatterns)
			return true, err
		},
		onError: func(message string) {
			d.loading.Set(false)
			d.preview.err.Set(message)
		},
		onSuccess: func(bool) {
			d.loading.Set(false)
			d.resetExceptKind()
			d.open.Set(false)
		},
	})
}

func (d *skillImportDialog) node() core.Node {
	kindToggle := choiceGroup("导入来源形态",
		choiceChip("skill-import-kind-git", "Git 仓库",
			func() bool { return d.kind.Get() == "git" },
			d.busy,
			func() { d.setKind("git") },
		),
		choiceChip("skill-import-kind-local", "本地目录",
			func() bool { return d.kind.Get() == "local" },
			d.busy,
			func() { d.setKind("local") },
		),
		choiceChip("skill-import-kind-batch", "批量 Git",
			func() bool { return d.kind.Get() == "batch-git" },
			d.busy,
			func() { d.setKind("batch-git") },
		),
	)
	batchGroup := shared.FormGroup(shared.FormGroupProps{
		Title: "批量导入", TestID: "skill-import-batch-group",
		Children: []core.Node{
			shared.Field(shared.FieldProps{
				Label: "JSON 内容", TestID: "skill-import-batch-json", Placeholder: batchImportPlaceholder,
				Value: d.batchJsonText.Get, OnChange: d.setBatchJson, Multiline: true, MinHeight: 160,
				Disabled: d.formBusy,
			}),
			shared.ToolbarRow(
				ui.Button{Text: "选择 JSON 文件", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "skill-import-batch-pick",
					Disabled: d.busy, OnPress: d.pickBatchFile},
				core.Show{When: func() bool { return d.batchFilePath.Get() != "" }, Then: func(cx *core.Scope) core.Node {
					return shared.Tooltip{TextFunc: d.batchFilePath.Get, Trigger: core.Dynamic(func(cx *core.Scope) core.Node {
						path := d.batchFilePath.Get()
						if path == "" {
							return core.Group(nil)
						}
						return shared.Muted(filepath.Base(path))
					})}
				}},
			),
		},
	})
	sourceGroup := shared.FormGroup(shared.FormGroupProps{
		Title: "导入来源", TestID: "skill-import-source-group",
		Children: []core.Node{
			shared.Field(shared.FieldProps{
				Label: "描述", Placeholder: "一句话说明这个来源的用途，会显示在列表标题",
				TestID: "skill-import-description", Value: d.description.Get, OnChange: d.setDescription,
				Disabled: d.formBusy,
			}),
			core.Show{When: func() bool { return d.kind.Get() == "git" }, Then: func(*core.Scope) core.Node {
				return startRow(12,
					wideField(shared.Field(shared.FieldProps{
						Label: "Git 仓库", Placeholder: "https://github.com/anthropics/skills.git",
						TestID: "skill-import-repo", Value: d.repo.Get, OnChange: d.setRepo, Disabled: d.formBusy,
					})),
					halfField(shared.Field(shared.FieldProps{
						Label: "分支", TestID: "skill-import-ref", Value: d.ref.Get, OnChange: d.setRef, Disabled: d.formBusy,
					})),
				)
			}},
			core.Show{When: func() bool { return d.kind.Get() == "local" }, Then: func(*core.Scope) core.Node {
				return shared.Stack(
					shared.Field(shared.FieldProps{
						Label: "导入目录", Placeholder: "/path/to/skills", TestID: "skill-import-root",
						Value: d.rootPath.Get, OnChange: func(value string) { d.rootPath.Set(value) },
						Readonly: true, Disabled: d.formBusy,
					}),
					shared.ToolbarRow(
						ui.Button{Text: "选择目录", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "skill-import-local-pick",
							Disabled: d.busy, OnPress: d.pickLocalDirectory},
						core.Dynamic(func(cx *core.Scope) core.Node {
							if d.preview.loading.Get() {
								return shared.Muted("正在读取来源...")
							}
							return shared.Muted(discoverySummary(d.preview.discovery.Get()))
						}),
					),
				)
			}},
		},
	})
	matchGroup := shared.FormGroup(shared.FormGroupProps{
		Title: "匹配与发现", TestID: "skill-import-match-group",
		Children: []core.Node{
			startRow(12,
				halfField(shared.Field(shared.FieldProps{
					Label: "匹配名称", Placeholder: "按技能名称匹配，如 agent-*,draft-*",
					TestID: "skill-import-name-patterns",
					Value:  d.preview.nameText.Get,
					OnChange: func(value string) {
						d.updatePatterns(value, d.preview.pathText.GetUntracked())
					},
					Disabled: d.formBusy,
				})),
				halfField(shared.Field(shared.FieldProps{
					Label: "匹配路径", Placeholder: "按技能路径匹配，如 python/*,docs/*",
					TestID: "skill-import-path-patterns",
					Value:  d.preview.pathText.Get,
					OnChange: func(value string) {
						d.updatePatterns(d.preview.nameText.GetUntracked(), value)
					},
					Disabled: d.formBusy,
				})),
			),
			core.Show{When: func() bool { return d.kind.Get() == "git" }, Then: func(*core.Scope) core.Node {
				return shared.ToolbarRow(
					ui.Button{
						TextFunc: func() string {
							if d.preview.loading.Get() {
								return "扫描中..."
							}
							return "扫描来源"
						},
						Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "skill-import-scan",
						Disabled: func() bool { return d.busy() || d.preview.loading.Get() },
						OnPress:  d.scanGit,
					},
					core.Dynamic(func(cx *core.Scope) core.Node {
						if d.preview.loading.Get() {
							return core.Group(nil)
						}
						return shared.Muted(discoverySummary(d.preview.discovery.Get()))
					}),
				)
			}},
			core.Show{When: func() bool { return d.preview.loading.Get() && d.kind.Get() == "local" }, Then: func(*core.Scope) core.Node {
				return loadingNote("skill-import-preview-loading", "正在读取来源...")
			}},
			skillDiscoveryPreviewView(d.preview, func() string {
				if d.preview.loading.Get() {
					return "正在读取来源..."
				}
				return "先配置导入来源。"
			}),
		},
	})
	body := []core.Node{
		shared.FieldErrorFunc(func() string { return d.preview.err.Get() }, "skill-import-dialog-error"),
		kindToggle,
		core.Show{When: func() bool { return d.kind.Get() == "batch-git" }, Then: func(*core.Scope) core.Node {
			return batchGroup
		}},
		core.Show{When: func() bool { return d.kind.Get() != "batch-git" }, Then: func(*core.Scope) core.Node {
			return shared.StackGap(16, sourceGroup, matchGroup)
		}},
		core.Dynamic(func(cx *core.Scope) core.Node {
			result := d.batchResult.Get()
			if result == nil {
				return core.Group(nil)
			}
			return batchImportResultView(result)
		}),
	}
	return shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.open.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.close()
			}
		},
		TestID:      "skill-import-dialog",
		CloseTestID: "skill-import-close",
		Width:       shared.DialogWidthMedium,
		Busy:        d.busy,
		Title:       "导入 skills",
		Body:        body,
		Footer: []core.Node{
			ui.Button{
				Text: "导入", Variant: ui.ButtonPrimary, TestID: "skill-import-submit",
				Disabled: func() bool { return d.busy() || !d.canConfirm() },
				Busy:     func() bool { return d.loading.Get() },
				OnPress:  d.submit,
			},
		},
	})
}

func batchImportResultView(result *domain.BatchGitSkillImportResult) core.Node {
	status := "全部完成"
	tone := shared.ToneSuccess
	if result.FailedCount > 0 {
		status = itoa(result.FailedCount) + " 个失败"
		tone = shared.ToneDanger
	}
	summary := "成功 " + itoa(result.SucceededCount) + " 个来源，导入 " + itoa(result.ImportedCount) + " 个 skills。"
	rows := make([]core.Node, 0, len(result.Items))
	for _, item := range result.Items {
		entry := item
		refLabel := "default"
		if entry.Ref != nil && strings.TrimSpace(*entry.Ref) != "" {
			refLabel = strings.TrimSpace(*entry.Ref)
		}
		var statusNode core.Node
		detailText := ""
		detailDanger := false
		if entry.Error != nil && strings.TrimSpace(*entry.Error) != "" {
			statusNode = shared.Badge("失败", shared.ToneDanger)
			detailText = *entry.Error
			detailDanger = true
		} else {
			statusNode = shared.Badge(itoa(entry.ImportedCount)+" 个", shared.ToneSuccess)
			detailText = "没有匹配的 skills"
			if len(entry.SkillNames) > 0 {
				detailText = strings.Join(entry.SkillNames, ", ")
			}
		}
		repo := entry.Repo
		rows = append(rows, withTestID("batch-import-result-item", paddedStack(4, 6, 0,
			shared.ToolbarRow(
				fillStack(0, core.Func(func(cx *core.Scope) core.Node {
					c := ui.ColorsOf(cx)
					return shared.Tooltip{
						Text: repo, Style: core.Style{MinWidth: core.Pt(0)},
						Trigger: core.Text{
							Content: repo, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
							Style: ui.TypeLabel, StyleFunc: ui.Colored(c.Text),
						},
					}
				})),
				shared.Badge(refLabel, shared.ToneNeutral),
				shared.Spacer(),
				statusNode,
			),
			core.Func(func(cx *core.Scope) core.Node {
				c := ui.ColorsOf(cx)
				if detailDanger {
					return core.Text{Content: detailText, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Danger)}
				}
				return core.Text{Content: detailText, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)}
			}),
		)))
	}
	return shared.SectionCard(shared.SectionCardProps{
		Title:    "导入结果",
		Actions:  []core.Node{shared.Badge(status, tone)},
		Children: append([]core.Node{shared.Muted(summary)}, rows...),
		TestID:   "batch-import-results",
		Flat:     true,
	})
}
