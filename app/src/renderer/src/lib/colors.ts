// Avatar colours are dark enough for white initials (AA, checked in theme.test.ts).
const AVATAR_COLORS = [
  '#C2543A',
  '#1F7F74',
  '#6D597A',
  '#8A6D0B',
  '#2F5D73',
  '#3A6E9E',
  '#A5566B',
  '#527A43',
]

function hash(seed: string): number {
  let h = 0
  for (let i = 0; i < seed.length; i += 1) h = (h * 31 + seed.charCodeAt(i)) | 0
  return Math.abs(h)
}

export function avatarColor(seed: string): string {
  return AVATAR_COLORS[hash(seed) % AVATAR_COLORS.length] ?? '#3A6E9E'
}

export const avatarPalette = (): readonly string[] => AVATAR_COLORS

const LETTER = /[\p{L}\p{N}]/u
const EMOJI = /\p{Extended_Pictographic}|\p{Regional_Indicator}/u

/**
 * What stands in an avatar without a photo: the first letters of the first and last word, or for a
 * name of only emoji the first one, whole. Null when there is nothing to show, such as for a phone
 * number; the avatar then draws a person.
 */
export function initials(name: string): string | null {
  if (/^[\s+()\d.-]*$/.test(name)) return null
  const letters = name
    .split(/[\s._-]+/)
    .map((word) => LETTER.exec(word)?.[0])
    .filter((c) => c !== undefined)
  if (letters.length > 0) {
    return ((letters[0] ?? '') + (letters.length > 1 ? (letters.at(-1) ?? '') : '')).toUpperCase()
  }
  for (const { segment } of new Intl.Segmenter().segment(name))
    if (EMOJI.test(segment)) return segment
  return null
}
