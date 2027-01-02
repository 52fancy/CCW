<script setup lang="ts">
import { computed, ref } from "vue"
import CodeBlock from "./CodeBlock.vue"
import DiffView from "./DiffView.vue"
import Icon from "./Icon.vue"
import { toolIconName, type ToolResultData } from "./blocks"
import { lineDiff } from "./diff"
import { cx, toolSummary } from "./utils"

const props = defineProps<{ name: string; input: any; result?: ToolResultData }>()
const open = ref(false)
const summary = computed(() => toolSummary(props.name, props.input))
const running = computed(() => !props.result)
const isError = computed(() => !!props.result?.isError)
const iconName = computed(() => toolIconName(props.name))

const editDiffs = computed(() => {
  const input = props.input
  if (props.name !== "Edit" && props.name !== "MultiEdit") return []
  if (Array.isArray(input?.edits)) {
    return input.edits.map((e: any) => lineDiff(String(e.old_string ?? ""), String(e.new_string ?? "")))
  }
  return [lineDiff(String(input?.old_string ?? ""), String(input?.new_string ?? ""))]
})
</script>

<template>
  <div :class="cx('my-1.5 overflow-hidden rounded-[12px] border bg-panel/60', isError ? 'border-danger/40' : 'border-line')">
    <button type="button" class="flex w-full items-center gap-2 px-3 py-2 text-left transition hover:bg-black/[0.02]" @click="open = !open">
      <span :class="cx('shrink-0', isError ? 'text-danger' : 'text-muted')"><Icon :name="iconName" :size="14" /></span>
      <span class="chat-secondary shrink-0 font-medium text-ink">{{ name }}</span>
      <span :class="cx('chat-tertiary min-w-0 flex-1 truncate font-mono', name === 'Bash' ? 'text-cmd-ink' : 'text-muted')">
        {{ name === "Bash" ? `$ ${summary}` : summary }}
      </span>
      <span class="shrink-0">
        <Icon v-if="running" name="loader" :size="13" class="spin text-brand" />
        <Icon v-else-if="isError" name="alert" :size="13" class="text-danger" />
        <Icon v-else name="check" :size="13" class="text-ok" />
      </span>
      <span class="shrink-0 text-faint"><Icon :name="open ? 'chevron-down' : 'chevron-right'" :size="14" /></span>
    </button>
    <div v-if="open" class="space-y-2 border-t border-line px-3 py-2.5">
      <template v-if="name === 'Bash'">
        <div v-if="input?.description" class="chat-secondary text-muted">{{ String(input.description) }}</div>
        <CodeBlock :code="`$ ${String(input?.command ?? '')}`" lang="shell" tone="cmd" />
      </template>
      <template v-else-if="name === 'Edit' || name === 'MultiEdit'">
        <div class="chat-caption font-mono text-muted">{{ String(input?.file_path || "") }}</div>
        <DiffView v-for="(d, i) in editDiffs" :key="i" :lines="d" />
      </template>
      <template v-else-if="name === 'Write'">
        <div class="chat-caption font-mono text-muted">{{ String(input?.file_path || "") }}</div>
        <CodeBlock :code="String(input?.content ?? '')" :max-height="300" />
      </template>
      <template v-else>
        <CodeBlock :code="JSON.stringify(input ?? {}, null, 2)" lang="json" :max-height="260" />
      </template>
      <div v-if="result">
        <CodeBlock
          v-if="result.content"
          :code="result.content"
          :lang="isError ? 'error' : 'output'"
          :tone="name === 'Bash' && !isError ? 'cmd' : 'code'"
          :max-height="320"
        />
        <div v-else class="chat-caption text-faint">（无输出）</div>
      </div>
    </div>
  </div>
</template>
