import { t } from './i18n'

export function peopleCountText(count: number): string {
  return t(count === 1 ? 'shares.given.count.one' : 'shares.given.count.other', { count })
}

export function logsCountText(count: number): string {
  return t(count === 1 ? 'shares.received.count.one' : 'shares.received.count.other', { count })
}
