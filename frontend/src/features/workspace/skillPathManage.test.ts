import { describe, expect, it } from "vitest";
import { SkillLinkState, type SkillLinkAssociation, type SkillSourceConfigView, type SyncSkillOption } from "./types";
import {
  collectDuplicateSkillNames,
  groupSelectionState,
  initialCheckedForSource,
  isSectionDirty,
  linksForSource,
  matchesSkillQuery,
  nextSectionToLoad,
  primarySourceId,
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
    sourceRoot: `/sources/${sourceId}`,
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
    expect(collectDuplicateSkillNames([makeSection("src", skills, ["a/same"])])).toHaveLength(0);
  });

  it("detects dirty sections and toggles without mutating the input set", () => {
    const section = makeSection("src", [makeSkill("alpha"), makeSkill("beta")], ["alpha"]);
    expect(isSectionDirty(section)).toBe(false);
    const checked = toggleChecked(section.checked, "beta");
    section.checked = checked;
    expect(isSectionDirty(section)).toBe(true);
    expect(section.initialChecked.has("beta")).toBe(false);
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

  it("blocks duplicate target names across sources and inside one source", () => {
    const crossSource = [
      makeSection("a", [makeSkill("same")], ["same"]),
      makeSection("b", [makeSkill("same")], ["same"]),
    ];
    expect(collectDuplicateSkillNames(crossSource)).toHaveLength(1);

    const sameSource = [
      makeSection(
        "a",
        [
          { name: "same", relativePath: "nested/one/same", matched: true },
          { name: "same", relativePath: "nested/two/same", matched: true },
        ],
        ["nested/one/same", "nested/two/same"],
      ),
    ];
    expect(collectDuplicateSkillNames(sameSource)).toHaveLength(1);

    const unique = [makeSection("a", [makeSkill("alpha")], ["alpha"])];
    expect(collectDuplicateSkillNames(unique)).toHaveLength(0);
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
});
