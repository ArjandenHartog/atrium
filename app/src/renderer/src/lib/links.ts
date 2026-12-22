export type TextSegment =
  { type: 'text'; value: string } | { type: 'link'; value: string; href: string }

const URL_PATTERN = /\b(?:https?:\/\/|www\.)[^\s<]+/gi
const TRAILING = /[.,;:!?)\]'"]+$/

/** Splits plain text into text and http(s) link segments. */
export function linkify(text: string): TextSegment[] {
  const segments: TextSegment[] = []
  let last = 0
  for (const match of text.matchAll(URL_PATTERN)) {
    const start = match.index ?? 0
    let url = match[0]
    const trimmed = url.replace(TRAILING, '')
    const trailing = url.slice(trimmed.length)
    url = trimmed
    if (start > last) segments.push({ type: 'text', value: text.slice(last, start) })
    segments.push({
      type: 'link',
      value: url,
      href: url.startsWith('www.') ? `https://${url}` : url,
    })
    last = start + url.length
    if (trailing) {
      segments.push({ type: 'text', value: trailing })
      last += trailing.length
    }
  }
  if (last < text.length) segments.push({ type: 'text', value: text.slice(last) })
  return segments
}
