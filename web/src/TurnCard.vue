<script setup lang="ts">
import { computed } from "vue"
import { LANES, fmtSec, type TPoint, type Turn } from "./timeline"
import { cx, fmtDuration } from "./utils"

const props = defineProps<{ turn: Turn; open: boolean }>()
const emit = defineEmits<{ toggle: [] }>()

const all = computed<TPoint[]>(() => [...props.turn.lanes.model, ...props.turn.lanes.tools, ...props.turn.lanes.subagents, ...props.turn.lanes.events])
const t0 = computed(() => Math.min(...all.value.map((p) => p.start), props.turn.startedAt || Infinity))
const t1 = computed(() => Math.max(...all.value.map((p) => p.end), props.turn.endedAt || 0, t0.value + 1))
const span = computed(() => Math.max(1, t1.value - t0.value))
const turnDur = computed(() => (props.turn.endedAt ? props.turn.endedAt - props.turn.startedAt : 0))
const empty = computed(() => all.value.length === 0)

function count(k: keyof Turn["lanes"]): number {
  return props.turn.lanes[k].length
}
function barStyle(p: TPoint, color: string) {
  const left = Math.max(0, Math.min(100, ((p.start - t0.value) / span.value) * 100))
  const width = Math.max(0.9, Math.min(100 - left, ((Math.max(p.end, p.start) - p.start) / span.value) * 100))
  return { left: `${left}%`, width: `${width}%`, backgroundColor: color }
}
function barTitle(point: TPoint) {
  return `${point.label} · ${fmtSec(point.start)} → ${fmtSec(point.end)} · ${fmtDuration(point.end - point.start)}${point.status ? ` · ${point.status}` : ""}`
}
</script>

<template>
  <div class="overflow-hidden rounded-card border border-line bg-canvas">
    <button type="button" class="flex w-full items-start gap-2 px-3 py-2.5 text-left hover:bg-panel/60" @click="emit('toggle')">
      <span class="mt-0.5 shrink-0 rounded bg-brand-soft px-1.5 py-0.5 text-[10.5px] font-medium text-brand">#{{ turn.index + 1 }}</span>
      <span class="min-w-0 flex-1">
        <span class="block truncate text-[12.5px] font-medium text-ink">{{ turn.user || "（无文本输入）" }}</span>
        <span class="mt-0.5 block text-[11px] text-faint">
          {{ fmtSec(turn.startedAt) }} → {{ turn.endedAt ? fmtSec(turn.endedAt) : "进行中" }}
          <template v-if="turnDur > 0"> · {{ fmtDuration(turnDur) }}</template>
          · 模型 {{ count("model") }} / 工具 {{ count("tools") }} / 子代理 {{ count("subagents") }} / 事件 {{ count("events") }}
        </span>
      </span>
    </button>

    <div v-if="open" class="border-t border-line px-3 pb-3 pt-2">
      <div v-if="empty" class="py-2 text-[11.5px] text-muted">这一轮暂无可绘制的时间片段</div>
      <template v-else>
        <!-- 时间刻度 -->
        <div class="mb-1 flex items-center justify-between pl-[68px] text-[10px] text-faint">
          <span>{{ fmtSec(t0) }}</span>
          <span>{{ fmtDuration(span) }}</span>
          <span>{{ fmtSec(t1) }}</span>
        </div>
        <div class="flex flex-col gap-1.5">
          <div v-for="l in LANES" :key="l.key" class="flex items-center gap-2">
            <div class="w-[60px] shrink-0 text-right text-[11px] text-muted">{{ l.label }}</div>
            <div
              class="relative h-6 min-w-0 flex-1 rounded-md bg-panel"
              :title="turn.lanes[l.key].length ? `${l.label} · ${turn.lanes[l.key].length} 个片段` : `${l.label} · 无`"
            >
              <div
                v-for="(p, i) in turn.lanes[l.key]"
                :key="i"
                :class="
                  cx(
                    'absolute top-1 h-4 overflow-hidden rounded-[3px] px-1 text-[9.5px] leading-4 text-white/95',
                    p.status === 'error' && 'ring-2 ring-danger/70',
                    p.status === 'cancelled' && 'opacity-60',
                  )
                "
                :style="barStyle(p, l.color)"
                :title="barTitle(p)"
              />
            </div>
          </div>
        </div>

        <!-- 片段清单 -->
        <div class="mt-2.5 flex flex-col gap-1">
          <template v-for="l in LANES" :key="l.key">
            <div v-for="(p, i) in turn.lanes[l.key]" :key="`${l.key}-${i}`" class="flex items-center gap-2 text-[11px] text-ink-2">
              <span class="h-2 w-2 shrink-0 rounded-sm" :style="{ backgroundColor: l.color }" />
              <span class="min-w-0 flex-1 truncate">{{ p.label }}</span>
              <span class="shrink-0 text-faint tabular-nums">
                {{ fmtSec(p.start) }} · {{ fmtDuration(p.end - p.start) }}
                {{ p.status === "error" ? " · 失败" : p.status === "cancelled" ? " · 未结束" : "" }}
              </span>
            </div>
          </template>
        </div>
      </template>
    </div>
  </div>
</template>
