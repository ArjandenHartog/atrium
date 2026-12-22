import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import type { Plugin } from 'vite'
import { transform } from './transform.mts'

/** Swaps the English texts of the interface for lookups in the dictionary. See transform.mts. */
export function i18n(): Plugin {
  let source = ''
  let dictionary = ''
  let keys = new Set<string>()
  return {
    name: 'atrium-i18n',
    enforce: 'pre',
    // Not import.meta.dirname: electron-vite bundles its config into another folder.
    configResolved(config) {
      source = resolve(config.root, 'src').replaceAll('\\', '/')
      dictionary = resolve(source, 'locales/nl.json')
    },
    buildStart() {
      keys = new Set(Object.keys(JSON.parse(readFileSync(dictionary, 'utf8')) as object))
      this.addWatchFile(dictionary)
    },
    transform(code, id) {
      const file = (id.split('?')[0] ?? id).replaceAll('\\', '/')
      if (!file.startsWith(source) || !/\.tsx?$/.test(file) || file.endsWith('/lib/i18n.ts'))
        return null
      const result = transform(code, file, (k) => keys.has(k))
      return result.changed ? { code: result.code, map: null } : null
    },
  }
}
