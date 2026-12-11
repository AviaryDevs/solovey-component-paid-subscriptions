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
    const isFirstParty = path => {
      const name = /^github\.com\/([^/]+)\/([^/]+)/i.exec(path)
      return name && (owners.has(name[1].toLowerCase()) || /^solovey-/i.test(name[2]))
    }
    const namespace = own.slice(0, own.lastIndexOf('/'))
    const backend = `${namespace}/solovey-backend`
    const allowed = new Set([own, backend, `${namespace}/solovey-host`, `${namespace}/solovey-contracts`])
    for (const path of go('list', '-m', '-f', '{{.Path}}', 'all').trim().split(/\r?\n/)) {
      assert.ok(!isFirstParty(path) || allowed.has(path), `Unregistered Paid dependency: ${path}`)
    }
    const host = `${namespace}/solovey-host`
    assert.deepEqual(mod.Require.filter(({ Path, Indirect }) => !Indirect && isFirstParty(Path)).map(({ Path }) => Path), [backend, host])
    const settingsDependencies = new Set([
      ...['settings/catalog', 'settings/schema', 'settings/validation', 'security/ssrf'].map(path => `${backend}/${path}`),
      ...['hostref', 'coreruntime', 'outbounds', 'subscriptions/clientfacts', 'subscriptions/protocoldefaults', 'subscriptions/canonical'].map(path => `${host}/${path}`),
    ])
    const hostTelegram = new Set([`${host}/componentkit/telegram`, `${host}/httpheader`, `${host}/redact`])
    const format = '{{if .Module}}{{if not .Module.Main}}{{.Module.Path}}|{{.ImportPath}}{{end}}{{end}}'
    for (const ownerPackage of go('list', './...').trim().split(/\r?\n/)) {
      for (const row of go('list', '-deps', '-test', '-f', format, ownerPackage).trim().split(/\r?\n/)) {
        const [module, imported] = row.trim().split('|')
        if (!imported || !isFirstParty(module)) continue
        if (ownerPackage === `${own}/panelstore` && module === backend) continue
        if (ownerPackage === `${own}/customerbot` && hostTelegram.has(imported)) continue
        if (ownerPackage === `${own}/settings` && settingsDependencies.has(imported)) continue
        assert.fail(`Unexpected Paid package dependency: ${ownerPackage} -> ${imported}`)
      }
    }
    const transfer = read('../owner-transfer.json')
    const git = (...args) => execFileSync('git', args, { encoding: 'utf8' }).trim()
    assert.equal(transfer.version, 1)
    for (const sha of [transfer.sourceCommit, transfer.filteredHistory, transfer.relocation]) assert.match(sha, /^[a-f0-9]{40}$/)
    git('merge-base', '--is-ancestor', transfer.filteredHistory, transfer.relocation)
    git('merge-base', '--is-ancestor', transfer.relocation, 'HEAD')
    for (const [original, relocated] of Object.entries(transfer.files)) {
      assert.equal(git('rev-parse', `${transfer.filteredHistory}:${original}`), git('rev-parse', `${transfer.relocation}:${relocated}`), relocated)
    }
    console.log('Paid source projection, retained settings history, and dependency boundaries verified')
    break
  }
  default:
    throw Error('Usage: node tools/source-inputs.mjs sdk|deps')
}
