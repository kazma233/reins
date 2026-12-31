// skill_paths.go：路径侧（target-first）读模型与单条移除。技能路径是管理
// 对象：卡片摘要回答「装了多少」，内容弹窗回答「具体是什么」，单条移除只
// 动这一条（链接或外部技能目录）。别名路径的内容归链接另一端，所有写操作
// 在这里统一拒绝。
package workspace

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"reins/internal/support"
)

// workspaceSkillScan：技能路径单次盘面扫描的产物（决策记录
// 2026-12-25-workspace-state-single-scan）：逐路径卡片摘要与来源 → 已关联
// 路径数出自同一次链接枚举，GetWorkspaceState 的所有消费方都从这份结果取，
// 不再有第二条扫盘路径。
type workspaceSkillScan struct {
	overviews    []SkillPathOverview
	sourceCounts map[string]*int
}

// buildWorkspaceSkillScan：链接归类复用同步扫描的同一份状态机；外部技能只
// 数直接子目录里自身含 SKILL.md 的真实目录。
func buildWorkspaceSkillScan(store *WorkspaceConfigStore, config *ResolvedManagerConfig) (*workspaceSkillScan, error) {
	sources, err := buildSkillLinkSources(store, config)
	if err != nil {
		return nil, err
	}
	options, err := scanSkillPathOptions(config, sources)
	if err != nil {
		return nil, err
	}

	overviews := make([]SkillPathOverview, 0, len(options))
	for i := range options {
		option := &options[i]
		path := config.SkillPaths[option.ID]
		overview := SkillPathOverview{
			ID:            option.ID,
			Name:          option.Name,
			Dir:           option.Dir,
			DirExists:     path != nil && pathExistsFollow(path.Dir),
			LinkedPathID:  option.LinkedPathID,
			DirLinkTarget: option.DirLinkTarget,
		}
		// 别名路径的内容属于链接另一端，不重复计数；卡片只用归属字段。
		if option.DirLinkTarget == nil {
			for _, link := range option.Links {
				switch link.State {
				case LinkStateLinked:
					overview.InstalledCount++
				case LinkStateExcluded, LinkStateSourceMissed:
					overview.PendingCleanupCount++
				default:
					overview.ExternalCount++
				}
			}
			if path != nil {
				external, err := externalSkillsInDirectory(path.Dir)
				if err != nil {
					return nil, err
				}
				overview.ExternalCount += len(external)
			}
		}
		overviews = append(overviews, overview)
	}

	// 来源 → 已关联路径数：≥1 条链接归属该来源的受管路径数，与来源更新
	// 预演的「已关联」同口径——别名路径不参与分发，也不计入（scanSkillPathOptions
	// 已跳过别名目录的链接归类，别名与它的所有者不会各计一次）。
	// 任一路径读不出来就整体放弃（返回错误，调用方按未知计数处理），不让
	// workspace state 失败，也不用残缺计数误导禁用。
	totals := make(map[string]int, len(config.SkillSources))
	for _, option := range options {
		// 同一来源在同一路径里有多条链接也只计一次路径。
		seenPerSource := make(map[string]bool)
		for _, association := range option.Links {
			for _, sourceID := range association.MatchedSourceIDs {
				if seenPerSource[sourceID] {
					continue
				}
				seenPerSource[sourceID] = true
				totals[sourceID]++
			}
		}
	}
	counts := make(map[string]*int, len(totals))
	for sourceID, count := range totals {
		value := count
		counts[sourceID] = &value
	}
	return &workspaceSkillScan{overviews: overviews, sourceCounts: counts}, nil
}

// BuildSkillPathContent：单条技能路径的完整内容（管理弹窗）。别名路径也
// 返回内容只读展示；是否允许写由界面按 dirLinkTarget 判定，域入口写命令会
// 再次拒绝。
func BuildSkillPathContent(store *WorkspaceConfigStore, pathID string) (*SkillPathContent, error) {
	config, err := store.Parse()
	if err != nil {
		return nil, err
	}
	path := config.skillPathByName(pathID)
	if path == nil {
		return nil, pathUnavailable(pathID)
	}
	sources, err := buildSkillLinkSources(store, config)
	if err != nil {
		return nil, err
	}

	content := &SkillPathContent{
		ID:             path.ID,
		Name:           path.Name,
		Dir:            support.DisplayPath(path.Dir),
		DirExists:      pathExistsFollow(path.Dir),
		Links:          []SkillLinkAssociation{},
		ExternalSkills: []ExternalSkillView{},
	}

	entries, err := config.skillDirLinks()
	if err != nil {
		return nil, err
	}
	for i := range entries {
		if entries[i].name != pathID {
			continue
		}
		if entries[i].link.IsLink {
			target := support.DisplayPath(entries[i].link.LinkTarget)
			content.DirLinkTarget = &target
			if entries[i].link.HasLinkedPath {
				owner := entries[i].link.LinkedPathID
				content.LinkedPathID = &owner
			}
		}
		break
	}

	links, err := scanPathSkillLinks(path.Dir, sources)
	if err != nil {
		return nil, err
	}
	content.Links = links

	external, err := externalSkillsInDirectory(path.Dir)
	if err != nil {
		return nil, err
	}
	content.ExternalSkills = external
	return content, nil
}

// RemoveSkillPathEntryInner：移除技能路径的一条直接子项。link 只删链接本身；
// externalSkill 只删含 SKILL.md 的真实目录。别名路径统一拒绝——穿链接删除
// 会让「在 A 里操作、实际删了 B 的内容」变成静默事实。
func RemoveSkillPathEntryInner(
	store *WorkspaceConfigStore,
	pathName string,
	entryName string,
	kind SkillPathEntryKind,
) (*SkillSyncItem, error) {
	config, err := store.Parse()
	if err != nil {
		return nil, err
	}
	path := config.skillPathByName(pathName)
	if path == nil {
		return nil, pathUnavailable(pathName)
	}
	linked, err := readSkillDirLink(path.Dir)
	if err != nil {
		return nil, err
	}
	if linked != nil {
		return nil, fmt.Errorf("技能路径 %s 的目录是软链接，内容由链接另一端负责，不能在这里移除条目。", pathName)
	}

	name := strings.TrimSpace(entryName)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return nil, fmt.Errorf("条目名不合法：%s", entryName)
	}
	destination := joinPath(path.Dir, name)

	switch kind {
	case SkillPathEntryLink:
		// 链接分支复用单条链接卸载那一份归属校验，不在删除入口另写一套：只删
		// 该技能路径目录里的链接，真实目录/文件一律拒绝。
		return RemovePathSkillLinkInner(store, pathName, destination)
	case SkillPathEntryExternalSkill:
		return removeExternalSkillEntry(config, pathName, name, destination)
	default:
		return nil, fmt.Errorf("未知条目类型：%s", kind)
	}
}

// removeExternalSkillEntry：删除真实技能目录。护栏：真实目录、含 SKILL.md、
// 不是另一条已登记技能路径的目录；不递归识别分类目录（分类目录自身没有
// SKILL.md 时在前面的判定就被拒绝）。
func removeExternalSkillEntry(
	config *ResolvedManagerConfig,
	pathName string,
	entryName string,
	destination string,
) (*SkillSyncItem, error) {
	info, err := os.Lstat(destination)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("技能路径条目不存在：%s", support.DisplayPath(destination))
		}
		return nil, fmt.Errorf("读取技能路径条目失败：%s：%v", support.DisplayPath(destination), err)
	}
	linked, err := readDirectoryLinkTarget(destination)
	if err != nil {
		return nil, err
	}
	if linked != nil || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("目标不是真实技能目录，请使用链接移除：%s", support.DisplayPath(destination))
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("目标不是目录：%s", support.DisplayPath(destination))
	}
	if !fileExists(joinPath(destination, "SKILL.md")) {
		return nil, fmt.Errorf("目标不是技能目录（缺少 SKILL.md）：%s", support.DisplayPath(destination))
	}
	targetDir := normalizeOwnDir(destination)
	for _, otherName := range sortedKeys(config.SkillPaths) {
		if otherName == pathName {
			continue
		}
		otherDir := normalizeOwnDir(config.SkillPaths[otherName].Dir)
		if otherDir == targetDir {
			return nil, fmt.Errorf("目标目录同时是技能路径 %s 的目录，拒绝删除。", otherName)
		}
		// 嵌套条目：删除父目录会连带删掉另一条技能路径（或把另一条路径
		// 的内容从本路径里删掉），两种方向都拒绝。
		if _, otherUnderTarget := stripPathPrefix(otherDir, targetDir); otherUnderTarget {
			return nil, fmt.Errorf("目标目录包含技能路径 %s 的目录，拒绝删除。", otherName)
		}
		if _, targetUnderOther := stripPathPrefix(targetDir, otherDir); targetUnderOther {
			return nil, fmt.Errorf("目标目录位于技能路径 %s 内，拒绝删除。", otherName)
		}
	}

	if err := os.RemoveAll(destination); err != nil {
		return nil, fmt.Errorf("删除外部技能目录失败：%s：%v", support.DisplayPath(destination), err)
	}
	detail := "外部技能目录已删除。"
	return &SkillSyncItem{
		SkillName:       entryName,
		PathID:          pathName,
		SourcePath:      support.DisplayPath(destination),
		DestinationPath: support.DisplayPath(destination),
		Action:          "remove",
		Detail:          detail,
	}, nil
}

// externalSkillsInDirectory：技能路径直接子项里的真实技能目录（非链接）。
// 只认自身含 SKILL.md 的目录；不递归，不把分类目录当成一个技能。
func externalSkillsInDirectory(skillDir string) ([]ExternalSkillView, error) {
	entries, err := os.ReadDir(skillDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []ExternalSkillView{}, nil
		}
		return nil, fmt.Errorf("读取技能路径目录失败：%s", support.DisplayPath(skillDir))
	}

	skills := make([]ExternalSkillView, 0)
	for _, entry := range entries {
		path := joinPath(skillDir, entry.Name())
		linked, err := readDirectoryLinkTarget(path)
		if err != nil {
			return nil, err
		}
		if linked != nil {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("读取技能路径条目失败：%s：%v", support.DisplayPath(path), err)
		}
		if !info.IsDir() {
			continue
		}
		skillFile := joinPath(path, "SKILL.md")
		if !fileExists(skillFile) {
			continue
		}
		skills = append(skills, ExternalSkillView{
			Name:        entry.Name(),
			Path:        support.DisplayPath(path),
			Description: skillDescriptionOf(skillFile),
		})
	}
	sort.SliceStable(skills, func(i, j int) bool {
		return skills[i].Name < skills[j].Name
	})
	return skills, nil
}
