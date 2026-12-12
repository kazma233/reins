// skill_distribution.go：技能分发的分发计划——「预演 → 确认 → 执行 → 回执」
// 的唯一计算。一个单元 = 一条技能路径 × 一个技能源收敛到一个技能集合；来源
// 更新与路径侧「管理技能」各自拼出单元列表，预演呈现单元的预判结果，执行照
// 同一份单元列表落盘。计划不保存、不经前端回填：执行命令收到入参后重新算
// 一遍，只扫描本地目录、不拉取（决策记录 2026-12-12-skill-distribution-plan.md）。
package workspace

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"reins/internal/support"
)

// planUnit：分发计划的一个单元：把一个技能源的一个技能集合收敛到一条技能
// 路径上。
type planUnit struct {
	pathID   string
	dir      string
	sourceID string
	// install / desired / path：可执行的单元才有。
	install *skillInstall
	desired []selectedSkill
	path    *managedPath
	// installed：这条路径上现存、指进本来源的链接。
	installed []enumeratedLink
	// conflicts：落点上挡住收敛的东西。
	conflicts []installConflict
	// overwrite：执行时覆盖 conflicts（路径侧用户确认过）。
	overwrite bool
	// skip：非零值 = 按规则不执行（来源更新的冲突与别名路径）。
	skip SourceAssociatedSkipReason
	// warning：随 skip 带给预演的提示（别名的「已跳过」说明）。
	warning string
}

// tally：单元的净变化计数：新增 = 想装而未装，刷新 = 已装且仍要，净移除 =
// 已装而不再要。比较按落点名，与执行回执同一口径（applied = 新增 + 刷新，
// removed = 净移除 + 刷新）。
func (u *planUnit) tally() (add int, remove int, refresh int) {
	desired := map[string]bool{}
	for _, skill := range u.desired {
		desired[skill.name] = true
	}
	installed := map[string]bool{}
	for _, link := range u.installed {
		installed[skillDirName(link.destination)] = true
	}
	for name := range desired {
		if installed[name] {
			refresh++
		} else {
			add++
		}
	}
	for name := range installed {
		if !desired[name] {
			remove++
		}
	}
	return add, remove, refresh
}

func (u *planUnit) conflictViews() []SourceSyncConflict {
	conflicts := make([]SourceSyncConflict, 0, len(u.conflicts))
	for _, conflict := range u.conflicts {
		conflicts = append(conflicts, toSourceSyncConflict(conflict))
	}
	return conflicts
}

// sourceUpdateUnits：来源更新的分发计划：每条已关联路径一个单元，期望集合
// 都是来源扫描出的 matched 集合。冲突与别名路径留在计划里但标 skip：预演要
// 把它们呈现出来，执行照 skip 回执、不落盘。
func sourceUpdateUnits(
	config *ResolvedManagerConfig,
	sourceID string,
	source *ResolvedSkillSourceDefinition,
	sourceRoot string,
	discovered []DiscoveredSkill,
) ([]*planUnit, error) {
	if err := assertSourceContent(sourceRoot); err != nil {
		return nil, err
	}
	namePatterns, pathPatterns := includePatternsOf(source)
	desired := make([]selectedSkill, 0, len(discovered))
	for _, skill := range discovered {
		if matchesInclude(skill.Name, skill.RelativePath, namePatterns, pathPatterns) {
			desired = append(desired, selectedSkill{name: skill.Name, relativePath: skill.RelativePath})
		}
	}
	paths, err := managedSkillPaths(config)
	if err != nil {
		return nil, err
	}
	install := newSkillInstall(sourceRoot)
	units := make([]*planUnit, 0, len(paths))
	for i := range paths {
		managed := &paths[i]
		if managed.path == nil {
			continue
		}
		links, err := enumerateLinks(managed.path.Dir)
		if err != nil {
			return nil, err
		}
		installed := linksIntoSource(install, links)
		if len(installed) == 0 {
			continue
		}
		unit := &planUnit{pathID: managed.id, dir: managed.path.Dir, sourceID: sourceID}
		units = append(units, unit)
		if managed.skip != nil {
			unit.skip = SourceAssociatedSkipAlias
			// 措辞取自寻址层那一份 skip 说明，不在这里再拼一句。
			_, notes := participatingPaths([]managedPath{*managed}, nil)
			unit.warning = strings.Join(notes, " ")
			continue
		}
		unit.install, unit.path, unit.desired, unit.installed = install, managed, desired, installed
		unit.conflicts, err = install.conflicts([]*managedPath{managed}, desired)
		if err != nil {
			return nil, err
		}
		if len(unit.conflicts) > 0 {
			unit.skip = SourceAssociatedSkipConflict
		}
	}
	if err := competingSkillNames(units); err != nil {
		return nil, err
	}
	return units, nil
}

func linksIntoSource(install *skillInstall, links []enumeratedLink) []enumeratedLink {
	installed := make([]enumeratedLink, 0, len(links))
	for _, link := range links {
		if install.linksIntoSource(link.resolved) {
			installed = append(installed, link)
		}
	}
	return installed
}

// assertSourceContent：来源的本地内容必须可读。扫描对读不到的根目录会静默
// 返回空集合，计划就会把已装链接全判成净移除，必须在这里挡住。
func assertSourceContent(sourceRoot string) error {
	metadata, err := os.Stat(sourceRoot)
	if err != nil {
		return fmt.Errorf("读取来源的本地内容失败：%s：%w", support.DisplayPath(sourceRoot), err)
	}
	if !metadata.IsDir() {
		return fmt.Errorf("来源的本地内容不是目录：%s", support.DisplayPath(sourceRoot))
	}
	return nil
}

// competingSkillNames：计划校验：同一条技能路径上不能有两个技能竞争同一个
// 落点（技能名大小写不敏感，含同来源不同相对路径的同名）。竞争的单元会
// 互相覆盖，后装的赢，结果取决于顺序——整份计划拒绝。
func competingSkillNames(units []*planUnit) error {
	type contender struct {
		name    string
		sources []string
	}
	seen := map[string]*contender{}
	competing := []*contender{}
	for _, unit := range units {
		for _, skill := range unit.desired {
			key := unit.pathID + "\x00" + strings.ToLower(skill.name)
			first, ok := seen[key]
			if !ok {
				seen[key] = &contender{name: skill.name, sources: []string{unit.sourceID}}
				continue
			}
			if !slices.Contains(competing, first) {
				competing = append(competing, first)
			}
			if !slices.Contains(first.sources, unit.sourceID) {
				first.sources = append(first.sources, unit.sourceID)
			}
		}
	}
	if len(competing) == 0 {
		return nil
	}
	parts := make([]string, 0, len(competing))
	for _, item := range competing {
		parts = append(parts, fmt.Sprintf("%s（%s）", item.name, strings.Join(item.sources, "、")))
	}
	return fmt.Errorf("同名技能冲突：%s", strings.Join(parts, "、"))
}

// ---------------------------------------------------------------------------
// 路径侧「管理技能」
// ---------------------------------------------------------------------------

// pathChangeUnits：路径侧的分发计划：同一条技能路径上，每个改动来源一个
// 单元，期望集合是用户在该来源区块勾选的相对路径。输入有任何一处不成立
// （路径不可用、来源不可读、相对路径越界或已不存在、来源重复、同名竞争）
// 都整份拒绝：计划成不成立要在落盘之前知道。
func pathChangeUnits(store *WorkspaceConfigStore, input SkillPathChangeInput) ([]*planUnit, error) {
	config, err := store.Parse()
	if err != nil {
		return nil, err
	}
	resolved, err := resolveIDs(config, []string{input.PathID})
	if err != nil {
		return nil, err
	}
	managed := &resolved[0]
	if managed.skip != nil {
		if *managed.skip == SkipMissing {
			return nil, pathUnavailable(input.PathID)
		}
		return nil, fmt.Errorf("技能路径 %s 的目录是软链接，内容由链接另一端负责，不能在这里应用更改。", input.PathID)
	}
	links, err := enumerateLinks(managed.dir())
	if err != nil {
		return nil, err
	}

	units := make([]*planUnit, 0, len(input.Sources))
	seen := map[string]bool{}
	for _, selection := range input.Sources {
		// 同一来源出现两次时，后一个单元会把前一个刚装好的链接当成「不再要」
		// 清掉，两条回执却都报成功。
		if seen[selection.SourceID] {
			return nil, fmt.Errorf("来源重复：%s", selection.SourceID)
		}
		seen[selection.SourceID] = true
		source, err := sourceDefinitionFromConfig(config, selection.SourceID)
		if err != nil {
			return nil, err
		}
		sourceRoot, err := resolveSourceRoot(store, source)
		if err != nil {
			return nil, err
		}
		if err := assertSourceContent(sourceRoot); err != nil {
			return nil, err
		}
		install := newSkillInstall(sourceRoot)
		desired := make([]selectedSkill, 0, len(selection.RelativePaths))
		for _, relativePath := range selection.RelativePaths {
			// 相对路径来自客户端：越界与不存在由安装面的 sourceDir 判定。
			sourceDir, err := install.sourceDir(relativePath)
			if err != nil {
				return nil, err
			}
			desired = append(desired, selectedSkill{name: skillDirName(sourceDir), relativePath: relativePath})
		}
		unit := &planUnit{
			pathID:    managed.id,
			dir:       managed.dir(),
			sourceID:  selection.SourceID,
			install:   install,
			desired:   desired,
			path:      managed,
			installed: linksIntoSource(install, links),
		}
		unit.conflicts, err = install.conflicts([]*managedPath{managed}, desired)
		if err != nil {
			return nil, err
		}
		units = append(units, unit)
	}
	if err := competingSkillNames(units); err != nil {
		return nil, err
	}
	return units, nil
}

// PreviewSkillPathChangesInner：路径侧预演，即分发计划的呈现：逐来源给出
// 冲突与净变化计数，供前端一次性聚合确认。只读本地内容，不拉取。
func PreviewSkillPathChangesInner(
	store *WorkspaceConfigStore,
	input SkillPathChangeInput,
) (*SkillPathChangePreview, error) {
	units, err := pathChangeUnits(store, input)
	if err != nil {
		return nil, err
	}
	preview := &SkillPathChangePreview{Sources: []SkillPathChangeSource{}}
	for _, unit := range units {
		add, remove, refresh := unit.tally()
		preview.Sources = append(preview.Sources, SkillPathChangeSource{
			SourceID:     unit.sourceID,
			Conflicts:    unit.conflictViews(),
			AddCount:     add,
			RemoveCount:  remove,
			RefreshCount: refresh,
		})
	}
	return preview, nil
}

// ApplySkillPathChangesInner：路径侧执行：重算预演那份分发计划再落盘，逐
// 来源回执一次返回。overwriteSourceIDs 是用户在聚合确认里同意覆盖的来源；
// 有冲突而没有确认覆盖的来源整段不落盘，按失败回执。
func ApplySkillPathChangesInner(
	store *WorkspaceConfigStore,
	input SkillPathChangeInput,
	overwriteSourceIDs []string,
) ([]SkillDistributionReceipt, error) {
	units, err := pathChangeUnits(store, input)
	if err != nil {
		return nil, err
	}
	for _, unit := range units {
		unit.overwrite = slices.Contains(overwriteSourceIDs, unit.sourceID)
	}
	return executePlan(units), nil
}

// ---------------------------------------------------------------------------
// 执行
// ---------------------------------------------------------------------------

// convergePath：收敛原语：先清掉这条路径上指进本来源的全部链接，再按期望
// 集合装回。不碰这个来源之外的链接。
func convergePath(unit *planUnit) ([]installItem, []installItem, error) {
	targets := []*managedPath{unit.path}
	removed, err := unit.install.removeInstalled(targets)
	if err != nil {
		return nil, nil, err
	}
	applied, err := unit.install.apply(targets, unit.desired)
	if err != nil {
		return nil, nil, err
	}
	return removed, applied, nil
}

// convergeSkillPath：单元落盘的唯一出口。包级变量只为测试注入单条路径的
// 落盘失败——权限、占用这类失败无法跨平台稳定复现。
var convergeSkillPath = convergePath

// executePlan：照计划落盘，逐单元回执，失败的单元不中断其余单元。跳过的
// 单元原样回执；有冲突而未确认覆盖的单元不落盘，按失败回执。
func executePlan(units []*planUnit) []SkillDistributionReceipt {
	receipts := make([]SkillDistributionReceipt, 0, len(units))
	for _, unit := range units {
		receipt := SkillDistributionReceipt{
			PathID:     unit.pathID,
			SourceID:   unit.sourceID,
			SkipReason: unit.skip,
			Conflicts:  unit.conflictViews(),
			Removed:    []SkillSyncItem{},
			Applied:    []SkillSyncItem{},
		}
		switch {
		case unit.skip != "":
			receipt.Status = SkillDistributionSkipped
			receipt.Reason = unit.warning
			if unit.skip == SourceAssociatedSkipConflict {
				receipt.Reason = "落点已有其它内容，未更新。"
			}
		case len(unit.conflicts) > 0 && !unit.overwrite:
			receipt.Status = SkillDistributionFailed
			receipt.Reason = "落点已有其它内容，未覆盖。"
		default:
			removed, applied, err := convergeSkillPath(unit)
			if err != nil {
				receipt.Status = SkillDistributionFailed
				receipt.Reason = err.Error()
				break
			}
			receipt.Status = SkillDistributionApplied
			for _, item := range removed {
				receipt.Removed = append(receipt.Removed, item.ToSyncItem())
			}
			for _, item := range applied {
				receipt.Applied = append(receipt.Applied, item.ToSyncItem())
			}
		}
		receipts = append(receipts, receipt)
	}
	return receipts
}
