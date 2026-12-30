#!/usr/bin/env node
// Rebuild the five transparent layers for the ticket and wink launch animations.
// Keep their local coordinates aligned with exports/LiveDoki-Launch/build.cjs.
const assert = require('node:assert/strict')
const { execFileSync } = require('node:child_process')
const fs = require('node:fs')
const path = require('node:path')

const root = path.resolve(__dirname, '..')
const studio = path.join(root, 'exports/LiveDoki-Icon-Studio/src')
const output = path.join(root, 'internal/views/launchart')
const { group } = require(path.join(studio, 'empty-scenes.cjs'))
const mascot = fs.readFileSync(path.join(studio, 'mascot.svg'), 'utf8')
const icon = fs.readFileSync(path.join(root, 'resources/icon.svg'), 'utf8')

fs.mkdirSync(output, { recursive: true })

function render(name, viewBox, width, height, content) {
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${viewBox}" fill="none">${content}</svg>`
  const png = execFileSync('rsvg-convert', ['-w', String(width), '-h', String(height)], { input: svg })
  assert.equal(png.readUInt32BE(16), width)
  assert.equal(png.readUInt32BE(20), height)
  assert.equal(png[25], 6, `${name} must be an RGBA PNG`)
  fs.writeFileSync(path.join(output, name + '.png'), png)
}

// Isolate the four character gradients and leave both eyes for the live gaze.
const paints = mascot.match(/<defs>([\s\S]*?)<linearGradient id="paperLight"/)[1]
const defs = `<defs>${paints}</defs>`
const body = group(mascot, 'Uniguri')
  .replace(group(mascot, 'Eye-L'), '')
  .replace(group(mascot, 'Eye-R'), '')
render('body', '-300 -300 600 660', 440, 484,
  `${defs}<g transform="scale(1.8115942) rotate(-5.447977) translate(-351.202823 -296)">${body}</g>`)

function paw(name, side, x, y) {
  const shape = group(mascot, 'Paw-' + side).replace('opacity="0.270588"', 'opacity="0.13"')
  render(name, '-32 -32 64 64', 128, 128,
    `${defs}<g transform="translate(-${x} -${y})">${shape}</g>`)
}
paw('left', 'L', 265, 393)
paw('right', 'R', 434, 400)

// Preserve the icon's original wink. Duplicate the open eye in the same
// tilted coordinate system so the two frames differ only at the right eye.
const wink = icon.replace(/<svg[^>]*>/, '').replace('</svg>', '')
const eye = group(wink, '左眼').replace(/ id="[^"]+"/g, '')
const open = wink.replace(group(wink, '右眼'), `<g transform="translate(183.4 -66.75)">${eye}</g>`)
render('open', '100 100 824 824', 240, 240, open)
render('wink', '100 100 824 824', 240, 240, wink)
