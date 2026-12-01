import type { WeightEntry } from '../api/types'
import { formatDecimal } from './i18n'
import { buildValueChart, CHART, type ValueChart, type ValueChartPoint } from './valueChart'

export { CHART }

export type ChartPoint = ValueChartPoint<WeightEntry>

export type WeightChart = ValueChart<WeightEntry>

export function buildWeightChart(entries: WeightEntry[], from: string, to: string): WeightChart {
  return buildValueChart(entries, (entry) => entry.weightKg, from, to)
}

export function formatKg(value: number): string {
  return formatDecimal(value, 1)
}

const SAME_WEIGHT_THRESHOLD_KG = 0.05

export function deltaDirection(value: number): 'down' | 'up' | 'same' {
  if (Math.abs(value) < SAME_WEIGHT_THRESHOLD_KG) return 'same'
  return value < 0 ? 'down' : 'up'
}

export function formatDelta(value: number): string {
  if (Math.abs(value) < SAME_WEIGHT_THRESHOLD_KG) return formatDecimal(0, 1)
  return `${value > 0 ? '+' : '−'}${formatDecimal(Math.abs(value), 1)}`
}
