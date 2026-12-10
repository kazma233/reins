import { computed, reactive, ref } from "vue";
import type { ProviderApp } from "@bindings/reins/internal/agents/models";
import type {
  ApplyProviderInput,
  ProvidersState,
} from "@bindings/reins/internal/providers/models";
import { applyProviderToApp } from "../api";
import type { RunProvidersActionOptions } from "./useProvidersAction";

type RunAction = <T>(options: RunProvidersActionOptions<T>) => Promise<void>;

// 应用弹窗在提供商面板与工具配置抽屉各有一个入口：打开目标、写入与
// 失败回执完全同构，状态与调用集中在这里，避免两处各维护一套。
export function useProviderApplyDialog(
  getState: () => ProvidersState | null,
  runAction: RunAction,
) {
  const dialog = reactive<{ open: boolean; app: ProviderApp | null; providerId: string }>({
    open: false,
    app: null,
    providerId: "",
  });
  const error = ref<string | null>(null);
  // 弹窗只在目标与平台元数据都存在时渲染，调用方据此做 v-if。
  const provider = computed(
    () => (getState()?.providers ?? []).find((item) => item.id === dialog.providerId) ?? null,
  );

  function open(app: ProviderApp, providerId: string) {
    dialog.app = app;
    dialog.providerId = providerId;
    error.value = null;
    dialog.open = true;
  }

  function close() {
    dialog.open = false;
    error.value = null;
  }

  function confirm(input: ApplyProviderInput) {
    error.value = null;
    runAction({
      action: () => applyProviderToApp(input),
      // 应用只改这一个工具的配置，刷新这一张卡片即可。
      reloadApp: input.app,
      onSuccess: () => {
        dialog.open = false;
      },
      onError: (message) => {
        error.value = message;
      },
    });
  }

  return { dialog, error, provider, open, close, confirm };
}
