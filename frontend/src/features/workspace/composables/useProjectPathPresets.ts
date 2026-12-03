// 技能/MCP 路径创建弹窗的“项目根目录 + agent”快捷拼接状态。预填值由后端
// 按 AgentSpec 的项目布局拼装；这里只负责选择项目、加载预填值与处理异步
// 竞态，不持久化项目根目录，也不建立项目注册表。
import { computed, reactive } from "vue";
import { extractErrorMessage } from "@shared/lib/errors";
import { getProjectPathPresets, selectProjectDirectory } from "../api";
import type { ProjectPathAgentOption, ProjectPathPreset } from "../types";

export type ProjectPathPresetKind = "skill" | "mcp";

export const INVALID_PROJECT_ROOT_MESSAGE = "项目根目录需为绝对路径或以 ~/ 开头。";

// 前端只拦明显的相对路径（输入时即时反馈）；平台绝对性最终以后端
// filepath.IsAbs 为准，不在这里复刻 Windows/Unix 的完整规则。
export function isValidProjectRoot(value: string): boolean {
  const trimmed = value.trim();
  if (!trimmed) return true;
  if (trimmed.startsWith("~/") || trimmed.startsWith("/")) return true;
  if (/^[A-Za-z]:[\\/]/.test(trimmed)) return true;
  return /^\\\\[^\\]/.test(trimmed);
}

export function useProjectPathPresets(kind: ProjectPathPresetKind) {
  const state = reactive({
    projectRoot: "",
    presets: [] as ProjectPathPreset[],
    loading: false,
    error: null as string | null,
    rootError: null as string | null,
    // 当前 presets 对应的项目根目录：手改输入或换目录后用于判定是否要重拉。
    loadedRoot: "",
  });

  // 请求序号：快速换目录时丢弃旧响应，避免把上一个项目的路径填进来。
  let requestID = 0;

  const agents = computed<ProjectPathAgentOption[]>(() =>
    state.presets
      .filter((preset) => (kind === "skill" ? preset.skillDir !== "" : preset.mcpConfigPath !== ""))
      .map((preset) => ({
        agentKey: preset.agentKey,
        label: preset.label,
        path: kind === "skill" ? preset.skillDir : preset.mcpConfigPath,
      })),
  );

  // 当前输入是否已经对应一份加载完成的预设：手改根目录后到 blur/Enter
  // 之前为 false，界面据此提示「尚未加载」而不是误报「没有可用路径」。
  const loaded = computed(
    () => state.loadedRoot !== "" && state.loadedRoot === state.projectRoot.trim(),
  );

  function reset() {
    requestID += 1;
    state.projectRoot = "";
    state.presets = [];
    state.loading = false;
    state.error = null;
    state.rootError = null;
    state.loadedRoot = "";
  }

  // 根目录文本变化时只作废旧预设，不清空输入框；真正重拉留给 blur/Enter。
  function invalidate() {
    requestID += 1;
    state.presets = [];
    state.loading = false;
    state.error = null;
    state.loadedRoot = "";
  }

  async function load(): Promise<boolean> {
    const root = state.projectRoot.trim();
    if (!root) {
      invalidate();
      state.rootError = null;
      return false;
    }
    if (!isValidProjectRoot(root)) {
      invalidate();
      state.rootError = INVALID_PROJECT_ROOT_MESSAGE;
      return false;
    }
    state.rootError = null;

    const id = ++requestID;
    state.loading = true;
    state.error = null;
    try {
      const presets = await getProjectPathPresets(root);
      if (id !== requestID || state.projectRoot.trim() !== root) {
        return false;
      }
      state.presets = presets;
      state.loadedRoot = root;
      return true;
    } catch (error) {
      if (id !== requestID || state.projectRoot.trim() !== root) {
        return false;
      }
      state.presets = [];
      state.loadedRoot = "";
      state.error = extractErrorMessage(error, "读取项目内路径失败。");
      return false;
    } finally {
      if (id === requestID) {
        state.loading = false;
      }
    }
  }

  // 输入框任何改动都先作废旧预填写，并即时校验根目录格式；真正重拉留给
  // blur/Enter，避免每敲一个字符都打一次后端。value 由输入事件直接带入，
  // 不依赖 v-model 更新与自定义 input 事件的先后顺序。
  function handleProjectRootInput(value = state.projectRoot) {
    if (value !== state.projectRoot) {
      state.projectRoot = value;
    }
    invalidate();
    state.rootError = isValidProjectRoot(value) ? null : INVALID_PROJECT_ROOT_MESSAGE;
  }

  async function pickProjectRoot() {
    try {
      const selected = await selectProjectDirectory(state.projectRoot.trim() || undefined);
      if (!selected) return;
      state.projectRoot = selected.workspaceDir;
      state.rootError = null;
      await load();
    } catch (error) {
      state.error = extractErrorMessage(error, "选择项目目录失败。");
    }
  }

  async function applyAgent(agentKey: string): Promise<ProjectPathPreset | null> {
    const root = state.projectRoot.trim();
    if (!root) {
      return null;
    }
    // 用户改完目录直接点 agent 时，blur 触发的加载可能还没完成；这里以当前
    // 输入为准补拉一次，避免把旧项目的路径填进表单。
    if (state.loadedRoot !== root) {
      const ok = await load();
      if (!ok) {
        return null;
      }
    }
    const preset = state.presets.find((item) => item.agentKey === agentKey) ?? null;
    if (!preset) {
      state.error = "该工具没有可用的项目内路径。";
      return null;
    }
    return preset;
  }

  // 弹窗事件直接消费这组动作，MCP/技能两个域不再各自包一层转发。
  const actions = {
    pick: pickProjectRoot,
    input: handleProjectRootInput,
    load,
    clear: reset,
  };

  return {
    state,
    agents,
    loaded,
    reset,
    load,
    handleProjectRootInput,
    pickProjectRoot,
    applyAgent,
    actions,
  };
}
