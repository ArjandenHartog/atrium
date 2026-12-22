import { contrast, fromOklch, mix, toOklch, type Oklch } from './colors'
import type { Palette } from './palette'

/** What an accent turns into on one palette. All values are "#rrggbb". */
export interface AccentTokens {
  accent: string
  hover: string
  soft: string
  onAccent: string
  onAccentSoft: string
  link: string
}

const WHITE = '#ffffff'
const INK = '#0d0f14'
/** AA for body text, with a little room for rounding. */
const AA = 4.55

const clamp = (n: number, lo: number, hi: number): number => Math.min(hi, Math.max(lo, n))

/** Surfaces that text or links may sit on. */
function surfaces(p: Palette): string[] {
  const t = p.tokens
  return [t.bg, t.rail, t.field, t.hover, t.bubble, t['rail-active']].filter(
    (v): v is string => typeof v === 'string',
  )
}

/**
 * Turns any colour into a set that stays readable on the palette: the fill keeps its hue but its
 * lightness is steered so the text on it reads (white, or near-black for naturally light colours), and the link colour is moved in lightness (OKLCH) until
 * it passes AA on every surface and on the tinted background.
 */
export function deriveAccent(base: string, palette: Palette): AccentTokens {
  const dark = palette.scheme === 'dark'
  const origin = toOklch(base)
  const chroma = Math.min(origin.c, 0.2)
  // Fills are steered so white text passes: one calm look for every accent. Colours that are
  // naturally light (amber, yellow) would turn muddy that way, so they stay bright and get
  // near-black text instead.
  const bright = origin.l >= 0.72
  const band: [number, number] = bright
    ? dark
      ? [0.74, 0.86]
      : [0.7, 0.8]
    : dark
      ? [0.5, 0.66]
      : [0.4, 0.6]
  const step = bright ? -0.06 : dark ? 0.04 : -0.05
  const text = bright ? INK : WHITE

  let l = clamp(origin.l, band[0], band[1])
  const paint = (): [string, string] => [
    fromOklch({ l, c: chroma, h: origin.h }),
    fromOklch({ l: clamp(l + step, 0.2, 0.95), c: chroma, h: origin.h }),
  ]
  let [accent, hover] = paint()
  const page = palette.tokens.bg ?? WHITE
  for (let i = 0; i < 80; i += 1) {
    const reads = Math.min(contrast(text, accent), contrast(text, hover)) >= AA
    // The fill must also stand out from the page (a neon green on white would not).
    if (reads && contrast(accent, page) >= 1.9) break
    l += bright && dark ? 0.012 : -0.012
    ;[accent, hover] = paint()
  }
  const onAccent = text

  // The tint is as strong as it can be while the muted text still passes on it.
  const bg = palette.tokens.bg ?? WHITE
  const muted = palette.tokens.muted ?? INK
  let soft = bg
  for (let t = dark ? 0.2 : 0.1; t > 0; t -= 0.01) {
    soft = mix(bg, accent, t)
    if (contrast(muted, soft) >= AA) break
  }

  let onAccentSoft = onAccent
  for (const t of [0.2, 0.14, 0.08, 0]) {
    onAccentSoft = mix(onAccent, accent, t)
    if (contrast(onAccentSoft, accent) >= AA && contrast(onAccentSoft, hover) >= AA) break
  }

  const all = [...surfaces(palette), soft]
  const start: Oklch = {
    l: dark ? Math.max(origin.l, 0.74) : Math.min(origin.l, 0.55),
    c: chroma,
    h: origin.h,
  }
  let link = fromOklch(start)
  const direction = dark ? 0.01 : -0.01
  // Move the lightness until the link passes on every surface; the loop ends at the extremes.
  for (let i = 0; i < 100; i += 1) {
    if (all.every((s) => contrast(link, s) >= AA)) break
    start.l = clamp(start.l + direction, 0.05, 0.98)
    link = fromOklch(start)
  }

  return { accent, hover, soft, onAccent, onAccentSoft, link }
}
