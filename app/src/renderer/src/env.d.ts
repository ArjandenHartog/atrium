/// <reference types="vite/client" />
import type { AtriumBridge } from '@shared/ipc'

declare global {
  interface Window {
    /** Absent when the renderer runs in a plain browser (npm run dev:web). */
    atrium?: AtriumBridge
  }
}
