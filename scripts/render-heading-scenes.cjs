#!/usr/bin/env node
// Generates pure-alpha @3x PNG layers for LiveDoki's 4 illustrated Tab Headings
// and 2 Calendar sticker states from the approved Icon Studio vector sources.
//
// Invariants enforced by this generator:
// - 1 SVG unit = 1 DIP at headingHeight = 92 (rasterized via rsvg-convert -z 3).
// - All 6 heading states render 栗子君 at the exact canonical quill width
//   HEADING_QUILLS_W = 66.0 DIPs.
// - Hands use ONLY closed-contour Icon Studio round paws (#Paw-L / #Paw-R),
//   never severed arms.
// - Every SVG emits pure alpha (no opaque banner background rectangles).

const fs = require('node:fs')
const path = require('node:path')
const { execFileSync } = require('node:child_process')
const assert = require('node:assert/strict')

const root = path.resolve(__dirname, '..')
const studioSrc = path.join(root, 'exports/LiveDoki-Icon-Studio/src')
const outDir = path.join(root, 'internal/views/headings')
const tmpDir = '/tmp/livedoki-heading-svgs'
const geoBin = path.join(root, 'internal/geo/japan.bin')

const HEADING_QUILLS_W = 66.0
const UNIGURI_QUILLS_NAT = 545.0 // Uniguri Quills local width in mascot.svg
const HEADPHONE_QUILLS_NAT = 718.0 // 栗子君 背刺 local width in headphone-figure.svg

const UNIGURI_SCALE = HEADING_QUILLS_W / UNIGURI_QUILLS_NAT // 0.1211009
const HEADPHONE_SCALE = HEADING_QUILLS_W / HEADPHONE_QUILLS_NAT // 0.0919220

const { group } = require(path.join(studioSrc, 'empty-scenes.cjs'))
const { bell, fuji, torii } = require(path.join(studioSrc, 'japanese-props.cjs'))

const mascotSVG = fs.readFileSync(path.join(studioSrc, 'mascot.svg'), 'utf8')
const headphoneSVG = fs.readFileSync(path.join(studioSrc, 'headphone-figure.svg'), 'utf8')
const chorusSVG = fs.readFileSync(path.join(studioSrc, 'chorus-figure.svg'), 'utf8')
const geoBuf = fs.readFileSync(geoBin)

// Shared defs matching mascot.svg with concrete hex fallbacks (no CSS var()).
const sharedDefs = `
  <linearGradient id="spines" x2="0%" y2="100%">
    <stop offset="0" stop-color="#282326"/>
    <stop offset="1" stop-color="#423534"/>
  </linearGradient>
  <linearGradient id="face" x1="38%" y1="0%" x2="54%" y2="79%">
    <stop offset="0" stop-color="#DED9D4"/>
    <stop offset="1" stop-color="#EFEBE4"/>
  </linearGradient>
  <linearGradient x1="0" y1="-23" x2="0" y2="18" id="wash3" gradientUnits="userSpaceOnUse">
    <stop offset="0" stop-color="#f3efe9"/>
    <stop offset="1" stop-color="#dfd7cd"/>
  </linearGradient>
  <linearGradient x1="0" y1="-23" x2="0" y2="18" id="wash4" gradientUnits="userSpaceOnUse">
    <stop offset="0" stop-color="#f3efe9"/>
    <stop offset="1" stop-color="#dfd7cd"/>
  </linearGradient>
  <linearGradient id="paperLight" x1="0" y1="0" x2=".6" y2="1">
    <stop stop-color="#fffefa"/>
    <stop offset="1" stop-color="#fff5e2"/>
  </linearGradient>
  <linearGradient id="ticketInk" x2="0.2" y2="1">
    <stop stop-color="#e85a3a"/>
    <stop offset="1" stop-color="#b84a35"/>
  </linearGradient>
  <path id="sparkle" d="M0 -12Q1 -2 10 0Q1 2 0 12Q-1 2 -10 0Q-1 -2 0 -12Z"/>
  <filter id="softShadow" x="-25%" y="-25%" width="150%" height="150%">
    <feDropShadow dx="0" dy="2" stdDeviation="2.6" flood-color="#4b2f21" flood-opacity="0.16"/>
  </filter>
  <filter id="pinShadow" x="-30%" y="-30%" width="160%" height="160%">
    <feDropShadow dx="0" dy="2" stdDeviation="2.4" flood-color="#194f4c" flood-opacity="0.16"/>
  </filter>
`

// Extract canonical headphone gradients without drop-shadow filters.
const phonesPaint = headphoneSVG
  .split('<defs>')[1]
  .split('</defs>')[0]
  .replace(/<filter[\s\S]*?<\/filter>/g, '')

// Clean Uniguri group (identity scale relative to Body local coords).
const rawUniguri = group(mascotSVG, 'Uniguri')
const rawBow = mascotSVG.match(/<g[^>]*id="Bow"[\s\S]*?<\/g>/)[0]
const rawMouth = chorusSVG.match(/<path id="嘴巴"[^>]+>/)[0]

function pawGroup(side, x, y, angle = 0, s = 0.27) {
  const g = group(mascotSVG, 'Paw-' + side)
    .replace(/opacity="0\.270588"/g, 'opacity="0.14"')
  const ox = side === 'L' ? -265 : -434
  const oy = side === 'L' ? -393 : -400
  return `<g transform="translate(${x} ${y}) rotate(${angle}) scale(${s}) translate(${ox} ${oy})">${g}</g>`
}

function uniguriBody(x, y, angle = 0, scale = UNIGURI_SCALE, customSVG = rawUniguri) {
  return `<g transform="translate(${x} ${y}) rotate(${angle}) scale(${scale})">
    <g transform="scale(1.8115942) rotate(-5.447977) translate(-351.202823 -296)">${customSVG}</g>
  </g>`
}

// Straightened headphone-figure with optional teal bow right below muzzle.
const cleanHeadphones = group(headphoneSVG, '栗子君').replace(/ filter="url\(#[^"]+\)"/g, '')
function headphoneBody(x, y, angle = 0, scale = HEADPHONE_SCALE, withBow = true) {
  // rawBow is already vertically centered near y=0 via its internal translate(110 -88) + (-110 -51).
  const bowSVG = withBow
    ? `<g transform="translate(502 678) scale(1.22 1.15)">${rawBow}</g>`
    : ''
  return `<g transform="translate(${x} ${y}) rotate(${angle}) scale(${scale}) rotate(-5.45) translate(-512 -520)">
    ${cleanHeadphones}
    ${bowSVG}
  </g>`
}

// Real GSI Japan silhouette decoded from internal/geo/japan.bin.
function japanSilhouette(buffer) {
  assert.equal(buffer.toString('ascii', 0, 6), 'JPMAP1')
  let pos = 18
  const read = () => {
    const v = buffer.readInt16LE(pos)
    pos += 2
    return v
  }
  const paths = []
  for (let p = 0; p < 47; p++) {
    pos += 4
    for (let n = read(); n > 0; n--) {
      const pts = []
      for (let k = read(); k > 0; k--) {
        const x = read()
        const y = read()
        const last = pts.at(-1)
        if (!last || Math.hypot(x - last[0], y - last[1]) >= 53) pts.push([x, y])
      }
      if (pts.length >= 3) paths.push('M' + pts.join(' ') + 'Z')
    }
  }
  assert.equal(pos, buffer.length)
  return `<g transform="translate(181 180) rotate(16) scale(.039 .0285) translate(-1696 -1553)" fill="#38a798" stroke="#38a798" stroke-width="47" stroke-linejoin="round"><path d="${paths.join('')}"/></g>`
}

const cleanGeo = japanSilhouette(geoBuf)

function wrapSVG(w, h, body, extraDefs = '') {
  return `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}" fill="none">
  <defs>${sharedDefs}${phonesPaint}${extraDefs}</defs>
  ${body}
</svg>`
}

function render(name, w, h, body, extraDefs = '') {
  const svgPath = path.join(tmpDir, `${name}.svg`)
  const pngPath = path.join(outDir, `${name}.png`)
  fs.writeFileSync(svgPath, wrapSVG(w, h, body, extraDefs))
  execFileSync('rsvg-convert', ['-z', '3', '-o', pngPath, svgPath])
  const bytes = fs.statSync(pngPath).size
  console.log(`  rendered ${name}.png  (${w}x${h} @3x -> ${w * 3}x${h * 3}, ${(bytes / 1024).toFixed(1)} KB)`)
}

fs.mkdirSync(tmpDir, { recursive: true })
fs.mkdirSync(outDir, { recursive: true })

// =============================================================================
// 1. Calendar Default (152 x 92 DIPs) — pure round paws, clean desk tuck
// =============================================================================
console.log('=== Calendar Default (152x92) ===')
render(
  'cal-back',
  152,
  92,
  `
  <ellipse cx="75" cy="87" rx="54" ry="2.8" fill="#503223" opacity="0.06"/>
  <ellipse cx="75" cy="86.6" rx="37" ry="1.6" fill="#503223" opacity="0.04"/>
  <circle cx="44" cy="20" r="6.8" fill="#ffca57"/>
  `
)

render(
  'cal-spark',
  152,
  92,
  `
  <use href="#sparkle" transform="translate(141 24) scale(0.46)" fill="#29a19b"/>
  <circle cx="131" cy="12" r="2.2" fill="#ffbd50"/>
  `
)

render(
  'cal-chime',
  152,
  92,
  `
  <g transform="translate(4 0) scale(0.365)">${bell}</g>
  `
)

render(
  'cal-sunbeams',
  152,
  92,
  `
  <g stroke="#ffb548" stroke-linecap="round" stroke-width="1.9">
    ${Array.from({ length: 8 }, (_, i) => `<path d="M44 10.2v-2.4" transform="rotate(${i * 45} 44 20)"/>`).join('')}
  </g>
  `
)

render(
  'cal-mascot-body',
  152,
  92,
  `
  <g clip-path="url(#calMascotClip)">
    ${uniguriBody(97, 45, 6)}
  </g>
  `,
  `<clipPath id="calMascotClip"><rect x="0" y="0" width="152" height="75"/></clipPath>`
)

const calWeekdays = [...'日月火水木金土']
  .map((day, i) => `<text x="${69.5 + 19.5 * i}" y="143" fill="${i === 0 ? '#e9563f' : i === 6 ? '#3974a6' : '#50444a'}">${day}</text>`)
  .join('')
const calCells = Array.from({ length: 21 }, (_, i) => {
  const x = 69.5 + (i % 7) * 19.5
  const y = 158 + Math.floor(i / 7) * 20
  if (i === 20) return ''
  return i === 11
    ? `<circle cx="${x}" cy="${y}" r="7.6" stroke="#e85a3a" stroke-width="3.2"/>`
    : `<rect x="${x - 5}" y="${y - 4.3}" width="10" height="8.6" rx="2.7" fill="${i % 7 === 0 ? '#f9b398' : i % 7 === 6 ? '#a3c6de' : '#e2d9cb'}"/>`
}).join('')

render(
  'cal-desk',
  152,
  92,
  `
  <!-- Wooden desk lip & top (y=66..85) -->
  <rect x="61" y="68.5" width="76" height="16.5" rx="3.4" fill="#d49b53"/>
  <rect x="61" y="66" width="76" height="17" rx="3.4" fill="#ffdda6"/>
  <path d="M63 70H135" stroke="#ffedc7" stroke-width="2.4" stroke-linecap="round"/>
  <path d="M104 79h10m4 0h3.5" stroke="#e7b77e" stroke-width="1.3" stroke-linecap="round"/>
  <!-- Right round paw resting naturally on top of the desk edge -->
  ${pawGroup('R', 120, 67.5, 4, 0.28)}
  <!-- Tilted desk calendar modeled on day-empty.svg -->
  <g transform="translate(-8 -3) scale(0.39) rotate(-4 132 162)" stroke-linejoin="round">
    <path d="M192 115L222 210Q225 221 216 221H100Z" fill="#b84a35"/>
    <rect x="53" y="96" width="150" height="130" rx="14" fill="#b84a35"/>
    <rect x="53" y="91" width="150" height="130" rx="14" fill="url(#paperLight)" stroke="#e85a3a" stroke-width="3.4"/>
    <path d="M52 123V105Q52 90 66 90H190Q204 90 204 105V123Z" fill="#e85a3a"/>
    ${[79, 112, 145, 178].map(x => `<circle cx="${x}" cy="109" r="6.6" fill="#b84a35"/><path d="M${x} 107v-25" stroke="#4d4240" stroke-width="8" stroke-linecap="round"/><path d="M${x - 1} 101v-17" stroke="#aea198" stroke-width="2" stroke-linecap="round"/>`).join('')}
    <g font-family="'Hiragino Sans','Yu Gothic','Noto Sans CJK JP',sans-serif" font-weight="800" font-size="14" text-anchor="middle">${calWeekdays}</g>
    ${calCells}
    <path d="M177 219L202 195H190Q177 195 177 208Z" fill="#f6d7b2"/>
    <path d="M182 217L200 200V208Q200 218 190 218Z" fill="#e9c092" opacity=".52"/>
  </g>
  `
)

render(
  'cal-paw-l',
  152,
  92,
  `
  ${pawGroup('L', 69, 57, 74, 0.29)}
  `
)

// =============================================================================
// 2. Calendar Filter & Search Circular Stickers (88 x 88 DIPs, QuillsW = 66pt)
// =============================================================================
console.log('=== Calendar Filter & Search Stickers (88x88) ===')
render(
  'cal-filter-mascot',
  88,
  88,
  `
  <g filter="url(#softShadow)">
    <circle cx="42" cy="46" r="36" fill="#FFFFFF"/>
  </g>
  <g clip-path="url(#stickerCircle)">
    <circle cx="42" cy="46" r="33" fill="#EBF4FD"/>
    ${uniguriBody(42, 53, 0, UNIGURI_SCALE)}
  </g>
  <!-- Crisp top-right filter funnel badge -->
  <circle cx="67" cy="19" r="11" fill="#3D86F5" stroke="#FFFFFF" stroke-width="2.2"/>
  <path d="M62.4 15.6H71.6L68.1 19.7V22.9L65.9 21.8V19.7L62.4 15.6Z" fill="#FFFFFF" stroke="#FFFFFF" stroke-width="0.6" stroke-linejoin="round"/>
  `,
  `<clipPath id="stickerCircle"><circle cx="42" cy="46" r="33"/></clipPath>`
)

render(
  'cal-search-mascot',
  88,
  88,
  `
  <g filter="url(#softShadow)">
    <circle cx="42" cy="46" r="36" fill="#FFFFFF"/>
  </g>
  <g clip-path="url(#stickerCircleSearch)">
    <circle cx="42" cy="46" r="33" fill="#FDF3E1"/>
    ${headphoneBody(42, 49, 0, HEADPHONE_SCALE, true)}
  </g>
  <!-- Pure round paws resting lightly on bottom rim -->
  ${pawGroup('L', 20, 72.5, -14, 0.27)}
  ${pawGroup('R', 64, 72.5, 14, 0.27)}
  <!-- Crisp top-right search loupe badge -->
  <circle cx="67" cy="19" r="11" fill="#D34D2D" stroke="#FFFFFF" stroke-width="2.2"/>
  <circle cx="65.9" cy="18.0" r="3.6" stroke="#FFFFFF" stroke-width="1.8" fill="none"/>
  <path d="M68.6 20.7L71.2 23.3" stroke="#FFFFFF" stroke-width="1.9" stroke-linecap="round"/>
  `,
  `<clipPath id="stickerCircleSearch"><circle cx="42" cy="46" r="33"/></clipPath>`
)

// =============================================================================
// 3. Map Modular Travel Scene (Hero 184x92 locked @ QuillsW=66, Pin 56x56, Torii 84x92)
// =============================================================================
console.log('=== Map Modular Travel Scene ===')
render(
  'map-back',
  184,
  92,
  `
  <ellipse cx="92" cy="88" rx="48" ry="2.6" fill="#18514d" opacity="0.08"/>
  <g transform="translate(8 6) scale(0.41)">${fuji}</g>
  `
)

render(
  'map-clouds',
  184,
  92,
  `
  <g fill="#FFFFFF" opacity="0.88">
    <rect x="6" y="24" width="26" height="4.2" rx="2.1"/>
    <rect x="14" y="31" width="14" height="3.2" rx="1.6" opacity="0.72"/>
    <rect x="148" y="38" width="28" height="4.2" rx="2.1"/>
    <rect x="156" y="45" width="16" height="3.2" rx="1.6" opacity="0.72"/>
  </g>
  `
)

render(
  'map-reader',
  184,
  92,
  `
  <g clip-path="url(#mapMascotClip)">
    ${uniguriBody(92, 37, 0, UNIGURI_SCALE)}
  </g>
  `,
  `<clipPath id="mapMascotClip"><rect x="0" y="0" width="184" height="65"/></clipPath>`
)

render(
  'map-atlas',
  184,
  92,
  `
  <!-- Unfolded 3-panel Japan atlas with real GSI silhouette -->
  <g transform="translate(31 14) scale(0.345 0.312)" stroke-linejoin="round">
    <path d="M68 151L140 138 211 148 283 132 300 217 217 233 140 222 54 235Z" fill="#217d76" stroke="#217d76" stroke-width="4"/>
    <path d="M68 146L140 133 211 143 283 127 300 212 217 228 140 217 54 230Z" fill="#fffbef" stroke="#248d85" stroke-width="3.6"/>
    <path d="M74 151L140 139 211 149 277 135 292 207 216 222 140 211 63 222Z" fill="#d6f2ef"/>
    <path d="M75 203H106M85 194H97M229 201H269M246 191H281" stroke="#fff" stroke-width="3" stroke-linecap="round"/>
    ${cleanGeo}
    <path d="M140 133L211 143 217 228 140 217Z" fill="#216e68" opacity=".105"/>
    <path d="M140 135V216M211 145L217 226" stroke="#267d70" opacity=".38" stroke-width="2"/>
    <g transform="translate(94 174) rotate(-12)">
      <circle r="16" fill="#fffdf6" stroke="#99d8cf" stroke-width="1.8"/>
    </g>
  </g>
  <!-- Left round paw gripping top fold -->
  ${pawGroup('L', 76, 56.5, -8, 0.255)}
  `
)
// Verify compass dial center in map-atlas coordinates:
// x = 31 + 94 * 0.345 = 63.43, y = 14 + 174 * 0.312 = 68.29

render(
  'map-paw-r',
  184,
  92,
  `
  ${pawGroup('R', 109, 58, -10, 0.255)}
  `
)

render(
  'map-plane',
  184,
  92,
  `
  <path d="M140 46C149 38 134 29 144 21" stroke="#67b7aa" stroke-width="1.3" stroke-dasharray="2.4 3.4" stroke-linecap="round" fill="none"/>
  <g transform="translate(132 10) scale(0.36)" stroke-linejoin="round">
    <path d="M25 32L86 10 59 64 49 44Z" fill="#b84a35" stroke="#b84a35" stroke-width="3"/>
    <path d="M25 32L86 10 42 39Z" fill="#e85a3a" stroke="#e85a3a" stroke-width="3"/>
    <path d="M42 39L86 10 49 44 40 58Z" fill="#ffddaf"/>
    <path d="M49 44L86 10 59 64Z" fill="#e85a3a"/>
  </g>
  `
)

render(
  'map-pin',
  56,
  56,
  `
  <g transform="rotate(-7 28 28)" filter="url(#pinShadow)">
    <rect x="11" y="11" width="34" height="34" rx="10" fill="#FFFFFF"/>
    <path d="M28 19.2C23.8 19.2 20.4 22.5 20.4 26.6C20.4 31.8 28 38.2 28 38.2C28 38.2 35.6 31.8 35.6 26.6C35.6 22.5 32.2 19.2 28 19.2Z" fill="#189B96"/>
    <circle cx="28" cy="26.5" r="3.1" fill="#FFFFFF"/>
  </g>
  `
)

render(
  'map-torii',
  84,
  92,
  `
  <ellipse cx="42" cy="85.5" rx="26" ry="2.6" fill="#18514d" opacity="0.10"/>
  <rect x="8" y="69" width="20" height="4.2" rx="2.1" fill="#FFFFFF" opacity="0.80"/>
  <rect x="56" y="75" width="22" height="3.6" rx="1.8" fill="#FFFFFF" opacity="0.72"/>
  <g transform="translate(-4 -9) scale(0.435)">${torii}</g>
  `
)

// =============================================================================
// 4. Artists (132 x 108 DIPs, plump low-seated silhouette + bottom bleed)
// =============================================================================
console.log('=== Artists (132x108 chubby low-seated with bottom bleed) ===')
// Keep Icon Studio's plump curved hedgehog belly and only extend softly below
// the visible y=92 edge into the hidden bleed (92..108) so sway never gaps.
const fixedQuills = rawUniguri
  .match(/<path id="Quills"[^>]+>/)[0]
  .replace(
    'L201 228Q219 263 210 284Q175 310 0 311Q-174 310 -206 284Q-219 267 -203 230',
    'L201 228Q234 268 232 450H-232Q-234 268 -203 230'
  )
assert(fixedQuills.includes('450H-232'), 'artists quills bleed missing')
let artistsUniguri = rawUniguri
  .replace(/<path id="Quills"[^>]+>/, fixedQuills)
  .replace(
    'L198 334H-198Z',
    'C195 160 232 225 220 340L220 460H-220L-220 340C-232 225 -195 160 -195 48Z'
  )
  // Soft joyful winking arc
  .replace(
    /<g id="Eye-L"[^>]*>[\s\S]*?<\/g>/,
    '<g id="Eye-L" transform="translate(-55 -47)"><path d="M-21 4Q0 -20 21 4" stroke="#19191B" stroke-width="15" stroke-linecap="round" fill="none"/></g>'
  )
  // Cute small round singing 'o' mouth inside muzzle below the nose
  .replace(
    /(<g id="Muzzle">[\s\S]*?)(<\/g>)/,
    '$1<ellipse cx="0" cy="64" rx="10.5" ry="11.5" fill="#1B1B1C"/>$2'
  )
assert(artistsUniguri.includes('460H-220'), 'artists plump belly bleed missing')
assert(artistsUniguri.includes('Q0 -20 21 4'), 'artists wink arc missing')
assert(artistsUniguri.includes('ry="11.5"'), 'artists cute mouth missing')

// Seated low at cy=68 so bowtie sits at y=79.5..88, showing only ~4pt of plump belly above y=92.
render(
  'artists-body',
  132,
  108,
  `
  ${uniguriBody(62, 68, 0, UNIGURI_SCALE, artistsUniguri)}
  `
)

render(
  'artists-paw-l',
  132,
  108,
  `
  <!-- Cute waving round paw tucked snugly against chubby left cheek/shoulder -->
  ${pawGroup('L', 35, 83.5, 136, 0.275)}
  `
)

render(
  'artists-mic',
  132,
  108,
  `
  <!-- Slim proportional vintage coral condenser mic + stand extending to bottom bleed -->
  <path d="M91 79V108" stroke="#564A4E" stroke-width="3.0" stroke-linecap="round"/>
  <path d="M80 65V68C80 82 102 82 102 68V65" stroke="#564A4E" stroke-width="2.8" stroke-linecap="round" fill="none"/>
  <rect x="84" y="57" width="14" height="18" rx="7" fill="#F15B3A"/>
  <path d="M87.5 61.5H94.5M86.5 65H95.5M86.5 68.5H95.5M88 72H94" stroke="#FFF7E9" stroke-width="1.6" stroke-linecap="round"/>
  <!-- Cute round paw snugly gripping mic stem beside right flank -->
  ${pawGroup('R', 89, 85.5, 74, 0.265)}
  `
)

// =============================================================================
// 5. Settings (116 x 92 DIPs) — pure round paws resting on DJ mixer console
// =============================================================================
console.log('=== Settings (116x92) ===')
render(
  'settings-note-up',
  116,
  92,
  `
  <g transform="translate(105 42) rotate(14) scale(0.68)">
    <path fill="#29a19b" d="M-3 3c-10-2-15 9-7 11 6 1 11-3 11-8V-8q9 5 11 4v-6q-9-2-12-6-3-1-3 2Z"/>
  </g>
  `
)

render(
  'settings-note-off',
  116,
  92,
  `
  <g transform="translate(11 51) rotate(-20) scale(0.64)">
    <path fill="#e85a3a" d="M-3 3c-10-2-15 9-7 11 6 1 11-3 11-8V-8q9 5 11 4v-6q-9-2-12-6-3-1-3 2Z"/>
  </g>
  `
)

render(
  'settings-body',
  116,
  92,
  `
  <g clip-path="url(#settingsMascotClip)">
    ${headphoneBody(58, 43, 0, HEADPHONE_SCALE, true)}
  </g>
  `,
  `<clipPath id="settingsMascotClip"><rect x="0" y="0" width="116" height="72"/></clipPath>`
)

render(
  'settings-console',
  116,
  92,
  `
  <!-- Crisp dark charcoal DJ mixer console (x=17..99, y=64..88) -->
  <rect x="17" y="65.8" width="82" height="23.5" rx="5.5" fill="#44393a"/>
  <rect x="17" y="64" width="82" height="23" rx="5.5" fill="#655458"/>
  <path d="M22 66.8H94" stroke="#87757b" stroke-width="1.3" stroke-linecap="round"/>
  <!-- Recessed LED screen (exact rect x=25, y=70.5, w=34, h=12.5 mirrored in Go) -->
  <rect x="25" y="70.5" width="34" height="12.5" rx="2.4" fill="#372f36"/>
  <!-- 3 tactile mini sliders -->
  <path d="M67 71v11.5" stroke="#3d3338" stroke-width="2.1" stroke-linecap="round"/>
  <rect x="64.5" y="72.5" width="5" height="3.2" rx="1.2" fill="#f5eee5"/>
  <path d="M77 71v11.5" stroke="#3d3338" stroke-width="2.1" stroke-linecap="round"/>
  <rect x="74.5" y="76.5" width="5" height="3.2" rx="1.2" fill="#e85a3a"/>
  <path d="M87 71v11.5" stroke="#3d3338" stroke-width="2.1" stroke-linecap="round"/>
  <rect x="84.5" y="70.8" width="5" height="3.2" rx="1.2" fill="#f5eee5"/>
  `
)

render(
  'settings-paw-l',
  116,
  92,
  `
  ${pawGroup('L', 37, 65, -3, 0.27)}
  `
)

render(
  'settings-paw-r',
  116,
  92,
  `
  ${pawGroup('R', 79, 65, -3, 0.27)}
  `
)

// =============================================================================
// 6. Appearance: the same Curious pose leans on glass or holds a colour proof.
// =============================================================================
console.log('=== Settings Appearance (116x92) ===')

// The native painter animates the eyes in the 01 / Curious coordinate system.
// The rounded belly is visible through the translucent glass ledge.
const resting = rawUniguri
  .replace(group(mascotSVG, 'Eye-L'), '')
  .replace(group(mascotSVG, 'Eye-R'), '')
  .replace('L198 334H-198Z', 'C195 217 135 252 0 252C-135 252 -195 217 -195 48Z')
  .replace(/L201 228.*?Q-219 224/, 'Q0 330 -203 230Q-219 224')
  .replace('<g id="Muzzle">', `<g fill="#F58870" opacity=".47">
    <ellipse cx="-111" cy="19" rx="28" ry="14"/><ellipse cx="111" cy="19" rx="28" ry="14"/>
  </g><g id="Muzzle">`)
  .replace(/(<g id="Muzzle">.*?)(<\/g>)/, '$1<path d="M-16 58Q0 74 16 58" fill="none" stroke="#332624" stroke-width="9" stroke-linecap="round"/>$2')
assert(resting.includes('195 217') && resting.includes('Q0 330') && !resting.includes('id="Eye-'))

// Add a die-cut paper edge behind the original quills. Keep the same face
// origin in both layers so each head turn carries the eyes and bow with it.
const sticker = resting
  .replace('translate(0 128)', 'translate(0 115)')
  .replace('<path id="Quills"', '<path id="Quills" stroke="#FFFEF7" stroke-width="29" stroke-linejoin="round" paint-order="stroke fill"')
render('settings-appearance-glass', 116, 92, uniguriBody(58, 42, 0, UNIGURI_SCALE, resting))
render('settings-appearance-paper', 116, 92, uniguriBody(58, 42, 0, UNIGURI_SCALE, sticker))

render(
  'settings-appearance-ledge', 116, 92,
  `
  <ellipse cx="58" cy="84" rx="45" ry="3.3" fill="#587FA2" opacity=".13"/>
  <!-- A clear, thick bevel with two polished edges and a streak of reflected light. -->
  <g transform="translate(0 15.5) scale(1 .82)">
  <rect x="8" y="56" width="100" height="28" rx="11" fill="url(#frost)" stroke="#68AECA" stroke-width="1.2"/>
  <rect x="9" y="56.7" width="98" height="24.4" rx="10" fill="url(#prism)" stroke="#FFF" stroke-width="1.6"/>
  <path d="M11 68Q11 59 21 59H95" stroke="white" stroke-width="2.2" stroke-linecap="round"/>
  <path d="M17 78L32 58H41L25 79Z M31 79L46 58H50L35 79Z M77 79L92 58H98L83 79Z" fill="#FFF" opacity=".44"/>
  <path d="M52 79H93Q104 79 104 69" stroke="#E8FDFF" stroke-width="1.8" stroke-linecap="round"/>
  <circle cx="91" cy="72" r="3.2" fill="#FCFFFF" fill-opacity=".44" stroke="#FFF"/>
  <circle cx="97" cy="66" r="1.7" fill="#FFF"/>
  </g>
  `,
  `<linearGradient id="frost" x2="0" y2="1">
    <stop stop-color="#E8FFFC" stop-opacity=".75"/><stop offset=".45" stop-color="#9AE2F4" stop-opacity=".59"/>
    <stop offset=".85" stop-color="#76C1EB"/><stop offset="1" stop-color="#899FE0"/>
  </linearGradient>
  <linearGradient id="prism" x2="1" y2=".2">
    <stop stop-color="#40C5D7" stop-opacity=".76"/><stop offset=".24" stop-color="#80F6F4" stop-opacity=".49"/>
    <stop offset=".6" stop-color="#C7F3FF" stop-opacity=".7"/><stop offset="1" stop-color="#9A91F3" stop-opacity=".72"/>
  </linearGradient>`
)

// The notches, perforation and fine concentric printing echo the two brand
// films. The four inks on the right are painted live from the selected icon.
render(
  'settings-appearance-ticket', 116, 92,
  `
  <use href="#proof" transform="translate(0 1.5)" stroke="#9A4829" stroke-width="3" opacity=".2" filter="url(#softShadow)"/>
  <use href="#proof" transform="translate(0 1.2)" fill="#DDA077" stroke="#DDA077" stroke-width="2.8"/>
  <use href="#proof" fill="url(#stock)" stroke="#FFFDF7" stroke-width="3.4" stroke-linejoin="round"/>
  <g clip-path="url(#proofClip)">
    <path d="M9 60H44V84H9Z" fill="url(#coralPrint)"/>
    <g fill="none" stroke="#FFF6D9" stroke-width=".62" opacity=".34">
      ${[7, 10, 13, 16, 19].map(r => `<circle cx="45" cy="84" r="${r}"/>`).join('')}
    </g>
    <path d="M44 64V80" stroke="#B85733" stroke-width="1.3" stroke-linecap="round" stroke-dasharray="1.3 3.1"/>
    <path d="M-24 16L-24 -28Q-24 -32 -20 -33L26 -42Q31 -43 31 -38V11C31 29 4 33 3 20C1 9 13 1 21 3V-23L-14 -16V20C-15 37 -43 42 -44 28Q-44 14 -24 16Z"
          transform="translate(27 72.5) rotate(-7) scale(.17)" fill="#FFFBEA"/>
    <use href="#sparkle" transform="translate(18 67) scale(.22)" fill="#FFDF88"/>
  </g>
  <use href="#proof" stroke="#C06034" stroke-opacity=".38" stroke-width=".6"/>
  `,
  `<path id="proof" d="M16 60H41a3 3 0 0 0 6 0H100Q105 60 105 65V68a4 4 0 0 0 0 8V79Q105 84 100 84H47a3 3 0 0 0 -6 0H16Q11 84 11 79V76a4 4 0 0 0 0 -8V65Q11 60 16 60Z"/>
  <clipPath id="proofClip"><use href="#proof"/></clipPath>
  <linearGradient id="coralPrint" x2=".2" y2="1">
    <stop stop-color="#FF8159"/><stop offset=".6" stop-color="#F45B39"/><stop offset="1" stop-color="#DE462D"/>
  </linearGradient>
  <linearGradient id="stock" x2="0" y2="1">
    <stop stop-color="#FFE6BE"/><stop offset=".32" stop-color="#FFFAED"/><stop offset="1" stop-color="#FFF0D4"/>
  </linearGradient>`
)

// A loose pencil line between the pose and the fan of colour samples.
render(
  'settings-appearance-pencil', 104, 70,
  `<path d="M6 45C9 32 30 36 26 44C22 53 13 44 28 42C43 39 34 53 48 48L57 45" stroke="#E77653" stroke-width="2.3" stroke-linecap="round" stroke-linejoin="round"/>
  <g transform="translate(57 45) rotate(-46)" filter="url(#softShadow)">
    <path d="M0 0L10 -5H45V5H10Z" fill="#F3B573"/>
    <path d="M0 0L10 -5V0Z" fill="#FFDC9C"/>
    <path d="M0 0L4.5 -2V2Z" fill="#B74A32"/>
    <path d="M10 -5H42V5H10Q12 3.3 10 1.6Q12 0 10 -1.6Q12 -3.3 10 -5" fill="#E85A3A"/>
    <path d="M10 -5H42V-1.6H10Q12 -3.3 10 -5" fill="#FF9B68"/>
    <path d="M10 1.6H42V5H10Q12 3.3 10 1.6" fill="#BC452E"/>
    <rect x="44" y="-5" width="9" height="10" rx="3" fill="#EE9E94"/>
    <rect x="40" y="-5.3" width="6" height="10.6" rx="1" fill="#AAA7AC"/>
    <rect x="40" y="-4.3" width="6" height="3.4" fill="#E7E6E9"/>
    <path d="M42 -4.5V4.5M44 -4.5V4.5" stroke="#6A656D" opacity=".42" stroke-width=".7"/>
  </g>`
)

// =============================================================================
// 7. Settings Tab 2: Artists Display (116 x 92 DIPs) — winking + portrait frame
// =============================================================================
console.log('=== Settings Artists Display (116x92) ===')
const winkSmileUniguri = rawUniguri
  .replace(
    /<g id="Eye-L"[^>]*>[\s\S]*?<\/g>/,
    '<g id="Eye-L" transform="translate(-55 -47)"><path d="M-21 4Q0 -20 21 4" stroke="#19191B" stroke-width="15" stroke-linecap="round" fill="none"/></g>'
  )
  .replace(
    /(<g id="Muzzle">[\s\S]*?)(<\/g>)/,
    '$1<path d="M-16 58Q0 72 16 58" stroke="#1B1B1C" stroke-width="8" stroke-linecap="round" fill="none"/>$2'
  )
assert(winkSmileUniguri.includes('Q0 72 16 58'), 'settings artists smile missing')

render(
  'settings-artists-body',
  116,
  92,
  `
  <g clip-path="url(#sArtClip)">
    ${uniguriBody(58, 43, 0, UNIGURI_SCALE, winkSmileUniguri)}
  </g>
  `,
  `<clipPath id="sArtClip"><rect x="0" y="0" width="116" height="72"/></clipPath>`
)

render(
  'settings-artists-prop',
  116,
  92,
  `
  <g filter="url(#softShadow)">
    <rect x="16" y="62" width="84" height="26" rx="5.5" fill="#FFFEFC"/>
  </g>
  <rect x="16" y="62" width="84" height="26" rx="5.5" fill="#FFFEFC" stroke="#EFE2E6" stroke-width="1"/>
  <rect x="22" y="67.5" width="72" height="10" rx="3" fill="url(#stageStrip)"/>
  <rect x="22" y="80.5" width="32" height="3" rx="1.5" fill="#DCCAD3"/>
  <use href="#sparkle" transform="translate(88 82) scale(0.30)" fill="#FFB648"/>
  <circle cx="77" cy="82" r="2.2" fill="#E85A3A"/>
  `,
  `<linearGradient id="stageStrip" x1="0" y1="0" x2="1" y2="0">
    <stop offset="0" stop-color="#FFD9CC"/>
    <stop offset="0.5" stop-color="#EADDF8"/>
    <stop offset="1" stop-color="#CBECE8"/>
  </linearGradient>`
)

render('settings-artists-paw-l', 116, 92, `${pawGroup('L', 35, 64, -4, 0.27)}`)
render('settings-artists-paw-r', 116, 92, `${pawGroup('R', 81, 64, 4, 0.27)}`)

// =============================================================================
// 8. Settings Tab 3: Data & Sync (116 x 92 DIPs) — radar console
// =============================================================================
console.log('=== Settings Data & Sync (116x92) ===')
// Share the General body layer with this pose.
render(
  'settings-data-prop',
  116,
  92,
  `
  <rect x="16" y="64.8" width="84" height="23.2" rx="5.5" fill="#325056"/>
  <rect x="16" y="63" width="84" height="22.8" rx="5.5" fill="#456B72"/>
  <path d="M21 65.8H95" stroke="#6D979E" stroke-width="1.3" stroke-linecap="round"/>
  <!-- Recessed radar screen (exact rect x=24, y=69, w=42, h=14 mirrored in Go) -->
  <rect x="24" y="69" width="42" height="14" rx="2.8" fill="#243A40"/>
  <!-- Right status dial & LEDs -->
  <circle cx="80" cy="76" r="5.2" fill="#2E4A50" stroke="#7BA6AD" stroke-width="1.2"/>
  <path d="M80 76L83 73" stroke="#E5F6F5" stroke-width="1.3" stroke-linecap="round"/>
  <circle cx="91" cy="72.5" r="2.0" fill="#5BD5BC"/>
  <circle cx="91" cy="79.5" r="2.0" fill="#FFB64A"/>
  `
)

render('settings-data-paw-l', 116, 92, `${pawGroup('L', 36, 65, -3, 0.27)}`)
render('settings-data-paw-r', 116, 92, `${pawGroup('R', 80, 65, 3, 0.27)}`)

// =============================================================================
// 9. Settings Tab 4: Shortcuts (116 x 92 DIPs) — pastel mechanical keyboard
// =============================================================================
console.log('=== Settings Shortcuts (116x92) ===')
render(
  'settings-shortcuts-body',
  116,
  92,
  `
  <g clip-path="url(#sAppClip)">
    ${uniguriBody(58, 43, 0, UNIGURI_SCALE)}
  </g>
  `,
  `<clipPath id="sAppClip"><rect x="0" y="0" width="116" height="72"/></clipPath>`
)

render(
  'settings-shortcuts-prop',
  116,
  92,
  `
  <rect x="13" y="65" width="90" height="23" rx="5.5" fill="#C9C2B9"/>
  <rect x="13" y="63" width="90" height="22.5" rx="5.5" fill="#E9E4DE"/>
  <path d="M18 65.4H98" stroke="#FFFFFF" stroke-width="1.2" stroke-linecap="round" opacity="0.8"/>
  <!-- Row 1 mini keycaps -->
  <rect x="19" y="68" width="10" height="6" rx="1.6" fill="#E85A3A"/>
  <rect x="31" y="68" width="9" height="6" rx="1.6" fill="#FFFEFB"/>
  <rect x="42" y="68" width="9" height="6" rx="1.6" fill="#FFFEFB"/>
  <rect x="53" y="68" width="9" height="6" rx="1.6" fill="#FFFEFB"/>
  <rect x="64" y="68" width="9" height="6" rx="1.6" fill="#FFFEFB"/>
  <rect x="75" y="68" width="9" height="6" rx="1.6" fill="#FFFEFB"/>
  <rect x="86" y="68" width="11" height="6" rx="1.6" fill="#289D97"/>
  <!-- Row 2 mini keycaps -->
  <rect x="19" y="76" width="13" height="6" rx="1.6" fill="#FFB64A"/>
  <rect x="34" y="76" width="38" height="6" rx="1.6" fill="#FFFEFB"/>
  <rect x="74" y="76" width="10" height="6" rx="1.6" fill="#FFFEFB"/>
  <rect x="86" y="76" width="11" height="6" rx="1.6" fill="#6C63B5"/>
  `
)

render('settings-shortcuts-paw-l', 116, 92, `${pawGroup('L', 36, 65, -5, 0.27)}`)
render('settings-shortcuts-paw-r', 116, 92, `${pawGroup('R', 80, 65, 5, 0.27)}`)

// =============================================================================
// 10. Settings Tab 5: Credits (116 x 92 DIPs) — sealed thank-you envelope
// =============================================================================
console.log('=== Settings Credits (116x92) ===')
render(
  'settings-credits-prop',
  116,
  92,
  `
  <g filter="url(#softShadow)">
    <rect x="15" y="62" width="86" height="25.5" rx="5.5" fill="url(#envBody)"/>
  </g>
  <rect x="15" y="62" width="86" height="25.5" rx="5.5" fill="url(#envBody)" stroke="#E9CFC2" stroke-width="1"/>
  <path d="M19.5 64.5H96.5" stroke="#FFFFFF" stroke-width="1.3" stroke-linecap="round" opacity="0.85"/>
  <!-- Upper triangular flap & lower diagonal envelope seams -->
  <path d="M17 63.5L58 76.2L99 63.5Z" fill="#FFEFE4" opacity="0.78"/>
  <path d="M17 63.5L58 76.2L99 63.5" stroke="#E8C8B8" stroke-width="1.05" stroke-linecap="round" stroke-linejoin="round" fill="none"/>
  <path d="M18 85.2L44.5 73.5M98 85.2L71.5 73.5" stroke="#E8CFC2" stroke-width="0.9" stroke-linecap="round" opacity="0.72"/>
  <!-- Left stationery lines -->
  <path d="M21.5 78.5H31.5M21.5 82H28" stroke="#D9B6A8" stroke-width="1.3" stroke-linecap="round" opacity="0.75"/>
  <!-- Right pastel-teal mini postage stamp -->
  <rect x="85" y="75.5" width="10.5" height="8" rx="1.6" fill="#D8F1EE" stroke="#8CCBC4" stroke-width="0.8"/>
  <circle cx="90.2" cy="79.5" r="1.4" fill="#FFB648"/>
  <!-- Center coral wax seal base (pulsing ivory heart drawn live in Go) -->
  <circle cx="58" cy="76.5" r="7.2" fill="#B54026" opacity="0.22"/>
  <circle cx="58" cy="75.5" r="7.0" fill="url(#waxSeal)"/>
  <circle cx="58" cy="75.5" r="5.3" stroke="#FFBCAA" stroke-width="0.85" opacity="0.65" fill="none"/>
  `,
  `<linearGradient id="envBody" x1="0" y1="0" x2="0" y2="1">
    <stop offset="0" stop-color="#FFFEFC"/>
    <stop offset="1" stop-color="#FFF4EA"/>
  </linearGradient>
  <linearGradient id="waxSeal" x1="0" y1="0" x2="0.4" y2="1">
    <stop offset="0" stop-color="#F16A4B"/>
    <stop offset="1" stop-color="#D9492A"/>
  </linearGradient>`
)

// Retire layers now shared or drawn by the native painter.
for (const obsolete of ['cal-coils.png', 'settings-data-body.png', 'settings-appearance-body.png', 'settings-appearance-prop.png', 'settings-appearance-paw-l.png', 'settings-appearance-paw-r.png', 'map-route.png', 'map-route-dots.png', 'map-kspark.png', 'map-spark1.png', 'map-spark2.png']) {
  const p = path.join(outDir, obsolete)
  if (fs.existsSync(p)) {
    fs.unlinkSync(p)
    console.log(`  removed obsolete ${obsolete}`)
  }
}

console.log('Done! All heading layers generated at canonical QuillsW = 66.0 DIPs.')
