<template>
  <div class="relative" ref="container">
    <!-- Bell button -->
    <button @click="toggle" aria-label="Notifications"
      class="icon-button"
      :class="{ active: open }">
      <svg width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24">
        <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/>
        <path d="M13.73 21a2 2 0 0 1-3.46 0"/>
      </svg>
      <!-- Unread badge -->
      <span v-if="unread > 0"
        class="unread-count">
        {{ unread > 9 ? '9+' : unread }}
      </span>
    </button>

    <!-- Dropdown panel -->
    <Teleport to="body">
      <div v-if="open"
        ref="panel"
        class="notification-panel fixed z-[200] overflow-hidden flex flex-col"
        style="background: var(--surface); max-height: 420px"
        :style="panelStyle">

        <!-- Header -->
        <div class="flex items-center justify-between px-4 py-2.5 shrink-0" style="border-bottom: 1px solid var(--line)">
          <span class="dialog-title !text-base">Updates</span>
          <button v-if="unread > 0" type="button" @click="markAllRead" class="text-action">
            Mark all read
          </button>
        </div>

        <!-- List -->
        <div class="overflow-y-auto flex-1">
          <div v-if="notifications.length === 0" class="flex flex-col items-center justify-center py-10 gap-2" style="color: var(--muted)">
            <svg width="28" height="28" fill="none" stroke="currentColor" stroke-width="1.5" viewBox="0 0 24 24">
              <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/>
              <path d="M13.73 21a2 2 0 0 1-3.46 0"/>
            </svg>
            <span class="text-sm">No updates yet</span>
            <span class="text-xs" style="color: var(--quiet)">Nightly refresh runs at 03:00</span>
          </div>

          <div v-for="n in notifications" :key="n.id"
            @click="navigate(n)"
            class="notification-item flex items-start gap-3 px-4 py-3 cursor-pointer transition-colors duration-150" style="border-bottom: 1px solid var(--line)"
            :class="!n.read ? 'notification-unread' : ''">

            <!-- Poster thumbnail -->
            <div class="shrink-0 w-8 h-12 rounded-md overflow-hidden" style="background: var(--raised); box-shadow: 0 0 0 1px var(--line)">
              <img v-if="n.poster_sm" :src="n.poster_sm" :alt="n.message || 'Notification'" class="w-full h-full object-cover" />
              <div v-else class="w-full h-full flex items-center justify-center text-sm font-bold" style="color: var(--muted)">V</div>
            </div>

            <!-- Content -->
            <div class="flex-1 min-w-0 py-0.5">
              <p class="text-sm leading-snug" style="color: var(--text)">{{ n.message }}</p>
              <p class="text-xs mt-1" style="color: var(--quiet)">{{ timeAgo(n.created_at) }}</p>
            </div>

            <!-- Unread dot -->
            <div v-if="!n.read" class="unread-mark"></div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const open = ref(false)
const notifications = ref([])
const unread = ref(0)
const container = ref(null)
const panel = ref(null)
const panelStyle = ref({})
let unreadInterval = null

async function fetchUnread() {
  try {
    const r = await fetch('/api/notifications/unread')
    const d = await r.json()
    unread.value = d.count || 0
  } catch {}
}

async function fetchNotifications() {
  try {
    const r = await fetch('/api/notifications')
    notifications.value = await r.json()
    unread.value = notifications.value.filter(n => !n.read).length
  } catch {}
}

async function markAllRead() {
  await fetch('/api/notifications', { method: 'PATCH' })
  notifications.value.forEach(n => n.read = true)
  unread.value = 0
}

function navigate(n) {
  open.value = false
  if (n.slug) router.push('/movie/' + n.slug)
}

function timeAgo(dateStr) {
  if (!dateStr) return ''
  const d = new Date(dateStr.replace(' ', 'T') + 'Z')
  const diff = Math.floor((Date.now() - d) / 1000)
  if (diff < 60) return 'just now'
  if (diff < 3600) return Math.floor(diff / 60) + 'm ago'
  if (diff < 86400) return Math.floor(diff / 3600) + 'h ago'
  return Math.floor(diff / 86400) + 'd ago'
}

function computePanelStyle() {
  if (!container.value) return
  const rect = container.value.getBoundingClientRect()
  const panelWidth = Math.min(320, window.innerWidth - 16)
  // Align right edge of panel with right edge of button, but clamp to viewport
  const rightEdge = window.innerWidth - rect.right
  const clampedRight = Math.max(8, Math.min(rightEdge, window.innerWidth - panelWidth - 8))
  panelStyle.value = {
    top: (rect.bottom + 8) + 'px',
    right: clampedRight + 'px',
    width: panelWidth + 'px',
  }
}

function toggle() {
  open.value = !open.value
  if (open.value) {
    fetchNotifications()
    nextTick(computePanelStyle)
  }
}

function onClickOutside(e) {
  if (!open.value) return
  const clickedButton = container.value?.contains(e.target)
  const clickedPanel = panel.value?.contains(e.target)
  if (!clickedButton && !clickedPanel) {
    open.value = false
  }
}

function onKeydown(e) {
  if (e.key === 'Escape') open.value = false
}

function onResize() {
  if (open.value) computePanelStyle()
}

onMounted(() => {
  fetchUnread()
  // Poll unread count every 5 minutes
  unreadInterval = setInterval(fetchUnread, 5 * 60 * 1000)
  document.addEventListener('mousedown', onClickOutside)
  document.addEventListener('keydown', onKeydown)
  window.addEventListener('resize', onResize)
})

onBeforeUnmount(() => {
  if (unreadInterval) clearInterval(unreadInterval)
  document.removeEventListener('mousedown', onClickOutside)
  document.removeEventListener('keydown', onKeydown)
  window.removeEventListener('resize', onResize)
})
</script>

<style scoped>
@media (hover: hover) { .notification-item:hover { background-color: var(--control-hover) !important; } }
</style>
