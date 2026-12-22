import type { Chat, Message } from '@/api/types'
import {
  buildConversations,
  filterConversations,
  type Conversation,
  type InboxFilter,
} from '@/lib/merge'
import type { AppState } from './types'

export function allConversations(state: AppState, now: number): Conversation[] {
  return buildConversations(Object.values(state.chats), state.contacts, now)
}

let direct: { chats: AppState['chats']; byContact: Map<string, Chat[]> } | undefined

/** Direct chats per contact, made once for each version of the chat list. */
function directChats(chats: AppState['chats']): Map<string, Chat[]> {
  if (direct?.chats === chats) return direct.byContact
  const byContact = new Map<string, Chat[]>()
  for (const id in chats) {
    const chat = chats[id] as Chat
    if (chat.kind !== 'dm' || !chat.contact_id) continue
    const list = byContact.get(chat.contact_id)
    if (list) list.push(chat)
    else byContact.set(chat.contact_id, [chat])
  }
  direct = { chats, byContact }
  return byContact
}

/** The same object as in the inbox list, and the same one again until something in it changes. */
export function conversationByKey(
  state: Pick<AppState, 'chats' | 'contacts'>,
  key: string,
  now: number,
): Conversation | null {
  const single = state.chats[key.slice(5)]
  const members = key.startsWith('c:')
    ? (directChats(state.chats).get(key.slice(2)) ?? [])
    : single
      ? [single]
      : []
  if (members.length === 0) return null
  return buildConversations(members, state.contacts, now)[0] ?? null
}

export function inboxFilter(
  state: Pick<AppState, 'tab' | 'networkFilter' | 'labelFilter' | 'labels' | 'drafts'>,
  now: number,
): InboxFilter {
  return {
    tab: state.tab,
    network: state.networkFilter,
    label: state.labelFilter,
    labels: state.labels,
    drafts: state.drafts,
    now,
  }
}

export function visibleConversations(state: AppState, now: number): Conversation[] {
  return filterConversations(allConversations(state, now), inboxFilter(state, now))
}

export function conversationKeyOfChat(state: AppState, chatId: string): string | null {
  const chat = state.chats[chatId]
  if (!chat) return null
  return chat.kind === 'dm' && chat.contact_id ? `c:${chat.contact_id}` : `chat:${chat.id}`
}

/** Messages of several chats merged into one oldest-first timeline. */
export function mergeTimeline(lists: Array<Message[] | undefined>): Message[] {
  const merged = lists.flatMap((list) => list ?? [])
  return merged.length > 1
    ? merged.sort((a, b) => a.timestamp - b.timestamp || a.id.localeCompare(b.id))
    : merged
}
