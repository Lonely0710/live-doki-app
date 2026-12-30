// Embed a first paint for visitors who can't reach api.github.com.
const {execFileSync} = require('node:child_process')
const fs = require('node:fs')
const {publishedReleases} = require('../docs/releases.js')
const [, , repo, target] = process.argv

async function snapshot() {
  const releases = await publishedReleases(path => JSON.parse(execFileSync('curl', [
    '-fsSL', '--max-time', '12', 'https://api.github.com/repos/' + repo + '/' + path
  ], {encoding:'utf8', maxBuffer:16*1024*1024})))
  const html = fs.readFileSync(target, 'utf8')
  const slot = '<script type="application/json" id="release-data">null</script>'
  if (!html.includes(slot)) throw new Error('Missing release data slot')
  const data = JSON.stringify(releases).replaceAll('<', '\\u003c')
  fs.writeFileSync(target, html.replace(slot, () => slot.replace('null', () => data)))
  console.log('site: saved', releases.length, 'published releases')
}
snapshot().catch(error => { console.error(error.message); process.exitCode = 1 })
