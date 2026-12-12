import {
  SkillLinkState,
  type SkillLinkAssociation,
  type SkillPathChangeInput,
  type SkillSourceConfigView,
  type SyncSkillOption,
} from "./types";

export type ManagedSourceSection = {
  sourceId: string;
  source: SkillSourceConfigView;
  loaded: boolean;
  loading: boolean;
  expanded: boolean;
  error: string | null;
  skills: SyncSkillOption[];
  initialChecked: Set<string>;
  checked: Set<string>;
};

// 一条链接可能同时匹配多个来源根（来源目录重叠）。展示层只把它算给顺序
// 最靠前的来源，避免同一批物理链接在两个区块里重复出现；归属判定本身仍
// 由后端的 matchedSourceIds 负责，这里只决定「显示在哪儿」。
export function primarySourceId(
  link: SkillLinkAssociation,
  sourceOrder: readonly string[],
): string | null {
  const matched = link.matchedSourceIds ?? [];
  for (const sourceId of sourceOrder) {
    if (matched.includes(sourceId)) return sourceId;
  }
  return null;
}

export function linksForSource(
  links: readonly SkillLinkAssociation[],
  sourceId: string,
  sourceOrder: readonly string[],
): SkillLinkAssociation[] {
  return links.filter((link) => primarySourceId(link, sourceOrder) === sourceId);
}

export function unmanagedLinks(
  links: readonly SkillLinkAssociation[],
  sourceOrder: readonly string[],
): SkillLinkAssociation[] {
  return links.filter((link) => primarySourceId(link, sourceOrder) === null);
}

// 默认勾选 = 已装且仍匹配。已装但被 patterns 排除的链接不勾选，应用该
// 来源时会移除；sourceMissing 不在 skills 列表里，另行展示。
export function initialCheckedForSource(
  skills: readonly SyncSkillOption[],
  links: readonly SkillLinkAssociation[],
  sourceId: string,
  sourceOrder: readonly string[],
): Set<string> {
  const sourceLinks = linksForSource(links, sourceId, sourceOrder).filter(
    (link) => link.state === SkillLinkState.LinkStateLinked,
  );
  // 优先按来源内相对路径匹配：同一来源可以有不同路径下的同名技能，只按
  // 名称匹配会把两条都勾上，随后被同名冲突误拦。
  const installedRelatives = new Set<string>();
  const installedNames = new Set<string>();
  for (const link of sourceLinks) {
    const relatives = (link.sourceRelatives ?? []).filter((relative) => relative.sourceId === sourceId);
    if (relatives.length > 0) {
      for (const relative of relatives) installedRelatives.add(relative.relativePath);
    } else {
      installedNames.add(link.skillName);
    }
  }
  const checked = new Set<string>();
  for (const skill of skills) {
    if (!skill.matched) continue;
    if (installedRelatives.has(skill.relativePath) || installedNames.has(skill.name)) {
      checked.add(skill.relativePath);
    }
  }
  return checked;
}

export function setEquals(left: ReadonlySet<string>, right: ReadonlySet<string>): boolean {
  if (left.size !== right.size) return false;
  for (const value of left) {
    if (!right.has(value)) return false;
  }
  return true;
}

export function isSectionDirty(section: ManagedSourceSection): boolean {
  return section.loaded && !setEquals(section.initialChecked, section.checked);
}

// 路径侧分发计划的入参：每个来源带它在区块里勾选的相对路径（期望集合）。
// 计划本身由后端算，预演与执行收同一份输入。
export function buildSkillPathChangeInput(
  pathId: string,
  sections: readonly ManagedSourceSection[],
): SkillPathChangeInput {
  return {
    pathId,
    sources: sections.map((section) => ({
      sourceId: section.sourceId,
      relativePaths: section.skills
        .filter((skill) => section.checked.has(skill.relativePath))
        .map((skill) => skill.relativePath),
    })),
  };
}

export function toggleChecked(checked: ReadonlySet<string>, relativePath: string): Set<string> {
  const next = new Set(checked);
  if (next.has(relativePath)) next.delete(relativePath);
  else next.add(relativePath);
  return next;
}

// 勾选状态按「当前可见的一组技能」算：搜索过滤后全选框只覆盖看得见的行，
// 避免勾上列表里没有的技能。
export type GroupSelection = {
  checked: boolean;
  indeterminate: boolean;
};

export function groupSelectionState(
  skills: readonly SyncSkillOption[],
  checked: ReadonlySet<string>,
): GroupSelection {
  let selected = 0;
  for (const skill of skills) {
    if (checked.has(skill.relativePath)) selected += 1;
  }
  return {
    checked: skills.length > 0 && selected === skills.length,
    indeterminate: selected > 0 && selected < skills.length,
  };
}

// 全选框的点击语义：已全选则取消这一组，否则把这一组补齐；不触碰组外
// 的勾选（匹配与未匹配各有自己的全选框）。
export function toggleGroupChecked(
  checked: ReadonlySet<string>,
  skills: readonly SyncSkillOption[],
): Set<string> {
  const allChecked = groupSelectionState(skills, checked).checked;
  const next = new Set(checked);
  for (const skill of skills) {
    if (allChecked) next.delete(skill.relativePath);
    else next.add(skill.relativePath);
  }
  return next;
}

export function matchesSkillQuery(skill: SyncSkillOption, query: string): boolean {
  const normalized = query.trim().toLocaleLowerCase();
  if (!normalized) return true;
  return (
    skill.name.toLocaleLowerCase().includes(normalized) ||
    skill.relativePath.toLocaleLowerCase().includes(normalized) ||
    (skill.description ?? "").toLocaleLowerCase().includes(normalized)
  );
}

// 展开了却还没读到技能的来源里，排在最前面的那个接着加载：展开即读取，但同一
// 时刻只允许一个在途拉取。读取失败的来源不自动重试，留给用户点「重试」。
export function nextSectionToLoad(
  sections: readonly ManagedSourceSection[],
): ManagedSourceSection | null {
  return (
    sections.find(
      (section) => section.expanded && !section.loaded && !section.loading && section.error === null,
    ) ?? null
  );
}
