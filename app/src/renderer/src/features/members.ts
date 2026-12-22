import { useCallback, useEffect, useState } from 'react'
import { getClient } from '@/api/session'
import type { Person } from '@/api/types'

const cache = new Map<string, Person[]>()

export interface Members {
  people: Person[] | undefined
  failed: boolean
  reload: () => void
}

/** Who is in a group. Kept for the session so the header and the panel ask only once. */
export function useMembers(chatId: string | null): Members {
  const [people, setPeople] = useState<Person[] | undefined>(chatId ? cache.get(chatId) : undefined)
  const [failed, setFailed] = useState(false)
  const [round, setRound] = useState(0)

  useEffect(() => {
    if (!chatId) return
    let live = true
    setPeople(cache.get(chatId))
    setFailed(false)
    getClient()
      .members(chatId)
      .then(
        (list) => {
          cache.set(chatId, list)
          if (live) setPeople(list)
        },
        () => live && setFailed(true),
      )
    return () => {
      live = false
    }
  }, [chatId, round])

  const reload = useCallback(() => setRound((n) => n + 1), [])
  return { people, failed, reload }
}
