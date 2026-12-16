<template>
  <svg :width="size" :height="size" viewBox="0 0 24 24" fill="currentColor" xmlns="http://www.w3.org/2000/svg" aria-label="Letterboxd">
    <circle cx="4.6" cy="12" r="4.1" />
    <circle cx="12" cy="12" r="4.1" opacity=".72" />
    <circle cx="19.4" cy="12" r="4.1" opacity=".45" />
  </svg>
</template>
<script setup>
defineProps({ size: { default: 14 } })
</script>
