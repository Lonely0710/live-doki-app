// A successful Deploy Hook response only means the build was queued.
const site = 'https://jpop-live-calendar.pages.dev'
const latestRelease = 'https://api.github.com/repos/Lonely0710/live-doki-app/releases/latest'
const targets = ['darwin-arm64', 'windows-amd64']
const trailers = Object.keys(require('./trailers.json'))
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms))

async function readJSON(url) {
  const options = {signal: AbortSignal.timeout(10000), cache: 'no-store'}
  if (url === latestRelease && process.env.GITHUB_TOKEN) {
    options.headers = {Authorization: 'Bearer ' + process.env.GITHUB_TOKEN}
    options.redirect = 'error'
  }
  const response = await fetch(url, options)
  if (!response.ok) throw new Error('HTTP ' + response.status + ' for ' + url)
  return response.json()
}

async function trigger(hook) {
  if (!hook) throw new Error('Missing CF_DEPLOY_HOOK')
  // Never echo the secret hook URL and never retry a potentially accepted POST.
  let response
  try {
    response = await fetch(hook, {method: 'POST', redirect: 'error', signal: AbortSignal.timeout(30000)})
  } catch {
    throw new Error('Pages hook request failed. Check Cloudflare deployments before retrying.')
  }
  if (!response.ok) throw new Error('Pages hook rejected the request (HTTP ' + response.status + ')')
}

// Check the actual public route, including seeking, without downloading the films.
async function checkTrailers(get = fetch) {
  await Promise.all(trailers.map(async key => {
    const response = await get(site + '/' + key, {
      headers: {Range: 'bytes=0-7'}, signal: AbortSignal.timeout(10000)
    })
    if (response.status !== 206 || response.headers.get('Content-Type') !== 'video/mp4' ||
        !/^bytes 0-7\/[1-9]\d*$/.test(response.headers.get('Content-Range'))) {
      await response.body?.cancel()
      throw new Error('Invalid video range response for ' + key + ' (HTTP ' + response.status + ')')
    }
    const header = Buffer.from(await response.arrayBuffer())
    if (header.length !== 8 || header.toString('ascii', 4) !== 'ftyp') {
      throw new Error('Invalid MP4 header for ' + key)
    }
  }))
}

async function refresh({event, tag, hook, read = readJSON, send = trigger, wait = sleep, attempts = 30, probe = checkTrailers}) {
  const start = Date.now()
  const verifyRelease = event === 'release' || (event === 'workflow_dispatch' && tag)
  if (verifyRelease) {
    if (!/^v\d+\.\d+\.\d+$/.test(tag)) throw new Error('Expected a stable vX.Y.Z tag')
    const latest = await read(latestRelease)
    if (latest.tag_name !== tag) {
      console.log('Skipping a release that is not marked latest:', tag)
      return
    }
  }
  const data = async () => read(site + '/data/events.json?check=' + Date.now())
  if (event === 'schedule') {
    const previous = await data().catch(() => null)
    const age = Date.now() - Date.parse(previous?.generated_at)
    if (age >= 0 && age < 3600000) {
      console.log('Site refreshed within the last hour. Skipping duplicate build.')
      return probe()
    }
  }
  await send(hook)
  console.log('Pages accepted the build request.')
  let reason
  for (let i = 0; i < attempts; i++) {
    await wait(20000)
    try {
      const current = await data()
      if (!(Date.parse(current.generated_at) >= Math.floor(start / 1000) * 1000)) {
        reason = 'the public event snapshot is still old'
        continue
      }
      if (verifyRelease) {
        const manifests = await Promise.all(targets.map(platform =>
          read(site + '/updates/update-' + platform + '.json?check=' + Date.now())))
        if (manifests.some(m => 'v' + m.version !== tag)) {
          reason = 'the two update feeds do not both match ' + tag
          continue
        }
      }
      await probe()
      console.log('Verified live events and trailers:', current.generated_at, tag || '')
      return
    } catch (err) {
      reason = err.message
    }
  }
  throw new Error('Could not verify the Pages deployment: ' + reason)
}

module.exports = {refresh, checkTrailers}
if (require.main === module) {
  refresh({event: process.env.GITHUB_EVENT_NAME, tag: process.env.RELEASE_TAG, hook: process.env.CF_DEPLOY_HOOK})
    .catch(err => {console.error(err.message); process.exitCode = 1})
}
