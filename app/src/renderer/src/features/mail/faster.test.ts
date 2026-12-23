import { describe, expect, it } from 'vitest'
import type { Mailbox } from '@/api/mail'
import { fasterWay } from './faster'

const box = (provider: string, kind: Mailbox['kind'], email = 'anna@example.com'): Mailbox =>
  ({ id: provider, provider, kind, email }) as Mailbox

describe('fasterWay', () => {
  it('knows how the mail of a page can be in Atrium itself', () => {
    expect(fasterWay(box('outlook', 'web'), [])).toBe('microsoft')
    expect(fasterWay(box('outlook-live', 'web'), [])).toBe('microsoft')
    expect(fasterWay(box('gmail-web', 'web'), [])).toBe('gmail')
    expect(fasterWay(box('owa', 'web'), [])).toBeNull()
  })
  it('is not for a mailbox that is there already', () => {
    const web = box('outlook', 'web')
    expect(fasterWay(web, [web, box('microsoft', 'imap', 'Anna@example.com')])).toBeNull()
    expect(fasterWay(web, [web, box('microsoft', 'imap', 'bert@example.com')])).toBe('microsoft')
    expect(fasterWay(box('microsoft', 'imap'), [])).toBeNull()
  })
})
