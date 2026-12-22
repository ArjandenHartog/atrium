/**
 * Bidirectional control characters can make a file name read backwards ("photo\u202Egpj.exe"
 * looks like "photoexe.jpg"). Names are shown and saved without them.
 */
const BIDI = /[\u200E\u200F\u061C\u202A-\u202E\u2066-\u2069]/g

export function stripBidi(text: string): string {
  return text.replace(BIDI, '')
}
