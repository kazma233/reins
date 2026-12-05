<script setup lang="ts">
import { computed } from "vue";

export type PathStatusTone = "muted" | "info" | "warning" | "danger";

export type PathStatus = {
  label: string;
  tone?: PathStatusTone;
};

type PathStatusRowProps = {
  title: string;
  subtitle?: string | null;
  meta?: string | null;
  statuses?: PathStatus[];
  interactive?: boolean;
  divider?: boolean;
  ariaExpanded?: boolean;
  ariaControls?: string;
};

const props = withDefaults(defineProps<PathStatusRowProps>(), {
  subtitle: null,
  meta: null,
  statuses: () => [],
  interactive: false,
  divider: true,
});

const emit = defineEmits<{
  activate: [];
}>();

const statusClass = computed(() => (status: PathStatus) => {
  switch (status.tone) {
    case "info":
      return "pill pill--info";
    case "warning":
      return "pill pill--note";
    case "danger":
      return "pill danger-pill";
    default:
      return "pill";
  }
});

function activate() {
  if (props.interactive) emit("activate");
}
</script>

<template>
  <div :class="`manager-path-row${divider ? ' manager-path-row--divider' : ''}`">
    <slot name="leading" />
    <component
      :is="interactive ? 'button' : 'div'"
      :aria-controls="interactive ? ariaControls : undefined"
      :aria-expanded="interactive ? ariaExpanded : undefined"
      :class="`manager-path-row__body${interactive ? ' manager-path-row__body--button' : ''}`"
      :type="interactive ? 'button' : undefined"
      @click="activate"
    >
      <span class="manager-path-row__headline">
        <span class="manager-path-row__title">{{ title }}</span>
        <slot name="status" />
        <span
          v-for="status in statuses"
          :key="`${status.tone ?? 'muted'}-${status.label}`"
          :class="statusClass(status)"
        >{{ status.label }}</span>
      </span>
      <span v-if="subtitle" class="manager-path-row__subtitle">{{ subtitle }}</span>
      <span v-if="meta" class="manager-path-row__meta">{{ meta }}</span>
      <slot />
    </component>
    <div v-if="$slots.actions" class="manager-path-row__actions">
      <slot name="actions" />
    </div>
  </div>
</template>
