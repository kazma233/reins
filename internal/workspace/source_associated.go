// source_associated.go：来源侧批量入口的只读预演。来源更新/移除都以「已关联
// 路径」为作用域：只要路径里有一条链接解析后落在来源根目录下，这条路径就
// 属于该来源（含 excluded / sourceMissing 的待清理项）。预演只读，执行仍走
// SyncSourceToPaths / RemoveSourceSync。
package workspace

import (
	"context"
	"fmt"
	"slices"
	"sort"

	"reins/internal/support"
)

// PreviewSourceAssociatedUpdateInner：来源侧「更新已关联路径」预演。
// 返回发现快照（sourceRoot + skills）供执行阶段逐路径复用；冲突路径整条
// 跳过（skipReason=conflict），别名路径跳过（skipReason=alias）。计数是
// 净变化：新增=匹配但未装，移除=已装但不再匹配，刷新=已装且仍匹配。
func PreviewSourceAssociatedUpdateInner(
	ctx context.Context,
	store *WorkspaceConfigStore,
	sourceID string,
) (*SourceAssociatedUpdatePreview, error) {
	config, err := store.Parse()
	if err != nil {
		return nil, err
	}
	source, err := sourceDefinitionFromConfig(config, sourceID)
	if err != nil {
		return nil, err
	}
	sourceRoot, discovered, err := discoverSourceSkillsRaw(ctx, store, source)
	if err != nil {
		return nil, err
	}
	namePatterns, pathPatterns := includePatternsOf(source)

	skills := make([]SyncSkillOption, 0, len(discovered))
	matched := make([]selectedSkill, 0, len(discovered))
	matchedNames := map[string]bool{}
	for i := range discovered {
		skill := &discovered[i]
		isMatched := matchesInclude(skill.Name, skill.RelativePath, namePatterns, pathPatterns)
		skills = append(skills, SyncSkillOption{
			Name:         skill.Name,
			RelativePath: skill.RelativePath,
			Matched:      isMatched,
			Description:  skill.Description,
		})
		if isMatched {
			matched = append(matched, selectedSkill{name: skill.Name, relativePath: skill.RelativePath})
			matchedNames[skill.Name] = true
		}
	}

	linkSources, err := buildSkillLinkSources(store, config)
	if err != nil {
		return nil, err
	}
	paths, err := managedSkillPaths(config)
	if err != nil {
		return nil, err
	}

	preview := &SourceAssociatedUpdatePreview{
		SourceRoot: support.DisplayPath(sourceRoot),
		Skills:     skills,
		Paths:      []SourceAssociatedUpdatePath{},
		Warnings:   []string{},
	}
	// 同一来源内不同相对路径的同名 skill 会竞争同一个落点。路径侧会选择
	// 阻止；来源侧自动收敛无法让用户二选一，至少要把“后者覆盖前者”说清楚。
	nameCounts := map[string]int{}
	for _, skill := range matched {
		nameCounts[skill.name]++
	}
	for _, name := range sortedKeys(nameCounts) {
		if nameCounts[name] > 1 {
			preview.Warnings = append(preview.Warnings, fmt.Sprintf(
				"来源内有 %d 个同名技能 %q，批量更新会按相对路径顺序后者覆盖前者。", nameCounts[name], name))
		}
	}
	install := newSkillInstall(sourceRoot)
	for i := range paths {
		managed := &paths[i]
		if managed.path == nil {
			continue
		}
		dir := managed.path.Dir
		links, err := scanPathSkillLinks(dir, linkSources)
		if err != nil {
			return nil, err
		}
		if !hasSourceLink(links, sourceID) {
			continue
		}

		entry := SourceAssociatedUpdatePath{
			PathID:    managed.id,
			Dir:       support.DisplayPath(dir),
			Conflicts: []SourceSyncConflict{},
		}
		if managed.skip != nil {
			entry.SkipReason = SourceAssociatedSkipAlias
			preview.Warnings = append(preview.Warnings,
				fmt.Sprintf("%s 的目录是软链接，内容由链接另一端负责，已跳过。", managed.id))
			preview.Paths = append(preview.Paths, entry)
			continue
		}

		conflicts, err := install.conflicts([]*managedPath{managed}, matched)
		if err != nil {
			return nil, err
		}
		for _, conflict := range conflicts {
			entry.Conflicts = append(entry.Conflicts, toSourceSyncConflict(conflict))
		}

		installedNames := map[string]bool{}
		for _, link := range links {
			if !slices.Contains(link.MatchedSourceIDs, sourceID) {
				continue
			}
			installedNames[link.SkillName] = true
			if matchedNames[link.SkillName] {
				entry.RefreshCount++
			} else {
				entry.RemoveCount++
			}
		}
		for name := range matchedNames {
			if !installedNames[name] {
				entry.AddCount++
			}
		}
		if len(entry.Conflicts) > 0 {
			entry.SkipReason = SourceAssociatedSkipConflict
		}
		preview.Paths = append(preview.Paths, entry)
	}
	return preview, nil
}

// PreviewSourceAssociatedRemovalInner：来源侧「从已关联路径移除」预演。
// 只列目录链接；真实目录/文件与别名路径不参与。别名路径若含该来源的链接，
// 给出 warning 而不是静默删除链接另一端的内容。
func PreviewSourceAssociatedRemovalInner(
	store *WorkspaceConfigStore,
	sourceID string,
) (*SourceAssociatedRemovalPreview, error) {
	config, err := store.Parse()
	if err != nil {
		return nil, err
	}
	source, err := sourceDefinitionFromConfig(config, sourceID)
	if err != nil {
		return nil, err
	}
	sourceRoot, err := resolveSourceRoot(store, source)
	if err != nil {
		return nil, err
	}
	paths, err := managedSkillPaths(config)
	if err != nil {
		return nil, err
	}

	preview := &SourceAssociatedRemovalPreview{
		Paths:    []SourceAssociatedRemovalPath{},
		Warnings: []string{},
	}
	install := newSkillInstall(sourceRoot)
	for i := range paths {
		managed := &paths[i]
		if managed.path == nil {
			continue
		}
		links, err := enumerateLinks(managed.path.Dir)
		if err != nil {
			return nil, err
		}
		items := make([]SkillSyncItem, 0)
		for _, link := range links {
			if !install.linksIntoSource(link.resolved) {
				continue
			}
			items = append(items, removedItem(managed.id, link.destination, link.resolved).ToSyncItem())
		}
		if len(items) == 0 {
			continue
		}
		if managed.skip != nil {
			preview.Warnings = append(preview.Warnings,
				fmt.Sprintf("%s 的目录是软链接，内容由链接另一端负责，已跳过。", managed.id))
			continue
		}
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].SkillName != items[j].SkillName {
				return items[i].SkillName < items[j].SkillName
			}
			return items[i].DestinationPath < items[j].DestinationPath
		})
		preview.Paths = append(preview.Paths, SourceAssociatedRemovalPath{
			PathID: managed.id,
			Dir:    support.DisplayPath(managed.path.Dir),
			Links:  items,
		})
	}
	return preview, nil
}

func hasSourceLink(links []SkillLinkAssociation, sourceID string) bool {
	for i := range links {
		if slices.Contains(links[i].MatchedSourceIDs, sourceID) {
			return true
		}
	}
	return false
}
