import { UserRound } from 'lucide-react'
import { useState } from 'react'
import type { NetworkID } from '@/api/types'
import { getClient } from '@/api/session'
import { avatarColor, initials } from '@/lib/colors'
import { useStore } from '@/store'
import { NetworkBadge } from './NetworkBadge'

interface Props {
  name: string
  /** Stable value that picks the background colour, so a rename keeps the colour. */
  seed?: string
  url?: string
  size?: number
  networks?: NetworkID[]
  /** Makes a photo a button that shows it large. Not for use inside another button. */
  zoom?: boolean
}

/** Network logos grow with the avatar but stay small enough to leave the face free. */
const badgeSize = (avatar: number): number => Math.min(24, Math.max(14, Math.round(avatar * 0.45)))

/** Avatars that failed to load stay failed, so a row that scrolls back in does not retry them. */
const failedUrls = new Set<string>()

export function Avatar({ name, seed, url, size = 40, networks, zoom }: Props) {
  const [, setFailed] = useState(0)
  const src = url && !failedUrls.has(url) ? getClient().mediaUrl(url, size) : null
  const content = (
    <>
      <span
        className={src ? 'avatar-face' : 'avatar-face plain'}
        style={{
          backgroundColor: src ? undefined : avatarColor(seed ?? name),
          fontSize: Math.round(size * 0.38),
        }}
      >
        {src ? (
          <img
            src={src}
            alt=""
            draggable={false}
            loading="lazy"
            decoding="async"
            onError={() => {
              if (url) failedUrls.add(url)
              setFailed((n) => n + 1)
            }}
          />
        ) : (
          (initials(name) ?? <UserRound size={Math.round(size * 0.52)} strokeWidth={2} />)
        )}
      </span>
      {networks && networks.length > 0 && (
        <span className="avatar-badges">
          {networks.slice(0, 3).map((id) => (
            <NetworkBadge key={id} id={id} size={badgeSize(size)} />
          ))}
        </span>
      )}
    </>
  )
  const box = { width: size, height: size }
  if (zoom && url && src)
    return (
      <button
        type="button"
        className="avatar avatar-zoom"
        style={box}
        aria-label={`View photo of ${name}`}
        title="View photo"
        onClick={() => useStore.getState().setLightbox({ photo: { name, url } })}
      >
        {content}
      </button>
    )
  return (
    <span className="avatar" style={box} aria-hidden="true">
      {content}
    </span>
  )
}
