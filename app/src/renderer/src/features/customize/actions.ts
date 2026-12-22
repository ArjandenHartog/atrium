import type { ThemeMode } from '@shared/ipc'
import { ACCENTS, accentHex } from '@/lib/palette'
import { defaultPrefs, savePrefs, type Prefs } from '@/lib/prefs'
import { useStore } from '@/store'
import { LOOK_KEYS } from './lookCode'

/** One tile in the theme picker. */
export type ThemeChoice = 'system' | 'light' | 'warm' | 'dark' | 'dim' | 'black'

export const THEME_CHOICES: { id: ThemeChoice; label: string }[] = [
  { id: 'system', label: 'System' },
  { id: 'light', label: 'Light' },
  { id: 'warm', label: 'Warm' },
  { id: 'dark', label: 'Dark' },
  { id: 'dim', label: 'Dim' },
  { id: 'black', label: 'Black' },
]

/** Changes several settings at once, in one store update (so the look changes in one frame). */
export function updatePrefs(patch: Partial<Prefs>): void {
  const prefs = { ...useStore.getState().prefs, ...patch }
  useStore.setState({ prefs })
  savePrefs(prefs)
}

export function currentChoice(prefs: Prefs): ThemeChoice {
  if (prefs.theme === 'system') return 'system'
  if (prefs.theme === 'light') return prefs.lightVariant === 'warm' ? 'warm' : 'light'
  return prefs.darkVariant === 'dim' ? 'dim' : prefs.darkVariant === 'black' ? 'black' : 'dark'
}

export function chooseTheme(choice: ThemeChoice): void {
  const patch: Partial<Prefs> =
    choice === 'system'
      ? { theme: 'system' }
      : choice === 'light'
        ? { theme: 'light', lightVariant: 'default' }
        : choice === 'warm'
          ? { theme: 'light', lightVariant: 'warm' }
          : choice === 'dark'
            ? { theme: 'dark', darkVariant: 'default' }
            : { theme: 'dark', darkVariant: choice }
  updatePrefs(patch)
  window.atrium?.setTheme(patch.theme as ThemeMode)
}

export function chooseAccent(accent: string): void {
  if (accentHex(accent)) updatePrefs({ accent })
}

/** Only the settings a look code carries. */
export function lookOfPrefs(prefs: Prefs): Partial<Prefs> {
  const out: Record<string, unknown> = {}
  for (const key of LOOK_KEYS) out[key] = prefs[key]
  return out as Partial<Prefs>
}

export function resetLook(): void {
  const before = lookOfPrefs(useStore.getState().prefs)
  updatePrefs(lookOfPrefs(defaultPrefs))
  window.atrium?.setTheme(defaultPrefs.theme)
  useStore.getState().showToast('Appearance is back to the default.', {
    undo: () => {
      updatePrefs(before)
      window.atrium?.setTheme((before.theme ?? defaultPrefs.theme) as ThemeMode)
    },
  })
}

export const ACCENT_LABEL = (accent: string): string =>
  ACCENTS.find((a) => a.id === accent)?.label ?? 'Custom'
