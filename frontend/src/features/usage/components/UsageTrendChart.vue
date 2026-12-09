<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useElementSize } from "@vueuse/core";
import { formatTokenCount } from "@shared/lib/format";
import { clampCenteredOffset } from "@shared/lib/tooltip-position";
import { niceCeil } from "../model";
import "./usage-trend-chart.css";

export type UsageChartSeries = {
  sourceApp: string;
  label: string;
  color: string;
  values: number[];
};

type UsageTrendChartProps = {
  axis: string[];
  series: UsageChartSeries[];
  // day 轴的标签取 "MM-DD",hour 轴的 bucket 本身就是 "HH"。
  xLabelMode?: "day" | "hour";
};

const props = defineProps<UsageTrendChartProps>();

// 小时桶是区间量（"23" = 23:00–24:00）：刻度画 0..24 的边界时刻，折线两端
// 补半个桶的平段，从 0 点铺满到 24 点，避免末桶 "23" 被读成"统计到 23:00
// 截止"，也避免线段在轴两端留空。
const isHourMode = computed(() => props.xLabelMode === "hour");
const HOUR_BOUNDS = 24;

// 宽度跟随容器、高度固定:SVG 用真实像素绘制(viewBox 与渲染尺寸 1:1),
// 文字不随窗口缩放变形;容器未测出前用兑底宽,挂载后立即校正。
const chartEl = ref<HTMLElement | null>(null);
const { width: measuredWidth } = useElementSize(chartEl);
const VIEW_HEIGHT = 260;
const PAD = { top: 16, right: 16, bottom: 30, left: 60 };
const viewWidth = computed(() => Math.max(measuredWidth.value, 320));
const innerWidth = computed(() => viewWidth.value - PAD.left - PAD.right);
const INNER_HEIGHT = VIEW_HEIGHT - PAD.top - PAD.bottom;

const maxY = computed(() => {
  const peak = Math.max(
    0,
    ...props.series.flatMap((item) => item.values)
  );
  return niceCeil(peak);
});

const gridTicks = computed(() =>
  [0, 0.25, 0.5, 0.75, 1].map((ratio) => ({
    label: formatTokenCount(maxY.value * ratio),
    y: PAD.top + INNER_HEIGHT - ratio * INNER_HEIGHT,
  }))
);

// 小时模式数据点落在桶中点(区间量),日模式落在桶位置。
function xAt(index: number): number {
  if (isHourMode.value) {
    return PAD.left + ((index + 0.5) / props.axis.length) * innerWidth.value;
  }
  const last = props.axis.length - 1;
  if (last <= 0) {
    return PAD.left + innerWidth.value / 2;
  }
  return PAD.left + (index / last) * innerWidth.value;
}

function yAt(value: number): number {
  return PAD.top + INNER_HEIGHT - (value / maxY.value) * INNER_HEIGHT;
}

// 折线顶点落在桶中点,再在两端各补一个与首/末桶同高的端点(轴两端),
// 线段因此铺满 0 点到 24 点,顶点与悬停圆点位置一致。
function hourLinePoints(values: number[]): string {
  if (values.length === 0) {
    return "";
  }
  const vertices = values.map(
    (value, index) => [xAt(index), yAt(value)] as [number, number]
  );
  const points: Array<[number, number]> = [
    [PAD.left, vertices[0][1]],
    ...vertices,
    [PAD.left + innerWidth.value, vertices[vertices.length - 1][1]],
  ];
  return points.map(([x, y]) => `${x},${y}`).join(" ");
}

const lines = computed(() =>
  props.series.map((item) => ({
    ...item,
    points: isHourMode.value
      ? hourLinePoints(item.values)
      : item.values.map((value, index) => `${xAt(index)},${yAt(value)}`).join(" "),
  }))
);

// x 轴标签密度:文字已按真实像素渲染,按 11px 字号下标签实宽估算
// (day 标签"MM-DD"约 33px、hour"HH"约 14px,留余量取间距 40/24);
// 轴点超过上限时按固定步长抽稀,保证相邻标签严格等距。
// 小时模式是边界刻度:步长取 24 的因子,末刻度 24 与首刻度 0 必然都在。
const xTicks = computed(() => {
  const count = props.axis.length;
  if (count === 0) {
    return [];
  }
  const minSpacing = isHourMode.value ? 24 : 40;
  const maxLabels = Math.floor(innerWidth.value / minSpacing) + 1;
  if (isHourMode.value) {
    const step = [1, 2, 3, 4, 6, 8, 12, 24].find(
      (divisor) => HOUR_BOUNDS / divisor + 1 <= maxLabels
    ) ?? HOUR_BOUNDS;
    const ticks: Array<{ x: number; label: string }> = [];
    for (let hour = 0; hour <= HOUR_BOUNDS; hour += step) {
      ticks.push({
        x: PAD.left + (hour / HOUR_BOUNDS) * innerWidth.value,
        label: String(hour),
      });
    }
    return ticks;
  }
  const step = Math.max(1, Math.ceil(count / maxLabels));
  const ticks: Array<{ x: number; label: string }> = [];
  for (let index = 0; index < count; index += step) {
    const bucket = props.axis[index];
    ticks.push({ x: xAt(index), label: bucket.slice(5) });
  }
  return ticks;
});

// 图例是曲线颜色的常驻对照:tooltip 一次只能读一个时间点,不能代替图例。
// 按窗口总量降序,和来源下拉的占比顺序一致。
const legend = computed(() =>
  props.series
    .map((item) => ({
      ...item,
      total: item.values.reduce((sum, value) => sum + value, 0),
    }))
    .filter((item) => item.total > 0)
    .sort((left, right) => right.total - left.total)
);

// 单点轴画不出线段,退化为每个有消耗的来源一个圆点。
const pointSeries = computed(() =>
  props.series.filter((item) => (item.values[0] ?? 0) > 0)
);

const hoverIndex = ref<number | null>(null);

// 窗口或筛选变化后旧索引可能已经指向另一个桶,先收掉浮层;
// 鼠标/键盘重新进入时再按新数据取点。
watch(
  () => [props.axis, props.series],
  () => {
    hoverIndex.value = null;
  }
);

function handleMove(event: MouseEvent) {
  const target = event.currentTarget as SVGSVGElement;
  const bounds = target.getBoundingClientRect();
  // viewBox 与渲染像素 1:1,无需比例折算
  const viewX = event.clientX - bounds.left;
  const last = props.axis.length - 1;
  if (last <= 0) {
    hoverIndex.value = props.axis.length === 1 ? 0 : null;
    return;
  }
  const ratio = (viewX - PAD.left) / innerWidth.value;
  if (isHourMode.value) {
    // 桶中点几何下按区间归属取桶,而不是就近取点。
    const clamped = Math.min(1, Math.max(0, ratio));
    hoverIndex.value = Math.min(last, Math.floor(clamped * props.axis.length));
    return;
  }
  hoverIndex.value = Math.min(last, Math.max(0, Math.round(ratio * last)));
}

function moveHover(offset: number) {
  const last = props.axis.length - 1;
  if (last < 0) {
    return;
  }
  const current = hoverIndex.value ?? last;
  hoverIndex.value = Math.min(last, Math.max(0, current + offset));
}

function handleKeydown(event: KeyboardEvent) {
  switch (event.key) {
    case "ArrowLeft":
      event.preventDefault();
      moveHover(-1);
      break;
    case "ArrowRight":
      event.preventDefault();
      moveHover(1);
      break;
    case "Home":
      event.preventDefault();
      hoverIndex.value = props.axis.length > 0 ? 0 : null;
      break;
    case "End":
      event.preventDefault();
      hoverIndex.value = props.axis.length > 0 ? props.axis.length - 1 : null;
      break;
    case "Escape":
      hoverIndex.value = null;
      break;
  }
}

// 聚焦进入看最近一个桶;离开图表(含 Tab 移走)收掉浮层,避免焦点已经
// 不在图上、tooltip 还挂着。
function handleFocus() {
  if (hoverIndex.value === null && props.axis.length > 0) {
    hoverIndex.value = props.axis.length - 1;
  }
}

function handleBlur() {
  hoverIndex.value = null;
}

const hoverX = computed(() =>
  hoverIndex.value === null ? null : xAt(hoverIndex.value)
);

const hoverRows = computed(() => {
  if (hoverIndex.value === null) {
    return [];
  }
  const index = hoverIndex.value;
  return props.series
    .map((item) => ({
      sourceApp: item.sourceApp,
      label: item.label,
      color: item.color,
      value: item.values[index] ?? 0,
    }))
    .filter((item) => item.value > 0)
    .sort((left, right) => right.value - left.value);
});

const hoverTotal = computed(() =>
  hoverRows.value.reduce((sum, item) => sum + item.value, 0)
);

const chartAriaLabel = computed(
  () =>
    `各 Agent ${isHourMode.value ? "每小时" : "每日"} token 消耗折线图；聚焦后可用左右方向键查看具体时间点`
);

// 小时桶标题按区间展示（"23:00–24:00"），日期桶标题原样。
const tooltipTitle = computed(() => {
  if (hoverIndex.value === null) {
    return "";
  }
  const bucket = props.axis[hoverIndex.value];
  return isHourMode.value
    ? `${bucket}:00–${Number(bucket) + 1}:00`
    : bucket;
});

// tooltip 跟随悬停竖线,viewBox 已是像素坐标,直接定位。
// 气泡以光标线居中（CSS translateX(-50%)），悬停到最左/最右时会被容器边缘裁掉，
// 因此把中心点夹取到容器内；宽度实测，首帧按 CSS 的 min-width 兜底。
const CHART_TOOLTIP_MIN_WIDTH = 148;
const tooltipEl = ref<HTMLElement | null>(null);
const { width: tooltipWidth } = useElementSize(tooltipEl);

const tooltipLeft = computed(() => {
  if (hoverX.value === null) return 0;
  return clampCenteredOffset({
    center: hoverX.value,
    bubbleWidth: Math.max(tooltipWidth.value, CHART_TOOLTIP_MIN_WIDTH),
    containerWidth: viewWidth.value,
  });
});
</script>

<template>
  <div class="usage-chart">
    <ul v-if="legend.length > 0" class="usage-chart__legend">
      <li
        v-for="item in legend"
        :key="item.sourceApp"
        class="usage-chart__legend-item"
      >
        <span
          class="usage-chart__legend-dot"
          :style="{ background: item.color }"
        />
        <span class="usage-chart__legend-label">{{ item.label }}</span>
        <span class="usage-chart__legend-total">{{ formatTokenCount(item.total) }}</span>
      </li>
    </ul>

    <div ref="chartEl" class="usage-chart__plot">
      <svg
        :aria-label="chartAriaLabel"
        :viewBox="`0 0 ${viewWidth} ${VIEW_HEIGHT}`"
        class="usage-chart__svg"
        role="img"
        tabindex="0"
        @blur="handleBlur"
        @focus="handleFocus"
        @keydown="handleKeydown"
        @mousemove="handleMove"
        @mouseleave="hoverIndex = null"
      >
        <g v-for="tick in gridTicks" :key="tick.label">
          <line
            class="usage-chart__grid"
            :x1="PAD.left"
            :x2="viewWidth - PAD.right"
            :y1="tick.y"
            :y2="tick.y"
          />
          <text class="usage-chart__axis-label" :x="PAD.left - 8" :y="tick.y + 4" text-anchor="end">
            {{ tick.label }}
          </text>
        </g>

        <text
          v-for="tick in xTicks"
          :key="tick.label"
          class="usage-chart__axis-label"
          :x="tick.x"
          :y="VIEW_HEIGHT - 8"
          text-anchor="middle"
        >
          {{ tick.label }}
        </text>

        <template v-if="axis.length > 1">
          <polyline
            v-for="line in lines"
            :key="line.sourceApp"
            class="usage-chart__line"
            :points="line.points"
            :stroke="line.color"
          />
        </template>
        <template v-else-if="axis.length === 1">
          <!-- 单点窗口画不出线段,退化为每个有消耗的来源一个圆点。 -->
          <circle
            v-for="line in pointSeries"
            :key="`point-${line.sourceApp}`"
            class="usage-chart__dot"
            :cx="xAt(0)"
            :cy="yAt(line.values[0] ?? 0)"
            :fill="line.color"
            r="3.5"
          />
        </template>

        <template v-if="hoverIndex !== null">
          <line
            class="usage-chart__cursor"
            :x1="hoverX!"
            :x2="hoverX!"
            :y1="PAD.top"
            :y2="PAD.top + INNER_HEIGHT"
          />
          <template v-if="axis.length > 1">
            <circle
              v-for="line in hoverRows"
              :key="`hover-${line.sourceApp}`"
              class="usage-chart__dot"
              :cx="hoverX!"
              :cy="yAt(line.value)"
              :fill="line.color"
              r="3.5"
            />
          </template>
        </template>
      </svg>

      <div
        v-if="hoverIndex !== null"
        ref="tooltipEl"
        aria-live="polite"
        class="usage-chart__tooltip"
        role="status"
        :style="{ left: `${tooltipLeft}px` }"
      >
        <div class="usage-chart__tooltip-day">{{ tooltipTitle }}</div>
        <div v-if="hoverRows.length === 0" class="usage-chart__tooltip-empty">
          无消耗
        </div>
        <div
          v-for="row in hoverRows"
          :key="row.sourceApp"
          class="usage-chart__tooltip-row"
        >
          <span class="usage-chart__tooltip-dot" :style="{ background: row.color }" />
          <span class="usage-chart__tooltip-label">{{ row.label }}</span>
          <span class="usage-chart__tooltip-value">
            {{ formatTokenCount(row.value) }}
          </span>
        </div>
        <div v-if="hoverRows.length > 0" class="usage-chart__tooltip-total">
          <span>合计</span>
          <span>{{ formatTokenCount(hoverTotal) }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
