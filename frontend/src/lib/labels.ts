import type { ActivityType } from '../api/types'
import { currentLocale } from './i18n'

export const ACTIVITY_LABELS: Record<ActivityType, string> = {
  RUNNING: 'Running',
  WEIGHTS: 'Weights',
  WALKING: 'Walking',
  AEROBIC: 'Aerobic',
  CYCLING: 'Cycling',
  SWIMMING: 'Swimming',
  ROWING: 'Rowing',
  TREADMILL: 'Treadmill',
}

export function formatDay(iso: string): string {
  return new Date(iso).toLocaleDateString(currentLocale(), { day: 'numeric', month: 'short' })
}

export function formatWeekdayTime(iso: string): string {
  const date = new Date(iso)
  const weekday = date.toLocaleDateString(currentLocale(), { weekday: 'short' })
  const time = date.toLocaleTimeString(currentLocale(), { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
  return `${weekday} ${time}`
}
