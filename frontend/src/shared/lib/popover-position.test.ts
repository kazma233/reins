import { describe, expect, it } from "vitest";
import { resolvePopoverSpace } from "./popover-position";

const container = { containerTop: 0, containerBottom: 600 };
const trigger = { triggerTop: 400, triggerBottom: 430 };

describe("resolvePopoverSpace", () => {
  it("opens below when the panel fits", () => {
    expect(
      resolvePopoverSpace({ ...container, ...trigger, panelHeight: 120 }),
    ).toEqual({ placement: "bottom", maxHeight: null });
  });

  it("flips above when the panel does not fit below and above has more room", () => {
    expect(
      resolvePopoverSpace({ ...container, ...trigger, panelHeight: 200 }),
    ).toEqual({ placement: "top", maxHeight: null });
  });

  it("keeps the larger side and caps the panel when neither side fits", () => {
    expect(
      resolvePopoverSpace({
        containerTop: 0,
        containerBottom: 300,
        triggerTop: 120,
        triggerBottom: 150,
        panelHeight: 260,
      }),
    ).toEqual({ placement: "bottom", maxHeight: 138 });
  });

  it("prefers below when both sides have the same space", () => {
    expect(
      resolvePopoverSpace({
        containerTop: 0,
        containerBottom: 200,
        triggerTop: 80,
        triggerBottom: 120,
        panelHeight: 120,
      }),
    ).toEqual({ placement: "bottom", maxHeight: 68 });
  });

  it("uses the custom gap and margin when calculating available space", () => {
    expect(
      resolvePopoverSpace({
        containerTop: 0,
        containerBottom: 300,
        triggerTop: 200,
        triggerBottom: 230,
        panelHeight: 200,
        gap: 10,
        margin: 20,
      }),
    ).toEqual({ placement: "top", maxHeight: 170 });
  });
});
