// Links that come from the server (streaming services, TMDB) open only when
// they are absolute https URLs; anything else becomes a dead link.
export function httpsHref(...candidates) {
  for (const raw of candidates) {
    if (typeof raw !== 'string' || !raw) continue
    try {
      if (new URL(raw).protocol === 'https:') return raw
    } catch {}
  }
  return '#'
}
