<template>
  <div class="detail-page min-h-screen bg-theme">
    <header class="detail-bar">
      <div class="detail-bar-inner">
        <button type="button" @click="$router.back()" class="detail-back">
          <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7"/></svg>
          Back
        </button>
        <router-link to="/" class="brand-link" aria-label="Vidi library">
          <VidiLogo :width="21" :height="25" aria-hidden="true" />
          <span class="brand-name">Vidi</span>
        </router-link>
      </div>
    </header>

    <main class="detail-frame">
      <div v-if="loading" class="detail-state">
        <svg class="animate-spin w-5 h-5" fill="none" viewBox="0 0 24 24" aria-hidden="true"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/></svg>
        Loading…
      </div>
      <div v-else-if="!person" class="detail-state">{{ error || 'Person not found.' }}</div>

      <template v-else>
        <section class="person-head">
          <div class="person-photo">
            <img v-if="person.profile" :src="person.profile" :alt="person.name" />
            <span v-else aria-hidden="true">{{ initials }}</span>
          </div>
          <div class="person-intro">
            <p v-if="person.known_for" class="person-kicker">{{ knownForLabel }}</p>
            <h1 class="detail-title">{{ person.name }}</h1>
            <p v-if="lifeLine" class="detail-meta">{{ lifeLine }}</p>
            <div class="person-stats">
              <span><strong>{{ libraryCredits.length }}</strong> in your library</span>
              <span v-if="seenCount"><strong>{{ seenCount }}</strong> watched</span>
              <a v-if="person.imdb_id" :href="`https://www.imdb.com/name/${person.imdb_id}/`" target="_blank" rel="noopener" class="person-imdb"><ImdbLogo :size="14" /> IMDb</a>
            </div>
            <div v-if="person.biography" class="person-bio">
              <p :class="{ 'is-clamped': !bioOpen }">{{ person.biography }}</p>
              <button v-if="person.biography.length > 420" type="button" class="text-action" @click="bioOpen = !bioOpen">{{ bioOpen ? 'Less' : 'More' }}</button>
            </div>
          </div>
        </section>

        <section v-if="libraryCredits.length" class="detail-section person-section">
          <div class="detail-section-head"><h2>In your library</h2><span class="page-count">{{ libraryCredits.length }}</span></div>
          <div class="person-grid">
            <article v-for="c in libraryCredits" :key="c.media_type + c.tmdb_id" class="discover-card" role="link" tabindex="0" :aria-label="c.title" @click="openCredit(c)" @keydown.enter="openCredit(c)">
              <div class="discover-poster">
                <img v-if="c.poster" :src="c.poster" :alt="c.title" loading="lazy" /><div v-else class="person-poster-fallback">{{ c.title?.charAt(0) }}</div>
                <span v-if="c.status === 'watched'" class="poster-label library">Watched</span>
                <span v-if="c.personal_rating" class="poster-label rating"><StarIcon :size="9" /> {{ c.personal_rating }}</span>
              </div>
              <div class="movie-title">{{ c.title }}</div><div class="movie-meta">{{ creditMeta(c) }}</div>
            </article>
          </div>
        </section>

        <section v-if="groups.length" class="detail-section person-section">
          <div class="detail-section-head">
            <h2>Filmography</h2>
            <div v-if="groups.length > 1" class="person-tabs" role="tablist" aria-label="Filmography">
              <button v-for="g in groups" :key="g.id" type="button" role="tab" class="genre-button" :class="{ active: activeGroup === g.id }" :aria-selected="activeGroup === g.id" @click="activeGroup = g.id">{{ g.label }} <span class="person-tab-count">{{ g.items.length }}</span></button>
            </div>
          </div>
          <div class="person-grid">
            <article v-for="c in visibleCredits" :key="c.media_type + c.tmdb_id" class="discover-card" role="button" tabindex="0" :aria-label="`Preview ${c.title}`" @click="openCredit(c)" @keydown.enter="openCredit(c)">
              <div class="discover-poster">
                <img v-if="c.poster" :src="c.poster" :alt="c.title" loading="lazy" /><div v-else class="person-poster-fallback">{{ c.title?.charAt(0) }}</div>
                <span v-if="c.in_library" class="poster-label library">In library</span>
                <span v-if="c.media_type === 'tv'" class="poster-label type">TV</span>
                <span v-if="c.rating > 0 && c.vote_count >= 20" class="poster-label rating" title="TMDB rating"><StarIcon :size="9" /> {{ c.rating.toFixed(1) }}</span>
              </div>
              <div class="movie-title">{{ c.title }}</div><div class="movie-meta">{{ creditMeta(c) }}</div>
            </article>
          </div>
          <button v-if="visibleCount < activeItems.length" type="button" class="secondary-action person-more" @click="visibleCount += 48">Show more ({{ activeItems.length - visibleCount }})</button>
        </section>
      </template>
    </main>

    <TitlePreview :item="preview" @close="preview = null" @library-changed="markAdded" />
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import VidiLogo from '../components/icons/VidiLogo.vue'
import ImdbLogo from '../components/icons/ImdbLogo.vue'
import StarIcon from '../components/icons/StarIcon.vue'
import TitlePreview from '../components/TitlePreview.vue'
import { creditGroups } from '../lib/people.js'

const route = useRoute()
const router = useRouter()
const person = ref(null)
const loading = ref(true)
const error = ref('')
const bioOpen = ref(false)
const activeGroup = ref('')
const visibleCount = ref(48)
const preview = ref(null)

const initials = computed(() => (person.value?.name || '').split(/\s+/).map(w => w[0]).slice(0, 2).join(''))
const knownForLabel = computed(() => ({ Directing: 'Director', Acting: 'Actor', Writing: 'Writer', Production: 'Producer' })[person.value?.known_for] || person.value?.known_for)
const lifeLine = computed(() => {
  const p = person.value
  if (!p) return ''
  const born = p.birthday ? p.birthday.slice(0, 4) : ''
  const parts = []
  if (born && p.deathday) parts.push(`${born}–${p.deathday.slice(0, 4)}`)
  else if (born) parts.push(`Born ${born}`)
  if (p.place_of_birth) parts.push(p.place_of_birth)
  return parts.join(' · ')
})
const libraryCredits = computed(() => (person.value?.credits || []).filter(c => c.in_library))
const seenCount = computed(() => libraryCredits.value.filter(c => c.status === 'watched').length)
const groups = computed(() => creditGroups(person.value?.credits || [], person.value?.known_for))
const activeItems = computed(() => groups.value.find(g => g.id === activeGroup.value)?.items || [])
const visibleCredits = computed(() => activeItems.value.slice(0, visibleCount.value))
watch(activeGroup, () => { visibleCount.value = 48 })

function creditMeta(c) {
  const bits = [c.year || 'Announced']
  if (activeGroup.value === 'acted' && c.character) bits.push(c.character)
  else if (c.jobs?.length && !c.acted) bits.push(c.jobs.join(', '))
  return bits.join(' · ')
}

function openCredit(c) {
  if (c.in_library && c.library_slug) router.push(`/movie/${c.library_slug}`)
  else preview.value = { ...c }
}

function markAdded(key) {
  const c = person.value?.credits.find(x => `${x.tmdb_id}-${x.media_type}` === key)
  if (c) c.in_library = true
}

async function load() {
  loading.value = true
  error.value = ''
  person.value = null
  bioOpen.value = false
  const key = route.params.key
  const name = route.query.name
  const url = key ? `/api/person/${encodeURIComponent(key)}` : name ? `/api/person?name=${encodeURIComponent(name)}` : ''
  if (!url) { loading.value = false; return }
  try {
    const r = await fetch(url)
    if (!r.ok) throw new Error(r.status === 404 ? 'Person not found.' : 'Could not load this person. Try again.')
    const p = await r.json()
    person.value = p
    activeGroup.value = groups.value[0]?.id || ''
    document.title = `${p.name} · Vidi`
    if (route.params.key !== p.slug) router.replace(`/person/${p.slug}`)
  } catch (e) {
    error.value = e.message
  }
  loading.value = false
}

watch(() => [route.params.key, route.query.name], ([key]) => {
  // Replacing the URL with the canonical slug must not reload the page.
  if (person.value && key === person.value.slug) return
  load()
}, { immediate: true })
</script>
