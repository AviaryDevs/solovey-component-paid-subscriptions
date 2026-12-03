import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { readFileSync } from 'node:fs'

const read = path => JSON.parse(readFileSync(new URL(path, import.meta.url), 'utf8'))
const { version, references, registryProjectionSHA256 } = read('../.github/solovey-sources.json')
assert.equal(version, 1)
assert.deepEqual(Object.keys(references), ['component-paid-subscriptions.module', 'frontend.repository'])
assert.equal(createHash('sha256').update(JSON.stringify({ version, references })).digest('hex'),
  registryProjectionSHA256, 'Source projection digest drift')
const own = references['component-paid-subscriptions.module']
const repository = references['frontend.repository']
assert.match(own, /^github\.com\/[A-Za-z0-9-]+\/solovey-component-paid-subscriptions$/)
assert.match(repository, /^[A-Za-z0-9-]+\/solovey-frontend$/)

switch (process.argv[2]) {
  case 'sdk': {
    const pin = read('../HOST_UI_PIN.json')
    assert.match(pin.repository, /^[A-Za-z0-9-]+\/solovey-frontend$/)
    assert.match(pin.sourceCommit, /^[a-f0-9]{40}$/)
    console.log(`repository=${repository}\ncommit=${pin.sourceCommit}`)
    break
  }
  case 'deps': {
    const go = (...args) => execFileSync('go', args, { encoding: 'utf8', env: { ...process.env, GOWORK: 'off', GOFLAGS: '-mod=readonly' } })
    const mod = JSON.parse(go('mod', 'edit', '-json'))
    assert.equal(mod.Module.Path, own, 'Unexpected Paid module identity')
    assert.ok(!mod.Replace?.length, 'Module replacements are prohibited')
    const provenance = new URL(read('../SOURCE_PROVENANCE.json').originalRepository)
    assert.equal(provenance.origin, 'https://github.com')
    const owners = new Set([own.split('/')[1], repository.split('/')[0], provenance.pathname.split('/')[1]].map(s => s.toLowerCase()))
    for (const line of go('list', '-m', '-f', '{{.Path}}', 'all').trim().split(/\r?\n/)) {
      if (line === own) continue
      const name = /^github\.com\/([^/]+)\/([^/]+)/i.exec(line)
      assert.ok(!name || (!owners.has(name[1].toLowerCase()) && !/^solovey-/i.test(name[2])),
        `Paid must not depend on another Solovey owner: ${line}`)
    }
    console.log('Paid source projection and dependency boundaries verified')
    break
  }
  default:
    throw Error('Usage: node tools/source-inputs.mjs sdk|deps')
}
