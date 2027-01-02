<script setup lang="ts">
import { ref } from "vue"
import Icon from "./Icon.vue"
import { cx } from "./utils"

const props = withDefaults(defineProps<{ title: string; count?: number; defaultOpen?: boolean }>(), { defaultOpen: true })
const open = ref(props.defaultOpen)
</script>

<template>
  <div class="border-b border-line last:border-b-0">
    <div class="flex items-center gap-1.5 px-3 py-2">
      <button type="button" class="flex min-w-0 flex-1 items-center gap-1.5 text-left" @click="open = !open">
        <span class="flex text-faint">
          <Icon name="chevron-down" :size="13" :class="cx('transition-transform', !open && '-rotate-90')" />
        </span>
        <span class="text-[12px] font-semibold uppercase tracking-wide text-muted">{{ title }}</span>
        <span v-if="typeof count === 'number'" class="rounded-full bg-canvas px-1.5 py-0.5 text-[10.5px] text-muted">
          {{ count }}
        </span>
      </button>
      <slot name="right" />
    </div>
    <div v-if="open" class="px-2.5 pb-3">
      <slot />
    </div>
  </div>
</template>
