import { describe, expect, it } from "vitest";
import { ConfigEntryKind, type ConfigProblem, type WorkspaceConfigDocument } from "./types";
import { canDeleteConfigProblem, configProblemsOf, problemsInKind } from "./configProblems";

function problem(kind: ConfigEntryKind, id: string, message = "原因"): ConfigProblem {
  return { kind, id, message };
}

const problems = [
  problem(ConfigEntryKind.ConfigEntrySkillPath, "broken"),
  problem(ConfigEntryKind.ConfigEntrySkillSource, "weird"),
  problem(ConfigEntryKind.ConfigEntryMcpPath, "bad"),
  problem(ConfigEntryKind.ConfigEntryMcp, "srv"),
  problem(ConfigEntryKind.$zero, "", "YAML 解析失败"),
  problem(ConfigEntryKind.ConfigEntrySkillSource, "", "发现空的 skill source id。"),
];

function documentWith(listed: ConfigProblem[]): WorkspaceConfigDocument {
  return {
    configPath: "/tmp/config.yaml",
    exists: true,
    rawContent: "",
    config: null,
    validation: { valid: false, problems: listed, warnings: [] },
  };
}

describe("configProblems", () => {
  it("lists nothing when there is no document or no problem", () => {
    expect(configProblemsOf(null)).toEqual([]);
    expect(configProblemsOf(documentWith([]))).toEqual([]);
  });

  it("puts each problem in the column of its own kind, in order", () => {
    const listed = configProblemsOf(documentWith(problems));
    const idsIn = (kind: ConfigEntryKind) => problemsInKind(listed, kind).map((item) => item.id);

    expect(idsIn(ConfigEntryKind.ConfigEntrySkillPath)).toEqual(["broken"]);
    expect(idsIn(ConfigEntryKind.ConfigEntrySkillSource)).toEqual(["weird", ""]);
    expect(idsIn(ConfigEntryKind.ConfigEntryMcpPath)).toEqual(["bad"]);
    expect(idsIn(ConfigEntryKind.ConfigEntryMcp)).toEqual(["srv"]);
  });

  it("treats a problem without a kind as belonging to no column", () => {
    const listed = configProblemsOf(documentWith(problems));

    expect(problemsInKind(listed, ConfigEntryKind.$zero).map((item) => item.message)).toEqual([
      "YAML 解析失败",
    ]);
  });

  it("only lets a named problem be deleted", () => {
    expect(canDeleteConfigProblem(problem(ConfigEntryKind.ConfigEntrySkillPath, "broken"))).toBe(true);
    // 没有名字（空条目名、重复）删不了：无从定位。
    expect(canDeleteConfigProblem(problem(ConfigEntryKind.ConfigEntrySkillSource, ""))).toBe(false);
    // 不属于任何条目（YAML 读不出来）的，即使带了名字也删不了。
    expect(canDeleteConfigProblem(problem(ConfigEntryKind.$zero, "anything"))).toBe(false);
  });
});
