<template>
  <svg :width="size" :height="size" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
    <!-- Popcorn puffs -->
    <circle cx="7" cy="6" r="2.5" fill="currentColor"/>
    <circle cx="12" cy="4.5" r="2.5" fill="currentColor"/>
    <circle cx="17" cy="6" r="2.5" fill="currentColor"/>
    <!-- Box -->
    <path d="M5.5 10h13l-1.5 10h-10L5.5 10z" fill="currentColor" opacity="0.25"/>
    <path d="M5.5 10h13l-1.5 10h-10L5.5 10z" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/>
    <!-- Stripe -->
    <path d="M12 10v10" stroke="currentColor" stroke-width="1.5" opacity="0.5"/>
  </svg>
</template>

<script setup>
defineProps({ size: { type: Number, default: 16 } })
</script>
