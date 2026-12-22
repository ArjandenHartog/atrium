import { useSyncExternalStore } from 'react'

const TICK_MS = 15_000
let now = Date.now()
let timer: ReturnType<typeof setInterval> | undefined
const listeners = new Set<() => void>()

function subscribe(listener: () => void): () => void {
  listeners.add(listener)
  timer ??= setInterval(() => {
    now = Date.now()
    listeners.forEach((l) => l())
  }, TICK_MS)
  return () => {
    listeners.delete(listener)
    if (listeners.size === 0) {
      clearInterval(timer)
      timer = undefined
    }
  }
}

/** Shared clock for relative times and snoozes; one timer for the whole app. */
export function useNow(): number {
  return useSyncExternalStore(subscribe, () => now)
}

/** Redraws everything that shows a time, for example after the clock format changed. */
export function refreshNow(): void {
  now = Date.now()
  listeners.forEach((l) => l())
}
