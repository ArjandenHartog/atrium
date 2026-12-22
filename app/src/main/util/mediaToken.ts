import { createHmac } from 'node:crypto'

/**
 * The token for media URLs, derived from the API token exactly as the core does it
 * (core/internal/api/mediatoken.go). It opens GET /v1/media/{id} only, so a media URL that
 * leaks gives away no other part of the API.
 */
export function mediaTokenFor(apiToken: string): string {
  return createHmac('sha256', apiToken).update('atrium-media-v1').digest('hex')
}
