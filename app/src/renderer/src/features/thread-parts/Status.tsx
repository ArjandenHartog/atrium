import { Check, CheckCheck, CircleAlert, Clock } from 'lucide-react'
import { useEffect, useState } from 'react'
import type { Message, Receipt } from '@/api/types'
import { Avatar } from '@/components/Avatar'
import { formatClock } from '@/lib/time'
import { useStore } from '@/store'

const MAX_SEEN = 5

/** Small faces under a message in a group: who has read up to here. */
export function SeenBy({ people }: { people: Receipt[] }) {
  if (people.length === 0) return null
  const names = people.map((p) => p.name)
  const shown = people.slice(0, MAX_SEEN)
  return (
    <div className="seen" role="img" aria-label={`Seen by ${names.join(', ')}`}>
      {shown.map((p) => (
        <span key={p.person_id} title={p.name}>
          <Avatar name={p.name} seed={p.person_id} url={p.avatar_url} size={16} />
        </span>
      ))}
      {people.length > MAX_SEEN && <span className="seen-more">+{people.length - MAX_SEEN}</span>}
    </div>
  )
}

function useSecondsLeft(until: number | undefined): number {
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    if (until === undefined) return
    const timer = setInterval(() => setNow(Date.now()), 250)
    return () => clearInterval(timer)
  }, [until])
  return until === undefined ? 0 : Math.max(0, Math.ceil((until - now) / 1000))
}

/** "Sending in 3 s. Undo", for a message that is still being held back. */
export function HeldLine({ message }: { message: Message }) {
  const txn = message.client_txn_id ?? ''
  const until = useStore((s) => s.held[txn])
  const left = useSecondsLeft(until)
  if (until === undefined) return null
  return (
    <span className="msg-meta held">
      <Clock size={12} aria-hidden="true" />
      Sending in {left} s
      <button type="button" className="link-btn" onClick={() => useStore.getState().undoSend(txn)}>
        Undo
      </button>
    </span>
  )
}

const LABEL = { pending: 'Sending', sent: 'Sent', delivered: 'Delivered', read: 'Read' } as const

/** The small line under the last message of a group: time, and for your own message its state. */
export function MetaLine({
  message,
  withState,
  seenBy,
  showTime = true,
}: {
  message: Message
  withState: boolean
  seenBy?: Receipt[]
  showTime?: boolean
}) {
  const time = formatClock(message.timestamp)
  if (message.status === 'pending') {
    return message.client_txn_id ? <HeldOr message={message} /> : null
  }
  if (message.status === 'failed') return null
  const state = withState && message.sender.is_me ? message.status : null
  const group = seenBy && seenBy.length > 0
  return (
    <span className="msg-meta">
      {showTime && time}
      {state && !group && (
        <span className={`state ${state}`}>
          {state === 'sent' ? (
            <Check size={12} aria-hidden="true" />
          ) : (
            <CheckCheck size={12} aria-hidden="true" />
          )}
          {LABEL[state]}
        </span>
      )}
      {group && <SeenBy people={seenBy} />}
    </span>
  )
}

function HeldOr({ message }: { message: Message }) {
  const held = useStore((s) => s.held[message.client_txn_id ?? ''] !== undefined)
  if (held) return <HeldLine message={message} />
  return (
    <span className="msg-meta">
      <span className="state pending">Sending…</span>
    </span>
  )
}

export function FailedLine({ message }: { message: Message }) {
  return (
    <span className="msg-failed" role="alert">
      <CircleAlert size={13} aria-hidden="true" />
      <span>Not sent{message.error ? `: ${message.error}` : ''}</span>
      {message.client_txn_id && (
        <button
          type="button"
          className="link-btn"
          onClick={() => void useStore.getState().retrySend(message)}
        >
          Try again
        </button>
      )}
    </span>
  )
}
