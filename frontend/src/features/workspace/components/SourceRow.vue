<script setup lang="ts">
import { computed } from "vue";
import { formatTimestamp } from "@shared/lib/format";
import AppCard from "@shared/ui/AppCard.vue";
import type { SkillSourceConfigView } from "../types";

type SourceRowProps = {
  source: SkillSourceConfigView;
  loading: boolean;
};

const props = defineProps<SourceRowProps>();

const emit = defineEmits<{
  edit: [source: SkillSourceConfigView];
  updateAssociated: [source: SkillSourceConfigView];
  removeAssociated: [source: SkillSourceConfigView];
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

    <div class="manager-skill-source-card__body">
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

      <div class="manager-skill-source-card__actions" @click.stop>
        <button
          class="secondary-button manager-skill-source-row__action"
          :disabled="loading"
          type="button"
          @click="$emit('updateAssociated', source)"
        >
          更新关联
        </button>
        <button
          class="secondary-button manager-skill-source-row__action"
          :disabled="loading"
          type="button"
          @click="$emit('removeAssociated', source)"
        >
          移除关联
        </button>
      </div>
    </div>
  </AppCard>
</template>
