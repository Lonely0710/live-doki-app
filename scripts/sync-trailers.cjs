// Run deliberately when new film masters are ready, never during site builds.
const {spawnSync} = require('node:child_process')
const {createHash} = require('node:crypto')
const fs = require('node:fs')
const path = require('node:path')
const os = require('node:os')
const films = require('./trailers.json')
const root = path.resolve(__dirname, '..')
const {bucket_name: bucket} = JSON.parse(fs.readFileSync(path.join(root, 'wrangler.jsonc'), 'utf8'))
  .env.production.r2_buckets.find(b => b.binding === 'TRAILERS')
const digest = file => createHash('sha256').update(fs.readFileSync(file)).digest('hex')

function sync() {
  const [mode, dir, ...other] = process.argv.slice(2)
  if (other.length || !(mode === '--local' && dir || mode === '--remote' && !dir)) {
    throw new Error('Usage: node scripts/sync-trailers.cjs --remote | --local <state-directory>')
  }
  const flags = dir ? ['--local', '--persist-to', path.resolve(dir)] : ['--remote']
  function run(op, key, file, ...extra) {
    const args = ['r2', 'object', op, bucket + '/' + key, '--file', file, ...flags, ...extra]
    const result = spawnSync('wrangler', args, {cwd: root, encoding: 'utf8', timeout: 180000})
    if (result.error) throw result.error
    if (result.status === 0) return true
    const log = result.stdout + result.stderr
    if (op === 'get' && /The specified key does not exist|NoSuchKey/.test(log)) return false
    throw new Error(log)
  }
  for (const [key, sha] of Object.entries(films)) {
    if (!/^video\/\d+\.\d+\/(zh|ja|en)\.mp4$/.test(key) || digest(path.join(root, key)) !== sha) {
      throw new Error('Unexpected local file or checksum for ' + key)
    }
  }

  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'livedoki-r2-'))
  try {
    for (const [key, sha] of Object.entries(films)) {
      const file = path.join(tmp, path.basename(key))
      const exists = run('get', key, file)
      if (!exists) {
        run('put', key, path.join(root, key), '--content-type', 'video/mp4', '--content-disposition', 'inline')
        if (!run('get', key, file)) throw new Error('Missing after upload: ' + key)
      }
      if (digest(file) !== sha) throw new Error('Different R2 content for ' + key + '. Use a new versioned URL.')
      console.log(exists ? 'Unchanged' : 'Uploaded and verified', key)
    }
  } finally {
    fs.rmSync(tmp, {force: true, recursive: true})
  }
}
sync()
