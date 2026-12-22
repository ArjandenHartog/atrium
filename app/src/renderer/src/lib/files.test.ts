import { describe, expect, it } from 'vitest'
import { displayName, fileName } from './files'

describe('fileName', () => {
  it('appends the extension', () => {
    expect(fileName('Sanne', 'txt')).toBe('Sanne.txt')
  })

  it('replaces characters that are not allowed on Windows', () => {
    expect(fileName('a/b\\c:d*e?f"g<h>i|j', 'json')).toBe('a b c d e f g h i j.json')
  })

  it('removes control characters and collapses spaces', () => {
    expect(fileName('  one\n\ttwo\u0000   three  ', 'txt')).toBe('one two three.txt')
  })

  it('falls back to "chat" for an empty or unusable title', () => {
    expect(fileName('', 'txt')).toBe('chat.txt')
    expect(fileName(' / \\ ', 'txt')).toBe('chat.txt')
  })

  it('keeps names short', () => {
    expect(fileName('x'.repeat(200), 'txt')).toBe(`${'x'.repeat(80)}.txt`)
  })

  it('keeps letters from other scripts and does not split an emoji at the cut', () => {
    expect(fileName('Zoë 日本語', 'txt')).toBe('Zoë 日本語.txt')
    const cut = fileName(`${'a'.repeat(79)}😀😀`, 'txt')
    expect(cut).toBe(`${'a'.repeat(79)}😀.txt`)
    expect(() => encodeURIComponent(cut)).not.toThrow()
  })
})

describe('bidirectional controls', () => {
  it('are dropped from file names and shown names', () => {
    expect(fileName('photo\u202Egpj', 'txt')).toBe('photogpj.txt')
    expect(displayName('invoice\u202Efdp.exe')).toBe('invoicefdp.exe')
  })
})
