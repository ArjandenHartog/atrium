// Draws the Atrium logo (the same SVG as components/Logo.tsx) into the icon files.
// Run with Electron itself, nothing to install:  npx electron scripts/make-icons.cjs
const { app, BrowserWindow } = require('electron')
const { mkdirSync, writeFileSync } = require('node:fs')
const { join } = require('node:path')

const root = join(__dirname, '..')
const ARCHES = 'M16 49V31a16 16 0 0 1 32 0v18M27 49V33a5 5 0 0 1 10 0v16'

const logo = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">
  <rect width="64" height="64" rx="17" fill="#4F46E5"/>
  <path d="${ARCHES}" fill="none" stroke="#fff" stroke-width="5" stroke-linecap="round"/></svg>`
// Menu bar icon: only the arches, black on transparent, macOS tints it.
const template = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="8 8 48 48">
  <path d="${ARCHES}" fill="none" stroke="#000" stroke-width="5.5" stroke-linecap="round"/></svg>`

// Sizes of the ICO file, stored as PNG (Windows Vista and later).
const ICO_SIZES = [16, 24, 32, 48, 64, 128, 256]

async function render(win, svg, size) {
  await win.webContents.executeJavaScript(
    `document.body.innerHTML = ${JSON.stringify(
      `<img id="i" width="${size}" height="${size}" style="display:block" src="data:image/svg+xml;base64,${Buffer.from(svg).toString('base64')}">`,
    )}; document.getElementById('i').decode()`,
  )
  win.setContentSize(size, size)
  await new Promise((resolve) => setTimeout(resolve, 150))
  const image = await win.webContents.capturePage({ x: 0, y: 0, width: size, height: size })
  return image.toPNG()
}

function ico(images) {
  const header = Buffer.alloc(6 + images.length * 16)
  header.writeUInt16LE(1, 2)
  header.writeUInt16LE(images.length, 4)
  let offset = header.length
  images.forEach(({ size, png }, i) => {
    const at = 6 + i * 16
    header.writeUInt8(size >= 256 ? 0 : size, at)
    header.writeUInt8(size >= 256 ? 0 : size, at + 1)
    header.writeUInt16LE(1, at + 4)
    header.writeUInt16LE(32, at + 6)
    header.writeUInt32LE(png.length, at + 8)
    header.writeUInt32LE(offset, at + 12)
    offset += png.length
  })
  return Buffer.concat([header, ...images.map((i) => i.png)])
}

app.whenReady().then(async () => {
  const win = new BrowserWindow({
    show: false,
    frame: false,
    transparent: true,
    useContentSize: true,
    width: 64,
    height: 64,
    webPreferences: { offscreen: false },
  })
  await win.loadURL('data:text/html,<body style="margin:0;background:transparent"></body>')
  mkdirSync(join(root, 'build'), { recursive: true })
  mkdirSync(join(root, 'resources'), { recursive: true })
  const out = (dir, name, data) => writeFileSync(join(root, dir, name), data)

  out('build', 'icon.png', await render(win, logo, 1024))
  out('resources', 'icon.png', await render(win, logo, 256))
  const images = []
  for (const size of ICO_SIZES) images.push({ size, png: await render(win, logo, size) })
  out('build', 'icon.ico', ico(images))

  out('resources', 'tray.png', await render(win, logo, 16))
  out('resources', 'tray@2x.png', await render(win, logo, 32))
  out('resources', 'tray@3x.png', await render(win, logo, 48))
  out('resources', 'trayTemplate.png', await render(win, template, 16))
  out('resources', 'trayTemplate@2x.png', await render(win, template, 32))
  app.quit()
})
