<script setup lang="ts">
import { computed } from "vue"
import { app } from "./store"
import Icon from "./Icon.vue"
import FilesPanel from "./FilesPanel.vue"
import GitPanel from "./GitPanel.vue"
import TimelinePanel from "./TimelinePanel.vue"
import { cx } from "./utils"

const TABS = [
  { key: "files", label: "文件", icon: "file" },
  { key: "git", label: "Git", icon: "git-branch" },
  { key: "timeline", label: "轨迹", icon: "layers" },
] as const

const conv = computed(() => app.conversations.find((c) => c.id === app.activeId))
const cwd = computed(() => conv.value?.cwd || app.newCwd)
</script>

<template>
  <div class="modal-overlay fixed inset-0 z-30 bg-black/40 backdrop-blur-[2px] md:hidden" aria-hidden="true" @click="app.setUI({ rightOpen: false })" />
  <aside class="fixed inset-y-0 right-0 z-40 flex w-[min(440px,100vw)] shrink-0 flex-col border-l border-line bg-panel md:static md:z-auto md:w-[400px] lg:w-[440px]">
    <!-- 标签栏 -->
    <div class="flex h-14 shrink-0 items-center gap-1 border-b border-line px-2.5">
      <span class="mr-1 hidden text-muted sm:flex xl:hidden" aria-hidden="true">
        <Icon name="panel-right" :size="16" />
      </span>
      <div class="flex items-center gap-1 rounded-full bg-canvas p-1">
        <button
          v-for="t in TABS"
          :key="t.key"
          type="button"
          :class="
            cx(
              'flex items-center gap-1.5 rounded-full px-3 py-1.5 text-[12.5px] font-medium transition-colors',
              app.ui.rightTab === t.key ? 'bg-panel-strong text-ink' : 'text-muted hover:text-ink',
            )
          "
          @click="app.setUI({ rightTab: t.key })"
        >
          <Icon :name="t.icon" :size="14" />
          {{ t.label }}
        </button>
      </div>
      <div class="flex-1" />
      <button
        type="button"
        class="rounded-md p-1.5 text-muted transition-colors hover:bg-canvas hover:text-ink"
        aria-label="关闭右侧栏"
        title="关闭右侧栏"
        @click="app.setUI({ rightOpen: false })"
      >
        <Icon name="x" :size="16" />
      </button>
    </div>

    <div class="flex min-h-0 flex-1 flex-col">
      <FilesPanel v-if="app.ui.rightTab === 'files'" :cwd="cwd" />
      <GitPanel v-if="app.ui.rightTab === 'git'" :cwd="cwd" />
      <TimelinePanel v-if="app.ui.rightTab === 'timeline'" :conv-id="app.activeId" />
    </div>
  </aside>
</template>
