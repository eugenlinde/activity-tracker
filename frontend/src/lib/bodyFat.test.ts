import { beforeEach, describe, expect, it } from 'vitest'
import { formatPercent } from './bodyFat'
import { setLanguage } from './i18n'

beforeEach(() => {
  setLanguage('en')
})

describe('formatPercent', () => {
  it('shows one decimal', () => {
    expect(formatPercent(18)).toBe('18.0')
    expect(formatPercent(17.94)).toBe('17.9')
    expect(formatPercent(3)).toBe('3.0')
  })

  it('uses the Estonian decimal comma', () => {
    setLanguage('et')
    expect(formatPercent(17.94)).toBe('17,9')
    expect(formatPercent(18)).toBe('18,0')
  })
})
