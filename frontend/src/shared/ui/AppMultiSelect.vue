<script lang="ts">
export type AppMultiSelectOption = {
  value: string;
  label: string;
  // 面板 label 可带补充说明（如键名），触发器摘要优先用更短的标签。
  summary?: string;
};
</script>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { joinClasses } from "../lib/join-classes";
import { resolvePopoverSpace, type PopoverPlacement } from "../lib/popover-position";
import AppCheckbox from "./AppCheckbox.vue";
import "./app-multi-select.css";

type AppMultiSelectProps = {
  ariaLabel?: string;
  className?: string;
  disabled?: boolean;
  size?: "md" | "sm";
  placeholder?: string;
  options: AppMultiSelectOption[];
};

const props = withDefaults(defineProps<AppMultiSelectProps>(), {
  disabled: false,
  size: "md",
  placeholder: "未设置",
});

const selected = defineModel<string[]>({ required: true });

const open = ref(false);
const root = ref<HTMLElement | null>(null);
const panel = ref<HTMLElement | null>(null);
const placement = ref<PopoverPlacement>("bottom");
const panelMaxHeight = ref<number | null>(null);
const panelNaturalHeight = ref(0);
let scrollContainer: HTMLElement | null = null;

const panelStyle = computed(() =>
  panelMaxHeight.value === null ? undefined : { maxHeight: `${panelMaxHeight.value}px` },
);

const summary = computed(() => {
  const chosen = props.options.filter((option) => selected.value.includes(option.value));
  if (chosen.length === 0) {
    return props.placeholder;
  }
  return chosen.map((option) => option.summary ?? option.label).join(" / ");
});

function toggle(value: string, checked: boolean) {
  const next = new Set(selected.value);
  if (checked) {
    next.add(value);
  } else {
    next.delete(value);
  }
  // 选中集合按 options 展示顺序排序，触发器摘要与面板保持一致。
  selected.value = props.options
    .map((option) => option.value)
    .filter((optionValue) => next.has(optionValue));
}

// 勾选即时生效，面板靠点击外部区域收起。
function onDocumentPointerDown(event: PointerEvent) {
  if (root.value && !root.value.contains(event.target as Node)) {
    open.value = false;
  }
}

// 面板是绝对定位，会被最近的滚动容器裁切；按可用空间决定向下还是向上。
function scrollContainerFor(element: HTMLElement | null): HTMLElement | null {
  let current = element?.parentElement ?? null;
  while (current) {
    const overflowY = getComputedStyle(current).overflowY;
    if (overflowY === "auto" || overflowY === "scroll" || overflowY === "overlay") {
      return current;
    }
    current = current.parentElement;
  }
  return null;
}

function updatePlacement() {
  if (!open.value || !root.value || !panel.value) return;
  const triggerRect = root.value.getBoundingClientRect();
  const containerRect = scrollContainer?.getBoundingClientRect() ?? {
    top: 0,
    bottom: window.innerHeight,
  };
  const space = resolvePopoverSpace({
    triggerTop: triggerRect.top,
    triggerBottom: triggerRect.bottom,
    panelHeight: panelNaturalHeight.value,
    containerTop: containerRect.top,
    containerBottom: containerRect.bottom,
  });
  placement.value = space.placement;
  panelMaxHeight.value = space.maxHeight;
}

function detachListeners() {
  document.removeEventListener("pointerdown", onDocumentPointerDown);
  document.removeEventListener("scroll", updatePlacement, true);
  window.removeEventListener("resize", updatePlacement);
}

watch(open, async (value) => {
  if (!value) {
    detachListeners();
    scrollContainer = null;
    placement.value = "bottom";
    panelMaxHeight.value = null;
    panelNaturalHeight.value = 0;
    return;
  }

  // 先按自然高度渲染，测量后再决定向上 / 向下与是否限高。
  placement.value = "bottom";
  panelMaxHeight.value = null;
  panelNaturalHeight.value = 0;
  scrollContainer = scrollContainerFor(root.value);
  document.addEventListener("pointerdown", onDocumentPointerDown);
  document.addEventListener("scroll", updatePlacement, true);
  window.addEventListener("resize", updatePlacement);
  await nextTick();
  if (!open.value || !panel.value) return;
  panelNaturalHeight.value = panel.value.offsetHeight;
  updatePlacement();
});

onBeforeUnmount(detachListeners);
</script>

<template>
  <div ref="root" :class="joinClasses('app-multi-select', className)">
    <button
      type="button"
      :aria-label="ariaLabel"
      :aria-expanded="open"
      :class="joinClasses(
        'app-multi-select__trigger',
        size === 'sm' && 'app-multi-select__trigger--sm',
      )"
      :disabled="disabled"
      @click="open = !open"
    >
      <span class="app-multi-select__summary">{{ summary }}</span>
    </button>
    <div
      v-if="open"
      ref="panel"
      :class="joinClasses(
        'app-multi-select__panel',
        placement === 'top' && 'app-multi-select__panel--top',
      )"
      :style="panelStyle"
    >
      <AppCheckbox
        v-for="option in options"
        :key="option.value"
        class-name="app-multi-select__option"
        :disabled="disabled"
        :model-value="selected.includes(option.value)"
        @update:model-value="toggle(option.value, $event)"
      >
        {{ option.label }}
      </AppCheckbox>
    </div>
  </div>
</template>
