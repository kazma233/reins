import { beforeEach, describe, expect, it, vi } from "vitest";
import {
  cancelSkillSourceFetch,
  getWorkspaceState,
  previewSourceAssociatedRemoval,
  previewSourceAssociatedUpdate,
  refreshGitSkillSource,
} from "../api";
import {
  SkillSourceCacheState,
  SourceAssociatedSkipReason,
  type SkillSourceConfigView,
  type SkillSourceRefreshResult,
  type SourceAssociatedRemovalPreview,
  type SourceAssociatedUpdatePreview,
} from "../types";
import { useSourceAssociatedPreview } from "./useSourceAssociatedPreview";
import { useWorkspaceState } from "./useWorkspaceState";

vi.mock("../api", () => ({
  getWorkspaceState: vi.fn(),
  previewSourceAssociatedUpdate: vi.fn(),
  previewSourceAssociatedRemoval: vi.fn(),
  refreshGitSkillSource: vi.fn(),
  cancelSkillSourceFetch: vi.fn(),
}));

const mockedPreviewUpdate = vi.mocked(previewSourceAssociatedUpdate);
const mockedPreviewRemoval = vi.mocked(previewSourceAssociatedRemoval);
const mockedRefresh = vi.mocked(refreshGitSkillSource);
const mockedCancelFetch = vi.mocked(cancelSkillSourceFetch);
const mockedGetWorkspaceState = vi.mocked(getWorkspaceState);

// 一个可以手动决定何时结束的 Promise：用来停在「拉取在途」这一刻观察状态。
function deferred<T>() {
  let resolve: (value: T) => void = () => {};
  let reject: (reason: unknown) => void = () => {};
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

const gitSource: SkillSourceConfigView = {
  type: "git",
  id: "git-src",
  repo: "https://example.com/acme/skills.git",
  ref: "main",
  includeNamePatterns: [],
  includePathPatterns: [],
  label: "https://example.com/acme/skills.git · main",
};

const localSource: SkillSourceConfigView = {
  type: "local",
  id: "local-src",
  rootPath: "D:/skills",
  includeNamePatterns: [],
  includePathPatterns: [],
  label: "D:/skills",
};

function makeUpdate(
  cacheState: SkillSourceCacheState,
  pathIds: string[] = [],
): SourceAssociatedUpdatePreview {
  return {
    cacheState,
    warnings: [],
    paths: pathIds.map((pathId) => ({
      pathId,
      dir: `D:/${pathId}`,
      skipReason: SourceAssociatedSkipReason.$zero,
      conflicts: [],
      addCount: 0,
      removeCount: 0,
      refreshCount: 1,
    })),
  };
}

const emptyRemoval: SourceAssociatedRemovalPreview = { paths: [], warnings: [] };

function shownPathIds(preview: ReturnType<typeof setup>["preview"]): string[] {
  return (preview.updatePreview.value?.paths ?? []).map((path) => path.pathId);
}

function setup(source: SkillSourceConfigView) {
  const workspace = useWorkspaceState();
  const preview = useSourceAssociatedPreview(() => source, workspace);
  return { workspace, preview };
}

beforeEach(() => {
  vi.clearAllMocks();
  mockedCancelFetch.mockResolvedValue(undefined);
  mockedPreviewRemoval.mockResolvedValue(emptyRemoval);
  mockedGetWorkspaceState.mockResolvedValue({ document: null, inspection: null });
});

describe("useSourceAssociatedPreview", () => {
  it("reads the local cache and does not pull when it is fresh", async () => {
    const { preview } = setup(gitSource);
    mockedPreviewUpdate.mockResolvedValue(makeUpdate(SkillSourceCacheState.SkillSourceCacheFresh, ["codex"]));

    await preview.loadPreviews({ pull: "auto" });

    expect(mockedRefresh).not.toHaveBeenCalled();
    expect(shownPathIds(preview)).toEqual(["codex"]);
    expect(preview.pulling.value).toBe(false);
    expect(preview.loading.value).toBe(false);
  });

  it("does not pull for a local source", async () => {
    const { preview } = setup(localSource);
    mockedPreviewUpdate.mockResolvedValue(makeUpdate(SkillSourceCacheState.$zero, ["codex"]));

    await preview.loadPreviews({ pull: "auto" });

    expect(mockedRefresh).not.toHaveBeenCalled();
    expect(shownPathIds(preview)).toEqual(["codex"]);
  });

  it("shows the cached preview first, then pulls and re-reads once the cache is stale", async () => {
    const { preview } = setup(gitSource);
    const pull = deferred<SkillSourceRefreshResult>();
    mockedPreviewUpdate
      .mockResolvedValueOnce(makeUpdate(SkillSourceCacheState.SkillSourceCacheStale, ["cached"]))
      .mockResolvedValueOnce(makeUpdate(SkillSourceCacheState.SkillSourceCacheFresh, ["fresh"]));
    mockedRefresh.mockReturnValue(pull.promise);

    const opening = preview.loadPreviews({ pull: "auto" });
    await vi.waitFor(() => expect(preview.pulling.value).toBe(true));

    // 拉取还没结束，本地缓存的内容已经在显示，并注明它是缓存。
    expect(preview.loading.value).toBe(false);
    expect(preview.pullWithoutContent.value).toBe(false);
    expect(shownPathIds(preview)).toEqual(["cached"]);
    expect(preview.pullNotice.value).not.toBeNull();

    pull.resolve({ cancelled: false });
    await opening;
    expect(preview.pullNotice.value).toBeNull();
    await opening;
    expect(mockedRefresh).toHaveBeenCalledWith("git-src");
    expect(mockedPreviewUpdate).toHaveBeenCalledTimes(2);
    expect(shownPathIds(preview)).toEqual(["fresh"]);
    expect(preview.pulling.value).toBe(false);
    expect(preview.refreshError.value).toBeNull();
  });

  it("keeps the cached preview, says so, and stops pulling on its own when the pull is cancelled", async () => {
    const { preview } = setup(gitSource);
    const pull = deferred<SkillSourceRefreshResult>();
    mockedPreviewUpdate.mockResolvedValue(makeUpdate(SkillSourceCacheState.SkillSourceCacheStale, ["cached"]));
    mockedRefresh.mockReturnValue(pull.promise);

    const opening = preview.loadPreviews({ pull: "auto" });
    await vi.waitFor(() => expect(preview.pulling.value).toBe(true));
    preview.cancelFetch();
    expect(mockedCancelFetch).toHaveBeenCalledTimes(1);
    pull.resolve({ cancelled: true });
    await opening;

    // 有缓存时取消只留下说明：不丢内容，也不进整窗取消态/错误态。
    expect(shownPathIds(preview)).toEqual(["cached"]);
    expect(preview.cancelled.value).toBe(false);
    expect(preview.error.value).toBeNull();
    expect(preview.staleNotice.value).toBe(
      "已取消拉取，当前显示的是本地缓存。本次打开不再自动拉取，需要最新内容请点「强制刷新」。",
    );
    expect(preview.refreshError.value).toBeNull();

    // 取消过之后，改动触发的后台重读成功也不会再自动拉取，说明仍在。
    await preview.loadPreviews({ background: true });
    expect(mockedRefresh).toHaveBeenCalledTimes(1);
    expect(preview.staleNotice.value).not.toBeNull();
  });

  it("keeps the cached preview and reports the reason when the pull fails", async () => {
    const { preview } = setup(gitSource);
    mockedPreviewUpdate.mockResolvedValue(makeUpdate(SkillSourceCacheState.SkillSourceCacheStale, ["cached"]));
    mockedRefresh.mockRejectedValue(new Error("网络不可达"));

    await preview.loadPreviews({ pull: "auto" });

    expect(shownPathIds(preview)).toEqual(["cached"]);
    expect(preview.cancelled.value).toBe(false);
    expect(preview.staleNotice.value).toBe(
      "拉取最新内容失败：网络不可达 当前显示的是本地缓存。本次打开不再自动拉取，需要最新内容请点「强制刷新」。",
    );
    expect(preview.error.value).toBeNull();

    // 强制刷新是用户明确要求的：自动拉取停了它照样拉，成功后说明消失。
    mockedRefresh.mockResolvedValue({ cancelled: false });
    mockedPreviewUpdate.mockResolvedValue(makeUpdate(SkillSourceCacheState.SkillSourceCacheFresh, ["fresh"]));
    await preview.loadPreviews({ pull: "force" });
    expect(mockedRefresh).toHaveBeenCalledTimes(2);
    expect(shownPathIds(preview)).toEqual(["fresh"]);
    expect(preview.staleNotice.value).toBeNull();
  });

  it("has nothing to show until the first pull lands when there is no local cache", async () => {
    const { preview } = setup(gitSource);
    const pull = deferred<SkillSourceRefreshResult>();
    mockedPreviewUpdate.mockResolvedValue(makeUpdate(SkillSourceCacheState.SkillSourceCacheMissing));
    mockedRefresh.mockReturnValue(pull.promise);

    const opening = preview.loadPreviews({ pull: "auto" });
    await vi.waitFor(() => expect(preview.pulling.value).toBe(true));
    expect(preview.pullWithoutContent.value).toBe(true);
    expect(preview.loading.value).toBe(false);

    pull.resolve({ cancelled: true });
    await opening;
    expect(preview.cancelled.value).toBe(true);
    expect(preview.error.value).toBeNull();

    // 重试是明确要求：取消过也会再拉（读到仍是缺失 → 拉取 → 读到内容）。
    mockedPreviewUpdate
      .mockResolvedValueOnce(makeUpdate(SkillSourceCacheState.SkillSourceCacheMissing))
      .mockResolvedValue(makeUpdate(SkillSourceCacheState.SkillSourceCacheFresh, ["codex"]));
    mockedRefresh.mockResolvedValue({ cancelled: false });
    await preview.loadPreviews({ pull: "auto" });
    expect(mockedRefresh).toHaveBeenCalledTimes(2);
    expect(preview.cancelled.value).toBe(false);
    expect(shownPathIds(preview)).toEqual(["codex"]);
  });

  it("reports the error when the first pull fails with no cache to fall back to", async () => {
    const { preview } = setup(gitSource);
    mockedPreviewUpdate.mockResolvedValue(makeUpdate(SkillSourceCacheState.SkillSourceCacheMissing));
    mockedRefresh.mockRejectedValue(new Error("仓库不存在"));

    await preview.loadPreviews({ pull: "auto" });

    // 还没有缓存时没有「本地缓存」可指，错误态只说失败原因。
    expect(preview.error.value).toBe("拉取最新内容失败：仓库不存在");
    expect(preview.cancelled.value).toBe(false);
    expect(preview.pullWithoutContent.value).toBe(false);
  });

  it("pulls on a forced refresh even when the cache is fresh", async () => {
    const { preview } = setup(gitSource);
    mockedPreviewUpdate.mockResolvedValue(makeUpdate(SkillSourceCacheState.SkillSourceCacheFresh, ["codex"]));
    mockedRefresh.mockResolvedValue({ cancelled: false });

    await preview.loadPreviews({ pull: "force" });

    expect(mockedRefresh).toHaveBeenCalledTimes(1);
    expect(mockedPreviewUpdate).toHaveBeenCalledTimes(2);
    expect(preview.forcePulling.value).toBe(false);
  });

  it("never pulls once the update preview failed, and stops re-reading it in the background", async () => {
    const { preview } = setup(gitSource);
    mockedPreviewUpdate.mockRejectedValue(new Error("目录不存在"));

    await preview.loadPreviews({ pull: "auto" });
    expect(preview.updateFailed.value).toBe(true);
    expect(preview.degradedReason.value).toBe("目录不存在");
    expect(mockedRefresh).not.toHaveBeenCalled();

    await preview.loadPreviews({ background: true });
    expect(mockedPreviewUpdate).toHaveBeenCalledTimes(1);
    expect(mockedPreviewRemoval).toHaveBeenCalledTimes(2);
    expect(mockedRefresh).not.toHaveBeenCalled();
  });

  it("drops a read that a newer load superseded", async () => {
    const { preview } = setup(gitSource);
    const slow = deferred<SourceAssociatedUpdatePreview>();
    mockedPreviewUpdate
      .mockReturnValueOnce(slow.promise)
      .mockResolvedValue(makeUpdate(SkillSourceCacheState.SkillSourceCacheFresh, ["second"]));

    const first = preview.loadPreviews({ pull: "auto" });
    await preview.loadPreviews({ pull: "auto" });
    slow.resolve(makeUpdate(SkillSourceCacheState.SkillSourceCacheStale, ["first"]));
    await first;

    expect(shownPathIds(preview)).toEqual(["second"]);
    expect(mockedRefresh).not.toHaveBeenCalled();
  });

  it("drops an in-flight read or pull once the dialog is reset", async () => {
    const { preview } = setup(gitSource);
    const read = deferred<SourceAssociatedUpdatePreview>();
    const pull = deferred<SkillSourceRefreshResult>();
    mockedPreviewUpdate
      .mockReturnValueOnce(read.promise)
      .mockResolvedValue(makeUpdate(SkillSourceCacheState.SkillSourceCacheStale, ["cached"]));
    mockedRefresh.mockReturnValue(pull.promise);

    // 读取在途时关窗：迟到的结果不落地。
    const opening = preview.loadPreviews({ pull: "auto" });
    preview.reset();
    read.resolve(makeUpdate(SkillSourceCacheState.SkillSourceCacheStale, ["late"]));
    await opening;
    expect(preview.loading.value).toBe(false);
    expect(preview.updatePreview.value).toBeNull();
    expect(mockedRefresh).not.toHaveBeenCalled();

    // 拉取在途时关窗：拉完不重读、不留任何状态。
    const second = preview.loadPreviews({ pull: "auto" });
    await vi.waitFor(() => expect(preview.pulling.value).toBe(true));
    preview.reset();
    pull.resolve({ cancelled: false });
    await second;
    expect(preview.pulling.value).toBe(false);
    expect(preview.updatePreview.value).toBeNull();
    expect(preview.staleNotice.value).toBeNull();
    expect(mockedPreviewUpdate).toHaveBeenCalledTimes(2);
  });
});
