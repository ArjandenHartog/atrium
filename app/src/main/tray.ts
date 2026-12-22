import { app, Menu, Tray } from 'electron'
import { loadImage } from './assets'

const isMac = process.platform === 'darwin'

/** The notification-area icon: click opens Atrium, the menu can open or quit. */
export class TrayIcon {
  private tray: Tray | null = null

  constructor(private readonly open: () => void) {}

  get visible(): boolean {
    return this.tray !== null
  }

  show(): void {
    if (this.tray) return
    const image = isMac ? loadImage('trayTemplate.png') : loadImage('tray.png')
    if (isMac) image.setTemplateImage(true)
    const tray = new Tray(image)
    tray.setToolTip('Atrium')
    tray.setContextMenu(
      Menu.buildFromTemplate([
        { label: 'Open Atrium', click: this.open },
        { type: 'separator' },
        { label: 'Quit Atrium', click: () => app.quit() },
      ]),
    )
    // On macOS a click opens the menu, which is what people expect there.
    if (!isMac) tray.on('click', this.open)
    this.tray = tray
  }

  hide(): void {
    this.tray?.destroy()
    this.tray = null
  }
}
