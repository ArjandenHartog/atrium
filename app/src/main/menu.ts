import { app, Menu } from 'electron'
import { mt } from './lang'

/**
 * macOS needs an app menu for copy/paste and quit. The default "Minimize" item is replaced
 * so that Cmd+M reaches the renderer (mute conversation).
 */
export function installMenu(win: () => Electron.BrowserWindow | null, dev: boolean): void {
  if (process.platform !== 'darwin') {
    Menu.setApplicationMenu(null)
    return
  }
  const view: Electron.MenuItemConstructorOptions[] = [
    { role: 'resetZoom' },
    { role: 'zoomIn' },
    { role: 'zoomOut' },
    { type: 'separator' },
    { role: 'togglefullscreen' },
    ...(dev ? [{ role: 'toggleDevTools' } as const] : []),
  ]
  Menu.setApplicationMenu(
    Menu.buildFromTemplate([
      {
        label: app.name,
        submenu: [
          { role: 'about' },
          { type: 'separator' },
          { role: 'hide' },
          { role: 'hideOthers' },
          { type: 'separator' },
          { role: 'quit' },
        ],
      },
      { role: 'editMenu' },
      { label: mt('View'), submenu: view },
      {
        label: mt('Window'),
        submenu: [{ label: mt('Minimize'), click: () => win()?.minimize() }, { role: 'close' }],
      },
    ]),
  )
}
