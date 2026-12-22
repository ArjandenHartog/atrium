/** File names for saved media: no path parts, no reserved names, never an overwrite. */
import { stripBidi } from '../../shared/bidi'

const RESERVED = /^(con|prn|aux|nul|com\d|lpt\d)$/i
const MAX_LENGTH = 120

export function sanitizeFileName(input: unknown): string {
  let name = stripBidi(typeof input === 'string' ? input : '')
  // A name from a message can look like a path. Keep only the last part.
  name = name.split(/[\\/]/).pop() ?? ''
  // eslint-disable-next-line no-control-regex
  name = name.replace(/[\u0000-\u001f\u007f<>:"|?*]/g, '_').replace(/\s+/g, ' ')
  name = name.replace(/^[.\s]+|[.\s]+$/g, '')
  if (!name) return 'file'
  const dot = name.lastIndexOf('.')
  let stem = dot > 0 ? name.slice(0, dot) : name
  let ext = dot > 0 ? name.slice(dot) : ''
  if (ext.length > 16) {
    stem = name
    ext = ''
  }
  if (RESERVED.test(stem)) stem = `_${stem}`
  return `${stem.slice(0, MAX_LENGTH - ext.length).replace(/[.\s]+$/, '') || 'file'}${ext}`
}

/** "photo.jpg", then "photo (1).jpg", "photo (2).jpg" and so on. */
export function numberedName(name: string, n: number): string {
  if (n <= 0) return name
  const dot = name.lastIndexOf('.')
  return dot > 0 ? `${name.slice(0, dot)} (${n})${name.slice(dot)}` : `${name} (${n})`
}
