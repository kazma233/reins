<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import {
  getSkillPathContent,
  removeSkillPathEntry,
  removeSourceSync,
  updateSourceAssociated,
} from "../../api";
import { extractErrorMessage } from "@shared/lib/errors";
import ConfirmDialog from "@shared/ui/ConfirmDialog.vue";
import DialogShell from "@shared/ui/DialogShell.vue";
import { vStickyShadow } from "@shared/ui/sticky-shadow";
import PathStatusRow, { type PathStatus } from "../PathStatusRow.vue";
import {
  appliedDistribution,
  distributionFailure,
  skillLinkStateInfo,
} from "../../syncAssociations";
import { useSourceAssociatedPreview } from "../../composables/useSourceAssociatedPreview";
import { SkillPathEntryKind, SourceAssociatedSkipReason } from "../../types";
import type {
  SkillLinkAssociation,
  SkillSourceConfigView,
  SkillSyncItem,
  SourceSyncConflict,
} from "../../types";
import type { WorkspaceStateContext } from "../../composables/useWorkspaceState";

type SourceAssociatedDialogProps = {
  open: boolean;
  source: SkillSourceConfigView | null;
  workspace: WorkspaceStateContext;
};

// 单视图无模式：行 = 已关联路径（双预演并集），动作分三层粒度。
// - 开始更新：一次 update_source_associated，后端重算预演那份分发计划并落盘
// - 行移除 / 全部移除：remove_source_sync（目标集来自移除预演的指向判定）
// - 展开后单技能移除：remove_skill_path_entry（懒加载路径内容）
// 口径差异见 docs/context/2026-09-06-skills-sync-logic.md §5，不在前端抹平。
type RowOutcome = {
  tone: "success" | "failure";
  label: string;
  text: string;
};

type PathRow = {
  pathId: string;
  dir: string;
  counts: { add: number; remove: number; refresh: number } | null;
  skipped: boolean;
  statusLabel: string;
  conflicts: SourceSyncConflict[];
  removeLinks: SkillSyncItem[];
  outcome: RowOutcome | null;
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

const applying = ref(false);
// 每条路径最近一次操作的结果（更新 / 移除）；结果只挂在自己的路径行上，
// 底部不再设汇总提示栏。失败项保留原因文本在行内展开显示。
const rowOutcomes = ref<Record<string, RowOutcome>>({});

// 双预演的读取与 git 缓存的拉取编排：打开时用本地缓存瞬间显示，缓存过期再
// 后台拉取、拉完重读；取消或拉取失败都保留本地内容。
const {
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
  reset: resetPreviews,
} = useSourceAssociatedPreview(() => props.source, props.workspace, {
  // 新一轮前台读取：上一轮的结果不再对应屏幕上的内容。
  onForegroundLoad: () => {
    rowOutcomes.value = {};
  },
  // 拉取落地后预演被整体替换：展开中的行内容可能已过期。
  onContentReplaced: invalidateRowContent,
});

const expandedPaths = reactive<Record<string, boolean>>({});
const rowContent = reactive<Record<string, RowContent>>({});

const pendingRemoval = ref<PendingRemoval | null>(null);
const removing = ref(false);
const removalError = ref<string | null>(null);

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
      outcome: rowOutcomes.value[path.pathId] ?? null,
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
      outcome: rowOutcomes.value[path.pathId] ?? null,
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
const busy = computed(() => loading.value || pulling.value || applying.value);
// 整窗占位：前台读取在途且还没有任何预演可看，或首次拉取在途（还没有缓存）。
// 已有内容时强制刷新不换占位，读取结果原地替换。
const placeholder = computed(
  () => pullWithoutContent.value || (loading.value && !updatePreview.value && !removePreview.value),
);
const loadingText = computed(() => {
  if (pulling.value) {
    return forcePulling.value ? "正在强制拉取来源内容..." : "正在首次拉取来源内容...";
  }
  return "正在读取已关联路径...";
});

function skipLabel(reason: SourceAssociatedSkipReason): string {
  if (reason === SourceAssociatedSkipReason.SourceAssociatedSkipConflict) return "冲突跳过";
  if (reason === SourceAssociatedSkipReason.SourceAssociatedSkipAlias) return "别名跳过";
  return "";
}

function rowMeta(row: PathRow): string {
  if (row.outcome?.tone === "success") return row.outcome.text;
  if (row.counts) {
    return `新增 ${row.counts.add} · 净移除 ${row.counts.remove} · 刷新 ${row.counts.refresh}`;
  }
  return `移除 ${row.removeLinks.length} 个链接`;
}

function rowStatuses(row: PathRow): PathStatus[] {
  if (row.outcome || !row.skipped) return [];
  return [{ label: row.statusLabel, tone: "danger" }];
}

function rowOutcomeClass(outcome: RowOutcome): string {
  return outcome.tone === "success"
    ? "pill success-pill manager-path-row__outcome"
    : "pill danger-pill manager-path-row__outcome";
}

function rowFailureText(row: PathRow): string | null {
  return row.outcome?.tone === "failure" ? row.outcome.text : null;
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

// afterMutate：任何行内改动后的失效与刷新：行内容与双预演全部失效，后台
// 静默重演（计数原地更新，无闪烁），工作区状态后台重载。
async function afterMutate() {
  invalidateRowContent();
  void loadPreviews({ background: true });
  await props.workspace.reloadWorkspaceState({ background: true });
}

async function handleApply() {
  const source = props.source;
  if (!source || !updatePreview.value || busy.value || cancelled.value) return;
  const targets = applicableRows.value;
  if (targets.length === 0) return;

  applying.value = true;
  error.value = null;
  rowOutcomes.value = {};
  // 只回写这次尝试更新的路径；本来就被跳过的路径已在行里标明原因。
  const attempted = new Set(targets.map((row) => row.pathId));
  try {
    const units = await updateSourceAssociated(source.id);
    const nextOutcomes: Record<string, RowOutcome> = {};
    for (const unit of units ?? []) {
      if (!attempted.has(unit.pathId)) continue;
      const applied = appliedDistribution(unit);
      if (applied) {
        nextOutcomes[unit.pathId] = {
          tone: "success",
          label: "已更新",
          text: applied.summary,
        };
        continue;
      }
      const failure = distributionFailure(unit, { skipped: "已跳过", failed: "更新失败" });
      if (!failure) continue;
      nextOutcomes[unit.pathId] = { tone: "failure", ...failure };
    }
    rowOutcomes.value = nextOutcomes;
    await afterMutate();
  } catch (applyError) {
    error.value = extractErrorMessage(applyError, "更新失败。");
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

// 路径级移除失败只回写到该路径行；成功的路径随重演从列表消失，
// 列表收敛本身就是成功反馈。
async function removePathFromSource(pathId: string) {
  const source = props.source;
  if (!source) return;
  try {
    await removeSourceSync(source.id, [pathId]);
    delete rowOutcomes.value[pathId];
  } catch (removeError) {
    rowOutcomes.value[pathId] = {
      tone: "failure",
      label: "移除失败",
      text: extractErrorMessage(removeError, "移除失败。"),
    };
  }
}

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
        await removePathFromSource(row.pathId);
      }
    } else if (pending.kind === "path") {
      await removePathFromSource(pending.pathId);
    } else {
      const item = await removeSkillPathEntry(
        pending.pathId,
        pending.link.skillName,
        SkillPathEntryKind.SkillPathEntryLink,
      );
      rowOutcomes.value[pending.pathId] = {
        tone: "success",
        label: "已移除",
        text: `移除链接 ${item.skillName}`,
      };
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
      resetPreviews();
      rowOutcomes.value = {};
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
          v-if="pulling && source?.type === 'git'"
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
          @click="loadPreviews({ pull: 'force' })"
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

    <template v-if="placeholder">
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
        <p v-if="pullNotice" class="manager-sync-dialog__hint">{{ pullNotice }}</p>
        <p v-if="staleNotice" class="manager-sync-dialog__hint">{{ staleNotice }}</p>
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
            <template #status>
              <span
                v-if="row.outcome"
                :aria-label="`${row.outcome.label}：${row.outcome.text}`"
                :class="rowOutcomeClass(row.outcome)"
                role="status"
              >
                <svg
                  v-if="row.outcome.tone === 'success'"
                  aria-hidden="true"
                  focusable="false"
                  viewBox="0 0 16 16"
                >
                  <path d="M3.5 8.3 6.6 11.2 12.5 4.8" />
                </svg>
                {{ row.outcome.label }}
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
            <span
              v-if="rowFailureText(row)"
              class="manager-path-row__error"
            >
              {{ rowFailureText(row) }}
            </span>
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
