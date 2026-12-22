import { describe, expect, it } from 'vitest'
import { desktopEntry } from './autostart'
import { browserUserAgent } from './userAgent'
import { scrub, truncate } from './text'

describe('desktopEntry', () => {
  it('quotes the command and its arguments', () => {
    const text = desktopEntry('/opt/My Apps/Atrium.AppImage', ['--hidden'])
    expect(text).toContain('Exec="/opt/My Apps/Atrium.AppImage" "--hidden"')
    expect(text.startsWith('[Desktop Entry]')).toBe(true)
  })
  it('escapes characters the format treats specially', () => {
    expect(desktopEntry('/a/b"c$d', [])).toContain('"/a/b\\"c\\$d"')
    expect(desktopEntry('/a/50%', [])).toContain('"/a/50%%"')
  })
})

describe('browserUserAgent', () => {
  it('removes the Electron and Atrium tokens', () => {
    const ua =
      'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) atrium-app/0.1.0 Chrome/140.0.0.0 Electron/41.7.1 Safari/537.36'
    expect(browserUserAgent(ua)).toBe(
      'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36',
    )
    expect(browserUserAgent(ua.replace('atrium-app', 'Atrium'))).not.toMatch(/atrium|electron/i)
  })
})

describe('text helpers', () => {
  it('truncates with an ellipsis', () => {
    expect(truncate('abcdef', 4)).toBe('abc…')
    expect(truncate('abc', 4)).toBe('abc')
  })
  it('scrubs secrets and ignores very short ones', () => {
    expect(scrub('bad key sk-abc123 here', ['sk-abc123', undefined, 'a'])).toBe('bad key *** here')
  })
})
