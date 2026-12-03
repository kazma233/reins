import { beforeEach, describe, expect, it, vi } from "vitest";
import { getProjectPathPresets, selectProjectDirectory } from "../api";
import type { ProjectPathPreset } from "../types";
import {
  INVALID_PROJECT_ROOT_MESSAGE,
  isValidProjectRoot,
  useProjectPathPresets,
} from "./useProjectPathPresets";

vi.mock("../api", () => ({
  getProjectPathPresets: vi.fn(),
  selectProjectDirectory: vi.fn(),
}));

const mockedGetProjectPathPresets = vi.mocked(getProjectPathPresets);
const mockedSelectProjectDirectory = vi.mocked(selectProjectDirectory);

function preset(partial: Partial<ProjectPathPreset>): ProjectPathPreset {
  return {
    agentKey: "claude",
    label: "Claude Code",
    suggestedName: "my-app · Claude Code",
    skillDir: "/code/my-app/.claude/skills",
    mcpConfigPath: "/code/my-app/.mcp.json",
    mcpConfigPrefix: "mcpServers",
    mcpConfigType: "common",
    ...partial,
  };
}

function deferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void;
  const promise = new Promise<T>((res) => {
    resolve = res;
  });
  return { promise, resolve };
}

beforeEach(() => {
  vi.clearAllMocks();
});

describe("isValidProjectRoot", () => {
  it.each(["/code/my-app", "~/code/my-app", "C:\\code\\my-app", "C:/code/my-app", "\\\\server\\share"])(
    "accepts %s",
    (value) => {
      expect(isValidProjectRoot(value)).toBe(true);
    },
  );

  it.each(["SCSS", "relative/path", "~", "C:code"])("rejects %s", (value) => {
    expect(isValidProjectRoot(value)).toBe(false);
  });

  it("accepts an empty root because the project composer is optional", () => {
    expect(isValidProjectRoot("")).toBe(true);
    expect(isValidProjectRoot("   ")).toBe(true);
  });
});

describe("useProjectPathPresets", () => {
  it("filters project presets by the dialog kind", async () => {
    mockedGetProjectPathPresets.mockResolvedValue([
      preset({ agentKey: "claude" }),
      preset({ agentKey: "dsh", label: "DeepSeek Harness", mcpConfigPath: "" }),
    ]);

    const project = useProjectPathPresets("skill");
    project.state.projectRoot = "/code/my-app";
    await project.load();

    expect(project.agents.value.map((agent) => agent.agentKey)).toEqual(["claude", "dsh"]);
    expect(project.agents.value[0]?.path).toBe("/code/my-app/.claude/skills");
    expect(project.loaded.value).toBe(true);
  });

  it("reloads when an agent is applied after the root changed", async () => {
    mockedGetProjectPathPresets.mockResolvedValue([preset({})]);

    const project = useProjectPathPresets("mcp");
    project.state.projectRoot = "/code/old-app";
    await project.load();

    project.state.projectRoot = "/code/new-app";
    mockedGetProjectPathPresets.mockResolvedValue([
      preset({ mcpConfigPath: "/code/new-app/.mcp.json" }),
    ]);

    const applied = await project.applyAgent("claude");

    expect(mockedGetProjectPathPresets).toHaveBeenLastCalledWith("/code/new-app");
    expect(applied?.mcpConfigPath).toBe("/code/new-app/.mcp.json");
    expect(project.loaded.value).toBe(true);
  });

  it("invalidates loaded presets on root edits without clearing the typed root", async () => {
    mockedGetProjectPathPresets.mockResolvedValue([preset({})]);

    const project = useProjectPathPresets("mcp");
    project.state.projectRoot = "/code/my-app";
    await project.load();
    expect(project.loaded.value).toBe(true);

    project.state.projectRoot = "/code/next-app";
    project.handleProjectRootInput();

    expect(project.state.presets).toEqual([]);
    expect(project.state.projectRoot).toBe("/code/next-app");
    expect(project.loaded.value).toBe(false);
  });

  it("validates the root immediately on input", () => {
    const project = useProjectPathPresets("mcp");

    project.state.projectRoot = "SCSS";
    project.handleProjectRootInput();
    expect(project.state.rootError).toBe(INVALID_PROJECT_ROOT_MESSAGE);

    project.state.projectRoot = "/code/my-app";
    project.handleProjectRootInput();
    expect(project.state.rootError).toBeNull();
  });

  it("validates the value carried by the input event even if state is stale", () => {
    const project = useProjectPathPresets("mcp");
    project.state.projectRoot = "SCSS";

    project.handleProjectRootInput("/code/my-app");

    expect(project.state.projectRoot).toBe("/code/my-app");
    expect(project.state.rootError).toBeNull();
  });

  it("does not request presets for an invalid root", async () => {
    const project = useProjectPathPresets("mcp");
    project.state.projectRoot = "SCSS";

    const loaded = await project.load();

    expect(loaded).toBe(false);
    expect(mockedGetProjectPathPresets).not.toHaveBeenCalled();
    expect(project.state.rootError).toBe(INVALID_PROJECT_ROOT_MESSAGE);
  });

  it("clears the project root and loaded presets through the clear action", async () => {
    mockedGetProjectPathPresets.mockResolvedValue([preset({})]);

    const project = useProjectPathPresets("mcp");
    project.state.projectRoot = "/code/my-app";
    await project.load();

    project.state.projectRoot = "SCSS";
    project.handleProjectRootInput();
    expect(project.state.rootError).toBe(INVALID_PROJECT_ROOT_MESSAGE);

    project.actions.clear();

    expect(project.state.projectRoot).toBe("");
    expect(project.state.presets).toEqual([]);
    expect(project.state.rootError).toBeNull();
    expect(project.state.loadedRoot).toBe("");
    expect(project.loaded.value).toBe(false);
  });

  it("picks a project root and loads its presets", async () => {
    mockedSelectProjectDirectory.mockResolvedValue({ workspaceDir: "/code/my-app" });
    mockedGetProjectPathPresets.mockResolvedValue([preset({})]);

    const project = useProjectPathPresets("mcp");
    await project.pickProjectRoot();

    expect(mockedSelectProjectDirectory).toHaveBeenCalledWith(undefined);
    expect(project.state.projectRoot).toBe("/code/my-app");
    expect(project.state.presets).toHaveLength(1);
    expect(project.loaded.value).toBe(true);
  });

  it("discards a stale response when the same root loads twice", async () => {
    const first = deferred<ProjectPathPreset[]>();
    const second = deferred<ProjectPathPreset[]>();
    mockedGetProjectPathPresets
      .mockReturnValueOnce(first.promise)
      .mockReturnValueOnce(second.promise);

    const project = useProjectPathPresets("mcp");
    project.state.projectRoot = "/code/my-app";
    const firstLoad = project.load();
    const secondLoad = project.load();

    second.resolve([preset({ mcpConfigPath: "/code/my-app/.mcp.json" })]);
    await secondLoad;
    first.resolve([preset({ mcpConfigPath: "/code/my-app/stale.json" })]);
    await firstLoad;

    expect(project.state.presets.map((item) => item.mcpConfigPath)).toEqual([
      "/code/my-app/.mcp.json",
    ]);
    expect(project.loaded.value).toBe(true);
  });

  it("clears presets when the root is emptied", async () => {
    mockedGetProjectPathPresets.mockResolvedValue([preset({})]);

    const project = useProjectPathPresets("mcp");
    project.state.projectRoot = "/code/my-app";
    await project.load();

    project.state.projectRoot = "";
    const loaded = await project.load();

    expect(loaded).toBe(false);
    expect(project.state.presets).toEqual([]);
    expect(project.loaded.value).toBe(false);
  });
});
