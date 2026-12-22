<script setup lang="ts">
import { appLabel } from "../model";
import {
  DiffLineKind,
  type DiffLine,
  type ProviderApplyPreview,
} from "@bindings/reins/internal/providers/models";

// 应用 / 同步共用的变更预览：按工具分块，文件可折叠，左右两栏对比当前与写入后。
type ProviderDiffPreviewProps = {
  previews: ProviderApplyPreview[];
};

defineProps<ProviderDiffPreviewProps>();

type DiffCell = {
  kind: "context" | "add" | "remove";
  text: string;
} | null;

type SideBySideRow = {
  left: DiffCell;
  right: DiffCell;
};

// 后端只给有序的 context / add / remove 行；同一段变更里按出现顺序把
// remove 与 add 配对，多出的一侧留空。
function sideBySideRows(lines: DiffLine[] | null): SideBySideRow[] {
  const rows: SideBySideRow[] = [];
  const source = lines ?? [];
  let index = 0;
  while (index < source.length) {
    const line = source[index];
    if (line.kind === DiffLineKind.DiffContext) {
      rows.push({
        left: { kind: "context", text: line.text },
        right: { kind: "context", text: line.text },
      });
      index += 1;
      continue;
    }

    const removed: string[] = [];
    const added: string[] = [];
    while (index < source.length && source[index].kind !== DiffLineKind.DiffContext) {
      if (source[index].kind === DiffLineKind.DiffRemove) {
        removed.push(source[index].text);
      } else if (source[index].kind === DiffLineKind.DiffAdd) {
        added.push(source[index].text);
      }
      index += 1;
    }

    const count = Math.max(removed.length, added.length);
    for (let offset = 0; offset < count; offset += 1) {
      rows.push({
        left:
          offset < removed.length
            ? { kind: "remove", text: removed[offset] }
            : null,
        right:
          offset < added.length
            ? { kind: "add", text: added[offset] }
            : null,
      });
    }
  }
  return rows;
}

function cellClass(cell: DiffCell): string {
  if (!cell) {
    return "providers-diff__side-cell providers-diff__side-cell--empty";
  }
  if (cell.kind === "remove") {
    return "providers-diff__side-cell providers-diff__side-cell--remove";
  }
  if (cell.kind === "add") {
    return "providers-diff__side-cell providers-diff__side-cell--add";
  }
  return "providers-diff__side-cell";
}
</script>

<template>
  <div class="providers-diff-previews">
    <section
      v-for="preview in previews"
      :key="preview.app"
      class="providers-diff-preview"
    >
      <header class="providers-diff-preview__app">{{ appLabel(preview.app) }}</header>
      <div class="providers-diff">
        <details
          v-for="file in preview.files ?? []"
          :key="file.path"
          class="providers-diff__file"
          open
        >
          <summary class="providers-diff__file-header">{{ file.path }}</summary>
          <div class="providers-diff__side">
            <div class="providers-diff__column">
              <div class="providers-diff__side-head">
                <span>当前</span>
              </div>
              <div
                v-for="(row, index) in sideBySideRows(file.diff)"
                :key="index"
                class="providers-diff__side-row"
              >
                <div :class="cellClass(row.left)" :title="row.left?.text">
                  {{ row.left?.text }}
                </div>
              </div>
            </div>
            <div class="providers-diff__column">
              <div class="providers-diff__side-head">
                <span>应用后</span>
              </div>
              <div
                v-for="(row, index) in sideBySideRows(file.diff)"
                :key="index"
                class="providers-diff__side-row"
              >
                <div :class="cellClass(row.right)" :title="row.right?.text">
                  {{ row.right?.text }}
                </div>
              </div>
            </div>
          </div>
        </details>
      </div>
      <ul v-if="(preview.warnings ?? []).length > 0" class="providers-warnings">
        <li v-for="warning in preview.warnings" :key="warning">{{ warning }}</li>
      </ul>
    </section>
  </div>
</template>
