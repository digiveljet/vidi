<template>
  <Teleport to="body">
    <!-- Full-screen overlay -->
    <div ref="dialogRef" tabindex="-1" class="fixed inset-0 z-50 flex items-start sm:items-center sm:justify-center" role="dialog" aria-modal="true" aria-labelledby="add-title-heading" style="background: rgb(5 6 8 / .7)" @click.self="close">
    <div class="editorial-dialog add-dialog w-full sm:max-w-lg sm:mx-auto sm:max-h-[80vh] h-full sm:h-auto flex flex-col overflow-hidden">
      <h2 id="add-title-heading" class="sr-only">Add a title</h2>

      <!-- Top bar: back + input -->
      <div class="flex-shrink-0 flex items-center gap-3 px-4 pt-safe-top"
        style="padding-top: max(env(safe-area-inset-top), 14px); padding-bottom: 14px; border-bottom: 1px solid var(--line)">
        <!-- Back -->
        <button ref="closeButtonRef" @click="close" aria-label="Cancel adding a title"
          class="icon-button flex-shrink-0">
          <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7"/>
          </svg>
        </button>

        <!-- Search input -->
        <div class="relative flex-1">
          <div class="absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none">
            <svg v-if="!searching" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" style="color: var(--quiet)" aria-hidden="true">
              <circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/>
            </svg>
            <svg v-else class="animate-spin" width="16" height="16" fill="none" viewBox="0 0 24 24" style="color: var(--gold)">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/>
            </svg>
          </div>
          <input
            ref="inputRef"
            v-model="query"
            @input="onInput"
            @keydown.enter="addFirst"
            @keydown.escape="$emit('close')"
            @keydown.up.prevent="moveSelection(-1)"
            @keydown.down.prevent="moveSelection(1)"
            inputmode="search"
            placeholder="Search movies, TV shows…"
            aria-label="Search movies and TV shows"
            class="editorial-input w-full pl-10 pr-9 py-2.5 text-base"
            style="-webkit-appearance: none"
          />
          <button v-if="query" type="button" @click="clear" aria-label="Clear search"
            class="absolute right-2.5 top-1/2 -translate-y-1/2 w-6 h-6 flex items-center justify-center rounded-full cursor-pointer"
            style="background: var(--control-hover); color: var(--muted)">
            <svg width="10" height="10" fill="none" stroke="currentColor" stroke-width="3" viewBox="0 0 24 24">
              <path stroke-linecap="round" d="M18 6 6 18M6 6l12 12"/>
            </svg>
          </button>
        </div>
      </div>

      <!-- Results: scrollable, fills remaining screen -->
      <div class="flex-1 overflow-y-auto">

        <!-- Success feedback -->
        <div v-if="lastAdded" class="notice-panel mx-4 mt-3 flex items-center justify-between gap-3">
          <div class="min-w-0">
            <p class="text-sm font-semibold truncate" style="color: var(--text)">Added {{ lastAdded }}</p>
            <p class="text-xs mt-0.5" style="color: var(--muted)">Keep searching or close when you are done.</p>
          </div>
          <button type="button" @click="$emit('close')" class="primary-action btn-sm shrink-0">Done</button>
        </div>

        <!-- Error feedback -->
        <div v-if="error" class="notice-panel mx-4 mt-3" style="box-shadow: inset 0 0 0 1px var(--line-strong)">
          <p class="text-sm font-semibold" style="color: var(--text)">Couldn’t add that title</p>
          <p class="text-xs mt-0.5" style="color: var(--muted)">{{ error }}</p>
        </div>

        <!-- Skeleton while loading -->
        <div v-if="searching && !results.length" class="px-4 pt-3 space-y-1">
          <div v-for="i in 6" :key="i" class="flex gap-3 p-3 rounded-md animate-pulse">
            <div class="w-10 h-14 rounded-md flex-shrink-0" style="background: var(--surface2)"></div>
            <div class="flex-1 py-2 space-y-2">
              <div class="h-3 rounded-full w-3/4" style="background: var(--surface2)"></div>
              <div class="h-3 rounded-full w-1/3" style="background: var(--surface2)"></div>
            </div>
          </div>
        </div>

        <!-- Selecting a result only loads metadata, never saves a title. -->
        <section v-if="preview" class="p-5" aria-label="Title preview" aria-live="polite">
          <button type="button" class="secondary-action btn-sm mb-5" @click="preview = null">Back to results</button>
          <div class="flex gap-4">
            <img v-if="preview.Poster && preview.Poster !== 'N/A'" :src="preview.Poster" :alt="preview.Title" class="w-24 sm:w-32 object-contain self-start rounded-md" style="box-shadow: 0 0 0 1px var(--line), 0 14px 22px rgb(0 0 0 / .3)" />
            <div class="min-w-0">
              <h3 class="text-[1.75rem] leading-tight m-0">{{ preview.Title }}</h3>
              <p class="text-sm mt-2" style="color: var(--muted)">{{ preview.Year }} · {{ preview.Type === 'series' ? 'TV series' : 'Film' }}<span v-if="preview.Runtime && preview.Runtime !== 'N/A'"> · {{ preview.Runtime }}</span></p>
              <p v-if="preview.imdbRating && preview.imdbRating !== 'N/A'" class="text-sm mt-2">IMDb <span class="data">{{ preview.imdbRating }} / 10</span></p>
            </div>
          </div>
          <p v-if="previewLoading" class="text-sm mt-4" role="status">Loading preview…</p>
          <template v-else>
            <p v-if="preview.Genre && preview.Genre !== 'N/A'" class="text-sm mt-4" style="color: var(--muted)">{{ preview.Genre }}</p>
            <p v-if="preview.Plot && preview.Plot !== 'N/A'" class="text-[.9375rem] leading-relaxed mt-4" style="color: var(--muted)">{{ preview.Plot }}</p>
            <p v-if="preview.Director && preview.Director !== 'N/A'" class="text-sm mt-4" style="color: var(--muted)">Director: {{ preview.Director }}</p>
            <p v-if="preview.Actors && preview.Actors !== 'N/A'" class="text-sm mt-2" style="color: var(--muted)">Cast: {{ preview.Actors }}</p>
          </template>
          <p v-if="previewError" class="text-sm mt-4" role="alert">{{ previewError }} <button type="button" class="underline" @click="openPreview(preview)">Retry</button></p>
          <div class="flex flex-wrap gap-3 mt-6">
            <button type="button" class="primary-action" :disabled="!!adding || existingIds.has(preview.imdbID)" @click="add(preview)">{{ existingIds.has(preview.imdbID) ? 'In library' : adding ? 'Adding…' : 'Add to library' }}</button>
            <a :href="'https://www.imdb.com/title/' + preview.imdbID + '/'" target="_blank" rel="noopener" class="secondary-action">IMDb</a>
          </div>
        </section>
        <!-- Results -->
        <div v-else-if="results.length" class="result-list">
          <p class="data px-2 py-2" style="color: var(--quiet)">{{ results.length }} results</p>
          <button
            v-for="(r, i) in results" :key="r.imdbID"
            @click="openPreview(r)"
            class="result-row"
            :class="{ selected: selected === i }"
            @mouseenter="selected = i"
            @mouseleave="selected = -1">
            <!-- Poster thumbnail -->
            <div class="result-poster">
              <img v-if="r.Poster && r.Poster !== 'N/A'" :src="r.Poster" :alt="r.Title"
                class="w-full h-full object-cover" loading="lazy" />
              <div v-else class="w-full h-full flex items-center justify-center">
                <span class="text-base font-semibold" style="color: var(--quiet)">
                  {{ r.Title?.charAt(0) }}
                </span>
              </div>
            </div>
            <!-- Info -->
            <div class="flex-1 min-w-0 flex flex-col justify-center gap-1">
              <div class="font-semibold text-[.9375rem] leading-snug" style="color: var(--text)">{{ r.Title }}</div>
              <div class="flex items-center gap-2">
                <span class="text-sm" style="color: var(--quiet)">{{ r.Year }}</span>
                <span class="text-xs px-2 py-0.5 rounded-full" style="box-shadow: inset 0 0 0 1px var(--line-strong); color: var(--muted)">
                  {{ r.Type === 'series' ? 'TV' : 'Film' }}
                </span>
              </div>
            </div>
            <!-- Already in library badge / Add arrow -->
            <div class="flex-shrink-0 self-center">
              <span v-if="existingIds.has(r.imdbID)"
                class="text-xs font-medium px-2.5 py-1 rounded-full"
                style="background: var(--text); color: var(--bg)">In library</span>
              <svg v-else width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"
                :style="selected === i ? 'color: var(--muted)' : 'color: transparent'">
                <path stroke-linecap="round" stroke-linejoin="round" d="m9 5 7 7-7 7"/>
              </svg>
            </div>
          </button>
        </div>

        <div v-else-if="searchError" class="flex flex-col items-center justify-center h-48 px-8 text-center gap-3" role="alert">
          <p class="text-sm font-medium" style="color: var(--muted)">{{ searchError }}</p>
          <button type="button" class="secondary-action btn-sm" @click="retrySearch">Try again</button>
        </div>

        <!-- No results -->
        <div v-else-if="query.trim().length >= 2 && !searching" class="flex flex-col items-center justify-center h-48 px-8 text-center">
          <svg class="w-9 h-9 mb-3" fill="none" stroke="currentColor" stroke-width="1.25" viewBox="0 0 24 24" style="color: var(--quiet)" aria-hidden="true">
            <circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/>
          </svg>
          <p class="text-sm font-medium" style="color: var(--muted)">No results for</p>
          <p class="text-sm font-semibold mt-0.5" style="color: var(--text)">"{{ query }}"</p>
        </div>

        <!-- Empty prompt -->
        <div v-else-if="!query" class="flex flex-col items-center justify-center h-48 px-8 text-center gap-2">
          <svg class="w-9 h-9 mb-1" fill="none" stroke="currentColor" stroke-width="1.25" viewBox="0 0 24 24" style="color: var(--quiet)" aria-hidden="true">
            <circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/>
          </svg>
          <p class="text-sm font-medium" style="color: var(--muted)">Start with a title, director, or show name</p>
          <p class="text-xs mt-1" style="color: var(--quiet)">Enter previews first result · ↑↓ moves selection · Esc closes</p>
        </div>

        <!-- Adding state -->
        <div v-if="adding" class="fixed inset-0 flex items-center justify-center z-10" style="background: rgb(5 6 8 / .55)">
          <div class="rounded-xl px-6 py-4 flex items-center gap-3" style="background: var(--surface); box-shadow: inset 0 0 0 1px var(--line), var(--shadow)">
            <svg class="animate-spin w-5 h-5 flex-shrink-0" fill="none" viewBox="0 0 24 24" style="color: var(--gold)">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/>
            </svg>
            <span class="text-sm font-medium" style="color: var(--text)">Adding {{ adding }}…</span>
          </div>
        </div>
      </div>
    </div>
    </div>
  </Teleport>
</template>

<script setup>
import { ref, nextTick, onMounted } from 'vue'
import { useDialogA11y } from '../composables/useDialogA11y.js'

const emit = defineEmits(['close', 'added'])
const inputRef = ref(null)
const dialogRef = ref(null)
const closeButtonRef = ref(null)
const isOpen = ref(true)
const close = () => {
  dialogControls.deactivate()
  emit('close')
}
const dialogControls = useDialogA11y(isOpen, dialogRef, close, inputRef)
const query = ref('')
const results = ref([])
const searching = ref(false)
const adding = ref('')
const lastAdded = ref('')
const error = ref('')
const searchError = ref('')
let searchRequest = 0
const selected = ref(-1)
const existingIds = ref(new Set())
const preview = ref(null)
const previewLoading = ref(false)
const previewError = ref('')
let previewRequest = 0
async function openPreview(result) {
  const request = ++previewRequest
  preview.value = { ...result }
  previewLoading.value = true
  previewError.value = ''
  try {
    const response = await fetch('/api/search-preview?imdb_id=' + encodeURIComponent(result.imdbID))
    if (!response.ok) throw new Error('Could not load details. Please retry.')
    const data = await response.json()
    if (request === previewRequest && preview.value?.imdbID === result.imdbID) preview.value = { ...result, ...data }
  } catch (e) {
    if (request === previewRequest) previewError.value = e.message
  } finally {
    if (request === previewRequest) previewLoading.value = false
  }
}
let timer = null

onMounted(async () => {
  nextTick(() => inputRef.value?.focus())
  try {
    const r = await fetch('/api/library-ids')
    const items = await r.json()
    existingIds.value = new Set(items.map(i => i.imdb_id).filter(Boolean))
  } catch { /* non-critical */ }
})

function clear() {
  preview.value = null
  ++previewRequest
  ++searchRequest
  clearTimeout(timer)
  searching.value = false
  searchError.value = ''
  query.value = ''
  results.value = []
  selected.value = -1
  lastAdded.value = ''
  inputRef.value?.focus()
}

function onInput() {
  preview.value = null
  ++previewRequest
  clearTimeout(timer)
  selected.value = -1
  error.value = ''
  searchError.value = ''
  ++searchRequest
  if (query.value.trim().length < 2) { results.value = []; searching.value = false; return }
  searching.value = true
  timer = setTimeout(doSearch, 350)
}

async function doSearch() {
  const request = ++searchRequest
  let found = []
  let failure = ''
  try {
    const r = await fetch('/api/search?q=' + encodeURIComponent(query.value))
    if (!r.ok) throw new Error()
    found = (await r.json()).Search || []
  } catch {
    failure = 'Search failed. Check Vidi’s internet connection and API keys.'
  }
  if (request !== searchRequest) return
  results.value = found
  searchError.value = failure
  searching.value = false
}

function retrySearch() {
  searchError.value = ''
  searching.value = true
  doSearch()
}

function moveSelection(dir) {
  if (!results.value.length) return
  selected.value = Math.max(0, Math.min(results.value.length - 1, selected.value + dir))
}

async function addFirst() {
  const idx = selected.value >= 0 ? selected.value : 0
  if (!preview.value && results.value[idx]) openPreview(results.value[idx])
}

async function add(result) {
  if (adding.value || existingIds.value.has(result.imdbID)) return
  adding.value = result.Title
  error.value = ''
  try {
    const response = await fetch('/api/items', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ imdb_id: result.imdbID })
    })
    if (!response.ok) throw new Error('The library API rejected the add request. Try another result or search again.')
    existingIds.value = new Set([...existingIds.value, result.imdbID])
    lastAdded.value = result.Title
    emit('added')
    adding.value = ''
  } catch (e) {
    error.value = e?.message || 'Something went wrong while saving it.'
    adding.value = ''
  }
}
</script>
