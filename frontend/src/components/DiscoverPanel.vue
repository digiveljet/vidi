<template>
  <div class="max-w-7xl mx-auto px-4 py-6">
    <!-- Sub-tabs -->
    <div class="flex gap-1 mb-6 border-b border-theme pb-0">
      <button v-for="tab in tabs" :key="tab.id" @click="activeTab = tab.id"
        class="px-4 py-2.5 text-xs font-bold uppercase tracking-wider transition-colors duration-150 border-b-2 cursor-pointer -mb-px"
        :style="activeTab === tab.id
          ? 'border-color: var(--gold); color: var(--text)'
          : 'border-color: transparent; color: var(--muted)'">
        {{ tab.label }}
      </button>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4">
      <div v-for="i in 18" :key="i" class="bg-surface rounded-md aspect-[2/3] animate-pulse"></div>
    </div>

    <!-- Grid -->
    <div v-else-if="items.length" class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4" style="min-height: 200px">
      <div v-for="item in items" :key="item.tmdb_id + item.media_type"
        class="group cursor-pointer" role="button" tabindex="0" @click="openPreview(item)" @keydown.enter="openPreview(item)">
        <div class="relative rounded-md overflow-hidden aspect-[2/3] mb-2 transition-transform duration-200 ease-out group-hover:scale-[1.03] group-hover:shadow-[0_8px_32px_rgba(0,0,0,0.35)]"
          style="background: var(--surface)">
          <img v-if="item.poster" :src="item.poster" :alt="item.title" class="w-full h-full object-cover" loading="lazy" />
          <div v-else class="w-full h-full flex items-center justify-center">
            <span class="text-4xl font-bold opacity-30" style="color: var(--gold)">{{ item.title?.charAt(0) }}</span>
          </div>
          <!-- In library badge -->
          <div v-if="libraryIds.has(item.tmdb_id + '-' + item.media_type)"
            class="absolute top-2 left-2 px-1.5 py-0.5 rounded text-[9px] font-bold uppercase tracking-wider"
            style="background: var(--gold); color: var(--bg)">
            In library
          </div>
          <!-- Type badge -->
          <div class="absolute top-2 right-2 px-1.5 py-0.5 rounded text-[9px] font-bold uppercase tracking-wider"
            style="background: rgba(0,0,0,0.6); color: rgba(255,255,255,0.7)">
            {{ item.media_type === 'tv' ? 'TV' : 'Film' }}
          </div>
        </div>
        <div class="px-0.5">
          <div class="font-semibold text-sm truncate leading-snug mb-0.5" style="color: var(--text)">{{ item.title }}</div>
          <div class="text-xs" style="color: var(--muted)">{{ item.year }}{{ item.rating > 0 ? ' · ★ ' + item.rating.toFixed(1) : '' }}</div>
        </div>
      </div>
    </div>

    <div v-else class="flex flex-col items-center justify-center py-24 text-muted">
      <p class="text-sm">Nothing found</p>
    </div>

    <!-- Infinite scroll sentinel -->
    <div ref="sentinel" class="h-12 flex items-center justify-center mt-2">
      <svg v-if="loadingMore" class="animate-spin w-5 h-5 text-muted" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/>
      </svg>
    </div>

    <!-- Preview Modal -->
    <Teleport to="body">
      <Transition name="cinema-fade">
      <div v-if="preview" class="fixed inset-0 z-50 flex items-end sm:items-center justify-center" role="dialog" aria-modal="true" aria-label="Movie preview">
        <div class="absolute inset-0 bg-black/90 backdrop-blur-sm" @click="preview = null"></div>
        <div class="relative w-full sm:max-w-3xl lg:max-w-4xl mx-auto px-2 sm:px-0">
        <div class="max-h-[90vh] overflow-y-auto rounded-xl overflow-hidden" style="background: #0a0a0a; color: #fff">
          <div v-if="previewLoading" class="flex items-center justify-center py-32 bg-black">
            <svg class="animate-spin w-6 h-6 text-white/30" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/></svg>
          </div>
          <div v-else-if="previewData">
            <div class="relative">
              <div v-if="previewData.trailer_key" class="aspect-video w-full bg-black">
                <iframe :src="'https://www.youtube.com/embed/' + encodeURIComponent(previewData.trailer_key) + '?autoplay=1&rel=0&modestbranding=1&color=white'"
                  class="w-full h-full" :title="(previewData?.title || 'Movie') + ' trailer'" frameborder="0" allow="autoplay; encrypted-media" referrerpolicy="strict-origin-when-cross-origin" allowfullscreen></iframe>
              </div>
              <div v-else-if="previewData.poster" class="aspect-video w-full overflow-hidden flex items-center justify-center bg-black">
                <img :src="previewData.poster" :alt="previewData.title" class="h-full object-contain" />
              </div>
              <div class="absolute bottom-0 left-0 right-0 p-6 bg-gradient-to-t from-[#0a0a0a] via-[#0a0a0a]/70 to-transparent pointer-events-none">
                <h3 class="text-2xl sm:text-3xl font-bold mb-1 drop-shadow-lg">{{ previewData.title }}</h3>
                <div class="flex items-center gap-2 text-sm text-white/60">
                  <span v-if="previewData.year">{{ previewData.year?.slice(0,4) }}</span>
                  <span v-if="previewData.runtime">· {{ previewData.runtime }} min</span>
                  <span v-if="previewData.rating && previewData.rating !== '0.0'">· ★ {{ previewData.rating }}</span>
                </div>
              </div>
            </div>
            <div class="px-6 pb-6 pt-2">
              <div v-if="previewData.genres?.length" class="flex flex-wrap gap-1.5 mb-4">
                <span v-for="g in previewData.genres" :key="g" class="px-2.5 py-1 rounded-full text-[10px] font-semibold uppercase tracking-wider border border-white/15 text-white/50">{{ g }}</span>
              </div>
              <p v-if="previewData.overview" class="text-sm leading-relaxed text-white/60 mb-5">{{ previewData.overview }}</p>
              <div class="flex items-center gap-3 mb-4">
                <div v-if="previewInLibrary" class="py-2.5 px-4 rounded-lg text-xs font-bold uppercase tracking-wider border border-white/15 text-white/40">
                  ✓ In library
                </div>
                <button v-else @click="addFromPreview"
                  :disabled="previewAdding || !previewData?.imdb_id"
                  class="py-2.5 px-4 rounded-lg text-xs font-bold uppercase tracking-wider cursor-pointer transition-all duration-150 active:scale-[0.98] bg-white text-black">
                  {{ previewAdding ? 'Adding…' : '+ Add to library' }}
                </button>
                <div v-if="previewMarkedSeen" class="py-2.5 px-4 rounded-lg text-xs font-bold uppercase tracking-wider border border-white/15 text-white/40">
                  ✓ Seen
                </div>
                <button v-else @click="addAndMarkSeen"
                  :disabled="previewMarkingSeen || !previewData?.imdb_id"
                  class="py-2.5 px-4 rounded-lg text-xs font-bold uppercase tracking-wider cursor-pointer transition-all duration-150 active:scale-[0.98] border border-white/30 text-white/80 hover:bg-white/10">
                  {{ previewMarkingSeen ? 'Saving…' : '✓ Seen' }}
                </button>
                <a v-if="previewData.imdb_id" :href="'https://www.imdb.com/title/' + previewData.imdb_id" target="_blank" rel="noopener"
                  class="flex items-center gap-1.5 px-4 py-2.5 rounded-lg text-[11px] font-semibold no-underline border border-white/15 text-white/60 hover:text-white transition-colors" style="text-decoration:none">
                  IMDb ↗
                </a>
              </div>
            </div>
          </div>
        </div>
        <button @click="preview = null" aria-label="Close preview" class="absolute top-2 right-2 sm:top-3 sm:right-3 z-[60] w-9 h-9 rounded-full flex items-center justify-center cursor-pointer transition-all duration-150 active:scale-90 bg-white/10 hover:bg-white/20 text-white backdrop-blur-sm">
          <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24"><path stroke-linecap="round" d="M18 6L6 18M6 6l12 12"/></svg>
        </button>
        </div>
      </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, watch, onMounted, onUnmounted } from 'vue'

const tabs = [
  { id: 'trending', label: '🔥 Trending' },
  { id: 'upcoming', label: '🎬 Upcoming' },
  { id: 'streaming-fi', label: '🇫🇮 New on Finnish streaming' },
  { id: 'picks', label: '✨ Picks for you' },
]
const activeTab = ref('trending')
const items = ref([])
const loading = ref(false)
const loadingMore = ref(false)
const page = ref(1)
const hasMore = ref(true)
const sentinel = ref(null)
let observer = null
const libraryIds = ref(new Set())

const preview = ref(null)
const previewData = ref(null)
const previewLoading = ref(false)
const previewAdding = ref(false)
const previewMarkingSeen = ref(false)
const previewMarkedSeen = ref(false)
const previewInLibrary = ref(false)
const previewLibraryId = ref(null)

async function fetchTab(tab) {
  loading.value = true
  items.value = []
  page.value = 1
  hasMore.value = true
  try {
    const r = await fetch(`/api/discover/${tab}?page=1`)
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
    const r = await fetch(`/api/discover/${activeTab.value}?page=${nextPage}`)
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
        ids.add(item.tmdb_id + '-' + (item.type === 'series' ? 'tv' : 'movie'))
      }
    }
    libraryIds.value = ids
  } catch {}
}

async function openPreview(item) {
  preview.value = item
  previewData.value = null
  previewLoading.value = true
  previewAdding.value = false
  previewMarkingSeen.value = false
  previewMarkedSeen.value = false
  previewInLibrary.value = libraryIds.value.has(item.tmdb_id + '-' + item.media_type)
  previewLibraryId.value = null
  try {
    const r = await fetch(`/api/tmdb-preview/${item.media_type}/${item.tmdb_id}`)
    previewData.value = await r.json()
    if (previewData.value?.imdb_id) {
      const checkR = await fetch('/api/items?search=' + encodeURIComponent(previewData.value.imdb_id))
      const existing = await checkR.json()
      const match = existing.find(i => i.imdb_id === previewData.value.imdb_id)
      if (match) {
        previewInLibrary.value = true
        previewLibraryId.value = match.id
        if (match.status === 'watched') previewMarkedSeen.value = true
      }
    }
  } catch {
    previewData.value = { title: item.title, year: item.year, poster: item.poster }
  }
  previewLoading.value = false
}

async function addFromPreview() {
  previewAdding.value = true
  try {
    const imdbId = previewData.value?.imdb_id
    if (imdbId) {
      const res = await fetch('/api/items', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ imdb_id: imdbId }),
      })
      const data = await res.json()
      previewInLibrary.value = true
      previewLibraryId.value = data.id || null
      if (preview.value) libraryIds.value = new Set([...libraryIds.value, preview.value.tmdb_id + '-' + preview.value.media_type])
    }
  } catch {}
  previewAdding.value = false
}

async function addAndMarkSeen() {
  previewMarkingSeen.value = true
  try {
    const imdbId = previewData.value?.imdb_id
    if (imdbId) {
      let itemId = previewLibraryId.value
      if (!itemId) {
        const res = await fetch('/api/items', {
          method: 'POST', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ imdb_id: imdbId }),
        })
        const data = await res.json()
        itemId = data.id
        previewInLibrary.value = true
        previewLibraryId.value = itemId
        if (preview.value) libraryIds.value = new Set([...libraryIds.value, preview.value.tmdb_id + '-' + preview.value.media_type])
      }
      if (itemId) {
        await fetch(`/api/items/${itemId}`, {
          method: 'PATCH', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ status: 'watched' }),
        })
        previewMarkedSeen.value = true
      }
    }
  } catch {}
  previewMarkingSeen.value = false
}

function onEsc(e) { if (e.key === 'Escape' && preview.value) preview.value = null }
onMounted(() => {
  window.addEventListener('keydown', onEsc)
  fetchTab(activeTab.value)
  loadLibraryIds()
  setupObserver()
})
onUnmounted(() => {
  window.removeEventListener('keydown', onEsc)
  if (observer) observer.disconnect()
})
watch(activeTab, async (tab) => {
  await fetchTab(tab)
  setupObserver()
})
</script>
