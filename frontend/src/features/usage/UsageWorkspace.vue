<script setup lang="ts">
import { computed, onMounted, watch } from "vue";
import { useLoadElapsed } from "@shared/lib/use-load-elapsed";
import AppCard from "@shared/ui/AppCard.vue";
import AppPageHeader from "@shared/ui/AppPageHeader.vue";
import AppSelect, { type AppSelectOption } from "@shared/ui/AppSelect.vue";
import UsageMetricsRow from "./components/UsageMetricsRow.vue";
import UsageTrendChart from "./components/UsageTrendChart.vue";
import { useUsageState } from "./composables/useUsageState";
import {
  ALL_MODELS,
  ALL_SOURCES,
  USAGE_WINDOWS,
  buildDayAxis,
  buildHourAxis,
  computeMetrics,
  formatSourceAppName,
  localTodayDay,
  modelFilteredSources,
  sourceColor,
  sourceSeries,
  todaySources,
  windowModelSummaries,
  windowSourceSummaries,
  windowSources,
  type NormalizedUsageSource,
  type UsageSourceFilter,
  type UsageWindowDays
} from "./model";
import type { UsageSourceStats } from "./types";
import { totalConsumedTokens } from "../sessions/token-usage";
import "./styles.css";

const {
  stats,
  loading,
  error,
  windowDays,
  selectedSource,
  selectedModel,
  loadUsageStats,
  setWindowDays,
  setSelectedSource,
  setSelectedModel
} = useUsageState();

onMounted(loadUsageStats);

// 载入中状态的实时耗时:首扫大体积转录时让用户看到等了多久。
const loadElapsed = useLoadElapsed(loading);

// days=1 是今日窗口:轴与序列切换为小时粒度,今日序列以后端统计时刻的
// "今天"为准,跨午夜后点刷新即可拿到新一天。
const isTodayMode = computed(() => windowDays.value === 1);

const windowLabel = computed(
  () => USAGE_WINDOWS.find((option) => option.days === windowDays.value)?.label ?? ""
);

const axis = computed(() =>
  isTodayMode.value
    ? buildHourAxis()
    : buildDayAxis(
        (stats.value?.sources ?? []).flatMap((source) => (source.days ?? []).map((point) => point.day)),
        windowDays.value as UsageWindowDays,
        localTodayDay()
      )
);

// 后端给的是全周期序列:窗口模式下裁剪到轴内,今日模式取今日小时桶。
function windowNormalized(sources: UsageSourceStats[]): NormalizedUsageSource[] {
  return isTodayMode.value ? todaySources(sources) : windowSources(sources, axis.value);
}

const allSources = computed(() => stats.value?.sources ?? []);

// 来源筛选先裁剪来源;模型候选随之变化(选中某 agent 后只看它的模型)。
const agentSources = computed(() =>
  allSources.value.filter(
    (source) =>
      selectedSource.value === ALL_SOURCES || source.sourceApp === selectedSource.value
  )
);

// 模型未筛选时用来源总量;选中模型后落到模型切片口径(切片只覆盖能取到
// 模型信息的消耗)。
const normalizedSources = computed(() =>
  selectedModel.value === ALL_MODELS
    ? windowNormalized(agentSources.value)
    : modelFilteredSources(agentSources.value, axis.value, selectedModel.value, isTodayMode.value)
);
const metrics = computed(() => computeMetrics(normalizedSources.value, axis.value));

// 两个下拉只列窗口内在用的项,按消耗降序并带窗口占比;来源占比是各来源的
// 窗口总量口径,不随模型筛选变化,模型占比分母是模型切片总量。
const sourceOptions = computed<AppSelectOption[]>(() => [
  { value: ALL_SOURCES, label: "全部" },
  ...windowSourceSummaries(windowNormalized(allSources.value), axis.value).map((item) => ({
    value: item.sourceApp,
    label: `${formatSourceAppName(item.sourceApp)} · ${Math.round(item.share * 100)}%`
  }))
]);

const modelOptions = computed<AppSelectOption[]>(() => [
  { value: ALL_MODELS, label: "全部" },
  ...windowModelSummaries(agentSources.value, axis.value, isTodayMode.value).map((item) => ({
    value: item.model,
    label: `${item.model} · ${Math.round(item.share * 100)}%`
  }))
]);

// 候选项随窗口与来源变化:已选项不再可用时回到"全部",避免控件停在列表外的值。
watch(sourceOptions, (options) => {
  if (!options.some((option) => option.value === selectedSource.value)) {
    setSelectedSource(ALL_SOURCES);
  }
});

watch(modelOptions, (options) => {
  if (!options.some((option) => option.value === selectedModel.value)) {
    setSelectedModel(ALL_MODELS);
  }
});

// AppSelect 的 model 是字符串,这里桥接到类型化的选择值。
const sourceSelectValue = computed<string>({
  get: () => selectedSource.value,
  set: (next) => setSelectedSource(next as UsageSourceFilter)
});

const modelSelectValue = computed<string>({
  get: () => selectedModel.value,
  set: (next) => setSelectedModel(next)
});

// 原生 select 会裁切超长模型名;标题保留完整值,悬停可读。
const sourceSelectTitle = computed(() =>
  selectedSource.value === ALL_SOURCES
    ? "全部 Agent"
    : formatSourceAppName(selectedSource.value)
);
const modelSelectTitle = computed(() =>
  selectedModel.value === ALL_MODELS ? "全部模型" : selectedModel.value
);

// 窗口内是否有任何来源产生过消耗:决定空态文案与曲线是否绘制;不随筛选
// 变化,筛选后无数据走"当前筛选"空态。
const hasWindowUsage = computed(() => {
  const sources = isTodayMode.value
    ? todaySources(allSources.value)
    : windowSources(allSources.value, axis.value);
  return sources.some((source) =>
    source.points.some((point) => totalConsumedTokens(point.usage) > 0)
  );
});

const chartSeries = computed(() =>
  normalizedSources.value
    // 窗口内无消耗的来源不画曲线:全 0 线没有信息量,tooltip 还会冒出 0 行
    .filter((source) => source.points.some((point) => totalConsumedTokens(point.usage) > 0))
    .map((source) => ({
      sourceApp: source.sourceApp,
      label: formatSourceAppName(source.sourceApp),
      color: sourceColor(source.sourceApp),
      values: sourceSeries(source.points, axis.value)
    }))
);

// 标题说清曲线画的是"各来源",不是合并总量;模型筛选时把口径补进副标题。
const chartTitle = computed(() =>
  isTodayMode.value ? "各 Agent 每小时消耗" : "各 Agent 每日消耗"
);

// 归桶方式已经由坐标轴本身表达,只在模型筛选时补充口径。
const chartMeta = computed(() =>
  selectedModel.value === ALL_MODELS ? "" : `仅统计模型 ${selectedModel.value}`
);

const hasActiveFilters = computed(
  () => selectedSource.value !== ALL_SOURCES || selectedModel.value !== ALL_MODELS
);

// 切换来源本身会重置模型;这里复用同一条入口,避免两处状态各清一半。
function clearFilters() {
  setSelectedSource(ALL_SOURCES);
}
</script>

<template>
  <div class="usage-workspace">
    <!-- 吸顶外壳自持(padding/背景/底边线),行内结构交给共享页头 -->
    <header class="usage-header">
      <AppPageHeader
        meta="各 Agent 的 token 消耗与缓存效率"
        title="会话统计"
      />
      <!-- 筛选与窗口是一行独立工具栏,从页面左边开始排;不占页头右侧 -->
      <div class="usage-toolbar">
        <AppSelect
          v-model="sourceSelectValue"
          aria-label="选择 Agent 工具"
          class-name="usage-filter-select"
          label="Agent"
          :options="sourceOptions"
          :title="sourceSelectTitle"
        />
        <AppSelect
          v-model="modelSelectValue"
          aria-label="选择模型"
          class-name="usage-filter-select"
          label="模型"
          :options="modelOptions"
          :title="modelSelectTitle"
        />
        <div class="usage-window-switcher" role="group" aria-label="时间窗口">
          <button
            v-for="option in USAGE_WINDOWS"
            :key="option.days"
            type="button"
            :class="`usage-window-switcher__button${option.days === windowDays ? ' is-active' : ''}`"
            @click="setWindowDays(option.days)"
          >
            {{ option.label }}
          </button>
        </div>
        <!-- 按钮定宽,文案在"刷新/刷新中"间切换时不会推动左侧控件 -->
        <button
          type="button"
          :aria-busy="loading"
          class="secondary-button usage-refresh-button"
          :disabled="loading"
          @click="loadUsageStats"
        >
          {{ loading ? "刷新中" : "刷新" }}
        </button>
      </div>
    </header>

    <p v-if="error" class="usage-error">
      {{ error }}
      <button type="button" class="usage-error__retry" @click="loadUsageStats">重试</button>
    </p>

    <div v-if="loading && !stats" class="usage-loading">
      正在扫描各 agent 的会话用量,首次扫描大体积转录需要一点时间…
      <span class="usage-loading__elapsed">已用时 {{ loadElapsed.text }}</span>
      <div class="usage-loading__bar" />
    </div>

    <template v-else-if="stats">
      <UsageMetricsRow
        :day-count="axis.length"
        :metrics="metrics"
        :mode="isTodayMode ? 'today' : 'window'"
        :window-label="windowLabel"
      />

      <AppCard class="usage-chart-card">
        <template #header>{{ chartTitle }}</template>
        <template v-if="chartMeta" #headerMeta>{{ chartMeta }}</template>
        <div v-if="!hasWindowUsage" class="usage-empty">暂无用量数据</div>
        <div v-else-if="chartSeries.length === 0" class="usage-empty">
          <span>当前筛选条件下没有消耗数据</span>
          <button
            v-if="hasActiveFilters"
            type="button"
            class="secondary-button usage-empty__action"
            @click="clearFilters"
          >
            清除筛选
          </button>
        </div>
        <UsageTrendChart
          v-else
          :axis="axis"
          :series="chartSeries"
          :x-label-mode="isTodayMode ? 'hour' : 'day'"
        />
      </AppCard>
    </template>

    <div v-else class="usage-empty">暂无用量数据</div>
  </div>
</template>
