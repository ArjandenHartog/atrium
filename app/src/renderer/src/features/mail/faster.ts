import type { Mailbox, MailProvider } from '@/api/mail'

/** How the mail of a web mailbox can be in Atrium itself, by the provider of its page. */
const IN_ATRIUM: Record<string, MailProvider> = {
  outlook: 'microsoft',
  'outlook-live': 'microsoft',
  'gmail-web': 'gmail',
}

/** null when there is no such way, or when the mailbox is there already. */
export function fasterWay(box: Mailbox, boxes: readonly Mailbox[]): MailProvider | null {
  if (box.kind !== 'web') return null
  const email = box.email.toLowerCase()
  if (boxes.some((b) => b.kind === 'imap' && b.email.toLowerCase() === email)) return null
  return IN_ATRIUM[box.provider] ?? null
}
