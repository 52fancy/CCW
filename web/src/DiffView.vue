<script setup lang="ts">
import type { DiffLine } from "./diff"

withDefaults(defineProps<{ lines: DiffLine[]; maxHeight?: number }>(), { maxHeight: 360 })

function bg(l: DiffLine): string {
  if (l.type === "add") return "color-mix(in srgb, var(--c-ok) 13%, transparent)"
  if (l.type === "del") return "color-mix(in srgb, var(--c-danger) 12%, transparent)"
  return ""
}
function signColor(l: DiffLine): string {
  if (l.type === "add") return "var(--c-ok)"
  if (l.type === "del") return "var(--c-danger)"
  return "var(--c-faint)"
}
</script>

<template>
  <div v-if="lines.length" class="code-block code-scroll chat-code overflow-auto border border-line" :style="{ maxHeight: maxHeight + 'px' }">
    <div class="min-w-max py-1.5 font-mono">
      <template v-for="(l, i) in lines" :key="i">
        <div v-if="l.type === 'meta' || l.type === 'hunk'" class="px-3 text-muted" style="background: var(--c-code-banner)">
          {{ l.text || " " }}
        </div>
        <div v-else class="flex px-3 whitespace-pre">
          <span class="mr-2 inline-block w-3 shrink-0 select-none" :style="{ color: signColor(l) }">
            {{ l.type === "add" ? "+" : l.type === "del" ? "−" : " " }}
          </span>
          <span :style="bg(l) ? { background: bg(l) } : undefined" class="rounded-[2px] pr-2">{{ l.text || " " }}</span>
        </div>
      </template>
    </div>
  </div>
</template>
