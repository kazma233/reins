import { describe, expect, it } from "vitest";

import { SkillPathDirState, type WorkspaceInspection } from "./types";
import {
  buildSkillDirLinkMap,
  skillDirLinkLookup,
  skillPathDirStateInfo,
} from "./skillDirLink";

function inspection(overrides: Partial<WorkspaceInspection> = {}): WorkspaceInspection {
  return {
    configPath: "/home/.reins/config.yaml",
    skillPaths: [],
    mcps: [],
    warnings: [],
    ...overrides,
  };
}

describe("skill path list dir attribution", () => {
  it("maps skill paths to their inspection entries", () => {
    const map = buildSkillDirLinkMap(
      inspection({
        skillPaths: [
          {
            name: "codex",
            dirExists: true,
            dirState: SkillPathDirState.SkillPathDirReady,
            dirStateDetail: "目录存在，可正常访问。",
            dirLink: null,
          },
          {
            name: "alias",
            dirExists: true,
            dirState: SkillPathDirState.SkillPathDirAlias,
            dirStateDetail: "目录是软链接。",
            dirLink: { linkedPathId: "codex", linkTarget: "/home/.codex/skills" },
          },
        ],
      }),
    );

    // 无软链接的行也在表里(place 为空):目录状态靠它,不依赖链接。
    expect(skillDirLinkLookup(map, "codex")).toEqual({
      place: "",
      exists: true,
      state: SkillPathDirState.SkillPathDirReady,
      detail: "目录存在，可正常访问。",
    });
    expect(skillDirLinkLookup(map, "alias")).toEqual({
      place: "/home/.codex/skills",
      exists: true,
      state: SkillPathDirState.SkillPathDirAlias,
      detail: "目录是软链接。",
    });
  });

  it("carries existence and state so the panel can flag a missing dir", () => {
    const map = buildSkillDirLinkMap(
      inspection({
        skillPaths: [
          {
            name: "ghost",
            dirExists: false,
            dirState: SkillPathDirState.SkillPathDirMissing,
            dirStateDetail: "目录尚未创建。",
            dirLink: null,
          },
        ],
      }),
    );

    expect(skillDirLinkLookup(map, "ghost")).toEqual({
      place: "",
      exists: false,
      state: SkillPathDirState.SkillPathDirMissing,
      detail: "目录尚未创建。",
    });
  });

  it("returns nothing when the inspection is unavailable", () => {
    const map = buildSkillDirLinkMap(null);
    expect(skillDirLinkLookup(map, "codex")).toBeNull();
  });

  it("maps every dir state to a text colour class", () => {
    expect(skillPathDirStateInfo(SkillPathDirState.SkillPathDirReady).textClass).toBe(
      "manager-path-dir--muted",
    );
    expect(skillPathDirStateInfo(SkillPathDirState.SkillPathDirMissing).textClass).toBe(
      "manager-path-dir--warning",
    );
    expect(skillPathDirStateInfo(SkillPathDirState.SkillPathDirAlias).textClass).toBe(
      "manager-path-dir--info",
    );
    for (const state of [
      SkillPathDirState.SkillPathDirBrokenLink,
      SkillPathDirState.SkillPathDirNotDirectory,
      SkillPathDirState.SkillPathDirInaccessible,
      SkillPathDirState.SkillPathDirUnreadable,
    ]) {
      expect(skillPathDirStateInfo(state).textClass).toBe("manager-path-dir--danger");
    }
  });
});
