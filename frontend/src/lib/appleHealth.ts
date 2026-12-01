import type { AppleHealthStatusResponse, SyncCounts } from '../api/types'

const STAGING_HOSTNAME = 'tracker-staging.eugen.ee'

export function shortcutName(hostname: string): string {
  return hostname === STAGING_HOSTNAME ? 'Tracker Health Sync Staging' : 'Tracker Health Sync'
}

export function shortcutInstallUrl(hostname: string): string {
  const fileName = `${shortcutName(hostname)}.shortcut`
  return `/${encodeURIComponent(fileName)}`
}

export function syncNowUrl(hostname: string): string {
  const name = encodeURIComponent(shortcutName(hostname))
  return `shortcuts://run-shortcut?name=${name}`
}

export function canRunShortcuts(userAgent: string, maxTouchPoints: number): boolean {
  if (/iPhone|iPad|iPod/.test(userAgent)) return true
  return /Macintosh/.test(userAgent) && maxTouchPoints > 1
}

function countsText(counts: SyncCounts): string {
  return `${counts.saved} saved, ${counts.unchanged} unchanged, ${counts.skipped} skipped`
}

export function appleHealthStatusText(
  status: AppleHealthStatusResponse,
  format: (iso: string) => string,
): string {
  if (status.lastSync === null) return 'No sync yet'
  const { at, weights, bodyFat } = status.lastSync
  return `Last sync: ${format(at)}. Weight: ${countsText(weights)}. Body fat: ${countsText(bodyFat)}.`
}
