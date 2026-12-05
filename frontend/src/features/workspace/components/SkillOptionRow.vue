<script setup lang="ts">
import AppTooltip from "@shared/ui/AppTooltip.vue";
import type { SyncSkillOption } from "../types";

// 路径侧管理弹窗里的一行可选技能。已匹配与未匹配两组只是列表来源不同，
// 行的形态共用这一份。
type SkillOptionRowProps = {
  skill: SyncSkillOption;
  checked: boolean;
  disabled: boolean;
  stateLabel: string;
  stateTone: string;
};

defineProps<SkillOptionRowProps>();

const emit = defineEmits<{
  toggle: [];
}>();
</script>

<template>
  <div class="manager-import-skill-row">
    <label class="manager-sync-skill-row">
      <input
        :checked="checked"
        :disabled="disabled"
        type="checkbox"
        @change="emit('toggle')"
      />
      <span class="manager-skill-name">{{ skill.name }}</span>
      <span
        :class="`manager-sync-target-link__state manager-sync-target-link__state--${stateTone}`"
      >{{ stateLabel }}</span>
    </label>
    <AppTooltip v-if="skill.description" :tip="skill.description">
      <span class="manager-skill-note">{{ skill.description }}</span>
    </AppTooltip>
  </div>
</template>
