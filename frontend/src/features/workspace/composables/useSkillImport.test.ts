import { beforeEach, describe, expect, it, vi } from "vitest";
import {
  discoverGitSkills,
  discoverLocalSkills,
  getWorkspaceState,
  importDiscoveredSkills,
  selectLocalSkillSourceDirectory,
  selectSkillBatchImportFile,
} from "../api";
import type { SkillDiscoveryResult } from "../types";
import { useSkillImport } from "./useSkillImport";
import { useWorkspaceState } from "./useWorkspaceState";

vi.mock("../api", () => ({
  getWorkspaceState: vi.fn(),
  discoverGitSkills: vi.fn(),
  discoverLocalSkills: vi.fn(),
  filterDiscoveredSkills: vi.fn(),
  importBatchGitSkills: vi.fn(),
  importDiscoveredSkills: vi.fn(),
  selectLocalSkillSourceDirectory: vi.fn(),
  selectSkillBatchImportFile: vi.fn(),
}));

const mockedDiscoverGitSkills = vi.mocked(discoverGitSkills);
const mockedDiscoverLocalSkills = vi.mocked(discoverLocalSkills);
const mockedGetWorkspaceState = vi.mocked(getWorkspaceState);
const mockedImportDiscoveredSkills = vi.mocked(importDiscoveredSkills);
const mockedSelectLocalSkillSourceDirectory = vi.mocked(selectLocalSkillSourceDirectory);
const mockedSelectSkillBatchImportFile = vi.mocked(selectSkillBatchImportFile);

function makeDiscovery(skills: string[] = []): SkillDiscoveryResult {
  return {
    discoveryId: "discovery-1",
    repo: "https://example.com/acme/skills.git",
    ref: "main",
    includeNamePatterns: [],
    includePathPatterns: [],
    skills: skills.map((name) => ({
      name,
      relativePath: name,
      skillFilePath: `/cache/${name}/SKILL.md`,
      sourcePath: `/cache/${name}`,
      description: null,
    })),
    excludedSkills: [],
  };
}

function setup() {
  const workspace = useWorkspaceState();
  return { workspace, ...useSkillImport(workspace) };
}

beforeEach(() => {
  vi.clearAllMocks();
});

describe("useSkillImport busy state", () => {
  it("locks only the dialog while scanning a git source, leaving the page usable", async () => {
    const { workspace, skillImportDialog, importDialogBusy, scanGitSkills } = setup();
    skillImportDialog.sourceKind = "git";
    skillImportDialog.repo = "https://example.com/acme/skills.git";
    let finishScan: (result: SkillDiscoveryResult) => void = () => {};
    let duringScan: { page: boolean; dialog: boolean } | null = null;
    mockedDiscoverGitSkills.mockImplementation(
      () =>
        new Promise((resolve) => {
          duringScan = { page: workspace.runningAction.value, dialog: importDialogBusy.value };
          finishScan = resolve;
        }),
    );

    const scanning = scanGitSkills();
    finishScan(makeDiscovery(["alpha"]));
    await scanning;

    expect(duringScan).toEqual({ page: false, dialog: true });
    expect(importDialogBusy.value).toBe(false);
    expect(skillImportDialog.preview.discovery?.skills?.map((skill) => skill.name)).toEqual(["alpha"]);
  });

  it("locks only the dialog while reading a picked local directory", async () => {
    const { workspace, skillImportDialog, importDialogBusy, selectLocalDirectory } = setup();
    let duringRead: { page: boolean; dialog: boolean } | null = null;
    mockedSelectLocalSkillSourceDirectory.mockResolvedValue({ workspaceDir: "D:/skills" });
    mockedDiscoverLocalSkills.mockImplementation(async () => {
      duringRead = { page: workspace.runningAction.value, dialog: importDialogBusy.value };
      return { ...makeDiscovery(["alpha"]), repo: "D:/skills", ref: null };
    });

    await selectLocalDirectory();

    expect(duringRead).toEqual({ page: false, dialog: true });
    expect(importDialogBusy.value).toBe(false);
    expect(skillImportDialog.rootPath).toBe("D:/skills");
  });

  it("locks only the dialog while picking the batch import file", async () => {
    const { workspace, skillImportDialog, importDialogBusy, selectBatchImportFile } = setup();
    let duringPick: { page: boolean; dialog: boolean } | null = null;
    mockedSelectSkillBatchImportFile.mockImplementation(async () => {
      duringPick = { page: workspace.runningAction.value, dialog: importDialogBusy.value };
      return { path: "D:/import.json", content: "[]" };
    });

    await selectBatchImportFile();

    expect(duringPick).toEqual({ page: false, dialog: true });
    expect(skillImportDialog.batchFilePath).toBe("D:/import.json");
    expect(importDialogBusy.value).toBe(false);
  });

  it("still takes the page lock and reloads the workspace when importing", async () => {
    const { workspace, skillImportDialog, importDialogBusy, handleImportSkills } = setup();
    skillImportDialog.open = true;
    skillImportDialog.sourceKind = "git";
    skillImportDialog.preview.discovery = makeDiscovery(["alpha"]);
    let duringImport: { page: boolean; dialog: boolean } | null = null;
    mockedImportDiscoveredSkills.mockImplementation(async () => {
      duringImport = { page: workspace.runningAction.value, dialog: importDialogBusy.value };
      return skillImportDialog.preview.discovery as SkillDiscoveryResult;
    });
    mockedGetWorkspaceState.mockResolvedValue({ document: null, inspection: null });

    await handleImportSkills();

    expect(duringImport).toEqual({ page: true, dialog: true });
    expect(mockedGetWorkspaceState).toHaveBeenCalledTimes(1);
    expect(skillImportDialog.open).toBe(false);
  });
});
