import { app, Menu, Tray } from 'electron'
import { loadImage } from './assets'
import { mt, onLanguage } from './lang'

const isMac = process.platform === 'darwin'

/** The notification-area icon: click opens Atrium, the menu can open or quit. */
export class TrayIcon {
  private tray: Tray | null = null

  constructor(private readonly open: () => void) {
    onLanguage(() => this.setMenu())
  }

  get visible(): boolean {
    return this.tray !== null
  }

  show(): void {
    if (this.tray) return
    const image = isMac ? loadImage('trayTemplate.png') : loadImage('tray.png')
    if (isMac) image.setTemplateImage(true)
    const tray = new Tray(image)
    tray.setToolTip('Atrium')
    // On macOS a click opens the menu, which is what people expect there.
    if (!isMac) tray.on('click', this.open)
    this.tray = tray
    this.setMenu()
  }

  private setMenu(): void {
    this.tray?.setContextMenu(
      Menu.buildFromTemplate([
        { label: mt('Open Atrium'), click: this.open },
        { type: 'separator' },
        { label: mt('Quit Atrium'), click: () => app.quit() },
      ]),
    )
  }

  hide(): void {
    this.tray?.destroy()
    this.tray = null
  }
}
