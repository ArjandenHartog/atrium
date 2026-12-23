/** The parts of speech recognition that need no model, so they can be tested. */

export const SAMPLE_RATE = 16_000
/** The model takes minutes at once, but its memory grows with the square of that. */
const MAX_PART = 30 * SAMPLE_RATE
const MIN_PART = 20 * SAMPLE_RATE
const WINDOW = SAMPLE_RATE / 10

/** Cuts a long recording where it is most quiet, so no word is cut in two. */
export function splitAtSilence(samples: Float32Array): Float32Array[] {
  const parts: Float32Array[] = []
  let from = 0
  while (samples.length - from > MAX_PART) {
    let cut = from + MAX_PART
    let quietest = Infinity
    for (let at = from + MIN_PART; at + WINDOW <= from + MAX_PART; at += WINDOW) {
      let loud = 0
      for (let i = at; i < at + WINDOW; i++) loud += samples[i]! * samples[i]!
      if (loud < quietest) {
        quietest = loud
        cut = at + WINDOW / 2
      }
    }
    parts.push(samples.subarray(from, cut))
    from = cut
  }
  parts.push(samples.subarray(from))
  return parts
}

/** One piece of a word per line, followed by its number. The last one means "nothing here". */
export const parseVocab = (file: string): string[] =>
  file
    .trimEnd()
    .split('\n')
    .map((line) => line.slice(0, line.lastIndexOf(' ')))

export const joinPieces = (pieces: string[]): string =>
  pieces
    .filter((piece) => !/^<.*>$/.test(piece))
    .join('')
    .replaceAll('▁', ' ')
    .trim()

/** Which piece comes next at a moment in the recording, and how many moments to go on. */
export interface Step<S> {
  scores: Float32Array
  state: S
}

/** More pieces than this in one moment is the model repeating itself. */
const MAX_PER_FRAME = 10

/**
 * Walks through a recording with a transducer model (TDT): the first `blank + 1` scores are for the
 * pieces, the rest for how far to go on.
 */
export async function walk<S>(
  frames: number,
  blank: number,
  start: S,
  next: (frame: number, last: number, state: S) => Promise<Step<S>>,
): Promise<number[]> {
  const found: number[] = []
  let state = start
  let last = blank
  let here = 0
  for (let frame = 0; frame < frames;) {
    const step = await next(frame, last, state)
    const piece = highest(step.scores, 0, blank + 1)
    let ahead = highest(step.scores, blank + 1, step.scores.length)
    if (piece !== blank) {
      found.push(piece)
      last = piece
      state = step.state
      here += 1
    }
    if (ahead === 0 && (piece === blank || here >= MAX_PER_FRAME)) ahead = 1
    if (ahead > 0) here = 0
    frame += ahead
  }
  return found
}

function highest(scores: Float32Array, from: number, to: number): number {
  let best = from
  for (let i = from + 1; i < to; i++) if (scores[i]! > scores[best]!) best = i
  return best - from
}
