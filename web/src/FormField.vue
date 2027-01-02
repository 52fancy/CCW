<script setup lang="ts">
defineProps<{ label: string; hint?: string }>()
</script>

<template>
  <label class="mb-3.5 block">
    <span class="mb-1.5 block text-[12.5px] font-medium text-ink-2">{{ label }}</span>
    <slot />
    <span v-if="hint" class="mt-1 block text-[11.5px] leading-relaxed text-faint">{{ hint }}</span>
  </label>
</template>
