<script setup lang="ts">
import { useId } from "vue";
import AppFieldError from "@shared/ui/AppFieldError.vue";
import AppInfoTip from "@shared/ui/AppInfoTip.vue";
import AppLoadError from "@shared/ui/AppLoadError.vue";
import type { ProjectPathAgentOption } from "../types";

// 项目根目录 + agent 快捷拼接：只回填创建弹窗的表单，不影响手填与全局预设。
const projectRoot = defineModel<string>({ required: true });
const fieldId = useId();
const inputId = `project-root-input-${fieldId}`;
const errorId = `project-root-error-${fieldId}`;

defineProps<{
  agents: ProjectPathAgentOption[];
  loaded: boolean;
  loading: boolean;
  error: string | null;
  rootError: string | null;
  disabled: boolean;
  hint: string;
}>();

defineEmits<{
  pick: [];
  clear: [];
  apply: [agentKey: string];
  reload: [];
  input: [value: string];
  change: [];
}>();
</script>

<template>
  <div class="manager-quickfill__group">
    <span class="manager-quickfill__label">项目内路径</span>
    <div class="manager-field manager-project-root">
      <label class="manager-project-root__label" :for="inputId">
        <span>项目根目录</span>
        <AppInfoTip tip="作为拼接起点，不写入配置。" />
      </label>
      <div class="manager-picker-row manager-project-root__row">
        <input
          :id="inputId"
          v-model="projectRoot"
          :aria-describedby="rootError ? errorId : undefined"
          :aria-invalid="Boolean(rootError)"
          :disabled="disabled"
          class="manager-project-root__input"
          placeholder="选择或输入项目根目录"
          type="text"
          @input="$emit('input', ($event.target as HTMLInputElement).value)"
          @change="$emit('change')"
          @keyup.enter="$emit('change')"
        />
        <div class="manager-actions manager-picker-row__actions">
          <button
            class="secondary-button"
            :disabled="disabled"
            type="button"
            @click="$emit('pick')"
          >
            选择项目
          </button>
          <button
            v-if="projectRoot.trim()"
            class="secondary-button"
            :disabled="disabled"
            type="button"
            @click="$emit('clear')"
          >
            清除
          </button>
        </div>
      </div>
      <AppFieldError :id="errorId" :message="rootError" />
    </div>

    <template v-if="projectRoot.trim()">
      <div v-if="loading" class="loading-pill">正在生成项目内路径...</div>
      <AppLoadError
        v-else-if="error"
        :message="error"
        @retry="$emit('reload')"
      />
      <template v-else-if="loaded">
        <div v-if="agents.length" class="manager-project-agents">
          <span class="manager-project-agents__label">
            点工具名填入
            <AppInfoTip :tip="hint" />
          </span>
          <button
            v-for="agent in agents"
            :key="agent.agentKey"
            class="manager-project-agent"
            :disabled="disabled || loading"
            :title="agent.path"
            type="button"
            @click="$emit('apply', agent.agentKey)"
          >
            <svg aria-hidden="true" focusable="false" viewBox="0 0 12 12">
              <path d="M6 2.5v7M2.5 6h7" />
            </svg>
            {{ agent.label }}
          </button>
        </div>
        <small v-else class="manager-field__hint">该工具没有可用的项目内路径。</small>
      </template>
      <small v-else-if="!rootError" class="manager-field__hint">
        按 Enter 或离开输入框后加载可用工具。
      </small>
    </template>
  </div>
</template>
