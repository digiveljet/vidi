import test from 'node:test'
import assert from 'node:assert/strict'
import { httpsHref } from './safeUrl.js'

test('keeps the first https link', () => {
  assert.equal(httpsHref('https://www.netflix.com/title/1', 'https://www.themoviedb.org/x'), 'https://www.netflix.com/title/1')
  assert.equal(httpsHref(undefined, '', 'https://www.themoviedb.org/x'), 'https://www.themoviedb.org/x')
})

test('skips anything that is not https', () => {
  assert.equal(httpsHref('javascript:alert(1)', 'https://ok.example/'), 'https://ok.example/')
  for (const bad of ['javascript:alert(1)', ' JavaScript:alert(1)', 'data:text/html,x', 'http://example.com', 'nflx://x', '/relative', '//evil.example', null, 42]) {
    assert.equal(httpsHref(bad), '#', String(bad))
  }
})
