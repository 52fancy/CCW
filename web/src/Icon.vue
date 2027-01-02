<script setup lang="ts">
import { computed } from "vue"
import { ICONS } from "./icons"

const props = defineProps<{ name: string; size?: number }>()
const px = computed(() => props.size ?? ICONS[props.name]?.size ?? 16)
const markup = computed(() => ICONS[props.name]?.d ?? "")
</script>

<template>
  <svg
    :width="px"
    :height="px"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.6"
    stroke-linecap="round"
    stroke-linejoin="round"
    v-html="markup"
  />
</template>
