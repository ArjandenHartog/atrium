import { td } from '@/lib/i18n'
import { getClient } from '@/api/session'
import type { Attachment } from '@/api/types'
import { useStore } from '@/store'

/** Saves media through the desktop bridge, or as browser downloads when there is none. */
export async function saveAttachments(list: Pick<Attachment, 'url' | 'name'>[]): Promise<void> {
  const { showToast } = useStore.getState()
  // The desktop side only saves absolute media addresses of the core, not relative ones.
  const files = list.map((a) => ({ url: srcOf(a), name: a.name || 'file' }))
  const bridge = window.atrium
  if (bridge?.saveMedia && !files.some((f) => f.url.startsWith('blob:'))) {
    try {
      const saved = await bridge.saveMedia(files)
      if (saved !== null) showToast(saved === 1 ? 'Saved' : `Saved ${saved} files`)
      return
    } catch (error) {
      const reason =
        error instanceof Error
          ? error.message.replace(/^Error invoking remote method '[^']*': (Error: )?/, '')
          : ''
      showToast(td(reason) || 'Could not save the file', { tone: 'error' })
      return
    }
  }
  for (const file of files) {
    const link = document.createElement('a')
    link.href = file.url
    link.download = file.name
    link.click()
  }
}

/** The address of a file; with a width (in CSS pixels) the core sends a thumbnail. */
export const srcOf = (a: Pick<Attachment, 'url'>, width?: number): string =>
  a.url.startsWith('blob:') ? a.url : getClient().mediaUrl(a.url, width)
