<script setup lang="ts">
import AppCard from "@shared/ui/AppCard.vue";
import { canDeleteConfigProblem } from "../configProblems";
import type { ConfigProblem } from "../types";

// 问题条目卡片：排在所属列的最前面，显示名字与原因；没有名字的问题只显示
// 原因。只有带名字的给「删除」（走同类条目现有的确认弹窗）。
type ConfigProblemCardProps = {
  problem: ConfigProblem;
  // 整页有操作在途：与其它卡片的按钮一起禁用。
  disabled: boolean;
  // 原因上方的引导：整份配置读不出来、页面没有别的可显示时，告诉用户该做什么。
  hint?: string;
};

const props = defineProps<ConfigProblemCardProps>();

const emit = defineEmits<{ delete: [problem: ConfigProblem] }>();
</script>

<template>
  <AppCard class="manager-config-problem-card">
    <template v-if="problem.id" #header>
      <span class="manager-target-row__name-text">{{ problem.id }}</span>
    </template>
    <template v-if="canDeleteConfigProblem(problem)" #ext>
      <div class="manager-target-row__actions">
        <button
          class="danger-button"
          :disabled="disabled"
          type="button"
          @click="emit('delete', props.problem)"
        >
          删除
        </button>
      </div>
    </template>
    <p v-if="hint" class="manager-skill-description">{{ hint }}</p>
    <p class="error-text manager-config-problem-card__message">{{ problem.message }}</p>
  </AppCard>
</template>
