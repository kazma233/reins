<script setup lang="ts">
import { computed, ref, watch } from "vue";
import AppCheckbox from "@shared/ui/AppCheckbox.vue";
import AppTooltip from "@shared/ui/AppTooltip.vue";
import DialogShell from "@shared/ui/DialogShell.vue";
import { ProviderApp } from "@bindings/reins/internal/agents/models";
import type { ProviderView, ProvidersState } from "@bindings/reins/internal/providers/models";
import {
  appLabel,
  protocolLabel,
  providerApplyTargets,
  type ProviderApplyTargetStatus,
} from "../../model";

type ProviderApplyTargetDialogProps = {
  open: boolean;
  provider: ProviderView;
  state: ProvidersState | null;
  loading: boolean;
};

const props = defineProps<ProviderApplyTargetDialogProps>();

defineEmits<{
  close: [];
  select: [app: ProviderApp];
  selectMany: [apps: ProviderApp[]];
}>();

const targets = computed(() =>
  props.state ? providerApplyTargets(props.state, props.provider) : [],
);

// 批量应用勾选：只允许没有阻断项的工具；打开一次清空一次。
const selectedApps = ref<ProviderApp[]>([]);
watch(
  () => props.open,
  (open) => {
    if (open) {
      selectedApps.value = [];
    }
  },
);

// 状态刷新后阻断项可能变化：批量按钮只取当前仍有资格且已勾选的工具。
const batchSelectedApps = computed(() => {
  const allowed = new Set(
    targets.value
      .filter((target) => target.blockers.length === 0)
      .map((target) => target.appState.app),
  );
  return selectedApps.value.filter((app) => allowed.has(app));
});

function toggleTarget(app: ProviderApp, checked: boolean) {
  const next = new Set(selectedApps.value);
  if (checked) {
    next.add(app);
  } else {
    next.delete(app);
  }
  selectedApps.value = targets.value
    .map((target) => target.appState.app)
    .filter((targetApp) => next.has(targetApp));
}

// 状态 → 徽标与动作文案只有这一张表；三种状态在模板里不再各写一套分支。
const TARGET_STATUS_META: Record<
  ProviderApplyTargetStatus,
  { label: string; badgeClass: string; action: string }
> = {
  applied: { label: "已应用", badgeClass: "providers-badge--applied", action: "调整" },
  drifted: { label: "配置有偏差", badgeClass: "providers-badge--drifted", action: "调整" },
  none: { label: "未应用", badgeClass: "providers-badge--muted", action: "应用" },
};
</script>

<template>
  <DialogShell
    :open="open"
    dialog-class-name="providers-target-dialog"
    eyebrow="应用到工具"
    :title="`应用 ${provider.label} 到工具`"
    title-id="provider-apply-target-dialog-title"
    @close="$emit('close')"
  >
    <template #actions>
      <button class="secondary-button" type="button" @click="$emit('close')">取消</button>
      <button
        class="primary-button"
        :disabled="loading || batchSelectedApps.length === 0"
        type="button"
        @click="$emit('selectMany', batchSelectedApps)"
      >
        批量应用所选（{{ batchSelectedApps.length }}）
      </button>
    </template>

    <p class="providers-section-hint">选择一个工具进入模型选择。</p>

    <div v-if="loading" class="providers-loading">读取中…</div>

    <div v-else-if="targets.length > 0" class="providers-target-list">
      <div
        v-for="target in targets"
        :key="target.appState.app"
        class="providers-target-row"
        :class="{ 'is-selected': selectedApps.includes(target.appState.app) }"
      >
        <div class="providers-target-row__head">
          <div class="providers-target-row__title">
            <AppCheckbox
              class-name="providers-target-row__check"
              :aria-label="`选择 ${appLabel(target.appState.app)}`"
              :model-value="selectedApps.includes(target.appState.app)"
              :disabled="loading || target.blockers.length > 0"
              @update:model-value="toggleTarget(target.appState.app, $event)"
            >
              <span class="providers-target-row__name">{{ appLabel(target.appState.app) }}</span>
            </AppCheckbox>
            <span class="providers-badge providers-badge--muted">
              {{ target.appState.additive ? "多提供商并存" : "单活动提供商" }}
            </span>
            <AppTooltip
              v-if="target.replacedProviderLabels.length > 0"
              :tip="`当前提供商：${target.replacedProviderLabels.join('、')}`"
            >
              <span class="providers-badge providers-badge--replace">将替换</span>
            </AppTooltip>
            <span class="providers-badge" :class="TARGET_STATUS_META[target.status].badgeClass">
              {{ TARGET_STATUS_META[target.status].label }}
            </span>
          </div>
          <AppTooltip :tip="target.blockers.join(' ')">
            <button
              class="secondary-button"
              :aria-label="
                target.blockers.length > 0
                  ? `${TARGET_STATUS_META[target.status].action}：${target.blockers.join(' ')}`
                  : undefined
              "
              :disabled="loading || target.blockers.length > 0"
              type="button"
              @click="$emit('select', target.appState.app)"
            >
              {{ TARGET_STATUS_META[target.status].action }}
            </button>
          </AppTooltip>
        </div>

        <div
          v-if="
            target.entry?.defaultModelId ||
            (target.appState.configPaths ?? []).length > 0
          "
          class="providers-target-row__meta"
        >
          <span v-if="target.entry?.defaultModelId" class="providers-target-row__model">
            默认 {{ target.entry.defaultModelId }}
          </span>
          <span
            v-if="(target.appState.configPaths ?? []).length > 0"
            class="providers-target-row__path"
            :title="(target.appState.configPaths ?? []).join(' · ')"
          >
            {{ (target.appState.configPaths ?? [])[0] }}
          </span>
        </div>

        <div class="providers-target-row__protocols">
          <span class="providers-target-row__protocols-label">协议支持：</span>
          <span v-if="(target.appState.supportedProtocols ?? []).length > 0">
            {{
              (target.appState.supportedProtocols ?? [])
                .map((protocol) => protocolLabel(protocol))
                .join(" · ")
            }}
          </span>
          <span v-else class="providers-target-row__protocols-empty">—</span>
        </div>

      </div>
    </div>

    <p v-else class="providers-empty">还没有可应用的工具。</p>
  </DialogShell>
</template>
