import { ref, type Ref } from "vue";
import { extractErrorMessage } from "./errors";
import { createRequestGuard } from "./request-guard";

export type LatestWinsRunOptions<T> = {
  // 发起一次取数。
  fetch: () => Promise<T>;
  // 成功落点：只有最新一次请求会调用。
  apply: (result: T) => void;
  // 失败文案的兜底；归一后的文案写入 error。
  failureText: string;
  // 失败时的额外落点（如清空旧数据）；不提供则保留旧数据。
  onFailed?: () => void;
  // 额外的过期判定（输入快照、选择 key、watch 清理标志等）；闭包自带每次
  // 运行的上下文。不满足时结果与错误同样静默丢弃。
  isCurrent?: () => boolean;
};

export type LatestWins<T> = {
  // 加载位与错误位对调用方只读：写入只发生在机器内部。
  loading: Readonly<Ref<boolean>>;
  error: Readonly<Ref<string | null>>;
  // 单发取数：启动即占住加载位并清掉上一条错误；过期的结果、错误与兜底
  // 落点一律静默丢弃，加载位的清除只看令牌（后发起的请求接管它）。
  run: (options: LatestWinsRunOptions<T>) => Promise<void>;
  // 作废在途请求并把 loading / error 复位，对应弹窗打开 / 关闭、清空选择。
  invalidate: () => void;
};

// 单发取数的 latest-wins 状态机：请求号 + 过期丢弃 + loading / error 写回
// 时序收在一处，调用方只声明取数与数据落点。收编前它在 7 个组件里各有一份
// 手写变体、零测试覆盖（背景与口径见决策记录 latest-wins-fetch-module）。
export function createLatestWins<T>(): LatestWins<T> {
  const guard = createRequestGuard();
  const loading = ref(false);
  const error = ref<string | null>(null);

  async function run(options: LatestWinsRunOptions<T>): Promise<void> {
    const requestId = guard.next();
    const isCurrent = () => guard.isLatest(requestId) && (options.isCurrent?.() ?? true);
    loading.value = true;
    error.value = null;
    try {
      const result = await options.fetch();
      if (!isCurrent()) return;
      options.apply(result);
    } catch (fetchError) {
      if (!isCurrent()) return;
      error.value = extractErrorMessage(fetchError, options.failureText);
      options.onFailed?.();
    } finally {
      if (guard.isLatest(requestId)) {
        loading.value = false;
      }
    }
  }

  function invalidate() {
    guard.invalidate();
    loading.value = false;
    error.value = null;
  }

  return { loading, error, run, invalidate };
}
