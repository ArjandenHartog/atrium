import { useEffect } from 'react'
import { useStore } from '@/store'
import { CommandPalette } from './CommandPalette'
import { Dialogs } from './Dialogs'
import { Viewer } from './Viewer'

export function Overlays() {
  const palette = useStore((s) => s.paletteOpen)
  const viewer = useStore((s) => s.lightbox !== null)
  return (
    <>
      <Dialogs />
      {palette && <CommandPalette />}
      {viewer && <Viewer />}
      <ToastView />
    </>
  )
}

const TOAST_MS = 5000

function ToastView() {
  const toast = useStore((s) => s.toast)
  const { dismissToast } = useStore.getState()
  useEffect(() => {
    if (!toast) return
    const timer = setTimeout(dismissToast, TOAST_MS)
    return () => clearTimeout(timer)
  }, [toast, dismissToast])
  const action = toast?.action ?? (toast?.undo && { label: 'Undo', run: toast.undo })
  return (
    <div role="status" aria-live="polite">
      {toast && (
        <div key={toast.id} className={`toast ${toast.tone}`}>
          <span>{toast.text}</span>
          {action && (
            <button
              onClick={() => {
                dismissToast()
                action.run()
              }}
            >
              {action.label}
            </button>
          )}
        </div>
      )}
    </div>
  )
}
