import { join } from 'node:path'
import { app, nativeImage, type NativeImage } from 'electron'

/** Icons live in app/resources; the packaged app has them next to the core under resources/. */
export function assetPath(name: string): string {
  return app.isPackaged
    ? join(process.resourcesPath, 'resources', name)
    : join(__dirname, '../../resources', name)
}

export function loadImage(name: string): NativeImage {
  return nativeImage.createFromPath(assetPath(name))
}
