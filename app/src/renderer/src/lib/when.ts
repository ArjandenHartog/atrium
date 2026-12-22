const MINUTE = 60_000
const HOUR = 60 * MINUTE

const DAYS = ['sunday', 'monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday']
const MONTHS = ['jan', 'feb', 'mar', 'apr', 'may', 'jun', 'jul', 'aug', 'sep', 'oct', 'nov', 'dec']
const UNITS: Record<string, number> = { m: MINUTE, h: HOUR, d: 24 * HOUR, w: 7 * 24 * HOUR }
const MORNING = 9
const EVENING = 20

const DUTCH: [RegExp, string][] = [
  [/\b(over|in) (een|1) half uur\b|^half uur$/g, 'half an h'],
  [/\banderhalf uur\b/g, '1.5 h'],
  [/\bover (?=\d|een\b)/g, 'in '],
  [/^(in )?een (?=uur|minuut|dag|week)/g, '$11 '],
  [/^(in \d+(?:[.,]\d+)?|\d+(?:[.,]\d+)? (?=uren)) ?(uur|uren|u)$/g, '$1 h'],
  [/\b(minuut|minuten)\b/g, 'm'],
  [/\bdag(en)?\b/g, 'd'],
  [/^((?:in )?\d+) we(ek|ken)$/g, '$1 w'],
  [/\b(?:om )?half (\d{1,2})\b/g, 'half $1'],
  [/\b(\d{1,2})[:.](\d{2}) ?(uur|u)\b/g, '$1:$2'],
  [/\b(\d{1,2}) ?(uur|u)\b/g, '$1:00'],
  [/\bom\b/g, 'at'],
  [/\bovermorgen/g, 'day after tomorrow '],
  [/\bmorgen ?(vroeg|ochtend|morgen)\b/g, 'tomorrow morning'],
  [/\bmorgen/g, 'tomorrow '],
  [/\bvanavond\b/g, 'tonight'],
  [/\bvandaag\b/g, 'today'],
  [/avond\b/g, 'evening'],
  [/\bochtend\b/g, 'morning'],
  [/\b(volgende|komende|aanstaande|deze|dit|op)\b/g, ''],
  [/\bzo(ndag)?\b/g, 'sunday'],
  [/\bma(andag)?\b/g, 'monday'],
  [/\bdi(nsdag)?\b/g, 'tuesday'],
  [/\bwo(ensdag)?\b/g, 'wednesday'],
  [/\bdo(nderdag)?\b/g, 'thursday'],
  [/\bvr(ijdag)?\b/g, 'friday'],
  [/\bza(terdag)?\b/g, 'saturday'],
  [/\b(maart|mrt)\b/g, 'mar'],
  [/\bmei\b/g, 'may'],
  [/\bokt(ober)?\b/g, 'oct'],
]

/** Dutch words become the English ones below; English text stays as it is. */
function fromDutch(input: string): string {
  let text = input
  for (const [from, to] of DUTCH) text = text.replace(from, to)
  // "half 3" is half past two.
  text = text.replace(/\bhalf (\d{1,2})\b/g, (all, h: string) => {
    const hour = Number(h)
    return hour >= 1 && hour <= 24 ? `${hour - 1}:30` : all
  })
  return text.replace(/\s+/g, ' ').trim()
}

/** Reads a time such as "14:30", "9am" or "at 7 pm" as minutes after midnight. */
function readClock(text: string): { minutes: number; rest: string } | null {
  const match =
    /(?:^|\s)(?:at\s+)?(\d{1,2})[:.](\d{2})\s*(am|pm)?(?=\s|$)/.exec(text) ??
    /(?:^|\s)(?:at\s+)?(\d{1,2})()\s*(am|pm)(?=\s|$)/.exec(text) ??
    /(?:^|\s)at\s+(\d{1,2})()()(?=\s|$)/.exec(text)
  if (!match) return null
  let hour = Number(match[1])
  const minute = Number(match[2] || 0)
  if (match[3]) {
    if (hour < 1 || hour > 12) return null
    hour = (hour % 12) + (match[3] === 'pm' ? 12 : 0)
  }
  if (hour > 23 || minute > 59) return null
  return { minutes: hour * 60 + minute, rest: text.replace(match[0], ' ').trim() }
}

/**
 * Turns what people type into a moment: "tomorrow 9am", "in 2 hours", "fri 14:00",
 * "24 dec", "2026-12-31 18:00", or the same in Dutch ("vrijdag 9 uur"). Returns null when it is not clear or already past.
 */
export function parseWhen(input: string, now: number): number | null {
  const text = fromDutch(input.toLowerCase().replace(/,/g, ' ').replace(/\s+/g, ' ').trim())
  if (!text) return null

  const relative =
    /^(?:in\s+)?(\d+(?:\.\d+)?|an?|half an)\s*(m|h|d|w)(?:in(?:ute)?s?|(?:ou)?rs?|ays?|eeks?)?$/.exec(
      text,
    )
  if (relative) {
    const word = relative[1] as string
    const amount = word === 'half an' ? 0.5 : word.startsWith('a') ? 1 : Number(word)
    const at = now + amount * (UNITS[relative[2] as string] ?? 0)
    return amount > 0 ? Math.round(at / MINUTE) * MINUTE : null
  }

  const clock = readClock(text)
  const words = (clock?.rest ?? text).replace(/\b(on|next|this|at)\b/g, ' ').trim()
  const day = new Date(now)
  day.setHours(0, 0, 0, 0)
  let hour = MORNING
  let rollDay = false

  const weekday = words.length >= 3 ? DAYS.findIndex((d) => d.startsWith(words)) : -1
  const numeric = /^(\d{4})-(\d{1,2})-(\d{1,2})$/.exec(words)
  const short = /^(\d{1,2})[/-](\d{1,2})$/.exec(words)
  const named = /^(\d{1,2})\s*([a-z]{3,9})$/.exec(words) ?? /^([a-z]{3,9})\s*(\d{1,2})$/.exec(words)

  const setDate = (month: number, date: number, year?: number): boolean => {
    if (month < 0 || month > 11 || date < 1 || date > 31) return false
    day.setFullYear(year ?? day.getFullYear(), month, date)
    if (day.getMonth() !== month) return false
    if (year === undefined && day.getTime() + 24 * HOUR <= now) {
      day.setFullYear(day.getFullYear() + 1)
    }
    return true
  }

  if (words === '' || words === 'today') {
    if (!clock) return null
    rollDay = words === ''
  } else if (words === 'tonight' || words === 'evening') {
    hour = EVENING
  } else if (/^(tomorrow|tmr|tmrw|tom)( (morning|evening))?$/.test(words)) {
    day.setDate(day.getDate() + 1)
    if (words.endsWith('evening')) hour = EVENING
  } else if (/^day after tomorrow( (morning|evening))?$/.test(words)) {
    day.setDate(day.getDate() + 2)
    if (words.endsWith('evening')) hour = EVENING
  } else if (words === 'week') {
    day.setDate(day.getDate() + ((8 - day.getDay()) % 7 || 7))
  } else if (words === 'weekend') {
    day.setDate(day.getDate() + ((6 - day.getDay() + 7) % 7 || 7))
  } else if (weekday >= 0) {
    day.setDate(day.getDate() + ((weekday - day.getDay() + 7) % 7 || 7))
  } else if (numeric) {
    if (!setDate(Number(numeric[2]) - 1, Number(numeric[3]), Number(numeric[1]))) return null
  } else if (short) {
    if (!setDate(Number(short[2]) - 1, Number(short[1]))) return null
  } else if (named) {
    const [a, b] = [named[1] as string, named[2] as string]
    const [date, month] = /^\d/.test(a) ? [a, b] : [b, a]
    if (!setDate(MONTHS.indexOf(month.slice(0, 3)), Number(date))) return null
  } else {
    return null
  }

  const minutes = clock?.minutes ?? hour * 60
  day.setHours(Math.floor(minutes / 60), minutes % 60, 0, 0)
  if (rollDay && day.getTime() <= now) day.setDate(day.getDate() + 1)
  return day.getTime() > now ? day.getTime() : null
}
