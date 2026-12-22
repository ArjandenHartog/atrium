import { Pause, Play, TextQuote } from 'lucide-react'
import { useEffect, useMemo, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import { transcribe } from '@/lib/ai'
import { getClient } from '@/api/session'
import { useStore } from '@/store'
import { clamp, formatDuration } from './format'
import { useSecret } from './hooks'

const BARS = 44
const SPEEDS = [1, 1.5, 2]

/** Only one voice message plays at a time. */
let playing: HTMLAudioElement | null = null

/** Squeezes the loudness samples of the core (0 to 1024) into the bars that fit. */
export function barsOf(waveform: number[] | undefined): number[] {
  if (!waveform || waveform.length === 0) return []
  const count = BARS
  return Array.from({ length: count }, (_, i) => {
    const from = Math.floor((i * waveform.length) / count)
    const to = Math.max(from + 1, Math.floor(((i + 1) * waveform.length) / count))
    const part = waveform.slice(from, to)
    return clamp(Math.max(...part) / 1024, 0.08, 1)
  })
}

interface Props {
  src: string
  /** Core media URL, when the audio can be turned into text. */
  mediaPath?: string
  waveform?: number[]
  durationMs?: number
  label?: string
  /** Show the transcribe button. */
  canTranscribe?: boolean
}

export function VoicePlayer({
  src,
  mediaPath,
  waveform,
  durationMs,
  label = 'Voice message',
  canTranscribe = true,
}: Props) {
  const audio = useRef<HTMLAudioElement>(null)
  const track = useRef<HTMLDivElement>(null)
  const [on, setOn] = useState(false)
  const [time, setTime] = useState(0)
  const [length, setLength] = useState(durationMs ? durationMs / 1000 : 0)
  const [speed, setSpeed] = useState(0)
  const [text, setText] = useState<{ state: 'busy' | 'done' | 'error'; value: string } | null>(null)
  const aiReady = useSecret('ai', canTranscribe && !!mediaPath)
  const bars = useMemo(() => barsOf(waveform), [waveform])
  const progress = length > 0 ? clamp(time / length, 0, 1) : 0

  useEffect(
    () => () => {
      if (playing === audio.current) playing = null
    },
    [],
  )

  const toggle = (): void => {
    const el = audio.current
    if (!el) return
    if (el.paused) {
      if (playing && playing !== el) playing.pause()
      playing = el
      el.playbackRate = SPEEDS[speed] ?? 1
      el.play().catch(() =>
        useStore.getState().showToast('Could not play this recording', { tone: 'error' }),
      )
    } else {
      el.pause()
    }
  }

  const seekTo = (fraction: number): void => {
    const el = audio.current
    if (!el || length <= 0) return
    el.currentTime = clamp(fraction, 0, 1) * length
    setTime(el.currentTime)
  }
  const seekAt = (event: PointerEvent<HTMLDivElement>): void => {
    const box = track.current?.getBoundingClientRect()
    if (box && box.width > 0) seekTo((event.clientX - box.left) / box.width)
  }

  const onKey = (event: KeyboardEvent): void => {
    const el = audio.current
    if (!el || length <= 0) return
    const step = { ArrowRight: 5, ArrowLeft: -5 }[event.key]
    if (step === undefined) return
    event.preventDefault()
    el.currentTime = clamp(el.currentTime + step, 0, length)
    setTime(el.currentTime)
  }

  const cycleSpeed = (): void => {
    const next = (speed + 1) % SPEEDS.length
    setSpeed(next)
    if (audio.current) audio.current.playbackRate = SPEEDS[next] ?? 1
  }

  const makeText = (): void => {
    if (!mediaPath) return
    if (text) {
      setText(null)
      return
    }
    setText({ state: 'busy', value: '' })
    transcribe(getClient().mediaUrl(mediaPath)).then(
      (value) => setText({ state: 'done', value: value.trim() || 'No speech found.' }),
      (error: unknown) =>
        setText({
          state: 'error',
          value: error instanceof Error ? error.message : 'Could not turn this into text.',
        }),
    )
  }

  const shown = on || time > 0 ? time : length

  return (
    <div className="voice">
      <audio
        ref={audio}
        src={src}
        preload="metadata"
        onPlay={() => setOn(true)}
        onPause={() => setOn(false)}
        onEnded={() => {
          setOn(false)
          setTime(0)
          if (audio.current) audio.current.currentTime = 0
        }}
        onTimeUpdate={(e) => setTime(e.currentTarget.currentTime)}
        onLoadedMetadata={(e) => {
          const d = e.currentTarget.duration
          if (Number.isFinite(d) && d > 0 && !durationMs) setLength(d)
        }}
      />
      <div className="voice-row">
        <button
          type="button"
          className="voice-play"
          aria-label={on ? `Pause ${label.toLowerCase()}` : `Play ${label.toLowerCase()}`}
          onClick={toggle}
        >
          {on ? <Pause size={16} fill="currentColor" /> : <Play size={16} fill="currentColor" />}
        </button>
        <div
          ref={track}
          className={`voice-track ${bars.length === 0 ? 'plain' : ''}`}
          role="slider"
          tabIndex={0}
          aria-label="Seek"
          aria-valuemin={0}
          aria-valuemax={Math.round(length)}
          aria-valuenow={Math.round(time)}
          aria-valuetext={`${formatDuration(time * 1000)} of ${formatDuration(length * 1000)}`}
          onPointerDown={(e) => {
            e.currentTarget.setPointerCapture(e.pointerId)
            seekAt(e)
          }}
          onPointerMove={(e) => e.buttons === 1 && seekAt(e)}
          onKeyDown={onKey}
        >
          {bars.length > 0 ? (
            bars.map((h, i) => (
              <i
                key={i}
                className={i / bars.length < progress ? 'played' : undefined}
                style={{ height: `${Math.round(h * 100)}%` }}
              />
            ))
          ) : (
            <span className="voice-line">
              <span style={{ width: `${progress * 100}%` }} />
            </span>
          )}
        </div>
        <span className="voice-time">{formatDuration(shown * 1000)}</span>
        <button
          type="button"
          className="voice-speed"
          aria-label={`Speed ${SPEEDS[speed]}x, change`}
          onClick={cycleSpeed}
        >
          {SPEEDS[speed]}x
        </button>
        {aiReady && (
          <button
            type="button"
            className="voice-speed"
            aria-label={text ? 'Hide text' : 'Turn into text'}
            aria-pressed={!!text}
            title="Turn into text"
            onClick={makeText}
          >
            <TextQuote size={14} />
          </button>
        )}
      </div>
      {text && (
        <p
          className={`voice-text ${text.state}`}
          role={text.state === 'error' ? 'alert' : undefined}
        >
          {text.state === 'busy' ? 'Listening…' : text.value}
        </p>
      )}
    </div>
  )
}
