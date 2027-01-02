<script setup lang="ts">
import { computed } from "vue"
import type { Entry } from "./types"
import type { ToolResultData } from "./blocks"
import Markdown from "./Markdown"
import ThinkingBlock from "./ThinkingBlock.vue"
import ToolCard from "./ToolCard.vue"
import Icon from "./Icon.vue"

const props = defineProps<{ entry: Entry; toolResults: Map<string, ToolResultData> }>()
const blocks = computed<any[]>(() => props.entry.payload?.blocks || [])
const toolUseCount = computed(() => blocks.value.filter((b) => b.type === "tool_use").length)
</script>

<template>
  <div class="fade-in flex gap-3">
    <div class="mt-1 hidden w-6 shrink-0 items-center justify-center sm:flex">
      <span class="flex h-6 w-6 items-center justify-center rounded-full border border-line bg-panel text-brand">
        <Icon name="sparkles" :size="13" />
      </span>
    </div>
    <div class="min-w-0 flex-1">
      <template v-for="(b, i) in blocks" :key="b.id || i">
        <ThinkingBlock v-if="b.type === 'thinking'" :text="b.thinking || ''" />
        <Markdown v-else-if="b.type === 'text'" :text="b.text || ''" />
        <ToolCard v-else-if="b.type === 'tool_use'" :name="b.name" :input="b.input" :result="toolResults.get(b.id)" />
      </template>
      <div v-if="toolUseCount > 0" class="h-0.5" />
    </div>
  </div>
</template>
