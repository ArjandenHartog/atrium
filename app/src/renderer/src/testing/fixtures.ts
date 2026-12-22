import type { Chat, ChatCapabilities, Contact, Label, Message } from '@/api/types'

export const capabilities: ChatCapabilities = {
  reply: true,
  edit: true,
  delete: true,
  react: true,
  typing: true,
  read_receipts: true,
  attachments: true,
  voice: true,
  stickers: false,
  location: false,
  threads: false,
  polls: false,
  rename: false,
  invite: false,
  remove_members: false,
  leave: false,
  block: false,
  report: false,
  delete_chat: false,
}

export function chat(id: string, patch: Partial<Chat> = {}): Chat {
  return {
    id,
    account_id: 'a1',
    network: 'whatsapp',
    kind: 'dm',
    title: `Chat ${id}`,
    unread_count: 0,
    mentions: 0,
    last_activity_at: 1000,
    archived: false,
    pinned: false,
    capabilities,
    low_priority: false,
    mentions_only: false,
    request: false,
    blocked: false,
    disappearing: 0,
    labels: [],
    ...patch,
  }
}

export function contact(id: string, name = `Contact ${id}`): Contact {
  return { id, display_name: name, identities: [] }
}

export function label(id: string, patch: Partial<Label> = {}): Label {
  return {
    id,
    name: `Label ${id}`,
    color: '#4F46E5',
    icon: 'tag',
    position: 0,
    hide_from_inbox: false,
    ...patch,
  }
}

export function message(id: string, patch: Partial<Message> = {}): Message {
  return {
    id,
    chat_id: 'c1',
    account_id: 'a1',
    network: 'whatsapp',
    sender: { id: 'u1', name: 'Sanne', is_me: false },
    timestamp: 1000,
    kind: 'text',
    text: `Message ${id}`,
    attachments: [],
    reactions: [],
    status: 'delivered',
    ...patch,
  }
}
