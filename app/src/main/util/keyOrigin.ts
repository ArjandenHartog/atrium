/** Binds a stored API key to the origin it was saved for. Pure, no electron imports. */
import { isLoopbackHost, parseAiBase } from './urls'

export const KEY_MOVED =
  'This key was saved for another address. Save the key again for the address you use now.'
export const KEY_NEEDS_HTTPS =
  'A key is only sent over https, or over http to this computer. Use an https:// address.'

/** The origin a key is saved for, or an error when the address cannot hold a key. */
export function originForKey(address: unknown): { origin: string } | { error: string } {
  const parsed = parseAiBase(address)
  if ('error' in parsed) return parsed
  const url = new URL(parsed.base)
  if (url.protocol === 'http:' && !isLoopbackHost(url.hostname)) return { error: KEY_NEEDS_HTTPS }
  return { origin: url.origin }
}

export type KeyDecision = { send: true } | { send: false; error?: string }

/**
 * What to do with the stored key for a request to `base` (already checked by parseAiBase).
 * `bound` is the origin saved next to the key, or null for a key without one.
 */
export function decideKey(hasKey: boolean, bound: string | null, base: string): KeyDecision {
  const url = new URL(base)
  const local = parseAiBase(base)
  const isLocal = !('error' in local) && local.local
  if (url.protocol === 'http:' && !isLoopbackHost(url.hostname)) {
    // Home network over plain http: never a key, and none is needed.
    return isLocal ? { send: false } : { send: false, error: KEY_NEEDS_HTTPS }
  }
  if (!hasKey) {
    return isLocal ? { send: false } : { send: false, error: 'Add your AI key in Settings first.' }
  }
  if (bound !== url.origin) return { send: false, error: KEY_MOVED }
  return { send: true }
}
