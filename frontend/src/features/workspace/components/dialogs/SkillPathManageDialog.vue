<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import {
  cancelSkillSourceFetch,
  getSkillPathContent,
  getSyncSkillOptions,
  previewSourceSyncConflicts,
  removeSkillPathEntry,
  syncSourceToPaths,
} from "../../api";
import { extractErrorMessage } from "@shared/lib/errors";
import AppInfoTip from "@shared/ui/AppInfoTip.vue";
import AppTooltip from "@shared/ui/AppTooltip.vue";
import ConfirmDialog from "@shared/ui/ConfirmDialog.vue";
import DialogShell from "@shared/ui/DialogShell.vue";
import { vStickyShadow } from "@shared/ui/sticky-shadow";
import PathStatusRow from "../PathStatusRow.vue";
import SelectAllCheckbox from "../SelectAllCheckbox.vue";
import SkillOptionRow from "../SkillOptionRow.vue";
import {
  settleReceipt,
  skillLinkStateInfo,
  syncApplyReceipt,
  type SyncReceipt,
} from "../../syncAssociations";
import {
  collectDuplicateSkillNames,
  groupSelectionState,
  initialCheckedForSource,
  isSectionDirty,
  linksForSource,
  matchesSkillQuery,
  nextSectionToLoad,
  toggleChecked,
  toggleGroupChecked,
  unmanagedLinks,
  type ManagedSourceSection,
} from "../../skillPathManage";
import {
  SkillLinkState,
  SkillPathEntryKind,
  type ExternalSkillView,
  type SkillLinkAssociation,
  type SkillPathContent,
  type SkillSourceConfigView,
  type SourceSyncConflict,
  type SyncSkillOption,
} from "../../types";
import type { WorkspaceStateContext } from "../../composables/useWorkspaceState";

type SkillPathManageDialogProps = {
  open: boolean;
  pathName: string | null;
  sources: SkillSourceConfigView[];
  workspace: WorkspaceStateContext;
  runningAction: boolean;
};

type PendingApply = {
  sourceId: string;
  sourceLabel: string;
  sourceRoot: string;
  skillPaths: string[];
  skills: SyncSkillOption[];
};

type ConflictEntry = {
  sourceId: string;
  sourceLabel: string;
  conflict: SourceSyncConflict;
};

type ApplyReceipt = SyncReceipt & { sourceId: string; sourceLabel: string };

const props = defineProps<SkillPathManageDialogProps>();
const emit = defineEmits<{ close: [] }>();

const content = ref<SkillPathContent | null>(null);
// 每个已登记来源固定占一个可折叠区块；未加载的来源展开时才读取技能。
const sections = ref<ManagedSourceSection[]>([]);
const loading = ref(false);
const loadError = ref<string | null>(null);
const applyError = ref<string | null>(null);
const applying = ref(false);
const removing = ref(false);
const removalMessage = ref<string | null>(null);
const receipts = ref<ApplyReceipt[]>([]);
const skillSearch = ref("");
// 单槽加载：后端只有一个拉取取消槽，多个 git 来源同时加载会互相取消。
const loadingSourceId = ref<string | null>(null);

// 外部技能删除的是真实目录且无法撤销，走两步确认：reconfirmed 记录已过第一道。
const removalConfirm = reactive<{
  open: boolean;
  kind: SkillPathEntryKind;
  entryName: string;
  entryPath: string;
  reconfirmed: boolean;
  error: string | null;
}>({
  open: false,
  kind: SkillPathEntryKind.SkillPathEntryLink,
  entryName: "",
  entryPath: "",
  reconfirmed: false,
  error: null,
});

// 两步确认的按钮文案必须不同：连点两次同一个位置不会删掉真实目录。
const removalPrompt = computed(() => {
  const { entryName: name, entryPath: path } = removalConfirm;
  if (removalConfirm.kind === SkillPathEntryKind.SkillPathEntryExternalSkill) {
    return removalConfirm.reconfirmed
      ? {
          eyebrow: "二次确认",
          title: `再次确认删除外部技能 ${name}`,
          description: `这是最后一道确认：目录 ${path} 及其中的全部内容会被永久删除，无法撤销。`,
          confirmLabel: "确认删除目录",
        }
      : {
          eyebrow: "删除确认",
          title: `删除外部技能 ${name}`,
          description: `该目录不是 Reins 写入的链接。继续后将删除目录 ${path} 及其中的全部内容，无法撤销。`,
          confirmLabel: "继续",
        };
  }
  return {
    eyebrow: "移除确认",
    title: `移除 ${name}`,
    description: "只删除这条目录链接，来源目录和其中的技能内容不会被删除。",
    confirmLabel: "确认移除",
  };
});

const conflictDialog = reactive<{
  open: boolean;
  pending: PendingApply[];
  conflicts: ConflictEntry[];
}>({
  open: false,
  pending: [],
  conflicts: [],
});

const sourceOrder = computed(() => props.sources.map((source) => source.id));
// 目录本身是软链接（别名路径）时内容属于链接另一端：整窗只读，后端同样拒绝写操作。
const readOnly = computed(() => Boolean(content.value?.dirLinkTarget));
const allLinks = computed(() => content.value?.links ?? []);
const externalSkills = computed(() => content.value?.externalSkills ?? []);
const externalLinks = computed(() => unmanagedLinks(allLinks.value, sourceOrder.value));

// 已排除但用户主动勾选的链接表示“本次保留”，不把该区块算成待清理；未勾选
// 的已排除项与 sourceMissing 则进入待清理状态，允许直接点应用清掉。
function linkIsKept(section: ManagedSourceSection, link: SkillLinkAssociation): boolean {
  const relatives = (link.sourceRelatives ?? []).filter(
    (relative) => relative.sourceId === section.sourceId,
  );
  if (relatives.length > 0) {
    return relatives.some((relative) => section.checked.has(relative.relativePath));
  }
  const skill = section.skills.find(
    (candidate) => !candidate.matched && candidate.name === link.skillName,
  );
  return Boolean(skill && section.checked.has(skill.relativePath));
}

function sectionNeedsApply(section: ManagedSourceSection): boolean {
  if (!section.loaded) return false;
  if (isSectionDirty(section)) return true;
  if (sectionSourceMissing(section).length > 0) return true;
  return sectionLinks(section).some(
    (link) => link.state === SkillLinkState.LinkStateExcluded && !linkIsKept(section, link),
  );
}

const dirtySections = computed(() => sections.value.filter((section) => sectionNeedsApply(section)));
// 成功的来源其结果已由区块状态表达（状态点、已关联 N 项、未应用改动徽标），
// 回执只保留失败项：没有错误就无需特意说明。
const failedReceipts = computed(() => receipts.value.filter((receipt) => receipt.failed));
const duplicates = computed(() => collectDuplicateSkillNames(sections.value));
const sectionLoading = computed(() => sections.value.some((section) => section.loading));
const busy = computed(
  () =>
    loading.value ||
    applying.value ||
    removing.value ||
    removalConfirm.open ||
    conflictDialog.open ||
    props.runningAction ||
    sectionLoading.value,
);
const canApply = computed(
  () => !busy.value && !readOnly.value && dirtySections.value.length > 0 && duplicates.value.length === 0,
);

function createSection(source: SkillSourceConfigView): ManagedSourceSection {
  return {
    sourceId: source.id,
    source,
    loaded: false,
    loading: false,
    expanded: false,
    error: null,
    sourceRoot: "",
    skills: [],
    initialChecked: new Set(),
    checked: new Set(),
  };
}

function sectionLinks(section: ManagedSourceSection): SkillLinkAssociation[] {
  return linksForSource(allLinks.value, section.sourceId, sourceOrder.value);
}

function sectionSourceMissing(section: ManagedSourceSection): SkillLinkAssociation[] {
  return sectionLinks(section).filter((link) => link.state === SkillLinkState.LinkStateSourceMissed);
}

function installedLinkFor(section: ManagedSourceSection, skill: SyncSkillOption): SkillLinkAssociation | null {
  return (
    sectionLinks(section).find((link) => {
      const relatives = (link.sourceRelatives ?? []).filter(
        (relative) => relative.sourceId === section.sourceId,
      );
      if (relatives.length > 0) {
        return relatives.some((relative) => relative.relativePath === skill.relativePath);
      }
      return link.skillName === skill.name;
    }) ?? null
  );
}

function visibleMatched(section: ManagedSourceSection): SyncSkillOption[] {
  return section.skills.filter((skill) => skill.matched && matchesSkillQuery(skill, skillSearch.value));
}

function unmatchedSkills(section: ManagedSourceSection): SyncSkillOption[] {
  return section.skills.filter((skill) => !skill.matched);
}

function visibleUnmatched(section: ManagedSourceSection): SyncSkillOption[] {
  return unmatchedSkills(section).filter((skill) => matchesSkillQuery(skill, skillSearch.value));
}

// 匹配 / 未匹配各有一个全选框：状态只看当前可见（搜索过滤后）的行。
function matchedSelection(section: ManagedSourceSection) {
  return groupSelectionState(visibleMatched(section), section.checked);
}

function unmatchedSelection(section: ManagedSourceSection) {
  return groupSelectionState(visibleUnmatched(section), section.checked);
}

function sourceTitle(source: SkillSourceConfigView): string {
  return source.description?.trim() || source.label;
}

// 没有描述时 label 就是路径本身，再显示一遍就是重复；有描述时 label 作为
// 路径/仓库副行保留（git label 含 ref）。
function sourceSubtitle(source: SkillSourceConfigView): string | null {
  const description = source.description?.trim();
  if (!description || source.label === description) return null;
  return source.label;
}

function sourceLinkLabel(section: ManagedSourceSection): string {
  const count = sectionLinks(section).length;
  return count > 0 ? `已关联 ${count} 项` : "未关联";
}

function sourceStatusTone(section: ManagedSourceSection): "muted" | "info" | "warning" | "danger" {
  if (section.error) return "danger";
  if (sectionNeedsApply(section)) return "warning";
  return sectionLinks(section).length > 0 ? "info" : "muted";
}

function sourceStatusTooltip(section: ManagedSourceSection): string {
  if (section.error) return `读取来源失败：${section.error}`;
  const summary = sourceLinkLabel(section);
  if (sectionNeedsApply(section)) return `${summary}；有未应用改动。`;
  if (sectionLinks(section).length > 0) {
    return `${summary}；展开后可管理该来源在这个路径里的技能。`;
  }
  return "未关联；这个路径还没有安装该来源的技能，展开后可选择。";
}

function stateLabel(link: SkillLinkAssociation | null): string {
  return link ? skillLinkStateInfo(link.state).label : "未装";
}

function stateTone(link: SkillLinkAssociation | null): string {
  return link ? skillLinkStateInfo(link.state).tone : "unmanaged";
}

// 内容刷新后只更新「没有未应用改动」的来源区块；dirty 区块保留用户的勾选，
// 否则一次后台刷新会把正在编辑的选择静默覆盖。
function syncSectionsFromContent() {
  const existing = new Map(sections.value.map((section) => [section.sourceId, section]));
  const next: ManagedSourceSection[] = [];
  for (const source of props.sources) {
    const section = existing.get(source.id);
    if (!section) {
      next.push(createSection(source));
      continue;
    }
    existing.delete(source.id);
    section.source = source;
    if (section.loaded && !isSectionDirty(section)) {
      const initial = initialCheckedForSource(section.skills, allLinks.value, source.id, sourceOrder.value);
      section.initialChecked = initial;
      section.checked = new Set(initial);
    }
    next.push(section);
  }
  sections.value = next;
}

let loadToken = 0;

async function loadContent() {
  const pathName = props.pathName;
  if (!pathName) return;
  const token = ++loadToken;
  loading.value = true;
  loadError.value = null;
  try {
    const next = await getSkillPathContent(pathName);
    if (token !== loadToken) return;
    content.value = next;
    syncSectionsFromContent();
  } catch (error) {
    if (token !== loadToken) return;
    content.value = null;
    sections.value = [];
    loadError.value = extractErrorMessage(error, "读取技能路径内容失败。");
  } finally {
    if (token === loadToken) loading.value = false;
  }
}

function ensureSection(source: SkillSourceConfigView): ManagedSourceSection {
  const existing = sections.value.find((section) => section.sourceId === source.id);
  if (existing) return existing;
  sections.value = [...sections.value, createSection(source)];
  return sections.value[sections.value.length - 1];
}

async function loadSource(source: SkillSourceConfigView) {
  if (busy.value || readOnly.value || loadingSourceId.value !== null) return;
  const section = ensureSection(source);
  if (section.loading) return;
  loadingSourceId.value = source.id;
  section.expanded = true;
  section.loading = true;
  section.error = null;
  try {
    const result = await getSyncSkillOptions(source.id);
    const skills = result.skills ?? [];
    const initial = initialCheckedForSource(skills, allLinks.value, source.id, sourceOrder.value);
    section.sourceRoot = result.sourceRoot;
    section.skills = skills;
    section.initialChecked = initial;
    section.checked = new Set(initial);
    section.loaded = true;
  } catch (error) {
    section.error = extractErrorMessage(error, "读取来源技能失败。");
  } finally {
    section.loading = false;
    if (loadingSourceId.value === source.id) loadingSourceId.value = null;
    continueSectionLoading();
  }
}

// 展开动作被在途拉取挡下的来源在这里接续：展开即读取，同时最多一个拉取。
function continueSectionLoading() {
  const next = nextSectionToLoad(sections.value);
  if (next) void loadSource(next.source);
}

function toggleSection(section: ManagedSourceSection) {
  // 加载中保持展开：取消拉取按钮在 body 里，收起会让它不可达。
  if (section.loading) return;
  if (section.expanded) {
    section.expanded = false;
    return;
  }
  section.expanded = true;
  if (!readOnly.value && !section.loaded && !section.loading) {
    void loadSource(section.source);
  }
}

async function cancelFetch() {
  try {
    await cancelSkillSourceFetch();
  } catch {
    // 取消失败不阻塞界面：加载请求会自行结束，结果仍回写到区块。
  }
}

function handleToggle(section: ManagedSourceSection, relativePath: string) {
  section.checked = toggleChecked(section.checked, relativePath);
}

function handleToggleMatched(section: ManagedSourceSection) {
  section.checked = toggleGroupChecked(section.checked, visibleMatched(section));
}

function handleToggleUnmatched(section: ManagedSourceSection) {
  section.checked = toggleGroupChecked(section.checked, visibleUnmatched(section));
}

function askRemoveLink(link: SkillLinkAssociation) {
  removalConfirm.open = true;
  removalConfirm.kind = SkillPathEntryKind.SkillPathEntryLink;
  removalConfirm.entryName = link.skillName;
  removalConfirm.entryPath = "";
  removalConfirm.reconfirmed = false;
  removalConfirm.error = null;
}

function askRemoveExternal(skill: ExternalSkillView) {
  removalConfirm.open = true;
  removalConfirm.kind = SkillPathEntryKind.SkillPathEntryExternalSkill;
  removalConfirm.entryName = skill.name;
  removalConfirm.entryPath = skill.path;
  removalConfirm.reconfirmed = false;
  removalConfirm.error = null;
}

function closeRemovalConfirm() {
  if (removing.value) return;
  removalConfirm.open = false;
  removalConfirm.reconfirmed = false;
  removalConfirm.error = null;
}

async function confirmRemoval() {
  // 外部技能的第一道确认只推进到第二道，不执行删除。
  if (
    removalConfirm.kind === SkillPathEntryKind.SkillPathEntryExternalSkill &&
    !removalConfirm.reconfirmed
  ) {
    removalConfirm.reconfirmed = true;
    return;
  }
  const pathName = props.pathName;
  if (!pathName || removing.value) return;
  removing.value = true;
  removalMessage.value = null;
  removalConfirm.error = null;
  try {
    const item = await removeSkillPathEntry(pathName, removalConfirm.entryName, removalConfirm.kind);
    removalMessage.value =
      removalConfirm.kind === SkillPathEntryKind.SkillPathEntryExternalSkill
        ? `已删除外部技能 ${item.skillName}。`
        : `已移除链接 ${item.skillName}。`;
    removalConfirm.open = false;
    removalConfirm.reconfirmed = false;
    await loadContent();
    await props.workspace.reloadWorkspaceState({ background: true });
  } catch (error) {
    removalConfirm.error = extractErrorMessage(error, "移除失败。");
  } finally {
    removing.value = false;
  }
}

function buildPending(section: ManagedSourceSection): PendingApply {
  const skills = section.skills.filter((skill) => section.checked.has(skill.relativePath));
  return {
    sourceId: section.sourceId,
    sourceLabel: section.source.label,
    sourceRoot: section.sourceRoot,
    skillPaths: skills.map((skill) => skill.relativePath),
    skills,
  };
}

function buildInput(pending: PendingApply, overwrite: boolean) {
  return {
    sourceId: pending.sourceId,
    skillPaths: pending.skillPaths,
    pathIds: props.pathName ? [props.pathName] : [],
    overwriteExisting: overwrite,
    sourceRoot: pending.sourceRoot,
    skills: pending.skills,
  };
}

async function executeApply(pending: PendingApply[], overwriteSourceIds: Set<string>) {
  const pathName = props.pathName;
  if (!pathName) return;
  applying.value = true;
  applyError.value = null;
  receipts.value = [];
  try {
    for (const item of pending) {
      const receipt = await settleReceipt(
        () => syncSourceToPaths(buildInput(item, overwriteSourceIds.has(item.sourceId))),
        syncApplyReceipt,
        "同步失败。",
      );
      receipts.value.push({ sourceId: item.sourceId, sourceLabel: item.sourceLabel, ...receipt });
      // 失败的来源保持 dirty，用户可以单独重试。
      if (receipt.failed) continue;
      const section = sections.value.find((candidate) => candidate.sourceId === item.sourceId);
      if (section) {
        section.initialChecked = new Set(section.checked);
      }
    }
    await loadContent();
    await props.workspace.reloadWorkspaceState({ background: true });
  } catch (error) {
    applyError.value = extractErrorMessage(error, "应用更改失败。");
  } finally {
    applying.value = false;
  }
}

async function handleApply() {
  if (!canApply.value) return;
  const pending = dirtySections.value.map(buildPending);
  applying.value = true;
  applyError.value = null;
  removalMessage.value = null;
  receipts.value = [];
  try {
    const conflicts: ConflictEntry[] = [];
    for (const item of pending) {
      const preview = await previewSourceSyncConflicts(buildInput(item, false));
      for (const conflict of preview ?? []) {
        conflicts.push({
          sourceId: item.sourceId,
          sourceLabel: item.sourceLabel,
          conflict,
        });
      }
    }
    if (conflicts.length > 0) {
      conflictDialog.pending = pending;
      conflictDialog.conflicts = conflicts;
      conflictDialog.open = true;
      return;
    }
    await executeApply(pending, new Set());
  } catch (error) {
    applyError.value = extractErrorMessage(error, "同步预演失败。");
  } finally {
    applying.value = false;
  }
}

async function confirmConflicts() {
  const pending = conflictDialog.pending;
  const overwrite = new Set(conflictDialog.conflicts.map((entry) => entry.sourceId));
  conflictDialog.open = false;
  conflictDialog.pending = [];
  conflictDialog.conflicts = [];
  await executeApply(pending, overwrite);
}

function closeConflictDialog() {
  conflictDialog.open = false;
  conflictDialog.pending = [];
  conflictDialog.conflicts = [];
}

// 搜索时把命中的来源展开；未加载的来源仍需要用户点开才会发现技能。
watch(skillSearch, (value) => {
  if (!value.trim()) return;
  for (const section of sections.value) {
    if (section.loaded && section.skills.some((skill) => matchesSkillQuery(skill, value))) {
      section.expanded = true;
    }
  }
});

watch(
  () => [props.open, props.pathName],
  ([open]) => {
    if (!open || !props.pathName) {
      loadToken += 1;
      content.value = null;
      sections.value = [];
      receipts.value = [];
      applyError.value = null;
      removalMessage.value = null;
      conflictDialog.open = false;
      return;
    }
    receipts.value = [];
    applyError.value = null;
    removalMessage.value = null;
    skillSearch.value = "";
    void loadContent();
  },
);
</script>

<template>
  <DialogShell
    :open="open"
    :close-disabled="busy"
    dialog-class-name="manager-import-dialog manager-sync-dialog manager-skill-path-dialog"
    eyebrow="技能路径"
    :title="`管理技能: ${pathName ?? ''}`"
    title-id="skill-path-manage-dialog-title"
    @close="emit('close')"
  >
    <template #actions>
      <span
        v-if="applyError"
        class="manager-sync-result manager-sync-result--failed"
        role="status"
      >{{ applyError }}</span>
      <span
        v-else-if="duplicates.length > 0"
        class="manager-sync-result manager-sync-result--failed"
        role="status"
      >同名技能冲突：{{ duplicates.map((item) => item.name).join("、") }}</span>
      <span
        v-else-if="dirtySections.length > 0"
        class="manager-skill-path-dialog__dirty"
        role="status"
      >{{ dirtySections.length }} 个来源有未应用改动</span>
      <button class="primary-button" :disabled="!canApply" type="button" @click="handleApply">
        {{ applying ? "应用中..." : "应用更改" }}
      </button>
    </template>

    <template v-if="loading && !content">
      <div class="empty-state">正在读取技能路径内容...</div>
    </template>
    <template v-else-if="loadError">
      <div class="empty-state error-text">{{ loadError }}</div>
    </template>
    <template v-else-if="content">
      <div v-sticky-shadow class="dialog-sticky-toolbar">
        <p v-if="readOnly" class="manager-skill-path-alias-note">
          该技能路径的目录是软链接，内容由链接另一端负责
          <template v-if="content.linkedPathId">（归属于技能路径 {{ content.linkedPathId }}）</template>。
          这里只读展示，请到所有者路径管理。
        </p>
        <p v-else class="manager-sync-dialog__hint">
          勾选即为期望状态；取消已装技能会在应用时移除
          <AppInfoTip
            tip="未勾选的新技能不会安装。每个来源独立收敛，失败不影响其他来源。单路径移除不是永久排除，来源侧「更新关联」仍可能按来源规则重新添加。"
          />
        </p>

        <input
          v-if="sections.length > 0"
          v-model="skillSearch"
          class="manager-search-input"
          placeholder="搜索技能名、路径或描述"
          type="text"
        />
      </div>

      <div class="manager-stack">
        <section
          v-for="section in sections"
          :key="section.sourceId"
          class="manager-skill-path-source"
        >
          <PathStatusRow
            :aria-controls="`skill-source-body-${section.sourceId}`"
            :aria-expanded="section.expanded"
            :divider="false"
            :interactive="true"
            :subtitle="sourceSubtitle(section.source)"
            :title="sourceTitle(section.source)"
            @activate="toggleSection(section)"
          >
            <template #leading>
              <span
                :class="`manager-skill-path-source__chevron${section.expanded ? ' is-open' : ''}`"
                aria-hidden="true"
                @click="toggleSection(section)"
              >
                <svg focusable="false" viewBox="0 0 24 24">
                  <path d="M9 6l6 6-6 6z" />
                </svg>
              </span>
            </template>
            <template #status>
              <AppTooltip :tip="sourceStatusTooltip(section)">
                <span
                  :aria-label="sourceStatusTooltip(section)"
                  :class="`manager-status-dot manager-status-dot--${sourceStatusTone(section)}`"
                  role="img"
                />
              </AppTooltip>
            </template>
            <template v-if="!readOnly" #actions>
              <button
                v-if="!section.loaded && !section.loading"
                class="secondary-button"
                :disabled="busy"
                type="button"
                @click="loadSource(section.source)"
              >
                {{ section.error ? "重试" : "加载技能" }}
              </button>
              <button
                v-if="section.loaded"
                class="secondary-button"
                :disabled="busy || isSectionDirty(section)"
                type="button"
                @click="loadSource(section.source)"
              >
                刷新技能
              </button>
            </template>
          </PathStatusRow>

          <div
            v-if="section.expanded"
            :id="`skill-source-body-${section.sourceId}`"
            class="manager-skill-path-source__body"
          >
          <p v-if="section.error" class="error-text">{{ section.error }}</p>

          <div v-if="section.loading" class="empty-state">
            正在读取来源技能...
            <button class="secondary-button" type="button" @click="cancelFetch">取消拉取</button>
          </div>

          <template v-else-if="!section.loaded">
            <p v-if="sectionLoading" class="manager-skill-note">
              前面的来源读取完成后会自动读取。
            </p>
            <div v-if="sectionLinks(section).length === 0" class="empty-state">
              这个路径还没有该来源的技能。
            </div>
            <div
              v-for="link in sectionLinks(section)"
              :key="link.destinationPath"
              class="manager-skill-path-link"
            >
              <div class="manager-skill-path-link__main">
                <span class="manager-skill-name">{{ link.skillName }}</span>
                <span :class="`manager-sync-target-link__state manager-sync-target-link__state--${stateTone(link)}`">
                  {{ stateLabel(link) }}
                </span>
                <span class="manager-sync-target-link__path">{{ link.sourcePath }}</span>
              </div>
              <button
                v-if="!readOnly && link.state === SkillLinkState.LinkStateSourceMissed"
                class="danger-button manager-skill-path-link__remove"
                :disabled="busy"
                type="button"
                @click="askRemoveLink(link)"
              >
                移除
              </button>
            </div>
          </template>

          <template v-else>
            <div v-if="section.skills.length === 0" class="empty-state">
              这个来源里没有发现技能。
            </div>
            <div
              v-else-if="visibleMatched(section).length === 0 && visibleUnmatched(section).length === 0"
              class="empty-state"
            >
              没有匹配的技能。
            </div>
            <div v-else class="manager-import-skill-list">
              <label
                v-if="visibleMatched(section).length > 0"
                class="manager-select-all-row"
              >
                <SelectAllCheckbox
                  :checked="matchedSelection(section).checked"
                  :disabled="busy"
                  :indeterminate="matchedSelection(section).indeterminate"
                  label="全选当前已匹配技能"
                  @toggle="handleToggleMatched(section)"
                />
                <span>全选</span>
              </label>
              <SkillOptionRow
                v-for="skill in visibleMatched(section)"
                :key="skill.relativePath"
                :checked="section.checked.has(skill.relativePath)"
                :disabled="busy"
                :skill="skill"
                :state-label="stateLabel(installedLinkFor(section, skill))"
                :state-tone="stateTone(installedLinkFor(section, skill))"
                @toggle="handleToggle(section, skill.relativePath)"
              />
            </div>

            <details v-if="unmatchedSkills(section).length > 0" class="manager-sync-unmatched">
              <summary>未匹配 {{ unmatchedSkills(section).length }} 项</summary>
              <div class="manager-sync-unmatched__list">
                <label
                  v-if="visibleUnmatched(section).length > 0"
                  class="manager-select-all-row"
                >
                  <SelectAllCheckbox
                    :checked="unmatchedSelection(section).checked"
                    :disabled="busy"
                    :indeterminate="unmatchedSelection(section).indeterminate"
                    label="全选当前未匹配技能"
                    @toggle="handleToggleUnmatched(section)"
                  />
                  <span>全选</span>
                </label>
                <SkillOptionRow
                  v-for="skill in visibleUnmatched(section)"
                  :key="skill.relativePath"
                  :checked="section.checked.has(skill.relativePath)"
                  :disabled="busy"
                  :skill="skill"
                  :state-label="stateLabel(installedLinkFor(section, skill))"
                  :state-tone="stateTone(installedLinkFor(section, skill))"
                  @toggle="handleToggle(section, skill.relativePath)"
                />
              </div>
            </details>

            <div v-if="sectionSourceMissing(section).length > 0" class="manager-skill-path-pending">
              <span class="manager-skill-path-pending__label">
                待清理 {{ sectionSourceMissing(section).length }} 项
              </span>
              <div
                v-for="link in sectionSourceMissing(section)"
                :key="link.destinationPath"
                class="manager-skill-path-link"
              >
                <span class="manager-skill-name">{{ link.skillName }}</span>
                <span class="manager-sync-target-link__path">{{ link.sourcePath }}</span>
                <button
                  v-if="!readOnly"
                  class="danger-button manager-skill-path-link__remove"
                  :disabled="busy"
                  type="button"
                  @click="askRemoveLink(link)"
                >
                  移除
                </button>
              </div>
            </div>
          </template>
          </div>
        </section>

        <section v-if="externalLinks.length > 0" class="manager-skill-path-source">
          <header class="manager-skill-path-source__header">
            <div class="manager-skill-path-source__title">
              <span class="manager-skill-name">非受管链接</span>
              <span class="manager-skill-path-source__count">{{ externalLinks.length }} 项</span>
            </div>
          </header>
          <div
            v-for="link in externalLinks"
            :key="link.destinationPath"
            class="manager-skill-path-link"
          >
            <div class="manager-skill-path-link__main">
              <span class="manager-skill-name">{{ link.skillName }}</span>
              <span class="manager-sync-target-link__state manager-sync-target-link__state--unmanaged">
                {{ stateLabel(link) }}
              </span>
              <span class="manager-sync-target-link__path">{{ link.sourcePath }}</span>
            </div>
            <button
              v-if="!readOnly"
              class="danger-button manager-skill-path-link__remove"
              :disabled="busy"
              type="button"
              @click="askRemoveLink(link)"
            >
              移除
            </button>
          </div>
        </section>

        <section v-if="externalSkills.length > 0" class="manager-skill-path-source">
          <header class="manager-skill-path-source__header">
            <div class="manager-skill-path-source__title">
              <span class="manager-skill-name">外部技能</span>
              <span class="manager-skill-path-source__count">{{ externalSkills.length }} 项</span>
            </div>
          </header>
          <p class="manager-skill-description">
            这些是路径里直接存在的真实技能目录，不是 Reins 写入的链接。删除会移除目录内容。
          </p>
          <div
            v-for="skill in externalSkills"
            :key="skill.path"
            class="manager-skill-path-link"
          >
            <div class="manager-skill-path-link__main">
              <span class="manager-skill-name">{{ skill.name }}</span>
              <span class="manager-sync-target-link__path">{{ skill.path }}</span>
              <AppTooltip v-if="skill.description" :tip="skill.description">
                <span class="manager-skill-note">{{ skill.description }}</span>
              </AppTooltip>
            </div>
            <button
              v-if="!readOnly"
              class="danger-button manager-skill-path-link__remove"
              :disabled="busy"
              type="button"
              @click="askRemoveExternal(skill)"
            >
              删除
            </button>
          </div>
        </section>

        <div v-if="!readOnly && sources.length === 0" class="empty-state">
          还没有登记技能来源。先在来源列表「新增来源」，再回来管理技能。
        </div>
        <div
          v-else-if="!readOnly && sections.length === 0 && externalLinks.length === 0 && externalSkills.length === 0"
          class="empty-state"
        >
          这个路径还是空的。
        </div>

        <div v-if="failedReceipts.length > 0" class="manager-skill-path-receipts" role="status">
          <p
            v-for="receipt in failedReceipts"
            :key="receipt.sourceId"
            class="manager-sync-result manager-sync-result--failed"
          >
            <strong>{{ receipt.sourceLabel }}</strong>：{{ receipt.text }}
          </p>
        </div>
        <p v-if="removalMessage" class="manager-skill-note">{{ removalMessage }}</p>
      </div>
    </template>
  </DialogShell>

  <ConfirmDialog
    :open="removalConfirm.open"
    :title="removalPrompt.title"
    title-id="skill-path-entry-remove-title"
    :eyebrow="removalPrompt.eyebrow"
    confirm-button-class-name="danger-button"
    :confirm-label="removing ? '移除中...' : removalPrompt.confirmLabel"
    :loading="removing"
    :error="removalConfirm.error"
    :description="removalPrompt.description"
    @close="closeRemovalConfirm"
    @confirm="confirmRemoval"
  />

  <ConfirmDialog
    :open="conflictDialog.open"
    title="覆盖已有内容"
    title-id="skill-path-conflict-title"
    eyebrow="同步确认"
    confirm-button-class-name="danger-button"
    :confirm-label="applying ? '应用中...' : '覆盖并应用'"
    :loading="applying"
    :description="`以下落点已有其它内容，确认后会先移除再写入。取消则本次所有来源都不执行。`"
    @close="closeConflictDialog"
    @confirm="confirmConflicts"
  >
    <div class="manager-delete-confirm-list">
      <div
        v-for="(entry, index) in conflictDialog.conflicts"
        :key="`${entry.sourceId}-${entry.conflict.skillName}-${entry.conflict.destinationPath}-${index}`"
        class="manager-import-skill-row manager-import-skill-row--readonly"
      >
        <div class="manager-skill-headline">
          <div class="manager-skill-headline__meta">
            <span class="manager-skill-name">{{ entry.conflict.skillName }}</span>
            <span class="manager-skill-updated">{{ entry.sourceLabel }} · {{ entry.conflict.pathId }}</span>
          </div>
          <span class="pill danger-pill">{{ entry.conflict.existingKind }}</span>
        </div>
        <p class="manager-skill-description">{{ entry.conflict.detail }}</p>
      </div>
    </div>
  </ConfirmDialog>
</template>
