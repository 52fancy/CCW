<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue"
import { app } from "./store"
import AppModal from "./AppModal.vue"
import Icon from "./Icon.vue"
import { BTN_DANGER, BTN_GHOST, BTN_PRIMARY, INPUT } from "./ui"
import { cx } from "./utils"

const inputValue = ref("")
const inputRef = ref<HTMLInputElement | null>(null)
const okRef = ref<HTMLButtonElement | null>(null)
const cancelRef = ref<HTMLButtonElement | null>(null)

const iconName = computed(() => {
  const d = app.dialog
  if (!d) return "check"
  return d.icon || (d.tone === "danger" ? "alert" : d.kind === "prompt" ? "edit" : "check")
})

watch(
  () => app.dialog?.id,
  async (id) => {
    const d = app.dialog
    if (!id || !d) return
    inputValue.value = d.value || ""
    await nextTick()
    if (d.kind === "prompt") {
      inputRef.value?.focus()
      inputRef.value?.select()
    } else if (d.tone === "danger") {
      // 危险操作默认聚焦「取消」，避免误按回车
      cancelRef.value?.focus()
    } else {
      okRef.value?.focus()
    }
  },
)

function ok() {
  const d = app.dialog
  if (!d) return
  if (d.kind === "prompt") {
    if (!inputValue.value.trim()) return
    app.resolveDialog(inputValue.value)
  } else {
    app.resolveDialog(true)
  }
}

function cancel() {
  app.dismissDialog()
}

// 回车确认（按钮 / 多行输入自己处理回车，不拦截）
function onKey(e: KeyboardEvent) {
  if (!app.dialog || e.key !== "Enter" || e.isComposing || e.defaultPrevented) return
  const target = e.target as HTMLElement | null
  if (target?.closest?.("button, a, textarea, [contenteditable='true']")) return
  e.preventDefault()
  e.stopPropagation()
  ok()
}

onMounted(() => window.addEventListener("keydown", onKey, true))
onBeforeUnmount(() => window.removeEventListener("keydown", onKey, true))
</script>

<template>
  <AppModal v-if="app.dialog" :title="app.dialog.title" narrow @close="cancel">
    <div class="flex items-start gap-3">
      <span
        :class="
          cx(
            'flex h-9 w-9 shrink-0 items-center justify-center rounded-card',
            app.dialog.tone === 'danger' ? 'bg-danger/10 text-danger' : 'bg-brand-soft text-brand',
          )
        "
      >
        <Icon :name="iconName" :size="17" />
      </span>
      <div :class="cx('min-w-0 flex-1', (app.dialog.message || app.dialog.note) && 'pt-0.5')">
        <p v-if="app.dialog.message" class="text-[13px] leading-relaxed text-ink">{{ app.dialog.message }}</p>
        <p
          v-if="app.dialog.note"
          :class="cx('text-[12px] leading-relaxed text-muted', app.dialog.message && 'mt-1')"
        >
          {{ app.dialog.note }}
        </p>
        <pre
          v-if="app.dialog.detail"
          class="dsh-scroll mt-2.5 max-h-[160px] overflow-auto whitespace-pre-wrap break-all rounded-card border border-line bg-panel px-3 py-2 font-mono text-[12px] leading-relaxed text-ink-2"
        >{{ app.dialog.detail }}</pre>
        <input
          v-if="app.dialog.kind === 'prompt'"
          ref="inputRef"
          v-model="inputValue"
          :class="cx(INPUT, (app.dialog.message || app.dialog.note) && 'mt-2.5')"
          :placeholder="app.dialog.placeholder || ''"
          spellcheck="false"
          autocomplete="off"
        />
      </div>
    </div>
    <template #footer>
      <button ref="cancelRef" type="button" :class="BTN_GHOST" @click="cancel">{{ app.dialog.cancelLabel || "取消" }}</button>
      <button
        ref="okRef"
        type="button"
        :class="app.dialog.tone === 'danger' ? BTN_DANGER : BTN_PRIMARY"
        :disabled="app.dialog.kind === 'prompt' && !inputValue.trim()"
        @click="ok"
      >
        {{ app.dialog.confirmLabel || "确定" }}
      </button>
    </template>
  </AppModal>
</template>
