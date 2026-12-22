import type { ThemeMode } from '@shared/ipc'
import { applyAppearance, appliedPrefs, resolveScheme } from './appearance'
import { loadPrefs } from './prefs'

export type ResolvedTheme = 'light' | 'dark'

const query = (): MediaQueryList => window.matchMedia('(prefers-color-scheme: dark)')

export const resolveTheme = (mode: ThemeMode): ResolvedTheme => resolveScheme(mode)

/** Applies a theme choice together with the rest of the look (variant, accent, ...). */
export function applyTheme(mode: ThemeMode): ResolvedTheme {
  applyAppearance({ ...(appliedPrefs() ?? loadPrefs()), theme: mode })
  return resolveTheme(mode)
}

/** Calls `onChange` when the OS theme flips. Returns an unsubscribe function. */
export function watchSystemTheme(onChange: () => void): () => void {
  const mq = query()
  mq.addEventListener('change', onChange)
  return () => mq.removeEventListener('change', onChange)
}
