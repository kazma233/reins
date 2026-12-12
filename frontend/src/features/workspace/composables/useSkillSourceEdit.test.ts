import { beforeEach, describe, expect, it, vi } from "vitest";
import { deleteSkillSource, getWorkspaceState } from "../api";
import { useSkillSourceEdit } from "./useSkillSourceEdit";
import { useWorkspaceState } from "./useWorkspaceState";

vi.mock("../api", () => ({
  getWorkspaceState: vi.fn(),
  discoverGitSkills: vi.fn(),
  discoverLocalSkills: vi.fn(),
  filterDiscoveredSkills: vi.fn(),
  deleteSkillSource: vi.fn(),
  updateSkillSource: vi.fn(),
}));

const mockedDeleteSkillSource = vi.mocked(deleteSkillSource);
const mockedGetWorkspaceState = vi.mocked(getWorkspaceState);

beforeEach(() => {
  vi.clearAllMocks();
  mockedGetWorkspaceState.mockResolvedValue({ document: null, inspection: null });
});

describe("useSkillSourceEdit delete confirm", () => {
  it("deletes by id for an entry that only has an id and a label", async () => {
    const workspace = useWorkspaceState();
    const { skillSourceDeleteDialog, openSkillSourceDeleteDialog, handleConfirmDeleteSkillSource } =
      useSkillSourceEdit(workspace);
    mockedDeleteSkillSource.mockResolvedValue({ document: null, inspection: null });

    // 问题条目没有完整视图：删除确认只用 id 与名字。
    openSkillSourceDeleteDialog({ id: "broken", label: "broken" });
    expect(skillSourceDeleteDialog.open).toBe(true);

    await handleConfirmDeleteSkillSource();

    expect(mockedDeleteSkillSource).toHaveBeenCalledWith("broken");
    expect(skillSourceDeleteDialog.open).toBe(false);
    expect(mockedGetWorkspaceState).toHaveBeenCalledTimes(1);
  });
});
