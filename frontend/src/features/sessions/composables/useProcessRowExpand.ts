import { ref, type Ref } from "vue";

// 过程行(工具/思考/错误)的展开状态:默认收起,点一下展开。
// 行落在哪个位置(裸行还是过程组内)由时间线分组决定,行自身只管自己的开合。
export function useProcessRowExpand(): { expanded: Ref<boolean>; toggle: () => void } {
  const expanded = ref(false);

  function toggle() {
    expanded.value = !expanded.value;
  }

  return { expanded, toggle };
}
