import { describe, expect, it } from 'vitest'
import { countUpValue, easeOutCubic, staggerDelay } from './motion'

describe('staggerDelay', () => {
  it('uses the defaults without options', () => {
    expect(staggerDelay(0)).toBe(140)
    expect(staggerDelay(3)).toBe(260)
  })

  it('caps a large index', () => {
    expect(staggerDelay(100)).toBe(600)
  })

  it('treats a negative index as 0', () => {
    expect(staggerDelay(-2)).toBe(staggerDelay(0))
    expect(staggerDelay(-2)).toBe(140)
  })

  it('respects custom options alone and together', () => {
    expect(staggerDelay(2, { baseMs: 0, stepMs: 100 })).toBe(200)
    expect(staggerDelay(5, { maxMs: 200 })).toBe(200)
    expect(staggerDelay(1, { baseMs: 10 })).toBe(50)
    expect(staggerDelay(2, { stepMs: 10 })).toBe(160)
    expect(staggerDelay(3, { baseMs: 10, stepMs: 20, maxMs: 60 })).toBe(60)
    expect(staggerDelay(1, { baseMs: 10, stepMs: 20, maxMs: 60 })).toBe(30)
  })
})

describe('easeOutCubic', () => {
  it('hits the end points and the middle', () => {
    expect(easeOutCubic(0)).toBe(0)
    expect(easeOutCubic(1)).toBe(1)
    expect(easeOutCubic(0.5)).toBe(0.875)
  })

  it('clamps out of range values', () => {
    expect(easeOutCubic(-1)).toBe(0)
    expect(easeOutCubic(2)).toBe(1)
  })

  it('rises with progress', () => {
    expect(easeOutCubic(0.2)).toBeLessThan(easeOutCubic(0.4))
    expect(easeOutCubic(0.4)).toBeLessThan(easeOutCubic(0.9))
  })
})

describe('countUpValue', () => {
  it('returns from at progress 0', () => {
    expect(countUpValue(10, 50, 0)).toBe(10)
  })

  it('returns exactly to at progress 1', () => {
    expect(countUpValue(0.1, 0.3, 1)).toBe(0.3)
    expect(countUpValue(0, 76.4, 1)).toBe(76.4)
  })

  it('eases in between', () => {
    expect(countUpValue(0, 100, 0.5)).toBe(87.5)
  })

  it('counts down', () => {
    expect(countUpValue(100, 0, 0.5)).toBe(12.5)
    expect(countUpValue(100, 20, 1)).toBe(20)
  })

  it('handles progress out of range', () => {
    expect(countUpValue(5, 9, -0.5)).toBe(5)
    expect(countUpValue(0.1, 0.3, 3)).toBe(0.3)
  })

  it('returns the value when from equals to', () => {
    expect(countUpValue(7, 7, 0)).toBe(7)
    expect(countUpValue(7, 7, 0.4)).toBe(7)
    expect(countUpValue(7, 7, 1)).toBe(7)
  })
})
