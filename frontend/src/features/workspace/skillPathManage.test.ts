import { describe, expect, it } from "vitest";
import { SkillLinkState, type SkillLinkAssociation, type SkillSourceConfigView, type SyncSkillOption } from "./types";
import {
  buildSkillPathChangeInput,
  groupSelectionState,
  initialCheckedForSource,
  installedLinkForSkill,
  isLinkKept,
  isSectionDirty,
  linkCorrespondsToSkill,
  linkRelativePathsForSource,
  linksForSource,
  matchesSkillQuery,
  nextSectionToLoad,
  primarySourceId,
  sectionNeedsApply,
  toggleChecked,
  toggleGroupChecked,
  unmanagedLinks,
  type ManagedSourceSection,
} from "./skillPathManage";

function makeSource(id: string, label = id): SkillSourceConfigView {
  return {
    type: "local",
    id,
    rootPath: `/sources/${id}`,
    includeNamePatterns: [],
    includePathPatterns: [],
    label,
  };
}

function makeSkill(name: string, matched = true): SyncSkillOption {
  return { name, relativePath: name, matched };
}

function makeLink(
  skillName: string,
  state: SkillLinkAssociation["state"],
  matchedSourceIds: string[] = [],
): SkillLinkAssociation {
  return {
    skillName,
    destinationPath: `/path/${skillName}`,
    sourcePath: `/source/${skillName}`,
    matchedSourceIds,
    sourceRelatives: [],
    state,
  };
}

function makeSection(
  sourceId: string,
  skills: SyncSkillOption[],
  checked: string[],
  initialChecked: string[] = checked,
): ManagedSourceSection {
  return {
    sourceId,
    source: makeSource(sourceId),
    loaded: true,
    loading: false,
    expanded: true,
    error: null,
    skills,
    initialChecked: new Set(initialChecked),
    checked: new Set(checked),
  };
}

describe("skill path management selection", () => {
  it("assigns a link to the first matching source in source order", () => {
    const link = makeLink("alpha", SkillLinkState.LinkStateLinked, ["outer", "inner"]);
    expect(primarySourceId(link, ["inner", "outer"])).toBe("inner");
    expect(primarySourceId(link, ["other"])).toBeNull();
    expect(linksForSource([link], "outer", ["inner", "outer"])).toEqual([]);
    expect(unmanagedLinks([makeLink("beta", SkillLinkState.LinkStateUnmanaged)], [])).toHaveLength(1);
  });

  it("defaults to installed and still matched skills only", () => {
    const skills = [makeSkill("linked"), makeSkill("excluded", false), makeSkill("new")];
    const links = [
      makeLink("linked", SkillLinkState.LinkStateLinked, ["src"]),
      makeLink("excluded", SkillLinkState.LinkStateExcluded, ["src"]),
    ];
    expect(initialCheckedForSource(skills, links, "src", ["src"])).toEqual(new Set(["linked"]));
  });

  it("matches installed same-name skills by relative path", () => {
    const skills: SyncSkillOption[] = [
      { name: "same", relativePath: "a/same", matched: true },
      { name: "same", relativePath: "b/same", matched: true },
    ];
    const installed = {
      ...makeLink("same", SkillLinkState.LinkStateLinked, ["src"]),
      sourceRelatives: [{ sourceId: "src", relativePath: "a/same" }],
    };
    expect(initialCheckedForSource(skills, [installed], "src", ["src"])).toEqual(new Set(["a/same"]));
  });

  it("detects dirty sections and toggles without mutating the input set", () => {
    const section = makeSection("src", [makeSkill("alpha"), makeSkill("beta")], ["alpha"]);
    expect(isSectionDirty(section)).toBe(false);
    const checked = toggleChecked(section.checked, "beta");
    section.checked = checked;
    expect(isSectionDirty(section)).toBe(true);
    expect(section.initialChecked.has("beta")).toBe(false);
  });

  it("builds the distribution plan input from the checked relative paths", () => {
    const sections = [
      makeSection("a", [makeSkill("alpha"), makeSkill("beta")], ["beta"]),
      makeSection("b", [makeSkill("gamma")], []),
    ];
    expect(buildSkillPathChangeInput("codex", sections)).toEqual({
      pathId: "codex",
      sources: [
        { sourceId: "a", relativePaths: ["beta"] },
        // 一个都不勾也是一条单元：该来源收敛到空集合，应用即移除它的链接。
        { sourceId: "b", relativePaths: [] },
      ],
    });
  });

  it("derives the select-all checkbox state from the visible group", () => {
    const skills = [makeSkill("alpha"), makeSkill("beta")];
    expect(groupSelectionState(skills, new Set())).toEqual({ checked: false, indeterminate: false });
    expect(groupSelectionState(skills, new Set(["alpha"]))).toEqual({
      checked: false,
      indeterminate: true,
    });
    expect(groupSelectionState(skills, new Set(["alpha", "beta"]))).toEqual({
      checked: true,
      indeterminate: false,
    });
    expect(groupSelectionState([], new Set(["alpha"]))).toEqual({
      checked: false,
      indeterminate: false,
    });
  });

  it("toggles one group without touching selections outside it", () => {
    const matched = [makeSkill("alpha"), makeSkill("gamma")];
    const unmatched = [makeSkill("beta", false)];
    const all = [...matched, ...unmatched];

    const selecting = toggleGroupChecked(new Set(["beta"]), matched);
    expect(selecting).toEqual(new Set(["beta", "alpha", "gamma"]));

    // 不完整的一组直接补齐，而不是先清空。
    expect(toggleGroupChecked(new Set(["alpha", "beta"]), matched)).toEqual(
      new Set(["beta", "alpha", "gamma"]),
    );

    // 已全选时只取消这一组，另一组的勾选保留。
    expect(toggleGroupChecked(new Set(all.map((skill) => skill.relativePath)), matched)).toEqual(
      new Set(["beta"]),
    );
    expect(toggleGroupChecked(new Set(["beta"]), unmatched)).toEqual(new Set());
  });

  it("matches name, relative path and description case-insensitively", () => {
    const skill: SyncSkillOption = {
      name: "Alpha",
      relativePath: "nested/Alpha",
      matched: true,
      description: "Handles Things",
    };
    expect(matchesSkillQuery(skill, "alp")).toBe(true);
    expect(matchesSkillQuery(skill, "nested")).toBe(true);
    expect(matchesSkillQuery(skill, "things")).toBe(true);
    expect(matchesSkillQuery(skill, "missing")).toBe(false);
  });

  it("continues loading with the first expanded section that has no skills yet", () => {
    const waiting = { ...makeSection("waiting", [], []), loaded: false };
    const collapsed = { ...makeSection("collapsed", [], []), loaded: false, expanded: false };
    const failed = { ...makeSection("failed", [], []), loaded: false, error: "网络不可达" };
    const loaded = makeSection("loaded", [makeSkill("alpha")], ["alpha"]);

    // 收起的、读失败的、已读的不参与接续。
    expect(nextSectionToLoad([collapsed, failed, loaded])).toBeNull();
    expect(nextSectionToLoad([])).toBeNull();
    expect(nextSectionToLoad([collapsed, failed, waiting, loaded])?.sourceId).toBe("waiting");
  });

  it("corresponds by relative path when sourceRelatives hit the source, by name otherwise", () => {
    const withRelatives = {
      ...makeLink("same", SkillLinkState.LinkStateLinked, ["src"]),
      sourceRelatives: [{ sourceId: "src", relativePath: "a/same" }],
    };
    expect(linkRelativePathsForSource(withRelatives, "src")).toEqual(["a/same"]);
    // relatives 命中时只按路径对应，名称不再参与。
    expect(linkCorrespondsToSkill(withRelatives, "src", { name: "same", relativePath: "a/same", matched: true })).toBe(true);
    expect(linkCorrespondsToSkill(withRelatives, "src", { name: "same", relativePath: "b/same", matched: true })).toBe(false);
    // relatives 只认当前来源：另一来源上没有命中，回退按名称对应。
    expect(linkRelativePathsForSource(withRelatives, "other")).toBeNull();
    expect(linkCorrespondsToSkill(withRelatives, "other", { name: "same", relativePath: "x/same", matched: true })).toBe(true);
    // 无 relatives 的链接始终按名称对应。
    const byName = makeLink("alpha", SkillLinkState.LinkStateLinked, ["src"]);
    expect(linkCorrespondsToSkill(byName, "src", { name: "alpha", relativePath: "whatever", matched: true })).toBe(true);
    expect(linkCorrespondsToSkill(byName, "src", { name: "beta", relativePath: "whatever", matched: true })).toBe(false);
  });

  it("finds the installed link behind a skill row through the same correspondence", () => {
    const links = [
      {
        ...makeLink("same", SkillLinkState.LinkStateLinked, ["src"]),
        sourceRelatives: [{ sourceId: "src", relativePath: "a/same" }],
      },
      {
        ...makeLink("same", SkillLinkState.LinkStateLinked, ["src"]),
        sourceRelatives: [{ sourceId: "src", relativePath: "b/same" }],
      },
      makeLink("gamma", SkillLinkState.LinkStateLinked, ["src"]),
    ];
    // 同名技能按相对路径区分对应哪条链接。
    const found = installedLinkForSkill(links, "src", ["src"], { name: "same", relativePath: "b/same", matched: true });
    expect(found?.sourceRelatives?.map((relative) => relative.relativePath)).toEqual(["b/same"]);
    expect(installedLinkForSkill(links, "src", ["src"], makeSkill("gamma"))?.skillName).toBe("gamma");
    expect(installedLinkForSkill(links, "src", ["src"], { name: "missing", relativePath: "m", matched: true })).toBeNull();
    // 只在本来源自己的链接里找，不跨来源。
    const other = makeLink("gamma", SkillLinkState.LinkStateLinked, ["other"]);
    expect(installedLinkForSkill([other], "src", ["src", "other"], makeSkill("gamma"))).toBeNull();
  });

  it("keeps an excluded link only when its own skill is re-checked", () => {
    const excluded = {
      ...makeLink("same", SkillLinkState.LinkStateExcluded, ["src"]),
      sourceRelatives: [{ sourceId: "src", relativePath: "a/same" }],
    };
    const row = { name: "same", relativePath: "a/same", matched: false };
    expect(isLinkKept(makeSection("src", [row], ["a/same"]), excluded)).toBe(true);
    expect(isLinkKept(makeSection("src", [row], []), excluded)).toBe(false);

    // 名称回退只在未匹配行里找：同名的已匹配行是别的技能实例，勾它不构成保留。
    const byName = makeLink("foo", SkillLinkState.LinkStateExcluded, ["src"]);
    const rows = [
      { name: "foo", relativePath: "y/foo", matched: true },
      { name: "foo", relativePath: "x/foo", matched: false },
    ];
    expect(isLinkKept(makeSection("src", rows, ["y/foo"]), byName)).toBe(false);
    expect(isLinkKept(makeSection("src", rows, ["x/foo"]), byName)).toBe(true);
  });

  it("submits a section when it is dirty, has pending cleanup or unkept excluded links", () => {
    const excluded = {
      ...makeLink("old", SkillLinkState.LinkStateExcluded, ["src"]),
      sourceRelatives: [{ sourceId: "src", relativePath: "old" }],
    };
    const missed = makeLink("gone", SkillLinkState.LinkStateSourceMissed, ["src"]);
    const skills = [{ name: "old", relativePath: "old", matched: false }];

    // 未加载的区块永远不进提交范围。
    const unloaded = { ...makeSection("src", [], [], []), loaded: false };
    expect(sectionNeedsApply(unloaded, [excluded, missed], ["src"])).toBe(false);

    // 干净且无待清理项：未保留的已排除链接让区块进提交范围（应用即移除）。
    expect(sectionNeedsApply(makeSection("src", skills, [], []), [excluded, missed], ["src"])).toBe(true);

    // 已排除链接被保留（勾选回到初始集合）的干净区块不进提交范围。
    expect(sectionNeedsApply(makeSection("src", skills, ["old"], ["old"]), [excluded], ["src"])).toBe(false);

    // sourceMissing 让干净区块进提交范围。
    expect(sectionNeedsApply(makeSection("src", [], [], []), [missed], ["src"])).toBe(true);

    // 勾选偏离初始集合即 dirty。
    expect(sectionNeedsApply(makeSection("src", [makeSkill("alpha")], ["alpha"], []), [], ["src"])).toBe(true);
  });
});
