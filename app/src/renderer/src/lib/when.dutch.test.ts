import { describe, expect, it } from 'vitest'
import { parseWhen } from './when'

// A Tuesday.
const now = new Date(2026, 11, 22, 15, 0).getTime()
const at = (month: number, day: number, hour: number, minute = 0, year = 2026): number =>
  new Date(year, month - 1, day, hour, minute).getTime()

describe('parseWhen in Dutch', () => {
  it.each([
    ['morgen', at(12, 23, 9)],
    ['morgen 14:30', at(12, 23, 14, 30)],
    ['morgen om 10 uur', at(12, 23, 10)],
    ['morgenochtend', at(12, 23, 9)],
    ['morgenavond', at(12, 23, 20)],
    ['overmorgen', at(12, 24, 9)],
    ['vanavond', at(12, 22, 20)],
    ['vandaag 18.00 uur', at(12, 22, 18)],
    ['18 uur', at(12, 22, 18)],
    ['half 5', at(12, 23, 4, 30)],
    ['vrijdag 9 uur', at(12, 25, 9)],
    ['vr 14:00', at(12, 25, 14)],
    ['komende maandag', at(12, 28, 9)],
    ['volgende week', at(12, 28, 9)],
    ['dit weekend', at(12, 26, 9)],
    ['over 2 uur', at(12, 22, 17)],
    ['over een uur', at(12, 22, 16)],
    ['over een half uur', at(12, 22, 15, 30)],
    ['over anderhalf uur', at(12, 22, 16, 30)],
    ['over 20 minuten', at(12, 22, 15, 20)],
    ['3 dagen', at(12, 25, 15)],
    ['over 2 weken', at(1, 5, 15, 0, 2027)],
    ['1 maart', at(3, 1, 9, 0, 2027)],
    ['5 mei 12:00', at(5, 5, 12, 0, 2027)],
  ])('%s', (text, expected) => {
    expect(parseWhen(text, now)).toBe(expected)
  })
  it('stays unsure about other words', () => {
    for (const text of ['ooit', 'over', 'half', 'morgen iets'])
      expect(parseWhen(text, now)).toBeNull()
  })
})
