/**
 * Remembers that the user just moved through chats with the keyboard (archive, snooze, next
 * chat). The composer reads it to leave focus alone, so the next shortcut keeps working.
 */
let until = 0

/** `ms` is how long a conversation opened by the app still counts as keyboard driven. */
export function markKeyboardNav(ms = 800): void {
  until = Date.now() + ms
}

/** True for a moment after a keyboard shortcut opened a conversation. */
export function openedByKeyboard(): boolean {
  return Date.now() < until
}
