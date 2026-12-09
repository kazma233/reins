<script setup lang="ts">
import { computed } from "vue";
import { formatTokenCount } from "@shared/lib/format";
import { formatCacheHitRate } from "../../sessions/token-usage";
import { usageComposition, type UsageMetrics } from "../model";
import "./usage-metrics-row.css";

type UsageMetricsRowProps = {
  metrics: UsageMetrics;
  // 今日窗口没有"日均"概念,总量标签也随之切换。
  mode?: "window" | "today";
  // 时间窗口文案(今日/7 天/30 天/90 天/全部),用于总量标签。
  windowLabel?: string;
  // 轴内自然日数量,只用于解释日均口径。
  dayCount?: number;
};

const props = withDefaults(defineProps<UsageMetricsRowProps>(), {
  mode: "window",
  windowLabel: "全部",
  dayCount: 0,
});

const totalLabel = computed(() => {
  if (props.mode === "today") {
    return "今日总消耗";
  }
  if (props.windowLabel === "全部") {
    return "累计总消耗";
  }
  return `${props.windowLabel}总消耗`;
});

// 总消耗的四项构成:堆叠条负责一眼看比例,图例保留精确值。
const composition = computed(() =>
  usageComposition(props.metrics).map((part) => ({
    ...part,
    text: formatTokenCount(part.value),
  }))
);

const compositionLabel = computed(() =>
  composition.value.map((part) => `${part.label} ${part.text}`).join("，")
);

const dailyAverageMeta = computed(() =>
  props.dayCount > 0
    ? `按 ${props.dayCount} 个自然日平均`
    : "按窗口内自然日平均"
);
</script>

<template>
  <div class="usage-metrics">
    <div class="usage-metric usage-metric--primary">
      <span class="usage-metric__label">{{ totalLabel }}</span>
      <span class="usage-metric__value">{{ formatTokenCount(metrics.totalTokens) }}</span>
      <div
        class="usage-composition"
        role="img"
        :aria-label="compositionLabel"
      >
        <span
          v-for="part in composition"
          :key="part.key"
          :class="['usage-composition__segment', `usage-composition__segment--${part.key}`]"
          :style="{ width: `${part.share * 100}%` }"
        />
      </div>
      <ul class="usage-composition__legend">
        <li
          v-for="part in composition"
          :key="part.key"
          class="usage-composition__legend-item"
        >
          <span
            :class="['usage-composition__dot', `usage-composition__dot--${part.key}`]"
          />
          <span class="usage-composition__legend-label">{{ part.label }}</span>
          <span class="usage-composition__legend-value">{{ part.text }}</span>
        </li>
      </ul>
    </div>
    <div v-if="mode === 'window'" class="usage-metric">
      <span class="usage-metric__label">日均消耗</span>
      <span class="usage-metric__value">{{ formatTokenCount(metrics.dailyAverage) }}</span>
      <span class="usage-metric__meta">{{ dailyAverageMeta }}</span>
    </div>
    <div class="usage-metric">
      <span class="usage-metric__label">缓存命中率</span>
      <span class="usage-metric__value">{{ formatCacheHitRate(metrics.cacheHitRate) }}</span>
      <span class="usage-metric__meta">缓存读 / (输入 + 缓存读)</span>
    </div>
  </div>
</template>
