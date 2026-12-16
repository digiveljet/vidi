export const RATING_SOURCES = [
  { key: 'imdb', label: 'IMDb', ceiling: 10, step: 0.1, scale: '0–10', suffix: '' },
  { key: 'rt', label: 'Rotten Tomatoes', ceiling: 100, step: 1, scale: '0–100%', suffix: '%' },
  { key: 'rta', label: 'RT audience', ceiling: 100, step: 1, scale: '0–100%', suffix: '%' },
  { key: 'lb', label: 'Letterboxd', ceiling: 5, step: 0.1, scale: '0–5', suffix: '' },
  { key: 'trakt', label: 'Trakt', ceiling: 100, step: 1, scale: '0–100%', suffix: '%' },
]

export function emptyRatingBounds() {
  return Object.fromEntries(RATING_SOURCES.flatMap(({ key }) => [[key + '_min', ''], [key + '_max', '']]))
}

const isBlank = value => value == null || String(value).trim() === ''

export function parseRatingRange(minimum, maximum, ceiling) {
  function bound(raw) {
    if (isBlank(raw)) return null
    const text = String(raw).trim()
    const value = Number(text)
    if (!/^(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)$/.test(text) || !Number.isFinite(value) || value < 0 || value > ceiling) {
      throw new RangeError(`Enter a number from 0 to ${ceiling}.`)
    }
    return value
  }
  let min = bound(minimum), max = bound(maximum)
  if (min !== null && max !== null && min > max) [min, max] = [max, min]
  return { min, max }
}

export function countActiveFilters(filters, ratings) {
  return Object.values(filters).filter(Boolean).length + RATING_SOURCES.filter(({ key }) =>
    !isBlank(ratings[key + '_min']) || !isBlank(ratings[key + '_max'])
  ).length
}

export function clearLibraryFilters(filters, ratings) {
  Object.keys(filters).forEach(key => { filters[key] = false })
  Object.assign(ratings, emptyRatingBounds())
}

export function buildLibraryQuery(filters, ratings, search, sort) {
  const query = new URLSearchParams({ sort, order: 'desc' })
  if (search) query.set('q', search)
  const types = ['movie', 'series'].filter(key => filters[key])
  const statuses = ['watched', 'want_to_watch'].filter(key => filters[key])
  if (types.length) query.set('type', types.join(','))
  if (statuses.length) query.set('status', statuses.join(','))
  for (const key of ['streaming', 'vpn', 'watch_next']) if (filters[key]) query.set(key, '1')
  for (const { key, ceiling } of RATING_SOURCES) {
    const { min, max } = parseRatingRange(ratings[key + '_min'], ratings[key + '_max'], ceiling)
    if (min !== null) query.set(key + '_min', String(min))
    if (max !== null) query.set(key + '_max', String(max))
  }
  return query
}

// Invalidate synchronously on edits as well as at request start: an old request
// must not paint during the gap before Vue's watcher or search debounce runs.
export function createRequestGuard() {
  let version = 0
  return { invalidate: () => ++version, isCurrent: token => token === version }
}
