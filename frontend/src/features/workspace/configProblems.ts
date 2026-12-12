import { ConfigEntryKind, type ConfigProblem, type WorkspaceConfigDocument } from "./types";

// 配置文档里的问题条目（没有文档或没有问题时是空数组）。口径见决策记录
// 2026-12-12-config-entry-problems.md：问题条目归到所属登记类别的列里，没有
// 类别的（YAML 读不出来）不属于任何列。
export function configProblemsOf(document: WorkspaceConfigDocument | null): ConfigProblem[] {
  return document?.validation.problems ?? [];
}

export function problemsInKind(problems: ConfigProblem[], kind: ConfigEntryKind): ConfigProblem[] {
  return problems.filter((problem) => problem.kind === kind);
}

// 只有带名字的问题条目删得了：删除按名字定位登记。没有名字（空条目名、重复）
// 或不属于任何条目的，只能改文件。
export function canDeleteConfigProblem(problem: ConfigProblem): boolean {
  return problem.kind !== ConfigEntryKind.$zero && problem.id.trim() !== "";
}
