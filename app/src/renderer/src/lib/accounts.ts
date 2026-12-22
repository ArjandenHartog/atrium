import type { Account } from '@/api/types'

/** How an account is named where it has to be told apart from another one: its own name first. */
export function accountLabel(account: Account): string {
  return account.custom_name || account.handle || account.display_name
}
