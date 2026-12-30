// Regenerate changed Kubai symbols with go run scripts/render-badge-icons.go.
// Run node scripts/render-readme-badges.cjs after changing a static badge.
// A GitHub README image cannot load other files, so embed the mark in its SVG.
const fs = require('node:fs')
const path = require('node:path')
const {version} = require('../mygo.json')
const {badge, badgeTilt, staticBadges} = require('../docs/badges.js')
const root = path.resolve(__dirname, '..')
const out = path.join(root, 'assets/readme/badges')
fs.mkdirSync(out, {recursive:true})
// Match the ticket cover and leave the corners transparent on both GitHub themes.
const seam = 30 + 9 * (version.length + 1)
const w = seam + 30
fs.writeFileSync(path.join(out, 'version-' + version + '.svg'), `<svg xmlns="http://www.w3.org/2000/svg" width="${w+6}" height="34" viewBox="0 0 ${w+6} 34" role="img">
  <title>LiveDoki v${version}</title>
  <defs>
    <path id="ticket" d="M3 0 H${seam-2.5} a2.5 2.5 0 0 0 5 0 H${w-3} q3 0 3 3 v16 q0 3 -3 3 H${seam+2.5} a2.5 2.5 0 0 0 -5 0 H3 q-3 0 -3 -3 V3 Q0 0 3 0Z"/>
    <clipPath id="edge"><use href="#ticket"/></clipPath>
  </defs>
  <g transform="translate(2 5) rotate(${badgeTilt(0)} ${w/2} 11)">
    <use href="#ticket" x="1.75" y="2.5" fill="#2E2A28" opacity=".28"/>
    <use href="#ticket" fill="#F3ECDF"/>
    <path fill="#E85A3A" d="M13 3.5 Q14 10 20.5 11 Q14 12 13 18.5 Q12 12 5.5 11 Q12 10 13 3.5Z"/>
    <text x="23" y="16" font-family="'SF Mono',Menlo,Consolas,monospace" font-size="14" font-weight="700" fill="#2E2A28">v${version}</text>
    <path clip-path="url(#edge)" fill="#E85A3A" d="M${seam} 0h30v22h-30Z"/>
    <g transform="translate(${seam} 0)">
      <path stroke="#2E2A28" stroke-dasharray="2 2" d="M0 2v18"/>
      <path stroke="#FFFAF0" d="M5 5v12m2 0V5m6 0v12m2 0V5m4 0v12m5 0V5"/>
      <path stroke="#FFFAF0" stroke-width="2.5" d="M10 5v12m12 0V5"/>
    </g>
    <use href="#ticket" fill="none" stroke="#2E2A28" stroke-width="1"/>
  </g>
</svg>
`)

// Repository statistics stay on the site, where they can refresh from GitHub.
Object.entries(staticBadges).forEach(([key, info], index) => {
  const [label, value, options] = info
  let icon = options.icon
  if (!icon.startsWith('data:')) {
    const folder = icon.startsWith('assets/') ? root : path.join(root, 'docs')
    icon = 'data:image/png;base64,' + fs.readFileSync(path.join(folder, icon)).toString('base64')
  }
  fs.writeFileSync(path.join(out, key+'.svg'), badge(label, value, {...options, icon}, badgeTilt(index+1))+'\n')
})

// GitHub strips inline styles. Clip the unmodified logo at the same 8/22 radius as the app.
const fanPages = fs.readFileSync(path.join(root, 'assets/credits/fan-pages.png')).toString('base64')
fs.writeFileSync(path.join(out, '../fan-pages.svg'), `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 22 22" width="22" height="22">
  <defs><clipPath id="corners"><rect width="22" height="22" rx="8"/></clipPath></defs>
  <image width="22" height="22" clip-path="url(#corners)" href="data:image/png;base64,${fanPages}"/>
</svg>
`)

// The artist avatar linked from https://zutomayo.net/profile/ via the official channel.
const zutomayo = fs.readFileSync(path.join(root, 'assets/credits/zutomayo.jpg')).toString('base64')
fs.writeFileSync(path.join(out, '../zutomayo.svg'), `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24">
  <defs><clipPath id="avatar"><circle cx="12" cy="12" r="12"/></clipPath></defs>
  <image width="24" height="24" clip-path="url(#avatar)" href="data:image/jpeg;base64,${zutomayo}"/>
</svg>
`)

// Keep the X mark and handle together when the credits column wraps.
const xMark = fs.readFileSync(path.join(root, 'assets/credits/x.svg'), 'utf8').match(/<path [^>]+\/>/)[0]
for (const [theme, color] of [['light', '#0969da'], ['dark', '#4493f8']]) {
  const mark = theme === 'dark' ? xMark.replace('<path ', '<path fill="white" ') : xMark
  fs.writeFileSync(path.join(out, '../lurulu159-' + theme + '.svg'), `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 106 22" width="106" height="22">
  <title>X @lurulu159</title>
  <svg y="4" width="14" height="14" viewBox="0 0 24 24">${mark}</svg>
  <text x="18" y="17" font-size="16" font-family="-apple-system,BlinkMacSystemFont,Segoe UI,Arial,sans-serif" fill="${color}">@lurulu159</text>
</svg>
`)
}
