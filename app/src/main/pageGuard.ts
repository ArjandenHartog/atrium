import type { BrowserWindow } from 'electron'
import {
  RetryBudget,
  crashNeedsRecovery,
  failurePage,
  loadFailureNeedsRecovery,
} from './util/retryBudget'

const CHECK_AFTER_LOAD_MS = 1200
const RETRY_DELAY_MS = 300
const MAX_RETRIES = 3
const WINDOW_MS = 60_000

/**
 * A window must never stay blank. A page that fails to load, a renderer that crashes and a page
 * that finished loading without drawing anything are each loaded again, at most three times a
 * minute; after that a plain page with a "Try again" link takes over.
 */
export function guardPage(win: BrowserWindow, pageUrl: () => string): void {
  const contents = win.webContents
  const budget = new RetryBudget(MAX_RETRIES, WINDOW_MS)
  let check: NodeJS.Timeout | null = null
  let failing = false

  const alive = (): boolean => !win.isDestroyed() && !contents.isDestroyed()

  let pending: NodeJS.Timeout | null = null
  const recover = (): void => {
    if (!alive() || pending) return
    // Not inside the event itself: loading from within render-process-gone is unsafe.
    pending = setTimeout(() => {
      pending = null
      if (!alive()) return
      if (budget.take()) {
        failing = false
        void win.loadURL(pageUrl()).catch(() => undefined)
        return
      }
      failing = true
      void win.loadURL(failurePage(pageUrl())).catch(() => undefined)
    }, RETRY_DELAY_MS)
  }

  contents.on('did-fail-load', (_event, code, _description, _url, isMainFrame) => {
    if (loadFailureNeedsRecovery(code, isMainFrame)) recover()
  })
  contents.on('render-process-gone', (_event, details) => {
    if (crashNeedsRecovery(details.reason)) recover()
  })
  contents.on('did-start-navigation', (_event, _url, _inPlace, isMainFrame) => {
    if (isMainFrame && check) clearTimeout(check)
  })
  contents.on('did-finish-load', () => {
    failing = contents.getURL().startsWith('data:')
    if (failing) return
    if (check) clearTimeout(check)
    check = setTimeout(() => {
      if (!alive() || contents.isLoading()) return
      void contents
        .executeJavaScript(`document.getElementById('root')?.childElementCount ?? 0`)
        .then((count: unknown) => {
          if (count === 0) recover()
        })
        .catch(() => undefined)
    }, CHECK_AFTER_LOAD_MS)
  })
  win.on('closed', () => {
    if (check) clearTimeout(check)
    if (pending) clearTimeout(pending)
  })
}
