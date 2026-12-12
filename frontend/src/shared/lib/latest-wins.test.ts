import { describe, expect, it } from "vitest";
import { createLatestWins } from "./latest-wins";

function deferred<T = string>() {
  let resolve!: (value: T) => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

describe("latest-wins single fetch slot", () => {
  it("applies the latest result and settles loading only after it lands", async () => {
    const latestWins = createLatestWins<string>();
    const deferredFetch = deferred();
    const applied: string[] = [];

    const running = latestWins.run({
      fetch: () => deferredFetch.promise,
      apply: (result) => applied.push(result),
      failureText: "失败。",
    });
    expect(latestWins.loading.value).toBe(true);
    expect(latestWins.error.value).toBeNull();

    deferredFetch.resolve("result");
    await running;
    expect(applied).toEqual(["result"]);
    expect(latestWins.loading.value).toBe(false);
    expect(latestWins.error.value).toBeNull();
  });

  it("drops a stale result and lets the newer run settle loading", async () => {
    const latestWins = createLatestWins<string>();
    const first = deferred();
    const second = deferred();
    const applied: string[] = [];

    const firstRun = latestWins.run({ fetch: () => first.promise, apply: (result) => applied.push(result), failureText: "失败。" });
    const secondRun = latestWins.run({ fetch: () => second.promise, apply: (result) => applied.push(result), failureText: "失败。" });

    first.resolve("stale");
    await firstRun;
    // 旧结果既不回填也不结束加载位：加载位属于最新的那次请求。
    expect(applied).toEqual([]);
    expect(latestWins.loading.value).toBe(true);

    second.resolve("fresh");
    await secondRun;
    expect(applied).toEqual(["fresh"]);
    expect(latestWins.loading.value).toBe(false);
  });

  it("writes the normalized error and calls onFailed only for the latest run", async () => {
    const latestWins = createLatestWins<string>();
    const failures: number[] = [];

    const failing = latestWins.run({
      fetch: () => Promise.reject(new Error("后端不可达")),
      apply: () => {},
      failureText: "读取失败。",
      onFailed: () => failures.push(1),
    });
    await failing;
    expect(latestWins.error.value).toBe("后端不可达");
    expect(failures).toHaveLength(1);
    expect(latestWins.loading.value).toBe(false);

    // 无信息的拒绝值（undefined）走兜底文案。
    const fallback = latestWins.run({
      fetch: () => Promise.reject(undefined),
      apply: () => {},
      failureText: "读取失败。",
      onFailed: () => failures.push(2),
    });
    await fallback;
    expect(latestWins.error.value).toBe("读取失败。");
    expect(failures).toEqual([1, 2]);
  });

  it("drops a stale error without writing it or calling onFailed", async () => {
    const latestWins = createLatestWins<string>();
    const first = deferred();
    const second = deferred();
    const failures: number[] = [];
    const applied: string[] = [];

    const firstRun = latestWins.run({
      fetch: () => first.promise,
      apply: () => {},
      failureText: "读取失败。",
      onFailed: () => failures.push(1),
    });
    const secondRun = latestWins.run({
      fetch: () => second.promise,
      apply: (result) => applied.push(result),
      failureText: "读取失败。",
      onFailed: () => failures.push(2),
    });

    first.reject(new Error("过期失败"));
    await firstRun;
    expect(failures).toEqual([]);
    expect(applied).toEqual([]);
    expect(latestWins.loading.value).toBe(true);

    second.resolve("ok");
    await secondRun;
    expect(applied).toEqual(["ok"]);
    expect(latestWins.loading.value).toBe(false);
    expect(latestWins.error.value).toBeNull();
  });

  it("skips apply when the caller's extra staleness check fails but still settles loading", async () => {
    const latestWins = createLatestWins<string>();
    const applied: string[] = [];
    let snapshot = "a";

    const running = latestWins.run({
      fetch: () => Promise.resolve("result"),
      apply: (result) => applied.push(result),
      failureText: "失败。",
      isCurrent: () => snapshot === "a",
    });
    snapshot = "b";
    await running;
    expect(applied).toEqual([]);
    expect(latestWins.error.value).toBeNull();
    expect(latestWins.loading.value).toBe(false);
  });

  it("invalidate drops in-flight results and resets loading and error", async () => {
    const latestWins = createLatestWins<string>();
    const deferredFetch = deferred();
    const applied: string[] = [];

    // 先留一条错误，invalidate 后必须清掉。
    await latestWins.run({
      fetch: () => Promise.reject(new Error("上一轮失败")),
      apply: () => {},
      failureText: "失败。",
    });
    expect(latestWins.error.value).not.toBeNull();

    const running = latestWins.run({
      fetch: () => deferredFetch.promise,
      apply: (result) => applied.push(result),
      failureText: "失败。",
    });
    latestWins.invalidate();
    expect(latestWins.loading.value).toBe(false);
    expect(latestWins.error.value).toBeNull();

    deferredFetch.resolve("late");
    await running;
    expect(applied).toEqual([]);
    expect(latestWins.loading.value).toBe(false);
  });
});
