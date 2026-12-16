<template>
  <svg :width="size" :height="size" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" style="display: inline-block; vertical-align: -0.1em">
    <path d="M12 2.8l2.75 5.6 6.15.9-4.45 4.33 1.05 6.12L12 16.87l-5.5 2.89 1.05-6.12L3.1 9.3l6.15-.9z"/>
  </svg>
</template>

<script setup>
defineProps({ size: { type: Number, default: 10 } })
</script>
