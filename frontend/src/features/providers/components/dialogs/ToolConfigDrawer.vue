<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from "vue";
import ConfirmDialog from "@shared/ui/ConfirmDialog.vue";
import AppCard from "@shared/ui/AppCard.vue";
import AppFieldError from "@shared/ui/AppFieldError.vue";
import AppInput from "@shared/ui/AppInput.vue";
import AppLoadError from "@shared/ui/AppLoadError.vue";
import AppSelect from "@shared/ui/AppSelect.vue";
import DialogShell from "@shared/ui/DialogShell.vue";
import { applyProviderToApp, removeExternalEntry, removeProviderFromApp } from "../../api";
import { ProviderApp } from "@bindings/reins/internal/agents/models";
import {
  ProviderAppEntryStatus,
  type ApplyProviderInput,
  type ProviderAppEntry,
  type ProviderAppState,
  type ProviderView,
  type ProvidersState,
  type ReasoningLevel,
} from "@bindings/reins/internal/providers/models";
import {
  appLabel,
  ENTRY_STATUS_LABELS,
  protocolLabel,
  reasoningEffortMappingText,
  reapplyProvider,
  toolLevelOptions,
} from "../../model";
import { useProvidersAction, type RunProvidersActionOptions } from "../../composables/useProvidersAction";
import { useProviderApplyDialog } from "../../composables/useProviderApplyDialog";
import ProviderApplyDialog from "./ProviderApplyDialog.vue";

type ToolConfigDrawerProps = {
  state: ProvidersState | null;
  error: string | null;
  appErrors: Partial<Record<ProviderApp, string>>;
  loadingState: boolean;
  runningAction: boolean;
  runAction: <T>(options: RunProvidersActionOptions<T>) => Promise<void>;
  // 从提供商卡片的已应用工具 chip 打开时，滚到对应工具分组。
  focusApp?: ProviderApp | null;
};

// 抽屉只消费根组件下传的状态与操作，不再自建或全局取数。
// Vue 3.5 响应式解构：模板与脚本都用短名，且保持对 props 的响应。
const {
  state,
  error,
  appErrors,
  loadingState,
  runningAction,
  runAction: runProvidersAction,
  focusApp = null,
} = defineProps<ToolConfigDrawerProps>();
defineEmits<{
  close: [];
  retry: [];
  reloadApp: [app: ProviderApp];
}>();

type StatusFilter = "all" | ProviderAppEntryStatus;

const STATUS_FILTERS: Array<{ value: StatusFilter; label: string }> = [
  { value: "all", label: "全部" },
  { value: ProviderAppEntryStatus.EntryStatusApplied, label: "已应用" },
  { value: ProviderAppEntryStatus.EntryStatusDrifted, label: "配置有偏差" },
  { value: ProviderAppEntryStatus.EntryStatusExternal, label: "外部配置" },
];

const searchQuery = ref("");
const statusFilter = ref<StatusFilter>("all");
const toolRefs = new Map<ProviderApp, HTMLElement>();

const hasActiveFilter = computed(
  () => searchQuery.value.trim() !== "" || statusFilter.value !== "all",
);

function entryProviderLabel(entry: ProviderAppEntry): string | null {
  if (!entry.providerId) {
    return null;
  }
  return (
    (state?.providers ?? []).find((provider) => provider.id === entry.providerId)?.label ??
    entry.label ??
    null
  );
}

function entryPrimaryLabel(entry: ProviderAppEntry): string {
  if (entry.status === ProviderAppEntryStatus.EntryStatusExternal) {
    return entry.label ?? "外部配置";
  }
  return entryProviderLabel(entry) ?? entry.key;
}

function entryShowKey(entry: ProviderAppEntry): boolean {
  return entryPrimaryLabel(entry) !== entry.key;
}

function entryMatches(entry: ProviderAppEntry, query: string): boolean {
  const haystack = [
    entryProviderLabel(entry) ?? "",
    entry.key,
    entry.label ?? "",
    entry.baseUrl ?? "",
    entry.defaultModelId ?? "",
    ...(entry.modelIds ?? []),
    ...(entry.notes ?? []),
    entry.protocol ? protocolLabel(entry.protocol) : "",
  ]
    .join(" ")
    .toLowerCase();
  return haystack.includes(query);
}

function toolMatches(appState: ProviderAppState, query: string): boolean {
  const haystack = [
    appLabel(appState.app),
    ...(appState.configPaths ?? []),
    ...(appState.supportedProtocols ?? []).map((protocol) => protocolLabel(protocol)),
  ]
    .join(" ")
    .toLowerCase();
  return haystack.includes(query);
}

const filteredTools = computed(() => {
  const query = searchQuery.value.trim().toLowerCase();
  const status = statusFilter.value;
  const hasFilter = query !== "" || status !== "all";
  return (state?.apps ?? [])
    .map((appState) => {
      const matchedByTool = query !== "" && toolMatches(appState, query);
      const entries = (appState.entries ?? []).filter((entry) => {
        if (status !== "all" && entry.status !== status) {
          return false;
        }
        return query === "" || matchedByTool || entryMatches(entry, query);
      });
      return { appState, entries, matchedByTool };
    })
    .filter(
      (item) =>
        !hasFilter ||
        item.entries.length > 0 ||
        (item.matchedByTool && status === "all"),
    );
});

function setToolRef(app: ProviderApp, el: unknown) {
  const root =
    el instanceof HTMLElement
      ? el
      : el && typeof el === "object" && "$el" in el
        ? (el as { $el?: unknown }).$el
        : null;
  if (root instanceof HTMLElement) {
    toolRefs.set(app, root);
  } else {
    toolRefs.delete(app);
  }
}

onMounted(async () => {
  const focus = focusApp;
  if (!focus) {
    return;
  }
  await nextTick();
  // DialogShell 在自己的 rAF 里把焦点移进弹窗，等它完成后再定位，
  // 否则焦点滚动会把工具分组顶回顶部。
  window.requestAnimationFrame(() => {
    toolRefs.get(focus)?.scrollIntoView({ block: "start" });
  });
});

const {
  dialog: applyDialog,
  error: applyError,
  provider: applyProvider,
  open: openApplyDialog,
  close: closeApplyDialog,
  confirm: confirmApply,
} = useProviderApplyDialog(() => state, runProvidersAction);
const removeError = ref<string | null>(null);
const removeTarget = ref<
  | { app: ProviderApp; providerId: string; entryKey: string; external: false }
  | { app: ProviderApp; entryKey: string; external: true }
  | null
>(null);

// 外部条目是用户手工写入工具配置的内容，删除后无法从 Reins 恢复，文案需强警告。
const removeConfirmText = computed(() => {
  if (!removeTarget.value) {
    return { title: "", description: "" };
  }
  const label = appLabel(removeTarget.value.app);
  return removeTarget.value.external
    ? {
        title: "删除外部条目",
        description: `将从 ${label} 的配置文件中直接删除外部条目「${removeTarget.value.entryKey}」。这是工具配置中手工添加的内容，删除后无法从 Reins 恢复。`,
      }
    : {
        title: "移除应用",
        // 注册键取行数据的 entry.key:前端不再自己拼 reins- 前缀。
        description: `将从 ${label} 的配置文件中移除 ${removeTarget.value.entryKey} 相关条目（默认模型仍引用时随移除清空）。`,
      };
});

// 条目行「重新应用」的目标：已应用与配置有偏差的条目都能重开应用弹窗
// 调整模型目录；平台已删除的偏差条目与外部条目没有平台元数据，返回 null
// 不出按钮。
function reapplyTarget(entry: ProviderAppEntry): ProviderView | null {
  return reapplyProvider(entry, state?.providers ?? []);
}

type ToolDefaultModelOption = {
  value: string;
  label: string;
  providerId: string;
  modelId: string;
  modelIds: string[];
};

const defaultErrors = reactive<Partial<Record<ProviderApp, string>>>({});

function modelOptionValue(providerId: string, modelId: string): string {
  return JSON.stringify([providerId, modelId]);
}

// 默认模型候选：当前工具里所有受管条目实际写入的模型；默认值只有一个，
// 切换时按模型所属的提供商重写该条目，其他提供商条目不动。
function toolDefaultModelOptions(appState: ProviderAppState): ToolDefaultModelOption[] {
  const providers = state?.providers ?? [];
  const options: ToolDefaultModelOption[] = [];
  for (const entry of appState.entries ?? []) {
    if (!entry.providerId || (entry.modelIds ?? []).length === 0) {
      continue;
    }
    const provider = providers.find((candidate) => candidate.id === entry.providerId);
    for (const modelId of entry.modelIds ?? []) {
      const model = provider?.models?.find((candidate) => candidate.id === modelId);
      options.push({
        value: modelOptionValue(entry.providerId, modelId),
        label: `${provider?.label ?? entry.providerId} · ${model?.label ?? modelId}`,
        providerId: entry.providerId,
        modelId,
        modelIds: [...(entry.modelIds ?? [])],
      });
    }
  }
  return options;
}

function currentDefaultEntry(appState: ProviderAppState): ProviderAppEntry | null {
  return (
    (appState.entries ?? []).find(
      (entry) => entry.providerId && entry.defaultModelId,
    ) ?? null
  );
}

function toolDefaultModelValue(appState: ProviderAppState): string {
  const entry = currentDefaultEntry(appState);
  return entry?.providerId && entry.defaultModelId
    ? modelOptionValue(entry.providerId, entry.defaultModelId)
    : "";
}

function toolDefaultReasoningValue(appState: ProviderAppState): string {
  return appState.defaultReasoningLevel ?? "";
}

// 默认模型 / 默认档位都是「重写指定条目并保留其余字段」：错误落点与
// 刷新范围一致，集中在一处，两个 setter 只负责算输入。
function saveToolDefault(
  appState: ProviderAppState,
  input: Omit<ApplyProviderInput, "app">,
) {
  delete defaultErrors[appState.app];
  runProvidersAction({
    action: () => applyProviderToApp({ ...input, app: appState.app }),
    reloadApp: appState.app,
    onSuccess: () => {
      delete defaultErrors[appState.app];
    },
    onError: (message) => {
      defaultErrors[appState.app] = message;
    },
  });
}

function setToolDefaultModel(appState: ProviderAppState, value: string) {
  const option = toolDefaultModelOptions(appState).find((item) => item.value === value);
  if (!option) {
    return;
  }
  saveToolDefault(appState, {
    providerId: option.providerId,
    modelIds: option.modelIds,
    defaultModelId: option.modelId,
    // 切默认模型时保留当前工具默认档位。
    defaultReasoningLevel: appState.defaultReasoningLevel ?? null,
  });
}

function setToolDefaultReasoning(appState: ProviderAppState, value: string) {
  const entry = currentDefaultEntry(appState);
  if (!entry?.providerId || !entry.defaultModelId) {
    return;
  }
  saveToolDefault(appState, {
    providerId: entry.providerId,
    modelIds: entry.modelIds ?? [],
    defaultModelId: entry.defaultModelId,
    defaultReasoningLevel: value === "" ? null : (value as ReasoningLevel),
  });
}

// 行为说明弹窗：内容来自工具能力表 behaviorNotes（适配器实证注释同源）。
const helpApp = ref<ProviderApp | null>(null);
const helpAppState = computed(() => {
  if (helpApp.value === null || !state) {
    return null;
  }
  return (state.apps ?? []).find((item) => item.app === helpApp.value) ?? null;
});

function requestRemove(app: ProviderApp, providerId: string, entryKey: string) {
  removeError.value = null;
  removeTarget.value = { app, providerId, entryKey, external: false };
}

function requestRemoveExternal(app: ProviderApp, entryKey: string) {
  removeError.value = null;
  removeTarget.value = { app, entryKey, external: true };
}

function closeRemoveDialog() {
  removeTarget.value = null;
  removeError.value = null;
}

function confirmRemove() {
  if (!removeTarget.value) {
    return;
  }
  const target = removeTarget.value;
  removeError.value = null;
  runProvidersAction({
    action: () =>
      target.external
        ? removeExternalEntry(target.app, target.entryKey)
        : removeProviderFromApp(target.providerId, target.app),
    // 删除只改这一个工具的配置，刷新这一张卡片即可。
    reloadApp: target.app,
    onSuccess: () => {
      removeTarget.value = null;
    },
    onError: (message) => {
      removeError.value = message;
    },
  });
}
</script>

<template>
  <DialogShell
    :open="true"
    dialog-class-name="providers-tools-dialog"
    eyebrow="应用目标"
    title="工具配置"
    title-id="provider-tools-dialog-title"
    @close="$emit('close')"
  >
    <template #actions>
      <button class="secondary-button" type="button" @click="$emit('close')">关闭</button>
    </template>

    <p class="providers-section-hint">
      反读各工具的全局配置文件；「reins-」前缀条目按 providers.yaml 归类为「已应用 / 配置有偏差」，其余按外部配置展示。已应用的条目可重新打开应用弹窗调整模型目录；默认模型与思考等级在本页切换。
    </p>

    <div v-if="state" class="providers-tools-toolbar">
      <AppInput
        v-model="searchQuery"
        aria-label="搜索工具配置"
        class-name="providers-tools-toolbar__search"
        placeholder="搜索提供商、注册键、模型或路径"
        size="sm"
      />
      <div class="providers-tool-filter" role="group" aria-label="按状态筛选">
        <button
          v-for="filter in STATUS_FILTERS"
          :key="filter.value"
          class="providers-mini-button"
          :class="{ 'is-active': statusFilter === filter.value }"
          :aria-pressed="statusFilter === filter.value"
          type="button"
          @click="statusFilter = filter.value"
        >
          {{ filter.label }}
        </button>
      </div>
    </div>

    <AppLoadError
      v-if="error"
      :message="error"
      :retrying="loadingState"
      @retry="$emit('retry')"
    />

    <div v-if="loadingState" class="providers-loading">读取中…</div>

    <template v-else-if="state">
      <div v-if="filteredTools.length > 0" class="providers-tool-cards">
        <AppCard
          v-for="item in filteredTools"
          :key="item.appState.app"
          :ref="(el) => setToolRef(item.appState.app, el)"
          class="providers-tool-card"
        >
          <template #header>
            <h4 class="providers-app__title">
              {{ appLabel(item.appState.app) }}
              <button
                v-if="(item.appState.behaviorNotes ?? []).length > 0"
                class="providers-app__help"
                type="button"
                :aria-label="`${appLabel(item.appState.app)} 行为说明`"
                @click="helpApp = item.appState.app"
              >
                <svg aria-hidden="true" focusable="false" viewBox="0 0 16 16">
                  <circle cx="8" cy="8" r="6.25" />
                  <path d="M8 7.25v4" />
                  <path d="M8 4.75h.01" />
                </svg>
              </button>
            </h4>
            <span class="providers-badge providers-badge--muted">
              {{ item.appState.additive ? "多提供商并存" : "单活动提供商" }}
            </span>
            <span class="providers-tool-section__count">
              {{ hasActiveFilter ? `${item.entries.length} 个匹配条目` : `${item.entries.length} 个条目` }}
            </span>
          </template>

          <template #ext>
            <div class="providers-tool-defaults">
              <div class="providers-app__level">
                <span class="providers-app__level-label">默认模型</span>
                <AppSelect
                  :model-value="toolDefaultModelValue(item.appState)"
                  :options="toolDefaultModelOptions(item.appState)"
                  placeholder="未设置"
                  :disabled="runningAction || toolDefaultModelOptions(item.appState).length === 0"
                  size="sm"
                  tone="plain"
                  class-name="providers-app__level-select providers-tool-defaults__select"
                  aria-label="默认模型"
                  @update:model-value="
                    (value: string) => setToolDefaultModel(item.appState, value)
                  "
                />
              </div>
              <div
                v-if="(item.appState.supportedReasoningLevels ?? []).length > 0"
                class="providers-app__level"
              >
                <span class="providers-app__level-label">默认思考等级</span>
                <AppSelect
                  :model-value="toolDefaultReasoningValue(item.appState)"
                  :options="toolLevelOptions(item.appState)"
                  :disabled="runningAction || !currentDefaultEntry(item.appState)"
                  size="sm"
                  tone="plain"
                  class-name="providers-app__level-select providers-tool-defaults__select"
                  aria-label="默认思考等级"
                  @update:model-value="
                    (value: string) => setToolDefaultReasoning(item.appState, value)
                  "
                />
              </div>
            </div>
          </template>

          <div class="providers-tool-section__meta">
            <template v-if="(item.appState.configPaths ?? []).length > 0">
              <span class="providers-tool-section__meta-label">配置</span>
              <span class="providers-tool-section__meta-value">
                <span
                  v-for="path in item.appState.configPaths ?? []"
                  :key="path"
                  class="providers-app__path"
                  :title="path"
                >{{ path }}</span>
              </span>
            </template>
            <template v-if="(item.appState.supportedProtocols ?? []).length > 0">
              <span class="providers-tool-section__meta-label">协议</span>
              <span class="providers-tool-section__meta-value">
                {{
                  (item.appState.supportedProtocols ?? [])
                    .map((protocol) => protocolLabel(protocol))
                    .join(" · ")
                }}
              </span>
            </template>
            <template v-if="reasoningEffortMappingText(item.appState)">
              <span class="providers-tool-section__meta-label">思考等级</span>
              <span class="providers-tool-section__meta-value">
                {{ reasoningEffortMappingText(item.appState) }}
              </span>
            </template>
          </div>

          <AppLoadError
            v-if="item.appState.loadError"
            :message="`读取失败：${item.appState.loadError}`"
            @retry="$emit('reloadApp', item.appState.app)"
          />

          <AppLoadError
            v-if="appErrors[item.appState.app]"
            :message="`刷新失败：${appErrors[item.appState.app]}`"
            @retry="$emit('reloadApp', item.appState.app)"
          />

          <p v-if="defaultErrors[item.appState.app]" class="providers-inline-error">
            {{ defaultErrors[item.appState.app] }}
          </p>

          <div class="providers-entries-table-wrap">
            <table class="providers-entries-table">
              <thead>
                <tr>
                  <th scope="col">提供商 / 注册键</th>
                  <th scope="col">协议</th>
                  <th scope="col">模型</th>
                  <th scope="col">操作</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="item.entries.length === 0">
                  <td colspan="4" class="providers-entries-table__empty">无供应商</td>
                </tr>
                <tr
                  v-for="entry in item.entries"
                  :key="`${item.appState.app}-${entry.key}`"
                  class="providers-entries-table__row"
                >
                  <td>
                    <div class="providers-entry-provider">
                      <span class="providers-entry-provider__name">
                        {{ entryPrimaryLabel(entry) }}
                      </span>
                      <span
                        v-if="entryShowKey(entry)"
                        class="providers-entry-provider__key"
                      >{{ entry.key }}</span>
                      <span
                        v-if="entry.status === ProviderAppEntryStatus.EntryStatusDrifted"
                        class="providers-badge providers-badge--drifted"
                      >
                        {{ ENTRY_STATUS_LABELS[entry.status] }}
                      </span>
                    </div>
                    <div v-if="entry.baseUrl" class="providers-entry-row__sub">
                      <span class="providers-entry-row__url">{{ entry.baseUrl }}</span>
                    </div>
                    <div v-for="note in entry.notes ?? []" :key="note" class="providers-entry-row__note">
                      {{ note }}
                    </div>
                  </td>
                  <td class="providers-entry-table__protocol">
                    <span v-if="entry.protocol">{{ protocolLabel(entry.protocol) }}</span>
                    <span v-else class="providers-entry-table__muted">—</span>
                  </td>
                  <td class="providers-entry-table__models">
                    <span v-if="(entry.modelIds ?? []).length > 0">
                      {{ entry.modelIds!.join("、") }}
                    </span>
                    <span v-else class="providers-entry-table__muted">—</span>
                  </td>
                  <td>
                    <div class="providers-entry-actions">
                      <button
                        v-if="reapplyTarget(entry)"
                        class="providers-mini-button"
                        :disabled="runningAction"
                        type="button"
                        @click="openApplyDialog(item.appState.app, reapplyTarget(entry)!.id)"
                      >
                        重新应用
                      </button>
                      <button
                        v-if="entry.providerId && entry.status !== ProviderAppEntryStatus.EntryStatusExternal"
                        class="providers-mini-button providers-mini-button--danger"
                        :disabled="runningAction"
                        type="button"
                        @click="requestRemove(item.appState.app, entry.providerId, entry.key)"
                      >
                        移除
                      </button>
                      <button
                        v-if="entry.status === ProviderAppEntryStatus.EntryStatusExternal && item.appState.app !== ProviderApp.ProviderClaude"
                        class="providers-mini-button providers-mini-button--danger"
                        :disabled="runningAction"
                        type="button"
                        @click="requestRemoveExternal(item.appState.app, entry.key)"
                      >
                        删除
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

        </AppCard>
      </div>

      <p v-else class="providers-empty">
        {{ hasActiveFilter ? "没有匹配的工具配置。" : "还没有可查看的工具配置。" }}
      </p>
    </template>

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

    <DialogShell
      v-if="helpAppState"
      :open="true"
      eyebrow="工具行为"
      :title="`${appLabel(helpAppState.app)} 的隐形行为`"
      title-id="provider-app-help-dialog-title"
      @close="helpApp = null"
    >
      <ul class="providers-help-list">
        <li v-for="(note, index) in helpAppState.behaviorNotes" :key="index">
          {{ note }}
        </li>
      </ul>
    </DialogShell>

    <ConfirmDialog
      :open="removeTarget !== null"
      title-id="provider-remove-from-app-title"
      :title="removeConfirmText.title"
      :description="removeConfirmText.description"
      confirm-label="删除"
      :loading="runningAction"
      @close="closeRemoveDialog"
      @confirm="confirmRemove"
    >
      <AppFieldError :message="removeError" />
    </ConfirmDialog>
  </DialogShell>
</template>
