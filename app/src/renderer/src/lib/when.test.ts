import { afterEach, describe, expect, it, vi } from 'vitest'
import { parseWhen } from './when'

const at = (y: number, m: number, d: number, h = 0, min = 0): number =>
  new Date(y, m - 1, d, h, min).getTime()

afterEach(() => vi.unstubAllEnvs())

// Monday 15 June 2026, 10:00 local time.
const NOW = at(2026, 6, 15, 10, 0)

describe('parseWhen: relative', () => {
  it.each([
    ['in 2 hours', 2 * 3_600_000],
    ['2h', 2 * 3_600_000],
    ['in 30 min', 30 * 60_000],
    ['45 minutes', 45 * 60_000],
    ['in an hour', 3_600_000],
    ['in half an hour', 30 * 60_000],
    ['in 1.5h', 90 * 60_000],
    ['in 3 days', 3 * 86_400_000],
    ['in a week', 7 * 86_400_000],
    ['  IN  2  HOURS  ', 2 * 3_600_000],
  ])('%s', (text, ms) => {
    expect(parseWhen(text, NOW)).toBe(NOW + ms)
  })

  it('rounds to the minute', () => {
    expect(parseWhen('in 10 min', NOW + 31_000)).toBe(NOW + 11 * 60_000)
  })

  it('rejects zero', () => {
    expect(parseWhen('in 0 minutes', NOW)).toBeNull()
  })
})

describe('parseWhen: clock times', () => {
  it.each([
    ['14:30', at(2026, 6, 15, 14, 30)],
    ['14.30', at(2026, 6, 15, 14, 30)],
    ['2pm', at(2026, 6, 15, 14)],
    ['at 7 pm', at(2026, 6, 15, 19)],
    ['at 11', at(2026, 6, 15, 11)],
    ['12pm', at(2026, 6, 15, 12)],
    ['today 15:00', at(2026, 6, 15, 15)],
    // Already past today: tomorrow.
    ['9:15', at(2026, 6, 16, 9, 15)],
    ['12am', at(2026, 6, 16, 0)],
  ])('%s', (text, expected) => {
    expect(parseWhen(text, NOW)).toBe(expected)
  })

  it('refuses a past time on today', () => {
    expect(parseWhen('today 8:00', NOW)).toBeNull()
  })

  it.each(['25:00', '9:75', '13pm', '0am', 'tomorrow 25:00'])('refuses %s', (text) => {
    expect(parseWhen(text, NOW)).toBeNull()
  })
})

describe('parseWhen: days', () => {
  it.each([
    ['tomorrow', at(2026, 6, 16, 9)],
    ['tomorrow 9am', at(2026, 6, 16, 9)],
    ['tmr 14:00', at(2026, 6, 16, 14)],
    ['tomorrow, 8:30', at(2026, 6, 16, 8, 30)],
    ['tomorrow at 9', at(2026, 6, 16, 9)],
    ['9am tomorrow', at(2026, 6, 16, 9)],
    ['tomorrow evening', at(2026, 6, 16, 20)],
    ['tonight', at(2026, 6, 15, 20)],
    ['this evening', at(2026, 6, 15, 20)],
    ['fri 14:00', at(2026, 6, 19, 14)],
    ['friday', at(2026, 6, 19, 9)],
    ['next friday at 5pm', at(2026, 6, 19, 17)],
    // Monday on a Monday means next week.
    ['mon', at(2026, 6, 22, 9)],
    ['sunday 10:00', at(2026, 6, 21, 10)],
    ['week', at(2026, 6, 22, 9)],
    ['next week', at(2026, 6, 22, 9)],
    ['weekend', at(2026, 6, 20, 9)],
  ])('%s', (text, expected) => {
    expect(parseWhen(text, NOW)).toBe(expected)
  })

  it('does not accept tonight after 20:00', () => {
    expect(parseWhen('tonight', at(2026, 6, 15, 21))).toBeNull()
  })
})

describe('parseWhen: dates', () => {
  it.each([
    ['24 dec', at(2026, 12, 24, 9)],
    ['dec 24', at(2026, 12, 24, 9)],
    ['24 december 18:00', at(2026, 12, 24, 18)],
    ['on 24 sept at 10:00', at(2026, 9, 24, 10)],
    ['2026-12-31 18:00', at(2026, 12, 31, 18)],
    ['2026-7-4', at(2026, 7, 4, 9)],
    ['31/12', at(2026, 12, 31, 9)],
    // A date that has passed this year means next year.
    ['1 mar', at(2027, 3, 1, 9)],
  ])('%s', (text, expected) => {
    expect(parseWhen(text, NOW)).toBe(expected)
  })

  it.each(['30 feb', '2026-02-30', '12/31', '0 jan', '32 jan', 'foo 12', '2020-01-01'])(
    'refuses %s',
    (text) => {
      expect(parseWhen(text, NOW)).toBeNull()
    },
  )

  it('keeps today when the time is still ahead, and refuses it when past', () => {
    expect(parseWhen('15 jun 18:00', NOW)).toBe(at(2026, 6, 15, 18))
    expect(parseWhen('15 jun', NOW)).toBeNull()
  })

  it('does not accept 29 February in a year without one', () => {
    expect(parseWhen('29 feb', NOW)).toBeNull()
  })
})

describe('parseWhen: nonsense', () => {
  it.each([
    '',
    '   ',
    'banana',
    'later',
    'yesterday',
    'tomorrow 9',
    '-5 minutes',
    'at',
    'now',
    '🙂',
  ])('returns null for %j', (text) => {
    expect(parseWhen(text, NOW)).toBeNull()
  })
})

describe('parseWhen: time zones and daylight saving', () => {
  it.each(['Europe/Amsterdam', 'America/New_York', 'Asia/Kolkata', 'Pacific/Auckland', 'UTC'])(
    'tomorrow 9am is 09:00 local in %s',
    (zone) => {
      vi.stubEnv('TZ', zone)
      const now = at(2026, 6, 15, 10)
      expect(parseWhen('tomorrow 9am', now)).toBe(at(2026, 6, 16, 9))
      expect(new Date(parseWhen('fri 14:00', now) as number).getHours()).toBe(14)
    },
  )

  it('keeps the wall clock across the spring change (Amsterdam, 29 March 2026)', () => {
    vi.stubEnv('TZ', 'Europe/Amsterdam')
    const result = parseWhen('tomorrow 9am', at(2026, 3, 28, 12)) as number
    expect(result).toBe(at(2026, 3, 29, 9))
    // 21 hours on the clock, minus the hour that is skipped.
    expect(result - at(2026, 3, 28, 12)).toBe(20 * 3_600_000)
  })

  it('keeps the wall clock across the autumn change (Amsterdam, 25 October 2026)', () => {
    vi.stubEnv('TZ', 'Europe/Amsterdam')
    const result = parseWhen('tomorrow 9am', at(2026, 10, 24, 12)) as number
    expect(result).toBe(at(2026, 10, 25, 9))
    expect(result - at(2026, 10, 24, 12)).toBe(22 * 3_600_000)
  })

  it('a time that does not exist lands after the gap, not before now', () => {
    vi.stubEnv('TZ', 'Europe/Amsterdam')
    const now = at(2026, 3, 28, 12)
    const result = parseWhen('tomorrow 02:30', now) as number
    expect(result).toBeGreaterThan(now)
    expect(new Date(result).getHours()).toBe(3)
  })

  it('relative times are real durations, also over a change', () => {
    vi.stubEnv('TZ', 'Europe/Amsterdam')
    const now = at(2026, 3, 29, 0, 30)
    expect(parseWhen('in 3 hours', now)).toBe(now + 3 * 3_600_000)
  })

  it('next week lands on Monday 09:00 after the change', () => {
    vi.stubEnv('TZ', 'Europe/Amsterdam')
    expect(parseWhen('week', at(2026, 3, 27, 10))).toBe(at(2026, 3, 30, 9))
  })
})
