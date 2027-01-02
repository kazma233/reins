package workspace

import (
	"strings"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

func (d *skillPathManageDialog) canApply() bool {
	if d.baseBusy() || d.readOnly() {
		return false
	}
	return len(d.dirtySections()) > 0
}

func (d *skillPathManageDialog) apply() {
	if !d.canApply() {
		return
	}
	pathID := d.pathID.GetUntracked()
	if pathID == "" {
		return
	}
	input := buildSkillPathChangeInput(pathID, d.dirtySections())
	d.applying.Set(true)
	api := d.api
	scopedAction(d.cx, func() (*domain.SkillPathChangePreview, error) {
		return api.PreviewSkillPathChanges(input)
	}, func(preview *domain.SkillPathChangePreview, err error) {
		if err != nil {
			d.applying.Set(false)
			d.vm.notifier.Error("skill-manage-apply-error", shared.ExtractErrorMessage(err, "同步预演失败。"))
			return
		}
		conflicts := []conflictEntry{}
		if preview != nil {
			for _, source := range preview.Sources {
				if len(source.Conflicts) == 0 {
					continue
				}
				label := source.SourceID
				if section := d.findSection(source.SourceID); section != nil {
					label = skillPathDisplayTitle(section.Source)
				}
				for _, conflict := range source.Conflicts {
					conflicts = append(conflicts, conflictEntry{SourceID: source.SourceID, SourceLabel: label, Conflict: conflict})
				}
			}
		}
		d.applying.Set(false)
		if len(conflicts) > 0 {
			d.conflictInput.Set(&input)
			d.conflicts.Set(conflicts)
			d.conflictOpen.Set(true)
			return
		}
		d.executeApply(input, []string{})
	})
}

func (d *skillPathManageDialog) closeConflict() {
	if d.applying.GetUntracked() {
		return
	}
	d.conflictOpen.Set(false)
	d.conflictInput.Set(nil)
	d.conflicts.Set(nil)
}

func (d *skillPathManageDialog) confirmConflicts() {
	if d.applying.GetUntracked() {
		return
	}
	inputPtr := d.conflictInput.GetUntracked()
	overwriteSeen := map[string]bool{}
	overwrite := make([]string, 0)
	for _, entry := range d.conflicts.GetUntracked() {
		if overwriteSeen[entry.SourceID] {
			continue
		}
		overwriteSeen[entry.SourceID] = true
		overwrite = append(overwrite, entry.SourceID)
	}
	d.conflictOpen.Set(false)
	d.conflictInput.Set(nil)
	d.conflicts.Set(nil)
	if inputPtr != nil {
		d.executeApply(*inputPtr, overwrite)
	}
}

func (d *skillPathManageDialog) executeApply(input domain.SkillPathChangeInput, overwriteSourceIDs []string) {
	d.applying.Set(true)
	api := d.api
	scopedAction(d.cx, func() ([]domain.SkillDistributionReceipt, error) {
		return api.ApplySkillPathChanges(input, overwriteSourceIDs)
	}, func(receipts []domain.SkillDistributionReceipt, err error) {
		if err != nil {
			d.applying.Set(false)
			d.vm.notifier.Error("skill-manage-apply-error", shared.ExtractErrorMessage(err, "应用更改失败。"))
			return
		}
		applied := map[string]bool{}
		failureLines := make([]string, 0)
		for _, receipt := range receipts {
			if receipt.Status == domain.SkillDistributionApplied {
				applied[receipt.SourceID] = true
				continue
			}
			if failure := distributionFailureOf(receipt, "已跳过", "应用失败"); failure != nil {
				label := receipt.SourceID
				if section := d.findSection(receipt.SourceID); section != nil {
					label = skillPathDisplayTitle(section.Source)
				}
				failureLines = append(failureLines, label+"："+failure.Label+"："+failure.Text)
			}
		}
		if len(failureLines) > 0 {
			d.vm.notifier.Error("skill-manage-apply-error", strings.Join(failureLines, "\n"))
		}
		for sourceID := range applied {
			d.updateSection(sourceID, func(s *managedSourceSection) {
				s.InitialChecked = cloneStringSet(s.Checked)
			})
		}
		d.loadContent(func() {
			d.vm.reload(d.vm.cx, true, func() {
				if !d.cx.Disposed() {
					d.applying.Set(false)
					if strings.TrimSpace(d.search.GetUntracked()) != "" {
						d.pumpSectionLoading()
					}
				}
			})
		})
	})
}
