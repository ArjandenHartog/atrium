import { describe, expect, it } from 'vitest'
import { backupName, passwordProblem } from './backup'

describe('passwordProblem', () => {
  it.each([undefined, null, 5, '', 'too short'])('refuses %j', (value) => {
    expect(passwordProblem(value)).toMatch(/at least 10/)
  })
  it('counts characters, not code units', () => {
    expect(passwordProblem('🔑'.repeat(9))).toMatch(/at least 10/)
    expect(passwordProblem('🔑'.repeat(10))).toBeNull()
  })
  it('accepts a normal one and refuses an absurd one', () => {
    expect(passwordProblem('correct horse')).toBeNull()
    expect(passwordProblem('x'.repeat(1001))).toMatch(/too long/)
  })
})

it('names a backup after the local date', () => {
  expect(backupName(new Date(2026, 2, 9, 23, 59))).toBe('Atrium 2026-03-09.atrium-backup')
})
