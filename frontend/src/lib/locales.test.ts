import { describe, expect, it } from 'vitest'
import { buildCatalog, LANGUAGES, missingKeys, type Messages } from './i18n'

const catalog = buildCatalog(
  import.meta.glob<Messages>('../locales/*/*.json', { eager: true, import: 'default' }),
)

describe('locale files', () => {
  it('have the same keys in every language', () => {
    expect(missingKeys(catalog)).toEqual([])
  })

  it('have only non-empty string values', () => {
    for (const language of Object.keys(catalog)) {
      for (const [area, messages] of Object.entries(catalog[language])) {
        for (const [key, value] of Object.entries(messages)) {
          expect(typeof value, `${language}/${area}: ${key}`).toBe('string')
          expect(value.trim(), `${language}/${area}: ${key}`).not.toBe('')
        }
      }
    }
  })

  it('include the common and login areas for both languages', () => {
    for (const language of LANGUAGES) {
      expect(catalog[language]?.common).toBeDefined()
      expect(catalog[language]?.login).toBeDefined()
    }
  })
})
