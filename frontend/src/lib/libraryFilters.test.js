import test from 'node:test'
import assert from 'node:assert/strict'
import { emptyRatingBounds, parseRatingRange, countActiveFilters, clearLibraryFilters, buildLibraryQuery, createRequestGuard } from './libraryFilters.js'

test('blank range endpoints are unrestricted, not zero', () => {
  assert.deepEqual(parseRatingRange('', ' ', 10), { min: null, max: null })
  assert.deepEqual(parseRatingRange(0, '', 10), { min: 0, max: null })
  assert.deepEqual(parseRatingRange('', '8.1', 10), { min: null, max: 8.1 })
  assert.deepEqual(parseRatingRange(' 7.1 ', '10', 10), { min: 7.1, max: 10 })
})

test('inverted ranges normalize without mutating the inputs', () => {
  assert.deepEqual(parseRatingRange('9', '7', 10), { min: 7, max: 9 })
  assert.deepEqual(parseRatingRange('100', '70', 100), { min: 70, max: 100 })
})

test('malformed and out-of-scale bounds are rejected', () => {
  for (const bad of ['N/A', 'NaN', Infinity, '-1', '10.1', '8junk', '7%', '1e1', '0x9']) {
    assert.throws(() => parseRatingRange(bad, '', 10), RangeError)
    assert.throws(() => parseRatingRange('', bad, 10), RangeError)
  }
  assert.throws(() => parseRatingRange('101', '', 100), RangeError)
})

test('each rating source counts once; either endpoint, including zero, makes All inactive', () => {
  const f = { movie: false, streaming: true }
  const ratings = { ...emptyRatingBounds(), imdb_min: 0, imdb_max: 8 }
  assert.equal(countActiveFilters(f, ratings), 2)
  ratings.rt_max = 90
  assert.equal(countActiveFilters(f, ratings), 3)
  clearLibraryFilters(f, ratings)
  assert.deepEqual(f, { movie: false, streaming: false })
  assert.deepEqual(ratings, emptyRatingBounds())
  assert.equal(countActiveFilters(f, ratings), 0)
})

test('query combines source ranges with boolean filters, search, and sort', () => {
  const f = { movie: true, series: true, watched: true, want_to_watch: true, streaming: true, vpn: true, watch_next: true }
  const ratings = { imdb_min: '9', imdb_max: '7.1', rt_min: '80', rt_max: '' }
  const query = buildLibraryQuery(f, ratings, 'A & B', 'imdb_rating')
  assert.deepEqual(Object.fromEntries(query), {sort: 'imdb_rating', order: 'desc', q: 'A & B', type: 'movie,series', status: 'watched,want_to_watch', streaming: '1', vpn: '1', watch_next: '1', imdb_min: '7.1', imdb_max: '9', rt_min: '80'})
  assert.equal(ratings.imdb_min, '9')
  clearLibraryFilters(f, ratings)
  assert.deepEqual(Object.fromEntries(buildLibraryQuery(f, ratings, '', 'title')), {sort: 'title', order: 'desc'})
})

test('request guard rejects older responses and invalidates on edits before the next fetch', async () => {
  const guard = createRequestGuard()
  let resolveOld, resolveNew
  const oldResponse = new Promise(resolve => { resolveOld = resolve })
  const newResponse = new Promise(resolve => { resolveNew = resolve })
  let displayed = [], loading = true
  async function fetchItems(response) {
    const token = guard.invalidate()
    try {
      const data = await response
      if (guard.isCurrent(token)) displayed = data
    } finally {
      if (guard.isCurrent(token)) loading = false
    }
  }
  const old = fetchItems(oldResponse)
  const latest = fetchItems(newResponse)
  resolveNew(['latest']); await latest
  resolveOld(['old']); await old
  assert.deepEqual(displayed, ['latest'])
  loading = true
  const pending = fetchItems(Promise.resolve(['pre-edit']))
  guard.invalidate() // A range/search edit invalidates immediately, even when fetching is debounced.
  await pending
  assert.deepEqual(displayed, ['latest'])
  assert.equal(loading, true)
})
