<script setup lang="ts">
import { ref, watch } from "vue";

type SelectAllCheckboxProps = {
  checked: boolean;
  indeterminate?: boolean;
  disabled?: boolean;
  label: string;
};

const props = withDefaults(defineProps<SelectAllCheckboxProps>(), {
  indeterminate: false,
  disabled: false,
});

const emit = defineEmits<{
  toggle: [];
}>();

const inputRef = ref<HTMLInputElement | null>(null);

// checked 走模板绑定；indeterminate 不是 HTML attribute，必须写到 DOM 属性上。
watch(
  () => [props.checked, props.indeterminate, props.disabled] as const,
  ([checked, indeterminate, disabled]) => {
    const input = inputRef.value;
    if (!input) return;
    input.checked = checked;
    input.indeterminate = indeterminate;
    input.disabled = disabled;
  },
  { immediate: true, flush: "post" },
);
</script>

<template>
  <input
    ref="inputRef"
    :aria-label="label"
    :checked="checked"
    :disabled="disabled"
    :title="label"
    class="manager-select-all-checkbox"
    type="checkbox"
    @change="emit('toggle')"
  />
</template>
