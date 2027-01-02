<script setup lang="ts">
import { computed, ref } from "vue"
import type { Permission } from "./types"
import CodeBlock from "./CodeBlock.vue"
import Icon from "./Icon.vue"
import { cx, toolSummary } from "./utils"

const props = defineProps<{ perm: Permission }>()
const emit = defineEmits<{ reply: [behavior: "allow" | "deny", updatedPermissions?: any] }>()

const input = computed<any>(() => props.perm.input || {})
const summary = computed(() => toolSummary(props.perm.toolName, input.value))
const alwaysRule = computed(() => {
  const sug = props.perm.suggestions
  if (Array.isArray(sug)) {
    const add = sug.find((s: any) => s && s.type === "addRules")
    if (add) return add
  }
  return null
})
const showJson = ref(false)
</script>

<template>
  <div class="fade-in rounded-[16px] border border-warn/40 bg-canvas p-3 shadow-soft">
    <div class="flex items-start gap-2.5">
      <span class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-brand-soft text-brand">
        <Icon name="shield" :size="15" />
      </span>
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-2">
          <span class="chat-secondary font-medium text-ink">请求执行工具</span>
          <span class="rounded-md bg-panel px-1.5 py-0.5 font-mono text-[11.5px] text-ink-2">{{ perm.toolName }}</span>
          <span v-if="perm.agentId" class="rounded-md bg-panel px-1.5 py-0.5 text-[11px] text-muted">子代理</span>
        </div>
        <div v-if="perm.description" class="chat-secondary mt-1 text-muted">{{ perm.description }}</div>
        <div
          v-if="summary"
          :class="cx('chat-tertiary mt-1.5 truncate rounded-lg border border-line bg-panel px-2 py-1 font-mono', perm.toolName === 'Bash' ? 'text-cmd-ink' : 'text-ink-2')"
        >
          {{ perm.toolName === "Bash" ? `$ ${summary}` : summary }}
        </div>
        <button type="button" class="chat-caption mt-1 text-faint hover:text-ink" @click="showJson = !showJson">
          {{ showJson ? "收起参数" : "查看完整参数" }}
        </button>
        <div v-if="showJson" class="mt-1">
          <CodeBlock :code="JSON.stringify(input, null, 2)" lang="json" :max-height="180" />
        </div>
      </div>
      <div class="flex shrink-0 flex-col gap-1.5 sm:flex-row sm:items-center">
        <button
          type="button"
          class="chat-secondary rounded-[10px] border border-line-strong bg-canvas px-3 py-1.5 text-ink-2 transition hover:bg-panel-strong"
          @click="emit('reply', 'deny')"
        >
          拒绝
        </button>
        <button
          v-if="alwaysRule"
          type="button"
          class="chat-secondary rounded-[10px] border border-brand/40 bg-brand-soft px-3 py-1.5 text-brand transition hover:bg-brand/10"
          title="把这条规则写入会话权限，之后同类调用不再询问"
          @click="emit('reply', 'allow', [alwaysRule])"
        >
          始终允许
        </button>
        <button
          type="button"
          class="chat-secondary rounded-[10px] bg-brand px-3.5 py-1.5 font-medium text-white transition hover:bg-brand-hover"
          @click="emit('reply', 'allow')"
        >
          允许
        </button>
      </div>
    </div>
  </div>
</template>
