import { useEffect, useRef, useState, type RefObject } from 'react'

/**
 * Accepts dropped files anywhere inside the closest `selector` ancestor of `ref`.
 * Returns true while files are dragged over it.
 */
export function useFileDrop(
  ref: RefObject<HTMLElement | null>,
  selector: string,
  onFiles: (files: File[]) => void,
): boolean {
  const [dragging, setDragging] = useState(false)
  const latest = useRef(onFiles)
  useEffect(() => {
    latest.current = onFiles
  })

  useEffect(() => {
    const zone = ref.current?.closest<HTMLElement>(selector)
    if (!zone) return
    // Entering a child fires before leaving its parent, so count instead of toggling.
    let depth = 0
    const step = (delta: number) => (event: DragEvent) => {
      if (!event.dataTransfer?.types.includes('Files')) return
      depth = Math.max(0, depth + delta)
      setDragging(depth > 0)
    }
    const enter = step(1)
    const leave = step(-1)
    const over = (event: DragEvent): void => event.preventDefault()
    const drop = (event: DragEvent): void => {
      event.preventDefault()
      depth = 0
      setDragging(false)
      latest.current([...(event.dataTransfer?.files ?? [])])
    }
    zone.addEventListener('dragenter', enter)
    zone.addEventListener('dragleave', leave)
    zone.addEventListener('dragover', over)
    zone.addEventListener('drop', drop)
    return () => {
      zone.removeEventListener('dragenter', enter)
      zone.removeEventListener('dragleave', leave)
      zone.removeEventListener('dragover', over)
      zone.removeEventListener('drop', drop)
    }
  }, [ref, selector])

  return dragging
}
