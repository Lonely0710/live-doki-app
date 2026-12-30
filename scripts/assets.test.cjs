const {test} = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const {gunzipSync} = require('node:zlib')

const root = path.resolve(__dirname, '..')
const read = file => fs.readFileSync(path.join(root, file), 'utf8')
const files = dir => fs.readdirSync(path.join(root, dir)).filter(name => !name.startsWith('.')).sort()
const readmes = [['README.md','zh'], ['README.ja.md','ja'], ['README.en.md','en']]

test('release notes, website, README artwork and installers use the app version', () => {
  const {version, updates} = JSON.parse(read('mygo.json'))
  assert.equal(read(updates.changelog).match(/^## (\S+)/m)?.[1], version, 'first changelog entry')
  assert.equal(read('docs/index.html').match(/<span class="v">Vol\. ([^<]+)<\/span>/)?.[1], version)
  const badge = 'version-' + version + '.svg'
  assert.deepEqual(files('assets/readme/badges').filter(name => name.startsWith('version-')), [badge])
  assert.ok(read('assets/readme/badges/' + badge).includes('>v' + version + '</text>'))
  for (const [file] of readmes) {
    const md = read(file)
    const image = md.match(/src="assets\/readme\/badges\/(version-[^"]+)" alt="([^"]+)"/)
    assert.equal(image?.[1], badge, file)
    assert.ok(image[2].endsWith(' ' + version), file)
    assert.equal(md.match(/^- \*\*(\d+\.\d+\.\d+)\*\*/m)?.[1], version, file)
  }
  for (const file of ['packaging/darwin/background.svg', 'packaging/windows/wizard.svg',
    'assets/readme/hero.svg', 'assets/readme/hero.ja.svg', 'assets/readme/hero.en.svg']) {
    assert.equal(read(file).match(/VOL\.? (\d+\.\d+\.\d+)/)?.[1], version, file)
  }
})

test('build requirements match the public badges and download guide', () => {
  const {staticBadges} = require('../docs/badges.js')
  const mod = read('go.mod')
  const go = mod.match(/^go (\S+)/m)[1]
  const mygo = mod.match(/github\.com\/egoist\/mygo (v\S+)/)[1]
  const mac = JSON.parse(read('mygo.json')).macos.minimumSystemVersion.replace(/\.0$/, '') + '+'
  for (const [key, value] of [['go', go + '+'], ['mygo', mygo], ['mac', mac]]) {
    const [label, shown] = staticBadges[key]
    assert.equal(shown, value, key)
    assert.ok(read('assets/readme/badges/' + key + '.svg').includes('>' + value + '</text>'), key)
    for (const [file] of readmes) assert.ok(read(file).includes('alt="' + label + ' ' + value + '"'), file)
  }
  assert.ok(read('docs/download.js').includes("support:'" + mac + " / Apple Silicon'"))
  assert.ok(read('docs/download.html').includes('macOS ' + mac + ' / Apple Silicon'))
})

test('each README embeds its GitHub video and links the cover to the matching 4K film', () => {
  const attachments = {
    zh: '15bd6b0b-c685-47e1-9d12-687173b65a21',
    ja: '3fa367aa-ecd4-46fe-9a5f-7a3fcda522dc',
    en: 'df899681-7150-4355-bc05-a395da023a8b'
  }
  const trailers = require('./trailers.json')
  for (const [file, lang] of readmes) {
    const md = read(file)
    const key = 'video/2.0/' + lang + '.mp4'
    assert.match(trailers[key], /^[a-f0-9]{64}$/)
    const film = 'https://jpop-live-calendar.pages.dev/' + key
    const hero = lang === 'zh' ? 'hero.svg' : 'hero.' + lang + '.svg'
    const cover = md.match(/<a href="([^"]+)"[^>]*><img src="assets\/readme\/(hero[^"]*)"/)
    assert.deepEqual(cover?.slice(1), [film, hero], file + ' cover')
    const inline = 'https://github.com/user-attachments/assets/' + attachments[lang]
    assert.deepEqual(md.match(/https:\/\/github\.com\/user-attachments\/assets\/[^\s]+/g), [inline], file)
    assert.ok(md.includes('\n\n' + inline + '\n\n'), file + ' video needs its own paragraph')
    assert.doesNotMatch(md, /<video\b/i, file)
  }
})

test('README links resolve and each language uses its own screenshots', () => {
  const published = new Set()
  for (const [file, lang] of readmes) {
    const md = read(file)
    const media = new Set()
    for (const [, url] of md.matchAll(/(?:\b(?:src|srcset|href)="|\]\()([^"\s)]+)/g)) {
      if (/^(?:https?:|#)/.test(url)) continue
      const name = url.split(/[?#]/)[0]
      assert.ok(fs.existsSync(path.join(root, name)), file + ' missing ' + name)
      if (name.startsWith('assets/readme/')) published.add(name)
      if (name.startsWith('assets/screenshots/')) {
        assert.ok(name.startsWith('assets/screenshots/' + lang + '/'), name)
        media.add(name)
      }
    }
    assert.equal(media.size, 5, file + ' should show five screenshots')
  }
  const dir = 'assets/readme'
  for (const entry of fs.readdirSync(path.join(root, dir), {recursive:true})) {
    const name = path.posix.join(dir, ...entry.split(path.sep))
    if (path.basename(name).startsWith('.') || !fs.statSync(path.join(root, name)).isFile()) continue
    assert.ok(published.has(name), 'unused README asset: ' + name)
  }
})

test('only the promotional films go through the Pages Function', () => {
  const routes = JSON.parse(read('docs/_routes.json'))
  assert.deepEqual(routes, {version: 1, include: ['/video/2.0/*'], exclude: []})
  const clip = 'LiveDoki-1080p-60fps.mp4'
  assert.deepEqual(files('docs/video'), [clip])
  assert.ok(read('docs/index.html').includes('src="video/' + clip + '"'))
  const config = JSON.parse(read('wrangler.jsonc'))
  assert.equal(config.env.production.r2_buckets[0].binding, 'TRAILERS')
  assert.ok(!config.r2_buckets && !config.env.preview?.r2_buckets)
})

test('embedded layers and Jelly stills have matching consumers', () => {
  const views = 'internal/views/'
  const headings = [...read(views + 'tab_headings.go').matchAll(/mustHeadingPNG\("([^"]+)"\)/g)]
  assert.deepEqual(files(views + 'headings'), headings.map(m => m[1]).sort())
  const scenes = JSON.parse(read(views + 'scenes/motion.json'))
  const layers = Object.entries(scenes).flatMap(([name, parts]) => parts.map((_, i) => name + '-' + i + '.png'))
  assert.deepEqual(files(views + 'scenes'), [...layers, 'motion.json'].sort())
  const clips = JSON.parse(gunzipSync(fs.readFileSync(path.join(root, 'internal/icons/jelly.json.gz'))))
  assert.deepEqual(files('internal/icons/jelly'), Object.keys(clips).map(name => name + '.svg').sort())
})

test('web and README feature icons match the website sections', () => {
  const roles = JSON.parse(read('docs/index.html').match(/const featureIcons = (\[.*?\]);/)[1])
  const names = roles.map(role => role + '.svg').sort()
  assert.deepEqual(files('assets/features'), names)
  assert.deepEqual(files('docs/features/motion'), names)
  for (const [file] of readmes) {
    const icons = [...read(file).matchAll(/src="assets\/features\/([^"]+)"/g)]
    assert.deepEqual(icons.map(m => m[1]).sort(), names)
  }
})
