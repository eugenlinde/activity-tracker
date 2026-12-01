import { beforeEach, describe, expect, it } from 'vitest'
import { pluralKey, stepsCountText } from './dashboardText'
import { buildCatalog, setLanguage, t, type Messages } from './i18n'

const catalog = buildCatalog(
  import.meta.glob<Messages>('../locales/*/*.json', { eager: true, import: 'default' }),
)

function placeholders(text: string): string[] {
  return [...new Set([...text.matchAll(/\{(\w+)\}/g)].map((match) => match[1]))].sort()
}

beforeEach(() => {
  setLanguage('en')
})

describe('pluralKey', () => {
  it('uses one for exactly 1', () => {
    expect(pluralKey('a.b', 1)).toBe('a.b.one')
  })

  it('uses other for everything else', () => {
    expect(pluralKey('a.b', 0)).toBe('a.b.other')
    expect(pluralKey('a.b', 2)).toBe('a.b.other')
    expect(pluralKey('a.b', 35)).toBe('a.b.other')
  })
})

describe('stepsCountText', () => {
  it('writes English counts', () => {
    expect(stepsCountText(0)).toBe('0 steps')
    expect(stepsCountText(1)).toBe('1 steps')
    expect(stepsCountText(8000)).toBe('8,000 steps')
  })

  it('writes Estonian counts', () => {
    setLanguage('et')
    expect(stepsCountText(1)).toBe('1 samm')
    expect(stepsCountText(2)).toBe('2 sammu')
    expect(stepsCountText(0)).toBe('0 sammu')
  })
})

describe('dashboard area', () => {
  it('exists in both languages', () => {
    expect(catalog.et?.dashboard).toBeDefined()
    expect(catalog.en?.dashboard).toBeDefined()
  })

  it('uses the same placeholders in both languages', () => {
    const en = catalog.en.dashboard
    const et = catalog.et.dashboard
    for (const key of Object.keys(en)) {
      expect(placeholders(et[key] ?? ''), key).toEqual(placeholders(en[key]))
    }
  })
})

describe('delta texts', () => {
  it('writes the weight delta', () => {
    expect(t('dashboard.weight.delta', { delta: '+1.2', date: '3 Sep', count: 5 })).toBe(
      '+1.2 kg since 3 Sep (5 weigh-ins)',
    )
  })

  it('writes the body fat delta', () => {
    expect(t('dashboard.bodyFat.delta', { delta: '−0.4', date: '3 Sep', count: 2 })).toBe(
      '−0.4 % since 3 Sep (2 measurements)',
    )
  })
})
