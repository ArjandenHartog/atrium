import { EyeOff } from 'lucide-react'
import type { Message } from '@/api/types'

export const isViewOnce = (message: Message): boolean => message.kind === 'view_once'

/** A photo, video or voice message that opens once, and only on the phone. */
export function ViewOnceCard({ message }: { message: Message }) {
  if (!isViewOnce(message) || message.deleted) return null
  return (
    <div className="view-once">
      <span className="contact-icon" aria-hidden="true">
        <EyeOff size={18} />
      </span>
      <span className="contact-name">
        <b>View-once message</b>
        <span>{message.sender.is_me ? 'Sent from your phone' : 'Open it on your phone'}</span>
      </span>
    </div>
  )
}
