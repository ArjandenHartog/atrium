import { app } from 'electron'
import nl from '../renderer/src/locales/nl.json'

/** The few texts the main process shows itself: the tray, the Mac menu and native dialogs. */
let dutch: boolean | null = null
const listeners: (() => void)[] = []

/** The window says which language it shows; until then it is the one of the computer. */
export function setLanguage(language: 'en' | 'nl'): void {
  const next = language === 'nl'
  const before = isDutch()
  dutch = next
  if (before !== next) for (const listener of listeners) listener()
}

export const onLanguage = (listener: () => void): void => void listeners.push(listener)

function isDutch(): boolean {
  dutch ??= /^nl\b/i.test(app.getLocale())
  return dutch
}

export const locale = (): string | undefined => (isDutch() ? 'nl' : undefined)

/** Errors are not translated here: the window does that where it shows them. */
export function mt(text: string, ...args: string[]): string {
  const found = isDutch() ? ((nl as Record<string, string>)[text] ?? text) : text
  return found.replace(/\{(\d)\}/g, (_, n: string) => args[Number(n)] ?? '')
}
