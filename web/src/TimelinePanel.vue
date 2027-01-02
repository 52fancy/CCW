<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { api } from "./api"
import Icon from "./Icon.vue"
import TurnCard from "./TurnCard.vue"
import { LANES, type Turn } from "./timeline"
import { fmtDuration } from "./utils"

const props = defineProps<{ convId: string | null }>()

const turns = ref<Turn[]>([])
const busy = ref(false)
const err = ref("")
const openTurn = ref<number | null>(null)

async function load() {
  if (!props.convId) {
    turns.value = []
    return
  }
  busy.value = true
  err.value = ""
  try {
    const data = await api<{ turns: Turn[] }>(`/api/conversations/${props.convId}/timeline`)
    turns.value = data.turns || []
  } catch (e: any) {
    if (e?.status !== 401) err.value = e?.message || "加载轨迹失败"
  } finally {
    busy.value = false
  }
}

watch(
  () => props.convId,
  () => {
    void load()
    openTurn.value = null
  },
  { immediate: true },
)

const total = computed(() => {
  let pts = 0
  let dur = 0
  for (const t of turns.value) {
    for (const l of LANES) {
      for (const p of t.lanes[l.key]) {
        pts++
        dur += Math.max(0, p.end - p.start)
      }
    }
  }
  return { pts, dur }
})
</script>

<template>
  <div v-if="!convId" class="flex flex-1 flex-col items-center justify-center gap-2 px-6 text-center">
    <span class="text-faint"><Icon name="layers" :size="22" /></span>
    <p class="text-[12.5px] leading-relaxed text-muted">选中一条对话后，这里按轮次显示执行轨迹</p>
  </div>

  <div v-else class="flex min-h-0 flex-1 flex-col">
    <div class="flex shrink-0 items-center gap-2 border-b border-line px-3 py-2">
      <span class="text-muted"><Icon name="clock" :size="14" /></span>
      <div class="min-w-0 flex-1 text-[12px] text-muted">{{ turns.length }} 轮 · {{ total.pts }} 个片段 · 累计 {{ fmtDuration(total.dur) }}</div>
      <button
        type="button"
        class="rounded-md p-1.5 text-muted transition-colors hover:bg-canvas hover:text-ink"
        aria-label="刷新轨迹"
        title="刷新轨迹"
        @click="load"
      >
        <Icon name="refresh" :size="14" />
      </button>
    </div>

    <div class="dsh-scroll min-h-0 flex-1 overflow-auto px-3 py-3">
      <div v-if="err" class="mb-3 rounded-card border border-danger/25 bg-danger/8 px-3 py-2 text-[12.5px] text-danger">{{ err }}</div>
      <div v-if="busy && turns.length === 0" class="py-6 text-center text-[12px] text-muted">正在计算轨迹…</div>
      <div v-if="!busy && turns.length === 0 && !err" class="py-8 text-center text-[12.5px] leading-relaxed text-muted">
        还没有可展示的轨迹
        <br />
        <span class="text-[11.5px] text-faint">发送一条消息后，模型请求 / 工具 / 子代理 / 事件会按真实时间戳落到四条泳道</span>
      </div>

      <div class="flex flex-col gap-3">
        <TurnCard
          v-for="t in turns"
          :key="t.index"
          :turn="t"
          :open="openTurn === t.index"
          @toggle="openTurn = openTurn === t.index ? null : t.index"
        />
      </div>

      <p v-if="turns.length > 0" class="mt-3 text-[11px] leading-relaxed text-faint">
        只记录真实观测到的时间区间；没有事件的时间段保持空白，不做插值或补齐。
      </p>
    </div>
  </div>
</template>
