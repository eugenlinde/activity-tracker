import { describe, expect, it } from 'vitest'
import { setLanguage } from './i18n'
import { logsCountText, peopleCountText } from './shares'

describe('peopleCountText', () => {
  it('pluralises in English', () => {
    setLanguage('en')
    expect(peopleCountText(0)).toBe('0 people')
    expect(peopleCountText(1)).toBe('1 person')
    expect(peopleCountText(2)).toBe('2 people')
  })

  it('pluralises in Estonian', () => {
    setLanguage('et')
    expect(peopleCountText(0)).toBe('0 inimest')
    expect(peopleCountText(1)).toBe('1 inimene')
    expect(peopleCountText(2)).toBe('2 inimest')
  })
})

describe('logsCountText', () => {
  it('pluralises in English', () => {
    setLanguage('en')
    expect(logsCountText(0)).toBe('0 logs')
    expect(logsCountText(1)).toBe('1 log')
    expect(logsCountText(2)).toBe('2 logs')
  })

  it('pluralises in Estonian', () => {
    setLanguage('et')
    expect(logsCountText(0)).toBe('0 päevikut')
    expect(logsCountText(1)).toBe('1 päevik')
    expect(logsCountText(2)).toBe('2 päevikut')
  })
})
