<script setup lang="ts">
import { computed, ref, watch } from "vue";
import DialogShell from "@shared/ui/DialogShell.vue";
import { vStickyShadow } from "@shared/ui/sticky-shadow";
import { ProviderApp } from "@bindings/reins/internal/agents/models";
import type {
  ProviderApplyPreview,
  ProviderView,
  ProvidersState,
} from "@bindings/reins/internal/providers/models";
import { extractErrorMessage } from "@shared/lib/errors";
import { createRequestGuard } from "@shared/lib/request-guard";
import { previewProviderApply } from "../../api";
import {
  appLabel,
  CODEX_RESTART_HINT,
  providerSyncInput,
} from "../../model";
import ModelSelectionList from "../ModelSelectionList.vue";
import ProviderDiffPreview from "../ProviderDiffPreview.vue";

type ProviderSyncDialogProps = {
  open: boolean;
  loading: boolean;
  provider: ProviderView;
  state: ProvidersState | null;
  // sync：更新已应用工具；apply：把新提供商批量应用到所选工具。
  mode?: "sync" | "apply";
  // 本次参与写入的工具（前置条件齐备的候选）；勾选结果对每个工具整体生效。
  targetApps: ProviderApp[];
  // 不参与本次写入的工具与原因（协议不兼容、未设 Key），在弹窗里说明去向。
  skipLines: string[];
  // 初始勾选：sync 取各工具已应用模型的并集，apply 取整个目录。
  initialSelectedIds: string[];
  // 父层确认写入失败时写入的错误文案，展示在本弹窗内。
  error?: string | null;
};

const props = withDefaults(defineProps<ProviderSyncDialogProps>(), {
  mode: "sync",
});

const emit = defineEmits<{
  close: [];
  confirm: [modelIds: string[]];
}>();

const selectedIds = ref<string[]>([]);
const previews = ref<ProviderApplyPreview[]>([]);
const previewLoading = ref(false);
const previewError = ref<string | null>(null);
// 请求编号：选择在请求返回前变化时，丢弃旧响应，避免旧 diff 回填。
const previewGuard = createRequestGuard();

// 父组件在打开时才挂载本弹窗，open 与 provider 在同一次更新里置位；首次
// 挂载时 open 已是 true 而 watch 不会触发，必须 immediate 做首次初始化。
watch(
  () => props.open,
  (open) => {
    previewGuard.invalidate();
    previewLoading.value = false;
    if (!open) {
      return;
    }
    selectedIds.value = [...props.initialSelectedIds];
    previews.value = [];
    previewError.value = null;
  },
  { immediate: true }
);

const targetsText = computed(() => props.targetApps.map(appLabel).join("、"));

// Codex 的模型目录由运行中的守护进程缓存，同步写入后同样要重启才生效。
const codexHint = computed(() =>
  props.targetApps.includes(ProviderApp.ProviderCodex) ? CODEX_RESTART_HINT : null
);

const modelSelectionItems = computed(() =>
  (props.provider.models ?? []).map((model) => ({
    id: model.id,
    name: model.label,
  })),
);

const modeLabel = computed(() => (props.mode === "apply" ? "应用" : "同步"));

const dialogTitle = computed(() =>
  props.mode === "apply"
    ? `应用 ${props.provider.label} 到所选工具`
    : `同步 ${props.provider.label} 的模型目录`,
);

const confirmLabel = computed(() => (props.mode === "apply" ? "确认应用" : "确认同步"));

const hintText = computed(() => {
  const prefix = `参与${modeLabel.value}：${targetsText.value}。`;
  const scope = props.mode === "apply" ? "所选工具" : "各工具";
  return `${prefix}勾选的模型会写入并保留在${scope}的本提供商条目里，未勾选的会被移除；${scope}的默认模型与思考等级保持当前值。`;
});

const selectionKey = computed(() =>
  JSON.stringify({
    provider: props.provider.id,
    apps: props.targetApps,
    models: [...selectedIds.value].sort(),
  }),
);

// 预览默认自动展开：打开弹窗、目标工具或模型选择变化都重新生成。
watch(
  [() => props.open, selectionKey],
  ([open]) => {
    if (open) {
      void runPreview();
    }
  },
  { immediate: true },
);

const canConfirm = computed(
  () =>
    !props.loading &&
    selectedIds.value.length > 0 &&
    previews.value.length > 0 &&
    !previewLoading.value,
);

async function runPreview() {
  // 空选择 / 无目标工具时没有可预览的内容：作废旧请求并清掉上一轮 diff，
  // 否则界面会继续展示与当前选择不一致的变更预览。
  if (
    !props.open ||
    !props.state ||
    props.targetApps.length === 0 ||
    selectedIds.value.length === 0
  ) {
    previewGuard.invalidate();
    previewLoading.value = false;
    previews.value = [];
    previewError.value = null;
    return;
  }
  const requestId = previewGuard.next();
  const key = selectionKey.value;
  previewLoading.value = true;
  previewError.value = null;
  try {
    const results = await Promise.all(
      props.targetApps.map((app) =>
        previewProviderApply(
          providerSyncInput(props.state!, props.provider, app, selectedIds.value),
        ),
      ),
    );
    if (!previewGuard.isLatest(requestId) || selectionKey.value !== key) {
      return;
    }
    previews.value = results;
  } catch (error) {
    if (!previewGuard.isLatest(requestId) || selectionKey.value !== key) {
      return;
    }
    previewError.value = extractErrorMessage(error, "生成预览失败。");
    previews.value = [];
  } finally {
    if (previewGuard.isLatest(requestId)) {
      previewLoading.value = false;
    }
  }
}

function confirm() {
  if (!canConfirm.value) {
    return;
  }
  emit("confirm", selectedIds.value);
}
</script>

<template>
  <DialogShell
    :open="open"
    dialog-class-name="providers-sync-dialog"
    :eyebrow="mode === 'apply' ? '应用到工具' : '同步到工具'"
    :title="dialogTitle"
    title-id="provider-sync-dialog-title"
    :close-disabled="loading"
    @close="$emit('close')"
  >
    <template #actions>
      <!-- 确认失败的回执跟在按钮旁边，操作行宽度不受文案长度影响 -->
      <p v-if="error" class="providers-apply-hint">{{ error }}</p>
      <button
        class="primary-button"
        :disabled="!canConfirm"
        type="button"
        @click="confirm"
      >
        {{ loading ? (mode === "apply" ? "应用中…" : "同步中…") : confirmLabel }}
      </button>
    </template>

    <div v-sticky-shadow class="dialog-sticky-toolbar providers-sync-toolbar">
      <p class="providers-section-hint">{{ hintText }}</p>
      <p v-if="skipLines.length > 0" class="providers-section-hint providers-sync-skips">
        未{{ mode === "apply" ? "应用" : "同步" }}：{{ skipLines.join("；") }}。
      </p>
      <p v-if="codexHint" class="providers-section-hint">{{ codexHint }}</p>
      <p class="providers-section-hint">变更预览会自动生成；确认前请先核对与当前选择一致的 diff。</p>
    </div>

    <ul v-if="selectedIds.length === 0" class="providers-blockers">
      <li>至少选择一个模型。</li>
    </ul>

    <ModelSelectionList
      v-if="open"
      v-model="selectedIds"
      :items="modelSelectionItems"
      :loading="loading"
      empty-text="该提供商还没有模型。"
    />

    <AppLoadError
      v-if="previewError"
      :message="previewError"
      :retrying="previewLoading"
      @retry="runPreview"
    />

    <div v-if="previews.length > 0 || previewLoading">
      <h4 class="providers-section-title">变更预览（密钥已脱敏）</h4>
      <p v-if="previewLoading" class="providers-section-hint">
        {{ previews.length > 0 ? "预览更新中…" : "生成预览中…" }}
      </p>
      <ProviderDiffPreview v-if="previews.length > 0" :previews="previews" />
    </div>
  </DialogShell>
</template>
