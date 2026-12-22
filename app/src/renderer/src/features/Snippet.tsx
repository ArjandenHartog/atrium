import { Fragment, type ReactNode } from 'react'

const CONTEXT_CHARS = 36

const fold = (value: string): string =>
  value
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()

/** The words of a search that are text, without the from:, in: and other filters. */
export function searchWords(query: string): string[] {
  return query
    .split(/\s+/)
    .filter((w) => w.length > 0 && !/^(from|in|has|before|after):/i.test(w))
    .map((w) => w.replace(/"/g, ''))
    .filter(Boolean)
}

/** The part of a message around the first hit, with every hit marked. */
export function Snippet({ text, words }: { text: string; words: string[] }): ReactNode {
  const flat = text.replace(/\s+/g, ' ').trim()
  // Folding keeps the length for the characters a chat uses, so indexes still line up.
  const haystack = fold(flat)
  const needles = words.map(fold).filter(Boolean)
  const first = needles
    .map((w) => haystack.indexOf(w))
    .filter((i) => i >= 0)
    .sort((a, b) => a - b)[0]
  if (first === undefined || haystack.length !== flat.length) return flat
  const from = first > CONTEXT_CHARS ? first - Math.floor(CONTEXT_CHARS / 2) : 0
  const shown = flat.slice(from)
  const lower = haystack.slice(from)
  const parts: ReactNode[] = []
  let at = 0
  while (at < shown.length) {
    let hit = -1
    let length = 0
    for (const w of needles) {
      const i = lower.indexOf(w, at)
      if (i >= 0 && (hit < 0 || i < hit)) {
        hit = i
        length = w.length
      }
    }
    if (hit < 0) {
      parts.push(shown.slice(at))
      break
    }
    if (hit > at) parts.push(shown.slice(at, hit))
    parts.push(<mark key={hit}>{shown.slice(hit, hit + length)}</mark>)
    at = hit + length
  }
  return (
    <>
      {from > 0 && '…'}
      {parts.map((part, i) => (
        <Fragment key={i}>{part}</Fragment>
      ))}
    </>
  )
}
