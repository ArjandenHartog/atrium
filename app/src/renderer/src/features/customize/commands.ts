import { ACCENTS } from '@/lib/palette'
import { useStore } from '@/store'
import { chooseAccent, chooseTheme, resetLook, updatePrefs, THEME_CHOICES } from './actions'

/** Same shape as Command in features/commands.ts, so the command bar can list these as they are. */
export interface AppearanceCommand {
  id: string
  label: string
  shortcut?: string
  keywords?: string
  run: () => void
}

const THEME_WORDS: Record<string, string> = {
  system: 'automatic follow computer os',
  light: 'day white bright',
  warm: 'light paper sepia cream',
  dark: 'night',
  dim: 'dark softer grey gray',
  black: 'dark oled true black',
}

const themes: AppearanceCommand[] = THEME_CHOICES.map(({ id, label }) => ({
  id: `theme-${id}`,
  label: id === 'system' ? 'Theme: follow the system' : `Theme: ${label}`,
  keywords: `appearance colour color mode ${THEME_WORDS[id] ?? ''}`,
  run: () => chooseTheme(id),
}))

const accents: AppearanceCommand[] = ACCENTS.map(({ id, label }) => ({
  id: `accent-${id}`,
  label: `Accent: ${label}`,
  keywords: 'appearance colour color highlight',
  run: () => chooseAccent(id),
}))

/** Theme and accent switching, density, message style and reset, for the command bar. */
export const appearanceCommands: AppearanceCommand[] = [
  ...themes,
  ...accents,
  {
    id: 'accent-custom',
    label: 'Accent: pick your own colour',
    keywords: 'appearance colour color custom hex',
    run: () => useStore.getState().openSettings('appearance'),
  },
  {
    id: 'density-compact',
    label: 'Density: compact',
    keywords: 'appearance tight small spacing rows',
    run: () => updatePrefs({ compact: true }),
  },
  {
    id: 'density-comfortable',
    label: 'Density: comfortable',
    keywords: 'appearance roomy spacing rows',
    run: () => updatePrefs({ compact: false }),
  },
  {
    id: 'messages-bubbles',
    label: 'Messages: show as bubbles',
    keywords: 'appearance style chat',
    run: () => updatePrefs({ messageStyle: 'bubbles' }),
  },
  {
    id: 'messages-flat',
    label: 'Messages: show as plain lines',
    keywords: 'appearance style chat flat no bubbles',
    run: () => updatePrefs({ messageStyle: 'flat' }),
  },
  {
    id: 'appearance-reset',
    label: 'Appearance: reset to default',
    keywords: 'theme accent density restore undo look',
    run: resetLook,
  },
]
