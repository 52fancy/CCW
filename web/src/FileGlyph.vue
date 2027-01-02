<script setup lang="ts">
import { computed } from "vue"
import Icon from "./Icon.vue"

const props = defineProps<{ name: string; isDir: boolean; open?: boolean }>()
const isImage = computed(() => /\.(png|jpe?g|gif|webp|bmp|ico|svg)$/i.test(props.name))
const iconName = computed(() => {
  if (props.isDir) return props.open ? "folder-open" : "folder"
  return isImage.value ? "image" : "file"
})
const cls = computed(() => {
  if (props.isDir) return props.open ? "shrink-0 text-brand" : "shrink-0 text-muted"
  return isImage.value ? "shrink-0 text-lane-1" : "shrink-0 text-muted"
})
</script>

<template>
  <Icon :name="iconName" :size="15" :class="cls" />
</template>
