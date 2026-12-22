import { useEffect } from 'react'
import type { AgentMessage, AgentRequest } from '@/api/types'
import { displayName } from '@/lib/files'
import { td } from '@/lib/i18n'
import { networkInfo } from '@/lib/networks'
import { useStore } from '@/store'
import { Modal, useAction } from './dialogs/kit'

/** Asks the person about what an AI agent wants, one question at a time. */
export function AgentRequests() {
  const request = useStore((s) => s.agentRequests.find((r) => r.status === 'waiting'))
  // Never on top of something the person is doing.
  const busy = useStore(
    (s) => !s.loaded || s.dialog !== null || s.login.network !== null || s.agentLogin !== null,
  )
  const chat = request?.message?.chat_title
  const name = useStore((s) => (request ? networkInfo(s.networks, request.network).name : ''))
  const id = request?.id
  const action = request?.action

  useEffect(() => {
    if (!id || document.hasFocus()) return
    window.atrium?.notify({
      title: 'Your AI agent has a question',
      body:
        action === 'message'
          ? `Write to ${chat ?? 'someone'}?`
          : action === 'move'
            ? 'Bring your accounts over?'
            : action === 'remove'
              ? `Remove a ${name} account?`
              : `Add a ${name} account?`,
      chatId: '',
    })
  }, [id, action, name, chat])

  if (!request || busy) return null
  if (request.message)
    return <MessageQuestion key={request.id} request={request} message={request.message} />
  return <Question key={request.id} request={request} name={name} />
}

const TITLES: Record<AgentMessage['kind'], string> = {
  send: 'Send this message?',
  file: 'Send this file?',
  edit: 'Change your message?',
  delete: 'Delete your message for everyone?',
  react: 'React to this message?',
  forward: 'Forward this message?',
  chat: 'Start this chat?',
}

/** Shows exactly what goes out, and to whom. The core sends that, whatever the agent says later. */
function MessageQuestion(props: { request: AgentRequest; message: AgentMessage }) {
  const { request, message: m } = props
  const { answerAgent, showToast } = useStore.getState()
  const { busy, error, run } = useAction()
  const title = td(m.kind === 'react' && m.remove ? 'Remove your reaction?' : TITLES[m.kind])
  const yes = (): void =>
    void run(async () => {
      const done = await answerAgent(request, 'accepted')
      if (done.status === 'failed')
        showToast(td(done.error ?? '') || 'That did not work. Try again.', { tone: 'error' })
      else showToast('Done')
    })
  const no = (): void => void run(async () => void (await answerAgent(request, 'declined')))
  const body = m.kind === 'react' ? m.emoji : m.text
  return (
    <Modal
      label={title}
      title={title}
      sub={`Your AI agent asks this. It is for ${m.chat_title ?? ''}.`}
      width={460}
      onClose={no}
      onSubmit={yes}
      busy={busy}
      error={error}
      foot={
        <>
          <button type="button" className="btn" data-autofocus="" disabled={busy} onClick={no}>
            No
          </button>
          <button
            type="submit"
            className={`btn ${m.kind === 'delete' ? 'danger solid' : 'primary'}`}
            disabled={busy}
          >
            {m.kind === 'delete'
              ? 'Delete'
              : m.kind === 'send' || m.kind === 'file'
                ? 'Send'
                : 'Yes'}
          </button>
        </>
      }
    >
      {m.quote && (
        <blockquote className="dlg-quote tight">
          <span>{displayName(m.quote)}</span>
        </blockquote>
      )}
      {m.path && (
        <p className="agent-says">
          <bdi>{displayName(m.path)}</bdi>
        </p>
      )}
      {body && <p className="agent-says">{displayName(body)}</p>}
    </Modal>
  )
}

function Question({ request, name }: { request: AgentRequest; name: string }) {
  const { acceptAgentLogin, answerAgent, removeAccount, showToast } = useStore.getState()
  const account = useStore((s) => (request.account_id ? s.accounts[request.account_id] : undefined))
  const { busy, error, run } = useAction()
  const remove = request.action === 'remove'
  const who = account?.custom_name || account?.display_name || account?.handle
  const count = request.accounts?.length ?? 0
  const title = remove
    ? `Remove this ${name} account?`
    : request.action === 'move'
      ? 'Bring your accounts over?'
      : `Add a ${name} account?`
  const text = remove
    ? `Your AI agent asks to remove ${who ?? 'this account'}. Atrium signs out and deletes its chats from this computer. Your messages stay on ${name} itself.`
    : `${
        request.source === 'beeper'
          ? 'Your AI agent asks to connect the accounts you have in Beeper. Atrium reads that list after you approve it in Beeper.'
          : request.action === 'move'
            ? `Your AI agent asks to connect ${count} ${count === 1 ? 'account' : 'accounts'}. You can change the list first.`
            : 'Your AI agent asks for this.'
      } You sign in here in Atrium. The agent does not see your passwords, codes or chats.`

  const yes = (): void =>
    void run(async () => {
      if (!remove) return acceptAgentLogin(request)
      if (request.account_id) await removeAccount(request.account_id)
      await answerAgent(request, 'done')
      showToast(`Removed ${who ?? `the ${name} account`}`)
    })
  const no = (): void => void run(async () => void (await answerAgent(request, 'declined')))

  return (
    <Modal
      label={title}
      title={title}
      sub={text}
      width={420}
      onClose={no}
      onSubmit={yes}
      busy={busy}
      error={error}
      foot={
        <>
          <button
            type="button"
            className="btn"
            data-autofocus={remove ? '' : undefined}
            disabled={busy}
            onClick={no}
          >
            Not now
          </button>
          <button
            type="submit"
            className={`btn ${remove ? 'danger solid' : 'primary'}`}
            data-autofocus={remove ? undefined : ''}
            disabled={busy}
          >
            {remove ? 'Remove account' : 'Continue'}
          </button>
        </>
      }
    >
      {null}
    </Modal>
  )
}
