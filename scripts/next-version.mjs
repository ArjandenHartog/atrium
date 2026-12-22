// Picks the version of the next release from the tags that exist.
//   node scripts/next-version.mjs <patch|minor|major> < tags.txt
//   node scripts/next-version.mjs v0.2.0-beta.3 < tags.txt
// Prints beta=0.2.0-beta.1 and stable=0.2.0 for $GITHUB_OUTPUT.
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const STABLE = /^v(\d+)\.(\d+)\.(\d+)$/
const BETA = /^v(\d+\.\d+\.\d+)-beta\.([1-9]\d*)$/

export function nextVersion(want, tags) {
  const released = tags
    .filter((t) => STABLE.test(t))
    .map((t) => STABLE.exec(t).slice(1).map(Number))
  const pushed = BETA.exec(want)
  let stable
  if (pushed) stable = pushed[1]
  else if (!['patch', 'minor', 'major'].includes(want))
    throw new Error(`Not a version or a step: ${want}`)
  else if (released.length === 0) stable = '0.1.0'
  else {
    const [major, minor, patch] = released.sort(
      (a, b) => b[0] - a[0] || b[1] - a[1] || b[2] - a[2],
    )[0]
    stable = {
      patch: [major, minor, patch + 1],
      minor: [major, minor + 1, 0],
      major: [major + 1, 0, 0],
    }[want].join('.')
  }
  if (tags.includes(`v${stable}`)) throw new Error(`v${stable} is already released`)
  if (pushed) return { beta: want.slice(1), stable }
  const last = tags
    .map((t) => BETA.exec(t))
    .filter((m) => m?.[1] === stable)
    .map((m) => Number(m[2]))
  return { beta: `${stable}-beta.${Math.max(0, ...last) + 1}`, stable }
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const tags = readFileSync(0, 'utf8').split(/\s+/).filter(Boolean)
  const { beta, stable } = nextVersion(process.argv[2] ?? '', tags)
  console.log(`beta=${beta}\nstable=${stable}`)
}
