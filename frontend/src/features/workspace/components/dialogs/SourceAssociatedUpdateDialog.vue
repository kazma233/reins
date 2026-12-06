<script setup lang="ts">
import { computed, ref, watch } from "vue";
import {
  cancelSkillSourceFetch,
  previewSourceAssociatedUpdate,
  refreshGitSkillSource,
  syncSourceToPaths,
} from "../../api";
import { extractErrorMessage } from "@shared/lib/errors";
import DialogShell from "@shared/ui/DialogShell.vue";
import { vStickyShadow } from "@shared/ui/sticky-shadow";
import PathStatusRow, { type PathStatus } from "../PathStatusRow.vue";
import { settleReceipt, syncApplyReceipt, type SyncReceipt } from "../../syncAssociations";
import { SourceAssociatedSkipReason } from "../../types";
import type {
  SkillSourceConfigView,
  SourceAssociatedUpdatePath,
  SourceAssociatedUpdatePreview,
  SyncSkillOption,
} from "../../types";
import type { WorkspaceStateContext } from "../../composables/useWorkspaceState";

type SourceAssociatedUpdateDialogProps = {
  open: boolean;
  source: SkillSourceConfigView | null;
  workspace: WorkspaceStateContext;
};

type ApplyReceipt = SyncReceipt & { pathId: string };

const props = defineProps<SourceAssociatedUpdateDialogProps>();
const emit = defineEmits<{ close: [] }>();

const loading = ref(false);
const applying = ref(false);
const cancelled = ref(false);
const cancelRequested = ref(false);
const error = ref<string | null>(null);
const preview = ref<SourceAssociatedUpdatePreview | null>(null);
const receipts = ref<ApplyReceipt[]>([]);

let loadToken = 0;

const paths = computed(() => preview.value?.paths ?? []);
// 零值表示这条路径可执行；alias / conflict 整条跳过。
const applicablePaths = computed(
  () => paths.value.filter((path) => path.skipReason === SourceAssociatedSkipReason.$zero),
);
const skippedPaths = computed(
  () => paths.value.filter((path) => path.skipReason !== SourceAssociatedSkipReason.$zero),
);
const matchedSkills = computed<SyncSkillOption[]>(
  () => (preview.value?.skills ?? []).filter((skill) => skill.matched),
);
const summary = computed(() => ({
  add: applicablePaths.value.reduce((sum, path) => sum + path.addCount, 0),
  remove: applicablePaths.value.reduce((sum, path) => sum + path.removeCount, 0),
  refresh: applicablePaths.value.reduce((sum, path) => sum + path.refreshCount, 0),
}));
const busy = computed(() => loading.value || applying.value);

function skipLabel(path: SourceAssociatedUpdatePath): string {
  if (path.skipReason === SourceAssociatedSkipReason.SourceAssociatedSkipConflict) return "冲突跳过";
  if (path.skipReason === SourceAssociatedSkipReason.SourceAssociatedSkipAlias) return "别名跳过";
  return "";
}

function pathStatuses(path: SourceAssociatedUpdatePath): PathStatus[] {
  // 默认态（将更新）由弹窗头部汇总文案承载，行内只标记差异，避免逐条重复。
  if (path.skipReason === SourceAssociatedSkipReason.$zero) return [];
  return [{ label: skipLabel(path), tone: "danger" }];
}

function pathMeta(path: SourceAssociatedUpdatePath): string {
  return `新增 ${path.addCount} · 净移除 ${path.removeCount} · 刷新 ${path.refreshCount}`;
}

async function loadPreview() {
  const source = props.source;
  if (!source) return;
  const token = ++loadToken;
  loading.value = true;
  error.value = null;
  cancelled.value = false;
  preview.value = null;
  receipts.value = [];
  cancelRequested.value = false;
  try {
    if (source.type === "git") {
      const refreshed = await refreshGitSkillSource(source.id);
      if (token !== loadToken) return;
      if (refreshed.cancelled) {
        cancelled.value = true;
        return;
      }
    }
    const next = await previewSourceAssociatedUpdate(source.id);
    if (token !== loadToken) return;
    preview.value = next;
  } catch (loadError) {
    if (token !== loadToken) return;
    if (cancelRequested.value) {
      cancelled.value = true;
      return;
    }
    error.value = extractErrorMessage(loadError, "读取来源更新预演失败。");
  } finally {
    if (token === loadToken) loading.value = false;
  }
}

async function cancelFetch() {
  cancelRequested.value = true;
  try {
    await cancelSkillSourceFetch();
  } catch {
    // 取消失败不阻断：后端请求会自行结束，结果按实际返回处理。
  }
}

async function handleApply() {
  const source = props.source;
  const currentPreview = preview.value;
  if (!source || !currentPreview || applicablePaths.value.length === 0) return;

  applying.value = true;
  error.value = null;
  receipts.value = [];
  const skills = matchedSkills.value;
  const skillPaths = skills.map((skill) => skill.relativePath);
  try {
    for (const path of applicablePaths.value) {
      const receipt = await settleReceipt(
        () =>
          syncSourceToPaths({
            sourceId: source.id,
            skillPaths,
            pathIds: [path.pathId],
            overwriteExisting: false,
            sourceRoot: currentPreview.sourceRoot,
            skills,
          }),
        syncApplyReceipt,
        "更新失败。",
      );
      receipts.value.push({ pathId: path.pathId, ...receipt });
    }
    await props.workspace.reloadWorkspaceState({ background: true });
  } catch (reloadError) {
    error.value = extractErrorMessage(reloadError, "更新后刷新状态失败。");
  } finally {
    applying.value = false;
  }
}

watch(
  () => [props.open, props.source?.id],
  ([open]) => {
    if (!open || !props.source) {
      loadToken += 1;
      preview.value = null;
      receipts.value = [];
      error.value = null;
      cancelled.value = false;
      return;
    }
    void loadPreview();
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
    title-id="source-associated-update-title"
    @close="emit('close')"
  >
    <template #actions>
      <button
        v-if="loading && source?.type === 'git'"
        class="secondary-button"
        type="button"
        @click="cancelFetch"
      >
        取消拉取
      </button>
      <button
        class="secondary-button"
        :disabled="busy"
        type="button"
        @click="loadPreview"
      >
        重新预演
      </button>
      <button
        class="primary-button"
        :disabled="busy || cancelled || applicablePaths.length === 0"
        type="button"
        @click="handleApply"
      >
        {{ applying ? "更新中..." : `开始更新 (${applicablePaths.length})` }}
      </button>
    </template>

    <template v-if="loading">
      <div class="empty-state">正在拉取并预演已关联路径...</div>
    </template>
    <template v-else-if="cancelled">
      <div class="empty-state">已取消拉取，未执行更新。可以稍后重新预演。</div>
    </template>
    <template v-else-if="error">
      <div class="empty-state error-text">{{ error }}</div>
    </template>
    <template v-else-if="preview">
      <div v-sticky-shadow class="dialog-sticky-toolbar">
        <p class="manager-sync-dialog__hint">
          按来源的匹配规则收敛已关联路径：新增 {{ summary.add }}、净移除 {{ summary.remove }}、刷新 {{ summary.refresh }}。
          冲突路径整条跳过，其余路径仍会更新。
        </p>
        <p v-if="skippedPaths.length > 0" class="manager-skill-note">
          跳过的路径不会被覆盖；请到对应技能路径的「管理技能」里处理冲突。
        </p>
      </div>
      <div v-if="paths.length === 0" class="empty-state">
        这个来源还没有已关联路径。请到对应技能路径的「管理技能」里添加。
      </div>
      <div v-else class="manager-stack">
        <div class="manager-skill-path-source__title">
          <span class="manager-skill-name">关联路径 {{ paths.length }} 条</span>
          <span class="manager-skill-note">将更新 {{ applicablePaths.length }} 条，跳过 {{ skippedPaths.length }} 条</span>
        </div>
        <PathStatusRow
          v-for="path in paths"
          :key="path.pathId"
          :meta="pathMeta(path)"
          :statuses="pathStatuses(path)"
          :subtitle="path.dir"
          :title="path.pathId"
        >
          <div v-if="(path.conflicts ?? []).length > 0" class="manager-delete-confirm-list">
            <div
              v-for="(conflict, index) in path.conflicts ?? []"
              :key="`${conflict.skillName}-${index}`"
              class="manager-import-skill-row manager-import-skill-row--readonly"
            >
              <div class="manager-skill-headline">
                <div class="manager-skill-headline__meta">
                  <span class="manager-skill-name">{{ conflict.skillName }}</span>
                  <span class="manager-skill-updated">{{ conflict.pathId }}</span>
                </div>
                <span class="pill danger-pill">{{ conflict.existingKind }}</span>
              </div>
              <p class="manager-skill-description">{{ conflict.detail }}</p>
            </div>
          </div>
        </PathStatusRow>
      </div>
      <div v-if="(preview.warnings ?? []).length > 0" class="manager-skill-path-pending">
        <span class="manager-skill-path-pending__label">警告</span>
        <p v-for="warning in preview.warnings ?? []" :key="warning" class="manager-skill-description">{{ warning }}</p>
      </div>
      <div v-if="receipts.length > 0" class="manager-skill-path-receipts" role="status">
        <p
          v-for="receipt in receipts"
          :key="receipt.pathId"
          :class="`manager-sync-result${receipt.failed ? ' manager-sync-result--failed' : ''}`"
        >
          <strong>{{ receipt.pathId }}</strong>：{{ receipt.text }}
        </p>
      </div>
    </template>
  </DialogShell>
</template>
