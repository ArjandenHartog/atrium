import { useCallback, useEffect, useRef, useState } from 'react'

export interface Recording {
  file: File
  durationMs: number
  waveform: number[]
}

const BARS = 48
const SAMPLE_MS = 80

/** Squeezes any number of loudness samples into the bars a voice message shows. */
export function toWaveform(levels: number[], bars = BARS): number[] {
  if (levels.length === 0) return []
  const peak = Math.max(...levels, 0.05)
  return Array.from({ length: Math.min(bars, levels.length) }, (_, i) => {
    const count = Math.min(bars, levels.length)
    const part = levels.slice(
      Math.floor((i * levels.length) / count),
      Math.max(Math.floor(((i + 1) * levels.length) / count), 1),
    )
    return Math.round((Math.max(...part, 0) / peak) * 1024)
  })
}

interface Session {
  recorder: MediaRecorder
  stream: MediaStream
  audio: AudioContext
  chunks: Blob[]
  levels: number[]
  timer: ReturnType<typeof setInterval>
  startedAt: number
}

export interface Recorder {
  active: boolean
  elapsed: number
  levels: number[]
  start: () => Promise<void>
  /** Ends the recording; null when nothing useful was recorded. */
  stop: () => Promise<Recording | null>
  cancel: () => void
}

export function useRecorder(): Recorder {
  const session = useRef<Session | null>(null)
  const [state, setState] = useState<{ elapsed: number; levels: number[] } | null>(null)

  const release = useCallback(() => {
    const s = session.current
    session.current = null
    setState(null)
    if (!s) return
    clearInterval(s.timer)
    s.stream.getTracks().forEach((t) => t.stop())
    void s.audio.close()
  }, [])

  const cancel = useCallback(() => {
    const s = session.current
    if (s && s.recorder.state !== 'inactive') {
      s.recorder.onstop = null
      s.recorder.stop()
    }
    release()
  }, [release])

  useEffect(() => cancel, [cancel])

  const start = useCallback(async () => {
    if (session.current) return
    const stream = await navigator.mediaDevices.getUserMedia({
      audio: { echoCancellation: true, noiseSuppression: true, channelCount: 1 },
    })
    const audio = new AudioContext()
    const analyser = audio.createAnalyser()
    analyser.fftSize = 1024
    audio.createMediaStreamSource(stream).connect(analyser)
    const samples = new Float32Array(analyser.fftSize)
    const recorder = new MediaRecorder(stream, {
      mimeType: 'audio/webm;codecs=opus',
      audioBitsPerSecond: 32_000,
    })
    const chunks: Blob[] = []
    const levels: number[] = []
    recorder.ondataavailable = (e) => e.data.size > 0 && chunks.push(e.data)
    recorder.start()
    const startedAt = Date.now()
    const timer = setInterval(() => {
      analyser.getFloatTimeDomainData(samples)
      let sum = 0
      for (const v of samples) sum += v * v
      levels.push(Math.min(1, Math.sqrt(sum / samples.length) * 4))
      setState({ elapsed: Date.now() - startedAt, levels: levels.slice(-BARS) })
    }, SAMPLE_MS)
    session.current = { recorder, stream, audio, chunks, levels, timer, startedAt }
    setState({ elapsed: 0, levels: [] })
  }, [])

  const stop = useCallback(async () => {
    const s = session.current
    if (!s) return null
    const durationMs = Date.now() - s.startedAt
    await new Promise<void>((resolve) => {
      s.recorder.onstop = () => resolve()
      s.recorder.stop()
    })
    release()
    if (durationMs < 500 || s.chunks.length === 0) return null
    const file = new File(s.chunks, 'voice-message.webm', { type: 'audio/webm' })
    return { file, durationMs, waveform: toWaveform(s.levels) }
  }, [release])

  return {
    active: state !== null,
    elapsed: state?.elapsed ?? 0,
    levels: state?.levels ?? [],
    start,
    stop,
    cancel,
  }
}
