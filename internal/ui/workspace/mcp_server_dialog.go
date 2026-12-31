package workspace

import (
	"maps"
	"math"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

type mcpDeleteState struct {
	open        *core.Signal[bool]
	serverNames *core.Signal[[]string]
	duplicate   *core.Signal[bool]
}

func newMcpDeleteState(cx *core.Scope) *mcpDeleteState {
	return &mcpDeleteState{
		open:        core.NewSignal(cx, false),
		serverNames: newAnySignal[[]string](cx, nil),
		duplicate:   core.NewSignal(cx, false),
	}
}

func (s *mcpDeleteState) close() {
	s.open.Set(false)
	s.serverNames.Set(nil)
	s.duplicate.Set(false)
}

type mcpServerDialog struct {
	cx  *core.Scope
	vm  *workspaceVM
	api API

	open    *core.Signal[bool]
	loading *core.Signal[bool]
	form    *core.Signal[mcpFormState]

	renameOpen     *core.Signal[bool]
	renameOriginal *core.Signal[string]
	renameNext     *core.Signal[string]
	renamePathIDs  *core.Signal[[]string]
	renamePayload  *core.Signal[*mcpPayload]
	renaming       *core.Signal[bool]

	deleteState *mcpDeleteState
}

func newMcpServerDialog(cx *core.Scope, vm *workspaceVM) *mcpServerDialog {
	return &mcpServerDialog{
		cx:             cx,
		vm:             vm,
		api:            vm.api,
		open:           core.NewSignal(cx, false),
		loading:        core.NewSignal(cx, false),
		form:           newAnySignal[mcpFormState](cx, emptyMcpForm()),
		renameOpen:     core.NewSignal(cx, false),
		renameOriginal: core.NewSignal(cx, ""),
		renameNext:     core.NewSignal(cx, ""),
		renamePathIDs:  newAnySignal[[]string](cx, nil),
		renamePayload:  newAnySignal[*mcpPayload](cx, nil),
		renaming:       core.NewSignal(cx, false),
		deleteState:    newMcpDeleteState(cx),
	}
}

func (d *mcpServerDialog) busy() bool {
	return d.loading.Get() || d.renaming.Get() || d.vm.running.Get()
}

func (d *mcpServerDialog) resetRename() {
	d.renameOpen.Set(false)
	d.renameOriginal.Set("")
	d.renameNext.Set("")
	d.renamePathIDs.Set(nil)
	d.renamePayload.Set(nil)
	d.renaming.Set(false)
}

func (d *mcpServerDialog) resetDialog() {
	d.loading.Set(false)
	d.form.Set(emptyMcpForm())
	d.resetRename()
}

func (d *mcpServerDialog) openCreate() {
	if d.vm.running.GetUntracked() {
		return
	}
	d.resetDialog()
	d.open.Set(true)
}

func (d *mcpServerDialog) openEdit(mcp domain.McpConfigView) {
	if d.vm.running.GetUntracked() {
		return
	}
	d.loading.Set(false)
	d.resetRename()
	d.form.Set(formFromMcp(mcp))
	d.open.Set(true)
}

func (d *mcpServerDialog) close() {
	if d.busy() {
		return
	}
	d.resetDialog()
	d.open.Set(false)
}

func cloneFieldErrors(errors fieldErrors) fieldErrors {
	out := fieldErrors{}
	maps.Copy(out, errors)
	return out
}

func (d *mcpServerDialog) updateForm(field string, mutate func(*mcpFormState)) {
	current := d.form.GetUntracked()
	next := current
	next.Errors = cloneFieldErrors(current.Errors)
	if field != "" {
		delete(next.Errors, field)
	}
	if mutate != nil {
		mutate(&next)
	}
	d.form.Set(next)
}

func (d *mcpServerDialog) setTransport(transport domain.McpTransport) {
	d.updateForm("", func(form *mcpFormState) {
		form.Transport = transport
		delete(form.Errors, "command")
		delete(form.Errors, "url")
		delete(form.Errors, "env")
		delete(form.Errors, "headers")
	})
}

func (d *mcpServerDialog) installedPathIDs(serverName string, inspection *domain.WorkspaceInspection) []string {
	if inspection == nil {
		return nil
	}
	for _, mcp := range inspection.Mcps {
		if mcp.Name != serverName {
			continue
		}
		seen := map[string]bool{}
		ids := make([]string, 0)
		for _, path := range mcp.Paths {
			if path.State != domain.PathStatePresent || seen[path.PathID] {
				continue
			}
			seen[path.PathID] = true
			ids = append(ids, path.PathID)
		}
		return ids
	}
	return nil
}

func (d *mcpServerDialog) submit() {
	if d.busy() {
		return
	}
	form := d.form.GetUntracked()
	payload, errors := buildMcpPayload(form)
	if len(errors) > 0 {
		next := form
		next.Errors = errors
		d.form.Set(next)
		return
	}
	next := form
	next.Errors = fieldErrors{}
	d.form.Set(next)
	if form.OriginalName != nil && payload.Name != *form.OriginalName {
		inspection := d.vm.state.GetUntracked().Inspection
		pathIDs := d.installedPathIDs(*form.OriginalName, inspection)
		if len(pathIDs) > 0 {
			payloadCopy := payload
			d.renameOriginal.Set(*form.OriginalName)
			d.renameNext.Set(payload.Name)
			d.renamePathIDs.Set(pathIDs)
			d.renamePayload.Set(&payloadCopy)
			d.renaming.Set(false)
			d.renameOpen.Set(true)
			return
		}
	}
	d.save(payload, form.OriginalName, false)
}

func (d *mcpServerDialog) save(payload mcpPayload, original *string, rename bool) {
	api := d.api
	d.loading.Set(true)
	fallback := "添加 MCP 服务失败。"
	if original != nil {
		fallback = "更新 MCP 服务失败。"
	}
	if rename {
		fallback = "更新 MCP 服务并同步已安装路径失败。"
		d.renaming.Set(true)
	}
	originalName := ""
	if original != nil {
		originalName = *original
	}
	payloadCopy := payload
	runAction(d.vm, d.cx, actionOptions[bool]{
		pageLock: true, reload: true, errorFallback: fallback,
		work: func() (bool, error) {
			if original == nil {
				_, err := api.CreateWorkspaceMCP(payloadCopy)
				return true, err
			}
			_, err := api.UpdateWorkspaceMCP(originalName, payloadCopy)
			return true, err
		},
		onError: func(message string, _ error) {
			if rename {
				d.renaming.Set(false)
				d.loading.Set(false)
				d.vm.notifier.Error("mcp-rename-error", message)
				return
			}
			d.loading.Set(false)
			current := d.form.GetUntracked()
			next := current
			next.Errors = fieldErrors{"form": message}
			d.form.Set(next)
		},
		onSuccess: func(bool) {
			if rename {
				d.renaming.Set(false)
				d.loading.Set(false)
				d.resetRename()
				d.resetDialog()
				d.open.Set(false)
				return
			}
			d.loading.Set(false)
			d.resetDialog()
			d.open.Set(false)
		},
	})
}

func (d *mcpServerDialog) confirmRename() {
	if d.renaming.GetUntracked() {
		return
	}
	original := d.renameOriginal.GetUntracked()
	payloadPtr := d.renamePayload.GetUntracked()
	if original == "" || payloadPtr == nil {
		return
	}
	d.save(*payloadPtr, &original, true)
}

func (d *mcpServerDialog) closeRename() {
	if d.renaming.GetUntracked() {
		return
	}
	d.resetRename()
}

func (d *mcpServerDialog) deleteFromEdit() {
	if d.busy() {
		return
	}
	form := d.form.GetUntracked()
	if form.OriginalName == nil || *form.OriginalName == "" {
		return
	}
	name := *form.OriginalName
	d.resetDialog()
	d.open.Set(false)
	d.openDelete([]string{name}, false)
}

func (d *mcpServerDialog) openDelete(names []string, duplicate bool) {
	d.deleteState.serverNames.Set(names)
	d.deleteState.duplicate.Set(duplicate)
	d.deleteState.open.Set(true)
}

func (d *mcpServerDialog) closeDelete() {
	if d.vm.running.GetUntracked() {
		return
	}
	d.deleteState.close()
}

func (d *mcpServerDialog) confirmDelete() {
	if d.vm.running.GetUntracked() {
		return
	}
	names := d.deleteState.serverNames.GetUntracked()
	if len(names) == 0 {
		d.deleteState.close()
		return
	}
	api := d.api
	runAction(d.vm, d.cx, actionOptions[bool]{
		pageLock: true, reload: true, errorFallback: "删除 MCP 服务失败。",
		work: func() (bool, error) {
			_, err := api.DeleteWorkspaceMCP(names[0])
			return true, err
		},
		onError:   func(message string, _ error) { d.vm.notifier.Error("mcp-delete-error", message) },
		onSuccess: func(bool) { d.deleteState.close() },
	})
}

func (d *mcpServerDialog) deleteDescription() string {
	desc := "删除后会一并移除各 MCP 路径配置文件里该 MCP 服务的条目。"
	if d.deleteState.duplicate.Get() {
		desc = "这个名字下的登记不止一条，删除时全部移除。" + desc
	}
	return desc
}

func (d *mcpServerDialog) timeoutInput() core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		colors := ui.ColorsOf(cx)
		errorText := func() string { return d.form.Get().Errors["timeout"] }
		label := core.View{
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
			Children: []core.Node{
				core.Text{Content: "Timeout", Style: ui.TypeLabel.Merge(core.Style{Color: core.ColorText})},
				shared.InfoTip("选填，单位毫秒。留空则不写入。"),
			},
		}
		halfButton := core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, FlexGrow: 1, FlexBasis: core.Pt(0), Width: core.Pt(22), Borders: core.Edges{Left: 1}}
		input := base.NumberInput{
			Value: func() *float64 {
				parsed, ok := parseTimeoutText(d.form.Get().Timeout)
				if !ok || parsed == nil {
					return nil
				}
				v := float64(*parsed)
				return &v
			},
			OnChange: func(v *float64) {
				d.updateForm("timeout", func(form *mcpFormState) {
					if v == nil {
						form.Timeout = ""
						return
					}
					rounded := math.Round(*v)
					if rounded < 0 {
						rounded = 0
					}
					form.Timeout = strconv.FormatUint(uint64(rounded), 10)
				})
			},
			Min:         func() *float64 { zero := 0.0; return &zero },
			Step:        func() float64 { return 100 },
			Snap:        true,
			Precision:   1,
			Placeholder: func() string { return "毫秒" },
			Disabled:    d.busy,
			Label:       "Timeout",
			TestID:      "mcp-timeout",
			Invalid:     func() bool { return errorText() != "" },
			InputStyle: ui.TypeBody.Merge(core.Style{
				FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(32),
				Padding: core.Symmetric(0, 10),
			}),
			InputStyleFunc: func() core.Style {
				return core.Style{
					Color: colors.Text(), PlaceholderColor: colors.Faint(),
					SelectionColor: cx.Palette().Selection, CaretColor: colors.Accent(),
				}
			},
			Style: core.Style{
				Direction: core.Row, AlignItems: core.AlignStretch, Width: core.Pct(100),
				Height: core.Pt(32), CornerRadius: ui.RadiusControl, BorderWidth: 1, Overflow: core.Hidden,
			},
			StyleFunc: func() core.Style {
				border := colors.FieldBorder()
				if errorText() != "" {
					border = colors.Danger()
				}
				return core.Style{
					BorderColor: border, Background: colors.Field(),
					Hover:    &core.Style{BorderColor: ui.Mix(colors.FieldBorder(), colors.Text(), 0.25)},
					Focus:    &core.Style{BorderColor: colors.Accent()},
					Disabled: &core.Style{Opacity: core.Alpha(0.5), Background: colors.Inset(), BorderColor: colors.Border()},
				}
			},
			ControlsRight:        true,
			IncrementLabel:       "增加 100 毫秒",
			DecrementLabel:       "减少 100 毫秒",
			IncrementButton:      core.Icon{SVGFunc: lucide.ChevronUp, Style: core.Style{Width: core.Pt(12), Height: core.Pt(12)}},
			DecrementButton:      core.Icon{SVGFunc: lucide.ChevronDown, Style: core.Style{Width: core.Pt(12), Height: core.Pt(12)}},
			IncrementButtonStyle: halfButton,
			DecrementButtonStyle: halfButton.Merge(core.Style{Borders: core.Edges{Left: 1, Top: 1}}),
			ButtonLook: func() core.Style {
				c := ui.ColorsOf(cx)
				return core.Style{
					Color: c.Muted(), BorderColors: core.EdgeColors{Left: c.Line(), Top: c.Line()},
					Hover:        &core.Style{Background: c.Hover(), Color: c.Text()},
					Active:       &core.Style{Background: c.Pressed()},
					FocusVisible: ui.FocusRing(-2),
					Disabled:     &core.Style{Color: c.Faint(), Background: core.Transparent},
				}
			},
		}
		return shared.StackGap(4, label, input, shared.FieldErrorFunc(errorText, "mcp-timeout-error"))
	})
}

func (d *mcpServerDialog) applyUnmanaged(name string) {
	if d.busy() {
		return
	}
	if d.form.GetUntracked().OriginalName != nil {
		return
	}
	state := d.vm.state.GetUntracked()
	var inspection *domain.WorkspaceInspection
	if state != nil {
		inspection = state.Inspection
	}
	for _, candidate := range unmanagedMcpCandidates(inspection) {
		if candidate.Name != name {
			continue
		}
		d.form.Set(formFromUnmanagedMcp(candidate.Name, candidate.Prefill))
		return
	}
}

func (d *mcpServerDialog) unmanagedNameButton(cx *core.Scope, candidate unmanagedMcpCandidate) core.Node {
	name := candidate.Name
	colors := ui.ColorsOf(cx)
	return shared.Tooltip{
		Text: name + "\n点击快速填写",
		Trigger: core.View{
			TestID:   "mcp-unmanaged-fill-" + name,
			Role:     core.RoleButton,
			Label:    "快速填写 MCP：" + name,
			Disabled: d.busy,
			OnPress:  func(core.PressEvent) { d.applyUnmanaged(name) },
			Style: core.Style{
				Padding: core.Symmetric(2, 4), CornerRadius: ui.RadiusControl,
				MaxWidth: core.Pt(220), MinWidth: core.Pt(0),
			},
			StyleFunc: func() core.Style {
				return core.Style{
					Hover:        &core.Style{Background: colors.Hover()},
					Active:       &core.Style{Background: colors.Pressed()},
					FocusVisible: ui.FocusRing(2),
					Disabled:     ui.Dimmed(),
				}
			},
			Children: []core.Node{core.Text{
				Content: name, MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeLabel.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}).Merge(core.Style{Color: core.ColorAccent}),
			}},
		},
	}
}

func (d *mcpServerDialog) unmanagedRow() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if d.form.Get().OriginalName != nil {
			return core.Group(nil)
		}
		state := d.vm.state.Get()
		var inspection *domain.WorkspaceInspection
		if state != nil {
			inspection = state.Inspection
		}
		candidates := unmanagedMcpCandidates(inspection)
		if len(candidates) == 0 {
			return core.Group(nil)
		}
		children := make([]core.Node, 0, len(candidates)+1)
		children = append(children, core.Text{
			Content: "未受管控：", Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted}),
		})
		for _, candidate := range candidates {
			children = append(children, d.unmanagedNameButton(cx, candidate))
		}
		return core.View{
			TestID: "mcp-unmanaged-row",
			Style: core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap,
				Gap: 6, MinWidth: core.Pt(0),
			},
			Children: children,
		}
	})
}

func (d *mcpServerDialog) node() core.Node {
	errorOf := func(field string) func() string {
		return func() string {
			return d.form.Get().Errors[field]
		}
	}
	transportToggle := choiceGroup("传输方式",
		choiceChip("mcp-transport-stdio", "stdio",
			func() bool { return d.form.Get().Transport == domain.TransportStdio },
			d.busy,
			func() { d.setTransport(domain.TransportStdio) },
		),
		choiceChip("mcp-transport-http", "http",
			func() bool { return d.form.Get().Transport == domain.TransportHTTP },
			d.busy,
			func() { d.setTransport(domain.TransportHTTP) },
		),
		choiceChip("mcp-transport-sse", "sse",
			func() bool { return d.form.Get().Transport == domain.TransportSSE },
			d.busy,
			func() { d.setTransport(domain.TransportSSE) },
		),
	)
	transportLabel := core.Func(func(cx *core.Scope) core.Node {
		return core.HStack(core.Style{Gap: 6},
			core.Text{Content: "传输方式", Style: ui.TypeLabel.Merge(core.Style{Color: core.ColorText})},
			shared.InfoTip("`stdio` 使用本地命令启动，`http` 和 `sse` 使用远程连接。"),
		)
	})
	nameField := shared.Field(shared.FieldProps{
		Label: "名称 *", Tip: "唯一标识。会作为配置里的 MCP 名称，只能包含字母、数字、- 和 _。",
		TestID: "mcp-name", Value: func() string { return d.form.Get().Name },
		OnChange: func(value string) {
			d.updateForm("name", func(form *mcpFormState) { form.Name = value })
		},
		Error: errorOf("name"), Disabled: d.busy,
	})
	homepageField := shared.Field(shared.FieldProps{
		Label: "主页", Tip: "选填。用于记录作者主页、项目地址或文档地址，不参与连接。",
		TestID: "mcp-homepage", Value: func() string { return d.form.Get().Homepage },
		OnChange: func(value string) {
			d.updateForm("homepage", func(form *mcpFormState) { form.Homepage = value })
		},
		Disabled: d.busy,
	})
	stdioFields := shared.StackGap(10,
		shared.Field(shared.FieldProps{
			Label: "Command *", Tip: "本地启动命令，比如 `npx`、`uvx`、`docker`。",
			TestID: "mcp-command", Value: func() string { return d.form.Get().Command },
			OnChange: func(value string) {
				d.updateForm("command", func(form *mcpFormState) { form.Command = value })
			},
			Error: errorOf("command"), Disabled: d.busy,
		}),
		startRow(12,
			halfField(shared.Field(shared.FieldProps{
				Label: "Args", Tip: "每行一个参数，按顺序写入数组，空行会忽略。",
				TestID: "mcp-args", Value: func() string { return d.form.Get().Args },
				OnChange: func(value string) {
					d.updateForm("", func(form *mcpFormState) { form.Args = value })
				},
				Multiline: true, Height: 72, Disabled: d.busy,
			})),
			halfField(shared.Field(shared.FieldProps{
				Label: "Env", Tip: "每行一条 `KEY=VALUE`，会写入启动环境变量。",
				TestID: "mcp-env", Value: func() string { return d.form.Get().Env },
				OnChange: func(value string) {
					d.updateForm("env", func(form *mcpFormState) { form.Env = value })
				},
				Error: errorOf("env"), Multiline: true, Height: 72, Disabled: d.busy,
			})),
		),
	)
	remoteFields := shared.StackGap(10,
		shared.Field(shared.FieldProps{
			Label: "连接地址 *", Tip: "远程 MCP 服务地址，`http` 和 `sse` 都填这里。",
			TestID: "mcp-url", Value: func() string { return d.form.Get().URL },
			OnChange: func(value string) {
				d.updateForm("url", func(form *mcpFormState) { form.URL = value })
			},
			Error: errorOf("url"), Disabled: d.busy,
		}),
		shared.Field(shared.FieldProps{
			Label: "Headers", Tip: "每行一条 `KEY=VALUE`，会写入远程请求头。",
			TestID: "mcp-headers", Value: func() string { return d.form.Get().Headers },
			OnChange: func(value string) {
				d.updateForm("headers", func(form *mcpFormState) { form.Headers = value })
			},
			Error: errorOf("headers"), Multiline: true, Height: 86, Disabled: d.busy,
		}),
	)
	timeoutField := core.View{
		Style:    core.Style{Width: core.Pct(50), MinWidth: core.Pt(0)},
		Children: []core.Node{d.timeoutInput()},
	}
	body := []core.Node{
		d.unmanagedRow(),
		shared.FieldErrorFunc(errorOf("form"), "mcp-form-error"),
		shared.StackGap(16,
			shared.FormGroup(shared.FormGroupProps{
				Title: "基本信息", TestID: "mcp-form-basic",
				Children: []core.Node{startRow(12, halfField(nameField), halfField(homepageField))},
			}),
			shared.FormGroup(shared.FormGroupProps{
				Title: "连接配置", TestID: "mcp-form-connection",
				Children: []core.Node{
					shared.Toolbar(transportLabel, transportToggle),
					core.Show{When: func() bool { return d.form.Get().Transport == domain.TransportStdio }, Then: func(*core.Scope) core.Node {
						return stdioFields
					}},
					core.Show{When: func() bool { return d.form.Get().Transport != domain.TransportStdio }, Then: func(*core.Scope) core.Node {
						return remoteFields
					}},
				},
			}),
			shared.FormGroup(shared.FormGroupProps{
				Title: "高级", TestID: "mcp-form-advanced",
				Children: []core.Node{timeoutField},
			}),
		),
	}
	formDialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.open.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.close()
			}
		},
		TestID:      "mcp-create-dialog",
		CloseTestID: "mcp-create-close",
		Width:       shared.DialogWidthMedium,
		Busy:        d.busy,
		Eyebrow:     "MCP",
		TitleFunc: func() string {
			if d.form.Get().OriginalName != nil {
				return "编辑 MCP 服务"
			}
			return "新增 MCP 服务"
		},
		Body: body,
		Footer: []core.Node{
			core.Show{When: func() bool { return d.form.Get().OriginalName != nil }, Then: func(*core.Scope) core.Node {
				return ui.Button{Text: "删除 MCP 服务", Variant: ui.ButtonDanger, TestID: "mcp-delete-from-edit", Disabled: d.busy, OnPress: d.deleteFromEdit}
			}},
			shared.Spacer(),
			ui.Button{
				TextFunc: func() string {
					if d.form.Get().OriginalName != nil {
						return "保存"
					}
					return "添加"
				},
				Variant: ui.ButtonPrimary, TestID: "mcp-submit",
				Busy: func() bool { return d.loading.Get() }, Disabled: d.busy, OnPress: d.submit,
			},
		},
	})
	renameDialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.renameOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.closeRename()
			}
		},
		TestID:  "mcp-rename-confirm-dialog",
		Width:   shared.DialogWidthNarrow,
		Role:    core.RoleAlertDialog,
		Eyebrow: "MCP",
		TitleFunc: func() string {
			return "重命名并同步: " + d.renameOriginal.Get() + " → " + d.renameNext.Get()
		},
		DescriptionFunc: func() string {
			return "该 MCP 服务已安装到 " + itoa(len(d.renamePathIDs.Get())) + " 条 MCP 路径，重命名后需要同步更新这些路径的配置。"
		},
		Busy: func() bool { return d.renaming.Get() },
		Footer: confirmFooter(func() bool { return d.renaming.Get() }, false, func() string {
			return "同步 " + itoa(len(d.renamePathIDs.Get())) + " 条路径"
		}, "同步中...", d.closeRename, d.confirmRename),
	})
	deleteDialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.deleteState.open.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.closeDelete()
			}
		},
		TestID:  "mcp-delete-dialog",
		Width:   shared.DialogWidthNarrow,
		Role:    core.RoleAlertDialog,
		Eyebrow: "MCP",
		TitleFunc: func() string {
			return "删除 MCP 服务: " + strings.Join(d.deleteState.serverNames.Get(), ", ")
		},
		DescriptionFunc: d.deleteDescription,
		Busy:            func() bool { return d.vm.running.Get() },
		Footer: confirmFooter(func() bool { return d.vm.running.Get() }, true, func() string {
			return "确认删除"
		}, "删除中...", d.closeDelete, d.confirmDelete),
	})
	return core.Group{formDialog, renameDialog, deleteDialog}
}
