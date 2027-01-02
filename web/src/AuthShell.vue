<script setup lang="ts">
import { app } from "./store"
import BrandMark from "./BrandMark.vue"
import Icon from "./Icon.vue"
import { cx } from "./utils"

defineProps<{
  subtitle: string
  busy: boolean
  buttonLabel: string
  busyLabel: string
  error?: string
}>()
const emit = defineEmits<{ submit: [] }>()
</script>

<template>
  <div class="relative flex h-full w-full items-center justify-center overflow-auto bg-panel px-4 py-8">
    <div
      class="pointer-events-none absolute inset-0 opacity-70"
      style="background: radial-gradient(720px 380px at 50% -8%, color-mix(in srgb, var(--c-brand) 14%, transparent), transparent 70%)"
    />
    <div class="absolute right-4 top-4 flex items-center gap-1 rounded-full border border-line bg-canvas p-1 shadow-soft">
      <button
        type="button"
        :class="cx('rounded-full p-1.5 transition-colors', app.ui.theme === 'light' ? 'bg-panel-strong text-ink' : 'text-muted hover:text-ink')"
        aria-label="浅色"
        title="浅色"
        @click="app.setTheme('light')"
      >
        <Icon name="sun" :size="15" />
      </button>
      <button
        type="button"
        :class="cx('rounded-full p-1.5 transition-colors', app.ui.theme === 'dark' ? 'bg-panel-strong text-ink' : 'text-muted hover:text-ink')"
        aria-label="深色"
        title="深色"
        @click="app.setTheme('dark')"
      >
        <Icon name="moon" :size="15" />
      </button>
    </div>

    <form class="fade-in relative w-full max-w-[400px] rounded-panel border border-line bg-canvas p-7 shadow-soft" @submit.prevent="emit('submit')">
      <div class="mb-6 flex flex-col items-center gap-3 text-center">
        <span class="flex h-12 w-12 items-center justify-center rounded-card bg-brand-soft text-brand">
          <BrandMark :size="30" />
        </span>
        <div>
          <h1 class="text-[20px] font-semibold tracking-tight text-ink">CCW</h1>
          <p class="mt-1 text-[13px] text-muted">{{ subtitle }}</p>
        </div>
      </div>

      <slot />

      <div v-if="error" class="mb-4 flex items-start gap-2 rounded-card border border-danger/25 bg-danger/8 px-3 py-2 text-[12.5px] text-danger">
        <Icon name="alert" :size="14" class="mt-0.5 shrink-0" />
        <span>{{ error }}</span>
      </div>

      <button
        type="submit"
        :disabled="busy"
        class="flex h-10 w-full items-center justify-center gap-2 rounded-card bg-brand text-[14px] font-medium text-white transition-colors hover:bg-brand-hover disabled:opacity-60"
      >
        <Icon v-if="busy" name="loader" :size="14" class="spin" />
        {{ busy ? busyLabel : buttonLabel }}
      </button>

      <p class="mt-5 text-center text-[12px] leading-relaxed text-faint"><slot name="footnote" /></p>
    </form>
  </div>
</template>
