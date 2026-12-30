const {test} = require('node:test')
const assert = require('node:assert/strict')
const {pathToFileURL} = require('node:url')
const path = require('node:path')
const handler = import(pathToFileURL(path.resolve(__dirname, '../functions/video/2.0/[file].js')))

async function request(file, method, headers = {}) {
  const meta = {size: 10, httpEtag: '"original"'}
  const bucket = {
    head: async key => key === 'video/2.0/zh.mp4' ? meta : null,
    async get(key, options) {
      if (!await this.head(key)) return null
      const {offset, length} = options?.range ?? {offset: 0, length: meta.size}
      return {...meta, body: '0123456789'.slice(offset, offset + length)}
    }
  }
  return (await handler).onRequest({
    env: {TRAILERS: bucket}, params: {file},
    request: new Request('https://example.org/video/2.0/' + file, {method, headers})
  })
}

test('R2 only serves the three films and handles missing objects', async () => {
  assert.equal((await request('other.mp4', 'GET')).status, 404)
  assert.equal((await request('en.mp4', 'GET')).status, 404)
  assert.equal((await request('zh.mp4', 'PUT')).status, 405)
  const head = await request('zh.mp4', 'HEAD')
  assert.equal(head.status, 200)
  assert.equal(head.headers.get('Content-Type'), 'video/mp4')
  assert.equal(head.headers.get('Content-Length'), '10')
  assert.equal(await head.text(), '')
})

test('R2 supports video seeking, suffixes and out-of-range requests', async () => {
  for (const [range, status, expected, contentRange] of [
    ['', 200, '0123456789', null],
    ['0-1', 206, '01', 'bytes 0-1/10'],
    ['6-', 206, '6789', 'bytes 6-9/10'],
    ['-2', 206, '89', 'bytes 8-9/10'],
    ['7-20', 206, '789', 'bytes 7-9/10'],
    ['10-', 416, '', 'bytes */10']
  ]) {
    const r = await request('zh.mp4', 'GET', range ? {Range: 'bytes=' + range} : {})
    assert.equal(r.status, status)
    assert.equal(r.headers.get('Content-Range'), contentRange)
    assert.equal(await r.text(), expected)
  }
  const changed = await request('zh.mp4', 'GET', {Range: 'bytes=1-2', 'If-Range': '"stale"'})
  assert.equal(changed.status, 200)
})
