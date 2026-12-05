import { describe, expect, it } from "vitest";
import {
  formatSessionModel,
  formatSessionModels,
  sessionModelsBadge
} from "./session-models";

describe("formatSessionModel", () => {
  it("有 provider 时拼成 provider/model", () => {
    expect(formatSessionModel({ model: "deepseek-flash", provider: "new-provider" })).toBe(
      "new-provider/deepseek-flash"
    );
  });

  it("没有 provider 的来源只显示模型名", () => {
    expect(formatSessionModel({ model: "glm-5.3" })).toBe("glm-5.3");
  });
});

describe("sessionModelsBadge", () => {
  it("没有模型时不给角标", () => {
    expect(sessionModelsBadge([])).toBeNull();
  });

  it("单模型直接显示模型名", () => {
    expect(sessionModelsBadge([{ model: "gpt-5.6-terra" }])).toBe("gpt-5.6-terra");
  });

  it("多模型显示主模型与其余数量", () => {
    expect(
      sessionModelsBadge([
        { model: "gpt-5.6-terra", provider: "custom" },
        { model: "gpt-5.5", provider: "custom" }
      ])
    ).toBe("gpt-5.6-terra +1");
  });
});

describe("formatSessionModels", () => {
  it("按顺序拼接全部模型", () => {
    expect(
      formatSessionModels([
        { model: "deepseek-flash", provider: "reins-custom-gateway" },
        { model: "GLM-5.3", provider: "account:bigmodel" },
        { model: "grok-4.5" }
      ])
    ).toBe("reins-custom-gateway/deepseek-flash、account:bigmodel/GLM-5.3、grok-4.5");
  });
});
