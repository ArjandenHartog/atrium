import { describe, expect, it } from 'vitest'
import { numberedName, sanitizeFileName } from './names'

describe('sanitizeFileName', () => {
  it('keeps a normal name', () => {
    expect(sanitizeFileName('holiday photo (2).jpg')).toBe('holiday photo (2).jpg')
  })
  it('never lets a path through', () => {
    for (const evil of [
      '../../etc/passwd',
      '..\\..\\Windows\\win.ini',
      '/abs/path.png',
      'C:\\x\\y.png',
      'a/../b.txt',
    ]) {
      const name = sanitizeFileName(evil)
      expect(name).not.toMatch(/[\\/]/)
      expect(name).not.toMatch(/^\.\./)
    }
    expect(sanitizeFileName('../../etc/passwd')).toBe('passwd')
  })
  it('removes characters Windows refuses and control characters', () => {
    expect(sanitizeFileName('a<b>c:d"e|f?g*h.txt')).toBe('a_b_c_d_e_f_g_h.txt')
    expect(sanitizeFileName('x\u0000y\n.txt')).toBe('x_y_.txt')
  })
  it('avoids reserved names, trailing dots and empty names', () => {
    expect(sanitizeFileName('CON.txt')).toBe('_CON.txt')
    expect(sanitizeFileName('nul')).toBe('_nul')
    expect(sanitizeFileName('name. . ')).toBe('name')
    expect(sanitizeFileName('...')).toBe('file')
    expect(sanitizeFileName('')).toBe('file')
    expect(sanitizeFileName(undefined)).toBe('file')
    expect(sanitizeFileName(null)).toBe('file')
  })
  it('limits the length and keeps the extension', () => {
    const name = sanitizeFileName(`${'a'.repeat(300)}.png`)
    expect(name.length).toBeLessThanOrEqual(120)
    expect(name.endsWith('.png')).toBe(true)
  })
})

describe('sanitizeFileName and bidi', () => {
  it('drops bidirectional controls', () => {
    expect(sanitizeFileName('photo\u202Egpj.exe')).toBe('photogpj.exe')
  })
})

describe('numberedName', () => {
  it('adds a number before the extension', () => {
    expect(numberedName('photo.jpg', 0)).toBe('photo.jpg')
    expect(numberedName('photo.jpg', 2)).toBe('photo (2).jpg')
    expect(numberedName('notes', 1)).toBe('notes (1)')
    expect(numberedName('.env', 1)).toBe('.env (1)')
  })
})
