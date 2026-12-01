import { beforeEach, describe, expect, it } from 'vitest'
import { setLanguage } from './i18n'
import {
  countKey,
  countText,
  entriesSummaryText,
  leftOutText,
  unreadableText,
  yearSentenceParts,
} from './importing'

describe('countKey', () => {
  it('uses one only for exactly 1', () => {
    expect(countKey('x', 0)).toBe('x.other')
    expect(countKey('x', 1)).toBe('x.one')
    expect(countKey('x', 2)).toBe('x.other')
  })
})

describe('countText', () => {
  it('pluralises in English', () => {
    setLanguage('en')
    expect(countText('import.count.weight', 1)).toBe('1 weight entry')
    expect(countText('import.count.weight', 2)).toBe('2 weight entries')
    expect(countText('import.count.weight', 0)).toBe('0 weight entries')
  })

  it('pluralises in Estonian', () => {
    setLanguage('et')
    expect(countText('import.count.weight', 1)).toBe('1 kaalukirje')
    expect(countText('import.count.weight', 2)).toBe('2 kaalukirjet')
  })
})

describe('unreadableText', () => {
  beforeEach(() => setLanguage('en'))

  it('words workout grids by exercise entries', () => {
    expect(unreadableText('WORKOUT_GRID', 1)).toBe(
      '1 exercise entry could not be read (repetitions or weight not written as plain numbers) and was skipped.',
    )
    expect(unreadableText('WORKOUT_GRID', 3)).toBe(
      '3 exercise entries could not be read (repetitions or weight not written as plain numbers) and were skipped.',
    )
  })

  it('words other kinds by values', () => {
    expect(unreadableText('TABLE', 1)).toBe(
      '1 value could not be read (not a date, out of range, or in the future) and was skipped.',
    )
    expect(unreadableText('TABLE', 3)).toBe(
      '3 values could not be read (not a date, out of range, or in the future) and were skipped.',
    )
  })
})

describe('entriesSummaryText', () => {
  const counts = { workouts: 1, weights: 2, steps: 0 }

  it('fills the summary in English', () => {
    setLanguage('en')
    expect(entriesSummaryText('import.summary.willBeWritten', counts)).toBe(
      '1 workout, 2 weight entries, 0 steps entries will be written.',
    )
  })

  it('fills the summary in Estonian', () => {
    setLanguage('et')
    expect(entriesSummaryText('import.summary.willBeWritten', counts)).toBe(
      'Kirja läheb: 1 trenn, 2 kaalukirjet, 0 sammukirjet.',
    )
  })
})

describe('leftOutText', () => {
  it('names both kinds of left-out entries', () => {
    setLanguage('en')
    expect(leftOutText(1, 2)).toBe(
      'Left out because the app already has the same value: 1 weight entry, 2 steps entries.',
    )
  })
})

describe('yearSentenceParts', () => {
  it('splits the English sentence around the year', () => {
    setLanguage('en')
    expect(yearSentenceParts()).toEqual({
      before: 'They were read as ',
      after: '. Change the year if that is wrong; the file is read again.',
    })
  })

  it('splits the Estonian sentence around the year', () => {
    setLanguage('et')
    const { before, after } = yearSentenceParts()
    expect(before).not.toBe('')
    expect(after).not.toBe('')
    expect(before).not.toContain('{year}')
    expect(after).not.toContain('{year}')
  })
})
