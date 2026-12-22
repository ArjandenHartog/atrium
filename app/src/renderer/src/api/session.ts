import type { AtriumClient } from './client'

let current: AtriumClient | null = null

/** The active client. Replaced when the core restarts on a new port. */
export function setClient(client: AtriumClient): void {
  current = client
}

export function getClient(): AtriumClient {
  if (!current) throw new Error('Not connected to the Atrium core yet')
  return current
}
