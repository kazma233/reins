package workspace

import (
	"strings"

	domain "reins/internal/workspace"
)

type skillLinkStateInfo struct {
	Label          string
	Tone           string
	PendingCleanup bool
}

func skillLinkStateLabel(state domain.SkillLinkState) skillLinkStateInfo {
	switch state {
	case domain.LinkStateLinked:
		return skillLinkStateInfo{Label: "已装", Tone: "success"}
	case domain.LinkStateExcluded:
		return skillLinkStateInfo{Label: "已排除", Tone: "warning", PendingCleanup: true}
	case domain.LinkStateSourceMissed:
		return skillLinkStateInfo{Label: "源已缺失", Tone: "danger", PendingCleanup: true}
	case domain.LinkStateUnmanaged:
		return skillLinkStateInfo{Label: "非受管链接", Tone: "neutral"}
	default:
		return skillLinkStateInfo{}
	}
}

type syncReceipt struct {
	Text   string
	Failed bool
}

type appliedDistribution struct {
	Removed int
	Applied int
	Summary string
}

type distributionFailure struct {
	Label string
	Text  string
}

func distributionCounts(receipt domain.SkillDistributionReceipt) (removed, applied int) {
	return len(receipt.Removed), len(receipt.Applied)
}

func conflictListText(conflicts []domain.SourceSyncConflict) string {
	parts := make([]string, 0, len(conflicts))
	for _, conflict := range conflicts {
		parts = append(parts, conflict.SkillName+"（"+conflict.Detail+"）")
	}
	return strings.Join(parts, "、")
}

func distributionReceipt(receipt domain.SkillDistributionReceipt) syncReceipt {
	if receipt.Status == domain.SkillDistributionApplied {
		removed, applied := distributionCounts(receipt)
		return syncReceipt{Text: "移除 " + itoa(removed) + " 个旧链接，写入/刷新 " + itoa(applied) + " 个链接。"}
	}
	text := receipt.Reason
	if conflicts := conflictListText(receipt.Conflicts); conflicts != "" {
		text += "冲突：" + conflicts + "。"
	}
	return syncReceipt{Text: text, Failed: true}
}

func appliedDistributionOf(receipt domain.SkillDistributionReceipt) *appliedDistribution {
	if receipt.Status != domain.SkillDistributionApplied {
		return nil
	}
	removed, applied := distributionCounts(receipt)
	parts := make([]string, 0, 2)
	if removed > 0 {
		parts = append(parts, "移除 "+itoa(removed)+" 个旧链接")
	}
	if applied > 0 {
		parts = append(parts, "写入/刷新 "+itoa(applied)+" 个链接")
	}
	summary := "没有链接变化"
	if len(parts) > 0 {
		summary = strings.Join(parts, " · ")
	}
	return &appliedDistribution{Removed: removed, Applied: applied, Summary: summary}
}

func distributionFailureOf(receipt domain.SkillDistributionReceipt, skippedLabel, failedLabel string) *distributionFailure {
	if receipt.Status == domain.SkillDistributionApplied {
		return nil
	}
	label := failedLabel
	if receipt.Status == domain.SkillDistributionSkipped {
		label = skippedLabel
	}
	return &distributionFailure{Label: label, Text: distributionReceipt(receipt).Text}
}

func skipReasonLabel(reason domain.SourceAssociatedSkipReason) string {
	switch reason {
	case domain.SourceAssociatedSkipAlias:
		return "别名跳过"
	case domain.SourceAssociatedSkipConflict:
		return "冲突跳过"
	default:
		return ""
	}
}

func rowOutcomeLabelForStatus(status domain.SkillDistributionStatus, skippedLabel, failedLabel string) string {
	if status == domain.SkillDistributionSkipped {
		return skippedLabel
	}
	return failedLabel
}
