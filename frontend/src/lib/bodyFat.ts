import { formatDecimal } from './i18n'

export function formatPercent(value: number): string {
  return formatDecimal(value, 1)
}
