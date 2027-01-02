<script setup lang="ts">
import { computed } from "vue"
import { cx, fmtDuration, fmtTokens } from "./utils"

const props = defineProps<{ payload: any }>()
const p = computed<any>(() => props.payload || {})
const parts = computed(() => {
  const v = p.value
  const u = v.usage || {}
  const out: string[] = []
  if (v.durationMs) out.push(`耗时 ${fmtDuration(v.durationMs)}`)
  if (u.input_tokens || u.output_tokens) out.push(`↑${fmtTokens(u.input_tokens || 0)} ↓${fmtTokens(u.output_tokens || 0)} tokens`)
  if (v.costUsd) out.push(`$${Number(v.costUsd).toFixed(4)}`)
  if (v.numTurns > 1) out.push(`${v.numTurns} 轮`)
  if (v.isError) out.push("出错")
  return out
})
</script>

<template>
  <div class="chat-caption flex items-center gap-2 pt-1 pb-0.5 text-faint">
    <span :class="cx('inline-block h-1.5 w-1.5 rounded-full', p.isError ? 'bg-danger' : 'bg-ok/80')" />
    <span>{{ parts.join(" · ") || "完成" }}</span>
    <span v-if="p.errors?.length > 0" class="truncate text-danger">{{ String(p.errors[0]).slice(0, 120) }}</span>
  </div>
</template>
