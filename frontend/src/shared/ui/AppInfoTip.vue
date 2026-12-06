<script setup lang="ts">
import AppTooltip from "./AppTooltip.vue";
import "./app-info-tip.css";

// 图标只负责触发提示；完整说明同时放进 aria-label，键盘聚焦即可由读屏读出。
type AppInfoTipProps = {
  tip: string;
  placement?: "bottom" | "top";
  align?: "start" | "end";
};

withDefaults(defineProps<AppInfoTipProps>(), {
  placement: "top",
  align: "start",
});
</script>

<template>
  <AppTooltip
    :align="align"
    :placement="placement"
    :tip="tip"
    trigger-class="app-info-tip__trigger"
  >
    <span
      :aria-label="`说明：${tip}`"
      class="app-info-tip"
      role="img"
      tabindex="0"
      @click.stop
    >
      <svg aria-hidden="true" focusable="false" viewBox="0 0 16 16">
        <circle cx="8" cy="8" r="6.25" />
        <path d="M8 7.25v4" />
        <path d="M8 4.75h.01" />
      </svg>
    </span>
  </AppTooltip>
</template>
