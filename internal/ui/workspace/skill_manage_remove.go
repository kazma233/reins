package workspace

import (
	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

func (d *skillPathManageDialog) askRemoveLink(link domain.SkillLinkAssociation) {
	d.removalKind.Set(domain.SkillPathEntryLink)
	d.removalName.Set(link.SkillName)
	d.removalPath.Set("")
	d.removalReconfirmed.Set(false)
	d.removalOpen.Set(true)
}

func (d *skillPathManageDialog) askRemoveExternal(skill domain.ExternalSkillView) {
	d.removalKind.Set(domain.SkillPathEntryExternalSkill)
	d.removalName.Set(skill.Name)
	d.removalPath.Set(skill.Path)
	d.removalReconfirmed.Set(false)
	d.removalOpen.Set(true)
}

func (d *skillPathManageDialog) closeRemoval() {
	if d.removing.GetUntracked() {
		return
	}
	d.removalOpen.Set(false)
	d.removalReconfirmed.Set(false)
}

func (d *skillPathManageDialog) confirmRemoval() {
	kind := d.removalKind.GetUntracked()
	if kind == domain.SkillPathEntryExternalSkill && !d.removalReconfirmed.GetUntracked() {
		d.removalReconfirmed.Set(true)
		return
	}
	pathID := d.pathID.GetUntracked()
	name := d.removalName.GetUntracked()
	if pathID == "" || name == "" || d.removing.GetUntracked() {
		return
	}
	d.removing.Set(true)
	api := d.api
	kindSnap := kind
	scopedAction(d.cx, func() (*domain.SkillSyncItem, error) {
		return api.RemoveSkillPathEntry(pathID, name, kindSnap)
	}, func(_ *domain.SkillSyncItem, err error) {
		if err != nil {
			d.removing.Set(false)
			d.vm.notifier.Error("skill-manage-remove-error", shared.ExtractErrorMessage(err, "移除失败。"))
			return
		}
		d.removalOpen.Set(false)
		d.removalReconfirmed.Set(false)
		d.loadContent(func() {
			d.vm.reload(d.vm.cx, true, func() {
				if !d.cx.Disposed() {
					d.removing.Set(false)
				}
			})
		})
	})
}
