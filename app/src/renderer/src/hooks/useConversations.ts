import { useMemo } from 'react'
import { buildConversations, filterConversations, type Conversation } from '@/lib/merge'
import { useStore } from '@/store'
import { conversationByKey, inboxFilter } from '@/store/selectors'
import { useNow } from './useNow'

// Rail, Inbox, palette and the open conversation all ask for the same list; with thousands of
// chats every hook instance building its own copy costs tens of milliseconds per change.
let built: { chats: unknown; contacts: unknown; now: number; list: Conversation[] } | undefined

function sharedConversations(
  chats: ReturnType<typeof useStore.getState>['chats'],
  contacts: ReturnType<typeof useStore.getState>['contacts'],
  now: number,
): Conversation[] {
  if (built?.chats === chats && built.contacts === contacts && built.now === now) return built.list
  const list = buildConversations(Object.values(chats), contacts, now)
  built = { chats, contacts, now, list }
  return list
}

export function useAllConversations(): Conversation[] {
  const chats = useStore((s) => s.chats)
  const contacts = useStore((s) => s.contacts)
  const now = useNow()
  return useMemo(() => sharedConversations(chats, contacts, now), [chats, contacts, now])
}

const NO_DRAFTS = {}

export function useVisibleConversations(all: Conversation[]): Conversation[] {
  const tab = useStore((s) => s.tab)
  const networkFilter = useStore((s) => s.networkFilter)
  const labelFilter = useStore((s) => s.labelFilter)
  const labels = useStore((s) => s.labels)
  // Only the drafts tab filters on them; a letter typed in the composer changes nothing here.
  const drafts = useStore((s) => (s.tab === 'drafts' ? s.drafts : NO_DRAFTS))
  const now = useNow()
  return useMemo(
    () =>
      filterConversations(
        all,
        inboxFilter({ tab, networkFilter, labelFilter, labels, drafts }, now),
      ),
    [all, tab, networkFilter, labelFilter, labels, drafts, now],
  )
}

export function useActiveConversation(): Conversation | null {
  // Picked inside the selector, so a message in another chat does not render the open one.
  const now = useNow()
  return useStore((s) => (s.activeKey ? conversationByKey(s, s.activeKey, now) : null))
}
