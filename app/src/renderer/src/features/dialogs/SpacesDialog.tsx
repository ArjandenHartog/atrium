import { Search } from 'lucide-react'
import { useCallback, useEffect, useMemo, useState } from 'react'
import { getClient } from '@/api/session'
import type { Space } from '@/api/types'
import { useNetwork } from '@/components/NetworkBadge'
import { useStore } from '@/store'
import { matches } from '../commands'
import { Switch } from '../settings-parts/kit'
import { Empty, ErrorLine, Loading, Modal, closeDialog, errorMessage } from './kit'

/** Networks where the user picks which servers come in. */
export const hasSpaces = (network: string): boolean => network === 'discord'

/** Which servers of an account show their channels in Atrium. Each switch applies at once. */
export function SpacesDialog({ accountId }: { accountId: string }) {
  const network = useStore((s) => s.accounts[accountId]?.network ?? 'discord')
  const { name } = useNetwork(network)
  const [spaces, setSpaces] = useState<Space[] | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState<string | null>(null)
  const [query, setQuery] = useState('')

  const load = useCallback(() => {
    setError(null)
    getClient()
      .spaces(accountId)
      .then(setSpaces)
      .catch((e: unknown) => setError(errorMessage(e, 'Could not load the servers.')))
  }, [accountId])
  useEffect(load, [load])

  const shown = useMemo(
    () => spaces?.filter((s) => !query.trim() || matches(query, s.name)) ?? [],
    [spaces, query],
  )

  const toggle = async (space: Space, on: boolean): Promise<void> => {
    setBusy(space.id)
    setError(null)
    try {
      setSpaces(await getClient().setSpace(accountId, space.id, on))
    } catch (e) {
      setError(errorMessage(e, `Could not change ${space.name}.`))
    }
    setBusy(null)
  }

  return (
    <Modal
      label={`${name} servers`}
      title={`${name} servers`}
      sub="Direct messages always come in. Channels of a server you switch on arrive under Low priority; bring the ones you like to the inbox from their menu."
      width={460}
      fill
      onClose={closeDialog}
      onSubmit={closeDialog}
      foot={
        <button type="submit" className="btn primary">
          Done
        </button>
      }
    >
      {(spaces?.length ?? 0) > 8 && (
        <label className="palette-input">
          <Search size={16} aria-hidden="true" />
          <input
            data-autofocus
            value={query}
            placeholder="Search servers…"
            aria-label="Search servers"
            onChange={(e) => setQuery(e.target.value)}
          />
        </label>
      )}
      <div className="dlg-scroll scroll">
        <div className="dlg-pad">
          {error && (
            <>
              <ErrorLine text={error} />
              {!spaces && (
                <button type="button" className="btn" onClick={load}>
                  Try again
                </button>
              )}
            </>
          )}
          {!spaces && !error && <Loading text="Loading servers…" />}
          {spaces && shown.length === 0 && (
            <Empty>{query.trim() ? 'No server matches.' : 'This account is in no servers.'}</Empty>
          )}
          {shown.length > 0 && (
            <div className="srows">
              {shown.map((s) => (
                <Switch
                  key={s.id}
                  title={s.name}
                  checked={s.on}
                  disabled={busy !== null}
                  onChange={(on) => void toggle(s, on)}
                />
              ))}
            </div>
          )}
        </div>
      </div>
    </Modal>
  )
}
