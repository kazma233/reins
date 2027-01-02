package providers

import (
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/agents"
	shared "reins/internal/ui/shared"
)

func (w *pane) buildApplyTargetDialog(cx *core.Scope) core.Node {
	titleFunc := func() string {
		state := w.state.Get()
		label := w.targetProviderID.Get()
		if state != nil {
			for _, provider := range state.Providers {
				if provider.ID == w.targetProviderID.Get() {
					label = provider.Label
					break
				}
			}
		}
		return "应用 " + label + " 到工具"
	}
	rows := core.Dynamic(func(cx *core.Scope) core.Node {
		if w.runningAction.Get() {
			return shared.EmptyState("读取中…", "provider-target-loading")
		}
		state := w.state.Get()
		provider := providerById(state, w.targetProviderID.Get())
		if state == nil || provider == nil {
			return core.Group(nil)
		}
		targets := providerApplyTargets(*state, *provider)
		if len(targets) == 0 {
			return shared.EmptyState("还没有可应用的工具。", "provider-target-empty")
		}
		nodes := make([]core.Node, 0, len(targets))
		for _, rowTarget := range targets {
			t := rowTarget
			target := targetOfState(t.AppState)
			app := target.App
			appName := appLabel(app)
			actionLabel := "应用"
			statusLabel := "未应用"
			statusTone := shared.ToneNeutral
			switch t.Status {
			case targetStatusApplied:
				actionLabel, statusLabel, statusTone = "调整", "已应用", shared.ToneSuccess
			case targetStatusDrifted:
				actionLabel, statusLabel, statusTone = "调整", "配置有偏差", shared.ToneWarn
			}
			blockerText := strings.Join(t.Blockers, " ")
			nameStyle := ui.TypeBody.Merge(core.Style{Color: core.ColorText, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)})
			if len(t.Blockers) > 0 {
				nameStyle = ui.TypeBody.Merge(core.Style{Color: ui.ColorFaint, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)})
			}
			nameChildren := make([]core.Node, 0, 2)
			if spec := agents.SpecByProviderApp(app); spec != nil {
				nameChildren = append(nameChildren, core.View{
					TestID:   "apply-target-agent-icon-" + target.key(),
					Style:    core.Style{FlexShrink: core.NoShrink},
					Children: []core.Node{shared.AgentIcon(spec.Key, 16)},
				})
			}
			nameChildren = append(nameChildren, core.Text{Content: appName, Style: nameStyle})
			headChildren := []core.Node{
				ui.Checkbox{
					Children: []core.Node{core.View{
						Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, MinWidth: core.Pt(0)},
						Children: nameChildren,
					}},
					Label: "选择 " + target.label(),
					Checked: func() bool {
						return slices.Contains(w.targetSelected.Get(), target)
					},
					Disabled: func() bool { return w.runningAction.Get() || len(t.Blockers) > 0 },
					OnChange: func(checked bool) { w.toggleTarget(target, checked) },
					TestID:   "apply-target-check-" + target.key(),
				},
			}
			if target.Profile != "" {
				headChildren = append(headChildren, profileTag(target, "apply-target-profile-tag-"+target.key()))
			}
			headChildren = append(headChildren, shared.Badge(targetModeLabel(t.AppState.Additive), shared.ToneNeutral))
			if len(t.ReplacedProviderLabels) > 0 {
				headChildren = append(headChildren, shared.Tooltip{
					Text:    "当前提供商：" + strings.Join(t.ReplacedProviderLabels, "、"),
					Trigger: shared.Badge("将替换", shared.ToneWarn),
					TestID:  "apply-target-replace-" + target.key(),
				})
			}
			headChildren = append(headChildren,
				shared.Badge(statusLabel, statusTone),
				shared.Tooltip{
					TextFunc: func() string {
						if len(t.Blockers) == 0 {
							return ""
						}
						return blockerText
					},
					Trigger: ui.Button{
						Text: actionLabel, Variant: ui.ButtonSecondary, Size: ui.SizeSmall,
						LabelFunc: func() string {
							if len(t.Blockers) > 0 {
								return actionLabel + "：" + blockerText
							}
							return ""
						},
						Disabled: func() bool { return w.runningAction.Get() || len(t.Blockers) > 0 },
						OnPress:  func() { w.openApplyDialog(target, provider.ID) },
						TestID:   "apply-target-action-" + target.key(),
					},
				},
			)
			rowChildren := []core.Node{shared.Toolbar(headChildren...)}
			metaChildren := make([]core.Node, 0)
			if t.Entry != nil && t.Entry.DefaultModelID != nil && *t.Entry.DefaultModelID != "" {
				metaChildren = append(metaChildren, core.Text{Content: "默认 " + *t.Entry.DefaultModelID, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})})
			}
			if len(t.AppState.ConfigPaths) > 0 {
				metaChildren = append(metaChildren, core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, MinWidth: core.Pt(0)},
					Children: []core.Node{
						shared.Muted("配置"),
						shared.Tooltip{
							Text:  strings.Join(t.AppState.ConfigPaths, " · "),
							Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
							Trigger: core.Text{
								Content: t.AppState.ConfigPaths[0], MaxLines: 1, EllipsizeMode: core.EllipsizeTail, Style: ui.TypeCode.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MaxWidth: core.Pct(100)}).Merge(core.Style{Color: core.ColorTextMuted}),
							},
						},
					},
				})
			}
			if len(metaChildren) > 0 {
				rowChildren = append(rowChildren, shared.StackGap(2, metaChildren...))
			}
			protocols := make([]string, 0, len(t.AppState.SupportedProtocols))
			for _, protocol := range t.AppState.SupportedProtocols {
				protocols = append(protocols, protocolLabel(protocol))
			}
			protocolText := "协议支持："
			if len(protocols) > 0 {
				protocolText += strings.Join(protocols, " · ")
			} else {
				protocolText += "—"
			}
			rowChildren = append(rowChildren, core.Text{Content: protocolText, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})})
			row := shared.FlatCard([]core.Node{shared.StackGap(6, rowChildren...)}, "apply-target-row-"+target.key())
			nodes = append(nodes, row)
		}
		return core.View{TestID: "provider-target-list", Children: []core.Node{shared.Stack(nodes...)}}
	})
	closeDialog := func() { w.closeApplyTargetsDialog() }
	batchCount := func() int { return len(w.batchSelectedTargets()) }
	footer := []core.Node{
		ui.Button{Text: "取消", Variant: ui.ButtonSecondary, OnPress: closeDialog, TestID: "provider-target-cancel"},
		ui.Button{
			TextFunc: func() string { return "批量应用所选（" + itoa(batchCount()) + "）" },
			Variant:  ui.ButtonPrimary,
			Disabled: func() bool { return w.runningAction.Get() || batchCount() == 0 },
			OnPress:  w.openBatchApplyFromTargets,
			TestID:   "provider-target-batch",
		},
	}
	return shared.Dialog(shared.DialogProps{
		Open: func() bool { return w.targetOpen.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				closeDialog()
			}
		},
		TestID:      "provider-apply-target-dialog",
		TitleFunc:   titleFunc,
		Eyebrow:     "应用到工具",
		Description: "选择一个工具进入模型选择。",
		Width:       shared.DialogWidthMedium,
		Body:        []core.Node{rows},
		Footer:      footer,
		CloseTestID: "provider-target-close",
	})
}

func targetModeLabel(additive bool) string {
	if additive {
		return "多提供商并存"
	}
	return "单活动提供商"
}
