import { describe, expect, it } from 'vitest'
import { buildCatalog, type Messages } from './i18n'

const catalog = buildCatalog(
  import.meta.glob<Messages>('../locales/*/*.json', { eager: true, import: 'default' }),
)

const AREAS = ['import', 'shares', 'garmin', 'appleHealth']

function placeholders(text: string): string[] {
  return [...text.matchAll(/\{(\w+)\}/g)].map((match) => match[1]).sort()
}

describe('integration locale areas', () => {
  for (const area of AREAS) {
    it(`${area} exists in both languages`, () => {
      expect(catalog.et?.[area]).toBeDefined()
      expect(catalog.en?.[area]).toBeDefined()
    })

    it(`${area} has the same placeholders in both languages`, () => {
      const en = catalog.en?.[area] ?? {}
      const et = catalog.et?.[area] ?? {}
      for (const key of Object.keys(en)) {
        expect(placeholders(et[key] ?? ''), `${area}: ${key}`).toEqual(placeholders(en[key]))
      }
    })
  }
})
