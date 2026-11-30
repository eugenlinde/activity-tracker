import { daysBetween } from './dates'

export const CHART = { width: 560, height: 200, left: 8, right: 552, top: 40, bottom: 160 }

export interface ValueChartPoint<T> {
  x: number
  y: number
  entry: T
}

export interface ValueChart<T> {
  points: ValueChartPoint<T>[]
  line: string
  area: string
}

const Y_PADDING = 0.4

export function buildValueChart<T extends { date: string }>(
  entries: T[],
  valueOf: (entry: T) => number,
  from: string,
  to: string,
): ValueChart<T> {
  if (entries.length === 0) return { points: [], line: '', area: '' }

  const rangeDays = Math.max(1, daysBetween(from, to))
  const values = entries.map(valueOf)
  const min = Math.min(...values) - Y_PADDING
  const max = Math.max(...values) + Y_PADDING

  const points = entries.map((entry) => {
    const position = Math.min(1, Math.max(0, daysBetween(from, entry.date) / rangeDays))
    return {
      x: CHART.left + position * (CHART.right - CHART.left),
      y: CHART.bottom - ((valueOf(entry) - min) / (max - min)) * (CHART.bottom - CHART.top),
      entry,
    }
  })

  const coordinates = points.map((point) => `${point.x.toFixed(1)},${point.y.toFixed(1)}`)
  const first = points[0]
  const last = points[points.length - 1]
  const area = `M${first.x.toFixed(1)},${CHART.bottom} L${coordinates.join(' L')} L${last.x.toFixed(1)},${CHART.bottom} Z`

  return { points, line: coordinates.join(' '), area }
}
