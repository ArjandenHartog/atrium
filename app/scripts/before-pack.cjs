// Stops the build early, with a clear message, when the core binary is missing.
const { existsSync } = require('node:fs')
const { join } = require('node:path')

exports.default = async function beforePack(context) {
  const exe = context.electronPlatformName === 'win32' ? 'atriumd.exe' : 'atriumd'
  const core = join(context.packager.projectDir, '..', 'core', 'bin', exe)
  if (!existsSync(core)) {
    throw new Error(
      `The core is missing: ${core}\nBuild it first (make core), or copy the build for ` +
        `${context.electronPlatformName} there (make core-dist).`,
    )
  }
}
