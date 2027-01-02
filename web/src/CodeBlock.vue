<script setup lang="ts">
import { ref } from "vue"
import Icon from "./Icon.vue"
import { copyText, cx } from "./utils"

const props = withDefaults(
  defineProps<{
    code: string
    lang?: string
    tone?: "code" | "cmd"
    maxHeight?: number
  }>(),
  { tone: "code", maxHeight: 0 },
)

const ok = ref(false)
function copy(e: MouseEvent) {
  e.stopPropagation()
  void copyText(props.code).then((done) => {
    ok.value = done
    setTimeout(() => (ok.value = false), 1500)
  })
}
</script>

<template>
  <div :class="cx('overflow-hidden rounded-[10px] border border-line', tone === 'cmd' ? 'cmd-block' : 'code-block')">
    <div :class="cx('flex items-center justify-between px-3 py-1', tone === 'cmd' ? 'border-b border-white/5 text-cmd-dim' : 'code-banner border-b border-line text-muted')">
      <span class="chat-caption font-mono">{{ lang || (tone === "cmd" ? "shell" : "text") }}</span>
      <button
        type="button"
        :class="cx('inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 text-muted transition hover:bg-black/5 hover:text-ink', tone === 'cmd' ? 'text-cmd-dim hover:bg-white/10 hover:text-cmd-ink' : '')"
        title="复制"
        @click="copy"
      >
        <Icon :name="ok ? 'check' : 'copy'" :size="13" />
      </button>
    </div>
    <pre
      :class="cx('code-scroll chat-code m-0 overflow-auto px-3 py-2.5 whitespace-pre', tone === 'cmd' ? 'text-cmd-ink' : 'text-code-ink')"
      :style="maxHeight ? { maxHeight: maxHeight + 'px' } : undefined"
    ><code>{{ code }}</code></pre>
  </div>
</template>
