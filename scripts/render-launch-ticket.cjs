#!/usr/bin/env node
// Optional artwork rebuild using Playwright and the approved offline study.
// The native renderer adds the Tokyo date, so the stub must remain undated.
const { execFileSync } = require('node:child_process')
const fs = require('node:fs')
const path = require('node:path')
const { pathToFileURL } = require('node:url')
const { chromium } = require(process.env.PLAYWRIGHT_PATH || 'playwright')
const root = path.resolve(__dirname, '..')
const output = path.join(root, 'internal/views/launchart')
const preview = path.join(root, 'exports/LiveDoki-Launch/index.html')

async function render() {
  const browser = await chromium.launch({executablePath: process.env.CHROMIUM_PATH})
  try {
    const page = await browser.newPage({ reducedMotion: 'reduce' })
    await page.goto(pathToFileURL(preview).href)
    const images = await page.evaluate(async () => {
      await window.ready
      const original = label
      label = (text, ...args) => {
        if (!/^\d/.test(text)) original(text, ...args)
      }
      const pass = layer(476, 164, () => {
        c.translate(238, 80)
        ticket(476, 160, 0, 1)
      }, 2)
      const waves = layer(720, 200, () => {
        c.translate(0, 100)
        for (let i=0; i<8; i++) {
          c.beginPath()
          c.moveTo(130, 0)
          c.bezierCurveTo(300, 0, 335, -100 + i*15, 488, -45 + i*7)
          c.bezierCurveTo(595, 5 + i*3, 645, 39 - i*10, 760, 10 - i*14)
          stroke(grad(100, 0, 720, 0, '#ff873a00', '#f5a86844', '#f1bf751d', '#edbe6d00'), 1.2)
        }
      }, 1.5)
      return [pass, waves].map(canvas => canvas.toDataURL().split(',')[1])
    })
    fs.mkdirSync(output, { recursive: true })
    for (const [i, name] of ['ticket', 'waves'].entries()) {
      execFileSync('magick', ['png:-', '+dither', '-colors', '240', '-depth', '8', '-strip',
        '-define', 'png:compression-level=9', path.join(output, name + '.png')],
        { input: Buffer.from(images[i], 'base64') })
    }
  } finally {
    await browser.close()
  }
}
render().catch(error => { console.error(error); process.exitCode = 1 })
