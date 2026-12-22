import type { Chat, ChatKind, Contact, Label, MessagePreview, NetworkID } from '@/api/types'
import { isMuted, isSnoozed } from './chats'
import { isLabelQuiet } from './labels'
import type { Draft } from './prefs'

export interface Conversation {
  key: string
  contactId?: string
  title: string
  avatarUrl?: string
  kind: ChatKind
  /** Member chats, most recent activity first. */
  chats: Chat[]
  chatIds: string[]
  /** Distinct networks, most recently active first. */
  networks: NetworkID[]
  unread: number
  mentions: number
  lastMessage?: MessagePreview
  lastActivityAt: number
  archived: boolean
  pinned: boolean
  muted: boolean
  lowPriority: boolean
  /** A stranger who waits for an answer. */
  request: boolean
  blocked: boolean
  labels: string[]
  /** Earliest wake-up time when every live chat is snoozed, otherwise null. */
  snoozedUntil: number | null
}

export type InboxTab =
  | 'all'
  | 'unread'
  | 'later'
  | 'people'
  | 'groups'
  | 'drafts'
  | 'unanswered'
  | 'low'
  | 'requests'
  | 'archived'

export interface InboxFilter {
  tab: InboxTab
  network: NetworkID | null
  label: string | null
  labels: Record<string, Label>
  drafts: Record<string, Draft>
  now: number
}

export function conversationKey(chat: Chat): string {
  return chat.kind === 'dm' && chat.contact_id ? `c:${chat.contact_id}` : `chat:${chat.id}`
}

function build(
  key: string,
  chats: Chat[],
  contact: Contact | undefined,
  now: number,
): Conversation {
  const sorted = [...chats].sort((a, b) => b.last_activity_at - a.last_activity_at)
  const newest = sorted[0] as Chat
  const live = sorted.filter((c) => !c.archived)
  const snoozes = live.filter((c) => isSnoozed(c, now)).map((c) => c.snoozed_until as number)
  const withPreview = sorted.find((c) => c.last_message)
  const merged = sorted.length > 1 && !!contact

  return {
    key,
    contactId: contact?.id ?? newest.contact_id,
    title:
      merged || (contact && newest.kind === 'dm')
        ? (contact?.display_name ?? newest.title)
        : newest.title,
    avatarUrl:
      (contact && newest.kind === 'dm' ? contact.avatar_url : undefined) ?? newest.avatar_url,
    kind: newest.kind,
    chats: sorted,
    chatIds: sorted.map((c) => c.id),
    networks: [...new Set(sorted.map((c) => c.network))],
    unread: sorted.reduce((sum, c) => sum + c.unread_count, 0),
    mentions: sorted.reduce((sum, c) => sum + c.mentions, 0),
    lastMessage: withPreview?.last_message,
    lastActivityAt: newest.last_activity_at,
    archived: sorted.every((c) => c.archived),
    pinned: sorted.some((c) => c.pinned),
    lowPriority: live.length > 0 && live.every((c) => c.low_priority),
    request: sorted.every((c) => c.request),
    blocked: sorted.every((c) => c.blocked),
    labels: [...new Set(sorted.flatMap((c) => c.labels))],
    muted: live.length > 0 && live.every((c) => isMuted(c, now)),
    snoozedUntil: live.length > 0 && snoozes.length === live.length ? Math.min(...snoozes) : null,
  }
}

/** Groups DMs of the same contact into one conversation; everything else stands alone. */
export function buildConversations(
  chats: Iterable<Chat>,
  contacts: Record<string, Contact>,
  now: number,
): Conversation[] {
  const groups = new Map<string, Chat[]>()
  for (const chat of chats) {
    const key = conversationKey(chat)
    const list = groups.get(key)
    if (list) list.push(chat)
    else groups.set(key, [chat])
  }
  const conversations: Conversation[] = []
  for (const [key, members] of groups) {
    const contactId = members[0]?.contact_id
    conversations.push(build(key, members, contactId ? contacts[contactId] : undefined, now))
  }
  return conversations.sort(
    (a, b) => Number(b.pinned) - Number(a.pinned) || b.lastActivityAt - a.lastActivityAt,
  )
}

/** Chats that only show under their own label: hidden there, snoozed or outside active hours. */
function isTuckedAway(c: Conversation, filter: InboxFilter): boolean {
  return c.labels.some((id) => {
    const label = filter.labels[id]
    return !!label && (label.hide_from_inbox || isLabelQuiet(label, filter.now))
  })
}

export function filterConversations(
  conversations: Conversation[],
  filter: InboxFilter,
): Conversation[] {
  const { tab, network, label, drafts } = filter
  return conversations.filter((c) => {
    if (network && !c.networks.includes(network)) return false
    if (label && !c.labels.includes(label)) return false
    if (tab === 'archived') return c.archived
    if (tab === 'drafts') return !!drafts[c.key]
    if (c.archived) return false
    if (tab === 'requests') return c.request
    if (c.request) return false
    if (tab === 'later') return c.snoozedUntil !== null
    if (c.snoozedUntil !== null) return false
    if (tab === 'low') return c.lowPriority
    if (label) return tab !== 'unread' || c.unread > 0
    if (c.lowPriority || isTuckedAway(c, filter)) return false
    switch (tab) {
      case 'unread':
        return c.unread > 0
      case 'people':
        return c.kind === 'dm'
      case 'groups':
        return c.kind !== 'dm'
      case 'unanswered':
        return c.kind === 'dm' && !!c.lastMessage && !c.lastMessage.is_me
      default:
        return true
    }
  })
}

/** Chat that new messages should go to by default: the network of the latest incoming message. */
export function defaultChatId(conversation: Conversation, lastIncomingChatId?: string): string {
  if (lastIncomingChatId && conversation.chatIds.includes(lastIncomingChatId))
    return lastIncomingChatId
  return conversation.chatIds[0] as string
}
