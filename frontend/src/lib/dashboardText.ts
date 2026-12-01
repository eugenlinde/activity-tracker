import { t } from './i18n'
import { formatSteps } from './stepsChart'

export function pluralKey(base: string, count: number): string {
  return count === 1 ? `${base}.one` : `${base}.other`
}

export function stepsCountText(steps: number): string {
  return t(pluralKey('dashboard.steps.count', steps), { count: formatSteps(steps) })
}
