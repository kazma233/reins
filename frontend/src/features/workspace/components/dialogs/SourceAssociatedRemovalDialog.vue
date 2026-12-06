<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { previewSourceAssociatedRemoval, removeSourceSync } from "../../api";
import { extractErrorMessage } from "@shared/lib/errors";
import DialogShell from "@shared/ui/DialogShell.vue";
import { vStickyShadow } from "@shared/ui/sticky-shadow";
import { settleReceipt, syncRemoveReceipt, type SyncReceipt } from "../../syncAssociations";
import type { SkillSourceConfigView, SourceAssociatedRemovalPreview } from "../../types";
import type { WorkspaceStateContext } from "../../composables/useWorkspaceState";

type SourceAssociatedRemovalDialogProps = {
  open: boolean;
  source: SkillSourceConfigView | null;
  workspace: WorkspaceStateContext;
};

type RemoveReceipt = SyncReceipt & { pathId: string };

const props = defineProps<SourceAssociatedRemovalDialogProps>();
const emit = defineEmits<{ close: [] }>();

const loading = ref(false);
const removing = ref(false);
const error = ref<string | null>(null);
const preview = ref<SourceAssociatedRemovalPreview | null>(null);
const receipts = ref<RemoveReceipt[]>([]);

let loadToken = 0;

const paths = computed(() => preview.value?.paths ?? []);
const totalLinks = computed(() =>
  paths.value.reduce((sum, path) => sum + (path.links ?? []).length, 0),
);
const busy = computed(() => loading.value || removing.value);

async function loadPreview() {
  const source = props.source;
  if (!source) return;
  const token = ++loadToken;
  loading.value = true;
  error.value = null;
  preview.value = null;
  receipts.value = [];
  try {
    const next = await previewSourceAssociatedRemoval(source.id);
    if (token !== loadToken) return;
    preview.value = next;
  } catch (loadError) {
    if (token !== loadToken) return;
    error.value = extractErrorMessage(loadError, "读取来源移除预演失败。");
  } finally {
    if (token === loadToken) loading.value = false;
  }
}

async function handleRemove() {
  const source = props.source;
  if (!source || paths.value.length === 0) return;
  removing.value = true;
  error.value = null;
  receipts.value = [];
  try {
    for (const path of paths.value) {
      const receipt = await settleReceipt(
        () => removeSourceSync(source.id, [path.pathId]),
        syncRemoveReceipt,
        "移除失败。",
      );
      receipts.value.push({ pathId: path.pathId, ...receipt });
    }
    await props.workspace.reloadWorkspaceState({ background: true });
  } catch (reloadError) {
    error.value = extractErrorMessage(reloadError, "移除后刷新状态失败。");
  } finally {
    removing.value = false;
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
    eyebrow="来源移除"
    :title="`从已关联路径移除: ${source?.label ?? ''}`"
    title-id="source-associated-removal-title"
    @close="emit('close')"
  >
    <template #actions>
      <button class="secondary-button" :disabled="busy" type="button" @click="loadPreview">
        重新预演
      </button>
      <button
        class="danger-button"
        :disabled="busy || paths.length === 0"
        type="button"
        @click="handleRemove"
      >
        {{ removing ? "移除中..." : `移除 ${totalLinks} 个链接` }}
      </button>
    </template>

    <template v-if="loading">
      <div class="empty-state">正在扫描已关联路径...</div>
    </template>
    <template v-else-if="error">
      <div class="empty-state error-text">{{ error }}</div>
    </template>
    <template v-else-if="preview">
      <div v-sticky-shadow class="dialog-sticky-toolbar">
        <p class="manager-sync-dialog__hint">
          只删除解析后落在该来源根目录下的目录链接；来源目录、真实目录和普通文件不会被删除。
        </p>
      </div>
      <div v-if="paths.length === 0" class="empty-state">
        没有可移除的已关联链接。
      </div>
      <div v-else class="manager-stack">
        <div class="manager-skill-path-source__title">
          <span class="manager-skill-name">将移除 {{ totalLinks }} 个链接</span>
          <span class="manager-skill-note">涉及 {{ paths.length }} 条技能路径</span>
        </div>
        <section v-for="path in paths" :key="path.pathId" class="manager-skill-path-source">
          <header class="manager-skill-path-source__header">
            <div class="manager-skill-path-source__title">
              <span class="manager-skill-name">{{ path.pathId }}</span>
              <span class="manager-sync-target-link__path">{{ path.dir }}</span>
            </div>
          </header>
          <div
            v-for="link in path.links ?? []"
            :key="link.destinationPath"
            class="manager-skill-path-link"
          >
            <div class="manager-skill-path-link__main">
              <span class="manager-skill-name">{{ link.skillName }}</span>
              <span class="manager-sync-target-link__path">{{ link.destinationPath }}</span>
            </div>
          </div>
        </section>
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
