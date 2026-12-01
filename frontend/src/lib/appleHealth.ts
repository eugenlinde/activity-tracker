import type { AppleHealthStatusResponse, SyncCounts } from '../api/types'

export const DEFAULT_SHORTCUT_NAME = 'Tracker Health Sync'

const SHORTCUT_NAME_PATTERN = /^[A-Za-z0-9 ]{1,60}$/

export function shortcutNameFrom(answer: string): string {
  const name = answer.trim()
  return SHORTCUT_NAME_PATTERN.test(name) ? name : DEFAULT_SHORTCUT_NAME
}

export function shortcutInstallUrl(name: string): string {
  const fileName = `${name}.shortcut`
  return `/${encodeURIComponent(fileName)}`
}

export function syncNowUrl(name: string, token: string): string {
  const query = `name=${encodeURIComponent(name)}&input=text&text=${encodeURIComponent(token)}`
  return `shortcuts://run-shortcut?${query}`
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
