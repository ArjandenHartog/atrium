import { describe, expect, it } from 'vitest'
import { stripBidi } from './bidi'

describe('stripBidi', () => {
  it('removes embeddings, overrides, isolates and marks', () => {
    expect(stripBidi('photo\u202Egpj.exe')).toBe('photogpj.exe')
    expect(stripBidi('a\u2066b\u2069c\u200Ed\u200Fe\u061Cf')).toBe('abcdef')
  })
  it('keeps ordinary text, also right to left scripts', () => {
    expect(stripBidi('שלום world')).toBe('שלום world')
  })
})
