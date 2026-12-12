import { computed, ref } from "vue";
import {
  cancelSkillSourceFetch,
  previewSourceAssociatedRemoval,
  previewSourceAssociatedUpdate,
  refreshGitSkillSource,
} from "../api";
import { extractErrorMessage } from "@shared/lib/errors";
import { createRequestGuard } from "@shared/lib/request-guard";
import { SkillSourceCacheState } from "../types";
import type {
  SkillSourceConfigView,
  SourceAssociatedRemovalPreview,
  SourceAssociatedUpdatePreview,
} from "../types";
import type { WorkspaceStateContext } from "./useWorkspaceState";

// 拉取的发起方式：auto 按缓存新鲜度决定（打开、重试、改动后的后台重读），
// force 是用户点「强制刷新」。
export type SourceAssociatedPull = "auto" | "force";

export type SourceAssociatedPreviewHooks = {
  // 前台读取开始（打开、重试、强制刷新）：调用方清掉自己手里的上一轮结果。
  onForegroundLoad?: () => void;
  // 拉取落地、预演被整体替换：展开中的行内容可能已过期。
  onContentReplaced?: () => void;
};

// 一次读取的结论：cacheState 为 null 表示更新预演没读成（降级），无从拉取。
type PreviewRead = { cacheState: SkillSourceCacheState | null };

// 「管理关联」的双预演读取与 git 缓存的拉取编排。预演只读来源的本地内容、
// 瞬间返回，并带回缓存新鲜度：打开时先用本地缓存显示，缓存过期再在后台拉取、
// 拉完重读。口径见 docs/decisions/2026-11-03-skill-source-fetch-cancellation.md。
export function useSourceAssociatedPreview(
  getSource: () => SkillSourceConfigView | null,
  workspace: WorkspaceStateContext,
  hooks: SourceAssociatedPreviewHooks = {},
) {
  const loading = ref(false);
  const pulling = ref(false);
  const forcePulling = ref(false);
  const cancelled = ref(false);
  const error = ref<string | null>(null);
  const updatePreview = ref<SourceAssociatedUpdatePreview | null>(null);
  const removePreview = ref<SourceAssociatedRemovalPreview | null>(null);
  // update 预演失败而移除预演可用（典型：本地来源目录被删）：降级为仅可移除。
  const updateFailed = ref(false);
  const degradedReason = ref<string | null>(null);
  // 后台静默重演失败：不抢主视图，软提示呈现。
  const refreshError = ref<string | null>(null);
  // 拉取被取消或失败后留下的说明；非空即表示本次打开不再自动拉取。
  const pullDismissedNote = ref<string | null>(null);
  // 一轮「读取 → 按需拉取 → 重读」共享一个请求号；管线里除令牌外的状态
  // 都是领域语义，竞态只由这个守卫承担。
  const loadGuard = createRequestGuard();

  // 更新预演带回的 git 缓存新鲜度；降级（更新预演没读成）时无从拉取。
  const cacheState = computed<SkillSourceCacheState | null>(() =>
    updateFailed.value ? null : (updatePreview.value?.cacheState ?? null),
  );
  // 还没有本地缓存（首次）：拉取在途时没有内容可看。
  const pullWithoutContent = computed(
    () => pulling.value && cacheState.value === SkillSourceCacheState.SkillSourceCacheMissing,
  );
  // 有内容可看时的拉取说明：屏幕上的是本地缓存，不是最新内容。
  const pullNotice = computed(() => {
    if (!pulling.value || pullWithoutContent.value) return null;
    return forcePulling.value
      ? "正在强制拉取最新内容，当前显示的是本地缓存。"
      : "本地缓存已到刷新时间，正在后台拉取最新内容，当前显示的是本地缓存。";
  });
  // 自动拉取被取消或失败后缓存仍是过期的：说明内容为什么不再更新、怎么手动刷新。
  // 由缓存状态推导而不是常驻标记，后台重读读出缓存已新鲜时说明自然消失。
  const staleNotice = computed(() => {
    if (pullDismissedNote.value === null) return null;
    if (cacheState.value !== SkillSourceCacheState.SkillSourceCacheStale) return null;
    return `${pullDismissedNote.value}本次打开不再自动拉取，需要最新内容请点「强制刷新」。`;
  });

  // 读取双预演并落到状态；被更新的读取取代时返回 null。background 不清空
  // 当前视图，失败只落 refreshError；降级会话的后台重读不再重试更新侧
  // （来源仍不可发现，重试只会重复报错）。
  async function readPreviews(
    source: SkillSourceConfigView,
    token: number,
    background: boolean,
  ): Promise<PreviewRead | null> {
    const [updateSettled, removeSettled] = await Promise.allSettled([
      background && updateFailed.value
        ? Promise.resolve(null)
        : previewSourceAssociatedUpdate(source.id),
      previewSourceAssociatedRemoval(source.id),
    ]);
    if (!loadGuard.isLatest(token)) return null;

    const failures: string[] = [];
    if (updateSettled.status === "fulfilled") {
      if (updateSettled.value !== null) {
        updatePreview.value = updateSettled.value;
        updateFailed.value = false;
        degradedReason.value = null;
      }
    } else {
      updateFailed.value = true;
      degradedReason.value = extractErrorMessage(updateSettled.reason, "来源不可发现。");
      failures.push(extractErrorMessage(updateSettled.reason, "读取来源更新预演失败。"));
    }
    if (removeSettled.status === "fulfilled") {
      removePreview.value = removeSettled.value;
    } else {
      failures.push(extractErrorMessage(removeSettled.reason, "读取来源移除预演失败。"));
    }

    if (background) {
      refreshError.value =
        failures.length > 0 ? `后台刷新预演失败：${failures.join("；")} 再次改动或重开弹窗会重试。` : null;
    } else if (!updatePreview.value && !removePreview.value) {
      // 双预演都失败：整体错误态，错误区内联「重试」重跑。
      error.value = failures.join("；") || "读取来源预演失败。";
    } else {
      // 预演落地后把面板的来源计数对齐现实：卡片上「管理关联」的
      // associatedPathCount 可能已过期（链接在应用外被改动），弹窗预演是
      // 权威口径——空预演 healing 的正是这种「卡片可点、弹窗为空」的错位。
      void workspace.reloadWorkspaceState({ background: true });
    }
    return { cacheState: cacheState.value };
  }

  // 自动拉取：git 来源、更新预演读成、缓存缺失或过期，且拉取没被取消/失败过。
  // 强制刷新是用户明确要求的，不看新鲜度。
  function pullNeeded(
    source: SkillSourceConfigView,
    pull: SourceAssociatedPull,
    state: SkillSourceCacheState | null,
  ): boolean {
    if (source.type !== "git" || state === null) return false;
    if (pull === "force") return true;
    if (state === SkillSourceCacheState.SkillSourceCacheFresh) return false;
    return pullDismissedNote.value === null;
  }

  // 拉取没有拿到内容。有本地缓存：内容留着，留下说明；还没有缓存：没有内容
  // 可看，交给整窗的取消态/错误态。
  function settlePull(reason: string, wasCancelled: boolean) {
    if (cacheState.value === SkillSourceCacheState.SkillSourceCacheMissing) {
      if (wasCancelled) cancelled.value = true;
      else error.value = `拉取最新内容失败：${reason}`;
      return;
    }
    pullDismissedNote.value = wasCancelled
      ? "已取消拉取，当前显示的是本地缓存。"
      : `拉取最新内容失败：${reason} 当前显示的是本地缓存。`;
  }

  async function pullThenReread(
    source: SkillSourceConfigView,
    token: number,
    pull: SourceAssociatedPull,
  ) {
    pulling.value = true;
    forcePulling.value = pull === "force";
    try {
      const refreshed = await refreshGitSkillSource(source.id);
      if (!loadGuard.isLatest(token)) return;
      if (refreshed.cancelled) {
        settlePull("已取消", true);
        return;
      }
    } catch (pullError) {
      if (!loadGuard.isLatest(token)) return;
      settlePull(extractErrorMessage(pullError, "拉取来源失败。"), false);
      return;
    } finally {
      if (loadGuard.isLatest(token)) {
        pulling.value = false;
        forcePulling.value = false;
      }
    }
    // 走到这里拉取成功：缓存已是新鲜的，被取消/失败留下的说明不再成立。
    if ((await readPreviews(source, token, true)) !== null) hooks.onContentReplaced?.();
  }

  // loadPreviews：预演的唯一入口。前台 = 打开、重试、强制刷新：清掉上一轮的
  // 提示，用本地缓存瞬间显示，读取在途才进加载态；后台 = 行内改动后的静默
  // 重读，不进加载态。读取之后按新鲜度决定要不要拉取。
  async function loadPreviews(options: { pull?: SourceAssociatedPull; background?: boolean } = {}) {
    const source = getSource();
    if (!source) return;
    const pull = options.pull ?? "auto";
    const background = options.background ?? false;
    const token = loadGuard.next();
    if (!background) {
      loading.value = true;
      error.value = null;
      cancelled.value = false;
      refreshError.value = null;
      pullDismissedNote.value = null;
      hooks.onForegroundLoad?.();
    }
    const read = await readPreviews(source, token, background);
    if (read === null) return;
    if (!background) loading.value = false;
    if (!pullNeeded(source, pull, read.cacheState)) return;
    await pullThenReread(source, token, pull);
  }

  function cancelFetch() {
    void cancelSkillSourceFetch().catch(() => {
      // 取消失败不阻断：后端请求会自行结束，结果按实际返回处理。
    });
  }

  function reset() {
    loadGuard.invalidate();
    loading.value = false;
    pulling.value = false;
    forcePulling.value = false;
    cancelled.value = false;
    error.value = null;
    updatePreview.value = null;
    removePreview.value = null;
    updateFailed.value = false;
    degradedReason.value = null;
    refreshError.value = null;
    pullDismissedNote.value = null;
  }

  return {
    loading,
    pulling,
    forcePulling,
    cancelled,
    error,
    updatePreview,
    removePreview,
    updateFailed,
    degradedReason,
    refreshError,
    pullWithoutContent,
    pullNotice,
    staleNotice,
    loadPreviews,
    cancelFetch,
    reset,
  };
}
