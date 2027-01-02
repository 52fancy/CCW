<script setup lang="ts">
import { computed, onMounted, ref } from "vue"
import { api } from "./api"
import { app } from "./store"
import PageShell from "./PageShell.vue"
import Icon from "./Icon.vue"
import { BTN_GHOST, CARD } from "./ui"
import { cx, fmtTokens } from "./utils"

interface Usage {
  requests: number
  inputTokens: number
  outputTokens: number
  cacheReadTokens: number
  cacheWriteTokens: number
  costUsd: number
}

const usage = ref<Usage | null>(null)
const busy = ref(false)

async function load() {
  busy.value = true
  try {
    usage.value = await api<Usage>("/api/usage")
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "加载用量失败")
  } finally {
    busy.value = false
  }
}

onMounted(() => void load())

const cards = computed(() => {
  const u = usage.value
  return [
    { label: "请求次数", value: u ? String(u.requests ?? 0) : "—" },
    { label: "输入 tokens", value: u ? fmtTokens(u.inputTokens || 0) : "—" },
    { label: "输出 tokens", value: u ? fmtTokens(u.outputTokens || 0) : "—" },
    { label: "缓存读取 tokens", value: u ? fmtTokens(u.cacheReadTokens || 0) : "—" },
    { label: "缓存写入 tokens", value: u ? fmtTokens(u.cacheWriteTokens || 0) : "—" },
    { label: "总花费", value: u ? `$${(u.costUsd || 0).toFixed(4)}` : "—" },
  ]
})
</script>

<template>
  <PageShell icon="chart" title="用量" subtitle="统计本实例保存的所有对话中 claude 返回的 result 事件">
    <template #actions>
      <button type="button" :class="BTN_GHOST" :disabled="busy" @click="void load()">
        <Icon name="refresh" :size="14" :class="busy ? 'spin' : ''" />刷新
      </button>
    </template>

    <div class="grid grid-cols-2 gap-3 md:grid-cols-3">
      <div v-for="c in cards" :key="c.label" :class="cx(CARD, 'p-4')">
        <div class="text-[11.5px] text-muted">{{ c.label }}</div>
        <div class="mt-1.5 text-[22px] font-semibold tracking-tight text-ink tabular-nums">{{ c.value }}</div>
      </div>
    </div>
    <p class="mt-5 text-[11.5px] leading-relaxed text-faint">
      数据来自各对话写入的 result 记录（duration_ms / cost_usd / usage），仅反映 ccw 侧观测到的用量，不包含在终端里直接运行 claude 的部分；成本以 claude 上报的 cost_usd 为准，第三方中转可能不上报或上报为 0。
    </p>
  </PageShell>
</template>
