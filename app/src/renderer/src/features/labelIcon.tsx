import type { Label } from '@/api/types'
import { LabelIcon as LabelGlyph } from '@/components/LabelIcon'

/** A label's shared icon, in the label's own colour. */
export function LabelIcon({
  label,
  size = 16,
}: {
  label: Pick<Label, 'icon' | 'color'>
  size?: number
}) {
  return (
    <span className="label-glyph" style={{ color: label.color, display: 'inline-flex' }}>
      <LabelGlyph name={label.icon} size={size} />
    </span>
  )
}
