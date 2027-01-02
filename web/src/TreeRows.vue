<script setup lang="ts">
import { computed } from "vue"
import Icon from "./Icon.vue"
import FileGlyph from "./FileGlyph.vue"
import { fmtBytes } from "./utils"

export interface TreeEntry {
  name: string
  path: string
  isDir: boolean
  size: number
  mtime: number
}

const props = defineProps<{
  dir: string
  depth: number
  childrenMap: Record<string, TreeEntry[]>
  expanded: Record<string, boolean>
  loading: Record<string, boolean>
}>()
const emit = defineEmits<{ toggle: [path: string]; open: [path: string] }>()

const list = computed(() => props.childrenMap[props.dir] || [])
function activate(e: TreeEntry) {
  if (e.isDir) emit("toggle", e.path)
  else emit("open", e.path)
}
</script>

<template>
  <template v-for="e in list" :key="e.path">
    <div
      class="side-row group flex items-center gap-1.5 rounded-md py-1.5 pr-2 text-[12.5px]"
      :style="{ paddingLeft: 6 + depth * 14 + 'px' }"
      role="button"
      tabindex="0"
      @click="activate(e)"
      @keydown.enter="activate(e)"
    >
      <span class="flex h-4 w-4 shrink-0 items-center justify-center text-faint">
        <Icon v-if="e.isDir" :name="expanded[e.path] ? 'chevron-down' : 'chevron-right'" :size="13" />
      </span>
      <FileGlyph :name="e.name" :is-dir="e.isDir" :open="!!expanded[e.path]" />
      <span class="min-w-0 flex-1 truncate text-ink">{{ e.name }}</span>
      <span
        v-if="!e.isDir && e.size > 0"
        class="shrink-0 text-[10.5px] text-faint opacity-0 transition-opacity group-hover:opacity-100"
      >
        {{ fmtBytes(e.size) }}
      </span>
    </div>
    <template v-if="e.isDir && expanded[e.path]">
      <div
        v-if="loading[e.path] && !childrenMap[e.path]"
        class="py-1 text-[11.5px] text-faint"
        :style="{ paddingLeft: 26 + depth * 14 + 'px' }"
      >
        读取中…
      </div>
      <TreeRows
        :dir="e.path"
        :depth="depth + 1"
        :children-map="childrenMap"
        :expanded="expanded"
        :loading="loading"
        @toggle="(p) => emit('toggle', p)"
        @open="(p) => emit('open', p)"
      />
    </template>
  </template>
</template>
