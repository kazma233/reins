// 下拉面板的垂直落位：优先向下，底部放不下时翻到上方；两侧都放不下
// 就选空间更大的一侧并返回可用的最大高度，让面板内部滚动而不是被裁切。
export type PopoverPlacement = "top" | "bottom";

export type PopoverSpaceInput = {
  triggerTop: number;
  triggerBottom: number;
  panelHeight: number;
  containerTop: number;
  containerBottom: number;
  // 面板与触发元素的间距
  gap?: number;
  // 距容器边缘至少保留的距离
  margin?: number;
};

export type PopoverSpace = {
  placement: PopoverPlacement;
  // null 表示自然高度已经放得下，不需要限制。
  maxHeight: number | null;
};

export function resolvePopoverSpace(input: PopoverSpaceInput): PopoverSpace {
  const gap = input.gap ?? 4;
  const margin = input.margin ?? 8;
  const below = Math.max(0, input.containerBottom - input.triggerBottom - gap - margin);
  const above = Math.max(0, input.triggerTop - input.containerTop - gap - margin);

  // 默认向下；只有下方放不下且上方更宽裕时才翻面。
  const placement: PopoverPlacement =
    input.panelHeight <= below || below >= above ? "bottom" : "top";
  const available = placement === "bottom" ? below : above;

  return {
    placement,
    maxHeight: input.panelHeight > available ? available : null,
  };
}
