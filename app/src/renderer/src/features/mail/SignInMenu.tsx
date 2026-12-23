import { KeyRound } from 'lucide-react'
import { useRef, useState } from 'react'
import type { Mailbox } from '@/api/mail'
import type { SignInOption } from '../../../../shared/ipc'
import { useDismiss } from '@/hooks/useDismiss'
import { bridgeError } from '@/lib/ai'
import { displayName } from '@/lib/files'
import { td } from '@/lib/i18n'
import { useStore } from '@/store'

type View = { type: 'busy'; text: string } | { type: 'pick'; options: SignInOption[] } | null

/**
 * Signs in on the page of a web mailbox with a login of 1Password. What it is doing shows next to
 * the button, not in a menu: the 1Password app asks for permission in a window of its own, and a
 * menu would close when this one loses the focus. Only a choice between logins is a menu.
 */
export function SignInMenu({ box }: { box: Mailbox }) {
  const [view, setView] = useState<View>(null)
  const root = useRef<HTMLSpanElement>(null)
  const running = useRef(false)
  const bridge = window.atrium
  useDismiss(root, view?.type === 'pick', () => setView(null))
  if (!bridge?.mailWebLogins) return null

  const fail = (e: unknown): void => {
    setView(null)
    useStore
      .getState()
      .showToast(bridgeError(e, 'That did not work. Try again.'), { tone: 'error' })
  }

  const signIn = async (ref: string): Promise<void> => {
    setView({ type: 'busy', text: 'Signing in…' })
    try {
      const result = await bridge.mailWebSignIn(box.id, ref)
      setView(null)
      const { showToast } = useStore.getState()
      if (result === 'done') showToast('Signed in')
      else if (result === 'partly') showToast('Go on in the page')
      else showToast('The page did not accept it', { tone: 'error' })
    } catch (e) {
      fail(e)
    }
  }

  const start = async (): Promise<void> => {
    if (running.current) return
    running.current = true
    setView({ type: 'busy', text: 'Looking in 1Password…' })
    try {
      const found = await bridge.mailWebLogins(box.id, box.email)
      if (found.auto) await signIn(found.auto)
      else if (found.options.length === 0) {
        setView(null)
        useStore
          .getState()
          .showToast('There is no login for this page in 1Password.', { tone: 'error' })
      } else setView({ type: 'pick', options: found.options })
    } catch (e) {
      fail(e)
    } finally {
      running.current = false
    }
  }

  const busy = view?.type === 'busy'
  return (
    <span className="signin" ref={root}>
      {view?.type === 'busy' && (
        <span className="signin-state" role="status">
          {td(view.text)}
        </span>
      )}
      <button
        className="icon-btn"
        aria-label="Sign in with 1Password"
        title="Sign in with 1Password"
        aria-haspopup="menu"
        aria-expanded={view?.type === 'pick'}
        disabled={busy}
        onClick={() => void start()}
      >
        {busy ? <span className="spinner" aria-hidden="true" /> : <KeyRound size={16} />}
      </button>
      {view?.type === 'pick' && (
        <div className="menu bottom end signin-menu" role="menu" aria-label="Logins in 1Password">
          {view.options.map((o) => (
            <button
              key={o.ref}
              role="menuitem"
              className="menu-item"
              onClick={() => void signIn(o.ref)}
            >
              <KeyRound size={15} aria-hidden="true" />
              <span className="truncate">
                <bdi>{displayName(o.title)}</bdi>
                {o.username && <small> {displayName(o.username)}</small>}
              </span>
            </button>
          ))}
        </div>
      )}
    </span>
  )
}
