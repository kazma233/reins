import type { Directive } from "vue";

type StickyState = {
  update: () => void;
};

const states = new WeakMap<HTMLElement, StickyState>();

// 吸顶工具条只在真正离开内容顶部后加 is-stuck：静止时保持平面，
// 滚动后才显示阴影。这里不预设具体滚动容器，而是看工具条任意祖先是否
// 已经滚动，避免弹窗内容区 / 外层滚动区切换时判断失效。
export const vStickyShadow: Directive<HTMLElement> = {
  mounted(element) {
    const update = () => {
      let scrolled = false;
      let current = element.parentElement;
      while (current) {
        if (current.scrollTop > 0) {
          scrolled = true;
          break;
        }
        current = current.parentElement;
      }
      element.classList.toggle("is-stuck", scrolled);
    };

    // scroll 不冒泡，但捕获阶段能在 document 上收到任意后代的滚动。
    document.addEventListener("scroll", update, true);
    window.addEventListener("resize", update);
    update();
    states.set(element, { update });
  },
  updated(element) {
    states.get(element)?.update();
  },
  unmounted(element) {
    const state = states.get(element);
    if (!state) return;
    document.removeEventListener("scroll", state.update, true);
    window.removeEventListener("resize", state.update);
    states.delete(element);
  },
};
