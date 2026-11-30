import { describe, expect, it } from 'vitest'
import { buildValueChart, CHART } from './valueChart'

interface Reading {
  date: string
  amount: number
}

const amountOf = (reading: Reading) => reading.amount

describe('buildValueChart', () => {
  it('is empty without entries', () => {
    expect(buildValueChart<Reading>([], amountOf, '2026-11-01', '2026-11-30')).toEqual({
      points: [],
      line: '',
      area: '',
    })
  })

  it('places the first and last day at the edges and the larger value higher', () => {
    const chart = buildValueChart(
      [
        { date: '2026-11-01', amount: 20 },
        { date: '2026-11-30', amount: 18 },
      ],
      amountOf,
      '2026-11-01',
      '2026-11-30',
    )
    const [first, last] = chart.points
    expect(first.x).toBe(CHART.left)
    expect(last.x).toBe(CHART.right)
    expect(first.y).toBeLessThan(last.y)
  })

  it('keeps an entry outside the range inside the chart', () => {
    const chart = buildValueChart([{ date: '2026-12-15', amount: 5 }], amountOf, '2026-11-01', '2026-11-30')
    expect(chart.points[0].x).toBe(CHART.right)
    const before = buildValueChart([{ date: '2026-10-01', amount: 5 }], amountOf, '2026-11-01', '2026-11-30')
    expect(before.points[0].x).toBe(CHART.left)
  })

  it('keeps the entry on each point and draws one coordinate per entry', () => {
    const entries = [
      { date: '2026-11-01', amount: 1 },
      { date: '2026-11-15', amount: 2 },
    ]
    const chart = buildValueChart(entries, amountOf, '2026-11-01', '2026-11-30')
    expect(chart.points.map((point) => point.entry)).toEqual(entries)
    expect(chart.line.split(' ')).toHaveLength(2)
    expect(chart.area.startsWith('M')).toBe(true)
    expect(chart.area.endsWith('Z')).toBe(true)
  })

  it('keeps every point between the top and the bottom of the chart', () => {
    const chart = buildValueChart(
      [
        { date: '2026-11-01', amount: 1 },
        { date: '2026-11-10', amount: 100 },
        { date: '2026-11-20', amount: 50 },
      ],
      amountOf,
      '2026-11-01',
      '2026-11-30',
    )
    for (const point of chart.points) {
      expect(point.y).toBeGreaterThanOrEqual(CHART.top)
      expect(point.y).toBeLessThanOrEqual(CHART.bottom)
    }
  })

  it('gives a single entry a point at the middle height', () => {
    const chart = buildValueChart([{ date: '2026-11-15', amount: 7 }], amountOf, '2026-11-01', '2026-11-30')
    expect(chart.points[0].y).toBeCloseTo((CHART.top + CHART.bottom) / 2)
  })
})
