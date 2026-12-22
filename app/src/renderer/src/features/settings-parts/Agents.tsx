import { Check, Copy } from 'lucide-react'
import { useEffect, useState } from 'react'
import { getClient } from '@/api/session'
import type { AgentAccess, AgentChats } from '@/api/types'
import { agentSetup, type AgentApp } from '@/lib/agents'
import { td } from '@/lib/i18n'
import { Group, Problem, Row, Segmented, Switch } from './kit'

const APPS: { value: AgentApp; label: string }[] = [
  { value: 'claude', label: 'Claude Code' },
  { value: 'codex', label: 'Codex' },
  { value: 'other', label: 'Other' },
]

const CHATS: { value: AgentChats; label: string }[] = [
  { value: 'off', label: 'Nothing' },
  { value: 'read', label: 'Read' },
  { value: 'ask', label: 'Ask me' },
  { value: 'send', label: 'Send' },
]

const CHAT_HINTS: Record<AgentChats, string> = {
  off: 'The agent does not see your chats.',
  read: 'The agent can read and search all your chats, and open their files. Most agents send what they read to the company behind their model.',
  ask: 'The agent can read, and write for you. You see every message here first and say yes or no.',
  send: 'The agent can read, and write for you without asking. Someone could write you a message that misleads the agent, so only choose this when you trust it with that.',
}

/** The switch for AI agents, and what to paste to connect one. */
export function AgentSettings() {
  const [access, setAccess] = useState<AgentAccess | null>(null)
  const [app, setApp] = useState<AgentApp>('claude')
  const [busy, setBusy] = useState(false)
  const [copied, setCopied] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    getClient()
      .agentAccess()
      .then(setAccess)
      .catch(() => setError('Could not read this setting.'))
  }, [])

  const change = async (what: { enabled?: boolean; chats?: AgentChats }): Promise<void> => {
    setBusy(true)
    setError(null)
    try {
      setAccess(await getClient().setAgentAccess(what))
    } catch (e) {
      setError(e instanceof Error ? e.message : 'That did not work. Try again.')
    }
    setBusy(false)
  }

  const setup = access?.enabled ? agentSetup(app, access) : ''
  const copy = (): void => {
    navigator.clipboard.writeText(setup).then(
      () => {
        setCopied(true)
        setTimeout(() => setCopied(false), 2000)
      },
      () => setError('Could not copy. Select the text and copy it by hand.'),
    )
  }

  return (
    <Group title="AI agents">
      <Switch
        id="agents"
        title="Let AI agents use Atrium"
        hint="An agent on this computer can see your accounts, rename and reconnect them, and ask to add or remove one. You always sign in and confirm here."
        checked={access?.enabled ?? false}
        disabled={!access || busy}
        onChange={(v) => void change({ enabled: v })}
      />
      {access?.enabled && (
        <Row title="What agents may do with chats" hint={td(CHAT_HINTS[access.chats])} stacked>
          <Segmented
            label="What agents may do with chats"
            value={access.chats}
            options={CHATS}
            onChange={(chats) => void change({ chats })}
          />
        </Row>
      )}
      {setup && (
        <Row
          title="Connect your agent"
          hint={
            app === 'other'
              ? 'Add this to the MCP settings of your agent. Then ask it: “Add my WhatsApp to Atrium”.'
              : 'Run this once in a terminal. Then ask your agent: “Add my WhatsApp to Atrium”.'
          }
          stacked
        >
          <Segmented
            label="Agent"
            value={app}
            options={APPS}
            onChange={(v) => {
              setApp(v)
              setCopied(false)
            }}
          />
          <pre className="agent-setup" tabIndex={0} aria-label="Setup for your agent">
            {setup}
          </pre>
          <div className="secret">
            <button type="button" className="btn" onClick={copy}>
              {copied ? <Check size={14} /> : <Copy size={14} />} {copied ? 'Copied' : 'Copy'}
            </button>
          </div>
        </Row>
      )}
      {access?.enabled && (
        <Row
          title="In a terminal"
          hint="The same without an agent. Without anything behind it, it shows what it can do."
          stacked
        >
          <pre className="agent-setup" tabIndex={0} aria-label="The command">
            {/\s/.test(access.cli) ? `& "${access.cli}"` : access.cli}
          </pre>
        </Row>
      )}
      {error && (
        <div className="srow">
          <Problem text={error} />
        </div>
      )}
    </Group>
  )
}
