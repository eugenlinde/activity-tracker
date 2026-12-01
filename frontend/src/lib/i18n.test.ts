import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  buildCatalog,
  currentLocale,
  DEFAULT_LANGUAGE,
  formatDecimal,
  formatInteger,
  formatNumber,
  getLanguage,
  localeOf,
  missingKeys,
  parseLanguage,
  setLanguage,
  subscribeLanguage,
  t,
  translate,
  type Catalog,
} from './i18n'

const languageAtLoad = getLanguage()

describe('default language', () => {
  it('is Estonian when nothing is stored', () => {
    expect(DEFAULT_LANGUAGE).toBe('et')
    expect(languageAtLoad).toBe('et')
  })
})

beforeEach(() => {
  setLanguage('et')
})

describe('parseLanguage', () => {
  it('reads en and et', () => {
    expect(parseLanguage('en')).toBe('en')
    expect(parseLanguage('et')).toBe('et')
  })

  it('gives Estonian for anything else', () => {
    expect(parseLanguage(null)).toBe('et')
    expect(parseLanguage('')).toBe('et')
    expect(parseLanguage('de')).toBe('et')
    expect(parseLanguage('EN')).toBe('et')
  })
})

describe('localeOf', () => {
  it('maps the language to a formatting locale', () => {
    expect(localeOf('et')).toBe('et-EE')
    expect(localeOf('en')).toBe('en-GB')
  })
})

const CATALOG: Catalog = {
  et: { common: { 'nav.home': 'Kodu', 'hello': 'Tere, {name}!' } },
  en: { common: { 'nav.home': 'Home', 'hello': 'Hello, {name}!', 'only.en': 'Only English' } },
}

describe('buildCatalog', () => {
  it('groups modules by language and area', () => {
    const catalog = buildCatalog({
      '../locales/et/common.json': { a: 'et-a' },
      '../locales/en/common.json': { a: 'en-a' },
      '../locales/et/login.json': { b: 'et-b' },
    })
    expect(catalog).toEqual({
      et: { common: { a: 'et-a' }, login: { b: 'et-b' } },
      en: { common: { a: 'en-a' } },
    })
  })

  it('ignores paths that are not locale files', () => {
    expect(buildCatalog({ '../other/file.json': { a: 'x' } })).toEqual({})
  })
})

describe('translate', () => {
  it('returns the Estonian text', () => {
    expect(translate(CATALOG, 'et', 'common.nav.home')).toBe('Kodu')
    expect(translate(CATALOG, 'en', 'common.nav.home')).toBe('Home')
  })

  it('falls back to English when the key is missing in Estonian', () => {
    expect(translate(CATALOG, 'et', 'common.only.en')).toBe('Only English')
  })

  it('returns the key when it is missing in both languages', () => {
    expect(translate(CATALOG, 'et', 'common.nothing')).toBe('common.nothing')
  })

  it('returns the key for an unknown area or a key without an area', () => {
    expect(translate(CATALOG, 'et', 'unknown.key')).toBe('unknown.key')
    expect(translate(CATALOG, 'et', 'plain')).toBe('plain')
  })

  it('replaces placeholders and leaves unknown ones alone', () => {
    expect(translate(CATALOG, 'et', 'common.hello', { name: 'Mari' })).toBe('Tere, Mari!')
    expect(translate(CATALOG, 'en', 'common.hello', { name: 3 })).toBe('Hello, 3!')
    expect(translate(CATALOG, 'en', 'common.hello', {})).toBe('Hello, {name}!')
  })
})

describe('missingKeys', () => {
  it('is empty when both languages have the same keys', () => {
    expect(missingKeys({ et: { a: { k: 'x' } }, en: { a: { k: 'y' } } })).toEqual([])
  })

  it('reports a key that exists only in English', () => {
    expect(missingKeys({ et: { a: { k: 'x' } }, en: { a: { k: 'y', extra: 'z' } } })).toEqual(['et/a: extra'])
  })

  it('reports a key that exists only in Estonian', () => {
    expect(missingKeys({ et: { a: { k: 'x', extra: 'z' } }, en: { a: { k: 'y' } } })).toEqual(['en/a: extra'])
  })

  it('reports every key of an area file that exists for one language only', () => {
    expect(missingKeys({ et: { a: { k: 'x' }, b: { one: '1', two: '2' } }, en: { a: { k: 'y' } } })).toEqual([
      'en/b: one',
      'en/b: two',
    ])
  })
})

describe('current language', () => {
  it('changes the language, locale and texts', () => {
    expect(t('common.nav.dashboard')).toBe('Töölaud')
    setLanguage('en')
    expect(getLanguage()).toBe('en')
    expect(currentLocale()).toBe('en-GB')
    expect(t('common.nav.dashboard')).toBe('Dashboard')
    setLanguage('et')
    expect(currentLocale()).toBe('et-EE')
  })

  it('notifies subscribers until they unsubscribe', () => {
    const listener = vi.fn()
    const unsubscribe = subscribeLanguage(listener)
    setLanguage('en')
    expect(listener).toHaveBeenCalledTimes(1)
    unsubscribe()
    setLanguage('et')
    expect(listener).toHaveBeenCalledTimes(1)
  })
})

describe('number formatting', () => {
  it('formats decimals with a fixed number of digits', () => {
    setLanguage('en')
    expect(formatDecimal(76.44, 1)).toBe('76.4')
    setLanguage('et')
    expect(formatDecimal(76.44, 1)).toBe('76,4')
    expect(formatDecimal(76, 1)).toBe('76,0')
  })

  it('formats integers by locale', () => {
    setLanguage('en')
    expect(formatInteger(12345)).toBe('12,345')
    setLanguage('et')
    expect(formatInteger(12345)).toBe((12345).toLocaleString('et-EE'))
  })

  it('formats free-precision numbers with at most three decimals', () => {
    setLanguage('en')
    expect(formatNumber(77.5)).toBe('77.5')
    expect(formatNumber(80)).toBe('80')
    setLanguage('et')
    expect(formatNumber(77.5)).toBe('77,5')
  })
})
