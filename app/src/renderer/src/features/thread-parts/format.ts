import { dayDiff, formatClock } from '@/lib/time'

const weekday = new Intl.DateTimeFormat('en-GB', { weekday: 'long' })
const dayMonth = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'long' })
const full = new Intl.DateTimeFormat('en-GB', {
  weekday: 'long',
  day: 'numeric',
  month: 'long',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

/** "today 15:30", "tomorrow 09:00", "Monday 09:00", "12 March 09:00". */
export function whenShort(ts: number, now: number): string {
  const days = -dayDiff(ts, now)
  const time = formatClock(ts)
  if (days <= 0) return `today ${time}`
  if (days === 1) return `tomorrow ${time}`
  if (days < 7) return `${weekday.format(ts)} ${time}`
  return `${dayMonth.format(ts)} ${time}`
}

export const fullDate = (ts: number): string => full.format(ts)

/** 83000 gives "1:23". */
export function formatDuration(ms: number): string {
  const total = Math.max(0, Math.round(ms / 1000))
  const minutes = Math.floor(total / 60)
  const seconds = String(total % 60).padStart(2, '0')
  return `${minutes}:${seconds}`
}

export const clamp = (value: number, min: number, max: number): number =>
  Math.min(max, Math.max(min, value))

/** The first words of a name, for "Message Sanne". */
export const firstName = (name: string): string => name.trim().split(/\s+/)[0] ?? name
