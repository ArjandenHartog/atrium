import type { CSSProperties } from 'react'
import type { NetworkID } from '@/api/types'
import { LOGOS } from '@/lib/logos'
import { networkInfo, type NetworkInfo } from '@/lib/networks'
import { useStore } from '@/store'

export function useNetwork(id: NetworkID): NetworkInfo {
  const networks = useStore((s) => s.networks)
  return networkInfo(networks, id)
}

/** The size chosen in Appearance (--logo-scale on the page) multiplies every badge. */
const scaled = (px: number): string => `calc(${px}px * var(--logo-scale, 1))`

export function NetworkBadge({ id, size = 20 }: { id: NetworkID; size?: number }) {
  const info = useNetwork(id)
  const logo = LOGOS[id]
  const mark = Math.round(size * (logo?.scale ?? 0) * 2) / 2
  const style: CSSProperties = {
    width: scaled(size),
    height: scaled(size),
    borderRadius: scaled(Math.round(size * 0.28)),
    fontSize: scaled(Math.round(size * 0.5)),
    background: logo?.tile ?? info.color,
  }
  return (
    <span className="net-badge" aria-hidden="true" style={style}>
      {logo ? (
        <svg
          width={mark}
          height={mark}
          viewBox="0 0 24 24"
          fill="#fff"
          style={{ width: scaled(mark), height: scaled(mark) }}
        >
          {logo.paths.map((p) => (
            <path key={p.d} d={p.d} fill={p.fill} />
          ))}
        </svg>
      ) : (
        info.letter
      )}
    </span>
  )
}
