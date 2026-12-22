import { app } from 'electron'
import { REPO_URL } from '../shared/repo'
import type { UpdateInfo } from '../shared/ipc'
import { HttpError, httpRequest } from './http'
import { isNewer } from './util/semver'
import { githubRepo } from './util/urls'

/** The newest published release when it is newer than this version; null when none or offline. */
export async function checkForUpdate(): Promise<UpdateInfo | null> {
  const repo = githubRepo(REPO_URL)
  if (!repo) return null
  let result
  try {
    result = await httpRequest({
      url: `https://api.github.com/repos/${repo.owner}/${repo.name}/releases/latest`,
      headers: {
        Accept: 'application/vnd.github+json',
        'User-Agent': `Atrium/${app.getVersion()}`,
      },
      timeoutMs: 10_000,
      maxBytes: 1024 * 1024,
    })
  } catch (error) {
    if (error instanceof HttpError) return null
    throw error
  }
  if (result.status === 404) return null
  if (result.status !== 200)
    throw new Error('Could not check for updates right now. Try again later.')
  try {
    const release = JSON.parse(result.body.toString('utf8')) as {
      tag_name?: unknown
      html_url?: unknown
      draft?: unknown
      prerelease?: unknown
    }
    if (release.draft === true || typeof release.tag_name !== 'string') return null
    const version = release.tag_name.replace(/^v/, '')
    const url = `${REPO_URL}/releases/tag/${encodeURIComponent(release.tag_name)}`
    // Only ever point at our own repository, whatever the answer says.
    if (typeof release.html_url === 'string' && !release.html_url.startsWith(`${REPO_URL}/`)) {
      return null
    }
    return isNewer(version, app.getVersion()) ? { version, url } : null
  } catch {
    return null
  }
}
