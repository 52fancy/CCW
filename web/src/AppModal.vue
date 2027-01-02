<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue"
import Icon from "./Icon.vue"
import { cx } from "./utils"

defineProps<{ title: string; wide?: boolean; narrow?: boolean }>()
const emit = defineEmits<{ close: [] }>()

const panelRef = ref<HTMLDivElement | null>(null)
let restoreFocus: HTMLElement | null = null

// 捕获阶段处理 Esc：先于页面的全局快捷键（如对话中断），且不向下方传播
function onKey(e: KeyboardEvent) {
  if (e.key !== "Escape" || e.isComposing || e.defaultPrevented) return
  // 下拉菜单展开时，Esc 先交给菜单自己关闭
  if (document.querySelector('[role="listbox"]')) return
  e.preventDefault()
  e.stopPropagation()
  emit("close")
}

onMounted(() => {
  restoreFocus = document.activeElement as HTMLElement | null
  window.addEventListener("keydown", onKey, true)
  panelRef.value?.focus()
})
onBeforeUnmount(() => {
  window.removeEventListener("keydown", onKey, true)
  if (restoreFocus && restoreFocus.isConnected) restoreFocus.focus()
})
</script>

<template>
  <Teleport to="body">
    <div
      class="modal-overlay fixed inset-0 z-[60] flex items-center justify-center bg-black/40 p-4 backdrop-blur-[2px]"
      @mousedown.self="emit('close')"
    >
      <div
        ref="panelRef"
        role="dialog"
        aria-modal="true"
        :aria-label="title"
        tabindex="-1"
        :class="
          cx(
            'modal-card flex max-h-[88vh] w-full flex-col overflow-hidden rounded-panel border border-line bg-canvas shadow-soft outline-none',
            wide ? 'max-w-[680px]' : narrow ? 'max-w-[420px]' : 'max-w-[520px]',
          )
        "
      >
        <div class="flex h-12 shrink-0 items-center gap-2 border-b border-line px-4">
          <div class="min-w-0 flex-1 truncate text-[14px] font-semibold text-ink">{{ title }}</div>
          <button
            type="button"
            class="rounded-md p-1.5 text-muted transition-colors hover:bg-panel hover:text-ink"
            aria-label="关闭"
            @click="emit('close')"
          >
            <Icon name="x" :size="15" />
          </button>
        </div>
        <div class="dsh-scroll min-h-0 flex-1 overflow-auto px-4 py-4"><slot /></div>
        <div v-if="$slots.footer" class="flex shrink-0 items-center justify-end gap-2 border-t border-line px-4 py-3"><slot name="footer" /></div>
      </div>
    </div>
  </Teleport>
</template>
