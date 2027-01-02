<script setup lang="ts">
withDefaults(defineProps<{ size?: number }>(), { size: 26 })
</script>

<template>
  <svg :width="size" :height="size" viewBox="0 0 32 32" fill="none" aria-hidden="true">
    <rect x="1" y="1" width="30" height="30" rx="9" fill="currentColor" opacity="0.14" />
    <path d="M9 22.5 15.2 9h1.9L23.2 22.5h-2.6l-1.3-3.1h-5.5l-1.3 3.1H9Zm4.6-5.2h4.4l-2.2-5.2-2.2 5.2Z" fill="currentColor" />
  </svg>
</template>
