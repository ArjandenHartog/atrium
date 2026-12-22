import { join } from 'node:path'
import { app, safeStorage } from 'electron'
import type { SecretName } from '../shared/ipc'
import { readJson, writeJson } from './jsonFile'

const NAMES: readonly SecretName[] = ['ai', 'giphy']
const MAX_LENGTH = 4096

export function isSecretName(value: unknown): value is SecretName {
  return typeof value === 'string' && (NAMES as readonly string[]).includes(value)
}

/** On Linux without a keyring Electron falls back to a fixed key: that is not encryption. */
export async function canEncrypt(): Promise<boolean> {
  if (!(await safeStorage.isAsyncEncryptionAvailable())) return false
  const backend = safeStorage.getSelectedStorageBackend?.()
  return backend !== 'basic_text'
}

export const ENCRYPTION_UNAVAILABLE =
  'Your computer cannot keep secrets safe right now (no system keychain). Unlock or set up your keychain and try again.'

export async function encryptText(text: string): Promise<string> {
  if (!(await canEncrypt())) throw new Error(ENCRYPTION_UNAVAILABLE)
  return (await safeStorage.encryptStringAsync(text)).toString('base64')
}

export async function decryptText(stored: string): Promise<string | null> {
  try {
    return (await safeStorage.decryptStringAsync(Buffer.from(stored, 'base64'))).result
  } catch {
    return null
  }
}

type Stored = Partial<Record<SecretName, string>> & {
  /** The origin a key was saved for, kept in the clear next to the encrypted key. */
  origins?: Partial<Record<SecretName, string>>
}

/** API keys, encrypted by the operating system. They never go back to the renderer. */
export class Secrets {
  private cache: Stored | null = null
  private readonly file = join(app.getPath('userData'), 'secrets.json')

  private async load(): Promise<Stored> {
    if (this.cache) return this.cache
    const raw = await readJson(this.file)
    const stored: Stored = {}
    if (raw && typeof raw === 'object') {
      for (const name of NAMES) {
        const value = (raw as Record<string, unknown>)[name]
        if (typeof value === 'string' && value) stored[name] = value
      }
    }
    const origins = (raw as { origins?: unknown } | null)?.origins
    if (origins && typeof origins === 'object') {
      stored.origins = {}
      for (const name of NAMES) {
        const value = (origins as Record<string, unknown>)[name]
        if (typeof value === 'string' && value) stored.origins[name] = value
      }
    }
    this.cache = stored
    return stored
  }

  async has(name: SecretName): Promise<boolean> {
    const stored = (await this.load())[name]
    return !!stored && (await decryptText(stored)) !== null
  }

  /** Main process only. */
  async get(name: SecretName): Promise<string | null> {
    const stored = (await this.load())[name]
    return stored ? await decryptText(stored) : null
  }

  /** The origin this key was saved for, if any. */
  async origin(name: SecretName): Promise<string | null> {
    return (await this.load()).origins?.[name] ?? null
  }

  async set(name: SecretName, value: string, origin?: string): Promise<void> {
    const stored = await this.load()
    const text = value.trim()
    if (!text) {
      delete stored[name]
      if (stored.origins) delete stored.origins[name]
    } else {
      // eslint-disable-next-line no-control-regex
      if (text.length > MAX_LENGTH || /[\u0000-\u001f\u007f\s]/.test(text)) {
        throw new Error('That key looks wrong. Paste it again without spaces or line breaks.')
      }
      stored[name] = await encryptText(text)
      stored.origins = { ...stored.origins }
      if (origin) stored.origins[name] = origin
      else delete stored.origins[name]
    }
    try {
      await writeJson(this.file, stored)
    } catch (error) {
      this.cache = null
      throw error
    }
  }
}
