import {
  SkillLinkState,
  type SkillLinkAssociation,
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
  sourceRoot: string;
  skills: SyncSkillOption[];
  initialChecked: Set<string>;
  checked: Set<string>;
};

export type DuplicateSkillName = {
  name: string;
  entries: Array<{ sourceId: string; sourceLabel: string }>;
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

// 跨来源同名（含同来源内不同相对路径同名）会竞争同一个落点。按目标文件
// 系统口径做大小写不敏感判重，阻止提交。
export function collectDuplicateSkillNames(
  sections: readonly ManagedSourceSection[],
): DuplicateSkillName[] {
  const byName = new Map<string, DuplicateSkillName>();
  for (const section of sections) {
    if (!section.loaded) continue;
    for (const skill of section.skills) {
      if (!section.checked.has(skill.relativePath)) continue;
      const key = skill.name.toLocaleLowerCase();
      const existing = byName.get(key);
      if (existing) {
        if (!existing.entries.some((entry) => entry.sourceId === section.sourceId)) {
          existing.entries.push({
            sourceId: section.sourceId,
            sourceLabel: section.source.label,
          });
        }
        continue;
      }
      byName.set(key, {
        name: skill.name,
        entries: [{ sourceId: section.sourceId, sourceLabel: section.source.label }],
      });
    }
  }
  // 同来源内两个相对路径同名时，entries 只有一条，但 checked 里确实有两个
  // 落点；单独补一张计数表，避免漏报。
  const counts = new Map<string, number>();
  for (const section of sections) {
    if (!section.loaded) continue;
    for (const skill of section.skills) {
      if (!section.checked.has(skill.relativePath)) continue;
      const key = skill.name.toLocaleLowerCase();
      counts.set(key, (counts.get(key) ?? 0) + 1);
    }
  }
  return Array.from(byName.values()).filter((entry) => {
    const key = entry.name.toLocaleLowerCase();
    return (counts.get(key) ?? 0) > 1;
  });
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
