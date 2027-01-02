<script setup lang="ts">
import { computed } from "vue"
import type { AttachmentMeta, Entry } from "./types"
import { fmtBytes } from "./utils"
import Icon from "./Icon.vue"

const props = defineProps<{ entry: Entry }>()
const payload = computed<any>(() => props.entry.payload || {})
const attachments = computed<AttachmentMeta[]>(() => payload.value.attachments || [])
</script>

<template>
  <div class="fade-in flex justify-end">
    <div class="max-w-[86%] rounded-[18px] rounded-br-[6px] bg-bubble px-4 py-2.5 text-ink">
      <div v-if="attachments.length > 0" class="mb-2 flex flex-wrap justify-end gap-1.5">
        <a
          v-for="attachment in attachments"
          :key="attachment.id"
          :href="`/api/attachments/${attachment.id}`"
          target="_blank"
          rel="noreferrer"
          class="flex max-w-[220px] items-center gap-1.5 rounded-lg border border-line bg-canvas/70 px-2 py-1 text-[12px] text-ink-2 hover:border-brand"
          :title="attachment.name"
        >
          <Icon name="file" :size="13" />
          <span class="truncate">{{ attachment.name }}</span>
          <span class="shrink-0 text-faint">{{ fmtBytes(attachment.size) }}</span>
        </a>
      </div>
      <div v-if="payload.text" class="chat-text whitespace-pre-wrap break-words [overflow-wrap:anywhere]">{{ payload.text }}</div>
    </div>
  </div>
</template>
