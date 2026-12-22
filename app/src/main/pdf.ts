import { mkdir, mkdtemp, open, readdir, rm } from 'node:fs/promises'
import { join } from 'node:path'
import { pathToFileURL } from 'node:url'
import { app, BrowserWindow, session } from 'electron'
import type { CoreConnection } from '../shared/ipc'
import { checkFiles, saveInto } from './saveMedia'
import { openExternalSafely } from './security'

/**
 * Shows a PDF in a window of its own, with the reader that is in Chromium: it runs in a sandbox,
 * and this window has no access to Atrium. The file is a copy that goes when the window closes.
 */
export async function openPdf(file: unknown, core: CoreConnection | null): Promise<void> {
  const list = checkFiles([file], core)
  if (!core) return
  const root = join(app.getPath('temp'), 'atrium-pdf')
  await mkdir(root, { recursive: true, mode: 0o700 })
  if (windows.size === 0) {
    // What a crash or a power cut left behind.
    for (const name of await readdir(root)) {
      await rm(join(root, name), { recursive: true, force: true }).catch(() => undefined)
    }
  }
  const dir = await mkdtemp(join(root, 'file-'))
  const clean = (): void => void rm(dir, { recursive: true, force: true }).catch(() => undefined)
  const [path] = await saveInto(dir, list, core)
  if (!path || !(await isPdf(path))) {
    clean()
    throw new Error('This file is not a PDF that Atrium can show. Save it to open it elsewhere.')
  }
  const ses = session.fromPartition('pdf') // in memory, apart from the app's own
  ses.setPermissionRequestHandler((_contents, _permission, done) => done(false))
  const win = new BrowserWindow({
    width: 960,
    height: 1080,
    title: list[0]?.name ?? 'PDF',
    autoHideMenuBar: true,
    backgroundColor: '#202124',
    webPreferences: {
      session: ses,
      plugins: true,
      sandbox: true,
      contextIsolation: true,
      nodeIntegration: false,
    },
  })
  windows.add(win)
  const address = pathToFileURL(path).href
  win.on('page-title-updated', (event) => event.preventDefault())
  win.webContents.setWindowOpenHandler(({ url }) => {
    openExternalSafely(url)
    return { action: 'deny' }
  })
  win.webContents.on('will-navigate', (event, url) => {
    if (url.split('#')[0] === address) return
    event.preventDefault()
    openExternalSafely(url)
  })
  win.on('closed', () => {
    windows.delete(win)
    clean()
  })
  await win.loadURL(address)
}

const windows = new Set<BrowserWindow>()

async function isPdf(path: string): Promise<boolean> {
  const handle = await open(path, 'r')
  try {
    // Some programs write a few bytes before the header; readers accept it within the first 1 kB.
    const { buffer, bytesRead } = await handle.read(Buffer.alloc(1024), 0, 1024, 0)
    return buffer.subarray(0, bytesRead).includes('%PDF-')
  } finally {
    await handle.close()
  }
}
