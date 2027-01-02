<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, watch } from "vue"
import { app } from "./store"
import { startSocket, stopSocket } from "./ws"
import Sidebar from "./Sidebar.vue"
import ChatPane from "./ChatPane.vue"
import RightPanel from "./RightPanel.vue"
import LoginPage from "./LoginPage.vue"
import SetupPage from "./SetupPage.vue"
import SettingsModal from "./SettingsModal.vue"
import ModelsPage from "./ModelsPage.vue"
import SkillsPage from "./SkillsPage.vue"
import McpPage from "./McpPage.vue"
import PluginsPage from "./PluginsPage.vue"
import UsagePage from "./UsagePage.vue"
import DialogHost from "./DialogHost.vue"
import BrandMark from "./BrandMark.vue"
import Icon from "./Icon.vue"
import { cx } from "./utils"

const authenticated = computed(() => !!app.me?.authenticated)

let mq: MediaQueryList | null = null
function onSchemeChange() {
  if ((localStorage.getItem("ccw-theme-pref") || "system") === "system") app.applyTheme()
}
function onUnauthorized() {
  stopSocket()
  app.handleUnauthorized()
}

watch(
  authenticated,
  (ok) => {
    if (ok) startSocket()
    else stopSocket()
  },
  { immediate: true },
)

onMounted(() => {
  void app.boot()
  mq = window.matchMedia("(prefers-color-scheme: dark)")
  mq.addEventListener("change", onSchemeChange)
  window.addEventListener("ccw-unauthorized", onUnauthorized)
})

onBeforeUnmount(() => {
  mq?.removeEventListener("change", onSchemeChange)
  window.removeEventListener("ccw-unauthorized", onUnauthorized)
  stopSocket()
})
</script>

<template>
  <!-- 加载态 -->
  <div v-if="!app.booted" class="flex h-full w-full flex-col items-center justify-center gap-4 bg-canvas">
    <span class="flex h-12 w-12 items-center justify-center rounded-card bg-brand-soft text-brand">
      <BrandMark :size="30" />
    </span>
    <span class="text-[13px] text-muted">正在加载…</span>
  </div>

  <SetupPage v-else-if="app.me?.needsSetup" />

  <LoginPage v-else-if="!authenticated" />

  <div v-else class="flex h-full w-full overflow-hidden bg-canvas text-ink">
    <Sidebar />
    <div class="flex min-w-0 flex-1">
      <div class="flex min-w-0 flex-1 flex-col">
        <ModelsPage v-if="app.ui.feature === 'models'" />
        <SkillsPage v-else-if="app.ui.feature === 'skills'" />
        <McpPage v-else-if="app.ui.feature === 'mcp'" />
        <PluginsPage v-else-if="app.ui.feature === 'plugins'" />
        <UsagePage v-else-if="app.ui.feature === 'usage'" />
        <ChatPane v-else />
      </div>
      <RightPanel v-if="app.ui.rightOpen && !app.ui.feature" />
    </div>
    <SettingsModal />

    <!-- 全局提示 -->
    <div
      v-if="app.toasts.length"
      class="pointer-events-none fixed bottom-5 left-1/2 z-[80] flex w-[min(420px,calc(100vw-32px))] -translate-x-1/2 flex-col items-center gap-2"
    >
      <div
        v-for="t in app.toasts"
        :key="t.id"
        :class="
          cx(
            'fade-in pointer-events-auto flex max-w-full items-start gap-2 rounded-card border bg-canvas px-3.5 py-2.5 text-[13px] text-ink shadow-soft',
            t.kind === 'ok' ? 'border-ok/30' : 'border-danger/30',
          )
        "
        role="status"
      >
        <span :class="cx('mt-0.5 shrink-0', t.kind === 'ok' ? 'text-ok' : 'text-danger')">
          <Icon :name="t.kind === 'ok' ? 'check' : 'alert'" :size="14" />
        </span>
        <span class="min-w-0 break-words leading-relaxed">{{ t.text }}</span>
        <button
          type="button"
          class="ml-1 shrink-0 rounded p-0.5 text-faint hover:bg-panel hover:text-ink"
          aria-label="关闭提示"
          @click="app.dismissToast(t.id)"
        >
          <Icon name="x" :size="13" />
        </button>
      </div>
    </div>
  </div>

  <!-- 全局确认 / 输入对话框 -->
  <DialogHost />
</template>
