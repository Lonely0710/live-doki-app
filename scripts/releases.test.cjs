const {test} = require('node:test')
const assert = require('node:assert/strict')
const {publishedReleases} = require('../docs/releases.js')

const stable = {
  tag_name:'v1.0.0', name:'v1.0.0', body:'## Changes\n\n- **New** [feature](https://example.com)\n- Another change',
  draft:false, prerelease:false, published_at:'2026-05-03T00:03:00Z'
}

test('only public, dated releases are displayed, ordered by publication time', async () => {
  const newer = {...stable, tag_name:'v1.0.1', name:'A new version', published_at:'2026-05-03T01:30:00Z'}
  const result = await publishedReleases(() => [
    stable, {...stable, tag_name:'draft', draft:true},
    {...stable, tag_name:'preview', prerelease:true},
    {...stable, tag_name:'pending', published_at:null},
    {...stable, tag_name:'invalid', published_at:'unknown'}, newer
  ])
  assert.deepEqual(result.map(r => r.tag), ['v1.0.1', 'v1.0.0'])
  assert.equal(result[0].title, 'A new version')
  assert.equal(result[1].title, '')
  assert.equal(result[1].summary, 'New feature')
})

test('a full page of prereleases does not hide earlier stable releases', async () => {
  const page = Array.from({length:100}, (_, i) => ({...stable, tag_name:'preview-'+i, prerelease:true}))
  const result = await publishedReleases(path => path.endsWith('page=1') ? page : [stable])
  assert.deepEqual(result.map(r => r.tag), ['v1.0.0'])
})

test('an empty list clears old versions, a failed request does not', async () => {
  assert.deepEqual(await publishedReleases(() => []), [])
  await assert.rejects(publishedReleases(() => null))
  await assert.rejects(publishedReleases(() => ({message:'API rate limit exceeded'})))
})
