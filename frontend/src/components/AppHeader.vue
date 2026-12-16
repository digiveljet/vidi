<template>
  <header class="app-header">
    <div class="header-inner">
      <router-link to="/" class="brand-link">
        <VidiLogo :width="23" :height="27" aria-hidden="true" />
        <span class="brand-name">Vidi</span>
      </router-link>

      <nav class="header-nav" aria-label="Main navigation">
        <router-link to="/" class="header-nav-link" :class="{ active: active === 'library' }" :aria-current="active === 'library' ? 'page' : undefined">
          Library
        </router-link>
        <router-link to="/discover" class="header-nav-link" :class="{ active: active === 'discover' }" :aria-current="active === 'discover' ? 'page' : undefined">
          Discover
        </router-link>
      </nav>

      <div class="header-tools">
        <form class="header-search" role="search" @submit.prevent="$emit('search-submit')">
          <svg fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" aria-hidden="true"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/></svg>
          <input :value="modelValue" @input="onSearchInput" placeholder="Search library…" aria-label="Search library" />
        </form>
        <router-link to="/discover" class="icon-button mobile-only" :class="{ active: active === 'discover' }" aria-label="Discover">
          <CompassIcon :size="17" />
        </router-link>
        <button type="button" class="icon-button mobile-only" :class="{ active: searchOpen }" @click="toggleMobileSearch" :aria-label="searchOpen ? 'Close search' : 'Open search'" :aria-expanded="searchOpen">
          <svg v-if="!searchOpen" width="17" height="17" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/></svg>
          <svg v-else width="17" height="17" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M18 6L6 18M6 6l12 12"/></svg>
        </button>
        <NotificationCenter />
        <button type="button" class="icon-button" @click="showSettings = true" aria-label="Settings">
          <svg width="17" height="17" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/></svg>
        </button>
      </div>
    </div>

    <div v-if="searchOpen" class="mobile-search-row">
      <form class="header-search" role="search" @submit.prevent="$emit('search-submit')">
        <svg fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" aria-hidden="true"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/></svg>
        <input ref="mobileSearchRef" :value="modelValue" @input="onSearchInput" placeholder="Search titles, directors, actors…" aria-label="Search library" />
      </form>
    </div>

    <SettingsModal :open="showSettings" @close="showSettings = false" />
  </header>
</template>

<script setup>
import { ref, nextTick } from 'vue'
import VidiLogo from './icons/VidiLogo.vue'
import CompassIcon from './icons/CompassIcon.vue'
import NotificationCenter from './NotificationCenter.vue'
import SettingsModal from './SettingsModal.vue'

const props = defineProps({
  active: { type: String, required: true },
  modelValue: { type: String, default: '' },
})
const emit = defineEmits(['update:modelValue', 'search-input', 'search-submit'])
const showSettings = ref(false)
const searchOpen = ref(false)
const mobileSearchRef = ref(null)

function onSearchInput(event) {
  emit('update:modelValue', event.target.value)
  emit('search-input')
}
function toggleMobileSearch() {
  searchOpen.value = !searchOpen.value
  if (searchOpen.value) nextTick(() => mobileSearchRef.value?.focus())
}
</script>
