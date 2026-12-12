<script setup lang="ts">
import { computed, reactive, ref, toRefs, watch } from "vue";
import { refDebounced } from "@vueuse/core";
import SourceRow from "../SourceRow.vue";
import SkillImportDialog from "../dialogs/SkillImportDialog.vue";
import SkillPathCreateDialog from "../dialogs/SkillPathCreateDialog.vue";
import SkillSourceEditDialog from "../dialogs/SkillSourceEditDialog.vue";
import SkillSourceExportDialog from "../dialogs/SkillSourceExportDialog.vue";
import SkillPathManageDialog from "../dialogs/SkillPathManageDialog.vue";
import SourceAssociatedDialog from "../dialogs/SourceAssociatedDialog.vue";
import ConfirmDialog from "@shared/ui/ConfirmDialog.vue";
import AppCard from "@shared/ui/AppCard.vue";
import AppLoadError from "@shared/ui/AppLoadError.vue";
import AppTooltip from "@shared/ui/AppTooltip.vue";
import ConfigProblemCard from "../ConfigProblemCard.vue";
import { extractErrorMessage } from "@shared/lib/errors";
import { getSkillPathOverview } from "../../api";
import { configProblemsOf, problemsInKind } from "../../configProblems";
import { skillPathDirStateInfo, useSkillDirLinks } from "../../skillDirLink";
import { ConfigEntryKind } from "../../types";
import type {
  ConfigProblem,
  SkillPathOverview,
  SkillPathView,
  SkillSourceConfigView,
} from "../../types";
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

// 问题条目排在所属列的最前面；没有类别的（YAML 读不出来）不属于任何列，
// 显示在页面顶部。
const configProblems = computed(() => configProblemsOf(configDocument.value));
const skillSourceProblems = computed(() =>
  problemsInKind(configProblems.value, ConfigEntryKind.ConfigEntrySkillSource),
);
const skillPathProblems = computed(() =>
  problemsInKind(configProblems.value, ConfigEntryKind.ConfigEntrySkillPath),
);
const documentProblems = computed(() =>
  problemsInKind(configProblems.value, ConfigEntryKind.$zero),
);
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
  importDialogBusy,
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

const sourceManageDialog = reactive<{ open: boolean; source: SkillSourceConfigView | null }>({
  open: false,
  source: null,
});

function openSourceManageDialog(source: SkillSourceConfigView) {
  sourceManageDialog.open = true;
  sourceManageDialog.source = source;
}

function closeSourceManageDialog() {
  sourceManageDialog.open = false;
  sourceManageDialog.source = null;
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

// 来源删除的说明。解析不了的来源没有可用的根目录，删除不会移除任何链接；
// 重复登记按名字删除时一并移除。
const skillSourceDeleteDescription = computed(() => {
  const source = skillSourceDeleteDialog.source;
  if (!source) return "";
  const resolvable = configSkillSources.value.some(
    (candidate) => candidate.id === source.id,
  );
  if (!resolvable) {
    return "这条来源解析不了，删除只移除登记：不会移除任何软链接，也不会删除来源目录里的任何内容。";
  }
  if (source.duplicate) {
    return "这个名字下的来源登记不止一条：删除会把它们一并移除，并移除技能路径中指向该来源的软链接；不会删除来源目录里的原始 skills。";
  }
  return "删除后会移除技能路径中指向该来源的软链接，但不会删除来源目录里的原始 skills。";
});

// 问题条目的删除走同类条目现有的确认弹窗。来源的问题条目没有完整视图，而
// 确认弹窗只用 id 与名字，所以拿 id 当名字。
function handleDeleteConfigProblem(problem: ConfigProblem) {
  if (problem.kind === ConfigEntryKind.ConfigEntrySkillSource) {
    // 解析得了却仍是问题条目的来源只可能是 id 重复：按名字删除会把同名
    // 登记一并移除，让确认弹窗说明。
    openSkillSourceDeleteDialog({
      id: problem.id,
      label: problem.id,
      duplicate: configSkillSources.value.some((candidate) => candidate.id === problem.id),
    });
    return;
  }
  if (problem.kind === ConfigEntryKind.ConfigEntrySkillPath) {
    openSkillPathDeleteDialog(problem.id);
  }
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

    <ConfigProblemCard
      v-for="(problem, index) in documentProblems"
      :key="index"
      :problem="problem"
      :disabled="runningAction"
      hint="config.yaml 读不出来，没有条目可以显示。请直接修改该文件；文件位置见下方原因。"
    />

    <!-- 左列 = 技能源，右列 = 技能路径；两列各自独立滚动。 -->
    <div class="manager-split">
      <div v-if="runningAction" class="loading-pill manager-split__busy-pill">正在检查状态...</div>
      <section class="manager-split__col">
        <div class="manager-split__header">
          <span>技能来源 · {{ visibleSources.length }} 项</span>
        </div>
        <div class="manager-scroll-region">
          <div v-if="skillSourceProblems.length || visibleSources.length" class="manager-skill-source-list">
            <ConfigProblemCard
              v-for="(problem, index) in skillSourceProblems"
              :key="index"
              :problem="problem"
              :disabled="runningAction"
              @delete="handleDeleteConfigProblem"
            />
            <SourceRow
              v-for="source in visibleSources"
              :key="source.id"
              :loading="runningAction"
              :source="source"
              @edit="openSkillSourceEditDialog"
              @manage-associated="openSourceManageDialog"
            />
          </div>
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
          <div v-if="skillPathProblems.length || configSkillPaths.length" class="manager-target-list">
            <ConfigProblemCard
              v-for="(problem, index) in skillPathProblems"
              :key="index"
              :problem="problem"
              :disabled="runningAction"
              @delete="handleDeleteConfigProblem"
            />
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
                  <AppTooltip
                    v-if="card.overview && !card.overview.dirLinkTarget"
                    :tip="`已装 ${card.overview.installedCount} 个技能：这个路径里由 Reins 写入的链接`"
                  >
                    <span class="manager-skill-path-installed-count">{{ card.overview.installedCount }}</span>
                  </AppTooltip>
                  <AppTooltip
                    v-if="card.overview
                      && !card.overview.dirLinkTarget
                      && card.overview.externalCount > 0"
                    tip="外部技能：路径里直接存在的真实目录，不是 Reins 写入的链接"
                  >
                    <span class="manager-skill-path-external-count">{{ card.overview.externalCount }}</span>
                  </AppTooltip>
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
                    && card.overview.pendingCleanupCount > 0"
                  class="manager-skill-path-counts"
                >
                  <span class="pill pill--note">待清理 {{ card.overview.pendingCleanupCount }}</span>
                </span>
              </div>
            </AppCard>
          </div>
          <div v-else class="empty-state">当前没有技能路径。从预设（按工具预填）或自定义任意目录开始。</div>
        </div>
      </section>
    </div>
  </section>

    <!-- --- skill import --- -->

    <SkillImportDialog
      :dialog-state="skillImportDialog"
      :error="skillImportDialog.preview.previewError"
      :loading="importDialogBusy"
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
      :description="skillSourceDeleteDescription"
    />

    <!-- --- 路径侧技能管理 / 来源侧批量更新与移除 --- -->

    <SkillPathManageDialog
      :open="skillPathManageDialog.open"
      :path-name="skillPathManageDialog.pathName"
      :sources="configSkillSources"
      :workspace="props.workspace"
      :running-action="runningAction"
      @close="closeSkillPathManageDialog"
    />

    <SourceAssociatedDialog
      :open="sourceManageDialog.open"
      :source="sourceManageDialog.source"
      :workspace="props.workspace"
      @close="closeSourceManageDialog"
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

    <!-- 删除只移除这条技能路径、不动盘上内容（决策记录
         2026-12-11-skill-path-delete-keeps-content.md），确认弹窗只做提醒。 -->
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
      description="删除只移除这条技能路径，不会移除任何 skills：已写入的目录链接与目录里的内容都原样保留。想清掉某条链接，先在「管理技能」里单独移除。"
      @close="closeSkillPathDeleteDialog"
      @confirm="handleConfirmDeleteSkillPath"
    />

</template>
