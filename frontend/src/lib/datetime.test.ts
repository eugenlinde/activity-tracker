import { beforeEach, describe, expect, it } from 'vitest'
import { formatDateTime } from './datetime'
import { setLanguage } from './i18n'

const ISO = '2026-10-22T14:05:00Z'

describe('formatDateTime', () => {
  it('follows en-GB in English', () => {
    setLanguage('en')
    expect(formatDateTime(ISO)).toBe(new Date(ISO).toLocaleString('en-GB'))
  })

  describe('Estonian', () => {
    beforeEach(() => setLanguage('et'))

    it('follows et-EE', () => {
      expect(formatDateTime(ISO)).toBe(new Date(ISO).toLocaleString('et-EE'))
    })

    it('differs from English output', () => {
      const et = formatDateTime(ISO)
      setLanguage('en')
      expect(et).not.toBe(formatDateTime(ISO))
    })
  })
})
