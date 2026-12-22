import { describe, expect, it } from 'vitest'
import { compareVersions, isNewer, parseVersion } from './semver'

describe('semver', () => {
  it('parses tags with a v and short forms', () => {
    expect(parseVersion('v1.2.3')?.core).toEqual([1, 2, 3])
    expect(parseVersion('2')?.core).toEqual([2, 0, 0])
    expect(parseVersion('1.2.3+build5')?.pre).toEqual([])
    expect(parseVersion('nightly')).toBeNull()
    expect(parseVersion('')).toBeNull()
  })
  it('compares numbers, not strings', () => {
    expect(isNewer('0.10.0', '0.9.9')).toBe(true)
    expect(isNewer('1.0.0', '0.99.99')).toBe(true)
    expect(isNewer('0.1.0', '0.1.0')).toBe(false)
    expect(isNewer('0.1.0', '0.1.1')).toBe(false)
    expect(isNewer('v0.2.0', '0.1.0')).toBe(true)
  })
  it('puts a release after its pre-releases', () => {
    expect(isNewer('1.0.0', '1.0.0-rc.1')).toBe(true)
    expect(isNewer('1.0.0-rc.1', '1.0.0')).toBe(false)
    expect(isNewer('1.0.0-rc.2', '1.0.0-rc.1')).toBe(true)
    expect(isNewer('1.0.0-rc.10', '1.0.0-rc.9')).toBe(true)
    expect(isNewer('1.0.0-beta', '1.0.0-alpha')).toBe(true)
    expect(isNewer('1.0.0-rc.1.1', '1.0.0-rc.1')).toBe(true)
  })
  it('never calls something newer when it cannot read it', () => {
    expect(isNewer('weird', '1.0.0')).toBe(false)
    expect(compareVersions('1.0.0', 'weird')).toBeNull()
  })
})
