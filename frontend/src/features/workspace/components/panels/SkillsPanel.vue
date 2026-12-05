<script setup lang="ts">
import { computed, reactive, ref, toRefs, watch } from "vue";
import { refDebounced } from "@vueuse/core";
import SourceRow from "../SourceRow.vue";
import SkillImportDialog from "../dialogs/SkillImportDialog.vue";
import SkillPathCreateDialog from "../dialogs/SkillPathCreateDialog.vue";
import SkillSourceEditDialog from "../dialogs/SkillSourceEditDialog.vue";
import SkillSourceExportDialog from "../dialogs/SkillSourceExportDialog.vue";
import SkillPathManageDialog from "../dialogs/SkillPathManageDialog.vue";
import SourceAssociatedUpdateDialog from "../dialogs/SourceAssociatedUpdateDialog.vue";
import SourceAssociatedRemovalDialog from "../dialogs/SourceAssociatedRemovalDialog.vue";
import ConfirmDialog from "@shared/ui/ConfirmDialog.vue";
import AppCard from "@shared/ui/AppCard.vue";
import AppLoadError from "@shared/ui/AppLoadError.vue";
import AppTooltip from "@shared/ui/AppTooltip.vue";
import { extractErrorMessage } from "@shared/lib/errors";
import { getSkillPathOverview } from "../../api";
import { skillPathDirStateInfo, useSkillDirLinks } from "../../skillDirLink";
import type { SkillPathOverview, SkillPathView, SkillSourceConfigView } from "../../types";
import type { WorkspaceStateContext } from "../../composables/useWorkspaceState";
import { useSkillImport } from "../../composables/useSkillImport";
import { useSkillPathMutations } from "../../composables/useSkillPathMutations";
import { useSkillSourceEdit } from "../../composables/useSkillSourceEdit";
import type { WorkspaceConfigDocument, WorkspaceInspection } from "../../types";

type SkillsPanelProps = {
  configDocument: WorkspaceConfigDocument | null;
  inspection: WorkspaceInspection | null;
  runningAction: boolean;
  loadError: string | null;
  workspace: WorkspaceStateContext;
};

const props = defineProps<SkillsPanelProps>();

// --- workspace state (owned by Workspace.vue, passed down as props) ---

const { configDocument, inspection, runningAction, loadError } = toRefs(props);
const { retryWorkspaceState } = props.workspace;

const configSkillSources = computed(
  () => configDocument.value?.config?.skillSources ?? [],
);
const configSkillPaths = computed(() => configDocument.value?.config?.skillPaths ?? []);
// 技能路径的落点归属来自 inspection（探测结果），config 只回显配置。
const skillDirLink = useSkillDirLinks(() => props.inspection);

function pathDirTextClass(pathName: string): string {
  const lookup = skillDirLink(pathName);
  return lookup
    ? skillPathDirStateInfo(lookup.state).textClass
    : "manager-path-dir--muted";
}

function pathDirDetail(pathName: string): string {
  return skillDirLink(pathName)?.detail || "正在读取目录状态。";
}

// 路径卡片摘要：一次读取全部路径的计数；Skills tab 激活时加载，工作区状态
// 刷新（写操作、来源编辑）后重新读取。读取失败只影响计数，不挡面板本身。
const pathOverview = ref<SkillPathOverview[]>([]);
const pathOverviewError = ref<string | null>(null);
let overviewToken = 0;
async function loadPathOverview() {
  const token = ++overviewToken;
  if (!configDocument.value) {
    pathOverview.value = [];
    pathOverviewError.value = null;
    return;
  }
  try {
    const next = await getSkillPathOverview();
    if (token !== overviewToken) return;
    pathOverview.value = next;
    pathOverviewError.value = null;
  } catch (error) {
    if (token !== overviewToken) return;
    pathOverview.value = [];
    pathOverviewError.value = extractErrorMessage(error, "读取技能路径状态失败。");
  }
}
watch([configDocument, inspection], () => void loadPathOverview(), { immediate: true });
type SkillPathCard = {
  path: SkillPathView;
  overview: SkillPathOverview | null;
};

// 卡片模板里十来处要读同一条路径摘要：先按路径名配好对，模板不再逐字段查找。
const skillPathCards = computed<SkillPathCard[]>(() => {
  const overviewByName = new Map(pathOverview.value.map((overview) => [overview.name, overview]));
  return configSkillPaths.value.map((path) => ({
    path,
    overview: overviewByName.get(path.name) ?? null,
  }));
});

function skillPathEditLabel({ path, overview }: SkillPathCard): string {
  if (!overview || overview.dirLinkTarget) return `编辑技能路径：${path.name}`;
  return `编辑技能路径：${path.name}，已装 ${overview.installedCount} 个技能`;
}

// --- skills domain composables ---

const {
  skillImportDialog,
  openImportDialog,
  closeImportDialog,
  scanGitSkills,
  selectBatchImportFile,
  selectLocalDirectory,
  handleImportSkills,
} = useSkillImport(props.workspace);

const {
  skillSourceEditDialog,
  skillSourceDeleteDialog,
  openSkillSourceEditDialog,
  closeSkillSourceEditDialog,
  handleRefreshSkillSourceEditPreview,
  handleConfirmSkillSourceEdit,
  openSkillSourceDeleteDialog,
  closeSkillSourceDeleteDialog,
  handleConfirmDeleteSkillSource,
} = useSkillSourceEdit(props.workspace);

const skillPathManageDialog = reactive<{ open: boolean; pathName: string | null }>({
  open: false,
  pathName: null,
});

function handleOpenSkillPathEdit(path: SkillPathView) {
  if (runningAction.value) return;
  openSkillPathEditDialog(path);
}

function openSkillPathManageDialog(pathName: string) {
  skillPathManageDialog.open = true;
  skillPathManageDialog.pathName = pathName;
}

function closeSkillPathManageDialog() {
  skillPathManageDialog.open = false;
  skillPathManageDialog.pathName = null;
}

function handleDeleteSkillPathFromEdit() {
  const name = skillPathDialog.form.originalName;
  if (!name) return;
  closeSkillPathDialog();
  openSkillPathDeleteDialog(name);
}

const sourceUpdateDialog = reactive<{ open: boolean; source: SkillSourceConfigView | null }>({
  open: false,
  source: null,
});

function openSourceUpdateDialog(source: SkillSourceConfigView) {
  sourceUpdateDialog.open = true;
  sourceUpdateDialog.source = source;
}

function closeSourceUpdateDialog() {
  sourceUpdateDialog.open = false;
  sourceUpdateDialog.source = null;
}

const sourceRemovalDialog = reactive<{ open: boolean; source: SkillSourceConfigView | null }>({
  open: false,
  source: null,
});

function openSourceRemovalDialog(source: SkillSourceConfigView) {
  sourceRemovalDialog.open = true;
  sourceRemovalDialog.source = source;
}

function closeSourceRemovalDialog() {
  sourceRemovalDialog.open = false;
  sourceRemovalDialog.source = null;
}

const {
  skillPathDialog,
  skillPathDeleteDialog,
  skillPathProject,
  skillPathProjectAgents,
  skillPathProjectLoaded,
  skillPathProjectActions,
  openSkillPathCreateDialog,
  openSkillPathEditDialog,
  closeSkillPathDialog,
  clearSkillPathFormError,
  loadSkillPathPresets,
  handleApplySkillPathPreset,
  handleApplyProjectPathAgent,
  handlePickSkillPathDirectory,
  handleSubmitSkillPath,
  openSkillPathDeleteDialog,
  closeSkillPathDeleteDialog,
  handleConfirmDeleteSkillPath,
} = useSkillPathMutations(props.workspace);

// --- local filter state ---

// 导出弹窗是纯展示（无 API 调用），状态留在 panel 本地。
const skillSourceExportDialog = ref<{ open: boolean; sources: SkillSourceConfigView[] }>({
  open: false,
  sources: [],
});

function openSkillSourceExportDialog(sources: SkillSourceConfigView[]) {
  skillSourceExportDialog.value = { open: true, sources };
}

function closeSkillSourceExportDialog() {
  skillSourceExportDialog.value = { open: false, sources: [] };
}

// 删除入口收进编辑弹窗左下角：先关编辑，再复用原有删除确认。
function handleDeleteSourceFromEdit() {
  const source = configSkillSources.value.find(
    (candidate) => candidate.id === skillSourceEditDialog.sourceId,
  );
  if (!source) return;
  closeSkillSourceEditDialog();
  openSkillSourceDeleteDialog(source);
}

const skillNameFilter = ref("");
const debouncedSkillNameFilter = refDebounced(skillNameFilter, 200);
const normalizedSkillNameFilter = computed(() =>
  debouncedSkillNameFilter.value.trim().toLocaleLowerCase(),
);

const visibleSources = computed(() => {
  if (!normalizedSkillNameFilter.value) return configSkillSources.value;
  return configSkillSources.value.filter(
    (source) =>
      source.label.toLocaleLowerCase().includes(normalizedSkillNameFilter.value) ||
      (source.description ?? "").toLocaleLowerCase().includes(normalizedSkillNameFilter.value),
  );
});

// 不按本地/远端分组；来源数组由后端按创建顺序下发，导出仍只覆盖 git 来源。
const exportableSources = computed(() =>
  visibleSources.value.filter((source) => source.type === "git"),
);
</script>

<template>
  <Teleport defer to="#workspace-panel-actions">
    <input
      id="manager-skill-name-filter"
      v-model="skillNameFilter"
      class="manager-skills-toolbar__search-input"
      placeholder="按来源搜索..."
      type="text"
    />
    <button
      class="primary-button"
      :disabled="runningAction"
      type="button"
      @click="openImportDialog"
    >
      新增来源
    </button>
    <button
      class="secondary-button"
      :disabled="runningAction"
      type="button"
      @click="openSkillPathCreateDialog"
    >
      新增技能路径
    </button>
    <button
      class="secondary-button"
      :disabled="runningAction || exportableSources.length === 0"
      type="button"
      @click="openSkillSourceExportDialog(exportableSources)"
    >
      导出 JSON
    </button>
  </Teleport>

  <section class="manager-stack manager-stack--stretch">
    <AppLoadError
      v-if="loadError"
      :message="loadError"
      :retrying="runningAction"
      @retry="retryWorkspaceState"
    />
    <div v-if="runningAction" class="loading-pill">正在检查状态...</div>

    <!-- 左列 = 技能源，右列 = 技能路径；两列各自独立滚动。 -->
    <div class="manager-split">
      <section class="manager-split__col">
        <div class="manager-split__header">
          <span>技能来源 · {{ visibleSources.length }} 项</span>
        </div>
        <div class="manager-scroll-region">
          <template v-if="visibleSources.length">
            <div class="manager-skill-source-list">
              <SourceRow
                v-for="source in visibleSources"
                :key="source.id"
                :loading="runningAction"
                :source="source"
                @edit="openSkillSourceEditDialog"
                @update-associated="openSourceUpdateDialog"
                @remove-associated="openSourceRemovalDialog"
              />
            </div>
          </template>
          <div v-else class="empty-state">当前没有匹配的来源。</div>
        </div>
      </section>

      <!-- 技能路径：接受 skills 分发的命名目录条目，与 MCP 路径互不约束。 -->
      <section class="manager-split__col manager-split__col--secondary">
        <div class="manager-split__header">
          <span>技能路径 · {{ configSkillPaths.length }} 项</span>
          <span v-if="pathOverviewError" class="manager-skill-note" :title="pathOverviewError">计数读取失败</span>
        </div>
        <div class="manager-scroll-region">
          <template v-if="configSkillPaths.length">
            <div class="manager-target-list">
              <AppCard
                v-for="card in skillPathCards"
                :key="card.path.name"
                class="manager-editable-card manager-skill-path-card"
                @click="handleOpenSkillPathEdit(card.path)"
              >
                <template #header>
                  <button
                    class="manager-editable-card__title-button"
                    :aria-label="skillPathEditLabel(card)"
                    :disabled="runningAction"
                    type="button"
                    @click.stop="handleOpenSkillPathEdit(card.path)"
                  >
                    <span class="manager-target-row__name-text">{{ card.path.name }}</span>
                    <span
                      v-if="card.overview && !card.overview.dirLinkTarget"
                      class="manager-skill-path-installed-count"
                      :title="`已装 ${card.overview.installedCount} 个技能`"
                    >{{ card.overview.installedCount }}</span>
                  </button>
                </template>
                <template #ext>
                  <div class="manager-target-row__actions" @click.stop>
                    <button
                      class="secondary-button"
                      :disabled="runningAction"
                      type="button"
                      @click="openSkillPathManageDialog(card.path.name)"
                    >
                      {{ card.overview?.dirLinkTarget ? "查看技能" : "管理技能" }}
                    </button>
                  </div>
                </template>
                <div class="manager-target-row__meta manager-target-row__meta--paths">
                  <span>
                    <strong>目录</strong>
                    <AppTooltip :tip="pathDirDetail(card.path.name)">
                      <span :class="`manager-path-dir ${pathDirTextClass(card.path.name)}`">{{ card.path.dir }}</span>
                    </AppTooltip>
                  </span>
                  <!-- 目录是软链接：这个条目不拥有它，内容在别处。 -->
                  <span v-if="skillDirLink(card.path.name)?.place" class="manager-target-row__link">
                    <AppTooltip :tip="pathDirDetail(card.path.name)">
                      <span class="manager-target-row__place">{{ skillDirLink(card.path.name)?.place }}</span>
                    </AppTooltip>
                  </span>
                  <span
                    v-if="card.overview
                      && !card.overview.dirLinkTarget
                      && (card.overview.pendingCleanupCount > 0 || card.overview.externalCount > 0)"
                    class="manager-skill-path-counts"
                  >
                    <span
                      v-if="card.overview.pendingCleanupCount > 0"
                      class="pill pill--note"
                    >待清理 {{ card.overview.pendingCleanupCount }}</span>
                    <span
                      v-if="card.overview.externalCount > 0"
                      class="pill"
                    >外部 {{ card.overview.externalCount }}</span>
                  </span>
                </div>
              </AppCard>
            </div>
          </template>
          <div v-else class="empty-state">当前没有技能路径。从预设（按工具预填）或自定义任意目录开始。</div>
        </div>
      </section>
    </div>
  </section>

    <!-- --- skill import --- -->

    <SkillImportDialog
      :dialog-state="skillImportDialog"
      :error="skillImportDialog.preview.previewError"
      :loading="runningAction"
      @close="closeImportDialog"
      @confirm="handleImportSkills"
      @discover-git-skills="scanGitSkills"
      @pick-batch-import-file="selectBatchImportFile"
      @pick-local-skill-directory="selectLocalDirectory"
    />

    <!-- --- skill source edit / delete --- -->

    <SkillSourceEditDialog
      :error="skillSourceEditDialog.preview.previewError"
      :loading="runningAction"
      :state="skillSourceEditDialog"
      @close="closeSkillSourceEditDialog"
      @confirm="handleConfirmSkillSourceEdit"
      @delete="handleDeleteSourceFromEdit"
      @refresh-preview="handleRefreshSkillSourceEditPreview"
    />

    <SkillSourceExportDialog
      :open="skillSourceExportDialog.open"
      :sources="skillSourceExportDialog.sources"
      @close="closeSkillSourceExportDialog"
    />

    <ConfirmDialog
      :open="skillSourceDeleteDialog.open"
      dialog-class-name="manager-import-dialog"
      eyebrow="Source"
      :title="`删除来源: ${skillSourceDeleteDialog.source?.label ?? ''}`"
      title-id="skill-source-delete-dialog-title"
      confirm-button-class-name="danger-button"
      :confirm-label="runningAction ? '删除中...' : '确认删除'"
      :loading="runningAction"
      :error="skillSourceDeleteDialog.error"
      @close="closeSkillSourceDeleteDialog"
      @confirm="handleConfirmDeleteSkillSource"
    >
      <p class="manager-skill-description">
        删除后会移除技能路径中指向该来源的软链接，但不会删除来源目录中的原始 skills。
      </p>
    </ConfirmDialog>

    <!-- --- 路径侧技能管理 / 来源侧批量更新与移除 --- -->

    <SkillPathManageDialog
      :open="skillPathManageDialog.open"
      :path-name="skillPathManageDialog.pathName"
      :sources="configSkillSources"
      :workspace="props.workspace"
      :running-action="runningAction"
      @close="closeSkillPathManageDialog"
    />

    <SourceAssociatedUpdateDialog
      :open="sourceUpdateDialog.open"
      :source="sourceUpdateDialog.source"
      :workspace="props.workspace"
      @close="closeSourceUpdateDialog"
    />

    <SourceAssociatedRemovalDialog
      :open="sourceRemovalDialog.open"
      :source="sourceRemovalDialog.source"
      :workspace="props.workspace"
      @close="closeSourceRemovalDialog"
    />

    <!-- --- skill path create / delete --- -->

    <SkillPathCreateDialog
      :form="skillPathDialog.form"
      :open="skillPathDialog.open"
      :loading="skillPathDialog.loading || runningAction"
      :error="skillPathDialog.error"
      :presets="skillPathDialog.presets"
      :presets-loading="skillPathDialog.presetsLoading"
      :presets-error="skillPathDialog.presetsError"
      :project-root="skillPathProject.projectRoot"
      :project-agents="skillPathProjectAgents"
      :project-loaded="skillPathProjectLoaded"
      :project-loading="skillPathProject.loading"
      :project-error="skillPathProject.error"
      :project-root-error="skillPathProject.rootError"
      @close="closeSkillPathDialog"
      @confirm="handleSubmitSkillPath"
      @delete="handleDeleteSkillPathFromEdit"
      @clear-field-error="clearSkillPathFormError"
      @apply-preset="handleApplySkillPathPreset"
      @retry-load-presets="loadSkillPathPresets"
      @pick-skill-directory="handlePickSkillPathDirectory"
      @update:project-root="skillPathProject.projectRoot = $event"
      @apply-project-path-agent="handleApplyProjectPathAgent"
      @pick-project-root="skillPathProjectActions.pick"
      @clear-project-root="skillPathProjectActions.clear"
      @project-root-input="skillPathProjectActions.input"
      @project-root-change="skillPathProjectActions.load"
      @reload-project-presets="skillPathProjectActions.load"
    />

    <ConfirmDialog
      :open="skillPathDeleteDialog.open"
      dialog-class-name="manager-import-dialog"
      eyebrow="技能路径"
      :title="`删除技能路径: ${skillPathDeleteDialog.pathId ?? ''}`"
      title-id="skill-path-delete-dialog-title"
      cancel-label="取消"
      confirm-button-class-name="danger-button"
      :confirm-label="skillPathDeleteDialog.loading ? '删除中...' : '确认删除'"
      :loading="skillPathDeleteDialog.loading"
      :error="skillPathDeleteDialog.error"
      :description="skillPathDeleteDialog.cleanupPreview?.length ? `将一并卸载写入该路径的 ${skillPathDeleteDialog.cleanupPreview.length} 条受管链接` : '该路径里没有受管链接，删除只移除登记。'"
      @close="closeSkillPathDeleteDialog"
      @confirm="handleConfirmDeleteSkillPath(true)"
    >
      <div
        v-if="skillPathDeleteDialog.cleanupPreview?.length"
        class="manager-delete-confirm-list"
      >
        <div
          v-for="item in skillPathDeleteDialog.cleanupPreview"
          :key="item"
          class="manager-import-skill-row manager-import-skill-row--readonly"
        >
          <p class="manager-skill-description">{{ item }}</p>
        </div>
      </div>
    </ConfirmDialog>

</template>
