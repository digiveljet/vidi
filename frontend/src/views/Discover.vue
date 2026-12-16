<template>
  <div class="min-h-screen bg-theme">
    <AppHeader v-model="headerSearch" active="discover" @search-submit="openLibrarySearch" />
    <div class="page-frame discover-head">
      <div class="page-intro"><div><h1>Discover</h1><p>Find what is trending, arriving soon, or newly available to stream.</p></div><div class="library-intro-actions"><span class="page-count">{{ items.length }} titles loaded</span><button ref="addButtonRef" type="button" class="primary-action" @click="showAdd = true"><svg width="17" height="17" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14"/></svg> Add title</button></div></div>
    </div>
    <div class="discover-controls">
      <div class="discover-tabs" role="tablist" aria-label="Discover collections">
        <button v-for="tab in tabs" :key="tab.id" type="button" class="discover-tab" :class="{ active: activeTab === tab.id }" role="tab" :aria-selected="activeTab === tab.id" @click="activeTab = tab.id">{{ tab.label }}</button>
      </div>
      <div class="genre-strip" aria-label="Filter by genre">
        <button v-for="g in genres" :key="g.id" type="button" class="genre-button" :class="{ active: activeGenre === g.id }" :aria-pressed="activeGenre === g.id" @click="setGenre(g.id)">{{ g.label }}</button>
      </div>
    </div>

    <main class="page-frame">
      <div v-if="loading" class="poster-grid" aria-label="Loading discoveries" aria-busy="true"><div v-for="i in 18" :key="i" class="skeleton-poster"></div></div>
      <div v-else-if="items.length" class="poster-grid">
        <article v-for="item in items" :key="item.tmdb_id + item.media_type" class="discover-card" role="button" tabindex="0" :aria-label="`Preview ${item.title}`" @click="openPreview(item)" @keydown.enter="openPreview(item)" @keydown.space.prevent="openPreview(item)">
          <div class="discover-poster">
            <img v-if="item.poster && !failedPosters.has(posterKey(item))" :src="item.poster" :alt="item.title" loading="lazy" @error="markPosterFailed(item)" /><div v-else class="w-full h-full flex items-center justify-center"><span class="text-4xl font-semibold opacity-30">{{ item.title?.charAt(0) }}</span></div>
            <span v-if="libraryIds.has(item.tmdb_id + '-' + item.media_type)" class="poster-label library">In library</span><span class="poster-label type">{{ item.media_type === 'tv' ? 'TV' : 'Film' }}</span>
            <span v-if="item.has_trailer" class="poster-label trailer"><svg width="7" height="7" viewBox="0 0 8 8" fill="currentColor"><polygon points="1,0 8,4 1,8"/></svg>Trailer</span><span v-if="item.rating > 0" class="poster-label rating" title="TMDB rating"><StarIcon :size="9" /> {{ item.rating.toFixed(1) }}</span>
          </div>
          <div class="movie-title">{{ item.title }}</div><div class="movie-meta">{{ item.year }}</div>
        </article>
      </div>
      <div v-else class="state-panel"><h2>Nothing found</h2><p>Try another collection or genre.</p></div>
      <div ref="sentinel" class="h-12 flex items-center justify-center mt-2"><svg v-if="loadingMore" class="animate-spin w-5 h-5 text-muted" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/></svg></div>
    </main>

    <button ref="mobileAddButtonRef" type="button" class="mobile-add" @click="showAdd = true" aria-label="Add title"><svg width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24"><path d="M12 5v14M5 12h14"/></svg></button>
    <AddDrawer v-if="showAdd" @close="closeAdd" @added="loadLibraryIds" />

    <TitlePreview :item="preview" @close="preview = null" @library-changed="key => { libraryIds = new Set([...libraryIds, key]) }" />
  </div>
</template>

<script setup>
import { ref, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import AppHeader from '../components/AppHeader.vue'
import AddDrawer from '../components/AddDrawer.vue'
import StarIcon from '../components/icons/StarIcon.vue'
import TitlePreview from '../components/TitlePreview.vue'

const router = useRouter()
const headerSearch = ref('')

function openLibrarySearch() {
  const query = headerSearch.value.trim()
  router.push(query ? { path: '/', query: { q: query } } : '/')
}

const tabs = [
  { id: 'trending', label: 'Trending' },
  { id: 'upcoming', label: 'Upcoming' },
  { id: 'streaming-fi', label: 'New on Finnish streaming' },
  { id: 'picks', label: 'Picks for you' },
]
const genres = [
  { id: 'all', label: 'All' },
  { id: 'action', label: 'Action' },
  { id: 'comedy', label: 'Comedy' },
  { id: 'drama', label: 'Drama' },
  { id: 'horror', label: 'Horror' },
  { id: 'sci-fi', label: 'Sci-Fi' },
  { id: 'thriller', label: 'Thriller' },
  { id: 'crime', label: 'Crime' },
  { id: 'romance', label: 'Romance' },
  { id: 'animation', label: 'Animation' },
  { id: 'documentary', label: 'Documentary' },
  { id: 'fantasy', label: 'Fantasy' },
  { id: 'mystery', label: 'Mystery' },
  { id: 'western', label: 'Western' },
]
const activeTab = ref('trending')
const activeGenre = ref('all')
const items = ref([])
const loading = ref(false)
const loadingMore = ref(false)
const page = ref(1)
const hasMore = ref(true)
const sentinel = ref(null)
let observer = null
const libraryIds = ref(new Set())
const failedPosters = ref(new Set())
const showAdd = ref(false)
const addButtonRef = ref(null)
const mobileAddButtonRef = ref(null)

function posterKey(item) { return `${item.tmdb_id}-${item.media_type}` }
function markPosterFailed(item) {
  failedPosters.value = new Set([...failedPosters.value, posterKey(item)])
}
function closeAdd() {
  showAdd.value = false
  nextTick(() => {
    const target = window.matchMedia('(max-width: 640px)').matches ? mobileAddButtonRef.value : addButtonRef.value
    target?.focus()
  })
}

const preview = ref(null)

function discoverUrl(tab, pg) {
  const g = activeGenre.value !== 'all' ? `&genre=${activeGenre.value}` : ''
  return `/api/discover/${tab}?page=${pg}${g}`
}

async function fetchTab(tab) {
  loading.value = true
  items.value = []
  page.value = 1
  hasMore.value = true
  try {
    const r = await fetch(discoverUrl(tab, 1))
    const data = await r.json()
    items.value = data.slice(0, 18)
    hasMore.value = data.length >= 18
  } catch { items.value = [] }
  loading.value = false
}

async function loadMore() {
  if (loadingMore.value || !hasMore.value || loading.value) return
  loadingMore.value = true
  try {
    const nextPage = page.value + 1
    const r = await fetch(discoverUrl(activeTab.value, nextPage))
    const data = await r.json()
    if (data.length === 0) { hasMore.value = false }
    else {
      items.value = [...items.value, ...data]
      page.value = nextPage
      hasMore.value = data.length >= 18
    }
  } catch {}
  loadingMore.value = false
}

async function setGenre(genre) {
  activeGenre.value = genre
  await fetchTab(activeTab.value)
  setupObserver()
}

function setupObserver() {
  if (observer) observer.disconnect()
  observer = new IntersectionObserver(entries => {
    if (entries[0].isIntersecting) loadMore()
  }, { rootMargin: '200px' })
  if (sentinel.value) observer.observe(sentinel.value)
}

async function loadLibraryIds() {
  try {
    const r = await fetch('/api/library-ids')
    const lib = await r.json()
    const ids = new Set()
    for (const item of lib) {
      if (item.tmdb_id) {
        const mtype = item.type === 'series' ? 'tv' : 'movie'
        ids.add(item.tmdb_id + '-' + mtype)
      }
    }
    libraryIds.value = ids
  } catch {}
}

function openPreview(item) {
  preview.value = { ...item, in_library: libraryIds.value.has(item.tmdb_id + '-' + item.media_type) }
}

onMounted(() => {
  fetchTab(activeTab.value)
  loadLibraryIds()
  setupObserver()
})
onUnmounted(() => {
  if (observer) observer.disconnect()
})
watch(activeTab, async (tab) => {
  await fetchTab(tab)
  setupObserver()
})
</script>