<template>
  <div class="min-h-screen" style="background: var(--bg); color: var(--text)">
    <RouterView v-slot="{ Component }">
      <keep-alive include="MovieList">
        <component :is="Component" />
      </keep-alive>
    </RouterView>
  </div>
</template>

<script setup>
import { useTheme } from './composables/useTheme'
useTheme() // initializes and applies theme from localStorage on startup
</script>
