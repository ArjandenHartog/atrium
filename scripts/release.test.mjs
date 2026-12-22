// node --test scripts/
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { nextVersion } from './next-version.mjs'
import { releaseNotes } from './release-notes.mjs'

test('the first release is 0.1.0', () => {
  assert.deepEqual(nextVersion('minor', []), { beta: '0.1.0-beta.1', stable: '0.1.0' })
})
test('a failed beta is followed by the next beta of the same version', () => {
  const tags = ['v0.1.0', 'v0.2.0-beta.1', 'v0.2.0-beta.10', 'v0.2.0-beta.9']
  assert.deepEqual(nextVersion('minor', tags), { beta: '0.2.0-beta.11', stable: '0.2.0' })
  assert.deepEqual(nextVersion('patch', tags), { beta: '0.1.1-beta.1', stable: '0.1.1' })
})
test('versions are compared as numbers', () => {
  assert.equal(nextVersion('patch', ['v0.9.0', 'v0.10.0']).stable, '0.10.1')
  assert.equal(nextVersion('major', ['v0.9.0', 'v0.10.0']).stable, '1.0.0')
})
test('a pushed beta tag sets the version', () => {
  assert.deepEqual(nextVersion('v2.0.0-beta.1', ['v1.0.0', 'v2.0.0-beta.1']), {
    beta: '2.0.0-beta.1',
    stable: '2.0.0',
  })
  assert.throws(() => nextVersion('v1.0.0-beta.2', ['v1.0.0']), /already released/)
  assert.throws(() => nextVersion('v1.0.0; rm -rf /', []), /Not a version/)
})
test('the notes link every file and mark a beta', () => {
  const make = (tag) =>
    releaseNotes({ tag, repo: 'o/r', sizeOf: () => 134_400_000, changes: '## Changes' })
  const stable = make('v1.0.0')
  for (const f of [
    'mac-arm64.dmg',
    'mac-arm64.zip',
    'mac-x64.dmg',
    'win-x64.exe',
    'win-x64.msi',
    'win-x64-portable.exe',
    'linux-x64.AppImage',
    'linux-x64.deb',
  ])
    assert.ok(stable.includes(`releases/download/v1.0.0/Atrium-${f}"`), f)
  assert.ok(
    stable.includes('134 MB') &&
      stable.endsWith('## Changes\n') &&
      !stable.includes('This is a beta'),
  )
  assert.ok(make('v1.0.0-beta.1').startsWith('> **This is a beta**'))
})
