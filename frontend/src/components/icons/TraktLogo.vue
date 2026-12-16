<template>
  <svg :width="size" :height="size" viewBox="0 0 24 24" fill="none" stroke="currentColor" xmlns="http://www.w3.org/2000/svg" aria-label="Trakt">
    <circle cx="12" cy="12" r="10.25" stroke-width="2.5" />
    <path d="m6.6 11.2 4.2 4.2 7.4-7.4" stroke-width="2.6" stroke-linecap="square" />
  </svg>
</template>
<script setup>
defineProps({ size: { default: 14 } })
</script>
