import { useSyncExternalStore } from 'react'
import { getClient } from '@/api/session'
import type { SyncStatus } from '@/api/types'

/**
 * The state of the account and sync, kept outside React so that the settings page,
 * the bridge and the toast all see the same thing. It follows the core's
 * "sync.status" events and falls back to asking now and then.
 */
let current: SyncStatus | null = null
let unavailable = false
const listeners = new Set<() => void>()

function emit(): void {
  for (const l of listeners) l()
}

export function setSyncStatus(status: SyncStatus): void {
  current = status
  unavailable = false
  emit()
}

export async function refreshSyncStatus(): Promise<SyncStatus | null> {
  try {
    setSyncStatus(await getClient().syncStatus())
  } catch {
    // An older core has no sync; the page then says so and nothing else breaks.
    unavailable = true
    emit()
  }
  return current
}

export const syncStatus = (): SyncStatus | null => current

function subscribe(listener: () => void): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function useSyncStatus(): SyncStatus | null {
  return useSyncExternalStore(subscribe, () => current)
}

export function useSyncUnavailable(): boolean {
  return useSyncExternalStore(subscribe, () => unavailable)
}

export function resetSyncStateForTests(): void {
  current = null
  unavailable = false
}

let wantSignIn = false

/** The first-run card asks for the sign-in tab; the settings page takes it once. */
export function askForSignIn(): void {
  wantSignIn = true
}

export function takeSignInRequest(): boolean {
  const value = wantSignIn
  wantSignIn = false
  return value
}
