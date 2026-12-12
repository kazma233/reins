// source_associated.go：来源侧批量入口。来源更新/移除都以「已关联路径」为
// 作用域：只要路径里有一条链接解析后落在来源根目录下，这条路径就属于该来源
// （含 excluded / sourceMissing 的待清理项）。更新走分发计划（预演与执行见
// skill_distribution.go），移除走 RemoveSourceSync。
package workspace

import (
	"fmt"
	"sort"

	"reins/internal/support"
)

// PreviewSourceAssociatedUpdateInner：来源侧「更新已关联路径」预演，即分发
// 计划的呈现。只读来源的本地内容（git 来源读现有缓存），不 fetch / clone——
// 打开弹窗不等网络，是否拉取由前端决定。git 缓存的新鲜度随预演带回：
// missing = 还没有缓存，没有内容可预演，需先拉取；stale = 到了刷新时间。
// 冲突路径整条跳过（skipReason=conflict），别名路径跳过（skipReason=alias）。
// 计数是净变化：新增=匹配但未装，移除=已装但不再匹配，刷新=已装且仍匹配。
func PreviewSourceAssociatedUpdateInner(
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
	sourceRoot, err := resolveSourceRoot(store, source)
	if err != nil {
		return nil, err
	}

	preview := &SourceAssociatedUpdatePreview{
		Paths:    []SourceAssociatedUpdatePath{},
		Warnings: []string{},
	}
	if source.Kind == rawSourceKindGit {
		preview.CacheState, err = gitCacheFreshness(store, source)
		if err != nil {
			return nil, err
		}
		if preview.CacheState == SkillSourceCacheMissing {
			return preview, nil
		}
	}
	discovered, err := DiscoverSkillsInDirectory(sourceRoot)
	if err != nil {
		return nil, err
	}
	units, err := sourceUpdateUnits(config, sourceID, source, sourceRoot, discovered)
	if err != nil {
		return nil, err
	}
	for _, unit := range units {
		entry := SourceAssociatedUpdatePath{
			PathID:     unit.pathID,
			Dir:        support.DisplayPath(unit.dir),
			SkipReason: unit.skip,
			Conflicts:  unit.conflictViews(),
		}
		if unit.skip != SourceAssociatedSkipAlias {
			entry.AddCount, entry.RemoveCount, entry.RefreshCount = unit.tally()
		}
		if unit.warning != "" {
			preview.Warnings = append(preview.Warnings, unit.warning)
		}
		preview.Paths = append(preview.Paths, entry)
	}
	return preview, nil
}

// UpdateSourceAssociatedInner：来源侧「更新已关联路径」的执行：重算预演那
// 份分发计划再落盘，逐路径回执一次返回。只扫描本地目录（git 来源读现有
// 缓存），不 fetch / clone；没有本地缓存时报错，而不是在执行里去拉。
func UpdateSourceAssociatedInner(store *WorkspaceConfigStore, sourceID string) ([]SkillDistributionReceipt, error) {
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
	discovered, err := DiscoverSkillsInDirectory(sourceRoot)
	if err != nil {
		return nil, err
	}
	units, err := sourceUpdateUnits(config, sourceID, source, sourceRoot, discovered)
	if err != nil {
		return nil, err
	}
	return executePlan(units), nil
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
