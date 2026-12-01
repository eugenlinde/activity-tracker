import { beforeEach, describe, expect, it } from 'vitest'
import { ACTIVITY_TYPES } from '../api/types'
import { activityLabel, formatDay, formatWeekdayTime } from './labels'
import { setLanguage } from './i18n'

const ISO = '2026-10-22T14:05:00Z'

describe('activityLabel', () => {
  beforeEach(() => setLanguage('en'))

  it('names types in English', () => {
    expect(activityLabel('RUNNING')).toBe('Running')
    expect(activityLabel('WEIGHTS')).toBe('Weights')
  })

  it('names types in Estonian', () => {
    setLanguage('et')
    expect(activityLabel('RUNNING')).toBe('Jooks')
    expect(activityLabel('WEIGHTS')).toBe('Jõutrenn')
  })

  it('translates every type in both languages', () => {
    for (const language of ['en', 'et'] as const) {
      setLanguage(language)
      for (const type of ACTIVITY_TYPES) {
        expect(activityLabel(type), `${language}/${type}`).not.toBe('workouts.type.' + type)
      }
    }
  })
})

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
