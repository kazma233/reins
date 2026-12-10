<script setup lang="ts">
import { computed, ref, watch } from "vue";
import DialogShell from "@shared/ui/DialogShell.vue";
import AppLoadError from "@shared/ui/AppLoadError.vue";
import { extractErrorMessage } from "@shared/lib/errors";
import { createRequestGuard } from "@shared/lib/request-guard";
import { previewProviderApply } from "../../api";
import { ProviderApp } from "@bindings/reins/internal/agents/models";
import {
  type ApplyProviderInput,
  type ProviderApplyPreview,
  type ProviderView,
  type ProvidersState,
  type ReasoningLevel,
} from "@bindings/reins/internal/providers/models";
import {
  appLabel,
  applyBlockers,
  CODEX_RESTART_HINT,
  findAppState,
  initialApplySelection,
  providerApplyInput,
  unwrittenModelFieldsText,
} from "../../model";
import ModelSelectionList from "../ModelSelectionList.vue";
import ProviderDiffPreview from "../ProviderDiffPreview.vue";

type ProviderApplyDialogProps = {
  open: boolean;
  loading: boolean;
  app: ProviderApp;
  provider: ProviderView;
  state: ProvidersState | null;
  // 父层确认应用失败时写入的错误文案，展示在本弹窗内。
  error?: string | null;
};

const props = defineProps<ProviderApplyDialogProps>();

const emit = defineEmits<{
  close: [];
  confirm: [input: ApplyProviderInput];
}>();

const selectedModelIds = ref<string[]>([]);
// 默认模型 / 档位只作为当前工具配置的保留值随应用回写，弹窗不提供修改入口。
const defaultModelId = ref("");
const defaultReasoningLevel = ref<ReasoningLevel | null>(null);
const preview = ref<ProviderApplyPreview | null>(null);
const previewLoading = ref(false);
// 预览失败的重试入口就在原位，错误文案不必随着下一次成功消失得无影无踪。
const previewError = ref<string | null>(null);
// 请求编号：输入在请求返回前变化时，丢弃旧响应，避免旧 diff 回填。
const previewGuard = createRequestGuard();

// 父组件在打开时才挂载本弹窗，且 open 与 app/providerId 在同一次更新里置位，
// 首次挂载时 open 已是 true 而 watch 不会触发；必须 immediate 才能做首次初始化。
watch(
  () => props.open,
  (open) => {
    // 打开/关闭都作废上一轮预览请求，旧响应不能落到新一次的弹窗里。
    previewGuard.invalidate();
    previewLoading.value = false;
    if (!open) {
      return;
    }
    preview.value = null;
    previewError.value = null;
    const selection = initialApplySelection(
      findAppState(props.state, props.app),
      props.provider
    );
    selectedModelIds.value = selection.modelIds;
    defaultModelId.value = selection.defaultModelId;
    defaultReasoningLevel.value = selection.defaultReasoningLevel;
  },
  { immediate: true }
);

const appState = computed(() => findAppState(props.state, props.app));
// additive 工具的档位与供应商无关：跟随「工具配置」里的工具级默认设置，
// 弹窗内不提供档位控件，也不做模型交集。appState 缺失按非 additive 处理
// （弹窗只能从工具卡片打开，实际不可达；模板提示与档位分支共用此判定）。
const isAdditive = computed(() => appState.value?.additive ?? false);
// 该工具不写入的模型元数据提示；无此类字段时为 null 不展示。
const unwrittenFieldsText = computed(() =>
  appState.value ? unwrittenModelFieldsText(appState.value) : null
);

// 只有 Codex 需要重启提示（其余工具新进程直接读到新配置）；弹窗组件在
// 切换目标工具时被复用（父层 v-if 只判空不卸载），必须响应式求值。
const codexRestartHint = computed(() =>
  props.app === ProviderApp.ProviderCodex ? CODEX_RESTART_HINT : null
);

const blockers = computed(() =>
  appState.value ? applyBlockers(appState.value, props.provider, selectedModelIds.value) : []
);

const modelSelectionItems = computed(() =>
  (props.provider.models ?? []).map((model) => ({
    id: model.id,
    name: model.label,
  })),
);

// 模型选择由共享列表整体回写；默认模型仍要保证在已选集合里。
watch(
  selectedModelIds,
  (ids) => {
    if (ids.length === 0) {
      defaultModelId.value = "";
      return;
    }
    if (!ids.includes(defaultModelId.value)) {
      defaultModelId.value = ids[0];
    }
  },
  { deep: true },
);

// 弹窗只组装原始选择状态；档位与候选的叠加规则在 providerApplyInput 一处。
function currentInput(): ApplyProviderInput {
  return providerApplyInput(appState.value, props.provider, props.app, {
    modelIds: selectedModelIds.value,
    defaultModelId: defaultModelId.value,
    defaultReasoningLevel: defaultReasoningLevel.value,
  });
}

// 分区顺序固定，JSON 串即可当作预览与当前输入的等价判定。
const currentInputKey = computed(() => JSON.stringify(currentInput()));

// 预览默认自动展开：打开弹窗或任意输入变化都重新生成，不再提供按钮。
watch(
  [() => props.open, currentInputKey],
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
    blockers.value.length === 0 &&
    preview.value !== null &&
    !previewLoading.value,
);

async function runPreview() {
  if (!props.open) {
    return;
  }
  const requestId = previewGuard.next();
  const inputKey = currentInputKey.value;
  previewLoading.value = true;
  previewError.value = null;
  try {
    const result = await previewProviderApply(currentInput());
    // 请求期间选择又变了：旧结果不能回填成「当前预览」。
    if (!previewGuard.isLatest(requestId) || currentInputKey.value !== inputKey) {
      return;
    }
    preview.value = result;
  } catch (error) {
    if (!previewGuard.isLatest(requestId) || currentInputKey.value !== inputKey) {
      return;
    }
    // 后端错误经 extractErrorMessage 归一（Error 与字符串形态都能透出原因）。
    previewError.value = extractErrorMessage(error, "生成预览失败。");
    preview.value = null;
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
  emit("confirm", currentInput());
}


</script>

<template>
  <DialogShell
    :open="open"
    dialog-class-name="providers-apply-dialog"
    eyebrow="应用到工具"
    :title="`应用 ${provider.label} 到 ${appLabel(app)}`"
    title-id="provider-apply-dialog-title"
    :close-disabled="loading"
    @close="$emit('close')"
  >
    <template #actions>
      <!-- 确认应用失败的回执跟在按钮旁边；预览失败是有重试入口的状态，留在预览位置 -->
      <p v-if="error" class="providers-apply-hint">{{ error }}</p>
      <button
        class="primary-button"
        :disabled="!canConfirm"
        type="button"
        @click="confirm"
      >
        {{ loading ? "应用中…" : "确认应用" }}
      </button>
    </template>

    <div class="providers-form-grid providers-form-grid--full">
      <p class="providers-section-hint">
        {{
          isAdditive
            ? "该工具支持多个聚合提供商并存，本次应用只新增/更新本提供商的条目。"
            : "该工具只保留一个活动聚合提供商，本次应用会替换旧提供商的配置。"
        }}
      </p>

      <p v-if="unwrittenFieldsText" class="providers-section-hint providers-unwritten-fields">
        {{ unwrittenFieldsText }}
      </p>

      <p v-if="codexRestartHint" class="providers-section-hint">{{ codexRestartHint }}</p>

      <ul v-if="blockers.length > 0" class="providers-blockers">
        <li v-for="blocker in blockers" :key="blocker">{{ blocker }}</li>
      </ul>

      <ModelSelectionList
        v-if="open"
        v-model="selectedModelIds"
        :items="modelSelectionItems"
        :loading="loading"
        empty-text="该提供商还没有模型。"
      />

      <p class="providers-section-hint">
        本次只更新模型选择，不改默认模型与默认思考等级；需要切换默认设置请到「工具配置」。
      </p>

      <AppLoadError
        v-if="previewError"
        :message="previewError"
        :retrying="previewLoading"
        @retry="runPreview"
      />

      <div v-if="preview || previewLoading">
        <h4 class="providers-section-title">变更预览（密钥已脱敏）</h4>
        <p v-if="previewLoading" class="providers-section-hint">
          {{ preview ? "预览更新中…" : "生成预览中…" }}
        </p>
        <ProviderDiffPreview v-if="preview" :previews="[preview]" />
      </div>
    </div>
  </DialogShell>
</template>
