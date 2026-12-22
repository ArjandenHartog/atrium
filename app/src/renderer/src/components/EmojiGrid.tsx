import { Search } from 'lucide-react'
import { useEffect, useMemo, useRef, useState, type KeyboardEvent } from 'react'
import { QUICK_REACTIONS } from '@/lib/app'
import {
  loadEmoji,
  recentEmoji,
  rememberEmoji,
  searchEmoji,
  setSkinTone,
  skinTone,
  withSkin,
  type EmojiData,
  type EmojiEntry,
} from '@/lib/emoji'

const COLUMNS = 8
const TONE_SWATCHES = ['#f5c518', '#f7d7b5', '#e2b98f', '#c48e63', '#8d5a36', '#4b3022']

interface Props {
  onPick: (emoji: string) => void
  /** A row of the six usual reactions on top, for reacting to a message. */
  quick?: boolean
}

/** The emoji picker: search, categories, recents and a skin tone. Its data loads on first use. */
export function EmojiGrid({ onPick, quick = false }: Props) {
  const [data, setData] = useState<EmojiData | null>(null)
  const [failed, setFailed] = useState(false)
  const [query, setQuery] = useState('')
  const [tone, setTone] = useState(skinTone)
  const [toneOpen, setToneOpen] = useState(false)
  const [active, setActive] = useState('recent')
  const [recent] = useState(recentEmoji)
  const scroller = useRef<HTMLDivElement>(null)
  const search = useRef<HTMLInputElement>(null)

  useEffect(() => {
    let alive = true
    loadEmoji().then(
      (loaded) => alive && setData(loaded),
      () => alive && setFailed(true),
    )
    return () => {
      alive = false
    }
  }, [])

  // The surrounding menu focuses its first button; the search field is the better start.
  useEffect(() => {
    let tries = 0
    const timer = window.setInterval(() => {
      const field = search.current
      const at = document.activeElement
      tries += 1
      if (!field || tries > 15 || at === field || at?.closest('.emoji-scroll')) {
        if (tries > 15 || at === field || at?.closest('.emoji-scroll')) window.clearInterval(timer)
        return
      }
      field.focus({ preventScroll: true })
    }, 80)
    return () => window.clearInterval(timer)
  }, [data])

  const results = useMemo(
    () => (data && query.trim() ? searchEmoji(data, query) : null),
    [data, query],
  )

  const pick = (emoji: string): void => {
    rememberEmoji(emoji)
    onPick(emoji)
  }

  const jump = (id: string): void => {
    const box = scroller.current
    const target = box?.querySelector<HTMLElement>(`[data-section="${id}"]`)
    if (box && target) box.scrollTo({ top: target.offsetTop - box.offsetTop, behavior: 'smooth' })
    setActive(id)
  }

  const onScroll = (): void => {
    const box = scroller.current
    if (!box) return
    const sections = [...box.querySelectorAll<HTMLElement>('[data-section]')]
    const here = sections.findLast((s) => s.offsetTop - box.offsetTop <= box.scrollTop + 12)
    if (here?.dataset.section) setActive(here.dataset.section)
  }

  const onGridKey = (event: KeyboardEvent<HTMLDivElement>): void => {
    const step = { ArrowRight: 1, ArrowLeft: -1, ArrowDown: COLUMNS, ArrowUp: -COLUMNS }[event.key]
    if (step === undefined) return
    const cells = [...(scroller.current?.querySelectorAll<HTMLElement>('.emoji-cell') ?? [])]
    const index = cells.indexOf(document.activeElement as HTMLElement)
    if (index < 0) return
    event.preventDefault()
    event.stopPropagation()
    const next = cells[index + step]
    if (next) next.focus()
    else if (step < 0) search.current?.focus()
  }

  const chooseTone = (next: number): void => {
    setTone(next)
    setSkinTone(next)
    setToneOpen(false)
  }

  const cell = (entry: EmojiEntry): React.ReactNode => {
    const emoji = withSkin(entry, tone)
    return (
      <button
        type="button"
        key={entry.emoji}
        className="emoji-cell"
        title={entry.label}
        aria-label={entry.label}
        onClick={() => pick(emoji)}
      >
        {emoji}
      </button>
    )
  }

  return (
    <div className="emoji-picker">
      {quick && (
        <div className="emoji-quick">
          {QUICK_REACTIONS.map((e) => (
            <button type="button" key={e} aria-label={`React with ${e}`} onClick={() => pick(e)}>
              {e}
            </button>
          ))}
        </div>
      )}
      <div className="emoji-top">
        <label className="emoji-search">
          <Search size={14} aria-hidden="true" />
          <input
            ref={search}
            data-autofocus
            type="text"
            value={query}
            placeholder="Search emoji"
            aria-label="Search emoji"
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'ArrowDown') {
                e.preventDefault()
                e.stopPropagation()
                scroller.current?.querySelector<HTMLElement>('.emoji-cell')?.focus()
              } else if (e.key === 'Enter' && results?.[0]) {
                e.preventDefault()
                pick(withSkin(results[0], tone))
              }
            }}
          />
        </label>
        <button
          type="button"
          className="emoji-tone"
          aria-label="Skin tone"
          aria-expanded={toneOpen}
          title="Skin tone"
          onClick={() => setToneOpen((o) => !o)}
        >
          <span style={{ background: TONE_SWATCHES[tone] }} />
        </button>
      </div>
      {toneOpen && (
        <div className="emoji-tones" role="group" aria-label="Skin tone">
          {TONE_SWATCHES.map((color, i) => (
            <button
              type="button"
              key={color}
              aria-label={i === 0 ? 'Default' : `Tone ${i}`}
              aria-pressed={tone === i}
              onClick={() => chooseTone(i)}
            >
              <span style={{ background: color }} />
            </button>
          ))}
        </div>
      )}
      {data && !results && (
        <div className="emoji-tabs" role="group" aria-label="Categories">
          {recent.length > 0 && (
            <button
              type="button"
              aria-label="Recent"
              title="Recent"
              aria-pressed={active === 'recent'}
              onClick={() => jump('recent')}
            >
              🕘
            </button>
          )}
          {data.groups.map((g) => (
            <button
              type="button"
              key={g.key}
              aria-label={g.name}
              title={g.name}
              aria-pressed={active === g.key}
              onClick={() => jump(g.key)}
            >
              {g.icon}
            </button>
          ))}
        </div>
      )}
      <div className="emoji-scroll scroll" ref={scroller} onScroll={onScroll} onKeyDown={onGridKey}>
        {failed ? (
          <p className="emoji-note">Could not load the emoji list. Close this and try again.</p>
        ) : !data ? (
          <span className="spinner emoji-loading" role="status" aria-label="Loading emoji" />
        ) : results ? (
          results.length === 0 ? (
            <p className="emoji-note">No emoji for “{query.trim()}”.</p>
          ) : (
            <div className="emoji-grid">{results.map(cell)}</div>
          )
        ) : (
          <>
            {recent.length > 0 && (
              <section data-section="recent">
                <h3>Recent</h3>
                <div className="emoji-grid">
                  {recent.map((e) => (
                    <button
                      type="button"
                      key={e}
                      className="emoji-cell"
                      aria-label={e}
                      onClick={() => pick(e)}
                    >
                      {e}
                    </button>
                  ))}
                </div>
              </section>
            )}
            {data.groups.map((g) => (
              <section key={g.key} data-section={g.key}>
                <h3>{g.name}</h3>
                <div className="emoji-grid">{g.entries.map(cell)}</div>
              </section>
            ))}
          </>
        )}
      </div>
    </div>
  )
}
