import { useEffect, useState } from 'react'
import { getClient } from '@/api/session'
import type { Person } from '@/api/types'
import type { SecretName } from '@shared/ipc'

const SECRET_TTL_MS = 4000
const secrets = new Map<SecretName, { at: number; value: Promise<boolean> }>()

function hasSecret(name: SecretName): Promise<boolean> {
  const cached = secrets.get(name)
  if (cached && Date.now() - cached.at < SECRET_TTL_MS) return cached.value
  const value = (window.atrium?.hasSecret(name) ?? Promise.resolve(false)).catch(() => false)
  secrets.set(name, { at: Date.now(), value })
  return value
}

/** True once a key is stored for the AI service ("ai") or the GIF service ("giphy"). */
export function useSecret(name: SecretName, enabled = true): boolean {
  const [set, setSet] = useState(false)
  useEffect(() => {
    if (!enabled) return
    let alive = true
    void hasSecret(name).then((value) => alive && setSet(value))
    return () => {
      alive = false
    }
  }, [name, enabled])
  return enabled && set
}

const memberCache = new Map<string, Promise<Person[]>>()

/** Members of a group chat, for mentions. Loaded once per chat. */
export function useMembers(chatId: string, enabled: boolean): Person[] {
  const [members, setMembers] = useState<{ chatId: string; people: Person[] } | null>(null)
  useEffect(() => {
    if (!enabled) return
    let alive = true
    let request = memberCache.get(chatId)
    if (!request) {
      request = getClient().members(chatId)
      memberCache.set(chatId, request)
      request.catch(() => memberCache.delete(chatId))
    }
    request.then(
      (people) => alive && setMembers({ chatId, people }),
      () => undefined,
    )
    return () => {
      alive = false
    }
  }, [chatId, enabled])
  return members?.chatId === chatId ? members.people : []
}
