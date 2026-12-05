import type { SessionModel } from "./types";

// 模型展示的两处口径(列表角标 / 详情整列)共用这一份:
// provider 是各工具自己的 provider id,有则拼成 "provider/model",
// Claude Code 与 Grok Build 没有该字段,只显示模型名。

export function formatSessionModel(model: SessionModel): string {
  return model.provider ? `${model.provider}/${model.model}` : model.model;
}

// 会话级展示:全部用过模型的长文案,列表角标的 title 与详情页共用。
export function formatSessionModels(models: SessionModel[]): string {
  return models.map(formatSessionModel).join("、");
}

// 列表角标:主模型(后端按用量排序后的首项)加其余数量,太长会挤坏卡片。
export function sessionModelsBadge(models: SessionModel[]): string | null {
  const primary = models[0];
  if (!primary) {
    return null;
  }
  return models.length > 1
    ? `${primary.model} +${models.length - 1}`
    : primary.model;
}
