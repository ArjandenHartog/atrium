import { describe, expect, it } from 'vitest'
import { fitBounds, nextRequest, parseBounds } from './bounds'

const screen = { x: 0, y: 0, width: 1920, height: 1040 }

describe('parseBounds', () => {
  it('accepts sane values and rejects the rest', () => {
    expect(parseBounds({ x: 10, y: 20, width: 800, height: 600 })).toMatchObject({
      x: 10,
      width: 800,
    })
    expect(parseBounds({ width: 800.4, height: 600 })).toEqual({
      width: 800,
      height: 600,
      maximized: false,
    })
    for (const bad of [
      null,
      1,
      {},
      { width: 10, height: 10 },
      { width: NaN, height: 500 },
      { width: '800', height: 600 },
    ]) {
      expect(parseBounds(bad)).toBeNull()
    }
  })
})

describe('fitBounds', () => {
  it('keeps a window that is on a screen', () => {
    const saved = { x: 100, y: 100, width: 1000, height: 700 }
    expect(fitBounds(saved, [screen], screen)).toEqual(saved)
  })
  it('keeps a window on a second screen when it is still connected', () => {
    const second = { x: 1920, y: 0, width: 1920, height: 1040 }
    const saved = { x: 2200, y: 50, width: 1000, height: 700 }
    expect(fitBounds(saved, [screen, second], screen)).toEqual(saved)
  })
  it('drops the position when the screen is gone', () => {
    const fitted = fitBounds({ x: 2200, y: 50, width: 1000, height: 700 }, [screen], screen)
    expect(fitted.x).toBeUndefined()
    expect(fitted.y).toBeUndefined()
    expect(fitted).toMatchObject({ width: 1000, height: 700 })
  })
  it('drops the position when only a sliver shows', () => {
    expect(
      fitBounds({ x: 1900, y: 0, width: 1000, height: 700 }, [screen], screen).x,
    ).toBeUndefined()
    expect(
      fitBounds({ x: 0, y: -690, width: 1000, height: 700 }, [screen], screen).y,
    ).toBeUndefined()
  })
  it('shrinks a window that is bigger than the screen', () => {
    const fitted = fitBounds({ x: 5000, y: 5000, width: 4000, height: 3000 }, [screen], screen)
    expect(fitted).toMatchObject({ width: 1920, height: 1040 })
  })
})

describe('nextRequest', () => {
  it('asks for the difference and stops when the size matches', () => {
    const wanted = { width: 1111, height: 777 }
    expect(nextRequest(wanted, { width: 1111, height: 777 }, wanted)).toBeNull()
    expect(nextRequest(wanted, { width: 1117, height: 782 }, wanted)).toEqual({
      width: 1105,
      height: 772,
    })
  })
})
