package workspace

import (
	"slices"
	"strings"

	domain "reins/internal/workspace"
)

type managedSourceSection struct {
	SourceID       string
	Source         domain.SkillSourceConfigView
	Loaded         bool
	Loading        bool
	Expanded       bool
	Error          string
	Skills         []domain.SyncSkillOption
	InitialChecked map[string]bool
	Checked        map[string]bool
}

type groupSelection struct {
	Checked       bool
	Indeterminate bool
}

func cloneStringSet(values map[string]bool) map[string]bool {
	out := map[string]bool{}
	for key, on := range values {
		if on {
			out[key] = true
		}
	}
	return out
}

func stringSetEquals(left, right map[string]bool) bool {
	if len(left) != len(right) {
		return false
	}
	for key, on := range left {
		if on != right[key] {
			return false
		}
	}
	return true
}

func primarySourceID(link domain.SkillLinkAssociation, sourceOrder []string) string {
	matched := map[string]bool{}
	for _, id := range link.MatchedSourceIDs {
		matched[id] = true
	}
	for _, sourceID := range sourceOrder {
		if matched[sourceID] {
			return sourceID
		}
	}
	return ""
}

func linksForSource(links []domain.SkillLinkAssociation, sourceID string, sourceOrder []string) []domain.SkillLinkAssociation {
	out := make([]domain.SkillLinkAssociation, 0)
	for _, link := range links {
		if primarySourceID(link, sourceOrder) == sourceID {
			out = append(out, link)
		}
	}
	return out
}

func unmanagedLinks(links []domain.SkillLinkAssociation, sourceOrder []string) []domain.SkillLinkAssociation {
	out := make([]domain.SkillLinkAssociation, 0)
	for _, link := range links {
		if primarySourceID(link, sourceOrder) == "" {
			out = append(out, link)
		}
	}
	return out
}

func linkRelativePathsForSource(link domain.SkillLinkAssociation, sourceID string) []string {
	out := make([]string, 0)
	for _, relative := range link.SourceRelatives {
		if relative.SourceID == sourceID {
			out = append(out, relative.RelativePath)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func linkCorrespondsToSkill(link domain.SkillLinkAssociation, sourceID string, skill domain.SyncSkillOption) bool {
	relatives := linkRelativePathsForSource(link, sourceID)
	if relatives != nil {
		return slices.Contains(relatives, skill.RelativePath)
	}
	return link.SkillName == skill.Name
}

func initialCheckedForSource(
	skills []domain.SyncSkillOption,
	links []domain.SkillLinkAssociation,
	sourceID string,
	sourceOrder []string,
) map[string]bool {
	installedRelatives := map[string]bool{}
	installedNames := map[string]bool{}
	for _, link := range linksForSource(links, sourceID, sourceOrder) {
		if link.State != domain.LinkStateLinked {
			continue
		}
		relatives := linkRelativePathsForSource(link, sourceID)
		if relatives != nil {
			for _, relative := range relatives {
				installedRelatives[relative] = true
			}
		} else {
			installedNames[link.SkillName] = true
		}
	}
	checked := map[string]bool{}
	for _, skill := range skills {
		if !skill.Matched {
			continue
		}
		if installedRelatives[skill.RelativePath] || installedNames[skill.Name] {
			checked[skill.RelativePath] = true
		}
	}
	return checked
}

func isSectionDirty(section managedSourceSection) bool {
	return section.Loaded && !stringSetEquals(section.InitialChecked, section.Checked)
}

func sourceMissingLinks(links []domain.SkillLinkAssociation, sourceID string, sourceOrder []string) []domain.SkillLinkAssociation {
	out := make([]domain.SkillLinkAssociation, 0)
	for _, link := range linksForSource(links, sourceID, sourceOrder) {
		if link.State == domain.LinkStateSourceMissed {
			out = append(out, link)
		}
	}
	return out
}

func installedLinkForSkill(
	links []domain.SkillLinkAssociation,
	sourceID string,
	sourceOrder []string,
	skill domain.SyncSkillOption,
) *domain.SkillLinkAssociation {
	for i := range linksForSource(links, sourceID, sourceOrder) {
		link := linksForSource(links, sourceID, sourceOrder)[i]
		if linkCorrespondsToSkill(link, sourceID, skill) {
			linkCopy := link
			return &linkCopy
		}
	}
	return nil
}

func isLinkKept(section managedSourceSection, link domain.SkillLinkAssociation) bool {
	if relatives := linkRelativePathsForSource(link, section.SourceID); relatives != nil {
		for _, relative := range relatives {
			if section.Checked[relative] {
				return true
			}
		}
		return false
	}
	for _, skill := range section.Skills {
		if !skill.Matched && skill.Name == link.SkillName && section.Checked[skill.RelativePath] {
			return true
		}
	}
	return false
}

func sectionNeedsApply(section managedSourceSection, links []domain.SkillLinkAssociation, sourceOrder []string) bool {
	if !section.Loaded {
		return false
	}
	if isSectionDirty(section) {
		return true
	}
	if len(sourceMissingLinks(links, section.SourceID, sourceOrder)) > 0 {
		return true
	}
	for _, link := range linksForSource(links, section.SourceID, sourceOrder) {
		if link.State == domain.LinkStateExcluded && !isLinkKept(section, link) {
			return true
		}
	}
	return false
}

func buildSkillPathChangeInput(pathID string, sections []managedSourceSection) domain.SkillPathChangeInput {
	input := domain.SkillPathChangeInput{PathID: pathID, Sources: make([]domain.SkillPathChangeSelection, 0, len(sections))}
	for _, section := range sections {
		relativePaths := make([]string, 0)
		for _, skill := range section.Skills {
			if section.Checked[skill.RelativePath] {
				relativePaths = append(relativePaths, skill.RelativePath)
			}
		}
		input.Sources = append(input.Sources, domain.SkillPathChangeSelection{SourceID: section.SourceID, RelativePaths: relativePaths})
	}
	return input
}

func toggleChecked(checked map[string]bool, relativePath string) map[string]bool {
	next := cloneStringSet(checked)
	if next[relativePath] {
		delete(next, relativePath)
	} else {
		next[relativePath] = true
	}
	return next
}

func groupSelectionState(skills []domain.SyncSkillOption, checked map[string]bool) groupSelection {
	selected := 0
	for _, skill := range skills {
		if checked[skill.RelativePath] {
			selected++
		}
	}
	return groupSelection{
		Checked:       len(skills) > 0 && selected == len(skills),
		Indeterminate: selected > 0 && selected < len(skills),
	}
}

func toggleGroupChecked(checked map[string]bool, skills []domain.SyncSkillOption) map[string]bool {
	allChecked := groupSelectionState(skills, checked).Checked
	next := cloneStringSet(checked)
	for _, skill := range skills {
		if allChecked {
			delete(next, skill.RelativePath)
		} else {
			next[skill.RelativePath] = true
		}
	}
	return next
}

func matchesSkillQuery(skill domain.SyncSkillOption, query string) bool {
	description := ""
	if skill.Description != nil {
		description = *skill.Description
	}
	return matchesSkillFields(query, skill.Name, skill.RelativePath, description)
}

// matchesSkillFields 统一「搜索技能名、路径或描述」的字面口径：trim 后
// 小写子串匹配任一字段。
func matchesSkillFields(query string, fields ...string) bool {
	normalized := strings.ToLower(strings.TrimSpace(query))
	if normalized == "" {
		return true
	}
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), normalized) {
			return true
		}
	}
	return false
}

func matchesLinkQuery(link domain.SkillLinkAssociation, query string) bool {
	description := ""
	if link.Description != nil {
		description = *link.Description
	}
	return matchesSkillFields(query, link.SkillName, link.SourcePath, description)
}

func matchesExternalSkillQuery(skill domain.ExternalSkillView, query string) bool {
	description := ""
	if skill.Description != nil {
		description = *skill.Description
	}
	return matchesSkillFields(query, skill.Name, skill.Path, description)
}

func nextSectionToLoad(sections []managedSourceSection) *managedSourceSection {
	for i := range sections {
		section := sections[i]
		if section.Expanded && !section.Loaded && !section.Loading && section.Error == "" {
			copy := section
			return &copy
		}
	}
	return nil
}
