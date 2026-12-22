import { describe, expect, it } from 'vitest'
import { misleadingHost, realHost } from './linkHost'

describe('misleadingHost', () => {
  it('flags text that names another host than the link', () => {
    expect(misleadingHost('https://bank.com', 'https://evil.example/login')).toBe('evil.example')
    expect(misleadingHost('bank.com/secure', 'https://bank.com.evil.net/')).toBe(
      'bank.com.evil.net',
    )
    expect(misleadingHost(' www.bank.com ', 'https://evil.example/')).toBe('evil.example')
  })
  it('stays quiet when the host matches, with or without www and path', () => {
    expect(misleadingHost('https://bank.com/a', 'https://www.bank.com/b')).toBeNull()
    expect(misleadingHost('bank.com', 'https://BANK.com/')).toBeNull()
  })
  it('stays quiet for ordinary link text', () => {
    expect(misleadingHost('click here', 'https://evil.example/')).toBeNull()
    expect(misleadingHost('Read the report. Now', 'https://evil.example/')).toBeNull()
    expect(misleadingHost('see bank.com today', 'https://evil.example/')).toBeNull()
  })
  it('shows a punycode host as it really is', () => {
    expect(misleadingHost('apple.com', 'https://xn--pple-43d.com/')).toBe('xn--pple-43d.com')
  })
  it('has no host for mailto links', () => {
    expect(realHost('mailto:a@b.nl')).toBeNull()
    expect(misleadingHost('bank.com', 'mailto:a@b.nl')).toBeNull()
  })
})
