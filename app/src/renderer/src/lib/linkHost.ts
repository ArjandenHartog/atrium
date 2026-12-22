/** Helps people see where a link really goes. Pure, no DOM. */

const LOOKS_LIKE_ADDRESS =
  /^(?:[a-z][a-z0-9+.-]*:\/\/)?((?:[a-z0-9-]+\.)+[a-z0-9-]{2,})(?::\d+)?(?:[/?#]\S*)?$/i

function bare(host: string): string {
  return host
    .toLowerCase()
    .replace(/^www\./, '')
    .replace(/\.$/, '')
}

/** The host a link really points to, or null for a link without one (mailto:). */
export function realHost(href: string): string | null {
  try {
    const url = new URL(href)
    return url.hostname || null
  } catch {
    return null
  }
}

/**
 * When the visible text looks like a web address or host that differs from where the link goes,
 * the real host to show beside it. Otherwise null.
 */
export function misleadingHost(visibleText: string, href: string): string | null {
  const real = realHost(href)
  if (!real) return null
  const match = LOOKS_LIKE_ADDRESS.exec(visibleText.trim())
  const shown = match?.[1]
  if (!shown) return null
  return bare(shown) === bare(real) ? null : real
}
