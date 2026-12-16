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
      <div v-else-if="!item" class="detail-state">Title not found.</div>

      <div v-else>
        <div class="detail-grid">
          <!-- Poster -->
          <aside class="detail-aside">
            <div class="detail-poster group">
              <img v-if="item.poster && item.poster !== 'N/A'" :src="item.poster.replace('_SX300', '_SX600').replace('_SX150', '_SX600')" :alt="item.title" />
              <div v-else class="detail-poster-fallback"><span>{{ item.title?.charAt(0) }}</span></div>
              <label class="detail-poster-upload">
                <span>Change poster</span>
                <input type="file" accept="image/*" class="hidden" @change="uploadPoster" />
              </label>
            </div>

            <dl v-if="hasScores" class="detail-scores">
              <div v-if="item.imdb_rating && item.imdb_rating !== 'N/A'"><dt><ImdbLogo :size="14" /> IMDb</dt><dd>{{ item.imdb_rating }}</dd></div>
              <div v-if="item.rt_score && item.rt_score !== 'N/A'"><dt><RtLogo :size="14" /> Rotten Tomatoes</dt><dd>{{ item.rt_score }}</dd></div>
              <div v-if="item.rt_audience"><dt><PopcornIcon :size="14" /> RT audience</dt><dd>{{ item.rt_audience }}</dd></div>
              <div v-if="item.metascore && item.metascore !== 'N/A'"><dt><McLogo :size="14" /> Metacritic</dt><dd>{{ item.metascore }}</dd></div>
              <div v-if="item.letterboxd"><dt><LetterboxdLogo :size="14" /> Letterboxd</dt><dd>{{ item.letterboxd }}<span class="score-scale">/5</span></dd></div>
              <div v-if="item.trakt"><dt><TraktLogo :size="14" /> Trakt</dt><dd>{{ item.trakt }}</dd></div>
            </dl>
          </aside>

          <!-- Details -->
          <div class="detail-main">
            <h1 class="detail-title">{{ item.title }}</h1>
            <div class="detail-meta">
              <span>{{ item.year }}{{ item.runtime && item.runtime !== 'N/A' ? ' · ' + item.runtime : '' }}{{ item.genre ? ' · ' + item.genre : '' }}</span>
            </div>
            <!-- Your own state for this title: one quiet row, no panel. -->
            <div class="title-actions" role="group" aria-label="Your library">
              <button type="button" class="title-action" :class="{ 'is-on': form.status === 'watched' }" :aria-pressed="form.status === 'watched'"
                @click="updateStatus(form.status === 'watched' ? 'want_to_watch' : 'watched')">
                <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"/></svg>
                Watched
              </button>
              <button type="button" class="title-action" :class="{ 'is-on': item.watch_next }" :aria-pressed="!!item.watch_next" @click="toggleWatchNext">
                <svg width="13" height="13" viewBox="0 0 24 24" :fill="item.watch_next ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2" stroke-linejoin="round" aria-hidden="true"><path d="M5 3h14a1 1 0 0 1 1 1v17l-7-4-7 4V4a1 1 0 0 1 1-1z"/></svg>
                Watch next
              </button>
              <label class="title-action is-select" :class="{ 'is-on': form.personal_rating > 0 }">
                <StarIcon :size="13" />
                <span v-if="form.personal_rating > 0" class="title-action-data">{{ form.personal_rating }}<span class="title-action-of">/10</span></span>
                <span v-else>Rate</span>
                <select v-model="form.personal_rating" @change="updateRating" aria-label="My rating">
                  <option :value="0">No rating</option>
                  <option v-for="n in 10" :key="n" :value="11 - n">{{ 11 - n }} / 10</option>
                </select>
              </label>
              <button type="button" @click="deleteItem" aria-label="Delete title" title="Delete title" class="title-action is-danger">
                <svg width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" viewBox="0 0 24 24" aria-hidden="true">
                  <polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14H6L5 6"/><path d="M10 11v6M14 11v6"/><path d="M9 6V4h6v2"/>
                </svg>
                <span class="title-action-label">Delete</span>
              </button>
              <span v-if="saveMessage" class="title-actions-status" :class="{ 'is-error': saveState === 'error' }" role="status" aria-live="polite">{{ saveMessage }}</span>
            </div>

            <p v-if="item.plot && item.plot !== 'N/A'" class="detail-plot">{{ item.plot }}</p>

            <div class="title-note">
              <textarea v-if="noteOpen || form.notes" ref="noteField" id="my-notes" v-model="form.notes" @blur="closeNote" @input="fitNote"
                rows="1" class="title-note-field" aria-label="Your note" placeholder="Who recommended it, or what you thought"></textarea>
              <button v-else type="button" class="text-action title-note-add" @click="openNote">Add a note</button>
            </div>

            <dl class="detail-credits">
              <div v-if="item.director && item.director !== 'N/A'">
                <dt>Director</dt>
                <dd><router-link v-for="name in splitNames(item.director)" :key="name" :to="personPath(name)" class="detail-name">{{ name }}</router-link></dd>
              </div>
              <div v-if="item.actors && item.actors !== 'N/A'">
                <dt>Cast</dt>
                <dd><router-link v-for="name in splitNames(item.actors)" :key="name" :to="personPath(name)" class="detail-name">{{ name }}</router-link></dd>
              </div>
            </dl>

            <!-- Trailer -->
            <section v-if="trailerKey" class="detail-section">
              <div class="detail-section-head">
                <h2>Trailer</h2>
                <button type="button" @click="openCinema" class="secondary-action btn-sm">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8 3H5a2 2 0 0 0-2 2v3M21 8V5a2 2 0 0 0-2-2h-3M3 16v3a2 2 0 0 0 2 2h3M16 21h3a2 2 0 0 0 2-2v-3"/></svg>
                  Cinema
                </button>
              </div>
              <div class="detail-video">
                <iframe ref="mainTrailerRef" :src="youtubeEmbedUrl(trailerKey, { origin: pageOrigin })" @load="mainPlayer.listen()"
                  :title="(item?.title || 'Movie') + ' trailer'" allow="autoplay; encrypted-media" referrerpolicy="strict-origin-when-cross-origin" allowfullscreen></iframe>
              </div>
            </section>

            <!-- Episodes (series only) -->
            <section v-if="item.type === 'series'" class="detail-section">
              <div class="detail-section-head">
                <h2>Episodes</h2>
                <span v-if="episodeProgress" class="data text-muted">{{ episodeProgress }}</span>
              </div>
              <div v-if="episodeTotal" class="dimension" aria-hidden="true">
                <span class="dimension-done" :style="{ transform: `scaleX(${episodeWatched / episodeTotal})` }"></span>
              </div>
              <div v-if="seasons.length" class="season-strip">
                <button v-for="s in seasons" :key="s.season_number" type="button"
                  @click="selectSeason(s.season_number)" :aria-pressed="activeSeason === s.season_number"
                  class="genre-button" :class="{ active: activeSeason === s.season_number }">
                  Season {{ s.season_number }}
                  <span v-if="s.episodes_stored > 0" class="season-count">{{ s.episodes_watched }}/{{ s.episodes_stored }}</span>
                </button>
              </div>
              <div v-if="seasonsLoading" class="detail-state is-compact">
                <svg class="animate-spin w-5 h-5" fill="none" viewBox="0 0 24 24" aria-hidden="true"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/></svg>
              </div>
              <div v-if="activeSeasonEpisodes.length" class="season-actions">
                <button type="button" @click="markSeasonWatched(true)" class="secondary-action btn-sm">Mark all seen</button>
                <button type="button" @click="markSeasonWatched(false)" class="text-action">Unmark all</button>
              </div>
              <ol class="episode-list">
                <li v-for="ep in activeSeasonEpisodes" :key="ep.id" class="episode-row" :class="{ 'is-seen': ep.watched }">
                  <button type="button" @click="toggleEpisode(ep)" class="episode-check" :class="{ active: ep.watched }"
                    :aria-pressed="!!ep.watched" :aria-label="(ep.watched ? 'Mark unseen: ' : 'Mark seen: ') + (ep.title || 'Episode ' + ep.episode)">
                    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"/></svg>
                  </button>
                  <img v-if="ep.still_path" :src="ep.still_path" :alt="ep.title" class="episode-still" loading="lazy" />
                  <div class="min-w-0 flex-1">
                    <div class="episode-title"><span class="data">{{ ep.episode }}</span> {{ ep.title || 'Episode ' + ep.episode }}</div>
                    <div class="episode-meta">
                      <span v-if="ep.air_date">{{ ep.air_date }}</span>
                      <span v-if="ep.runtime"> · {{ ep.runtime }} min</span>
                    </div>
                  </div>
                </li>
              </ol>
              <p v-if="seasons.length && !activeSeasonEpisodes.length && !seasonsLoading" class="detail-note">No episodes loaded for this season.</p>
              <p v-if="!seasons.length && !seasonsLoading" class="detail-note">Loading season data…</p>
            </section>

            <!-- Streaming -->
            <section v-if="providers !== null" class="detail-section">
              <div class="detail-section-head"><h2>Where to watch <span aria-hidden="true">{{ providers.flag }}</span></h2></div>
              <div v-if="providers.providers?.length" class="provider-group">
                <div class="field-label">Stream / borrow</div>
                <div class="provider-list">
                  <a v-for="p in providers.providers" :key="p.name" :href="httpsHref(p.web, providers.link)" target="_blank" rel="noopener" class="provider-chip">
                    <img :src="'https://image.tmdb.org/t/p/original' + p.logo" alt="" />
                    {{ p.name }}
                  </a>
                </div>
              </div>
              <div v-if="providers.rent?.length" class="provider-group">
                <div class="field-label">Rent</div>
                <div class="provider-list">
                  <a v-for="p in providers.rent" :key="p.name" :href="httpsHref(p.web, providers.link)" target="_blank" rel="noopener" class="provider-chip is-quiet">
                    <img :src="'https://image.tmdb.org/t/p/original' + p.logo" alt="" />
                    {{ p.name }}
                  </a>
                </div>
              </div>
              <p v-if="!providers.providers?.length && !providers.rent?.length" class="detail-note">Not available on Finnish services</p>
              <p v-if="providers.source" class="detail-source">
                Reported by {{ providers.source }}<span v-if="providerUpdatedLabel"> · feed updated {{ providerUpdatedLabel }}</span>. Provider catalogs can lag.
              </p>
            </section>

            <!-- Streaming elsewhere (VPN) -->
            <section v-if="providers !== null && providers.other?.length" class="detail-section">
              <button type="button" @click="vpnOpen = !vpnOpen" class="vpn-toggle" :aria-expanded="vpnOpen">
                <span class="flex items-center gap-2">
                  <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" aria-hidden="true">
                    <circle cx="12" cy="12" r="10"/><path d="M2 12h20"/><path d="M12 2a15.3 15.3 0 0 1 0 20"/><path d="M12 2a15.3 15.3 0 0 0 0 20"/>
                  </svg>
                  Available via VPN
                </span>
                <svg :class="vpnOpen ? 'rotate-180' : ''" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24" class="transition-transform duration-200 shrink-0" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg>
              </button>
              <div v-if="vpnOpen" class="vpn-body">
                <div v-for="c in providers.other" :key="c.country" class="provider-group">
                  <div class="field-label">{{ c.flag }} {{ c.country }}</div>
                  <div class="provider-list">
                    <a v-for="p in c.flatrate" :key="'s-' + p.name" :href="httpsHref(c.link)" target="_blank" rel="noopener" class="provider-chip">
                      <img :src="'https://image.tmdb.org/t/p/original' + p.logo" alt="" />
                      {{ p.name }}
                    </a>
                    <a v-for="p in c.rent" :key="'r-' + p.name" :href="httpsHref(c.link)" target="_blank" rel="noopener" class="provider-chip is-quiet">
                      <img :src="'https://image.tmdb.org/t/p/original' + p.logo" alt="" />
                      {{ p.name }} <span class="provider-kind">rent</span>
                    </a>
                  </div>
                </div>
              </div>
            </section>
          </div>
        </div>

        <!-- Similar -->
        <section v-if="similar.length" class="similar">
          <div class="detail-section-head">
            <h2>More like this</h2>
            <button type="button" @click="fetchSimilar" class="detail-icon-button" aria-label="Show other suggestions" title="Show other suggestions">
              <svg width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.75" viewBox="0 0 24 24" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M4 4v5h5M20 20v-5h-5"/><path stroke-linecap="round" d="M20.49 9A9 9 0 0 0 5.64 5.64L4 4m16 16l-1.64-1.64A9 9 0 0 1 3.51 15"/></svg>
            </button>
          </div>
          <div class="similar-grid">
            <div v-for="s in similar" :key="s.tmdb_id" class="discover-card" role="button" tabindex="0" @click="openPreview(s)" @keydown.enter="openPreview(s)">
              <div class="discover-poster"><img :src="s.poster" :alt="s.title" loading="lazy" /></div>
              <div class="movie-title">{{ s.title }}</div>
              <div class="movie-meta">{{ s.year }}<span v-if="s.rating > 0"> · <StarIcon :size="11" /> {{ s.rating }}</span></div>
            </div>
          </div>
        </section>
      </div>
    </main>
    <!-- Cinematic Preview Modal -->
    <Teleport to="body">
      <Transition name="cinema-fade">
      <div v-if="preview" ref="previewDialogRef" tabindex="-1" class="fixed inset-0 z-50 flex items-end sm:items-center justify-center" role="dialog" aria-modal="true" aria-label="Movie preview">
        <div class="absolute inset-0 bg-[rgb(5_6_8/.82)]" aria-hidden="true" @click="closePreview"></div>
        <div class="relative w-full sm:max-w-3xl lg:max-w-4xl mx-auto px-2 sm:px-0">
        <div class="preview-window max-h-[90vh] overflow-y-auto">
          <!-- Loading -->
          <div v-if="previewLoading" class="flex items-center justify-center py-32">
            <svg class="animate-spin w-6 h-6 text-white/30" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/></svg>
          </div>
          <div v-else-if="previewData">
            <!-- Hero: Trailer or Poster with overlay -->
            <div class="relative">
              <div v-if="previewData.trailer_key" class="aspect-video w-full bg-black">
                <iframe :src="'https://www.youtube.com/embed/' + encodeURIComponent(previewData.trailer_key) + '?autoplay=1&rel=0&modestbranding=1&color=white'"
                  class="w-full h-full" :title="(previewData?.title || 'Movie') + ' trailer'" frameborder="0" allow="autoplay; encrypted-media" referrerpolicy="strict-origin-when-cross-origin" allowfullscreen></iframe>
              </div>
              <div v-else-if="previewData.poster" class="aspect-video w-full overflow-hidden flex items-center justify-center bg-black">
                <img :src="previewData.poster" :alt="previewData.title" class="h-full object-contain" />
              </div>
              <!-- Gradient overlay with title -->
              <div class="preview-caption pointer-events-none">
                <h3 class="preview-title">{{ previewData.title }}</h3>
                <div class="preview-meta">
                  <span v-if="previewData.year">{{ previewData.year?.slice(0,4) }}</span>
                  <span v-if="previewData.runtime">· {{ previewData.runtime }} min</span>
                  <span v-if="previewData.rating && previewData.rating !== '0.0'">· <StarIcon :size="12" /> {{ previewData.rating }}</span>
                </div>
              </div>
            </div>
            <!-- Info -->
            <div class="preview-body">
              <div v-if="previewData.genres?.length" class="flex flex-wrap gap-1.5 mb-4">
                <span v-for="g in previewData.genres" :key="g" class="preview-tag">{{ g }}</span>
              </div>
              <p v-if="previewData.overview" class="preview-overview">{{ previewData.overview }}</p>
              <!-- Actions row -->
              <div class="preview-actions">
                <div v-if="previewInLibrary" class="preview-done">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"/></svg> In library
                </div>
                <button v-else @click="addFromPreview"
                  :disabled="previewAdding || !previewData?.imdb_id"
                  class="preview-primary">
                  <template v-if="!previewAdding"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" aria-hidden="true"><path d="M12 5v14M5 12h14"/></svg></template>{{ previewAdding ? 'Adding…' : 'Add to library' }}
                </button>
                <div v-if="previewMarkedSeen" class="preview-done">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"/></svg> Seen
                </div>
                <button v-else @click="addAndMarkSeen"
                  :disabled="previewMarkingSeen || !previewData?.imdb_id"
                  class="preview-secondary">
                  <template v-if="!previewMarkingSeen"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"/></svg></template>{{ previewMarkingSeen ? 'Saving…' : 'Seen' }}
                </button>
                <a v-if="previewData.imdb_id" :href="'https://www.imdb.com/title/' + previewData.imdb_id" target="_blank" rel="noopener"
                  class="preview-quiet">
                  <ImdbLogo :size="14" /> IMDb
                </a>
              </div>
              <p v-if="previewMessage" class="text-sm mb-1" :style="previewMessageKind === 'error' ? 'color: #fca5a5' : 'color: rgba(255,255,255,0.72)'" role="status" aria-live="polite">{{ previewMessage }}</p>
            </div>
          </div>
        </div>
          <!-- Close -->
          <button ref="previewCloseRef" @click="closePreview" aria-label="Close preview" class="preview-close absolute top-3 right-5 sm:right-3 z-[60]">
            <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24"><path stroke-linecap="round" d="M18 6L6 18M6 6l12 12"/></svg>
          </button>
        </div>
      </div>
      </Transition>
    </Teleport>

    <!-- Person Modal -->

    <!-- Cinema Mode -->
    <Teleport to="body">
      <Transition name="cinema-fade">
      <div v-if="cinemaMode" ref="cinemaDialogRef" tabindex="-1" class="fixed inset-0 z-50 bg-black flex items-center justify-center" role="dialog" aria-modal="true" aria-label="Cinema mode trailer">
        <div class="w-full h-full flex items-center justify-center">
          <div class="cinema-stage">
            <iframe ref="cinemaTrailerRef" :src="youtubeEmbedUrl(trailerKey, { autoplay: true, start: cinemaStart, origin: pageOrigin })" @load="cinemaPlayer.listen()"
              class="w-full h-full rounded-xl" :title="(item?.title || 'Movie') + ' trailer - cinema mode'" frameborder="0" allow="autoplay; encrypted-media" referrerpolicy="strict-origin-when-cross-origin" allowfullscreen></iframe>
          </div>
        </div>
        <button ref="cinemaCloseRef" @click="closeCinema" aria-label="Close cinema mode"
          class="preview-close absolute top-6 right-6 z-[60]">
          <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24"><path stroke-linecap="round" d="M18 6L6 18M6 6l12 12"/></svg>
        </button>
      </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { httpsHref } from '../lib/safeUrl.js'
import VidiLogo from '../components/icons/VidiLogo.vue'
import ImdbLogo from '../components/icons/ImdbLogo.vue'
import RtLogo from '../components/icons/RtLogo.vue'
import McLogo from '../components/icons/McLogo.vue'
import PopcornIcon from '../components/icons/PopcornIcon.vue'
import LetterboxdLogo from '../components/icons/LetterboxdLogo.vue'
import TraktLogo from '../components/icons/TraktLogo.vue'
import StarIcon from '../components/icons/StarIcon.vue'
import { personPath } from '../lib/people.js'
import { useDialogA11y } from '../composables/useDialogA11y.js'
import { youtubeEmbedUrl, trackYouTubePlayer } from '../lib/youtubeEmbed.js'

const route = useRoute()
const router = useRouter()
const item = ref(null)
const form = ref({ status: 'want_to_watch', personal_rating: 0, notes: '' })
const loading = ref(true)
const providers = ref(null)
const providerUpdatedLabel = computed(() => {
  if (!providers.value?.updated_at) return ''
  const date = new Date(providers.value.updated_at)
  if (Number.isNaN(date.getTime())) return ''
  return new Intl.DateTimeFormat('en-FI', { dateStyle: 'medium' }).format(date)
})
const trailerKey = ref(null)
const similar = ref([])
const vpnOpen = ref(false)
const cinemaMode = ref(false)
const saveState = ref('idle')
const saveMessage = ref('')
const lastSavedForm = ref({ status: 'want_to_watch', personal_rating: 0, notes: '' })
let savedTimer = null

// Episodes
const seasons = ref([])
const episodes = ref([])
const activeSeason = ref(1)
const seasonsLoading = ref(false)

const activeSeasonEpisodes = computed(() =>
  episodes.value.filter(e => e.season === activeSeason.value)
)

const episodeTotal = computed(() => episodes.value.length)
const episodeWatched = computed(() => episodes.value.filter(e => e.watched).length)
const episodeProgress = computed(() => episodeTotal.value ? `${episodeWatched.value}/${episodeTotal.value} seen` : '')
const hasScores = computed(() => ['imdb_rating', 'rt_score', 'rt_audience', 'metascore', 'letterboxd', 'trakt'].some(k => item.value?.[k] && item.value[k] !== 'N/A'))

function fetchSimilar() {
  if (!item.value) return
  fetch(`/api/items/${item.value.id}/similar`).then(r => r.json()).then(d => { similar.value = d }).catch(() => {})
}
const preview = ref(null)
const previewData = ref(null)
const previewLoading = ref(false)
const previewAdding = ref(false)
const previewMarkingSeen = ref(false)
const previewMarkedSeen = ref(false)
const previewMessage = ref('')
const previewMessageKind = ref('status')
const previewDialogRef = ref(null)
const previewCloseRef = ref(null)
const cinemaDialogRef = ref(null)
const cinemaCloseRef = ref(null)
function closePreview() {
  preview.value = null
  previewDialogControls.deactivate()
}
// Cinema continues the inline trailer: pause it and start the big player at
// the same second. Closing hands the position back to the (paused) inline one.
const pageOrigin = window.location.origin
const mainTrailerRef = ref(null)
const cinemaTrailerRef = ref(null)
const cinemaStart = ref(0)
const mainPlayer = trackYouTubePlayer(() => mainTrailerRef.value)
const cinemaPlayer = trackYouTubePlayer(() => cinemaTrailerRef.value)
onUnmounted(() => { mainPlayer.dispose(); cinemaPlayer.dispose() })

function openCinema() {
  cinemaStart.value = mainPlayer.time()
  cinemaPlayer.setTime(cinemaStart.value)
  mainPlayer.command('pauseVideo')
  cinemaMode.value = true
  cinemaDialogControls.activate()
}
function closeCinema() {
  const reached = cinemaPlayer.time()
  // seekTo keeps a paused video paused; only sync back if the inline player had started.
  if (mainPlayer.time() > 0 && reached > 0) {
    mainPlayer.command('seekTo', [reached, true])
    mainPlayer.setTime(reached)
  }
  cinemaMode.value = false
  cinemaDialogControls.deactivate()
}
const previewDialogControls = useDialogA11y(preview, previewDialogRef, closePreview, previewCloseRef)
const cinemaDialogControls = useDialogA11y(cinemaMode, cinemaDialogRef, closeCinema, cinemaCloseRef)

const previewInLibrary = ref(false)
const previewLibraryId = ref(null)

async function addFromPreview() {
  previewAdding.value = true
  previewMessage.value = ''
  try {
    const imdbId = previewData.value?.imdb_id
    if (imdbId) {
      const res = await fetch('/api/items', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ imdb_id: imdbId }),
      })
      if (!res.ok) throw new Error('Could not add this title to your library.')
      const data = await res.json()
      previewInLibrary.value = true
      previewLibraryId.value = data.id || null
      previewMessageKind.value = 'status'
      previewMessage.value = 'Added to your library.'
    }
  } catch (error) {
    previewMessageKind.value = 'error'
    previewMessage.value = error?.message || 'Could not add this title. Try again.'
  }
  previewAdding.value = false
}

async function addAndMarkSeen() {
  previewMarkingSeen.value = true
  previewMessage.value = ''
  try {
    const imdbId = previewData.value?.imdb_id
    if (imdbId) {
      let itemId = previewLibraryId.value
      if (!itemId) {
        const res = await fetch('/api/items', {
          method: 'POST', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ imdb_id: imdbId }),
        })
        if (!res.ok) throw new Error('Could not add this title to your library.')
        const data = await res.json()
        itemId = data.id
        previewInLibrary.value = true
        previewLibraryId.value = itemId
      }
      if (itemId) {
        const update = await fetch(`/api/items/${itemId}`, {
          method: 'PATCH', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ status: 'watched' }),
        })
        if (!update.ok) throw new Error('The title was added, but its watched status was not saved.')
        previewMarkedSeen.value = true
        previewMessageKind.value = 'status'
        previewMessage.value = 'Marked as seen.'
      }
    }
  } catch (error) {
    previewMessageKind.value = 'error'
    previewMessage.value = error?.message || 'Could not mark this title as seen. Try again.'
  }
  previewMarkingSeen.value = false
}

async function openPreview(s) {
  preview.value = s
  previewDialogControls.activate()
  previewData.value = null
  previewLoading.value = true
  previewAdding.value = false
  previewInLibrary.value = false
  previewLibraryId.value = null
  previewMarkingSeen.value = false
  previewMarkedSeen.value = false
  previewMessage.value = ''
  try {
    const r = await fetch(`/api/tmdb-preview/${s.media_type}/${s.tmdb_id}`)
    previewData.value = await r.json()
    // Check if already in library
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
  } catch (e) {
    previewData.value = { title: s.title, year: s.year, poster: s.poster }
  }
  previewLoading.value = false
}

async function fetchSeasons(id) {
  seasonsLoading.value = true
  try {
    const r = await fetch(`/api/episodes/${id}/seasons`)
    seasons.value = await r.json()
    // Auto-fetch episodes for all seasons
    for (const s of seasons.value) {
      if (s.episodes_stored === 0) {
        await fetch(`/api/episodes/${id}/fetch/${s.season_number}`, { method: 'POST' })
      }
    }
    // Load all episodes
    const er = await fetch(`/api/episodes/${id}`)
    episodes.value = await er.json()
    // Refresh season counts
    const sr = await fetch(`/api/episodes/${id}/seasons`)
    seasons.value = await sr.json()
    // Select first unwatched season or season 1
    const firstUnwatched = seasons.value.find(s => s.episodes_watched < s.episodes_stored)
    activeSeason.value = firstUnwatched?.season_number || 1
  } catch (e) { console.error('Failed to fetch seasons:', e) }
  seasonsLoading.value = false
}

function selectSeason(n) { activeSeason.value = n }

// A series is watched only when every episode is seen. The server enforces
// it on every episode change; mirror the result here without another save.
function syncSeriesWatched() {
  if (!item.value || item.value.type !== 'series' || !episodeTotal.value) return
  const status = episodeWatched.value === episodeTotal.value ? 'watched' : 'want_to_watch'
  form.value.status = status
  lastSavedForm.value.status = status
  item.value.status = status
}

async function checkAllWatched() {
  if (!item.value || !seasons.value.length) return
  const sr = await fetch(`/api/episodes/${item.value.id}/seasons`)
  seasons.value = await sr.json()
  syncSeriesWatched()
}

async function toggleEpisode(ep) {
  const newVal = !ep.watched
  ep.watched = newVal
  await fetch(`/api/episodes/${item.value.id}/${ep.season}/${ep.episode}`, {
    method: 'PATCH', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ watched: newVal }),
  })
  // Update season counts locally
  const s = seasons.value.find(s => s.season_number === ep.season)
  if (s) { s.episodes_watched += newVal ? 1 : -1 }
  await checkAllWatched()
}

async function markSeasonWatched(watched) {
  await fetch(`/api/episodes/${item.value.id}/season/${activeSeason.value}`, {
    method: 'PATCH', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ watched }),
  })
  activeSeasonEpisodes.value.forEach(ep => { ep.watched = watched })
  const s = seasons.value.find(s => s.season_number === activeSeason.value)
  if (s) { s.episodes_watched = watched ? s.episodes_stored : 0 }
  await checkAllWatched()
}

async function load() {
  loading.value = true
  const slug = route.params.slug
  const isNumeric = /^\d+$/.test(slug)
  const url = isNumeric ? `/api/items/${slug}` : `/api/items/by-slug/${slug}`
  const r = await fetch(url)
  if (!r.ok) { item.value = null; loading.value = false; return }
  const d = await r.json()
  item.value = d
  form.value = { status: d.status === 'watched' ? 'watched' : 'want_to_watch', personal_rating: d.personal_rating || 0, notes: d.notes || '' }
  lastSavedForm.value = { ...form.value }
  document.title = d.title + ' — Vidi'
  const provCountry = localStorage.getItem('vidi_country') || 'FI'
  fetch(`/api/items/${d.id}/providers?country=${provCountry}`).then(r => r.json()).then(d => { providers.value = d }).catch(() => {})
  fetch(`/api/items/${d.id}/trailer`).then(r => r.json()).then(d => { if (d.key) trailerKey.value = d.key }).catch(() => {})
  fetchSimilar()
  if (d.type === 'series') fetchSeasons(d.id)
  loading.value = false
}

async function save(rollback = null) {
  saveState.value = 'saving'
  saveMessage.value = 'Saving…'
  clearTimeout(savedTimer)
  try {
    const response = await fetch(`/api/items/${item.value.id}`, {
      method: 'PATCH', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(form.value)
    })
    if (!response.ok) throw new Error('Your changes were not saved.')
    lastSavedForm.value = { ...form.value }
    item.value.status = form.value.status
    saveState.value = 'saved'
    saveMessage.value = 'Saved'
    savedTimer = setTimeout(() => { saveMessage.value = ''; saveState.value = 'idle' }, 2200)
    return true
  } catch (error) {
    if (rollback) Object.assign(form.value, rollback)
    saveState.value = 'error'
    saveMessage.value = error?.message || 'Could not save. Try again.'
    return false
  }
}

async function updateStatus(status) {
  // On a tracked series, Watched means every episode; say so before changing them all.
  const tracked = item.value?.type === 'series' && episodeTotal.value > 0
  if (tracked) {
    const unseen = episodeTotal.value - episodeWatched.value
    const question = status === 'watched'
      ? `Mark all ${unseen} unseen ${unseen === 1 ? 'episode' : 'episodes'} as seen?`
      : `Mark all ${episodeWatched.value} seen ${episodeWatched.value === 1 ? 'episode' : 'episodes'} as unseen?`
    if (!confirm(question)) return
  }
  const previous = form.value.status
  form.value.status = status
  const ok = await save({ status: previous })
  if (ok && tracked) {
    episodes.value.forEach(ep => { ep.watched = status === 'watched' })
    await checkAllWatched()
  }
}

function updateRating() {
  save({ personal_rating: lastSavedForm.value.personal_rating })
}

const noteOpen = ref(false)
const noteField = ref(null)
watch(() => form.value.notes, () => nextTick(fitNote))
function fitNote() {
  const el = noteField.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = el.scrollHeight + 'px'
}
async function openNote() {
  noteOpen.value = true
  await nextTick()
  fitNote()
  noteField.value?.focus()
}
function closeNote() {
  noteOpen.value = false
  if (form.value.notes !== lastSavedForm.value.notes) save({ notes: lastSavedForm.value.notes })
}

async function toggleWatchNext() {
  const val = item.value.watch_next ? 0 : 1
  const previous = item.value.watch_next
  item.value.watch_next = val
  saveState.value = 'saving'
  saveMessage.value = 'Saving…'
  try {
    const response = await fetch(`/api/items/${item.value.id}`, {
      method: 'PATCH', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ watch_next: val }),
    })
    if (!response.ok) throw new Error('Watch next was not updated.')
    saveState.value = 'saved'
    saveMessage.value = val ? 'Added to Watch next' : 'Removed from Watch next'
    clearTimeout(savedTimer)
    savedTimer = setTimeout(() => { saveMessage.value = ''; saveState.value = 'idle' }, 2200)
  } catch (error) {
    item.value.watch_next = previous
    saveState.value = 'error'
    saveMessage.value = error?.message || 'Could not update Watch next. Try again.'
  }
}

async function uploadPoster(event) {
  const file = event.target.files[0]
  // Lets the same file be chosen again after a failed attempt.
  event.target.value = ''
  if (!file) return
  clearTimeout(savedTimer)
  const fail = message => {
    saveState.value = 'error'
    saveMessage.value = message || 'Could not update the poster. Try another image.'
  }
  // The server's limit; it drops the connection on larger uploads instead of answering.
  if (file.size > 20 * 1024 * 1024) return fail('The image is larger than 20 MB.')
  const form2 = new FormData()
  form2.append('poster', file)
  saveState.value = 'saving'
  saveMessage.value = 'Uploading…'
  try {
    const r = await fetch(`/api/items/${item.value.id}/poster`, { method: 'POST', body: form2 })
    const d = await r.json().catch(() => null)
    if (!r.ok || !d?.poster) return fail(d?.error)
    item.value.poster = d.poster + '?t=' + Date.now()
    item.value.poster_sm = d.poster_sm + '?t=' + Date.now()
    saveState.value = 'saved'
    saveMessage.value = 'Poster updated'
  } catch {
    fail()
  }
}

async function deleteItem() {
  if (!confirm('Delete this title?')) return
  const response = await fetch(`/api/items/${item.value.id}`, { method: 'DELETE' })
  if (response.ok) router.push('/')
  else {
    saveState.value = 'error'
    saveMessage.value = 'Could not delete this title. Try again.'
  }
}

function splitNames(str) {
  return str.split(',').map(s => s.trim()).filter(Boolean)
}


onMounted(load)
onUnmounted(() => clearTimeout(savedTimer))
</script>