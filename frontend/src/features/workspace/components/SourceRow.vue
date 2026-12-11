<script setup lang="ts">
import { computed } from "vue";
import { formatTimestamp } from "@shared/lib/format";
import AppCard from "@shared/ui/AppCard.vue";
import AppTooltip from "@shared/ui/AppTooltip.vue";
import type { SkillSourceConfigView } from "../types";

type SourceRowProps = {
  source: SkillSourceConfigView;
  loading: boolean;
};

const props = defineProps<SourceRowProps>();

const emit = defineEmits<{
  edit: [source: SkillSourceConfigView];
  manageAssociated: [source: SkillSourceConfigView];
}>();

const isGit = computed(() => props.source.type === "git");
const label = computed(() =>
  props.source.type === "git" ? props.source.repo : props.source.rootPath,
);
// 用户手打的描述接管标题，原路径/仓库地址降为正文首行；没填时维持原样。
const description = computed(() => props.source.description?.trim() || null);
const title = computed(() => description.value ?? label.value);
const namePatterns = computed(() => props.source.includeNamePatterns);
const pathPatterns = computed(() => props.source.includePathPatterns);
const hasPatterns = computed(
  () => (namePatterns.value ?? []).length > 0 || (pathPatterns.value ?? []).length > 0,
);
const lastFetchedAtLabel = computed(() => {
  if (props.source.type !== "git") return null;
  return props.source.lastFetchedAt ? formatTimestamp(props.source.lastFetchedAt) : "尚未拉取";
});

// associatedPathCount 为 null（路径目录读取失败，未能计算）时不据此禁用：
// 未知 ≠ 没有关联，0 才是。禁用原因用悬浮提示就地说明。
const associatedCount = computed(() => props.source.associatedPathCount ?? null);
const manageDisabled = computed(() => props.loading || associatedCount.value === 0);
const manageTip = computed(() =>
  !props.loading && associatedCount.value === 0
    ? "这个来源还没有已关联路径。先到技能路径的「管理技能」里把这个来源的技能装进路径。"
    : "",
);

function handleEdit() {
  if (props.loading) return;
  emit("edit", props.source);
}
</script>

<template>
  <AppCard class="manager-editable-card manager-skill-source-card" @click="handleEdit">
    <template #header>
      <button
        class="manager-editable-card__title-button"
        :aria-label="`编辑来源：${title}`"
        :disabled="loading"
        type="button"
        @click.stop="handleEdit"
      >
        <span class="manager-skill-source-row__label">{{ title }}</span>
      </button>
    </template>
    <!-- v-if 必须挂在 template 上：AppCard 按 $slots.headerMeta 判定是否渲染
         第二行容器，插槽永远存在会留下一个空 div，凭空多出一次 gap。 -->
    <template v-if="description" #headerMeta>
      <span class="manager-skill-source-row__subtitle">{{ label }}</span>
    </template>
    <template #ext>
      <AppTooltip :tip="manageTip" placement="bottom" align="end">
        <button
          class="secondary-button"
          :aria-label="`管理关联：${title}`"
          :disabled="manageDisabled"
          type="button"
          @click.stop="$emit('manageAssociated', source)"
        >
          管理关联
        </button>
      </AppTooltip>
    </template>

    <div class="manager-skill-source-card__main">
      <span v-if="isGit" class="manager-skill-source-row__meta">
        分支：{{ source.type === "git" ? source.ref ?? "main" : "" }} · 上次拉取：{{ lastFetchedAtLabel }}
      </span>
      <div class="manager-skill-source-row__patterns">
        <template v-if="hasPatterns">
          <div v-if="(namePatterns ?? []).length > 0" class="manager-skill-source-row__pattern-group">
            <span class="manager-skill-source-row__pattern-label">name</span>
            <code
              v-for="pattern in namePatterns ?? []"
              :key="pattern"
              class="manager-skill-source-row__pattern-chip"
            >{{ pattern }}</code>
          </div>
          <div v-if="(pathPatterns ?? []).length > 0" class="manager-skill-source-row__pattern-group">
            <span class="manager-skill-source-row__pattern-label">path</span>
            <code
              v-for="pattern in pathPatterns ?? []"
              :key="pattern"
              class="manager-skill-source-row__pattern-chip"
            >{{ pattern }}</code>
          </div>
        </template>
        <span v-else class="manager-skill-source-row__pattern-empty">匹配全部</span>
      </div>
    </div>
  </AppCard>
</template>
