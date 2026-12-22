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

let context: AudioContext | null = null

/** Plays a short synthesized tone, so no sound files are needed. */
export function playSound(id: SoundId): void {
  if (id === 'none') return
  context ??= new AudioContext()
  void context.resume()
  const start = context.currentTime + 0.01
  for (const [frequency, at, length] of NOTES[id]) {
    const tone = context.createOscillator()
    const volume = context.createGain()
    tone.type = 'sine'
    tone.frequency.value = frequency
    volume.gain.setValueAtTime(0.0001, start + at)
    volume.gain.exponentialRampToValueAtTime(0.12, start + at + 0.012)
    volume.gain.exponentialRampToValueAtTime(0.0001, start + at + length)
    tone.connect(volume).connect(context.destination)
    tone.start(start + at)
    tone.stop(start + at + length)
  }
}
