<template>
  <Teleport to="body"><Transition name="cinema-fade"><div v-if="item" ref="dialogRef" tabindex="-1" class="fixed inset-0 z-50 flex items-end sm:items-center justify-center" role="dialog" aria-modal="true" aria-label="Title preview">
    <div class="dialog-backdrop" aria-hidden="true" @click="close"></div>
    <div class="relative w-full sm:max-w-3xl lg:max-w-4xl mx-auto sm:px-0"><div class="preview-window max-h-[90vh] overflow-y-auto">
      <div v-if="loading" class="flex items-center justify-center py-32"><svg class="animate-spin w-6 h-6 text-white/40" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/></svg></div>
      <div v-else-if="data">
        <div v-if="data.trailer_key" class="aspect-video w-full bg-black"><iframe :src="youtubeEmbedUrl(data.trailer_key, { autoplay: true, origin: pageOrigin })" class="w-full h-full" :title="(data.title || 'Movie') + ' trailer'" frameborder="0" allow="autoplay; encrypted-media" referrerpolicy="strict-origin-when-cross-origin" allowfullscreen></iframe></div>
        <div v-else-if="data.poster" class="aspect-video w-full overflow-hidden flex items-center justify-center bg-black"><img :src="data.poster" :alt="data.title" class="h-full object-contain" /></div>
        <div class="preview-body !pt-6"><h3 class="preview-title">{{ data.title }}</h3><div class="preview-meta"><span v-if="data.year">{{ data.year?.slice(0,4) }}</span><span v-if="data.runtime"> · {{ data.runtime }} min</span><span v-if="data.rating && data.rating !== '0.0'"> · <StarIcon :size="12" /> {{ data.rating }}</span></div>
          <div v-if="data.genres?.length" class="flex flex-wrap gap-1.5 my-4"><span v-for="g in data.genres" :key="g" class="preview-tag">{{ g }}</span></div><p v-if="data.overview" class="preview-overview">{{ data.overview }}</p>
          <dl v-if="data.directors?.length || data.cast?.length" class="preview-credits">
            <div v-if="data.directors?.length"><dt>{{ data.director_label || 'Director' }}</dt><dd><router-link v-for="p in data.directors" :key="p.id" :to="personPath(p)" class="detail-name" @click="close">{{ p.name }}</router-link></dd></div>
            <div v-if="data.cast?.length"><dt>Cast</dt><dd><router-link v-for="p in data.cast" :key="p.id" :to="personPath(p)" class="detail-name" @click="close">{{ p.name }}</router-link></dd></div>
          </dl>
          <div class="preview-actions !mb-0">
            <router-link v-if="inLibrary && librarySlug" :to="`/movie/${librarySlug}`" class="preview-done" @click="close"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"/></svg> In library</router-link>
            <div v-else-if="inLibrary" class="preview-done"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"/></svg> In library</div>
            <button v-else type="button" class="preview-primary" :disabled="adding || !data.imdb_id" @click="add">{{ adding ? 'Adding…' : 'Add to library' }}</button>
            <div v-if="markedSeen" class="preview-done"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"/></svg> Seen</div>
            <button v-else type="button" class="preview-secondary" :disabled="markingSeen || !data.imdb_id" @click="addAndMarkSeen">{{ markingSeen ? 'Saving…' : 'Mark seen' }}</button>
            <a v-if="data.imdb_id" :href="'https://www.imdb.com/title/' + data.imdb_id" target="_blank" rel="noopener" class="preview-quiet"><ImdbLogo :size="14" /> IMDb</a>
          </div>
          <p v-if="message" class="text-sm mt-4" :style="messageKind === 'error' ? 'color:#fca5a5' : 'color:rgba(255,255,255,.75)'" role="status" aria-live="polite">{{ message }}</p>
        </div>
      </div>
    </div><button ref="closeRef" type="button" class="preview-close absolute top-3 right-3 z-[60]" @click="close" aria-label="Close preview"><svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24"><path d="M18 6L6 18M6 6l12 12"/></svg></button></div>
  </div></Transition></Teleport>
</template>

<script setup>
// Preview of any TMDB title (Discover, person pages): trailer, credits, and
// add / mark seen. `item` is { tmdb_id, media_type, title, year, poster }.
import { ref, computed, watch } from 'vue'
import ImdbLogo from './icons/ImdbLogo.vue'
import StarIcon from './icons/StarIcon.vue'
import { useDialogA11y } from '../composables/useDialogA11y.js'
import { youtubeEmbedUrl } from '../lib/youtubeEmbed.js'
import { personPath } from '../lib/people.js'

const props = defineProps({ item: { type: Object, default: null } })
const emit = defineEmits(['close', 'library-changed'])

const pageOrigin = window.location.origin
const dialogRef = ref(null)
const closeRef = ref(null)
const data = ref(null)
const loading = ref(false)
const adding = ref(false)
const markingSeen = ref(false)
const markedSeen = ref(false)
const inLibrary = ref(false)
const libraryId = ref(null)
const librarySlug = ref('')
const message = ref('')
const messageKind = ref('status')

const open = computed(() => !!props.item)
function close() {
  controls.deactivate()
  emit('close')
}
const controls = useDialogA11y(open, dialogRef, close, closeRef)

let request = 0
watch(() => props.item, async item => {
  if (!item) return
  controls.activate()
  const current = ++request
  data.value = null
  loading.value = true
  adding.value = markingSeen.value = markedSeen.value = false
  message.value = ''
  inLibrary.value = !!item.in_library
  libraryId.value = null
  librarySlug.value = item.library_slug || ''
  try {
    const r = await fetch(`/api/tmdb-preview/${item.media_type}/${item.tmdb_id}`)
    if (!r.ok) throw new Error()
    const d = await r.json()
    if (current !== request) return
    data.value = d
    if (d.imdb_id) {
      const existing = await (await fetch('/api/items?search=' + encodeURIComponent(d.imdb_id))).json()
      const match = existing.find(i => i.imdb_id === d.imdb_id)
      if (current === request && match) {
        inLibrary.value = true
        libraryId.value = match.id
        librarySlug.value = match.slug || librarySlug.value
        if (match.status === 'watched') markedSeen.value = true
      }
    }
  } catch {
    if (current === request) data.value = { title: item.title, year: item.year, poster: item.poster }
  }
  if (current === request) loading.value = false
}, { immediate: true })

async function addToLibrary() {
  const res = await fetch('/api/items', {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ imdb_id: data.value.imdb_id }),
  })
  if (!res.ok) throw new Error('Could not add this title to your library.')
  const d = await res.json()
  inLibrary.value = true
  libraryId.value = d.id || null
  librarySlug.value = d.slug || ''
  emit('library-changed', `${props.item.tmdb_id}-${props.item.media_type}`)
  return d.id
}

async function add() {
  adding.value = true
  message.value = ''
  try {
    await addToLibrary()
    messageKind.value = 'status'
    message.value = 'Added to your library.'
  } catch (error) {
    messageKind.value = 'error'
    message.value = error?.message || 'Could not add this title. Try again.'
  }
  adding.value = false
}

async function addAndMarkSeen() {
  markingSeen.value = true
  message.value = ''
  try {
    const id = libraryId.value || await addToLibrary()
    if (id) {
      const update = await fetch(`/api/items/${id}`, {
        method: 'PATCH', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ status: 'watched' }),
      })
      if (!update.ok) throw new Error('The title was added, but its watched status was not saved.')
      markedSeen.value = true
      messageKind.value = 'status'
      message.value = 'Marked as seen.'
    }
  } catch (error) {
    messageKind.value = 'error'
    message.value = error?.message || 'Could not mark this title as seen. Try again.'
  }
  markingSeen.value = false
}
</script>
