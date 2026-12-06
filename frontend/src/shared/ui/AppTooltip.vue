<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from "vue";
import { joinClasses } from "../lib/join-classes";
import { computeTooltipOffset } from "../lib/tooltip-position";
import "./app-tooltip.css";

type AppTooltipProps = {
  tip: string;
  // 卡片 / 弹窗设了 overflow: hidden，就地渲染的气泡会被裁掉，
  // 因此气泡统一 Teleport 到 body 并用 fixed 定位。
  // 默认朝上：阅读视线在触发元素上方时气泡不挡下一行内容；上方空间不够时
  // computeTooltipOffset 自动翻到下方，再不行钳制在视口内。
  placement?: "bottom" | "top";
  // 靠右侧的触发元素用 end：气泡右边界对齐触发元素，向左展开
  align?: "start" | "end";
  // 触发元素是内联盒子时，用它单独校正基线对齐
  triggerClass?: string;
};

const props = withDefaults(defineProps<AppTooltipProps>(), {
  placement: "top",
  align: "start",
});

const triggerRef = ref<HTMLElement | null>(null);
const bubbleRef = ref<HTMLElement | null>(null);
const visible = ref(false);
const offset = ref({ top: 0, left: 0 });
const HIDE_DELAY_MS = 120;
let hideTimer: ReturnType<typeof setTimeout> | null = null;

const bubbleStyle = computed(() => ({
  top: `${offset.value.top}px`,
  left: `${offset.value.left}px`,
}));

function updateOffset() {
  const trigger = triggerRef.value;
  const bubble = bubbleRef.value;
  if (!trigger || !bubble) return;

  const triggerRect = trigger.getBoundingClientRect();
  const bubbleRect = bubble.getBoundingClientRect();
  offset.value = computeTooltipOffset({
    trigger: {
      top: triggerRect.top,
      left: triggerRect.left,
      right: triggerRect.right,
      bottom: triggerRect.bottom,
    },
    bubble: { width: bubbleRect.width, height: bubbleRect.height },
    viewport: { width: window.innerWidth, height: window.innerHeight },
    placement: props.placement,
    align: props.align,
  });
}

function clearHideTimer() {
  if (hideTimer === null) return;
  clearTimeout(hideTimer);
  hideTimer = null;
}

function hide() {
  clearHideTimer();
  visible.value = false;
  document.removeEventListener("scroll", hide, true);
  document.removeEventListener("keydown", handleKeyDown, true);
  window.removeEventListener("resize", hide);
}

// 留一点时间让指针从触发元素移进气泡：气泡本身可 hover，提示内容不会被
// 指针一离开图标就收走（WCAG 1.4.13 的可悬停要求）。
function scheduleHide() {
  clearHideTimer();
  hideTimer = setTimeout(hide, HIDE_DELAY_MS);
}

// 提示也是可关闭内容：焦点在触发元素上时先收起气泡，不让外层弹窗的
// Esc 同时关掉整个弹窗；再按一次 Esc 才由弹窗处理。
function handleKeyDown(event: KeyboardEvent) {
  if (event.key !== "Escape" || !visible.value) return;
  event.preventDefault();
  event.stopPropagation();
  hide();
}

function show() {
  if (!props.tip) return;
  clearHideTimer();
  updateOffset();
  visible.value = true;
  // 触发元素会随滚动 / 改窗口移动，浮层不跟随，直接收起避免指向错位置
  document.addEventListener("scroll", hide, true);
  document.addEventListener("keydown", handleKeyDown, true);
  window.addEventListener("resize", hide);
}

watch(
  () => props.tip,
  (tip) => {
    if (!tip) hide();
  },
);

onBeforeUnmount(hide);
</script>

<template>
  <span
    ref="triggerRef"
    :class="joinClasses('app-tooltip', triggerClass)"
    @mouseenter="show"
    @mouseleave="scheduleHide"
    @focusin="show"
    @focusout="hide"
  >
    <slot />
  </span>
  <Teleport to="body">
    <span
      v-if="tip"
      ref="bubbleRef"
      :class="joinClasses('app-tooltip__bubble', visible && 'app-tooltip__bubble--visible')"
      :style="bubbleStyle"
      aria-hidden="true"
      @mouseenter="clearHideTimer"
      @mouseleave="scheduleHide"
    >
      {{ tip }}
    </span>
  </Teleport>
</template>
