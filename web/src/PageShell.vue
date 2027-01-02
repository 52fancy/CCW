<script setup lang="ts">
import { app } from "./store"
import Icon from "./Icon.vue"

defineProps<{ icon: string; title: string; subtitle?: string }>()
</script>

<template>
  <div class="flex h-full min-w-0 flex-1 flex-col bg-canvas">
    <div class="flex h-14 shrink-0 items-center gap-2 border-b border-line px-3 sm:px-4">
      <button
        type="button"
        class="rounded-md p-1.5 text-muted transition-colors hover:bg-panel hover:text-ink"
        aria-label="返回对话"
        title="返回对话"
        @click="app.setUI({ feature: null })"
      >
        <Icon name="arrow-left" :size="16" />
      </button>
      <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-card bg-brand-soft text-brand">
        <Icon :name="icon" :size="17" />
      </span>
      <div class="min-w-0 flex-1">
        <div class="truncate text-[15px] font-semibold text-ink">{{ title }}</div>
        <div v-if="subtitle" class="truncate text-[11.5px] text-muted">{{ subtitle }}</div>
      </div>
      <div class="flex shrink-0 items-center gap-2"><slot name="actions" /></div>
    </div>
    <div class="dsh-scroll min-h-0 flex-1 overflow-auto">
      <div class="mx-auto w-full max-w-[1100px] px-4 py-5 sm:px-6"><slot /></div>
    </div>
  </div>
</template>
