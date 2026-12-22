export interface Rect {
  x: number
  y: number
  width: number
  height: number
}

export interface SavedBounds extends Partial<Rect> {
  width: number
  height: number
  maximized?: boolean
}

const MIN_VISIBLE = 120

function overlap(a: Rect, b: Rect): { width: number; height: number } {
  return {
    width: Math.min(a.x + a.width, b.x + b.width) - Math.max(a.x, b.x),
    height: Math.min(a.y + a.height, b.y + b.height) - Math.max(a.y, b.y),
  }
}

/** Reads saved bounds from disk, tolerant of anything wrong. */
export function parseBounds(raw: unknown): SavedBounds | null {
  const v = raw as Record<string, unknown> | null
  if (!v || typeof v !== 'object') return null
  const num = (n: unknown): n is number => typeof n === 'number' && Number.isFinite(n)
  if (!num(v.width) || !num(v.height) || v.width < 200 || v.height < 200) return null
  const out: SavedBounds = {
    width: Math.min(Math.round(v.width), 10000),
    height: Math.min(Math.round(v.height), 10000),
    maximized: v.maximized === true,
  }
  if (num(v.x) && num(v.y)) {
    out.x = Math.round(v.x)
    out.y = Math.round(v.y)
  }
  return out
}

/**
 * Makes sure a remembered window can be seen. Without a display that shows enough of it, the
 * position is dropped (the system places it) and the size is capped to the primary screen.
 */
export function fitBounds(saved: SavedBounds, workAreas: Rect[], primary: Rect): SavedBounds {
  // No display information (a remote session, say): trust what was saved.
  if (workAreas.length === 0) return saved
  const width = Math.min(saved.width, primary.width)
  const height = Math.min(saved.height, primary.height)
  if (saved.x === undefined || saved.y === undefined) return { ...saved, width, height }
  const rect = { x: saved.x, y: saved.y, width: saved.width, height: saved.height }
  const visible = workAreas.some((area) => {
    const o = overlap(rect, area)
    return (
      o.width >= Math.min(MIN_VISIBLE, rect.width) && o.height >= Math.min(MIN_VISIBLE, rect.height)
    )
  })
  if (visible) return { ...saved, width: saved.width, height: saved.height }
  return { width, height, maximized: saved.maximized }
}

/**
 * On a screen with a fractional scale (125 percent) a window comes out a few pixels larger than
 * asked, and asking again for what it reports makes it grow a little at every start. The size to
 * ask for next, so that the size it reports ends up equal to the wanted one. Null when it already is.
 */
export function nextRequest(
  wanted: { width: number; height: number },
  actual: { width: number; height: number },
  requested: { width: number; height: number },
): { width: number; height: number } | null {
  const dw = wanted.width - actual.width
  const dh = wanted.height - actual.height
  if (dw === 0 && dh === 0) return null
  return { width: requested.width + dw, height: requested.height + dh }
}
