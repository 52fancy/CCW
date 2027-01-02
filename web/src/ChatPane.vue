<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue"
import { app } from "./store"
import Composer from "./Composer.vue"
import AssistantEntry from "./AssistantEntry.vue"
import ApprovalPanel from "./ApprovalPanel.vue"
import ResultBar from "./ResultBar.vue"
import ThinkingBlock from "./ThinkingBlock.vue"
import UserBubble from "./UserBubble.vue"
import Markdown from "./Markdown"
import BrandMark from "./BrandMark.vue"
import Icon from "./Icon.vue"
import SelectMenu from "./SelectMenu.vue"
import { buildToolResults } from "./blocks"
import { basename, cx } from "./utils"

const conv = computed(() => app.conversations.find((c) => c.id === app.activeId))
const entries = computed(() => (app.activeId ? app.entries[app.activeId] || [] : []))
const streaming = computed(() => (app.activeId ? app.streaming[app.activeId] : undefined))
const state = computed(() => (app.activeId ? app.states[app.activeId] || "offline" : "offline"))
const pending = computed(() => (app.activeId ? app.pending[app.activeId] || [] : []))
const busy = computed(() => state.value === "busy" || state.value === "starting")
const toolResults = computed(() => buildToolResults(entries.value))
const wsOptions = computed(() => app.workspaces.map((w) => ({ value: w.path, label: `${w.name} — ${w.path}` })))
const curCwd = computed(() => app.newCwd || app.workspaces[0]?.path || "")

const scrollRef = ref<HTMLDivElement | null>(null)
let stick = true
const showJump = ref(false)

function scrollBottom() {
  const el = scrollRef.value
  if (el) el.scrollTop = el.scrollHeight
}

// 新消息 / 流式增量时保持贴底
watch(
  () => [entries.value.length, streaming.value?.text, streaming.value?.thinking, app.activeId, pending.value.length],
  () => {
    if (stick) scrollBottom()
    void nextTick(() => {
      if (stick) scrollBottom()
    })
  },
)

watch(
  () => app.activeId,
  () => {
    stick = true
    showJump.value = false
    void nextTick(scrollBottom)
  },
)

function onKey(e: KeyboardEvent) {
  if (e.key === "Escape" && busy.value) {
    // 弹层内的 Esc 用于关闭弹层，不触发中断
    if ((e.target as HTMLElement)?.closest?.('[role="dialog"]')) return
    const tag = (e.target as HTMLElement)?.tagName
    if (tag === "TEXTAREA" || tag === "INPUT") return
    void app.interrupt()
  }
}
onMounted(() => window.addEventListener("keydown", onKey))
onBeforeUnmount(() => window.removeEventListener("keydown", onKey))

function onScroll() {
  const el = scrollRef.value
  if (!el) return
  const near = el.scrollHeight - el.scrollTop - el.clientHeight < 120
  stick = near
  showJump.value = !near && entries.value.length > 0
}

function jumpBottom() {
  const el = scrollRef.value
  if (el) el.scrollTo({ top: el.scrollHeight, behavior: "smooth" })
  stick = true
  showJump.value = false
}
</script>

<template>
  <div class="flex h-full min-w-0 flex-1 flex-col bg-canvas">
    <!-- 顶栏 -->
    <div class="flex h-14 shrink-0 items-center gap-2 border-b border-line px-3 sm:px-4">
      <button
        type="button"
        class="rounded-md p-1.5 text-muted hover:bg-panel hover:text-ink sm:hidden"
        aria-label="打开侧栏"
        @click="app.setUI({ sidebarOpen: true })"
      >
        <Icon name="menu" :size="18" />
      </button>
      <button
        v-if="app.ui.sidebarCollapsed"
        type="button"
        class="hidden rounded-md p-1.5 text-muted hover:bg-panel hover:text-ink sm:block"
        title="展开侧栏"
        @click="app.setUI({ sidebarCollapsed: false })"
      >
        <BrandMark :size="22" class="text-brand" />
      </button>
      <div class="min-w-0 flex-1">
        <div class="truncate text-[14px] font-medium text-ink">{{ conv ? conv.title || "新对话" : "新对话" }}</div>
        <div v-if="conv?.cwd" class="chat-caption flex items-center gap-1 truncate text-muted" :title="conv.cwd">
          <Icon name="folder" :size="12" />
          <span class="truncate">{{ basename(conv.cwd) }}</span>
        </div>
      </div>
      <span
        v-if="conv"
        :class="
          cx(
            'chat-caption mr-1 hidden items-center gap-1.5 rounded-full border border-line px-2 py-0.5 sm:flex',
            state === 'busy' || state === 'starting' ? 'text-brand' : state === 'offline' || state === 'exited' ? 'text-faint' : 'text-ok',
          )
        "
        :title="`进程状态：${state}`"
      >
        <span
          :class="
            cx(
              'inline-block h-1.5 w-1.5 rounded-full',
              state === 'busy' || state === 'starting' ? 'bg-brand' : state === 'offline' || state === 'exited' ? 'bg-faint' : 'bg-ok',
            )
          "
        />
        {{ state === "busy" ? "运行中" : state === "starting" ? "启动中" : state === "offline" || state === "exited" ? "未运行" : state === "error" ? "异常" : "就绪" }}
      </span>
      <button
        type="button"
        :class="cx('rounded-md p-1.5 transition', app.ui.rightOpen ? 'bg-panel-strong text-ink' : 'text-muted hover:bg-panel hover:text-ink')"
        :title="app.ui.rightOpen ? '收起右侧栏' : '展开右侧栏（文件 / Git / 轨迹）'"
        @click="app.setUI({ rightOpen: !app.ui.rightOpen })"
      >
        <Icon name="panel-right" :size="18" />
      </button>
    </div>

    <!-- 消息区 / 新对话 hero -->
    <div v-if="!app.activeId" class="dsh-scroll dsh-chat-scroll flex-1 overflow-y-auto">
      <div class="mx-auto flex h-full w-full max-w-[820px] flex-col items-center justify-center px-5 pb-10">
        <div class="mb-5 flex h-14 w-14 items-center justify-center rounded-[18px] border border-line bg-panel text-brand">
          <BrandMark :size="34" />
        </div>
        <h1 class="text-center text-[22px] font-semibold tracking-tight text-ink">开始新的对话</h1>
        <p class="chat-secondary mt-2 max-w-[420px] text-center text-muted">
          把本地 claude CLI 装进浏览器：结构化消息、工具卡片、diff 与审批面板，一切都在你自己的工作区里完成。
        </p>
        <div class="mt-6 w-full max-w-[360px]" title="新对话的工作区">
          <SelectMenu
            icon="folder"
            :model-value="curCwd"
            :options="wsOptions"
            :placeholder="app.workspaces.length ? '选择工作区' : '（还没有工作区，请先在左侧添加）'"
            @update:model-value="(v) => app.setNewCwd(v)"
          />
        </div>
      </div>
    </div>

    <div v-else class="relative min-h-0 flex-1">
      <div ref="scrollRef" class="dsh-scroll dsh-chat-scroll chat-root h-full overflow-y-auto" @scroll.passive="onScroll">
        <div class="mx-auto w-full max-w-[820px] space-y-5 px-4 py-6 sm:px-6">
          <div v-if="!app.loaded[app.activeId]" class="chat-secondary py-10 text-center text-muted">正在加载对话…</div>
          <template v-if="app.loaded[app.activeId]">
            <template v-for="e in entries" :key="e.seq">
              <template v-if="e.kind !== 'event' && e.kind !== 'tool_result'">
                <UserBubble v-if="e.role === 'user' && e.kind === 'text'" :entry="e" />
                <AssistantEntry v-else-if="e.role === 'assistant' && e.kind === 'message'" :entry="e" :tool-results="toolResults" />
                <ResultBar v-else-if="e.kind === 'result'" :payload="e.payload" />
              </template>
            </template>
          </template>

          <!-- 流式进行中的内容 -->
          <div v-if="streaming && (streaming.text || streaming.thinking)" class="flex gap-3">
            <div class="mt-1 hidden w-6 shrink-0 items-center justify-center sm:flex">
              <span class="flex h-6 w-6 items-center justify-center rounded-full border border-line bg-panel text-brand">
                <BrandMark :size="14" />
              </span>
            </div>
            <div class="min-w-0 flex-1">
              <ThinkingBlock v-if="streaming.thinking" :text="streaming.thinking" live />
              <Markdown
                v-if="streaming.text"
                :text="streaming.text"
                :class="
                  cx(
                    streaming.active &&
                      'after:ml-0.5 after:inline-block after:h-[1.05em] after:w-[7px] after:translate-y-[0.15em] after:rounded-[2px] after:bg-brand after:align-baseline after:content-[\'\'] after:animate-pulse',
                  )
                "
              />
            </div>
          </div>

          <div
            v-if="busy && !(streaming && (streaming.text || streaming.thinking)) && pending.length === 0"
            class="flex items-center gap-2 pl-0.5 text-muted sm:pl-9"
          >
            <span class="flex gap-1">
              <span class="h-1.5 w-1.5 animate-pulse rounded-full bg-brand" />
              <span class="h-1.5 w-1.5 animate-pulse rounded-full bg-brand [animation-delay:150ms]" />
              <span class="h-1.5 w-1.5 animate-pulse rounded-full bg-brand [animation-delay:300ms]" />
            </span>
            <span class="chat-caption">Claude 正在思考…</span>
          </div>
          <div v-if="state === 'offline' && entries.length > 0 && !busy" class="chat-caption pl-0.5 text-faint sm:pl-9">
            进程未运行 · 发送消息时自动启动，上下文由 --resume 恢复
          </div>
          <div class="h-2" />
        </div>
      </div>
      <button
        v-if="showJump"
        type="button"
        class="absolute bottom-4 left-1/2 flex h-8 w-8 -translate-x-1/2 items-center justify-center rounded-full border border-line-strong bg-canvas text-ink-2 shadow-soft transition hover:text-ink"
        title="回到底部"
        @click="jumpBottom"
      >
        <Icon name="stop" :size="12" class="rotate-180" />
      </button>
    </div>

    <!-- 审批面板 -->
    <div v-if="pending.length > 0" class="shrink-0 px-4">
      <div class="mx-auto w-full max-w-[820px] space-y-2 pb-2">
        <ApprovalPanel
          v-for="p in pending.slice(0, 3)"
          :key="p.requestId"
          :perm="p"
          @reply="(behavior, updated) => app.replyPermission(p.requestId, behavior, behavior === 'deny' ? '用户拒绝了该操作' : undefined, updated)"
        />
        <div v-if="pending.length > 3" class="chat-caption text-faint">还有 {{ pending.length - 3 }} 个待审批请求</div>
      </div>
    </div>

    <Composer />
  </div>
</template>
