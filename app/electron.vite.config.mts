import { resolve } from 'node:path'
import react from '@vitejs/plugin-react'
import { defineConfig, externalizeDepsPlugin } from 'electron-vite'
import type { Plugin } from 'vite'
import { buildCsp } from './src/shared/csp'

const alias = {
  '@shared': resolve(__dirname, 'src/shared'),
  '@': resolve(__dirname, 'src/renderer/src'),
}

/** Second line of defence: the strict CSP is also a header on atrium:// responses. */
function cspMeta(): Plugin {
  return {
    name: 'atrium-csp-meta',
    apply: 'build',
    transformIndexHtml: (html) =>
      html.replace(
        '<!--csp-->',
        `<meta http-equiv="Content-Security-Policy" content="${buildCsp(false)}" />`,
      ),
  }
}

export default defineConfig({
  main: { plugins: [externalizeDepsPlugin()], resolve: { alias } },
  preload: { plugins: [externalizeDepsPlugin()], resolve: { alias } },
  renderer: {
    build: { minify: true },
    plugins: [react(), cspMeta()],
    resolve: { alias },
  },
})
