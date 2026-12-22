/** Developer overrides for the core. Pure, no electron imports. */

export const DEV_FLAG = '--atrium-dev'

export interface CoreOverrides {
  /** Path of another core binary. */
  binary: string | null
  /** Extra arguments for the core, such as --demo. */
  args: string[]
}

/**
 * A packaged app ignores ATRIUM_CORE and ATRIUM_CORE_ARGS unless the developer flag is on the
 * command line: an environment variable set by another program must not swap the core.
 */
export function coreOverrides(
  packaged: boolean,
  argv: readonly string[],
  env: Record<string, string | undefined>,
): CoreOverrides {
  if (packaged && !argv.includes(DEV_FLAG)) return { binary: null, args: [] }
  const binary = env.ATRIUM_CORE?.trim() || null
  const args = (env.ATRIUM_CORE_ARGS ?? '').split(/\s+/).filter(Boolean)
  return { binary, args }
}
