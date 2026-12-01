export type Language = 'et' | 'en'

export const LANGUAGES: readonly Language[] = ['et', 'en']
export const DEFAULT_LANGUAGE: Language = 'et'
export const LANGUAGE_STORAGE_KEY = 'language'

export type Messages = Record<string, string>
export type Catalog = Record<string, Record<string, Messages>>

export function parseLanguage(stored: string | null): Language {
  if (stored === 'en') return 'en'
  return DEFAULT_LANGUAGE
}

export function localeOf(language: Language): string {
  return language === 'en' ? 'en-GB' : 'et-EE'
}

export function buildCatalog(modules: Record<string, Messages>): Catalog {
  const catalog: Catalog = {}
  for (const [path, messages] of Object.entries(modules)) {
    const match = /\/locales\/([^/]+)\/([^/]+)\.json$/.exec(path)
    if (!match) continue
    const [, language, area] = match
    catalog[language] = catalog[language] ?? {}
    catalog[language][area] = messages
  }
  return catalog
}

export function missingKeys(catalog: Catalog): string[] {
  const result: string[] = []
  const areas = new Set<string>()
  for (const language of LANGUAGES) {
    for (const area of Object.keys(catalog[language] ?? {})) areas.add(area)
  }
  for (const language of LANGUAGES) {
    for (const other of LANGUAGES) {
      if (other === language) continue
      for (const area of areas) {
        const have = catalog[language]?.[area] ?? {}
        const want = catalog[other]?.[area] ?? {}
        for (const key of Object.keys(want)) {
          if (!(key in have)) result.push(`${language}/${area}: ${key}`)
        }
      }
    }
  }
  return result
}

function lookup(catalog: Catalog, language: string, area: string, name: string): string | null {
  const value = catalog[language]?.[area]?.[name]
  return typeof value === 'string' ? value : null
}

export function translate(
  catalog: Catalog,
  language: Language,
  key: string,
  params?: Record<string, string | number>,
): string {
  const dot = key.indexOf('.')
  if (dot < 0) return key
  const area = key.slice(0, dot)
  const name = key.slice(dot + 1)
  const text = lookup(catalog, language, area, name) ?? lookup(catalog, 'en', area, name)
  if (text === null) return key
  if (!params) return text
  return text.replace(/\{(\w+)\}/g, (placeholder, param: string) =>
    param in params ? String(params[param]) : placeholder,
  )
}

const catalog = buildCatalog(
  import.meta.glob<Messages>('../locales/*/*.json', { eager: true, import: 'default' }),
)

function readStoredLanguage(): Language {
  try {
    if (typeof localStorage === 'undefined') return DEFAULT_LANGUAGE
    return parseLanguage(localStorage.getItem(LANGUAGE_STORAGE_KEY))
  } catch {
    return DEFAULT_LANGUAGE
  }
}

function applyDocumentLanguage(language: Language): void {
  try {
    if (typeof document !== 'undefined') document.documentElement.lang = language
  } catch {
    return
  }
}

let current: Language = readStoredLanguage()
const listeners = new Set<() => void>()

applyDocumentLanguage(current)

export function getLanguage(): Language {
  return current
}

export function setLanguage(language: Language): void {
  current = language
  try {
    if (typeof localStorage !== 'undefined') localStorage.setItem(LANGUAGE_STORAGE_KEY, language)
  } catch {
    current = language
  }
  applyDocumentLanguage(language)
  for (const listener of [...listeners]) listener()
}

export function subscribeLanguage(listener: () => void): () => void {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

export function currentLocale(): string {
  return localeOf(current)
}

export function t(key: string, params?: Record<string, string | number>): string {
  return translate(catalog, current, key, params)
}

export function formatInteger(value: number): string {
  return value.toLocaleString(currentLocale())
}

export function formatDecimal(value: number, fractionDigits: number): string {
  return new Intl.NumberFormat(currentLocale(), {
    minimumFractionDigits: fractionDigits,
    maximumFractionDigits: fractionDigits,
  }).format(value)
}

export function formatNumber(value: number): string {
  return value.toLocaleString(currentLocale(), { maximumFractionDigits: 3 })
}
