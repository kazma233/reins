<script setup lang="ts">
import { computed, ref } from "vue";
import AppCheckbox from "@shared/ui/AppCheckbox.vue";
import AppInput from "@shared/ui/AppInput.vue";

// 模型多选列表：同步 / 应用 / 拉取三个弹窗共用。搜索与全选只作用于
// 当前可见项；清空清掉全部已选，避免留下看不见的选中项。
export type ModelSelectionItem = {
  id: string;
  name?: string | null;
  disabled?: boolean;
  disabledText?: string;
};

type ModelSelectionListProps = {
  items: ModelSelectionItem[];
  loading?: boolean;
  emptyText?: string;
};

const props = withDefaults(defineProps<ModelSelectionListProps>(), {
  loading: false,
  emptyText: "还没有模型。",
});

const selected = defineModel<string[]>({ required: true });

const query = ref("");

const normalizedQuery = computed(() => query.value.trim().toLowerCase());

const visibleItems = computed(() => {
  if (!normalizedQuery.value) {
    return props.items;
  }
  return props.items.filter((item) =>
    `${item.id} ${item.name ?? ""}`.toLowerCase().includes(normalizedQuery.value),
  );
});

const enabledVisibleItems = computed(() => visibleItems.value.filter((item) => !item.disabled));

const selectedCount = computed(
  () => props.items.filter((item) => !item.disabled && selected.value.includes(item.id)).length,
);

const selectableCount = computed(() => props.items.filter((item) => !item.disabled).length);

const allVisibleSelected = computed(
  () =>
    enabledVisibleItems.value.length > 0 &&
    enabledVisibleItems.value.every((item) => selected.value.includes(item.id)),
);

function applySelection(next: Set<string>) {
  // 按列表顺序归一，避免勾选顺序影响下游输入 / 预览判定。
  selected.value = props.items.filter((item) => next.has(item.id)).map((item) => item.id);
}

function toggle(item: ModelSelectionItem, checked: boolean) {
  if (item.disabled) {
    return;
  }
  const next = new Set(selected.value);
  if (checked) {
    next.add(item.id);
  } else {
    next.delete(item.id);
  }
  applySelection(next);
}

function selectVisible() {
  const next = new Set(selected.value);
  for (const item of enabledVisibleItems.value) {
    next.add(item.id);
  }
  applySelection(next);
}

function clearSelected() {
  selected.value = [];
}
</script>

<template>
  <div class="providers-model-selection">
    <div class="providers-model-selection__toolbar">
      <AppInput
        v-model="query"
        aria-label="搜索模型"
        class-name="providers-model-selection__search"
        placeholder="搜索模型 ID 或名称"
        size="sm"
      />
      <span class="providers-model-selection__count">
        已选 {{ selectedCount }} / {{ selectableCount }}
      </span>
      <button
        class="providers-mini-button"
        :disabled="loading || enabledVisibleItems.length === 0 || allVisibleSelected"
        type="button"
        @click="selectVisible"
      >
        全选
      </button>
      <button
        class="providers-mini-button"
        :disabled="loading || selectedCount === 0"
        type="button"
        @click="clearSelected"
      >
        清空
      </button>
    </div>

    <div v-if="visibleItems.length > 0" class="providers-model-list">
      <AppCheckbox
        v-for="item in visibleItems"
        :key="item.id"
        :class-name="
          item.disabled
            ? 'providers-fetched-item providers-fetched-item--existing'
            : 'providers-fetched-item'
        "
        :model-value="item.disabled || selected.includes(item.id)"
        :disabled="loading || item.disabled"
        @update:model-value="toggle(item, $event)"
      >
        {{ item.id }}<template v-if="item.name && item.name !== item.id"> · {{ item.name }}</template>
        <span v-if="item.disabled" class="providers-model-selection__disabled">
          {{ item.disabledText ?? "已存在" }}
        </span>
      </AppCheckbox>
    </div>

    <p v-else class="providers-inline-empty">
      {{ normalizedQuery ? "没有匹配的模型。" : emptyText }}
    </p>
  </div>
</template>
