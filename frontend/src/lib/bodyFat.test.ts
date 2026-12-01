import { describe, expect, it } from 'vitest'
import { formatPercent } from './bodyFat'

describe('formatPercent', () => {
  it('shows one decimal', () => {
    expect(formatPercent(18)).toBe('18.0')
    expect(formatPercent(17.94)).toBe('17.9')
    expect(formatPercent(3)).toBe('3.0')
  })
})
