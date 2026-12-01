import type { GarminStatusResponse } from '../api/types'
import { t } from './i18n'

export function garminStatusText(
  status: GarminStatusResponse,
  format: (iso: string) => string,
): string {
  if (status.lastSyncStatus === null || status.lastSyncAt === null) {
    return t('garmin.status.waiting')
  }
  const at = format(status.lastSyncAt)
  if (status.lastSyncStatus === 'FAILED') {
    return t('garmin.status.failed', { at })
  }
  return t('garmin.status.ok', { at })
}
