import { describe, expect, it } from "vitest";
import {
  DEFAULT_MCP_PATH_FORM,
  DEFAULT_SKILL_PATH_FORM,
  buildMcpPathErrors,
  buildSkillPathErrors,
  buildSkillSourcesBatchJson,
  formatMcpTransport,
  uniquePathName,
} from "./model";
import { McpTransport, type SkillSourceConfigView } from "./types";

describe("DEFAULT_SKILL_PATH_FORM", () => {
  it("starts without prefilling any tool", () => {
    // 新装空开始：表单不替用户预设一个他可能没装的路径。
    expect(DEFAULT_SKILL_PATH_FORM).toEqual({
      originalName: null,
      name: "",
      dir: "",
      errors: {},
    });
  });
});

describe("DEFAULT_MCP_PATH_FORM", () => {
  it("starts without prefilling any tool", () => {
    expect(DEFAULT_MCP_PATH_FORM).toEqual({
      originalName: null,
      name: "",
      configPath: "",
      configType: "",
      configPrefix: "",
      errors: {},
    });
  });
});

describe("buildMcpPathErrors", () => {
  it("requires name, config path, and format in create mode", () => {
    const errors = buildMcpPathErrors({ ...DEFAULT_MCP_PATH_FORM }, false);

    expect(errors).toMatchObject({
      name: "请填写条目名。",
      configPath: "请填写 MCP 配置文件路径，或先选一个预设。",
      configType: "请选择 MCP 配置格式。",
    });
  });

  it("requires configPrefix only when the selected format declares it", () => {
    const form = {
      ...DEFAULT_MCP_PATH_FORM,
      name: "project-mcp",
      configPath: "/code/my-app/.mcp.json",
      configType: "common",
    };

    expect(buildMcpPathErrors(form, true).configPrefix).toBe("请填写 configPrefix。");
    expect(buildMcpPathErrors(form, false).configPrefix).toBeUndefined();
  });

  it("does not require configType when editing an existing path", () => {
    const errors = buildMcpPathErrors(
      {
        ...DEFAULT_MCP_PATH_FORM,
        originalName: "project-mcp",
        name: "project-mcp",
        configPath: "/code/my-app/.mcp.json",
      },
      false,
    );

    expect(errors).toEqual({});
  });
});

describe("buildSkillPathErrors", () => {
  it("requires name and skill dir", () => {
    expect(buildSkillPathErrors({ ...DEFAULT_SKILL_PATH_FORM })).toEqual({
      name: "请填写条目名。",
      dir: "请填写技能目录，或先选一个预设。",
    });
  });

  it("accepts a filled form without errors", () => {
    expect(
      buildSkillPathErrors({ ...DEFAULT_SKILL_PATH_FORM, name: "my-skills", dir: "/code/skills" }),
    ).toEqual({});
  });
});

describe("uniquePathName", () => {
  it("keeps the suggested name when it is free", () => {
    expect(uniquePathName("my-app · Claude Code", ["another"])).toBe("my-app · Claude Code");
  });

  it("appends the first free numeric suffix", () => {
    expect(
      uniquePathName("my-app · Claude Code", [
        "my-app · Claude Code",
        "my-app · Claude Code (2)",
      ]),
    ).toBe("my-app · Claude Code (3)");
  });
});

describe("formatMcpTransport", () => {
  it("renders canonical labels for every transport", () => {
    expect(formatMcpTransport(McpTransport.TransportStdio)).toBe("本地命令（stdio）");
    expect(formatMcpTransport(McpTransport.TransportHTTP)).toBe("HTTP");
    expect(formatMcpTransport(McpTransport.TransportSSE)).toBe("SSE");
  });
});

describe("buildSkillSourcesBatchJson", () => {
  function gitSource(overrides: Partial<SkillSourceConfigView> = {}): SkillSourceConfigView {
    return {
      type: "git",
      id: "s1",
      repo: "https://github.com/acme/skills.git",
      ref: "main",
      includeNamePatterns: [],
      includePathPatterns: [],
      label: "",
      ...overrides,
    };
  }

  it("serializes git sources into the batch import json schema", () => {
    const json = buildSkillSourcesBatchJson([
      gitSource({
        description: " 官方技能库 ",
        includeNamePatterns: ["archive/*"],
        includePathPatterns: ["docs/**"],
      }),
    ]);
    expect(json).toBe(
      JSON.stringify(
        [
          {
            repo: "https://github.com/acme/skills.git",
            ref: "main",
            description: "官方技能库",
            include_name_patterns: ["archive/*"],
            include_path_patterns: ["docs/**"],
          },
        ],
        null,
        2,
      ),
    );
  });

  it("omits blank description and empty patterns, defaults ref to main", () => {
    const json = buildSkillSourcesBatchJson([gitSource({ ref: null, description: "  " })]);
    expect(json).toBe(
      JSON.stringify(
        [{ repo: "https://github.com/acme/skills.git", ref: "main" }],
        null,
        2,
      ),
    );
  });

  it("returns null when there is no git source", () => {
    expect(
      buildSkillSourcesBatchJson([
        {
          type: "local",
          id: "s2",
          rootPath: "/tmp/notes",
          includeNamePatterns: [],
          includePathPatterns: [],
          label: "/tmp/notes",
        },
      ]),
    ).toBeNull();
  });
});
