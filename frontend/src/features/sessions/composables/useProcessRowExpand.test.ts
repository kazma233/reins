import { describe, expect, it } from "vitest";
import { useProcessRowExpand } from "./useProcessRowExpand";

describe("useProcessRowExpand", () => {
  it("默认收起,点击后展开,再点收起", () => {
    const { expanded, toggle } = useProcessRowExpand();

    expect(expanded.value).toBe(false);
    toggle();
    expect(expanded.value).toBe(true);
    toggle();
    expect(expanded.value).toBe(false);
  });
});
