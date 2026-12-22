import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { AtriumClient } from '@/api/client'
import { setClient } from '@/api/session'
import { defaultPrefs } from '@/lib/prefs'
import { chat } from '@/testing/fixtures'
import { createConversationActions } from './conversations'
import type { Get, Set } from './slice'
import type { AppState } from './types'

let state: AppState
let actions: ReturnType<typeof createConversationActions>
let client: { patchChat: ReturnType<typeof vi.fn>; patchChats: ReturnType<typeof vi.fn> }

beforeEach(() => {
  const chats = Object.fromEntries(Array.from({ length: 6 }, (_, i) => [`c${i}`, chat(`c${i}`)]))
  state = { chats, showToast: vi.fn(), prefs: defaultPrefs } as unknown as AppState
  client = {
    patchChat: vi.fn(async () => chat('c0')),
    patchChats: vi.fn(async (ids: string[]) => ({
      results: ids.map((id) => ({
        id,
        ok: id !== 'c3',
        error: id === 'c3' ? 'not_found' : undefined,
      })),
    })),
  }
  setClient(client as unknown as AtriumClient)
  const set: Set = (partial) => {
    const next = typeof partial === 'function' ? partial(state) : partial
    state = { ...state, ...next }
  }
  const get: Get = () => state
  actions = createConversationActions(set, get)
})

describe('patchChats', () => {
  it('sends many chats in one request and rolls back only the ones that failed', async () => {
    const ids = ['c0', 'c1', 'c2', 'c3', 'c4']
    const done = actions.patchChats(ids, { archived: true })
    expect(state.chats.c0?.archived).toBe(true) // optimistic, before the answer
    await done
    expect(client.patchChats).toHaveBeenCalledTimes(1)
    expect(client.patchChat).not.toHaveBeenCalled()
    expect(state.chats.c3?.archived).toBe(false) // rolled back
    expect(state.chats.c4?.archived).toBe(true)
    expect((state.showToast as ReturnType<typeof vi.fn>).mock.calls[0]?.[0]).toBe(
      '1 of 5 chats could not be changed.',
    )
  })

  it('undo is the same single request the other way round', async () => {
    const ids = ['c0', 'c1', 'c2']
    await actions.patchChats(ids, { archived: true })
    await actions.patchChats(ids, { archived: false })
    expect(client.patchChats).toHaveBeenCalledTimes(2)
    expect(client.patchChats.mock.calls[1]?.[1]).toEqual({ archived: false })
    expect(state.chats.c1?.archived).toBe(false)
  })

  it('uses the single route for one chat, and rolls back when the whole request fails', async () => {
    await actions.patchChats(['c0'], { pinned: true })
    expect(client.patchChat).toHaveBeenCalledTimes(1)
    client.patchChats.mockRejectedValueOnce(new Error('offline'))
    await actions.patchChats(['c1', 'c2'], { archived: true })
    expect(state.chats.c1?.archived).toBe(false)
    expect(state.chats.c2?.archived).toBe(false)
  })

  it('repeats pin and mute on the network only when the setting is on', async () => {
    const mirrored = (): unknown[] => client.patchChat.mock.calls.map((c) => c[2])
    await actions.patchChats(['c0'], { pinned: true })
    state = { ...state, prefs: { ...defaultPrefs, mirror: true } }
    await actions.patchChats(['c0'], { pinned: false })
    await actions.patchChats(['c0'], { muted_until: null })
    await actions.patchChats(['c0'], { archived: true })
    expect(mirrored()).toEqual([false, true, true, false])
  })
})
