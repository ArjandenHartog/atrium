import { describe, expect, it } from 'vitest'
import { KEY_MOVED, KEY_NEEDS_HTTPS, decideKey, originForKey } from './keyOrigin'

describe('originForKey', () => {
  it('takes the origin of https and loopback addresses', () => {
    expect(originForKey('https://api.example.com/v1')).toEqual({
      origin: 'https://api.example.com',
    })
    expect(originForKey('http://127.0.0.1:11434/v1')).toEqual({ origin: 'http://127.0.0.1:11434' })
    expect(originForKey('http://localhost:8080')).toEqual({ origin: 'http://localhost:8080' })
  })
  it('refuses a key for plain http on the network', () => {
    expect(originForKey('http://192.168.1.5:8080/v1')).toEqual({ error: KEY_NEEDS_HTTPS })
    expect(originForKey('http://example.com/v1')).toHaveProperty('error')
  })
  it('refuses bad addresses', () => {
    expect(originForKey('')).toHaveProperty('error')
    expect(originForKey('ftp://x')).toHaveProperty('error')
  })
})

describe('decideKey', () => {
  const home = 'https://api.example.com/v1'
  it('sends the key to the origin it was saved for', () => {
    expect(decideKey(true, 'https://api.example.com', home)).toEqual({ send: true })
  })
  it('refuses another origin and a key without an origin', () => {
    expect(decideKey(true, 'https://api.example.com', 'https://evil.example.net/v1')).toEqual({
      send: false,
      error: KEY_MOVED,
    })
    expect(decideKey(true, null, home)).toEqual({ send: false, error: KEY_MOVED })
    expect(decideKey(true, 'https://api.example.com', 'https://api.example.com.evil.net')).toEqual({
      send: false,
      error: KEY_MOVED,
    })
  })
  it('does not mix up http and https or ports', () => {
    expect(decideKey(true, 'http://127.0.0.1:1', 'http://127.0.0.1:2/v1')).toEqual({
      send: false,
      error: KEY_MOVED,
    })
    expect(decideKey(true, 'https://localhost:1', 'http://localhost:1')).toEqual({
      send: false,
      error: KEY_MOVED,
    })
  })
  it('sends over http only to loopback', () => {
    expect(decideKey(true, 'http://127.0.0.1:11434', 'http://127.0.0.1:11434/v1')).toEqual({
      send: true,
    })
    expect(decideKey(true, 'http://192.168.1.5:80', 'http://192.168.1.5')).toEqual({ send: false })
  })
  it('needs no key on the local network', () => {
    expect(decideKey(false, null, 'http://192.168.1.5:8080/v1')).toEqual({ send: false })
    expect(decideKey(false, null, 'http://127.0.0.1:11434/v1')).toEqual({ send: false })
  })
  it('asks for a key for remote services', () => {
    expect(decideKey(false, null, home)).toHaveProperty('error')
  })
})
