// Lists the texts of the interface that have no translation yet: npm run i18n
import { readdirSync, readFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { transform } from './transform.mts'

const root = resolve(import.meta.dirname, '../src/renderer/src')
const nl = JSON.parse(readFileSync(join(root, 'locales/nl.json'), 'utf8')) as Record<string, string>

export function sources(dir = root): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((e) =>
    e.isDirectory()
      ? sources(join(dir, e.name))
      : /\.tsx?$/.test(e.name) && !/\.test\.|fixtures|i18n\.ts/.test(e.name)
        ? [join(dir, e.name)]
        : [],
  )
}

if (process.argv[1] && resolve(process.argv[1]) === import.meta.filename) {
  for (const file of sources()) {
    const { found } = transform(readFileSync(file, 'utf8'), file, () => false)
    const missing = [...found].filter((k) => !(k in nl))
    if (missing.length > 0) console.log(`\n# ${file.slice(root.length + 1)}\n${missing.join('\n')}`)
  }
}
