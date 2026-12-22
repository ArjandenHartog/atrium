import { useSyncExternalStore } from 'react'

/** Below this width the details and side panels become sheets over the conversation. */
export const NARROW_QUERY = '(max-width: 1180px)'

const subscribe = (notify: () => void): (() => void) => {
  const query = window.matchMedia(NARROW_QUERY)
  query.addEventListener('change', notify)
  return () => query.removeEventListener('change', notify)
}

const read = (): boolean => window.matchMedia(NARROW_QUERY).matches

/** True while the window is too narrow to put a panel next to the conversation. */
export function useNarrow(): boolean {
  return useSyncExternalStore(subscribe, read, () => false)
}
