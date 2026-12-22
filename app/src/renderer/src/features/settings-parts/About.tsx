import { ChevronDown } from 'lucide-react'
import { useEffect, useState } from 'react'
import type { UpdateInfo } from '@shared/ipc'
import { Logo } from '@/components/Logo'
import { LICENSE_NAME, REPO_URL } from '@/lib/app'
import { useStore } from '@/store'
import { Group, Problem, Row, hasBridge } from './kit'

const NOTICES: [string, string][] = [
  ['Electron, React, zustand, qrcode, virtua, emojibase-data', 'MIT'],
  ['lucide-react (icons)', 'ISC'],
  ['Inter (typeface)', 'SIL Open Font License 1.1'],
  [
    'mautrix connectors for WhatsApp, Telegram, Signal, Instagram, Messenger, LinkedIn, Slack, Discord, Google Messages, X and Bluesky',
    'AGPL-3.0',
  ],
  ['mautrix-go (bridge framework)', 'MPL-2.0'],
  ['whatsmeow (WhatsApp protocol)', 'MPL-2.0'],
]

export function AboutSettings() {
  const health = useStore((s) => s.health)
  const [version, setVersion] = useState('')
  const [update, setUpdate] = useState<
    | { state: 'idle' }
    | { state: 'checking' }
    | { state: 'none' }
    | { state: 'found'; info: UpdateInfo }
    | { state: 'error'; text: string }
  >({ state: 'idle' })
  const [notices, setNotices] = useState(false)

  useEffect(() => {
    void window.atrium?.getAppVersion().then(setVersion)
  }, [])

  const check = async (): Promise<void> => {
    setUpdate({ state: 'checking' })
    try {
      const info = await window.atrium!.checkForUpdate()
      setUpdate(info ? { state: 'found', info } : { state: 'none' })
    } catch {
      setUpdate({
        state: 'error',
        text: 'Could not check. Look at your internet connection and try again.',
      })
    }
  }

  return (
    <>
      <div className="about">
        <Logo size={48} />
        <p>
          <b>Atrium {version}</b>
          <br />
          Core {health?.version ?? 'unknown'}
          {health?.demo && ' (demo data)'}
        </p>
      </div>
      <Group>
        {hasBridge('checkForUpdate') && (
          <Row
            id="update"
            title="Updates"
            hint={
              update.state === 'none'
                ? 'You have the newest version.'
                : update.state === 'found'
                  ? `Version ${update.info.version} is available.`
                  : 'Atrium asks GitHub for the newest release. Nothing else is sent.'
            }
          >
            {update.state === 'found' ? (
              <a className="btn primary" href={update.info.url} target="_blank" rel="noreferrer">
                Download
              </a>
            ) : (
              <button
                type="button"
                className="btn"
                disabled={update.state === 'checking'}
                onClick={() => void check()}
              >
                {update.state === 'checking' ? 'Checking…' : 'Check for updates'}
              </button>
            )}
          </Row>
        )}
        {update.state === 'error' && (
          <div className="srow">
            <Problem text={update.text} />
          </div>
        )}
        <Row
          id="licence"
          title="Licence"
          hint={`Free software under the ${LICENSE_NAME} license. No account, no servers, no tracking: your messages go straight between this computer and each network.`}
        />
        <Row id="source" title="Source code" hint="Read it, change it, share it.">
          <a className="btn" href={REPO_URL} target="_blank" rel="noreferrer">
            Open on GitHub
          </a>
        </Row>
        <Row title="Something wrong?" hint="Tell us what happened and we will look at it.">
          <a className="btn" href={`${REPO_URL}/issues`} target="_blank" rel="noreferrer">
            Report a problem
          </a>
        </Row>
      </Group>
      <Group>
        <div className="srow stacked" id="s-notices">
          <button
            type="button"
            className="notices-toggle"
            aria-expanded={notices}
            onClick={() => setNotices((n) => !n)}
          >
            <b>Open source notices</b>
            <ChevronDown size={16} aria-hidden="true" />
          </button>
          {notices && (
            <>
              <ul className="notices">
                {NOTICES.map(([name, licence]) => (
                  <li key={name}>
                    <span>{name}</span>
                    <span className="fine">{licence}</span>
                  </li>
                ))}
              </ul>
              <p className="fine">
                The full licence texts are in the source code. Atrium is not affiliated with any of
                the networks it connects to. Their names belong to their owners.
              </p>
            </>
          )}
        </div>
      </Group>
    </>
  )
}
