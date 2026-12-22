import { describe, expect, it } from 'vitest'
import { mediaTokenFor } from './mediaToken'

describe('mediaTokenFor', () => {
  it('matches the core (same vector as core/internal/api/mediatoken_test.go)', () => {
    expect(mediaTokenFor('0123456789abcdef-test-token')).toBe(
      '4d217c25b07fda1df417c6b2209e96b6897094ba4ceb9bfe550a0c4bef79db84',
    )
  })
  it('is not the token itself and differs per token', () => {
    expect(mediaTokenFor('a'.repeat(32))).not.toContain('a'.repeat(8))
    expect(mediaTokenFor('a'.repeat(32))).not.toBe(mediaTokenFor('b'.repeat(32)))
  })
})
