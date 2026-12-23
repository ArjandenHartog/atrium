import { createWriteStream } from 'node:fs'
import { app, net, type Session } from 'electron'
import { proxyLogin } from './proxy'

export const userAgent = (): string => `Atrium/${app.getVersion()}`

export interface DownloadOptions {
  file?: string
  limit: number
  progress?: (bytes: number, total: number) => void
  signal?: AbortSignal
}

/** Streams a file from the internet to disk, or returns it as text when no file is given. */
export function downloadTo(ses: Session, url: string, options: DownloadOptions): Promise<string> {
  return new Promise((resolve, reject) => {
    const request = net.request({ url, session: ses, redirect: 'follow' })
    request.setHeader('User-Agent', userAgent())
    const out = options.file ? createWriteStream(options.file, { flags: 'wx' }) : null
    const text: Buffer[] = []
    let size = 0
    let idle: NodeJS.Timeout | null = null
    const stop = (): void => fail(new Error('The download was stopped.'))
    const fail = (error: Error): void => {
      if (idle) clearTimeout(idle)
      options.signal?.removeEventListener('abort', stop)
      request.abort()
      out?.destroy()
      reject(error)
    }
    const alive = (): void => {
      if (idle) clearTimeout(idle)
      idle = setTimeout(() => fail(new Error('The download stalled.')), 60_000)
    }
    out?.on('error', fail)
    request.on('login', (authInfo, callback) => {
      const login = proxyLogin(authInfo)
      if (login) callback(login.user, login.password)
      else callback()
    })
    request.on('error', fail)
    request.on('response', (response) => {
      if (response.statusCode !== 200) return fail(new Error(`Status ${response.statusCode}`))
      const total = Number([response.headers['content-length']].flat()[0]) || 0
      response.on('data', (chunk: Buffer) => {
        if (options.signal?.aborted) return
        alive()
        size += chunk.length
        if (size > options.limit) return fail(new Error('The download is too large.'))
        if (out) out.write(chunk)
        else text.push(chunk)
        options.progress?.(size, total)
      })
      response.on('error', (error: Error) => fail(error))
      response.on('aborted', () => fail(new Error('The connection was cut off.')))
      response.on('end', () => {
        if (idle) clearTimeout(idle)
        options.signal?.removeEventListener('abort', stop)
        const done = (): void => resolve(Buffer.concat(text).toString('utf8'))
        if (out) out.end(done)
        else done()
      })
    })
    if (options.signal?.aborted) return stop()
    options.signal?.addEventListener('abort', stop)
    alive()
    request.end()
  })
}
