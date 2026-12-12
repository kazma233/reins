import { beforeEach, describe, expect, it, vi } from "vitest";
import {
  deleteMcpPath,
  getWorkspaceState,
  previewMcpPathCleanup,
  selectMcpPathConfigFile,
} from "../api";
import { useMcpPathMutations } from "./useMcpPathMutations";
import { useWorkspaceState } from "./useWorkspaceState";

vi.mock("../api", () => ({
  createMcpPath: vi.fn(),
  deleteMcpPath: vi.fn(),
  getMcpFormatInfos: vi.fn(),
  getMcpPathPresets: vi.fn(),
  getProjectPathPresets: vi.fn(),
  getWorkspaceState: vi.fn(),
  previewMcpPathCleanup: vi.fn(),
  selectMcpPathConfigFile: vi.fn(),
  selectProjectDirectory: vi.fn(),
  updateMcpPath: vi.fn(),
}));

const mockedDeleteMcpPath = vi.mocked(deleteMcpPath);
const mockedPreviewCleanup = vi.mocked(previewMcpPathCleanup);
const mockedSelectMcpPathConfigFile = vi.mocked(selectMcpPathConfigFile);
const mockedGetWorkspaceState = vi.mocked(getWorkspaceState);

beforeEach(() => {
  vi.clearAllMocks();
  mockedGetWorkspaceState.mockResolvedValue({ document: null, inspection: null });
  mockedDeleteMcpPath.mockResolvedValue({ pathId: "claude", updatedPaths: [] });
});

describe("useMcpPathMutations delete confirm", () => {
  it("previews the cleanup on open and confirms with cleanup for a resolvable path", async () => {
    const { mcpPathDeleteDialog, openMcpPathDeleteDialog, handleConfirmDeleteMcpPath } =
      useMcpPathMutations(useWorkspaceState());
    mockedPreviewCleanup.mockResolvedValue({ serverNames: ["srv"] });

    openMcpPathDeleteDialog("claude");
    await vi.waitFor(() => expect(mcpPathDeleteDialog.cleanupServerNames).toEqual(["srv"]));

    await handleConfirmDeleteMcpPath();

    expect(mockedDeleteMcpPath).toHaveBeenCalledWith("claude", true);
    expect(mcpPathDeleteDialog.open).toBe(false);
  });

  it("skips the cleanup preview and removes only the registration for an unresolvable path", async () => {
    const { mcpPathDeleteDialog, openMcpPathDeleteDialog, handleConfirmDeleteMcpPath } =
      useMcpPathMutations(useWorkspaceState());

    // 解析不了的路径没有可清理的配置文件：清理预演必然报错，不跑；弹窗里
    // 留下原因，确认时只删登记。
    openMcpPathDeleteDialog("broken", "MCP 路径 broken 的 config_prefix 不能为空。");
    expect(mcpPathDeleteDialog.cleanupBlockedReason).toBe(
      "MCP 路径 broken 的 config_prefix 不能为空。",
    );
    expect(mcpPathDeleteDialog.error).toBeNull();

    await handleConfirmDeleteMcpPath();

    expect(mockedPreviewCleanup).not.toHaveBeenCalled();
    expect(mockedDeleteMcpPath).toHaveBeenCalledWith("broken", false);
    expect(mcpPathDeleteDialog.open).toBe(false);
  });
});

describe("useMcpPathMutations busy state", () => {
  it("locks only the dialog while picking the config file", async () => {
    const workspace = useWorkspaceState();
    const { mcpPathDialog, handlePickMcpPathConfigFile } = useMcpPathMutations(workspace);
    let duringPick: { page: boolean; dialog: boolean } | null = null;
    mockedSelectMcpPathConfigFile.mockImplementation(async () => {
      duringPick = { page: workspace.runningAction.value, dialog: mcpPathDialog.loading };
      return { workspaceDir: "D:/claude.json" };
    });

    await handlePickMcpPathConfigFile();

    expect(duringPick).toEqual({ page: false, dialog: true });
    expect(mcpPathDialog.form.configPath).toBe("D:/claude.json");
    expect(mcpPathDialog.loading).toBe(false);
  });
});
