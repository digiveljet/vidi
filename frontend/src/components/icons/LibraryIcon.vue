<template>
  <svg :width="size" :height="size" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
    <rect x="4" y="4" width="4" height="16" rx="1" fill="currentColor" opacity="0.3"/>
    <rect x="4" y="4" width="4" height="16" rx="1" stroke="currentColor" stroke-width="1.5"/>
    <rect x="10" y="4" width="4" height="16" rx="1" stroke="currentColor" stroke-width="1.5"/>
    <path d="M16.5 5.5l3-1 3.5 13-3 1-3.5-13z" fill="currentColor" opacity="0.25"/>
    <path d="M16.5 5.5l3-1 3.5 13-3 1-3.5-13z" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/>
  </svg>
</template>

<script setup>
defineProps({ size: { type: Number, default: 16 } })
</script>
