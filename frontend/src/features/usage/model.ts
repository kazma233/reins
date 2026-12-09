import { AGENT_ID_ALIASES, AGENT_LABELS } from "@shared/lib/agent-labels";
// token 展示口径与 sessions 共用（域边界决策白名单豁免的唯一条目）。
import { cacheHitRate, totalConsumedTokens } from "../sessions/token-usage";
import { SourceApp } from "./types";
import type {
  SessionTokenUsage,
  UsageStats,
  UsageSourceStats,
} from "./types";

// 每来源固定颜色:曲线与悬停圆点共用,同一 agent 视觉一致。
// 色板取浅色主题下可区分的六个色相,避开 danger/success 等语义色。
// $zero 是 bindings 枚举的 Go 零值占位，wire 上不会有意出现，映射为中性灰。
export const SOURCE_COLORS: Record<SourceApp, string> = {
  [SourceApp.SourceCodex]: "#0052ff",
  [SourceApp.SourceClaudeCode]: "#d97706",
  [SourceApp.SourceOpenCode]: "#16a34a",
  [SourceApp.SourcePi]: "#9333ea",
  [SourceApp.SourceGrokBuild]: "#dc2626",
  [SourceApp.SourceZcode]: "#0e7490",
  [SourceApp.SourceDsh]: "#db2777",
  [SourceApp.$zero]: "#64748b"
};

// days=1 是"今日"窗口:轴与序列切换为小时粒度;0 表示全部。
export const USAGE_WINDOWS = [
  { days: 1, label: "今日" },
  { days: 7, label: "7 天" },
  { days: 30, label: "30 天" },
  { days: 90, label: "90 天" },
  { days: 0, label: "全部" },
] as const;

export type UsageWindowDays = (typeof USAGE_WINDOWS)[number]["days"];

// 来源筛选是统计页的本地裁剪值域，与 sessions 列表请求的 source_app="all"
// 是两回事，不经 sessions 域借道（域边界决策 usage 条目）。
export type UsageSourceFilter = SourceApp | "all";

export const ALL_SOURCES: "all" = "all";

// 产品名走生成的 agent-labels（单一来源在 internal/agents），组合方式与
// sessions 的 formatSourceAppName 同款。
export function formatSourceAppName(sourceApp: SourceApp): string {
  const canonicalId = AGENT_ID_ALIASES[sourceApp] ?? sourceApp;
  return AGENT_LABELS[canonicalId] ?? sourceApp;
}

// 模型名取自转录,不会等于 "all"。
export const ALL_MODELS = "all";

export function isUsageWindowDays(value: number): value is UsageWindowDays {
  return USAGE_WINDOWS.some((option) => option.days === value);
}

// 总消耗口径见 sessions/token-usage.ts(与会话列表、详情共用同一份)。
export function sourceColor(sourceApp: SourceApp): string {
  return SOURCE_COLORS[sourceApp] ?? "#64748b";
}

// 统一的桶序列:窗口模式下 bucket 是 "YYYY-MM-DD",今日模式下是 "HH"。
// 指标、占比与曲线都消费这份归一形态,避免两套平行逻辑。
export type UsageBucketPoint = { bucket: string; usage: SessionTokenUsage };

export type NormalizedUsageSource = {
  sourceApp: SourceApp;
  points: UsageBucketPoint[];
};

// 窗口模式:把日序列裁剪到轴内(轴外消耗不计入指标与占比)。
export function windowSources(
  sources: UsageSourceStats[],
  axis: string[]
): NormalizedUsageSource[] {
  const inWindow = new Set(axis);
  return sources.map((source) => ({
    sourceApp: source.sourceApp,
    points: (source.days ?? [])
      .filter((point) => inWindow.has(point.day))
      .map((point) => ({ bucket: point.day, usage: point.usage })),
  }));
}

// 今日模式:todayHours 转成两位小时串桶。
export function todaySources(sources: UsageSourceStats[]): NormalizedUsageSource[] {
  return sources.map((source) => ({
    sourceApp: source.sourceApp,
    points: (source.todayHours ?? []).map((point) => ({
      bucket: String(point.hour).padStart(2, "0"),
      usage: point.usage,
    })),
  }));
}

// ---------------------------------------------------------------------------
// 模型维度:切片来自后端 modelDays/modelTodayHours,只覆盖能取到模型信息
// 的消耗,与来源总量天然不等(取不到模型的来源/事件不参与)。
// ---------------------------------------------------------------------------

type ModelSlice = { model: string; bucket: string; usage: SessionTokenUsage };

// 窗口内的模型切片:窗口模式按日桶裁剪,今日模式取今日小时。
function windowModelSlices(
  sources: UsageSourceStats[],
  axis: string[],
  isToday: boolean
): Array<{ sourceApp: SourceApp; slices: ModelSlice[] }> {
  const inAxis = new Set(axis);
  return sources.map((source) => ({
    sourceApp: source.sourceApp,
    slices: isToday
      ? (source.modelTodayHours ?? []).map((point) => ({
          model: point.model,
          bucket: String(point.hour).padStart(2, "0"),
          usage: point.usage,
        }))
      : (source.modelDays ?? [])
          .filter((point) => inAxis.has(point.day))
          .map((point) => ({ model: point.model, bucket: point.day, usage: point.usage })),
  }));
}

export type UsageModelSummary = {
  model: string;
  tokens: number;
  share: number;
};

// 窗口内各模型的消耗与占比(跨来源按模型名合并),按消耗降序;占比分母是
// 模型切片总和,不是来源总量。
export function windowModelSummaries(
  sources: UsageSourceStats[],
  axis: string[],
  isToday: boolean
): UsageModelSummary[] {
  const totals = new Map<string, number>();
  for (const source of windowModelSlices(sources, axis, isToday)) {
    for (const slice of source.slices) {
      totals.set(
        slice.model,
        (totals.get(slice.model) ?? 0) + totalConsumedTokens(slice.usage)
      );
    }
  }

  const total = [...totals.values()].reduce((sum, value) => sum + value, 0);
  return [...totals]
    .map(([model, tokens]) => ({
      model,
      tokens,
      share: total > 0 ? tokens / total : 0,
    }))
    .filter((item) => item.tokens > 0)
    .sort((left, right) => right.tokens - left.tokens);
}

// 模型筛选激活时的来源序列:points 只保留选中模型的切片,同桶多来源合并。
export function modelFilteredSources(
  sources: UsageSourceStats[],
  axis: string[],
  model: string,
  isToday: boolean
): NormalizedUsageSource[] {
  return windowModelSlices(sources, axis, isToday).map((source) => {
    const byBucket = new Map<string, SessionTokenUsage>();
    for (const slice of source.slices) {
      if (slice.model !== model) {
        continue;
      }
      const sum = byBucket.get(slice.bucket);
      if (sum) {
        sum.inputTokens += slice.usage.inputTokens;
        sum.outputTokens += slice.usage.outputTokens;
        sum.cacheReadTokens += slice.usage.cacheReadTokens;
        sum.cacheWriteTokens += slice.usage.cacheWriteTokens;
      } else {
        byBucket.set(slice.bucket, { ...slice.usage });
      }
    }
    return {
      sourceApp: source.sourceApp,
      points: [...byBucket].map(([bucket, usage]) => ({ bucket, usage })),
    };
  });
}

// 今日窗口的日期轴:固定 0..23 点,无消耗的小时补零。
export function buildHourAxis(): string[] {
  return Array.from({ length: 24 }, (_, hour) => String(hour).padStart(2, "0"));
}

// 日期轴:窗口裁剪后补齐中间缺失的天,曲线在无消耗日回落到 0 而不是被压缩。
// day 是 YYYY-MM-DD(本地时区),字典序即时间序;today 注入以便测试。
export function buildDayAxis(
  days: Iterable<string>,
  windowDays: UsageWindowDays,
  today: string
): string[] {
  const present = [...new Set(days)].filter((day) => day <= today).sort();
  if (present.length === 0) {
    return [];
  }

  const windowStart =
    windowDays > 1 ? shiftDay(today, -(windowDays - 1)) : present[0];
  const start = windowStart > present[0] ? windowStart : present[0];

  const axis: string[] = [];
  for (let day = start; day <= today; day = shiftDay(day, 1)) {
    axis.push(day);
  }
  return axis;
}

// 补洞/裁剪只做日期搬移,用 UTC 日运算避免本地时区的夏令时跳变。
export function shiftDay(day: string, offsetDays: number): string {
  const [year, month, date] = day.split("-").map(Number);
  const shifted = new Date(Date.UTC(year, month - 1, date) + offsetDays * 86_400_000);
  const pad = (value: number) => String(value).padStart(2, "0");
  return `${shifted.getUTCFullYear()}-${pad(shifted.getUTCMonth() + 1)}-${pad(shifted.getUTCDate())}`;
}

// 与后端 day_key 同为本地时区:窗口右端点锚定"今天"。
export function localTodayDay(): string {
  const now = new Date();
  const pad = (value: number) => String(value).padStart(2, "0");
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

export function sourceSeries(points: UsageBucketPoint[], axis: string[]): number[] {
  const byBucket = new Map(
    points.map((point) => [point.bucket, totalConsumedTokens(point.usage)])
  );
  return axis.map((bucket) => byBucket.get(bucket) ?? 0);
}

export type UsageSourceSummary = {
  sourceApp: SourceApp;
  tokens: number;
  share: number;
};

// 当前轴内各来源的总消耗与占比,按消耗降序排列。
export function windowSourceSummaries(
  sources: NormalizedUsageSource[],
  axis: string[]
): UsageSourceSummary[] {
  const inAxis = new Set(axis);
  const summaries = sources.map((source) => {
    const tokens = source.points
      .filter((point) => inAxis.has(point.bucket))
      .reduce((sum, point) => sum + totalConsumedTokens(point.usage), 0);
    return {
      sourceApp: source.sourceApp,
      tokens,
      share: 0,
    };
  });

  const total = summaries.reduce((sum, item) => sum + item.tokens, 0);
  for (const item of summaries) {
    item.share = total > 0 ? item.tokens / total : 0;
  }

  return summaries
    .filter((item) => item.tokens > 0)
    .sort((left, right) => right.tokens - left.tokens);
}

export type UsageMetrics = {
  totalTokens: number;
  inputTokens: number;
  outputTokens: number;
  cacheReadTokens: number;
  cacheWriteTokens: number;
  dailyAverage: number;
  // 0..1;null 表示轴内没有输入与缓存读,无法计算。
  cacheHitRate: number | null;
};

export type UsageCompositionPart = {
  key: "input" | "output" | "cacheRead" | "cacheWrite";
  label: string;
  value: number;
  share: number;
};

// 总量卡的四项构成。分母用 max(total, 1) 只为零数据时避免 0/0,
// 此时四项 share 都是 0,堆叠条退化为空轨道。
export function usageComposition(metrics: UsageMetrics): UsageCompositionPart[] {
  const denominator = Math.max(metrics.totalTokens, 1);
  const parts = [
    { key: "input" as const, label: "输入", value: metrics.inputTokens },
    { key: "output" as const, label: "输出", value: metrics.outputTokens },
    { key: "cacheRead" as const, label: "缓存读", value: metrics.cacheReadTokens },
    { key: "cacheWrite" as const, label: "缓存写", value: metrics.cacheWriteTokens },
  ];
  return parts.map((part) => ({ ...part, share: part.value / denominator }));
}

export function computeMetrics(
  sources: NormalizedUsageSource[],
  axis: string[]
): UsageMetrics {
  let input = 0;
  let output = 0;
  let cacheRead = 0;
  let cacheWrite = 0;

  for (const source of sources) {
    for (const point of source.points) {
      input += point.usage.inputTokens;
      output += point.usage.outputTokens;
      cacheRead += point.usage.cacheReadTokens;
      cacheWrite += point.usage.cacheWriteTokens;
    }
  }

  const totals = {
    inputTokens: input,
    outputTokens: output,
    cacheReadTokens: cacheRead,
    cacheWriteTokens: cacheWrite,
  };
  const total = totalConsumedTokens(totals);

  return {
    totalTokens: total,
    inputTokens: input,
    outputTokens: output,
    cacheReadTokens: cacheRead,
    cacheWriteTokens: cacheWrite,
    dailyAverage: axis.length > 0 ? total / axis.length : 0,
    cacheHitRate: cacheHitRate(totals),
  };
}

// 命中率公式与格式化口径都取自 sessions/token-usage.ts(与会话列表、详情共用同一份)。

// y 轴量程:向上取整到 1/2/5 × 10^n 的"好读"上限,网格线落在整数刻度上。
export function niceCeil(value: number): number {
  if (value <= 0) {
    return 1;
  }
  const exponent = Math.floor(Math.log10(value));
  const base = 10 ** exponent;
  for (const multiplier of [1, 2, 5, 10]) {
    if (value <= multiplier * base) {
      return multiplier * base;
    }
  }
  return 10 * base;
}
