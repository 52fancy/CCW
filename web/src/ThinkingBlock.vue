<script setup lang="ts">
import { ref } from "vue"
import Icon from "./Icon.vue"

withDefaults(defineProps<{ text: string; live?: boolean }>(), { live: false })
const open = ref(false)
</script>

<template>
  <div v-if="text" class="my-1.5">
    <button type="button" class="flex items-center gap-1.5 rounded-md py-0.5 text-muted transition hover:text-ink" @click="open = !open">
      <Icon name="sparkles" :size="13" class="text-brand" />
      <span class="chat-secondary">{{ live ? "正在思考…" : "思考过程" }}</span>
      <Icon :name="open ? 'chevron-down' : 'chevron-right'" :size="13" />
    </button>
    <div v-if="open" class="chat-reading mt-1 border-l-2 border-line pl-3 whitespace-pre-wrap text-muted">{{ text }}</div>
  </div>
</template>
