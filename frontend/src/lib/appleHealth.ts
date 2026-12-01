import type { AppleHealthStatusResponse, SyncCounts } from '../api/types'

export const SHORTCUT_NAME = 'Tracker Health Sync'
export const SHORTCUT_INSTALL_URL: string = ''

export function syncNowUrl(): string {
  return `shortcuts://run-shortcut?name=${encodeURIComponent(SHORTCUT_NAME)}`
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
