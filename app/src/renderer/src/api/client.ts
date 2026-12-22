import type { StreamEvent } from './types'

export type { AtriumClient } from './http'

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

export type StreamStatus = 'connecting' | 'open' | 'closed'

export interface StreamHandlers {
  onEvent: (event: StreamEvent) => void
  onStatus: (status: StreamStatus) => void
}

export interface StreamHandle {
  close: () => void
}
