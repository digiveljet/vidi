// Links to person pages. With a TMDB id we link straight to /person/<id>-<name>;
// with only a credited name (OMDb strings) the page resolves it and then
// replaces the URL with the canonical one.

export function personSlug(id, name) {
  const s = String(name || '')
    .toLowerCase()
    .replace(/[^\p{L}\p{N}]+/gu, '-')
    .replace(/^-+|-+$/g, '')
  return s ? `${id}-${s}` : String(id)
}

export function personPath(person) {
  if (typeof person === 'string') return { path: '/person', query: { name: person } }
  if (person?.id) return `/person/${personSlug(person.id, person.name)}`
  return { path: '/person', query: { name: person?.name || '' } }
}

// Which filmography groups a person has, in the order to show them.
export function creditGroups(credits = [], knownFor = '') {
  const groups = [
    { id: 'directed', label: 'Directed', items: credits.filter(c => c.directed) },
    { id: 'acted', label: 'Acting', items: credits.filter(c => c.acted) },
    { id: 'wrote', label: 'Writing', items: credits.filter(c => c.wrote && !c.directed) },
  ].filter(g => g.items.length)
  if (knownFor === 'Acting') groups.sort((a, b) => (b.id === 'acted') - (a.id === 'acted'))
  return groups
}
