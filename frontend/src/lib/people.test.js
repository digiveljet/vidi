import test from 'node:test'
import assert from 'node:assert/strict'
import { personSlug, personPath, creditGroups } from './people.js'

test('person slug matches the server format', () => {
  assert.equal(personSlug(137427, 'Denis Villeneuve'), '137427-denis-villeneuve')
  assert.equal(personSlug(1, 'Robert Downey Jr.'), '1-robert-downey-jr')
  assert.equal(personSlug(2, 'Gaspar Noé'), '2-gaspar-noé')
  assert.equal(personSlug(3, ''), '3')
})

test('person path uses the id when known and the name otherwise', () => {
  assert.equal(personPath({ id: 137427, name: 'Denis Villeneuve' }), '/person/137427-denis-villeneuve')
  assert.deepEqual(personPath('50 Cent'), { path: '/person', query: { name: '50 Cent' } })
  assert.deepEqual(personPath({ name: 'Someone' }), { path: '/person', query: { name: 'Someone' } })
})

test('credit groups skip empty groups and lead with the known-for department', () => {
  const credits = [
    { tmdb_id: 1, directed: true, wrote: true },
    { tmdb_id: 2, acted: true },
    { tmdb_id: 3, wrote: true },
  ]
  assert.deepEqual(creditGroups(credits, 'Directing').map(g => [g.id, g.items.length]), [['directed', 1], ['acted', 1], ['wrote', 1]])
  assert.deepEqual(creditGroups(credits, 'Acting').map(g => g.id), ['acted', 'directed', 'wrote'])
  assert.deepEqual(creditGroups([{ acted: true }]).map(g => g.id), ['acted'])
})
