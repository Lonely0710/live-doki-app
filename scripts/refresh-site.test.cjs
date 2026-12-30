const {test} = require('node:test')
const assert = require('node:assert/strict')
const {refresh, checkTrailers} = require('./refresh-site.cjs')

function scenario(event, read) {
  const calls = []
  const send = async () => { calls.push('POST') }
  const wait = async () => { calls.push('poll') }
  return {event, tag: event === 'release' ? 'v2.0.0' : '', read, send, wait, probe: async () => {}, attempts: 3, calls}
}
const current = () => ({generated_at: new Date().toISOString()})
const stale = {generated_at: '2025-01-01T00:00:00Z'}

test('recent deployments skip scheduled builds but not manual ones', async () => {
  const scheduled = scenario('schedule', current)
  await refresh(scheduled)
  assert.deepEqual(scheduled.calls, [])
  const manual = scenario('workflow_dispatch', current)
  await refresh(manual)
  assert.deepEqual(manual.calls, ['POST', 'poll'])
})

test('after accepting a hook, poll only the site until new data is visible', async () => {
  let reads = 0
  const options = scenario('schedule', () => Promise.resolve(++reads < 3 ? stale : current()))
  await refresh(options)
  assert.deepEqual(options.calls, ['POST', 'poll', 'poll'])
  const broken = scenario('workflow_dispatch', async () => stale)
  await assert.rejects(refresh(broken), /still old/)
  assert.deepEqual(broken.calls, ['POST', 'poll', 'poll', 'poll'])
})

test('skip older releases, wait for both feeds on the latest stable release', async () => {
  const older = scenario('release', async () => ({tag_name: 'v2.0.1'}))
  await refresh(older)
  assert.deepEqual(older.calls, [])
  let windowsChecks = 0
  const latest = scenario('release', async url => {
    if (url.endsWith('/releases/latest')) return {tag_name: 'v2.0.0'}
    if (url.includes('events.json')) return current()
    if (url.includes('windows-amd64') && ++windowsChecks === 1) return {version: '1.2.1'}
    return {version: '2.0.0'}
  })
  await refresh(latest)
  assert.deepEqual(latest.calls, ['POST', 'poll', 'poll'])
})

test('a missing deploy hook fails before contacting Cloudflare', async () => {
  await assert.rejects(refresh({event: 'workflow_dispatch'}), /Missing CF_DEPLOY_HOOK/)
})

test('only the GitHub release lookup receives the Actions token, including manual retries', async t => {
  const original = process.env.GITHUB_TOKEN
  t.after(() => {
    if (original === undefined) delete process.env.GITHUB_TOKEN
    else process.env.GITHUB_TOKEN = original
  })
  process.env.GITHUB_TOKEN = 'test-only'
  const hook = 'https://example.org/hook'
  const seen = []
  t.mock.method(globalThis, 'fetch', async (url, options) => {
    const headers = new Headers(options.headers)
    if (url === 'https://api.github.com/repos/Lonely0710/live-doki-app/releases/latest') {
      assert.equal(headers.get('Authorization'), 'Bearer test-only')
      assert.equal(options.redirect, 'error')
      seen.push('latest')
      return Response.json({tag_name: 'v2.0.0'})
    }
    assert.equal(headers.has('Authorization'), false)
    if (url === hook) {
      seen.push('hook')
      return new Response(null)
    }
    const {origin, pathname} = new URL(url)
    assert.equal(origin, 'https://jpop-live-calendar.pages.dev')
    seen.push(pathname)
    if (pathname.endsWith('.mp4')) {
      return new Response('1234ftyp', {status: 206, headers: {
        'Content-Type': 'video/mp4', 'Content-Range': 'bytes 0-7/1234'
      }})
    }
    return Response.json(pathname.endsWith('events.json') ? current() : {version: '2.0.0'})
  })
  for (const event of ['release', 'workflow_dispatch']) {
    seen.length = 0
    await refresh({event, tag: 'v2.0.0', hook, wait: async () => {}, attempts: 1})
    assert.deepEqual(seen.sort(), ['latest', 'hook', '/data/events.json',
      '/updates/update-darwin-arm64.json', '/updates/update-windows-amd64.json',
      '/video/2.0/zh.mp4', '/video/2.0/ja.mp4', '/video/2.0/en.mp4'].sort())
  }
})

test('probe the three public video routes with tiny requests and reject HTML fallbacks', async () => {
  const urls = []
  const headers = {'Content-Type': 'video/mp4', 'Content-Range': 'bytes 0-7/1234'}
  await checkTrailers(async (url, options) => {
    urls.push(url)
    assert.equal(options.headers.Range, 'bytes=0-7')
    return new Response('1234ftyp', {status: 206, headers})
  })
  assert.deepEqual(urls.sort(), ['en','ja','zh'].map(lang =>
    'https://jpop-live-calendar.pages.dev/video/2.0/' + lang + '.mp4'))
  await assert.rejects(checkTrailers(async () => new Response('<html>')), /Invalid video range/)
  await assert.rejects(checkTrailers(async () => new Response('invalid!', {status: 206, headers})), /Invalid MP4/)
})

test('a broken R2 binding fails verification without submitting the build twice', async () => {
  const options = scenario('workflow_dispatch', current)
  options.probe = async () => { throw new Error('video unavailable') }
  await assert.rejects(refresh(options), /video unavailable/)
  assert.deepEqual(options.calls, ['POST', 'poll', 'poll', 'poll'])
  const recent = scenario('schedule', current)
  await assert.rejects(refresh({...recent, probe: options.probe}), /video unavailable/)
  assert.deepEqual(recent.calls, [])
})
