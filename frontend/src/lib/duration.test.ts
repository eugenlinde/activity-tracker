import { beforeEach, describe, expect, it } from 'vitest'
import { formatDuration, isoToMinutes, minutesToIso } from './duration'
import { setLanguage } from './i18n'

describe('formatDuration', () => {
  for (const language of ['en', 'et'] as const) {
    describe(language, () => {
      beforeEach(() => setLanguage(language))

      it('writes minutes only', () => {
        expect(formatDuration('PT45M')).toBe('45 min')
      })

      it('writes whole hours', () => {
        expect(formatDuration('PT2H')).toBe('2 h')
      })

      it('writes hours and minutes', () => {
        expect(formatDuration('PT1H30M')).toBe('1 h 30 min')
      })

      it('writes a dash for null', () => {
        expect(formatDuration(null)).toBe('—')
      })

      it('reads bad input as 0 min', () => {
        expect(formatDuration('nonsense')).toBe('0 min')
      })
    })
  }
})

describe('isoToMinutes and minutesToIso', () => {
  it('round trip', () => {
    expect(isoToMinutes(minutesToIso(90))).toBe(90)
    expect(isoToMinutes(minutesToIso(0))).toBe(0)
    expect(minutesToIso(45)).toBe('PT45M')
  })
})
