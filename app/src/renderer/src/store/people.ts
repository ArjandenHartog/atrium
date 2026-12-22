import { getClient } from '@/api/session'
import { indexById } from './reducers'
import type { Get, Set } from './slice'
import type { Actions } from './types'

type PeopleActions = Pick<
  Actions,
  'mergeContacts' | 'unmerge' | 'dismissSuggestion' | 'reconnectAccount' | 'removeAccount'
>

export function createPeopleActions(set: Set, get: Get): PeopleActions {
  /** Merging changes contacts, suggestions and which contact each chat belongs to. */
  async function refreshPeople(): Promise<void> {
    const client = getClient()
    const [contacts, suggestions] = await Promise.all([client.contacts(), client.suggestions()])
    set({ contacts: indexById(contacts), suggestions })
    await get().loadAll()
  }

  return {
    async mergeContacts(contactIds) {
      await getClient().mergeContacts(contactIds)
      await refreshPeople()
    },

    async unmerge(contactId, identity) {
      await getClient().unmergeContact(contactId, identity)
      await refreshPeople()
    },

    async dismissSuggestion(id) {
      set((s) => ({ suggestions: s.suggestions.filter((x) => x.id !== id) }))
      await getClient()
        .dismissSuggestion(id)
        .catch(() => undefined)
    },

    async reconnectAccount(id) {
      const account = await getClient().reconnectAccount(id)
      set((s) => ({ accounts: { ...s.accounts, [account.id]: account } }))
    },

    async removeAccount(id) {
      await getClient().removeAccount(id)
      set((s) => {
        const { [id]: _removed, ...accounts } = s.accounts
        const chats = Object.fromEntries(
          Object.entries(s.chats).filter(([, c]) => c.account_id !== id),
        )
        return { accounts, chats }
      })
    },
  }
}
