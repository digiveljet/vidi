<template>
  <Teleport to="body">
    <Transition name="modal-fade">
      <div v-if="open" ref="dialogRef" tabindex="-1" class="fixed inset-0 z-50 flex items-center justify-center px-4" role="dialog" aria-modal="true" aria-labelledby="settings-title">
        <div class="dialog-backdrop" aria-hidden="true" @click="close"></div>
        <div class="editorial-dialog settings-window relative w-full max-w-md">
          <div class="dialog-header justify-between">
            <h2 id="settings-title" class="dialog-title">Settings</h2>
            <button ref="closeButtonRef" type="button" @click="close" aria-label="Close settings" class="icon-button">
              <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" aria-hidden="true"><path stroke-linecap="round" d="M18 6L6 18M6 6l12 12"/></svg>
            </button>
          </div>

          <div class="settings-tabs" role="tablist" aria-label="Settings sections">
            <button v-for="tab in tabs" :key="tab.id" :id="`settings-tab-${tab.id}`" type="button" role="tab" class="discover-tab"
              :class="{ active: activeTab === tab.id }" :aria-selected="activeTab === tab.id" :aria-controls="`settings-panel-${tab.id}`"
              :tabindex="activeTab === tab.id ? 0 : -1" @click="activeTab = tab.id" @keydown.right.prevent="moveTab(1)" @keydown.left.prevent="moveTab(-1)">{{ tab.label }}</button>
          </div>

          <div v-if="activeTab === 'developer'" id="settings-panel-developer" class="settings-body" role="tabpanel" aria-labelledby="settings-tab-developer">
            <div class="my-vidi-field">
              <span class="field-label" id="missing-posters-label">Fetch missing posters</span>
              <p class="field-help">Looks up artwork only for titles that have no poster. Titles that already have one, including your uploads, are left alone.</p>
              <p class="missing-status" role="status" aria-live="polite">{{ missingStatus }}</p>
              <div class="missing-action">
                <button type="button" class="secondary-action btn-sm" :disabled="missing.running || !missing.loaded || missing.count === 0" aria-describedby="missing-posters-label" @click="fetchMissing">
                  {{ missing.running ? 'Fetching posters…' : 'Fetch missing posters' }}
                </button>
              </div>
              <ul v-if="missing.list.length" class="device-list" :aria-label="missing.ran ? 'Titles still without a poster' : 'Titles without a poster'">
                <li v-for="t in missing.list" :key="t.id">
                  <router-link class="device-name missing-link" :to="t.slug ? `/movie/${t.slug}` : `/movie/${t.id}`" @click="close">{{ t.title }}</router-link>
                  <span v-if="t.year" class="data device-expiry">{{ t.year }}</span>
                </li>
              </ul>
              <p v-if="missing.ran && missing.list.length" class="field-help">No poster was found for these. Open a title and use Change poster to upload one.</p>
            </div>

            <div class="my-vidi-field">
              <span class="field-label" id="missing-ratings-label">Fetch missing ratings</span>
              <p class="field-help">Checks MDBList again for titles without an IMDb or Rotten Tomatoes rating, usually new releases. This also runs every night.</p>
              <p class="missing-status" role="status" aria-live="polite">{{ ratingsStatus }}</p>
              <div class="missing-action">
                <button type="button" class="secondary-action btn-sm" :disabled="ratings.running || !ratings.loaded || !ratings.enabled || ratings.count === 0" aria-describedby="missing-ratings-label" @click="fetchMissingRatings">
                  {{ ratings.running ? 'Fetching ratings…' : 'Fetch missing ratings' }}
                </button>
              </div>
              <ul v-if="ratings.list.length" class="device-list" :aria-label="ratings.ran ? 'Titles still missing ratings' : 'Titles missing ratings'">
                <li v-for="t in ratings.list" :key="t.id">
                  <router-link class="device-name missing-link" :to="t.slug ? `/movie/${t.slug}` : `/movie/${t.id}`" @click="close">{{ t.title }}</router-link>
                  <span class="data device-expiry">{{ t.missing.join(', ') }}<template v-if="t.year"> · {{ t.year }}</template></span>
                </li>
              </ul>
              <p v-if="ratings.ran && ratings.list.length" class="field-help">MDBList has no rating for these yet. Unreleased titles fill in after release.</p>
            </div>
          </div>

          <div v-else id="settings-panel-general" class="settings-body" role="tabpanel" aria-labelledby="settings-tab-general">
            <div class="my-vidi-field">
              <span class="field-label" id="appearance-label">Appearance</span>
              <div class="segmented is-three" role="radiogroup" aria-labelledby="appearance-label">
                <button v-for="opt in themeOptions" :key="opt.value" type="button" @click="setTheme(opt.value)"
                  role="radio" :aria-checked="theme === opt.value" class="segment" :class="{ active: theme === opt.value }">
                  <svg width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.75" viewBox="0 0 24 24" aria-hidden="true">
                    <template v-if="opt.value === 'auto'">
                      <circle cx="12" cy="12" r="9"/><path d="M12 3a9 9 0 0 1 0 18z" fill="currentColor"/>
                    </template>
                    <template v-else-if="opt.value === 'light'">
                      <circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/>
                    </template>
                    <path v-else d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/>
                  </svg>
                  {{ opt.label }}
                </button>
              </div>
              <p v-if="theme === 'auto'" class="field-help">Follows your system — currently {{ resolvedTheme }}</p>
            </div>

            <div class="my-vidi-field">
              <label class="field-label" for="settings-country">Streaming Country</label>
              <div class="select-wrap">
                <select id="settings-country" v-model="selectedCountry" @change="saveCountry" class="square-select field-select">
                  <option v-for="c in countries" :key="c.code" :value="c.code">{{ c.flag }} {{ c.name }}</option>
                </select>
                <svg width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg>
              </div>
              <p class="field-help">Used for "Where to watch" — other countries shown below as VPN options</p>
            </div>

            <div class="my-vidi-field">
              <label class="field-label" for="settings-tz">Timezone</label>
              <div class="select-wrap">
                <select id="settings-tz" v-model="selectedTz" @change="saveTz" class="square-select field-select">
                  <optgroup v-for="group in tzGroups" :key="group.label" :label="group.label">
                    <option v-for="tz in group.zones" :key="tz.value" :value="tz.value">{{ tz.label }}</option>
                  </optgroup>
                </select>
                <svg width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg>
              </div>
              <p class="field-help">Used for release dates and air times</p>
            </div>

            <div v-if="devices.loaded" class="my-vidi-field">
              <span class="field-label" id="devices-label">Apple TV and other devices</span>
              <template v-if="devices.signInRequired">
                <p class="field-help">Devices that can’t use the sign-in page connect with a token. Give them a server address that reaches Vidi directly, not through sign-in.</p>
                <ul v-if="devices.tokens.length" class="device-list" aria-labelledby="devices-label">
                  <li v-for="t in devices.tokens" :key="t.id">
                    <span class="device-name">{{ t.name }}</span>
                    <span class="data device-expiry">until {{ formatDate(t.expires_at) }}</span>
                    <button v-if="devices.canManage" type="button" class="text-action" @click="revokeDevice(t)">Revoke</button>
                  </li>
                </ul>
                <form v-if="devices.canManage" class="device-create" @submit.prevent="createDevice">
                  <label class="sr-only" for="device-name">Device name</label>
                  <input id="device-name" v-model="deviceName" class="field-input" maxlength="60" placeholder="Living room Apple TV" autocomplete="off" />
                  <button type="submit" class="secondary-action btn-sm" :disabled="creatingDevice">{{ creatingDevice ? 'Creating…' : 'Create token' }}</button>
                </form>
                <p v-else class="field-help">Tokens can only be created from a signed-in browser.</p>
                <div v-if="newToken" class="device-token">
                  <label class="field-label" for="device-token">Token for {{ newToken.name }}</label>
                  <textarea id="device-token" ref="tokenRef" readonly rows="7" class="field-input data" :value="newToken.token" @focus="$event.target.select()"></textarea>
                  <div class="device-token-actions">
                    <button type="button" class="secondary-action btn-sm" @click="copyToken">{{ copied ? 'Copied' : 'Copy token' }}</button>
                    <button type="button" class="text-action" @click="newToken = null">Done</button>
                  </div>
                  <p class="field-help">Shown only once. In the Vidi app on your Apple TV, iPhone or iPad, open Settings and paste it into Device token. It works for a year; revoke it here if the device is lost.</p>
                </div>
              </template>
              <p v-else class="field-help">Sign-in is off on this Vidi, so the Apple TV, iPhone and iPad apps connect without a token.</p>
              <p v-if="deviceMessage" class="field-help" role="status" aria-live="polite">{{ deviceMessage }}</p>
            </div>

            <p v-if="appVersion" class="settings-version field-help">
              Vidi
              <a v-if="releaseUrl" :href="releaseUrl" target="_blank" rel="noopener" class="data">{{ appVersion }}</a>
              <span v-else class="data">{{ appVersion }}</span>
            </p>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { ref, reactive, computed, toRef, watch } from 'vue'
import { useTheme } from '../composables/useTheme.js'
import { useDialogA11y } from '../composables/useDialogA11y.js'

const props = defineProps({ open: Boolean })
const emit = defineEmits(['close'])
const dialogRef = ref(null)
const closeButtonRef = ref(null)
const close = () => emit('close')
useDialogA11y(toRef(props, 'open'), dialogRef, close, closeButtonRef)

const tabs = [
  { id: 'general', label: 'General' },
  { id: 'developer', label: 'Developer tools' },
]
const activeTab = ref('general')
function moveTab(step) {
  const i = tabs.findIndex(t => t.id === activeTab.value)
  activeTab.value = tabs[(i + step + tabs.length) % tabs.length].id
  document.getElementById(`settings-tab-${activeTab.value}`)?.focus()
}

// Developer tools: fetch posters for titles that have none.
const missing = reactive({ loaded: false, running: false, ran: false, count: 0, updated: 0, list: [], error: '' })
const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`
const missingStatus = computed(() => {
  if (missing.error) return missing.error
  if (missing.running) return `Looking up ${plural(missing.count, 'title', 'titles')}…`
  if (missing.ran) {
    const left = missing.list.length
    const found = missing.updated ? `Found ${plural(missing.updated, 'poster', 'posters')}.` : 'No new posters found.'
    return left ? `${found} ${plural(left, 'title still has', 'titles still have')} no poster.` : `${found} Every title now has a poster.`
  }
  if (!missing.loaded) return 'Checking your library…'
  return missing.count ? `${plural(missing.count, 'title has', 'titles have')} no poster.` : 'Every title has a poster.'
})

async function loadMissing() {
  missing.error = ''
  try {
    const r = await fetch('/api/metadata/posters/missing')
    if (!r.ok) throw new Error()
    const d = await r.json()
    Object.assign(missing, { loaded: true, count: d.missing, list: d.titles || [] })
  } catch {
    missing.error = 'Could not check posters. Try again.'
  }
}

async function fetchMissing() {
  if (missing.running) return
  Object.assign(missing, { running: true, error: '' })
  try {
    const r = await fetch('/api/metadata/posters/missing', { method: 'POST' })
    const d = await r.json()
    if (!r.ok) throw new Error(d.error || 'Could not fetch posters. Try again.')
    Object.assign(missing, { ran: true, updated: d.updated, list: d.unresolved || [], count: (d.unresolved || []).length })
    if (d.updated) window.dispatchEvent(new CustomEvent('vidi:library-changed'))
  } catch (error) {
    missing.error = error?.message || 'Could not fetch posters. Try again.'
  } finally {
    missing.running = false
  }
}

// Developer tools: re-check ratings for titles missing IMDb or RT.
const ratings = reactive({ loaded: false, enabled: true, running: false, ran: false, count: 0, updated: 0, list: [], error: '' })
const ratingsStatus = computed(() => {
  if (ratings.error) return ratings.error
  if (ratings.running) return `Looking up ${plural(ratings.count, 'title', 'titles')}…`
  if (ratings.ran) {
    const left = ratings.list.length
    const found = ratings.updated ? `Found ratings for ${plural(ratings.updated, 'title', 'titles')}.` : 'No new ratings found.'
    return left ? `${found} ${plural(left, 'title is', 'titles are')} still missing ratings.` : `${found} Every title now has IMDb and RT.`
  }
  if (!ratings.loaded) return 'Checking your library…'
  if (!ratings.enabled) return 'MDBList is not configured on the server.'
  return ratings.count ? `${plural(ratings.count, 'title is', 'titles are')} missing IMDb or RT.` : 'Every title has IMDb and RT.'
})

async function loadMissingRatings() {
  ratings.error = ''
  try {
    const r = await fetch('/api/metadata/ratings/missing')
    if (!r.ok) throw new Error()
    const d = await r.json()
    Object.assign(ratings, { loaded: true, enabled: d.enabled !== false, count: d.missing, list: d.titles || [] })
  } catch {
    ratings.error = 'Could not check ratings. Try again.'
  }
}

async function fetchMissingRatings() {
  if (ratings.running) return
  Object.assign(ratings, { running: true, error: '' })
  try {
    const r = await fetch('/api/metadata/ratings/missing', { method: 'POST' })
    const d = await r.json()
    if (!r.ok) throw new Error(d.error || 'Could not fetch ratings. Try again.')
    Object.assign(ratings, { ran: true, updated: d.updated, list: d.unresolved || [], count: (d.unresolved || []).length })
    if (d.updated) window.dispatchEvent(new CustomEvent('vidi:library-changed'))
  } catch (error) {
    ratings.error = error?.message || 'Could not fetch ratings. Try again.'
  } finally {
    ratings.running = false
  }
}

watch(activeTab, tab => {
  if (tab !== 'developer') return
  if (!missing.running) loadMissing()
  if (!ratings.running) loadMissingRatings()
})

// Release versions are year.month.N; other builds report "dev+<commit>" or a git description.
const appVersion = ref('')
const releaseUrl = computed(() => /^\d{4}\.\d{1,2}\.\d+$/.test(appVersion.value)
  ? `https://github.com/digiveljet/vidi/releases/tag/${appVersion.value}` : '')

async function loadVersion() {
  if (appVersion.value) return
  try {
    const r = await fetch('/api/version')
    if (r.ok) appVersion.value = (await r.json()).version || ''
  } catch {}
}

// Device tokens (Apple TV). The token value is held only until the dialog closes.
const devices = reactive({ loaded: false, signInRequired: false, canManage: false, tokens: [] })
const deviceName = ref('')
const creatingDevice = ref(false)
const deviceMessage = ref('')
const newToken = ref(null)
const copied = ref(false)
const tokenRef = ref(null)

async function loadDevices() {
  try {
    const r = await fetch('/api/machine-tokens')
    if (!r.ok) throw new Error()
    const d = await r.json()
    Object.assign(devices, { loaded: true, signInRequired: !!d.sign_in_required, canManage: !!d.can_manage, tokens: d.tokens || [] })
  } catch {
    devices.loaded = false
  }
}

async function createDevice() {
  creatingDevice.value = true
  deviceMessage.value = ''
  try {
    const r = await fetch('/api/machine-tokens', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: deviceName.value }),
    })
    const d = await r.json()
    if (!r.ok) throw new Error(d.error || 'Could not create a token.')
    newToken.value = { name: d.device.name, token: d.token }
    copied.value = false
    deviceName.value = ''
    await loadDevices()
  } catch (error) {
    deviceMessage.value = error?.message || 'Could not create a token. Try again.'
  } finally {
    creatingDevice.value = false
  }
}

async function revokeDevice(t) {
  if (!confirm(`Revoke the token for “${t.name}”? That device will stop connecting.`)) return
  deviceMessage.value = ''
  try {
    const r = await fetch(`/api/machine-tokens/${encodeURIComponent(t.id)}`, { method: 'DELETE' })
    if (!r.ok) throw new Error((await r.json()).error || 'Could not revoke the token.')
    deviceMessage.value = `Revoked “${t.name}”.`
    await loadDevices()
  } catch (error) {
    deviceMessage.value = error?.message || 'Could not revoke the token. Try again.'
  }
}

async function copyToken() {
  try {
    await navigator.clipboard.writeText(newToken.value.token)
    copied.value = true
  } catch {
    tokenRef.value?.select()
    deviceMessage.value = 'Select the token and copy it with ⌘C.'
  }
}

function formatDate(iso) {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' }).format(d)
}

watch(() => props.open, (open) => {
  if (open) { loadDevices(); loadVersion() }
  else { newToken.value = null; deviceMessage.value = ''; copied.value = false; activeTab.value = 'general'; Object.assign(missing, { ran: false, updated: 0, error: '' }); Object.assign(ratings, { ran: false, updated: 0, error: '' }) }
}, { immediate: true })

const { theme, resolvedTheme, setTheme } = useTheme()
const themeOptions = [
  { value: 'auto', label: 'Auto' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
]

// Country
const countries = [
  { code: 'FI', name: 'Finland',        flag: '🇫🇮' },
  { code: 'US', name: 'United States',  flag: '🇺🇸' },
  { code: 'GB', name: 'United Kingdom', flag: '🇬🇧' },
  { code: 'SE', name: 'Sweden',         flag: '🇸🇪' },
  { code: 'NO', name: 'Norway',         flag: '🇳🇴' },
  { code: 'DE', name: 'Germany',        flag: '🇩🇪' },
  { code: 'CA', name: 'Canada',         flag: '🇨🇦' },
  { code: 'AU', name: 'Australia',      flag: '🇦🇺' },
  { code: 'FR', name: 'France',         flag: '🇫🇷' },
  { code: 'NL', name: 'Netherlands',    flag: '🇳🇱' },
  { code: 'ES', name: 'Spain',          flag: '🇪🇸' },
  { code: 'IT', name: 'Italy',          flag: '🇮🇹' },
  { code: 'JP', name: 'Japan',          flag: '🇯🇵' },
]
const savedCountry = localStorage.getItem('vidi_country') || 'FI'
const selectedCountry = ref(savedCountry)
function saveCountry() {
  localStorage.setItem('vidi_country', selectedCountry.value)
}

// Timezone
const savedTz = localStorage.getItem('vidi_timezone') || Intl.DateTimeFormat().resolvedOptions().timeZone
const selectedTz = ref(savedTz)

function saveTz() {
  localStorage.setItem('vidi_timezone', selectedTz.value)
}

const tzGroups = [
  {
    label: 'Finland / Nordics',
    zones: [
      { value: 'Europe/Helsinki', label: 'Helsinki (EET/EEST)' },
      { value: 'Europe/Stockholm', label: 'Stockholm (CET/CEST)' },
      { value: 'Europe/Oslo', label: 'Oslo (CET/CEST)' },
      { value: 'Europe/Copenhagen', label: 'Copenhagen (CET/CEST)' },
    ],
  },
  {
    label: 'Europe',
    zones: [
      { value: 'Europe/London', label: 'London (GMT/BST)' },
      { value: 'Europe/Paris', label: 'Paris (CET/CEST)' },
      { value: 'Europe/Berlin', label: 'Berlin (CET/CEST)' },
      { value: 'Europe/Amsterdam', label: 'Amsterdam (CET/CEST)' },
      { value: 'Europe/Madrid', label: 'Madrid (CET/CEST)' },
      { value: 'Europe/Rome', label: 'Rome (CET/CEST)' },
      { value: 'Europe/Kyiv', label: 'Kyiv (EET/EEST)' },
      { value: 'Europe/Moscow', label: 'Moscow (MSK)' },
    ],
  },
  {
    label: 'Americas',
    zones: [
      { value: 'America/New_York', label: 'New York (ET)' },
      { value: 'America/Chicago', label: 'Chicago (CT)' },
      { value: 'America/Denver', label: 'Denver (MT)' },
      { value: 'America/Los_Angeles', label: 'Los Angeles (PT)' },
      { value: 'America/Toronto', label: 'Toronto (ET)' },
      { value: 'America/Vancouver', label: 'Vancouver (PT)' },
      { value: 'America/Sao_Paulo', label: 'São Paulo (BRT)' },
    ],
  },
  {
    label: 'Asia / Pacific',
    zones: [
      { value: 'Asia/Dubai', label: 'Dubai (GST)' },
      { value: 'Asia/Kolkata', label: 'Mumbai/Delhi (IST)' },
      { value: 'Asia/Bangkok', label: 'Bangkok (ICT)' },
      { value: 'Asia/Singapore', label: 'Singapore (SGT)' },
      { value: 'Asia/Tokyo', label: 'Tokyo (JST)' },
      { value: 'Asia/Seoul', label: 'Seoul (KST)' },
      { value: 'Asia/Shanghai', label: 'Shanghai (CST)' },
      { value: 'Australia/Sydney', label: 'Sydney (AEST)' },
    ],
  },
  {
    label: 'Other',
    zones: [
      { value: 'UTC', label: 'UTC' },
    ],
  },
]
</script>

<style scoped>
.device-list { margin: 0; padding: 0; list-style: none; border-top: 1px solid var(--line); }
.device-list li { display: flex; align-items: center; gap: .75rem; min-height: 44px; border-bottom: 1px solid var(--line); }
.device-name { flex: 1; min-width: 0; overflow: hidden; color: var(--text); font-size: .9375rem; text-overflow: ellipsis; white-space: nowrap; }
.device-expiry { color: var(--quiet); }
.device-create { display: flex; gap: 6px; }
.device-create .field-input { flex: 1; min-width: 0; }
.device-token { display: grid; gap: .5rem; }
.device-token textarea { word-break: break-all; resize: none; font-size: .75rem; line-height: 1.5; }
/* The device section makes Settings taller than short windows: keep the header and scroll the body. */
.settings-window { display: flex; flex-direction: column; max-height: calc(100dvh - 2rem); }
.settings-window .settings-body { overflow-y: auto; overscroll-behavior: contain; }
.device-token-actions { display: flex; align-items: center; gap: .75rem; }
/* Even space above and below the pills; inset so the first label lines up with the title. */
.settings-tabs { display: flex; gap: 4px; padding: 10px calc(1.25rem - .875rem); border-bottom: 1px solid var(--line); }
/* Each field: label, help and controls on a shared rhythm; controls sit clear of the text above. */
.my-vidi-field { display: grid; gap: .375rem; }
.my-vidi-field > .field-help + :is(form, ul, div, .select-wrap) { margin-top: .5rem; }
.my-vidi-field > .field-label + .select-wrap { margin-top: .25rem; }
.missing-status { margin: .25rem 0 0; color: var(--text); font-size: .9375rem; }
.my-vidi-field > .missing-status + .missing-action { margin-top: .5rem; }
.missing-link { text-decoration: none; }
.missing-link:hover { text-decoration: underline; text-underline-offset: 3px; }
.settings-version { padding-top: 1rem; border-top: 1px solid var(--line); }
.settings-version .data { color: var(--muted); }
.settings-version a { text-decoration: underline; text-decoration-color: var(--line-strong); text-underline-offset: 3px; }
.settings-version a:hover { color: var(--text); }
</style>
