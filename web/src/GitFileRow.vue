<script setup lang="ts">
import { computed } from "vue"
import { statusLetter, X_LABEL, type FileStatus } from "./git"
import { basename, cx } from "./utils"

const props = defineProps<{ file: FileStatus }>()
const emit = defineEmits<{ open: [] }>()

const letter = computed(() => statusLetter(props.file))
const dir = computed(() => (props.file.path.includes("/") ? props.file.path.slice(0, props.file.path.lastIndexOf("/")) : ""))
const tone = computed(() =>
  letter.value === "?" ? "text-ok" : letter.value === "!" || letter.value === "U" ? "text-danger" : "text-warn",
)

function onKey(e: KeyboardEvent) {
  if (e.key === "Enter") emit("open")
}
</script>

<template>
  <div
    class="side-row group flex items-center gap-1.5 rounded-md px-1.5 py-1.5"
    role="button"
    tabindex="0"
    :title="file.path"
    @click="emit('open')"
    @keydown="onKey"
  >
    <span :class="cx('w-3.5 shrink-0 text-center font-mono text-[11px] font-semibold', tone)">
      {{ letter }}
    </span>
    <span class="min-w-0 flex-1 truncate text-[12.5px] text-ink">
      {{ basename(file.path) }}
      <span v-if="dir" class="ml-1.5 text-[11px] text-faint">{{ dir }}</span>
    </span>
    <span
      class="flex shrink-0 items-center gap-0.5 opacity-0 transition-opacity group-hover:opacity-100 focus-within:opacity-100"
      @click.stop
    >
      <slot />
    </span>
    <span class="sr-only">{{ X_LABEL[letter] || "变更" }}</span>
  </div>
</template>
