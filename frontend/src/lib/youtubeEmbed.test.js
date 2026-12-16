import test from 'node:test'
import assert from 'node:assert/strict'
import { youtubeEmbedUrl, playbackTimeFrom } from './youtubeEmbed.js'

test('embed url enables the JS API and starts at whole seconds', () => {
  const url = new URL(youtubeEmbedUrl('abc', { autoplay: true, start: 42.8, origin: 'https://vidi.kivivuori.fi' }))
  assert.equal(url.pathname, '/embed/abc')
  assert.equal(url.searchParams.get('enablejsapi'), '1')
  assert.equal(url.searchParams.get('autoplay'), '1')
  assert.equal(url.searchParams.get('start'), '42')
  assert.equal(url.searchParams.get('origin'), 'https://vidi.kivivuori.fi')
})

test('embed url omits start and autoplay by default', () => {
  const url = new URL(youtubeEmbedUrl('abc'))
  assert.equal(url.searchParams.has('start'), false)
  assert.equal(url.searchParams.has('autoplay'), false)
})

test('playback time is read from infoDelivery messages only', () => {
  assert.equal(playbackTimeFrom('{"event":"infoDelivery","info":{"currentTime":12.5}}'), 12.5)
  assert.equal(playbackTimeFrom({ event: 'infoDelivery', info: { currentTime: 3 } }), 3)
  assert.equal(playbackTimeFrom('{"event":"infoDelivery","info":{"volume":50}}'), null)
  assert.equal(playbackTimeFrom('{"event":"onReady"}'), null)
  assert.equal(playbackTimeFrom('not json'), null)
})
