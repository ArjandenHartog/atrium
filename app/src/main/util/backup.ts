/** Rules for backups. Pure, no electron imports. */

/** The core has the same minimum (core/internal/backup). */
export const MIN_BACKUP_PASSWORD = 10

export function passwordProblem(password: unknown): string | null {
  if (typeof password !== 'string' || [...password].length < MIN_BACKUP_PASSWORD) {
    return `Use a password of at least ${MIN_BACKUP_PASSWORD} characters.`
  }
  return password.length > 1000 ? 'That password is too long.' : null
}

const two = (n: number): string => String(n).padStart(2, '0')

/** "Atrium 2026-03-09.atrium-backup", in local time. */
export function backupName(now: Date): string {
  return `Atrium ${now.getFullYear()}-${two(now.getMonth() + 1)}-${two(now.getDate())}.atrium-backup`
}
