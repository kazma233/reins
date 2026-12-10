<script setup lang="ts">
import { onMounted, ref } from "vue";
import AppPageHeader from "@shared/ui/AppPageHeader.vue";
import type { ProviderApp } from "@bindings/reins/internal/agents/models";
import { useProvidersState } from "./composables/useProvidersState";
import { useProvidersAction } from "./composables/useProvidersAction";
import ProvidersPanel from "./components/panels/ProvidersPanel.vue";
import ToolConfigDrawer from "./components/dialogs/ToolConfigDrawer.vue";
import "./styles.css";

// 工具配置是提供商主页的辅助入口，不再作为平级页签。
const toolsOpen = ref(false);
const toolsFocusApp = ref<ProviderApp | null>(null);

function openTools(app: ProviderApp | null = null) {
  toolsFocusApp.value = app;
  toolsOpen.value = true;
}

function closeTools() {
  toolsOpen.value = false;
  toolsFocusApp.value = null;
}

const providers = useProvidersState();
const { runProvidersAction } = useProvidersAction(providers);

onMounted(() => {
  void providers.reloadProvidersState();
});
</script>

<template>
  <div class="providers-shell">
    <div class="providers-content">
      <header class="providers-content__header">
        <AppPageHeader
          meta="集中管理聚合提供商的模型配置并一键应用到各工具"
          title="模型配置"
        >
          <button class="secondary-button" type="button" @click="openTools()">
            工具配置
          </button>
        </AppPageHeader>
      </header>

      <!-- 页头在滚动流之外,滚动条只属于下方内容区,不再从窗口顶划到头 -->
      <div class="providers-content__body">
        <ProvidersPanel
          :state="providers.state.value"
          :error="providers.error.value"
          :loading-state="providers.loadingState.value"
          :running-action="providers.runningAction.value"
          :run-action="runProvidersAction"
          @retry="providers.retryProvidersState"
          @open-tools="openTools"
          @close-tools="closeTools"
        />
      </div>
    </div>

    <ToolConfigDrawer
      v-if="toolsOpen"
      :state="providers.state.value"
      :error="providers.error.value"
      :app-errors="providers.appErrors.value"
      :loading-state="providers.loadingState.value"
      :running-action="providers.runningAction.value"
      :run-action="runProvidersAction"
      :focus-app="toolsFocusApp"
      @retry="providers.retryProvidersState"
      @reload-app="providers.reloadProviderAppState"
      @close="closeTools"
    />
  </div>
</template>
