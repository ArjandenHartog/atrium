/** Client transaction id for optimistic sends. */
export function newTxnId(): string {
  if (typeof crypto !== 'undefined' && 'randomUUID' in crypto) return crypto.randomUUID()
  return `txn-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`
}
