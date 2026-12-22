import { td } from '@/lib/i18n'
import { CircleAlert } from 'lucide-react'
import { useEffect, useState, type ReactNode } from 'react'
import type { SettingsSection } from '@/store/types'

/** What the search finds. Every `id` is also the id of a row on its page. */
export interface SettingEntry {
  id: string
  section: SettingsSection
  title: string
  words?: string
}

export const SECTION_TITLES: Record<SettingsSection, string> = {
  accounts: 'Accounts',
  sync: 'Account and sync',
  appearance: 'Appearance',
  privacy: 'Privacy',
  notifications: 'Notifications',
  writing: 'Writing',
  labels: 'Labels',
  shortcuts: 'Shortcuts',
  extras: 'Extras',
  system: 'System',
  about: 'About',
}

export function Group({ title, children }: { title?: string; children: ReactNode }) {
  return (
    <section className="sgroup">
      {title && <h3 className="section-label">{title}</h3>}
      <div className="srows">{children}</div>
    </section>
  )
}

interface RowProps {
  id?: string
  title: string
  hint?: ReactNode
  children?: ReactNode
  /** Puts the control under the text, for wide controls. */
  stacked?: boolean
}

export function Row({ id, title, hint, children, stacked }: RowProps) {
  return (
    <div className={`srow${stacked ? ' stacked' : ''}`} id={id ? `s-${id}` : undefined}>
      <div className="srow-text">
        <b>{title}</b>
        {hint && <span>{hint}</span>}
      </div>
      {children && <div className="srow-control">{children}</div>}
    </div>
  )
}

export function Switch({
  id,
  title,
  hint,
  checked,
  disabled,
  onChange,
}: {
  id?: string
  title: string
  hint?: ReactNode
  checked: boolean
  disabled?: boolean
  onChange: (value: boolean) => void
}) {
  return (
    <label className="srow toggle" id={id ? `s-${id}` : undefined}>
      <span className="srow-text">
        <b>{title}</b>
        {hint && <span>{hint}</span>}
      </span>
      <input
        type="checkbox"
        role="switch"
        checked={checked}
        disabled={disabled}
        onChange={(e) => onChange(e.target.checked)}
      />
    </label>
  )
}

export function Segmented<T extends string | number>({
  label,
  value,
  options,
  onChange,
}: {
  label: string
  value: T
  options: { value: T; label: string }[]
  onChange: (value: T) => void
}) {
  return (
    <div className="segmented" role="group" aria-label={label}>
      {options.map((o) => (
        <button
          key={String(o.value)}
          type="button"
          aria-pressed={value === o.value}
          onClick={() => onChange(o.value)}
        >
          {o.label}
        </button>
      ))}
    </div>
  )
}

export function Problem({ text }: { text: string }) {
  return (
    <p className="sproblem" role="alert">
      <CircleAlert size={14} aria-hidden="true" /> {td(text)}
    </p>
  )
}

/** A text setting that saves on Enter or when you leave the field. */
export function TextSetting({
  id,
  title,
  hint,
  value,
  placeholder,
  validate,
  onCommit,
  type = 'text',
}: {
  id?: string
  title: string
  hint?: ReactNode
  value: string
  placeholder?: string
  validate?: (value: string) => string | null
  onCommit: (value: string) => void
  type?: string
}) {
  const [text, setText] = useState(value)
  const [error, setError] = useState<string | null>(null)
  useEffect(() => setText(value), [value])
  const commit = (): void => {
    const next = text.trim()
    if (next === value) return setError(null)
    const problem = validate?.(next) ?? null
    setError(problem)
    if (!problem) onCommit(next)
  }
  return (
    <Row id={id} title={title} hint={hint} stacked>
      <input
        className="input"
        type={type}
        value={text}
        placeholder={placeholder}
        spellCheck={false}
        aria-invalid={!!error}
        aria-label={title}
        onChange={(e) => setText(e.target.value)}
        onBlur={commit}
        onKeyDown={(e) => e.key === 'Enter' && (e.preventDefault(), commit())}
      />
      {error && <Problem text={error} />}
    </Row>
  )
}

export const hasBridge = (name: keyof NonNullable<typeof window.atrium>): boolean =>
  typeof window.atrium?.[name] === 'function'
