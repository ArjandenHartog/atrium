import { ChevronRight, CircleAlert, Smartphone } from 'lucide-react'
import { useEffect, useRef, useState, type ReactNode } from 'react'
import { getClient } from '@/api/session'
import type { SyncPairStatus } from '@/api/types'
import { useStore } from '@/store'
import { Group, Row } from '../settings-parts/kit'
import {
  loadStartOver,
  passwordProblem,
  saveStartOver,
  syncError,
  useServerAddress,
  type StartOverNote,
  MIN_PASSWORD,
} from './forms'
import { SERVER_EXPLANATION, platformLabel } from './server'
import { refreshSyncStatus } from './syncState'

type Mode = 'create' | 'signin' | 'approve' | 'forgot'

const MODES: { value: Mode; label: string }[] = [
  { value: 'create', label: 'Create account' },
  { value: 'signin', label: 'Sign in' },
]

export const WHAT_IT_IS =
  'An Atrium account is optional. It keeps your settings, labels, merged contacts and similar in step on your computers, end-to-end encrypted: the server cannot read them. It is not an account on Signal, WhatsApp or any other network.'

interface Props {
  onRecoveryKey: (key: string, intro: string) => void
  /** Start on this tab, for the card on the first-run screen. */
  initial?: Mode
}

export function SignedOut({ onRecoveryKey, initial = 'create' }: Props) {
  const [mode, setMode] = useState<Mode>(initial)
  const tab = mode === 'create' ? 'create' : 'signin'
  return (
    <>
      <p className="sync-lede">{WHAT_IT_IS}</p>
      <div className="segmented sync-tabs" role="group" aria-label="Account">
        {MODES.map((m) => (
          <button
            key={m.value}
            type="button"
            aria-pressed={tab === m.value}
            onClick={() => setMode(m.value)}
          >
            {m.label}
          </button>
        ))}
      </div>
      {mode === 'create' && <CreateForm onRecoveryKey={onRecoveryKey} />}
      {mode === 'signin' && <SignInForm onMode={setMode} />}
      {mode === 'approve' && <ApproveForm onBack={() => setMode('signin')} />}
      {mode === 'forgot' && (
        <ForgotPassword onBack={() => setMode('signin')} onRecoveryKey={onRecoveryKey} />
      )}
      <Group title="Not synced">
        <Row
          title="Your network accounts"
          hint="Signing in to a network (Signal, WhatsApp and so on) stays on each computer. After you sign in here, Atrium lists the networks you use and connects them on this computer with one click each. Message history comes from the networks, per computer."
        />
      </Group>
    </>
  )
}

/** A form field with its label, hint and error. */
function Field({
  label,
  hint,
  children,
}: {
  label: string
  hint?: ReactNode
  children: ReactNode
}) {
  return (
    <label className="sync-field">
      <span>{label}</span>
      {children}
      {hint && <small>{hint}</small>}
    </label>
  )
}

function Advanced({ server, onChange }: { server: string; onChange: (v: string) => void }) {
  // Open from the start when there is no address yet; after that the person decides.
  const [open, setOpen] = useState(!server)
  return (
    <details
      className="sync-advanced"
      open={open}
      onToggle={(e) => setOpen((e.currentTarget as HTMLDetailsElement).open)}
    >
      <summary>
        <ChevronRight size={14} aria-hidden="true" /> Advanced
      </summary>
      <Field label="Sync server address" hint={SERVER_EXPLANATION}>
        <input
          className="input"
          value={server}
          onChange={(e) => onChange(e.target.value.trim())}
          placeholder="https://sync.example.org"
          spellCheck={false}
          autoComplete="off"
          inputMode="url"
        />
      </Field>
    </details>
  )
}

function Problem({ text }: { text: string }) {
  return (
    <p className="sproblem" role="alert">
      <CircleAlert size={14} aria-hidden="true" /> {text}
    </p>
  )
}

function useSubmit() {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const run = async (action: () => Promise<void>): Promise<void> => {
    if (busy) return
    setBusy(true)
    setError(null)
    try {
      await action()
    } catch (e) {
      setError(syncError(e))
    } finally {
      setBusy(false)
    }
  }
  return { busy, error, setError, run }
}

function CreateForm({ onRecoveryKey }: { onRecoveryKey: Props['onRecoveryKey'] }) {
  const [server, setServer] = useServerAddress()
  const [user, setUser] = useState('')
  const [password, setPassword] = useState('')
  const [again, setAgain] = useState('')
  const [invite, setInvite] = useState('')
  const { busy, error, setError, run } = useSubmit()

  const submit = (e: React.FormEvent): void => {
    e.preventDefault()
    if (!server) return setError('Enter the address of a sync server under Advanced.')
    if (!user.trim()) return setError('Choose an account name.')
    const problem = passwordProblem(password, again)
    if (problem) return setError(problem)
    void run(async () => {
      const { recovery_key } = await getClient().syncSignUp({
        server,
        user: user.trim(),
        password,
        invite: invite.trim() || undefined,
      })
      await refreshSyncStatus()
      onRecoveryKey(recovery_key, 'Your account is ready. One more step.')
    })
  }

  return (
    <form className="sync-form" onSubmit={submit} noValidate>
      <Field label="Account name" hint="Not an email address. The server can see this name.">
        <input
          className="input"
          value={user}
          onChange={(e) => setUser(e.target.value)}
          autoComplete="username"
          spellCheck={false}
        />
      </Field>
      <Field
        label="Password"
        hint={`At least ${MIN_PASSWORD} characters. Nobody can reset it for you; the recovery key is your backup.`}
      >
        <input
          className="input"
          type="password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          autoComplete="new-password"
        />
      </Field>
      <Field label="Password again">
        <input
          className="input"
          type="password"
          value={again}
          onChange={(e) => setAgain(e.target.value)}
          autoComplete="new-password"
        />
      </Field>
      <Field label="Invite code" hint="Only if the server asks for one.">
        <input
          className="input"
          value={invite}
          onChange={(e) => setInvite(e.target.value)}
          autoComplete="off"
          spellCheck={false}
        />
      </Field>
      <Advanced server={server} onChange={setServer} />
      {error && <Problem text={error} />}
      <button className="btn primary" type="submit" disabled={busy}>
        {busy ? 'Creating…' : 'Create account'}
      </button>
    </form>
  )
}

function SignInForm({ onMode }: { onMode: (mode: Mode) => void }) {
  const [server, setServer] = useServerAddress()
  const [user, setUser] = useState('')
  const [password, setPassword] = useState('')
  const { busy, error, setError, run } = useSubmit()

  const submit = (e: React.FormEvent): void => {
    e.preventDefault()
    if (!server) return setError('Enter the address of a sync server under Advanced.')
    if (!user.trim() || !password) return setError('Enter your account name and password.')
    void run(async () => {
      await getClient().syncSignIn({ server, user: user.trim(), password })
      await refreshSyncStatus()
      useStore.getState().showToast('Signed in. Your settings are on their way.')
    })
  }

  return (
    <form className="sync-form" onSubmit={submit} noValidate>
      <Field label="Account name">
        <input
          className="input"
          value={user}
          onChange={(e) => setUser(e.target.value)}
          autoComplete="username"
          spellCheck={false}
        />
      </Field>
      <Field label="Password">
        <input
          className="input"
          type="password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          autoComplete="current-password"
        />
      </Field>
      <Advanced server={server} onChange={setServer} />
      {error && <Problem text={error} />}
      <div className="sync-actions">
        <button className="btn primary" type="submit" disabled={busy}>
          {busy ? 'Signing in…' : 'Sign in'}
        </button>
        <button className="btn" type="button" onClick={() => onMode('approve')}>
          <Smartphone size={14} aria-hidden="true" /> Approve on another computer
        </button>
        <button className="btn quiet" type="button" onClick={() => onMode('forgot')}>
          Forgot password
        </button>
      </div>
    </form>
  )
}

/** The new computer: asks the account's other computers to approve it, with a code to compare. */
function ApproveForm({ onBack }: { onBack: () => void }) {
  const [server, setServer] = useServerAddress()
  const [user, setUser] = useState('')
  const [state, setState] = useState<SyncPairStatus | null>(null)
  const { busy, error, setError, run } = useSubmit()
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined)

  useEffect(() => () => clearTimeout(timer.current), [])

  const poll = (): void => {
    timer.current = setTimeout(() => {
      getClient()
        .syncPairStatus()
        .then(async (s) => {
          setState(s)
          if (s.state === 'approved') {
            await refreshSyncStatus()
            useStore.getState().showToast('Approved. Your settings are on their way.')
          } else if (s.state !== 'denied') poll()
        })
        .catch((e: unknown) => {
          setError(syncError(e))
          setState(null)
        })
    }, 1500)
  }

  const start = (e: React.FormEvent): void => {
    e.preventDefault()
    if (!server) return setError('Enter the address of a sync server under Advanced.')
    if (!user.trim()) return setError('Enter your account name.')
    void run(async () => {
      await getClient().syncPairStart({ server, user: user.trim(), label: platformLabel() })
      setState({ state: 'waiting' })
      poll()
    })
  }

  if (state && state.state !== 'denied') {
    return (
      <div className="sync-form" aria-live="polite">
        {state.state === 'waiting' && (
          <>
            <p className="sync-step">
              <b>Open Atrium on a computer where you are signed in.</b> A request appears under
              Settings, Account and sync. It stays open for 10 minutes.
            </p>
            <span className="spinner" role="status" aria-label="Waiting for approval" />
          </>
        )}
        {state.state === 'compare' && (
          <>
            <p className="sync-step">
              <b>Type this code on your other computer.</b> It appears there under Settings, Account
              and sync. If it asks for a code you did not start, press Deny there.
            </p>
            <div className="sync-code" aria-label="Comparison code">
              {state.code}
            </div>
          </>
        )}
        {state.state === 'approved' && <p className="sync-step">Approved. Signing in…</p>}
        <button
          className="btn"
          type="button"
          onClick={() => {
            clearTimeout(timer.current)
            setState(null)
          }}
        >
          Cancel
        </button>
      </div>
    )
  }

  return (
    <form className="sync-form" onSubmit={start} noValidate>
      <p className="sync-step">
        Skip the password: ask a computer where you are already signed in to let this one in. You
        compare a short code on both screens.
      </p>
      {state?.state === 'denied' && (
        <Problem text="The request was declined or ran out. You can ask again." />
      )}
      <Field label="Account name">
        <input
          className="input"
          value={user}
          onChange={(e) => setUser(e.target.value)}
          autoComplete="username"
          spellCheck={false}
        />
      </Field>
      <Advanced server={server} onChange={setServer} />
      {error && <Problem text={error} />}
      <div className="sync-actions">
        <button className="btn primary" type="submit" disabled={busy}>
          Ask the other computer
        </button>
        <button className="btn quiet" type="button" onClick={onBack}>
          Back
        </button>
      </div>
    </form>
  )
}

function ForgotPassword({
  onBack,
  onRecoveryKey,
}: {
  onBack: () => void
  onRecoveryKey: Props['onRecoveryKey']
}) {
  const [server, setServer] = useServerAddress()
  const [user, setUser] = useState('')
  const [key, setKey] = useState('')
  const [password, setPassword] = useState('')
  const [again, setAgain] = useState('')
  const { busy, error, setError, run } = useSubmit()
  const [over, setOver] = useState<StartOverNote | null>(loadStartOver)
  const [confirming, setConfirming] = useState(false)
  const [done, setDone] = useState(false)

  const recover = (e: React.FormEvent): void => {
    e.preventDefault()
    if (!server) return setError('Enter the address of a sync server under Advanced.')
    if (!user.trim() || !key.trim()) return setError('Enter your account name and recovery key.')
    const problem = passwordProblem(password, again)
    if (problem) return setError(problem)
    void run(async () => {
      const { recovery_key } = await getClient().syncRecover({
        server,
        user: user.trim(),
        password,
        recovery_key: key,
      })
      await refreshSyncStatus()
      onRecoveryKey(
        recovery_key,
        'Your password is changed. The key you just used no longer works, so here is a new one.',
      )
    })
  }

  const request = (): void => {
    if (!server || !user.trim())
      return setError('Enter the server address and your account name first.')
    void run(async () => {
      const { wait_ms } = await getClient().syncStartOver({ server, user: user.trim() })
      const note = { server, user: user.trim(), after: Date.now() + wait_ms }
      saveStartOver(note)
      setOver(note)
      setConfirming(false)
    })
  }

  const finish = (): void => {
    if (!over) return
    void run(async () => {
      await getClient().syncConfirmStartOver({ server: over.server, user: over.user })
      saveStartOver(null)
      setOver(null)
      setDone(true)
    })
  }

  const now = Date.now()
  return (
    <div className="sync-form">
      <h3 className="sync-h">If you have your recovery key</h3>
      <form className="sync-form" onSubmit={recover} noValidate>
        <Field label="Account name">
          <input
            className="input"
            value={user}
            onChange={(e) => setUser(e.target.value)}
            spellCheck={false}
          />
        </Field>
        <Field label="Recovery key" hint="Upper or lower case, with or without dashes.">
          <textarea
            className="input sync-mono"
            rows={2}
            value={key}
            onChange={(e) => setKey(e.target.value)}
            spellCheck={false}
            autoComplete="off"
          />
        </Field>
        <Field label="New password">
          <input
            className="input"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            autoComplete="new-password"
          />
        </Field>
        <Field label="New password again">
          <input
            className="input"
            type="password"
            value={again}
            onChange={(e) => setAgain(e.target.value)}
            autoComplete="new-password"
          />
        </Field>
        <Advanced server={server} onChange={setServer} />
        <button className="btn primary" type="submit" disabled={busy}>
          Set new password
        </button>
      </form>

      <h3 className="sync-h">If another computer is still signed in</h3>
      <p className="sync-step">
        Open Atrium there, go to Settings, Account and sync and choose Change password. It does not
        ask for the old password.
      </p>

      <h3 className="sync-h">If you have neither</h3>
      <p className="sync-step">
        Start over removes your encrypted sync data from the server, so you can make the account
        again. Nobody can read that data without your password or recovery key, so it cannot be
        recovered. Your network accounts and the messages on any computer that still works are not
        touched.
      </p>
      {done && (
        <p className="sync-step">
          <b>Done.</b> The server data is gone. You can now create the account again with the same
          name.
        </p>
      )}
      {over && !done && (
        <p className="sync-step">
          {over.after > now ? (
            <>
              A start over is waiting. It can be finished after{' '}
              <b>{new Date(over.after).toLocaleString()}</b>. If you sign in or a signed-in computer
              comes online before then, it is cancelled.
            </>
          ) : (
            <>The waiting time is over. Finish the start over to clear the server data.</>
          )}
        </p>
      )}
      {error && <Problem text={error} />}
      <div className="sync-actions">
        {over && !done ? (
          <button
            className="btn danger"
            type="button"
            disabled={busy || over.after > now}
            onClick={finish}
          >
            Finish start over
          </button>
        ) : confirming ? (
          <>
            <button className="btn danger" type="button" disabled={busy} onClick={request}>
              Yes, request a start over
            </button>
            <button className="btn" type="button" onClick={() => setConfirming(false)}>
              Cancel
            </button>
          </>
        ) : (
          <button className="btn" type="button" onClick={() => setConfirming(true)}>
            Start over…
          </button>
        )}
        <button className="btn quiet" type="button" onClick={onBack}>
          Back
        </button>
      </div>
      {confirming && (
        <p className="sync-warn">
          After you request it there is a waiting time (30 days, unless the server owner set
          another) that protects the account from someone else doing this. The start over is
          cancelled when you or any signed-in computer signs in during that time.
        </p>
      )}
    </div>
  )
}
