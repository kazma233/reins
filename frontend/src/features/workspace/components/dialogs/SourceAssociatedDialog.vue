<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import {
  cancelSkillSourceFetch,
  getSkillPathContent,
  previewSourceAssociatedRemoval,
  previewSourceAssociatedUpdate,
  refreshGitSkillSource,
  removeSkillPathEntry,
  removeSourceSync,
  syncSourceToPaths,
} from "../../api";
import { extractErrorMessage } from "@shared/lib/errors";
import ConfirmDialog from "@shared/ui/ConfirmDialog.vue";
import DialogShell from "@shared/ui/DialogShell.vue";
import { vStickyShadow } from "@shared/ui/sticky-shadow";
import PathStatusRow, { type PathStatus } from "../PathStatusRow.vue";
import {
  settleReceipt,
  skillLinkStateInfo,
  syncApplyReceipt,
  syncRemoveReceipt,
  type SyncReceipt,
} from "../../syncAssociations";
import { SkillPathEntryKind, SourceAssociatedSkipReason } from "../../types";
import type {
  SkillLinkAssociation,
  SkillSourceConfigView,
  SkillSyncItem,
  SourceAssociatedRemovalPreview,
  SourceAssociatedUpdatePreview,
  SourceSyncConflict,
  SyncSkillOption,
} from "../../types";
import type { WorkspaceStateContext } from "../../composables/useWorkspaceState";

type SourceAssociatedDialogProps = {
  open: boolean;
  source: SkillSourceConfigView | null;
  workspace: WorkspaceStateContext;
};

type ApplyReceipt = SyncReceipt & { pathId: string; seq: number };

// 单视图无模式：行 = 已关联路径（双预演并集），动作分三层粒度。
// - 开始更新：逐路径 sync_source_to_paths（计数/冲突来自 update 预演）
// - 行移除 / 全部移除：remove_source_sync（目标集来自移除预演的指向判定）
// - 展开后单技能移除：remove_skill_path_entry（懒加载路径内容）
// 口径差异见 docs/context/2026-09-06-skills-sync-logic.md §5，不在前端抹平。
type PathRow = {
  pathId: string;
  dir: string;
  counts: { add: number; remove: number; refresh: number } | null;
  skipped: boolean;
  statusLabel: string;
  conflicts: SourceSyncConflict[];
  removeLinks: SkillSyncItem[];
};

// 行展开内容的懒加载缓存：首次展开请求，行内改动后整体失效重读。
type RowContent = {
  loading: boolean;
  loaded: boolean;
  error: string | null;
  links: SkillLinkAssociation[];
};

// 三层移除共用的确认状态。
type PendingRemoval =
  | { kind: "all" }
  | { kind: "path"; pathId: string }
  | { kind: "skill"; pathId: string; link: SkillLinkAssociation };

const props = defineProps<SourceAssociatedDialogProps>();
const emit = defineEmits<{ close: [] }>();

const loading = ref(false);
const applying = ref(false);
const cancelled = ref(false);
const cancelRequested = ref(false);
// 标记当前在途的是「强制刷新」：拉取文案与常规预演区分，按钮共用 busy 锁。
const forceRefreshing = ref(false);
const error = ref<string | null>(null);
const updatePreview = ref<SourceAssociatedUpdatePreview | null>(null);
const removePreview = ref<SourceAssociatedRemovalPreview | null>(null);
// update 预演失败而移除预演可用（典型：本地来源目录被删）：降级为仅可移除。
const updateFailed = ref(false);
const removeFailed = ref(false);
const degradedReason = ref<string | null>(null);
// 后台静默重演失败：不抢主视图，软提示呈现。
const refreshError = ref<string | null>(null);
const receipts = ref<ApplyReceipt[]>([]);

const expandedPaths = reactive<Record<string, boolean>>({});
const rowContent = reactive<Record<string, RowContent>>({});

const pendingRemoval = ref<PendingRemoval | null>(null);
const removing = ref(false);
const removalError = ref<string | null>(null);

let loadToken = 0;
let receiptSeq = 0;

const rows = computed<PathRow[]>(() => {
  const removeByPath = new Map(
    (removePreview.value?.paths ?? []).map((path) => [path.pathId, path]),
  );
  const merged: PathRow[] = [];
  const seen = new Set<string>();
  for (const path of updatePreview.value?.paths ?? []) {
    seen.add(path.pathId);
    merged.push({
      pathId: path.pathId,
      dir: path.dir,
      counts: { add: path.addCount, remove: path.removeCount, refresh: path.refreshCount },
      skipped: path.skipReason !== SourceAssociatedSkipReason.$zero,
      statusLabel: skipLabel(path.skipReason),
      conflicts: path.conflicts ?? [],
      removeLinks: removeByPath.get(path.pathId)?.links ?? [],
    });
  }
  // 只在移除预演里出现的路径（指进来源但不匹配规则的链接）：也要可见，
  // 否则「全部移除」会清掉用户看不见的路径。
  for (const path of removePreview.value?.paths ?? []) {
    if (seen.has(path.pathId)) continue;
    merged.push({
      pathId: path.pathId,
      dir: path.dir,
      counts: null,
      skipped: false,
      statusLabel: "",
      conflicts: [],
      removeLinks: path.links ?? [],
    });
  }
  return merged;
});
// 零值表示这条路径可更新；alias / conflict 整条跳过（移除动作不受此限，
// 移除没有冲突概念，别名路径后端拒绝、前端禁用）。
const applicableRows = computed(() =>
  rows.value.filter((row) => !row.skipped && row.counts !== null),
);
const skippedRows = computed(() => rows.value.filter((row) => row.skipped));
const matchedSkills = computed<SyncSkillOption[]>(
  () => (updatePreview.value?.skills ?? []).filter((skill) => skill.matched),
);
const summary = computed(() => ({
  add: applicableRows.value.reduce((sum, row) => sum + row.counts!.add, 0),
  remove: applicableRows.value.reduce((sum, row) => sum + row.counts!.remove, 0),
  refresh: applicableRows.value.reduce((sum, row) => sum + row.counts!.refresh, 0),
}));
const totalRemoveLinks = computed(() =>
  rows.value.reduce((sum, row) => sum + row.removeLinks.length, 0),
);
const removableRowCount = computed(
  () => rows.value.filter((row) => row.removeLinks.length > 0).length,
);
const degraded = computed(() => updateFailed.value && !loading.value);
const warnings = computed(() => [
  ...(updatePreview.value?.warnings ?? []),
  ...(removePreview.value?.warnings ?? []),
]);
const busy = computed(() => loading.value || applying.value);
const loadingText = computed(() =>
  forceRefreshing.value ? "正在强制拉取并预演已关联路径..." : "正在拉取并预演已关联路径...",
);

function skipLabel(reason: SourceAssociatedSkipReason): string {
  if (reason === SourceAssociatedSkipReason.SourceAssociatedSkipConflict) return "冲突跳过";
  if (reason === SourceAssociatedSkipReason.SourceAssociatedSkipAlias) return "别名跳过";
  return "";
}

function rowMeta(row: PathRow): string {
  if (row.counts) {
    return `新增 ${row.counts.add} · 净移除 ${row.counts.remove} · 刷新 ${row.counts.refresh}`;
  }
  return `移除 ${row.removeLinks.length} 个链接`;
}

function rowStatuses(row: PathRow): PathStatus[] {
  if (!row.skipped) return [];
  return [{ label: row.statusLabel, tone: "danger" }];
}

function isExpanded(row: PathRow): boolean {
  return expandedPaths[row.pathId] === true;
}

function toggleRow(row: PathRow) {
  const next = !isExpanded(row);
  expandedPaths[row.pathId] = next;
  if (next) void ensureRowContent(row.pathId);
}

// ensureRowContent：行展开内容懒加载。已加载直接复用；失效走 invalidateRowContent。
async function ensureRowContent(pathId: string) {
  const sourceId = props.source?.id;
  if (!sourceId) return;
  const existing = rowContent[pathId];
  if (existing?.loading || existing?.loaded) return;
  rowContent[pathId] = { loading: true, loaded: false, error: null, links: [] };
  try {
    const content = await getSkillPathContent(pathId);
    const links = (content.links ?? []).filter((link) =>
      (link.matchedSourceIds ?? []).includes(sourceId),
    );
    rowContent[pathId] = { loading: false, loaded: true, error: null, links };
  } catch (loadError) {
    rowContent[pathId] = {
      loading: false,
      loaded: false,
      error: extractErrorMessage(loadError, "读取路径内容失败。"),
      links: [],
    };
  }
}

function rowContentOf(pathId: string): RowContent | null {
  return rowContent[pathId] ?? null;
}

function rowLinks(pathId: string): SkillLinkAssociation[] {
  return rowContent[pathId]?.links ?? [];
}

// invalidateRowContent：行内改动后展开内容全部失效；展开中的行立即重读。
function invalidateRowContent() {
  for (const key of Object.keys(rowContent)) delete rowContent[key];
  for (const row of rows.value) {
    if (isExpanded(row)) void ensureRowContent(row.pathId);
  }
}

// loadPreviews：预演的唯一入口。打开时并行加载双预演；行内动作后 background
// 静默重演（不进加载态、不清空当前视图，失败以 refreshError 呈现）。
// forcePull=true 先强制拉远端再预演（绕过 24 小时间隔）。
async function loadPreviews(opts: { forcePull?: boolean; background?: boolean } = {}) {
  const source = props.source;
  if (!source) return;
  const { forcePull = false, background = false } = opts;
  const token = ++loadToken;
  if (!background) {
    loading.value = true;
    forceRefreshing.value = forcePull;
    error.value = null;
    cancelled.value = false;
    refreshError.value = null;
    updatePreview.value = null;
    removePreview.value = null;
    updateFailed.value = false;
    removeFailed.value = false;
    degradedReason.value = null;
    receipts.value = [];
    cancelRequested.value = false;
  }
  try {
    if (!background && forcePull && source.type === "git") {
      const refreshed = await refreshGitSkillSource(source.id);
      if (token !== loadToken) return;
      if (refreshed.cancelled) {
        cancelled.value = true;
        return;
      }
    }

    // update 预演依赖来源发现（可能拉网）；remove 预演纯本地枚举。降级会话
    // 的后台刷新不再重试 update 侧（来源仍不可发现，重试只会重复报错）。
    let updateSettled: PromiseSettledResult<SourceAssociatedUpdatePreview> | null;
    let removeSettled: PromiseSettledResult<SourceAssociatedRemovalPreview>;
    if (background && updateFailed.value) {
      updateSettled = null;
      [removeSettled] = await Promise.allSettled([previewSourceAssociatedRemoval(source.id)]);
    } else {
      const [update, remove] = await Promise.allSettled([
        previewSourceAssociatedUpdate(source.id),
        previewSourceAssociatedRemoval(source.id),
      ]);
      updateSettled = update;
      removeSettled = remove;
    }
    if (token !== loadToken) return;

    // 首次 clone 被取消（无缓存可用）时如实呈现取消态，不当错误上报。
    if (updateSettled?.status === "rejected" && cancelRequested.value) {
      cancelled.value = true;
      return;
    }

    const failures: string[] = [];
    if (updateSettled) {
      if (updateSettled.status === "fulfilled") {
        updatePreview.value = updateSettled.value;
        updateFailed.value = false;
        degradedReason.value = null;
      } else {
        updateFailed.value = true;
        degradedReason.value = extractErrorMessage(updateSettled.reason, "来源不可发现。");
        failures.push(extractErrorMessage(updateSettled.reason, "读取来源更新预演失败。"));
      }
    }
    if (removeSettled.status === "fulfilled") {
      removePreview.value = removeSettled.value;
      removeFailed.value = false;
    } else {
      removeFailed.value = true;
      failures.push(extractErrorMessage(removeSettled.reason, "读取来源移除预演失败。"));
    }

    if (background) {
      refreshError.value =
        failures.length > 0 ? `后台刷新预演失败：${failures.join("；")} 再次改动或重开弹窗会重试。` : null;
      return;
    }
    // 双预演都失败：整体错误态，错误区内联「重试」重跑。
    if (!updatePreview.value && !removePreview.value) {
      error.value = failures.join("；") || "读取来源预演失败。";
      return;
    }
    // 预演落地后把面板的来源计数对齐现实：卡片上「管理关联」的
    // associatedPathCount 可能已过期（链接在应用外被改动），弹窗预演是
    // 权威口径——空预演 healing 的正是这种「卡片可点、弹窗为空」的错位。
    void props.workspace.reloadWorkspaceState({ background: true });
  } finally {
    if (token === loadToken) loading.value = false;
    forceRefreshing.value = false;
  }
}

function cancelFetch() {
  cancelRequested.value = true;
  void (async () => {
    try {
      await cancelSkillSourceFetch();
    } catch {
      // 取消失败不阻断：后端请求会自行结束，结果按实际返回处理。
    }
  })();
}

// afterMutate：任何行内改动后的失效与刷新：行内容与双预演全部失效，后台
// 静默重演（计数原地更新，无闪烁），工作区状态后台重载。
async function afterMutate() {
  invalidateRowContent();
  void loadPreviews({ background: true });
  await props.workspace.reloadWorkspaceState({ background: true });
}

async function handleApply() {
  const source = props.source;
  const currentPreview = updatePreview.value;
  if (!source || !currentPreview || busy.value || cancelled.value) return;
  const targets = applicableRows.value;
  if (targets.length === 0) return;

  applying.value = true;
  error.value = null;
  receipts.value = [];
  const skills = matchedSkills.value;
  const skillPaths = skills.map((skill) => skill.relativePath);
  try {
    for (const row of targets) {
      const receipt = await settleReceipt(
        () =>
          syncSourceToPaths({
            sourceId: source.id,
            skillPaths,
            pathIds: [row.pathId],
            overwriteExisting: false,
            sourceRoot: currentPreview.sourceRoot,
            skills,
          }),
        syncApplyReceipt,
        "更新失败。",
      );
      receipts.value.push({ pathId: row.pathId, seq: ++receiptSeq, ...receipt });
    }
    await afterMutate();
  } catch (reloadError) {
    error.value = extractErrorMessage(reloadError, "更新后刷新状态失败。");
  } finally {
    applying.value = false;
  }
}

function askRemoveAll() {
  if (busy.value || totalRemoveLinks.value === 0) return;
  removalError.value = null;
  pendingRemoval.value = { kind: "all" };
}

function askRemovePath(row: PathRow) {
  if (busy.value || row.skipped || row.removeLinks.length === 0) return;
  removalError.value = null;
  pendingRemoval.value = { kind: "path", pathId: row.pathId };
}

function askRemoveSkill(pathId: string, link: SkillLinkAssociation) {
  if (busy.value || removing.value) return;
  removalError.value = null;
  pendingRemoval.value = { kind: "skill", pathId, link };
}

function closeRemovalConfirm() {
  if (removing.value) return;
  pendingRemoval.value = null;
  removalError.value = null;
}

const removalTitle = computed(() => {
  const pending = pendingRemoval.value;
  if (!pending) return "";
  if (pending.kind === "all") return "全部移除";
  if (pending.kind === "path") return `移除路径关联: ${pending.pathId}`;
  return `移除链接: ${pending.link.skillName}`;
});

const removalDescription = computed(() => {
  const pending = pendingRemoval.value;
  if (!pending) return "";
  if (pending.kind === "all") {
    return `将从 ${removableRowCount.value} 条技能路径移除该来源的全部 ${totalRemoveLinks.value} 个目录链接。只删链接，来源目录、真实目录和普通文件不会被删除。`;
  }
  if (pending.kind === "path") {
    const row = rows.value.find((candidate) => candidate.pathId === pending.pathId);
    return `将移除该路径上指向本来源的 ${row?.removeLinks.length ?? 0} 个目录链接。只删链接，真实目录和普通文件不会被删除。`;
  }
  return `将删除「${pending.link.destinationPath}」的目录链接。单路径移除不是永久排除，「开始更新」仍会按来源规则装回。`;
});

async function confirmRemoval() {
  const pending = pendingRemoval.value;
  const source = props.source;
  if (!pending || !source || removing.value) return;
  removing.value = true;
  removalError.value = null;
  try {
    if (pending.kind === "all") {
      for (const row of rows.value) {
        if (row.removeLinks.length === 0) continue;
        const receipt = await settleReceipt(
          () => removeSourceSync(source.id, [row.pathId]),
          syncRemoveReceipt,
          "移除失败。",
        );
        receipts.value.push({ pathId: row.pathId, seq: ++receiptSeq, ...receipt });
      }
    } else if (pending.kind === "path") {
      const receipt = await settleReceipt(
        () => removeSourceSync(source.id, [pending.pathId]),
        syncRemoveReceipt,
        "移除失败。",
      );
      receipts.value.push({ pathId: pending.pathId, seq: ++receiptSeq, ...receipt });
    } else {
      const item = await removeSkillPathEntry(
        pending.pathId,
        pending.link.skillName,
        SkillPathEntryKind.SkillPathEntryLink,
      );
      receipts.value.push({
        pathId: pending.pathId,
        seq: ++receiptSeq,
        text: `移除链接 ${item.skillName}。`,
        failed: false,
      });
    }
    pendingRemoval.value = null;
    await afterMutate();
  } catch (confirmError) {
    // 确认弹窗内就地报错不关闭：用户能重试或取消。
    removalError.value = extractErrorMessage(confirmError, "移除失败。");
  } finally {
    removing.value = false;
  }
}

watch(
  () => [props.open, props.source?.id],
  ([open]) => {
    if (!open || !props.source) {
      loadToken += 1;
      updatePreview.value = null;
      removePreview.value = null;
      updateFailed.value = false;
      removeFailed.value = false;
      degradedReason.value = null;
      refreshError.value = null;
      receipts.value = [];
      error.value = null;
      cancelled.value = false;
      for (const key of Object.keys(expandedPaths)) delete expandedPaths[key];
      for (const key of Object.keys(rowContent)) delete rowContent[key];
      return;
    }
    void loadPreviews();
  },
);
</script>

<template>
  <DialogShell
    :open="open"
    :close-disabled="busy"
    dialog-class-name="manager-import-dialog manager-sync-dialog"
    eyebrow="来源更新"
    :title="`更新已关联路径: ${source?.label ?? ''}`"
    title-id="source-associated-manage-title"
    @close="emit('close')"
  >
    <template #actions>
      <div class="dialog-actions__group">
        <button
          v-if="loading && source?.type === 'git'"
          class="secondary-button"
          type="button"
          @click="cancelFetch"
        >
          取消拉取
        </button>
        <button
          v-if="source?.type === 'git' && !degraded"
          class="secondary-button"
          :disabled="busy"
          type="button"
          @click="loadPreviews({ forcePull: true })"
        >
          强制刷新
        </button>
        <button
          v-if="!degraded"
          class="primary-button"
          :disabled="busy || cancelled || applicableRows.length === 0"
          type="button"
          @click="handleApply"
        >
          {{ applying ? "更新中..." : `开始更新 (${applicableRows.length})` }}
        </button>
      </div>
      <div class="dialog-actions__group dialog-actions__group--lead">
        <button
          class="danger-button"
          :disabled="busy || totalRemoveLinks === 0"
          type="button"
          @click="askRemoveAll"
        >
          全部移除 ({{ totalRemoveLinks }})
        </button>
      </div>
    </template>

    <template v-if="loading">
      <div class="empty-state">{{ loadingText }}</div>
    </template>
    <template v-else-if="cancelled">
      <div class="empty-state">
        已取消拉取，未执行更新。
        <button class="secondary-button" type="button" @click="loadPreviews()">重试</button>
      </div>
    </template>
    <template v-else-if="error">
      <div class="empty-state">
        <span class="error-text">{{ error }}</span>
        <button class="secondary-button" type="button" @click="loadPreviews()">重试</button>
      </div>
    </template>
    <template v-else-if="updatePreview || removePreview">
      <div v-sticky-shadow class="dialog-sticky-toolbar">
        <p v-if="degraded" class="manager-sync-dialog__hint error-text">
          无法发现来源内容：{{ degradedReason }} 已降级为仅可移除，更新动作不可用。
        </p>
        <template v-else>
          <p class="manager-sync-dialog__hint">
            按来源的匹配规则收敛已关联路径：新增 {{ summary.add }}、净移除 {{ summary.remove }}、刷新
            {{ summary.refresh }}。冲突路径整条跳过，其余路径仍会更新。
          </p>
          <p v-if="skippedRows.length > 0" class="manager-skill-note">
            跳过的路径不会被覆盖；请到对应技能路径的「管理技能」里处理冲突。
          </p>
        </template>
      </div>

      <div v-if="rows.length === 0" class="empty-state">
        这个来源还没有已关联路径。请到对应技能路径的「管理技能」里添加。
      </div>
      <div v-else class="manager-stack">
        <div class="manager-skill-path-source__title">
          <span class="manager-skill-name">关联路径 {{ rows.length }} 条</span>
          <span v-if="!degraded" class="manager-skill-note">
            将更新 {{ applicableRows.length }} 条，跳过 {{ skippedRows.length }} 条
          </span>
          <span v-else class="manager-skill-note">
            将移除 {{ totalRemoveLinks }} 个链接，涉及 {{ removableRowCount }} 条路径
          </span>
        </div>
        <div v-for="row in rows" :key="row.pathId" class="manager-source-associated-row">
          <PathStatusRow
            :aria-controls="`source-associated-body-${row.pathId}`"
            :aria-expanded="isExpanded(row)"
            :divider="false"
            :interactive="true"
            :meta="rowMeta(row)"
            :statuses="rowStatuses(row)"
            :subtitle="row.dir"
            :title="row.pathId"
            @activate="toggleRow(row)"
          >
            <template #leading>
              <span
                :class="`manager-skill-path-source__chevron${isExpanded(row) ? ' is-open' : ''}`"
                aria-hidden="true"
                @click="toggleRow(row)"
              >
                <svg focusable="false" viewBox="0 0 24 24"><path d="M9 6l6 6-6 6z" /></svg>
              </span>
            </template>
            <template #actions>
              <button
                class="danger-button manager-skill-path-link__remove"
                :disabled="busy || row.skipped || row.removeLinks.length === 0"
                type="button"
                @click="askRemovePath(row)"
              >
                移除
              </button>
            </template>
          </PathStatusRow>
          <div
            v-if="isExpanded(row)"
            :id="`source-associated-body-${row.pathId}`"
            class="manager-skill-path-source__body manager-source-associated-row__body"
          >
            <p v-if="rowContentOf(row.pathId)?.error" class="error-text">
              {{ rowContentOf(row.pathId)?.error }}
              <button class="secondary-button" type="button" @click="ensureRowContent(row.pathId)">
                重试
              </button>
            </p>
            <div v-else-if="rowContentOf(row.pathId)?.loading" class="empty-state">
              正在读取路径内容...
            </div>
            <template v-else-if="rowContentOf(row.pathId)?.loaded">
              <div v-if="rowLinks(row.pathId).length === 0" class="empty-state">
                这个路径还没有该来源的技能。
              </div>
              <div
                v-for="link in rowLinks(row.pathId)"
                :key="link.destinationPath"
                class="manager-skill-path-link"
              >
                <div class="manager-skill-path-link__main">
                  <span class="manager-skill-name">{{ link.skillName }}</span>
                  <span
                    :class="`manager-sync-target-link__state manager-sync-target-link__state--${skillLinkStateInfo(link.state).tone}`"
                  >
                    {{ skillLinkStateInfo(link.state).label }}
                  </span>
                  <span class="manager-sync-target-link__path">{{ link.sourcePath }}</span>
                </div>
                <button
                  class="danger-button manager-skill-path-link__remove"
                  :disabled="busy || row.skipped"
                  type="button"
                  @click="askRemoveSkill(row.pathId, link)"
                >
                  移除
                </button>
              </div>
            </template>
          </div>
        </div>
      </div>

      <div v-if="warnings.length > 0" class="manager-skill-path-pending">
        <span class="manager-skill-path-pending__label">警告</span>
        <p v-for="warning in warnings" :key="warning" class="manager-skill-description">{{ warning }}</p>
      </div>
      <div v-if="refreshError" class="manager-skill-path-pending">
        <span class="manager-skill-path-pending__label">提示</span>
        <p class="manager-skill-description">{{ refreshError }}</p>
      </div>
      <div v-if="receipts.length > 0" class="manager-skill-path-receipts" role="status">
        <p
          v-for="receipt in receipts"
          :key="receipt.seq"
          :class="`manager-sync-result${receipt.failed ? ' manager-sync-result--failed' : ''}`"
        >
          <strong>{{ receipt.pathId }}</strong>：{{ receipt.text }}
        </p>
      </div>
    </template>

    <ConfirmDialog
      :open="pendingRemoval !== null"
      :loading="removing"
      :error="removalError"
      :title="removalTitle"
      :description="removalDescription"
      confirm-label="移除"
      title-id="source-associated-removal-confirm"
      @close="closeRemovalConfirm"
      @confirm="confirmRemoval"
    />
  </DialogShell>
</template>
