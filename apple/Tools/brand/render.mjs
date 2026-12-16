// Renders the Vidi app icons and tvOS Top Shelf images from the mark in
// frontend/public/favicon.svg. Design: DESIGN.md "The Night Shelf" — one night
// ground, the mark in ink, Archivo for the wordmark. No other colour.
//
//   NODE_PATH=<dir with playwright> node apple/Tools/brand/render.mjs
//
// (needs the `playwright` package and its Chromium). Writes straight into the
// iOS and tvOS asset catalogs.
import { readFileSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { createRequire } from 'node:module'

const require = createRequire(import.meta.url)
const { chromium } = require('playwright')

const root = join(dirname(fileURLToPath(import.meta.url)), '../../..')
const favicon = readFileSync(join(root, 'frontend/public/favicon.svg'), 'utf8')
const paths = [...favicon.matchAll(/<path d="([^"]+)"/g)].map(m => m[1])
const font = readFileSync(join(root, 'frontend/public/fonts/archivo-variable.woff2')).toString('base64')

const INK = '#eeeef1'
const MUTED = '#a4a6ae'
// The night ground with one quiet tonal step: raised at the top, ground at the foot.
const GROUND = 'linear-gradient(180deg, #17181d 0%, #0a0b0e 100%)'
const MARK_W = 309, MARK_H = 347
// The mark's mass leans right (it is a play triangle); nudge it left to sit optically centred.
const OPTICAL_SHIFT = -0.035

const mark = (h, color = INK) => {
  const w = h * MARK_W / MARK_H
  return `<svg width="${w}" height="${h}" viewBox="0 0 ${MARK_W} ${MARK_H}" style="display:block">${paths.map(d => `<path fill="${color}" d="${d}"/>`).join('')}</svg>`
}

const page = (w, h, body, { ground = GROUND } = {}) => `<!doctype html><html><head><style>
@font-face { font-family: Archivo; src: url(data:font/woff2;base64,${font}) format('woff2'); font-weight: 100 900; font-stretch: 62% 125%; }
html, body { margin: 0; width: ${w}px; height: ${h}px; overflow: hidden; background: ${ground}; }
.center { position: absolute; inset: 0; display: grid; place-items: center; }
</style></head><body>${body}</body></html>`

const centred = (w, h, markH) =>
  `<div class="center"><div style="transform: translateX(${(markH * MARK_W / MARK_H) * OPTICAL_SHIFT}px)">${mark(markH)}</div></div>`

const shelf = (w, h, scale) => {
  const s = v => v * scale
  // Left-aligned to the tvOS title-safe inset; the wordmark, then one quiet line.
  return `<div style="position:absolute; left:${s(150)}px; top:0; bottom:0; display:flex; flex-direction:column; justify-content:center; gap:${s(30)}px">
    <div style="display:flex; align-items:center; gap:${s(34)}px">
      ${mark(s(150))}
      <span style="font: 640 ${s(168)}px/0.9 Archivo; font-variation-settings: 'wdth' 112; letter-spacing: -0.02em; color:${INK}">Vidi</span>
    </div>
    <span style="font: 400 ${s(40)}px/1.3 Archivo; color:${MUTED}; padding-left:${s(4)}px">Your private index of films and series.</span>
  </div>`
}

const ios = join(root, 'apple/iOS/Vidi/Assets.xcassets/AppIcon.appiconset')
const brand = join(root, 'apple/tvOS/VidiTV/Assets.xcassets/App Icon & Top Shelf Image.brandassets')
const tvIcon = join(brand, 'App Icon.imagestack')
const tvStore = join(brand, 'App Icon - App Store.imagestack')
const layer = (stack, name, file) => join(stack, `${name}.imagestacklayer/Content.imageset/${file}`)

const jobs = [
  // iOS: one opaque square (the system masks the corners), plus the iOS 18 tinted variant.
  { out: join(ios, 'ios-icon-1024.png'), w: 1024, h: 1024, html: page(1024, 1024, centred(1024, 1024, 560)) },
  { out: join(ios, 'ios-icon-tinted-1024.png'), w: 1024, h: 1024, html: page(1024, 1024, centred(1024, 1024, 560), { ground: '#000' }) },
  // tvOS: an opaque ground layer and the mark on its own layer, so parallax lifts the mark off the night.
  ...[[tvIcon, 400, 240, 'back.png', 'front.png', 1], [tvIcon, 400, 240, 'back@2x.png', 'front@2x.png', 2], [tvStore, 1280, 768, 'back-store.png', 'front-store.png', 1]]
    .flatMap(([stack, w, h, back, front, scale]) => [
      { out: layer(stack, 'Back', back), w: w * scale, h: h * scale, html: page(w * scale, h * scale, '') },
      // The middle layer is kept but empty: the mark alone floats over the ground.
      { out: layer(stack, 'Middle', back.replace('back', 'middle')), w: w * scale, h: h * scale, transparent: true,
        html: page(w * scale, h * scale, '', { ground: 'transparent' }) },
      { out: layer(stack, 'Front', front), w: w * scale, h: h * scale, transparent: true,
        html: page(w * scale, h * scale, centred(w * scale, h * scale, h * scale * 0.54), { ground: 'transparent' }) },
    ]),
  // Top Shelf fallback (shown when Watch next is empty or the app is not connected yet).
  ...[['Top Shelf Image', 1920, 'topshelf'], ['Top Shelf Image Wide', 2320, 'topshelf-wide']].flatMap(([set, w, name]) =>
    [1, 2].map(scale => ({
      out: join(brand, `${set}.imageset/${name}${scale === 2 ? '@2x' : ''}.png`), w: w * scale, h: 720 * scale,
      html: page(w * scale, 720 * scale, shelf(w * scale, 720 * scale, scale)),
    }))),
]

const browser = await chromium.launch()
for (const job of jobs) {
  const p = await browser.newPage({ viewport: { width: job.w, height: job.h }, deviceScaleFactor: 1 })
  await p.setContent(job.html)
  await p.evaluate(() => document.fonts.ready)
  writeFileSync(job.out, await p.screenshot({ omitBackground: !!job.transparent, type: 'png' }))
  await p.close()
  console.log(job.w + 'x' + job.h, job.out.replace(root + '/', ''))
}
await browser.close()
