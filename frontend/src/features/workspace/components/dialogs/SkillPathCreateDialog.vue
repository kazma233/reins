<script setup lang="ts">
import { computed } from "vue";
import { type SkillPathFormState } from "../../model";
import type { ProjectPathAgentOption, SkillPathPreset } from "../../types";
import AppFieldError from "@shared/ui/AppFieldError.vue";
import AppLoadError from "@shared/ui/AppLoadError.vue";
import DialogShell from "@shared/ui/DialogShell.vue";
import ProjectPathPresets from "../ProjectPathPresets.vue";

type SkillPathCreateDialogProps = {
  form: SkillPathFormState;
  open: boolean;
  loading: boolean;
  error: string | null;
  // 创建模式：后端下发的内置工具预设（目录是 env 解析后的真实值）。
  presets: SkillPathPreset[];
  presetsLoading: boolean;
  presetsError: string | null;
  // 创建模式：项目内路径快捷拼接（项目根目录由用户选择，不持久化）。
  projectRoot: string;
  projectAgents: ProjectPathAgentOption[];
  projectLoaded: boolean;
  projectLoading: boolean;
  projectError: string | null;
  projectRootError: string | null;
};

const props = defineProps<SkillPathCreateDialogProps>();

defineEmits<{
  close: [];
  confirm: [];
  delete: [];
  clearFieldError: [field: string];
  applyPreset: [presetName: string];
  retryLoadPresets: [];
  pickSkillDirectory: [];
  "update:projectRoot": [value: string];
  pickProjectRoot: [];
  clearProjectRoot: [];
  applyProjectPathAgent: [agentKey: string];
  reloadProjectPresets: [];
  projectRootInput: [value: string];
  projectRootChange: [];
}>();

const dialogTitle = computed(() => (props.form.originalName ? "修改技能路径" : "新增技能路径"));
const confirmLabel = computed(() => (props.form.originalName ? "保存" : "添加"));
const isCreate = computed(() => props.form.originalName === null);
</script>

<template>
  <DialogShell
    :open="open"
    dialog-class-name="manager-import-dialog"
    eyebrow="技能路径"
    :title="dialogTitle"
    title-id="skill-path-create-dialog-title"
    :close-disabled="loading"
    @close="$emit('close')"
  >
    <template #actions>
      <button
        v-if="!isCreate"
        class="danger-button manager-edit-dialog__delete"
        :disabled="loading"
        type="button"
        @click="$emit('delete')"
      >
        删除技能路径
      </button>
      <button
        class="primary-button"
        :disabled="loading"
        type="button"
        @click="$emit('confirm')"
      >
        {{ confirmLabel }}
      </button>
    </template>

    <div class="manager-target-form-shell">
      <AppFieldError :message="error" />

      <div v-if="isCreate" class="manager-form-section">
        <div class="manager-form-section__header">
          <h4 class="manager-form-section__title">快捷填充</h4>
          <span class="manager-form-section__badge">可选</span>
          <p class="manager-form-section__hint">
            选工具预设或项目内路径，自动回填下方字段；所有值仍可修改。
          </p>
        </div>

        <div class="manager-quickfill">
          <div class="manager-quickfill__group">
            <span class="manager-quickfill__label">工具预设</span>
            <div v-if="presetsLoading" class="loading-pill">正在读取预设...</div>
            <AppLoadError
              v-else-if="presetsError"
              :message="presetsError"
              :retrying="presetsLoading"
              @retry="$emit('retryLoadPresets')"
            />
            <div v-else class="manager-card-actions manager-card-actions--start">
              <button
                v-for="preset in presets"
                :key="preset.name"
                class="secondary-button manager-preset-button"
                :disabled="loading"
                type="button"
                @click="$emit('applyPreset', preset.name)"
              >
                {{ preset.name }}
              </button>
            </div>
          </div>

          <ProjectPathPresets
            :agents="projectAgents"
            :disabled="loading"
            :error="projectError"
            :loaded="projectLoaded"
            :loading="projectLoading"
            :model-value="projectRoot"
            :root-error="projectRootError"
            hint="技能名与技能目录会一并填入，仍可在下方修改。"
            @apply="$emit('applyProjectPathAgent', $event)"
            @change="$emit('projectRootChange')"
            @clear="$emit('clearProjectRoot')"
            @input="$emit('projectRootInput', $event)"
            @pick="$emit('pickProjectRoot')"
            @reload="$emit('reloadProjectPresets')"
            @update:model-value="$emit('update:projectRoot', $event)"
          />
        </div>
      </div>

      <div class="manager-form-section">
        <div class="manager-form-section__header">
          <h4 class="manager-form-section__title">路径详情</h4>
          <p class="manager-form-section__hint">
            带 <span class="manager-required-mark">*</span> 的字段必填。
          </p>
        </div>

        <div class="manager-stack">
          <label class="manager-field">
            <span>
              名称
              <span class="manager-required-mark"> *</span>
              <AppFieldError
                class="manager-field__error"
                id="skill-path-name-error"
                :message="form.errors.name ?? null"
              />
            </span>
            <small class="manager-field__hint">这条技能路径的显示名，例如工具名或用途。</small>
            <input
              v-model="form.name"
              :aria-describedby="form.errors.name ? 'skill-path-name-error' : undefined"
              :aria-invalid="Boolean(form.errors.name)"
              type="text"
              @input="$emit('clearFieldError', 'name')"
            />
          </label>

          <div class="manager-picker-row">
            <label class="manager-field manager-picker-row__field">
              <span>
                技能目录
                <span class="manager-required-mark"> *</span>
                <AppFieldError
                  class="manager-field__error"
                  id="skill-path-dir-error"
                  :message="form.errors.dir ?? null"
                />
              </span>
              <small class="manager-field__hint">skill 会以目录链接装进这个目录。</small>
              <input
                v-model="form.dir"
                :aria-describedby="form.errors.dir ? 'skill-path-dir-error' : undefined"
                :aria-invalid="Boolean(form.errors.dir)"
                type="text"
                @input="$emit('clearFieldError', 'dir')"
              />
            </label>
            <div class="manager-actions manager-picker-row__actions">
              <button
                class="secondary-button"
                :disabled="loading"
                type="button"
                @click="$emit('pickSkillDirectory')"
              >
                选择目录
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </DialogShell>
</template>
