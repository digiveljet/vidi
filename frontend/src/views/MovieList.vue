<template>
  <div class="min-h-screen bg-theme">
    <AppHeader v-model="searchQ" active="library" @search-input="debouncedSearch" />

    <main class="page-frame">
      <div class="page-intro">
        <div>
          <h1>Library</h1>
          <p>Your private index of films and series—ready to search, sort, and watch.</p>
        </div>
        <div class="library-intro-actions">
          <button ref="addButtonRef" type="button" class="primary-action" @click.stop.prevent="openAdd">
            <svg width="17" height="17" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14"/></svg>
            Add title
          </button>
        </div>
      </div>

      <section v-if="watchNextItems.length && !searchQ && isAllActive" class="watch-next" aria-labelledby="watch-next-title">
        <div class="section-heading">
          <h2 id="watch-next-title">Watch next</h2>
          <p>{{ watchNextItems.length }} {{ watchNextItems.length === 1 ? 'title' : 'titles' }}</p>
        </div>
        <div class="watch-next-grid">
          <MovieCard v-for="wn in watchNextItems" :key="wn.id" :item="wn" compact @updated="onWatchNextCardUpdated" @error="showToast" />
        </div>
      </section>

      <section class="filter-panel" aria-labelledby="library-index-title">
        <div class="filter-summary">
          <div><h2 id="library-index-title">Title index</h2><p>{{ librarySummary }}</p></div>
          <div class="filter-summary-actions">
            <div class="select-wrap">
              <select v-model="sortBy" class="square-select" @change="fetchItems" aria-label="Sort order">
                <option value="date_added">Recently added</option><option value="title">Title</option><option value="year">Year</option><option value="imdb_rating">IMDb rating</option><option value="release_date">Upcoming</option>
              </select>
              <svg width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24"><path d="M6 9l6 6 6-6"/></svg>
            </div>
            <button type="button" class="filter-toggle" aria-controls="library-filters" :aria-expanded="filtersExpanded" @click="filtersExpanded = !filtersExpanded">
              Filters<span v-if="activeFilterCount" class="filter-count">{{ activeFilterCount }}</span>
              <svg width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24" aria-hidden="true" :class="{ 'is-open': filtersExpanded }"><path d="M6 9l6 6 6-6"/></svg>
            </button>
          </div>
        </div>
        <div v-show="filtersExpanded" id="library-filters" class="filter-body">
          <div class="filter-groups">
            <div class="filter-group">
              <span class="filter-label">View</span>
              <button @click="clearAll" :class="pillClass(isAllActive)">All</button>
              <button @click="f.movie = !f.movie" :class="pillClass(f.movie)">Movies</button>
              <button @click="f.series = !f.series" :class="pillClass(f.series)">Series</button>
              <button @click="f.watch_next = !f.watch_next" :class="pillClass(f.watch_next)">Watch next</button>
            </div>
            <div class="filter-group">
              <span class="filter-label">Status</span>
              <button @click="f.want_to_watch = !f.want_to_watch" :class="pillClass(f.want_to_watch)">Not watched</button>
              <button @click="f.watched = !f.watched" :class="pillClass(f.watched)">Watched</button>
            </div>
            <div class="filter-group">
              <span class="filter-label">Available</span>
              <button @click="f.streaming = !f.streaming" :class="pillClass(f.streaming)">Finland</button>
              <button @click="f.vpn = !f.vpn" :class="pillClass(f.vpn)">VPN options</button>
            </div>
          </div>
          <div class="rating-filters">
            <fieldset v-for="source in RATING_SOURCES" :key="source.key" class="rating-filter" :aria-describedby="source.key + '-range-help'">
              <legend>{{ source.label }} <span>{{ source.scale }}</span></legend>
              <RatingRangeSlider :model-value="sliderValues(ratings[source.key + '_min'], ratings[source.key + '_max'], source.ceiling)" :max="source.ceiling" :step="source.step" :label="source.label" :suffix="source.suffix" :describedby="source.key + '-range-help'" @update:model-value="setRatingRange(source, $event)" />
              <p :id="source.key + '-range-help'" class="rating-help">Drag either end to filter. Full range includes unrated titles.</p>
            </fieldset>
          </div>
          <div v-if="activeFilterCount" class="filter-footer">
            <button type="button" class="text-action" @click="clearAll">Clear filters</button>
          </div>
        </div>
      </section>

      <div v-if="loading" class="poster-grid" aria-label="Loading library" aria-busy="true"><div v-for="i in 12" :key="i" class="skeleton-poster"></div></div>
      <div v-else-if="items.length === 0" class="state-panel">
        <svg width="42" height="42" fill="none" stroke="currentColor" stroke-width="1.5" viewBox="0 0 24 24"><rect x="2" y="2" width="20" height="20"/><path d="M7 8h10M7 12h6"/></svg>
        <h2>No titles found</h2><p>Try clearing a filter or searching for a broader title, actor, or director.</p>
        <button v-if="!isAllActive || searchQ" type="button" class="secondary-action mt-5" @click="searchQ = ''; clearAll(); fetchItems()">Clear filters</button>
      </div>
      <div v-else class="poster-grid"><MovieCard v-for="item in items" :key="item.id" :item="item" @updated="onCardUpdated" @error="showToast" /></div>
      <div v-if="items.length < allItems.length" ref="loadMoreRef" class="flex justify-center py-8" aria-label="Loading more titles"><svg class="animate-spin w-5 h-5 text-muted" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/></svg></div>
    </main>

    <button ref="mobileAddButtonRef" type="button" class="mobile-add" @click.stop.prevent="openAdd" aria-label="Add title"><svg width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24"><path d="M12 5v14M5 12h14"/></svg></button>
    <AddDrawer v-if="showAdd" @close="closeAdd" @added="onItemAdded" />
    <div class="sr-only" aria-live="polite">{{ toastMessage }}</div>
    <div v-if="toastMessage" role="status" class="toast-message">{{ toastMessage }}</div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted, onActivated, onDeactivated, onUnmounted, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import MovieCard from '../components/MovieCard.vue'
import AddDrawer from '../components/AddDrawer.vue'
import AppHeader from '../components/AppHeader.vue'
import RatingRangeSlider from '../components/RatingRangeSlider.vue'
import { sliderValues, sliderQueryBounds } from '../lib/ratingSlider.js'
import { RATING_SOURCES, emptyRatingBounds, countActiveFilters, clearLibraryFilters, buildLibraryQuery, createRequestGuard } from '../lib/libraryFilters.js'

defineOptions({ name: 'MovieList' })
const route = useRoute()

const items = ref([])
const allItems = ref([])
const watchNextItems = ref([])
const loading = ref(true)
const searchQ = ref(typeof route.query.q === 'string' ? route.query.q : '')
const sortBy = ref('date_added')
const showAdd = ref(false)
const addButtonRef = ref(null)
const mobileAddButtonRef = ref(null)
let addOpenedAt = 0
const filtersExpanded = ref(false)
const toastMessage = ref('')
const toastKind = ref('status')
let toastTimer = null
const PAGE_SIZE = 18
const loadMoreRef = ref(null)
let searchTimer = null
let observer = null

const f = reactive({ movie: false, series: false, watched: false, want_to_watch: false, streaming: false, vpn: false, watch_next: false })
const ratings = reactive(emptyRatingBounds())
const requests = createRequestGuard()

const activeFilterCount = computed(() => countActiveFilters(f, ratings))
const isAllActive = computed(() => activeFilterCount.value === 0)

const librarySummary = computed(() => {
  const count = allItems.value.length
  const title = count === 1 ? 'title' : 'titles'
  if (searchQ.value) return `${count} ${title} matching “${searchQ.value}”`
  if (activeFilterCount.value) return `${count} ${title} across ${activeFilterCount.value} active ${activeFilterCount.value === 1 ? 'filter' : 'filters'}`
  return `${count} ${title} in your library`
})

function clearAll() { clearLibraryFilters(f, ratings) }

function setRatingRange({ key, ceiling }, values) {
  const [min, max] = sliderQueryBounds(values, ceiling)
  ratings[key + '_min'] = min
  ratings[key + '_max'] = max
}

function pillClass(active) {
  return [
    'filter-pill',
    active ? 'active' : '',
  ].join(' ')
}

async function fetchItems() {
  clearTimeout(searchTimer)
  const request = requests.invalidate()

  loading.value = true
  try {
    const p = buildLibraryQuery(f, ratings, searchQ.value, sortBy.value)
    const r = await fetch('/api/items?' + p)
    if (!r.ok) throw new Error('Could not load titles. Try changing or clearing the filters.')
    const data = await r.json()
    if (!Array.isArray(data)) throw new Error('Could not load titles. Try again.')
    if (!requests.isCurrent(request)) return
    allItems.value = data
    items.value = data.slice(0, PAGE_SIZE)
  } catch (error) {
    if (requests.isCurrent(request)) showToast(error?.message || 'Could not load titles. Try again.', 'error')
  } finally {
    if (requests.isCurrent(request)) loading.value = false
  }
}

function loadMore() {
  if (items.value.length >= allItems.value.length) return
  const next = allItems.value.slice(items.value.length, items.value.length + PAGE_SIZE)
  items.value = [...items.value, ...next]
}

async function fetchWatchNext() {
  const r = await fetch('/api/items?watch_next=1&sort=date_added&order=desc')
  watchNextItems.value = await r.json()
}

// Watch next uses the same card as the library. Marking a title watched there
// also takes it off the list, which is what the old ✓ button did.
async function onWatchNextCardUpdated(updatedItem) {
  if (updatedItem?.status === 'watched' && updatedItem.watch_next) {
    watchNextItems.value = watchNextItems.value.filter(item => item.id !== updatedItem.id)
    try {
      const response = await fetch(`/api/items/${updatedItem.id}`, {
        method: 'PATCH', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ watch_next: 0 }),
      })
      if (!response.ok) throw new Error('Marked as watched, but could not remove it from Watch next.')
      updatedItem.watch_next = 0
      showToast('Marked as watched.')
    } catch (error) {
      fetchWatchNext()
      showToast(error?.message || 'Could not update Watch next. Try again.', 'error')
    }
  } else {
    onCardUpdated(updatedItem)
    if (updatedItem && !updatedItem.watch_next) showToast('Removed from Watch next.')
  }
  fetchItems()
}

function showToast(message, kind = 'status') {
  toastMessage.value = message
  toastKind.value = kind
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => { toastMessage.value = '' }, 3500)
}

function openAdd() {
  if (showAdd.value) return
  addOpenedAt = performance.now()
  showAdd.value = true
}

function onItemAdded() {
  fetchItems()
  nextTick(() => window.scrollTo({ top: 0, behavior: 'smooth' }))
}

function closeAdd() {
  // Ignore a synthetic mobile backdrop click generated by the opening tap.
  if (performance.now() - addOpenedAt < 350) return
  showAdd.value = false
  nextTick(() => {
    const target = window.matchMedia('(max-width: 640px)').matches ? mobileAddButtonRef.value : addButtonRef.value
    target?.focus()
  })
}

function onCardUpdated(updatedItem) {
  // Remove from visible list if it no longer matches active filters
  const activeStatuses = ['watched', 'want_to_watch'].filter(k => f[k])
  if (activeStatuses.length && updatedItem && !activeStatuses.includes(updatedItem.status)) {
    items.value = items.value.filter(i => i.id !== updatedItem.id)
    allItems.value = allItems.value.filter(i => i.id !== updatedItem.id)
  }
  // Update watch next list locally
  if (updatedItem) {
    if (updatedItem.watch_next) {
      if (!watchNextItems.value.some(w => w.id === updatedItem.id)) {
        watchNextItems.value = [updatedItem, ...watchNextItems.value]
      }
    } else {
      watchNextItems.value = watchNextItems.value.filter(w => w.id !== updatedItem.id)
    }
  }
}

function debouncedSearch() {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(fetchItems, 300)
}

let savedScroll = 0

function setupObserver() {
  if (observer) observer.disconnect()
  observer = new IntersectionObserver((entries) => {
    if (entries[0].isIntersecting) loadMore()
  }, { rootMargin: '200px' })
  nextTick(() => { if (loadMoreRef.value) observer.observe(loadMoreRef.value) })
}

watch([f, ratings, searchQ, sortBy], () => requests.invalidate(), { deep: true, flush: 'sync' })
watch([f, ratings], fetchItems, { deep: true })
watch(() => items.value.length, () => nextTick(() => {
  if (observer) observer.disconnect()
  if (loadMoreRef.value) { observer.observe(loadMoreRef.value) }
}))
// Settings › Developer tools can fill in posters while the library is open behind it.
const onLibraryChanged = () => { fetchItems(); fetchWatchNext() }
onMounted(() => { fetchItems().then(setupObserver); fetchWatchNext(); window.addEventListener('vidi:library-changed', onLibraryChanged) })
onActivated(() => {
  if (typeof route.query.q === 'string') searchQ.value = route.query.q
  fetchItems().then(setupObserver)
  fetchWatchNext()
  nextTick(() => window.scrollTo(0, savedScroll))
})
onDeactivated(() => { savedScroll = window.scrollY; requests.invalidate(); clearTimeout(searchTimer); if (observer) observer.disconnect() })
onUnmounted(() => { window.removeEventListener('vidi:library-changed', onLibraryChanged); requests.invalidate(); if (observer) observer.disconnect(); clearTimeout(searchTimer); clearTimeout(toastTimer) })
</script>

<style scoped>
.rating-filters { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 1.5rem 3.5rem; margin-top: 1.75rem; }
.rating-filter { min-width: 0; margin: 0; padding: 0; border: 0; }
.rating-filter legend { margin-bottom: 6px; color: var(--text); font-size: .9375rem; font-weight: 600; font-stretch: 105%; }
.rating-filter legend span { margin-left: 8px; color: var(--quiet); font-family: var(--font-mono); font-size: .75rem; font-weight: 400; font-stretch: 100%; font-variant-numeric: tabular-nums; }
.rating-help { margin: 2px 0 0; color: var(--quiet); font-size: .8125rem; line-height: 1.5; }
@media (max-width: 640px) {
  .rating-filters { grid-template-columns: minmax(0, 1fr); }

}
</style>
