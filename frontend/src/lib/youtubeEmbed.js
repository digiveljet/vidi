// Minimal YouTube IFrame API over postMessage, without loading YouTube's script.
// The embed must have enablejsapi=1 and origin=<our origin> in its URL.

const YT_ORIGINS = new Set(['https://www.youtube.com', 'https://www.youtube-nocookie.com'])

export function youtubeEmbedUrl(key, { autoplay = false, start = 0, origin = '' } = {}) {
  const params = new URLSearchParams({ rel: '0', modestbranding: '1', enablejsapi: '1' })
  if (autoplay) params.set('autoplay', '1')
  if (start > 0) params.set('start', String(Math.floor(start)))
  if (origin) params.set('origin', origin)
  return `https://www.youtube.com/embed/${encodeURIComponent(key)}?${params}`
}

// Reads the player's reported playback time from an infoDelivery message.
export function playbackTimeFrom(data) {
  let msg = data
  if (typeof msg === 'string') {
    try { msg = JSON.parse(msg) } catch { return null }
  }
  const t = msg?.event === 'infoDelivery' ? msg.info?.currentTime : null
  return typeof t === 'number' && Number.isFinite(t) ? t : null
}

// Tracks one embed's current time and lets us send it commands.
export function trackYouTubePlayer(getIframe) {
  let currentTime = 0

  function post(payload) {
    const win = getIframe()?.contentWindow
    if (win) win.postMessage(JSON.stringify(payload), '*')
  }

  function onMessage(event) {
    const iframe = getIframe()
    if (!YT_ORIGINS.has(event.origin) || !iframe || event.source !== iframe.contentWindow) return
    const t = playbackTimeFrom(event.data)
    if (t !== null) currentTime = t
  }

  window.addEventListener('message', onMessage)

  return {
    // Ask the player to start sending infoDelivery updates (call on iframe load).
    listen: () => post({ event: 'listening', id: 'vidi' }),
    command: (func, args = []) => post({ event: 'command', func, args }),
    time: () => currentTime,
    setTime: t => { currentTime = t },
    dispose: () => window.removeEventListener('message', onMessage),
  }
}
