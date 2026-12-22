import { describe, expect, it } from 'vitest'
import { DEV_FLAG, coreOverrides } from './devFlags'

const env = { ATRIUM_CORE: '/tmp/other-core', ATRIUM_CORE_ARGS: '--demo  --x' }

describe('coreOverrides', () => {
  it('honours the environment in a development build', () => {
    expect(coreOverrides(false, [], env)).toEqual({
      binary: '/tmp/other-core',
      args: ['--demo', '--x'],
    })
  })
  it('ignores the environment in a packaged build without the flag', () => {
    expect(coreOverrides(true, ['Atrium.exe'], env)).toEqual({ binary: null, args: [] })
  })
  it('honours it in a packaged build with the flag on the command line', () => {
    expect(coreOverrides(true, ['Atrium.exe', DEV_FLAG], env).args).toEqual(['--demo', '--x'])
  })
  it('handles an empty environment', () => {
    expect(coreOverrides(false, [], {})).toEqual({ binary: null, args: [] })
    expect(coreOverrides(true, [DEV_FLAG], { ATRIUM_CORE: ' ' })).toEqual({
      binary: null,
      args: [],
    })
  })
})
