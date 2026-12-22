import { app } from 'electron'
import { REPO_URL } from '../shared/repo'
import type { UpdateInfo } from '../shared/ipc'
import { HttpError, httpRequest } from './http'
import { pickUpdate, releasesPath } from './util/release'
import { githubRepo } from './util/urls'

/** The newest published release when it is newer than this version; null when none or offline. */
export async function checkForUpdate(): Promise<UpdateInfo | null> {
  const repo = githubRepo(REPO_URL)
  if (!repo) return null
  let result
  try {
    result = await httpRequest({
      url: `https://api.github.com/repos/${repo.owner}/${repo.name}${releasesPath(app.getVersion())}`,
      headers: {
        Accept: 'application/vnd.github+json',
        'User-Agent': `Atrium/${app.getVersion()}`,
      },
      timeoutMs: 10_000,
      maxBytes: 4 * 1024 * 1024,
    })
  } catch (error) {
    if (error instanceof HttpError) return null
    throw error
  }
  if (result.status === 404) return null
  if (result.status !== 200)
    throw new Error('Could not check for updates right now. Try again later.')
  try {
    return pickUpdate(JSON.parse(result.body.toString('utf8')), app.getVersion(), REPO_URL)
  } catch {
    return null
  }
}
