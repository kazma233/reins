import { beforeEach, describe, expect, it, vi } from "vitest";
import { createSkillPath, getWorkspaceState, selectSkillPathDirectory } from "../api";
import { useSkillPathMutations } from "./useSkillPathMutations";
import { useWorkspaceState } from "./useWorkspaceState";

vi.mock("../api", () => ({
  createSkillPath: vi.fn(),
  deleteSkillPath: vi.fn(),
  getProjectPathPresets: vi.fn(),
  getSkillPathPresets: vi.fn(),
  getWorkspaceState: vi.fn(),
  selectProjectDirectory: vi.fn(),
  selectSkillPathDirectory: vi.fn(),
  updateSkillPath: vi.fn(),
}));

const mockedSelectSkillPathDirectory = vi.mocked(selectSkillPathDirectory);
const mockedCreateSkillPath = vi.mocked(createSkillPath);
const mockedGetWorkspaceState = vi.mocked(getWorkspaceState);

beforeEach(() => {
  vi.clearAllMocks();
  mockedGetWorkspaceState.mockResolvedValue({ document: null, inspection: null });
});

describe("useSkillPathMutations busy state", () => {
  it("locks only the dialog while picking the skill directory", async () => {
    const workspace = useWorkspaceState();
    const { skillPathDialog, handlePickSkillPathDirectory } = useSkillPathMutations(workspace);
    let duringPick: { page: boolean; dialog: boolean } | null = null;
    mockedSelectSkillPathDirectory.mockImplementation(async () => {
      duringPick = { page: workspace.runningAction.value, dialog: skillPathDialog.loading };
      return { workspaceDir: "D:/skills" };
    });

    await handlePickSkillPathDirectory();

    expect(duringPick).toEqual({ page: false, dialog: true });
    expect(skillPathDialog.form.dir).toBe("D:/skills");
    expect(skillPathDialog.loading).toBe(false);
  });

  it("still takes the page lock and reloads the workspace when saving", async () => {
    const workspace = useWorkspaceState();
    const { skillPathDialog, handleSubmitSkillPath } = useSkillPathMutations(workspace);
    let duringSave: { page: boolean; dialog: boolean } | null = null;
    mockedCreateSkillPath.mockImplementation(async () => {
      duringSave = { page: workspace.runningAction.value, dialog: skillPathDialog.loading };
      return { pathId: "codex", updatedPaths: [] };
    });
    skillPathDialog.form.name = "codex";
    skillPathDialog.form.dir = "D:/skills";

    await handleSubmitSkillPath();

    expect(duringSave).toEqual({ page: true, dialog: true });
    expect(mockedGetWorkspaceState).toHaveBeenCalledTimes(1);
  });
});
