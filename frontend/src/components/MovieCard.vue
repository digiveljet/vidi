<template>
  <article class="movie-card group" :class="{ 'is-compact': compact }">
    <div class="poster-frame">
      <router-link :to="detailPath" class="poster-link" :aria-label="`Open ${item.title}`">
        <img v-if="posterSrc && !posterFailed" :src="posterSrc" :alt="item.title" loading="lazy" @error="posterFailed = true" />
        <div v-else class="w-full h-full flex items-center justify-center"><span class="text-4xl font-semibold opacity-30">{{ item.title?.charAt(0) }}</span></div>
        <div class="poster-shade" aria-hidden="true"></div>
        <div v-if="!compact" class="badge-row"><span v-if="isUpcoming" class="card-badge is-accent">Coming</span><span class="card-badge">{{ item.type === 'series' ? 'TV' : 'Movie' }}</span><span v-if="item.watch_next" class="card-badge is-accent">Watch next</span></div>
        <div class="status-row"><span v-if="isWatched" class="status-chip is-watched">Watched</span><span v-else></span><span v-if="item.personal_rating" class="status-chip is-rating"><StarIcon :size="9" /> {{ item.personal_rating }}</span></div>
      </router-link>
      <div class="quick-actions">
        <button type="button" class="quick-action" :class="{ active: item.status === 'watched' }" @click.stop="toggleWatched" :aria-label="item.status === 'watched' ? 'Mark unwatched' : 'Mark watched'" :title="item.status === 'watched' ? 'Mark unwatched' : 'Mark watched'"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3"><polyline points="20 6 9 17 4 12"/></svg></button>
        <button type="button" class="quick-action" :class="{ active: item.watch_next }" @click.stop="toggleWatchNext" :aria-label="item.watch_next ? 'Remove from watch next' : 'Add to watch next'" :title="item.watch_next ? 'Remove from watch next' : 'Add to watch next'"><svg width="15" height="15" viewBox="0 0 24 24" fill="currentColor"><path d="M5 3h14a1 1 0 0 1 1 1v17l-7-4-7 4V4a1 1 0 0 1 1-1z"/></svg></button>
      </div>
    </div>
    <router-link :to="detailPath" class="movie-copy-link">
      <div class="movie-title">{{ item.title }}</div>
      <div class="movie-meta">{{ item.year }}{{ item.type === 'series' ? ' · TV series' : '' }}</div>
      <div v-if="hasScores && !compact" class="score-row">
        <span v-if="item.imdb_rating && item.imdb_rating !== 'N/A'"><ImdbLogo :size="12" />{{ item.imdb_rating }}</span>
        <span v-if="item.rt_score && item.rt_score !== 'N/A'"><RtLogo :size="12" />{{ item.rt_score }}</span>
        <span v-if="item.metascore && item.metascore !== 'N/A'"><McLogo :size="12" />{{ item.metascore }}</span>
      </div>
    </router-link>
  </article>
</template>

<script setup>
import { computed, ref } from 'vue'

import ImdbLogo from './icons/ImdbLogo.vue'
import RtLogo from './icons/RtLogo.vue'
import McLogo from './icons/McLogo.vue'
import StarIcon from './icons/StarIcon.vue'

const props = defineProps({ item: { type: Object, required: true }, compact: { type: Boolean, default: false } })
const emit = defineEmits(['updated', 'error'])
const posterFailed = ref(false)
const detailPath = computed(() => '/movie/' + (props.item.slug || props.item.id))

const posterSrc = computed(() => {
  const sm = props.item.poster_sm
  const lg = props.item.poster
  if (sm && sm !== 'N/A') return sm
  if (lg && lg !== 'N/A') return lg
  return null
})

const isUpcoming = computed(() => {
  if (!props.item.release_date) return false
  return new Date(props.item.release_date) > new Date()
})

const hasScores = computed(() =>
  (props.item.imdb_rating && props.item.imdb_rating !== 'N/A') ||
  (props.item.rt_score && props.item.rt_score !== 'N/A') ||
  (props.item.metascore && props.item.metascore !== 'N/A')
)

const isWatched = computed(() => props.item.status === 'watched')

async function toggleWatchNext() {
  const val = props.item.watch_next ? 0 : 1
  const previous = props.item.watch_next
  props.item.watch_next = val
  try {
    const response = await fetch(`/api/items/${props.item.id}`, {
      method: 'PATCH', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ watch_next: val }),
    })
    if (!response.ok) throw new Error('Could not update Watch next.')
    emit('updated', props.item)
  } catch (error) {
    props.item.watch_next = previous
    emit('error', error?.message || 'Could not update Watch next. Try again.', 'error')
  }
}

async function toggleWatched() {
  const newStatus = props.item.status === 'watched' ? 'want_to_watch' : 'watched'
  const previous = props.item.status
  props.item.status = newStatus
  try {
    const response = await fetch(`/api/items/${props.item.id}`, {
      method: 'PATCH', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ status: newStatus }),
    })
    if (!response.ok) throw new Error('Could not update watched status.')
    emit('updated', props.item)
  } catch (error) {
    props.item.status = previous
    emit('error', error?.message || 'Could not update this title. Try again.', 'error')
  }
}
</script>
