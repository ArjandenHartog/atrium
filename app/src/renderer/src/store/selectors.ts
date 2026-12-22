import type { Message } from '@/api/types'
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

export function conversationByKey(state: AppState, key: string, now: number): Conversation | null {
  const members = Object.values(state.chats).filter((chat) => {
    return key.startsWith('c:')
      ? chat.kind === 'dm' && chat.contact_id === key.slice(2)
      : chat.id === key.slice(5)
  })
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
