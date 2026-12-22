import { describe, expect, it } from 'vitest'
import { toWaveform } from './recorder'

describe('toWaveform', () => {
  it('returns nothing for nothing', () => {
    expect(toWaveform([])).toEqual([])
  })

  it('scales to 0..1024 against the loudest bar', () => {
    expect(toWaveform([0.5, 1, 0.25])).toEqual([512, 1024, 256])
  })

  it('keeps one bar per sample when there are few', () => {
    expect(toWaveform([0.2])).toHaveLength(1)
    expect(toWaveform(Array(10).fill(0.3))).toHaveLength(10)
  })

  it('never returns more than 48 bars, and the peak survives squeezing', () => {
    const levels = Array.from({ length: 1000 }, (_, i) => (i === 500 ? 1 : 0.1))
    const bars = toWaveform(levels)
    expect(bars).toHaveLength(48)
    expect(Math.max(...bars)).toBe(1024)
    expect(Math.min(...bars)).toBeGreaterThan(0)
  })

  it('respects another bar count', () => {
    expect(toWaveform(Array(100).fill(1), 10)).toEqual(Array(10).fill(1024))
  })

  it('does not blow silence up to full height', () => {
    expect(toWaveform([0, 0, 0, 0])).toEqual([0, 0, 0, 0])
    // A very quiet recording stays quiet: the floor for the peak is 0.05.
    expect(Math.max(...toWaveform([0.01, 0.02]))).toBeLessThan(500)
  })

  it('covers every sample exactly once when squeezing', () => {
    const levels = Array.from({ length: 49 }, (_, i) => (i + 1) / 49)
    const bars = toWaveform(levels)
    expect(bars).toHaveLength(48)
    expect(bars.at(-1)).toBe(1024)
    expect([...bars].sort((a, b) => a - b)).toEqual(bars)
  })
})
