import { applyAppearance, onClockChange } from '@/lib/appearance'
import { refreshNow } from '@/hooks/useNow'
import { useStore } from '@/store'

/**
 * Keeps the look on <html> in step with the settings: every change (from the settings page,
 * the command bar, another window or an undo) is applied the moment it is stored, as attributes
 * and variables. Nothing rerenders because of it.
 */
export function startAppearance(): void {
  applyAppearance(useStore.getState().prefs)
  let last = useStore.getState().prefs
  useStore.subscribe((state) => {
    if (state.prefs === last) return
    last = state.prefs
    applyAppearance(state.prefs)
  })
  // Times are text, so a new clock format needs them drawn again.
  onClockChange(refreshNow)
}
