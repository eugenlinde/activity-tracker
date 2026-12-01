import { beforeEach, describe, expect, it } from 'vitest'
import { formatDay, formatWeekdayTime } from './labels'
import { setLanguage } from './i18n'

const ISO = '2026-10-22T14:05:00Z'

describe('labels formatting', () => {
  describe('English', () => {
    beforeEach(() => setLanguage('en'))

    it('formatDay follows en-GB', () => {
      const expected = new Date(ISO).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })
      expect(formatDay(ISO)).toBe(expected)
      expect(formatDay(ISO)).toMatch(/^2[23] Oct$/)
    })

    it('formatWeekdayTime has weekday and 24-hour time', () => {
      const result = formatWeekdayTime(ISO)
      const weekday = new Date(ISO).toLocaleDateString('en-GB', { weekday: 'short' })
      expect(result.startsWith(weekday + ' ')).toBe(true)
      expect(result).toMatch(/ \d{2}:\d{2}$/)
    })
  })

  describe('Estonian', () => {
    beforeEach(() => setLanguage('et'))

    it('formatDay follows et-EE', () => {
      const expected = new Date(ISO).toLocaleDateString('et-EE', { day: 'numeric', month: 'short' })
      expect(formatDay(ISO)).toBe(expected)
    })

    it('formatWeekdayTime follows et-EE with 24-hour time', () => {
      const result = formatWeekdayTime(ISO)
      const weekday = new Date(ISO).toLocaleDateString('et-EE', { weekday: 'short' })
      expect(result.startsWith(weekday + ' ')).toBe(true)
      expect(result).toMatch(/ \d{2}[:.]\d{2}$/)
    })
  })
})
