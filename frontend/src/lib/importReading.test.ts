import { describe, expect, it } from 'vitest'
import { MIN_READING_MS, SKELETON_ROWS, remainingReadingMs } from './importReading'

describe('remainingReadingMs', () => {
  it('waits the full minimum when the answer is immediate', () => {
    expect(remainingReadingMs(1000, 1000)).toBe(700)
  })

  it('waits the rest after 250 ms', () => {
    expect(remainingReadingMs(1000, 1250)).toBe(450)
  })

  it('is zero at exactly the minimum', () => {
    expect(remainingReadingMs(1000, 1700)).toBe(0)
  })

  it('is never negative', () => {
    expect(remainingReadingMs(1000, 6000)).toBe(0)
  })

  it('never exceeds the minimum when the clock went backwards', () => {
    expect(remainingReadingMs(1000, 500)).toBe(700)
  })

  it('accepts a custom minimum', () => {
    expect(remainingReadingMs(0, 400, 1000)).toBe(600)
  })
})

describe('MIN_READING_MS', () => {
  it('is 700', () => {
    expect(MIN_READING_MS).toBe(700)
  })
})

describe('SKELETON_ROWS', () => {
  it('has the six width pairs', () => {
    expect(SKELETON_ROWS).toEqual([
      [34, 22],
      [26, 30],
      [40, 14],
      [30, 26],
      [22, 34],
      [36, 18],
    ])
  })

  it('keeps every row within 56 percent', () => {
    for (const [a, b] of SKELETON_ROWS) expect(a + b).toBeLessThanOrEqual(56)
  })
})
