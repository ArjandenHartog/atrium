export type SoundId = 'soft' | 'pop' | 'bell' | 'none'

export const SOUNDS: { id: SoundId; label: string }[] = [
  { id: 'soft', label: 'Soft' },
  { id: 'pop', label: 'Pop' },
  { id: 'bell', label: 'Bell' },
  { id: 'none', label: 'No sound' },
]

/** Notes of each sound: frequency in Hz, start and length in seconds. */
const NOTES: Record<Exclude<SoundId, 'none'>, [number, number, number][]> = {
  soft: [
    [587, 0, 0.22],
    [880, 0.09, 0.32],
  ],
  pop: [[440, 0, 0.09]],
  bell: [
    [1319, 0, 0.7],
    [1976, 0, 0.45],
  ],
}

const RATE = 22_050
/** Notifications closer together than this share one sound. */
const MIN_GAP_MS = 250

const players = new Map<SoundId, HTMLAudioElement>()
let lastPlayed = 0

/** The tones as a 16 bit mono WAV: each note fades in fast and out slowly. */
export function renderSound(notes: [number, number, number][]): Uint8Array<ArrayBuffer> {
  const seconds = Math.max(...notes.map(([, at, length]) => at + length))
  const count = Math.ceil(seconds * RATE)
  const bytes = new Uint8Array(44 + count * 2)
  const view = new DataView(bytes.buffer)
  const ascii = (at: number, text: string): void => {
    for (let i = 0; i < text.length; i += 1) bytes[at + i] = text.charCodeAt(i)
  }
  ascii(0, 'RIFF')
  view.setUint32(4, 36 + count * 2, true)
  ascii(8, 'WAVEfmt ')
  view.setUint32(16, 16, true)
  view.setUint16(20, 1, true)
  view.setUint16(22, 1, true)
  view.setUint32(24, RATE, true)
  view.setUint32(28, RATE * 2, true)
  view.setUint16(32, 2, true)
  view.setUint16(34, 16, true)
  ascii(36, 'data')
  view.setUint32(40, count * 2, true)
  const attack = 0.012
  for (let i = 0; i < count; i += 1) {
    let value = 0
    for (const [frequency, at, length] of notes) {
      const t = i / RATE - at
      if (t < 0 || t >= length) continue
      const volume =
        t < attack
          ? 0.0001 * 1200 ** (t / attack)
          : 0.12 * (1 / 1200) ** ((t - attack) / (length - attack))
      value += volume * Math.sin(2 * Math.PI * frequency * t)
    }
    view.setInt16(44 + i * 2, Math.round(value * 32_767), true)
  }
  return bytes
}

/**
 * Plays a short synthesized tone, so no sound files are needed. An audio element and not an
 * AudioContext: creating a context waits for the audio device and froze the window for 300 ms.
 */
export function playSound(id: SoundId): void {
  if (id === 'none') return
  const now = performance.now()
  if (lastPlayed && now - lastPlayed < MIN_GAP_MS) return
  lastPlayed = now
  let player = players.get(id)
  if (!player) {
    player = new Audio(
      URL.createObjectURL(new Blob([renderSound(NOTES[id])], { type: 'audio/wav' })),
    )
    players.set(id, player)
  }
  player.currentTime = 0
  void player.play().catch(() => undefined)
}
