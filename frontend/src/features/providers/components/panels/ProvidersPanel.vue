<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import ConfirmDialog from "@shared/ui/ConfirmDialog.vue";
import AppCard from "@shared/ui/AppCard.vue";
import AppFieldError from "@shared/ui/AppFieldError.vue";
import AppInfoTip from "@shared/ui/AppInfoTip.vue";
import AppInput from "@shared/ui/AppInput.vue";
import AppLoadError from "@shared/ui/AppLoadError.vue";
import AppResultBadge from "@shared/ui/AppResultBadge.vue";
import AppTooltip from "@shared/ui/AppTooltip.vue";
import { extractErrorMessage } from "@shared/lib/errors";
import { applyProviderToApp, deleteProvider, upsertProvider } from "../../api";
import {
  appLabel,
  providerAppliedApps,
  formFromProvider,
  formToInput,
  hasApiKey,
  initialSyncSelection,
  protocolLabel,
  providerSyncApps,
  providerSyncInput,
  providerSyncResultText,
  providerSyncTargets,
  emptyProviderForm,
  validateProviderForm,
  type ProviderFormState,
  type ProviderSyncTargets,
} from "../../model";
import type { ProviderApp } from "@bindings/reins/internal/agents/models";
import { useProvidersAction, type RunProvidersActionOptions } from "../../composables/useProvidersAction";
import { useProviderApplyDialog } from "../../composables/useProviderApplyDialog";
import {
  ProviderWriteMode,
  type ProvidersState,
} from "@bindings/reins/internal/providers/models";
import ProviderApplyDialog from "../dialogs/ProviderApplyDialog.vue";
import ProviderApplyTargetDialog from "../dialogs/ProviderApplyTargetDialog.vue";
import ProviderEditDialog from "../dialogs/ProviderEditDialog.vue";
import ProviderSyncDialog from "../dialogs/ProviderSyncDialog.vue";

type ProvidersPanelProps = {
  state: ProvidersState | null;
  error: string | null;
  loadingState: boolean;
  runningAction: boolean;
  runAction: <T>(options: RunProvidersActionOptions<T>) => Promise<void>;
};

// 面板只消费根组件下传的状态与操作，不再自建或全局取数。
// Vue 3.5 响应式解构：模板与脚本都用短名，且保持对 props 的响应。
const {
  state,
  error,
  loadingState,
  runningAction,
  runAction: runProvidersAction,
} = defineProps<ProvidersPanelProps>();
const emit = defineEmits<{ retry: []; openTools: [app: ProviderApp]; closeTools: [] }>();

const providerQuery = ref("");
const filteredProviders = computed(() => {
  const query = providerQuery.value.trim().toLowerCase();
  const providers = state?.providers ?? [];
  if (!query) {
    return providers;
  }
  return providers.filter((provider) =>
    [provider.label, provider.id, provider.baseUrl, protocolLabel(provider.protocol)]
      .join(" ")
      .toLowerCase()
      .includes(query),
  );
});

const editOpen = ref(false);
const editKeyPresent = ref(false);
// 新增流程分两步：step 1 服务商元数据，保存后进入 step 2 模型目录。
const editCreating = ref(false);
const editStep = ref<1 | 2>(1);
const form = reactive<ProviderFormState>(emptyProviderForm());
const deleteDialog = reactive({ open: false, providerId: "", providerLabel: "" });
const deleteError = ref<string | null>(null);
// 同步结果常驻在卡片内直到下次同步：异步任务结束后没有其他反馈位置。
const syncResults = reactive<
  Record<string, { message: string; tone: "body" | "danger" }>
>({});
// 写入弹窗：sync 更新已应用工具，apply 把提供商批量应用到所选工具。
type SyncMode = "sync" | "apply";
const syncDialog = reactive<{
  open: boolean;
  providerId: string;
  mode: SyncMode;
  targetApps: ProviderApp[];
  skipLines: string[];
  initialSelectedIds: string[];
}>({
  open: false,
  providerId: "",
  mode: "sync",
  targetApps: [],
  skipLines: [],
  initialSelectedIds: [],
});
const syncError = ref<string | null>(null);
// 应用分两步：先选目标工具（ProviderApplyTargetDialog），再进入单工具
// 应用弹窗选择模型（默认设置已移到工具配置）。
const applyTargetDialog = reactive({ open: false, providerId: "" });
// 应用弹窗状态与提交逻辑与工具配置抽屉共用，两处入口只负责选择目标。
const {
  dialog: applyDialog,
  error: applyError,
  provider: applyProvider,
  open: openApplyDialog,
  close: closeApplyDialog,
  confirm: confirmApply,
} = useProviderApplyDialog(() => state, runProvidersAction);

// 每个提供商的同步三态（目标/跳过清单/按钮提示）：已应用/漂移条目的工具
// 是候选，阻断只剩协议不兼容与未设 Key——模型取舍改由弹窗勾选表达；判定
// 与文案在 providerSyncTargets 一处，面板只做按提供商缓存。
const syncTargetsByProvider = computed(() => {
  const map = new Map<string, ProviderSyncTargets>();
  const current = state;
  if (current) {
    for (const provider of current.providers ?? []) {
      map.set(provider.id, providerSyncTargets(providerSyncApps(current, provider)));
    }
  }
  return map;
});

function syncTargetsFor(providerId: string): ProviderSyncTargets {
  // 查不到（state 未加载或提供商已不在列表）与「无候选」同口径。
  return syncTargetsByProvider.value.get(providerId) ?? providerSyncTargets([]);
}

// 提供商已写入哪些工具：卡片上直接显示应用状态，避免用户为了确认
// 「有没有应用过」打开工具配置抽屉逐张卡片找。
const appliedAppsByProvider = computed(() => {
  const map = new Map<string, ProviderApp[]>();
  const current = state;
  if (current) {
    for (const provider of current.providers ?? []) {
      map.set(provider.id, providerAppliedApps(current, provider.id));
    }
  }
  return map;
});

function appliedAppsFor(providerId: string): ProviderApp[] {
  return appliedAppsByProvider.value.get(providerId) ?? [];
}

function syncTip(providerId: string): string {
  if (runningAction) {
    return "正在执行其他操作，请稍候。";
  }
  const targets = syncTargetsFor(providerId);
  return targets.targets.length === 0 ? targets.buttonTitle : "";
}

const syncProvider = computed(
  () => (state?.providers ?? []).find((item) => item.id === syncDialog.providerId) ?? null
);

const applyTargetProvider = computed(
  () => (state?.providers ?? []).find((item) => item.id === applyTargetDialog.providerId) ?? null,
);

function openApplyTargets(providerId: string) {
  // 应用目标选择器是顶层操作；工具配置抽屉不能留在它后面。
  emit("closeTools");
  applyTargetDialog.providerId = providerId;
  applyTargetDialog.open = true;
}

// 目标选择器保留在下层：应用弹窗关闭后回到选择器，再关一次才退出。
// 选中项已由模型层判过协议 / Key / 空目录，应用弹窗只负责模型与默认值。
function selectApplyApp(app: ProviderApp) {
  openApplyDialog(app, applyTargetDialog.providerId);
}

function openSyncDialog(providerId: string) {
  const current = state;
  const provider = (current?.providers ?? []).find((item) => item.id === providerId);
  if (!current || !provider) {
    return;
  }
  const targets = syncTargetsFor(providerId);
  syncDialog.providerId = providerId;
  syncDialog.mode = "sync";
  syncDialog.targetApps = targets.targets;
  syncDialog.skipLines = targets.skipLines;
  syncDialog.initialSelectedIds = initialSyncSelection(current, provider, targets.targets);
  syncError.value = null;
  syncDialog.open = true;
}

// 目标选择器多选：把同一模型集批量应用到所选工具；默认模型沿用各工具
// 当前写入值，没有当前值时由 providerSyncInput 顺延到第一项。
function openBatchApply(providerId: string, apps: ProviderApp[]) {
  const current = state;
  const provider = (current?.providers ?? []).find((item) => item.id === providerId);
  if (!current || !provider || apps.length === 0) {
    return;
  }
  syncDialog.providerId = providerId;
  syncDialog.mode = "apply";
  syncDialog.targetApps = [...apps];
  syncDialog.skipLines = [];
  syncDialog.initialSelectedIds = (provider.models ?? []).map((model) => model.id);
  syncError.value = null;
  syncDialog.open = true;
}

function openCreate() {
  Object.assign(form, emptyProviderForm());
  editCreating.value = true;
  editStep.value = 1;
  editOpen.value = true;
}

function openEdit(providerId: string) {
  if (runningAction) {
    return;
  }
  const provider = (state?.providers ?? []).find((item) => item.id === providerId);
  if (!provider) {
    return;
  }
  Object.assign(form, formFromProvider(provider));
  editKeyPresent.value = hasApiKey(provider);
  editCreating.value = false;
  editStep.value = 2;
  editOpen.value = true;
}

function confirmEdit() {
  // 新增第一步只落库元数据，模型目录在第二步才填，不能在这一步拦住用户。
  const isCreateStepOne = editCreating.value && editStep.value === 1;
  form.errors = validateProviderForm(form, {
    allowEmptyModels: isCreateStepOne,
    existingProviderIds: (state?.providers ?? []).map((provider) => provider.id),
  });
  if (Object.keys(form.errors).length > 0) {
    return;
  }

  // 新增与编辑走同一条写入命令，意图显式下发：新增撞名会被后端拒绝。
  const input = formToInput(form, form.originalProviderId === null
      ? ProviderWriteMode.WriteModeCreate
      : ProviderWriteMode.WriteModeUpdate);
  runProvidersAction({
    // 元数据与明文 API Key 在同一份 providers.yaml 里，一次 upsert 原子落盘。
    action: () => upsertProvider(input),
    reload: true,
    onSuccess: (providerId) => {
      if (isCreateStepOne) {
        // 新增第一步：不关弹窗，原地进入模型目录设置；
        // 填上 originalProviderId 后，拉取即按已保存提供商走。
        form.originalProviderId = providerId;
        editKeyPresent.value = Boolean(form.apiKey.trim());
        editStep.value = 2;
        return;
      }
      editOpen.value = false;
    },
    onError: (message) => {
      // 后端拒绝时留在弹窗里，不再静默失败
      form.errors = { form: message };
    },
  });
}

function requestDeleteProvider(providerId: string) {
  const provider = (state?.providers ?? []).find((item) => item.id === providerId);
  deleteDialog.providerId = providerId;
  deleteDialog.providerLabel = provider?.label ?? providerId;
  deleteError.value = null;
  deleteDialog.open = true;
}

// 删除入口收进编辑弹窗左下角：先关编辑，再复用原有删除确认。
function handleDeleteProviderFromEdit() {
  const providerId = form.originalProviderId;
  if (!providerId) {
    return;
  }
  editOpen.value = false;
  requestDeleteProvider(providerId);
}

function closeDeleteDialog() {
  deleteDialog.open = false;
  deleteError.value = null;
}

// 同步是显式操作：按弹窗勾选逐个工具应用，后端按勾选清单整体重写条目
// （未勾选即移除）；成功后关弹窗，跳过与失败汇总成一句常驻写回卡片。
// 执行前先清掉该提供商的旧结果。
function runSync(modelIds: string[]) {
  const providerId = syncDialog.providerId;
  const current = state;
  const provider = syncProvider.value;
  if (!current || !provider) {
    return;
  }
  const targets = [...syncDialog.targetApps];
  const skipLines = [...syncDialog.skipLines];
  const verb = syncDialog.mode === "apply" ? "应用" : "同步";
  delete syncResults[providerId];
  runProvidersAction({
    action: async () => {
      const synced: string[] = [];
      const failures: string[] = [];
      for (const app of targets) {
        try {
          await applyProviderToApp(providerSyncInput(current, provider, app, modelIds));
          synced.push(appLabel(app));
        } catch (error) {
          failures.push(`${appLabel(app)}：${extractErrorMessage(error, `${verb}失败。`)}`);
        }
      }
      return { synced, failures };
    },
    reload: true,
    onSuccess: ({ synced, failures }) => {
      syncDialog.open = false;
      syncResults[providerId] = {
        message: providerSyncResultText(synced, failures, skipLines, verb),
        tone: failures.length > 0 ? "danger" : "body",
      };
    },
    onError: (message) => {
      // 失败留在弹窗里：勾选与说明原样保留，补齐前提后可原样重试。
      syncError.value = message;
    },
  });
}

function confirmDeleteProvider() {
  const providerId = deleteDialog.providerId;
  deleteError.value = null;
  runProvidersAction({
    action: () => deleteProvider(providerId),
    reload: true,
    onSuccess: () => {
      deleteDialog.open = false;
    },
    onError: (message) => {
      deleteError.value = message;
    },
  });
}
</script>

<template>
  <section class="providers-panel" :aria-busy="runningAction">
    <div class="providers-section-header">
      <div>
        <h3 class="providers-section-title">
          聚合提供商
          <AppInfoTip
            :tip="`提供商元数据与 API Key（明文）保存在 ${state?.configPath ?? 'providers.yaml'}。官方 OpenAI / Anthropic 不在此纳管。`"
          />
        </h3>
      </div>
      <div class="providers-card__actions providers-section-header__actions">
        <AppInput
          v-model="providerQuery"
          aria-label="搜索提供商"
          class-name="providers-provider-search"
          placeholder="搜索提供商"
          size="sm"
        />
        <button class="primary-button" type="button" @click="openCreate">新增提供商</button>
      </div>
    </div>

    <AppLoadError
      v-if="error"
      :message="error"
      :retrying="loadingState"
      @retry="$emit('retry')"
    />

    <div v-if="loadingState" class="providers-loading">读取中…</div>

    <div v-else-if="state && filteredProviders.length > 0" class="providers-card-grid">
      <AppCard
        v-for="provider in filteredProviders"
        :key="provider.id"
        class="providers-editable-card"
        @click="openEdit(provider.id)"
      >
        <template #header>
          <button
            class="providers-card__title-button"
            :aria-label="`编辑提供商：${provider.label}`"
            :disabled="runningAction"
            type="button"
            @click.stop="openEdit(provider.id)"
          >
            <span class="providers-card__title">{{ provider.label }}</span>
          </button>
        </template>
        <template #ext>
          <span class="providers-card__models">{{ (provider.models ?? []).length }} 个模型</span>
          <span class="providers-badge" :class="hasApiKey(provider) ? 'providers-badge--applied' : 'providers-badge--muted'">
            {{ hasApiKey(provider) ? "已设 Key" : "未设 Key" }}
          </span>
        </template>

        <dl class="providers-card__meta">
          <div>
            <dt>ID：</dt>
            <dd class="providers-card__id">{{ provider.id }}</dd>
          </div>
          <div>
            <dt>协议：</dt>
            <dd>{{ protocolLabel(provider.protocol) }}</dd>
          </div>
          <div class="providers-card__meta--wide">
            <dt>Base URL：</dt>
            <dd class="providers-card__url">{{ provider.baseUrl }}</dd>
          </div>
        </dl>

        <div class="providers-card__applied">
          <template v-if="appliedAppsFor(provider.id).length > 0">
            <span class="providers-card__applied-label">已应用</span>
            <button
              v-for="app in appliedAppsFor(provider.id)"
              :key="app"
              class="providers-applied-chip"
              type="button"
              @click.stop="$emit('openTools', app)"
            >
              {{ appLabel(app) }}
            </button>
          </template>
          <span v-else class="providers-card__applied--empty">尚未应用到任何工具</span>
        </div>

        <template #actions>
          <!-- 同步结果只占一个图标：文案在 hover 气泡里，操作行宽度不受文案长度影响 -->
          <AppResultBadge
            v-if="syncResults[provider.id]"
            :message="syncResults[provider.id].message"
            :tone="syncResults[provider.id].tone === 'danger' ? 'danger' : 'success'"
          />
          <button
            class="secondary-button"
            :disabled="runningAction"
            type="button"
            @click.stop="openApplyTargets(provider.id)"
          >
            应用到工具
          </button>
          <AppTooltip v-if="appliedAppsFor(provider.id).length > 0" :tip="syncTip(provider.id)">
            <button
              class="secondary-button"
              :disabled="runningAction || syncTargetsFor(provider.id).targets.length === 0"
              type="button"
              @click.stop="openSyncDialog(provider.id)"
            >
              同步模型
            </button>
          </AppTooltip>
        </template>
      </AppCard>
    </div>

    <div v-else-if="state && (state.providers ?? []).length > 0" class="providers-empty">
      没有匹配的提供商。
    </div>

    <div v-else class="providers-empty">
      还没有聚合提供商。点击「新增提供商」添加 OpenRouter、自建网关等。
    </div>

    <ProviderApplyTargetDialog
      v-if="applyTargetProvider"
      :open="applyTargetDialog.open"
      :provider="applyTargetProvider"
      :state="state"
      :loading="runningAction"
      @close="applyTargetDialog.open = false"
      @select="selectApplyApp"
      @select-many="openBatchApply(applyTargetDialog.providerId, $event)"
    />

    <ProviderApplyDialog
      v-if="applyDialog.app !== null && applyProvider"
      :open="applyDialog.open"
      :loading="runningAction"
      :app="applyDialog.app"
      :provider="applyProvider"
      :state="state"
      :error="applyError"
      @close="closeApplyDialog"
      @confirm="confirmApply"
    />

    <ProviderEditDialog
      :open="editOpen"
      :loading="runningAction"
      :form="form"
      :key-present="editKeyPresent"
      :creating="editCreating"
      :step="editStep"
      @close="editOpen = false"
      @confirm="confirmEdit"
      @delete="handleDeleteProviderFromEdit"
    />

    <!-- 打开时才挂载：open 与 providerId 同一次更新里置位，弹窗用 immediate 初始化 -->
    <ProviderSyncDialog
      v-if="syncProvider"
      :open="syncDialog.open"
      :loading="runningAction"
      :provider="syncProvider"
      :state="state"
      :mode="syncDialog.mode"
      :target-apps="syncDialog.targetApps"
      :skip-lines="syncDialog.skipLines"
      :initial-selected-ids="syncDialog.initialSelectedIds"
      :error="syncError"
      @close="syncDialog.open = false"
      @confirm="runSync"
    />

    <ConfirmDialog
      :open="deleteDialog.open"
      title-id="provider-delete-title"
      title="删除提供商"
      :description="`将删除提供商 ${deleteDialog.providerLabel} 的元数据与其中的明文 API Key。已写入工具的配置不会被自动清理；如 Claude Code 仍在引用该提供商，删除会被拒绝，请先在「工具配置」里移除。`"
      confirm-label="删除"
      :loading="runningAction"
      @close="closeDeleteDialog"
      @confirm="confirmDeleteProvider"
    >
      <AppFieldError :message="deleteError" />
    </ConfirmDialog>
  </section>
</template>
