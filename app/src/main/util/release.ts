import { isNewer, parseVersion } from './semver'

interface Release {
  tag_name?: unknown
  html_url?: unknown
  draft?: unknown
}

/** A beta also looks for newer betas; the "latest release" of GitHub never is one. */
export function releasesPath(current: string): string {
  return parseVersion(current)?.pre.length ? '/releases?per_page=10' : '/releases/latest'
}

/** The newest release in GitHub's answer (one release or a list) that is newer than `current`. */
export function pickUpdate(
  answer: unknown,
  current: string,
  repoUrl: string,
): { version: string; url: string } | null {
  let best: { version: string; url: string } | null = null
  for (const item of Array.isArray(answer) ? answer : [answer]) {
    const release = (item ?? {}) as Release
    if (release.draft === true || typeof release.tag_name !== 'string') continue
    // Only ever point at our own repository, whatever the answer says.
    if (typeof release.html_url === 'string' && !release.html_url.startsWith(`${repoUrl}/`)) {
      continue
    }
    const version = release.tag_name.replace(/^v/, '')
    if (isNewer(version, best?.version ?? current)) {
      best = { version, url: `${repoUrl}/releases/tag/${encodeURIComponent(release.tag_name)}` }
    }
  }
  return best
}
