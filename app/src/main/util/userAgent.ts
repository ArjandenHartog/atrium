/** The default Electron user agent minus the "Electron/x" and "Atrium/x" tokens: a plain Chrome. */
export function browserUserAgent(userAgent: string): string {
  return userAgent
    .replace(/\s(?:Electron|Atrium|atrium-app)\/\S+/gi, '')
    .replace(/\s{2,}/g, ' ')
    .trim()
}
