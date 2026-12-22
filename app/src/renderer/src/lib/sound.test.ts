import { describe, expect, it } from 'vitest'
import { renderSound } from './sound'

describe('renderSound', () => {
  const bytes = renderSound([[440, 0, 0.1]])
  const view = new DataView(bytes.buffer)
  const text = (at: number): string => String.fromCharCode(...bytes.slice(at, at + 4))

  it('makes a valid WAV file', () => {
    expect([text(0), text(8), text(12), text(36)]).toEqual(['RIFF', 'WAVE', 'fmt ', 'data'])
    expect(view.getUint32(4, true)).toBe(bytes.length - 8)
    expect(view.getUint32(40, true)).toBe(bytes.length - 44)
    expect((bytes.length - 44) / 2 / view.getUint32(24, true)).toBeCloseTo(0.1, 2)
  })

  it('is audible, stays soft and ends in silence', () => {
    const samples = Array.from({ length: (bytes.length - 44) / 2 }, (_, i) =>
      Math.abs(view.getInt16(44 + i * 2, true)),
    )
    const loudest = Math.max(...samples)
    expect(loudest).toBeGreaterThan(3000)
    expect(loudest).toBeLessThan(4000)
    expect(Math.max(...samples.slice(-20))).toBeLessThan(20)
  })
})
