import { History } from 'lucide-react'
import { useState } from 'react'
import type { Conversation } from '@/lib/merge'
import { joinNames, networkInfo } from '@/lib/networks'
import { useStore } from '@/store'

/** Above the oldest message that is stored here: get more from the network, or the real start. */
export function HistoryStart({ conversation }: { conversation: Conversation }) {
  const [busy, setBusy] = useState(false)
  const networks = useStore((s) => s.networks)
  const ended = useStore((s) => conversation.chatIds.every((id) => s.historyEnd[id]))
  if (ended) {
    return (
      <div className="separator notice timeline-start">This is the start of the conversation</div>
    )
  }
  const names = joinNames(conversation.networks.map((id) => networkInfo(networks, id).name))
  return (
    <div className="separator notice timeline-start">
      <button
        type="button"
        className="btn"
        disabled={busy}
        onClick={() => {
          setBusy(true)
          void useStore
            .getState()
            .loadHistory(conversation.key)
            .finally(() => setBusy(false))
        }}
      >
        {busy ? (
          <span className="spinner" aria-hidden="true" />
        ) : (
          <History size={14} aria-hidden="true" />
        )}
        {busy ? `Asking ${names}…` : 'Get older messages'}
      </button>
    </div>
  )
}
