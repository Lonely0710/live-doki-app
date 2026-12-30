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
