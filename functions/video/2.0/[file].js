// Only these public films can be read from the private R2 binding.
export async function onRequest({request, env, params}) {
  if (!/^(zh|ja|en)\.mp4$/.test(params.file)) return new Response(null, {status: 404})
  if (request.method !== 'GET' && request.method !== 'HEAD') {
    return new Response(null, {status: 405, headers: {Allow: 'GET, HEAD'}})
  }
  const bucket = env.TRAILERS
  if (!bucket) return new Response(null, {status: 503, headers: {'Cache-Control': 'no-store'}})

  const key = 'video/2.0/' + params.file
  const head = request.method === 'HEAD'
  const match = /^bytes=(\d*)-(\d*)$/i.exec(request.headers.get('Range') || '')
  let range
  if (!head && match && (match[1] || match[2])) {
    const meta = await bucket.head(key)
    if (!meta) return new Response(null, {status: 404})
    const validator = request.headers.get('If-Range')
    if (!validator || validator === meta.httpEtag) {
      const start = match[1] ? Number(match[1]) : Math.max(0, meta.size - Number(match[2]))
      const end = match[1] && match[2] ? Math.min(meta.size - 1, Number(match[2])) : meta.size - 1
      if (start > end) {
        return new Response(null, {status: 416, headers: {'Content-Range': 'bytes */' + meta.size}})
      }
      range = {offset: start, length: end - start + 1}
    }
  }

  const object = head ? await bucket.head(key) : await bucket.get(key, range ? {range} : undefined)
  if (!object) return new Response(null, {status: 404})
  const headers = new Headers({
    'Content-Type': 'video/mp4',
    'Content-Disposition': 'inline',
    'Content-Length': String(range ? range.length : object.size),
    'Accept-Ranges': 'bytes',
    'Cache-Control': 'public, max-age=86400',
    'X-Content-Type-Options': 'nosniff',
    'ETag': object.httpEtag
  })
  if (range) {
    const {offset, length} = range
    headers.set('Content-Range', `bytes ${offset}-${offset + length - 1}/${object.size}`)
  }
  return new Response(head ? null : object.body, {status: range ? 206 : 200, headers})
}
