import { beforeEach, describe, expect, it } from 'vitest'
import type { AppleHealthStatusResponse } from '../api/types'
import {
  appleHealthStatusText,
  canRunShortcuts,
  DEFAULT_SHORTCUT_NAME,
  installSteps,
  shortcutInstallUrl,
  shortcutNameFrom,
  syncNowUrl,
} from './appleHealth'
import { setLanguage, t } from './i18n'

const format = (iso: string) => `<${iso}>`

const IPHONE =
  'Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1'
const IPAD =
  'Mozilla/5.0 (iPad; CPU OS 16_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.0 Mobile/15E148 Safari/604.1'
const IPAD_AS_MAC =
  'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15'
const WINDOWS = 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36'
const ANDROID = 'Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Mobile Safari/537.36'

function status(overrides: Partial<AppleHealthStatusResponse>): AppleHealthStatusResponse {
  return { tokenExists: true, tokenCreatedAt: '2026-11-30T09:00:00Z', lastSync: null, ...overrides }
}

describe('syncNowUrl', () => {
  it('opens the Shortcut by its name and hands it the token as text input', () => {
    expect(syncNowUrl('Tracker Health Sync', 'abc-DEF_123')).toBe(
      'shortcuts://run-shortcut?name=Tracker%20Health%20Sync&input=text&text=abc-DEF_123',
    )
    expect(syncNowUrl('Tracker Health Sync Staging', 'abc')).toBe(
      'shortcuts://run-shortcut?name=Tracker%20Health%20Sync%20Staging&input=text&text=abc',
    )
  })

  it('URL-encodes the token', () => {
    expect(syncNowUrl('Tracker Health Sync', 'a b&c=d')).toBe(
      'shortcuts://run-shortcut?name=Tracker%20Health%20Sync&input=text&text=a%20b%26c%3Dd',
    )
  })
})

describe('shortcutNameFrom', () => {
  it('takes the name the site answers with', () => {
    expect(shortcutNameFrom('Tracker Health Sync Staging\n')).toBe('Tracker Health Sync Staging')
    expect(shortcutNameFrom('Tracker Health Sync')).toBe('Tracker Health Sync')
  })

  it('falls back to the default name when the answer is not a name', () => {
    expect(DEFAULT_SHORTCUT_NAME).toBe('Tracker Health Sync')
    expect(shortcutNameFrom('')).toBe(DEFAULT_SHORTCUT_NAME)
    expect(shortcutNameFrom('<!doctype html><html></html>')).toBe(DEFAULT_SHORTCUT_NAME)
    expect(shortcutNameFrom('../secret')).toBe(DEFAULT_SHORTCUT_NAME)
    expect(shortcutNameFrom('a'.repeat(61))).toBe(DEFAULT_SHORTCUT_NAME)
  })
})

describe('shortcutInstallUrl', () => {
  it('points at the signed file named after the Shortcut', () => {
    expect(shortcutInstallUrl('Tracker Health Sync')).toBe('/Tracker%20Health%20Sync.shortcut')
    expect(shortcutInstallUrl('Tracker Health Sync Staging')).toBe('/Tracker%20Health%20Sync%20Staging.shortcut')
  })
})

describe('canRunShortcuts', () => {
  it('is true on an iPhone and an iPad', () => {
    expect(canRunShortcuts(IPHONE, 5)).toBe(true)
    expect(canRunShortcuts(IPAD, 5)).toBe(true)
    expect(canRunShortcuts('Mozilla/5.0 (iPod touch; CPU iPhone OS 15_0 like Mac OS X)', 5)).toBe(true)
  })

  it('is true for an iPad that reports itself as a Mac with a touch screen', () => {
    expect(canRunShortcuts(IPAD_AS_MAC, 5)).toBe(true)
    expect(canRunShortcuts(IPAD_AS_MAC, 2)).toBe(true)
  })

  it('is false on a Mac without a touch screen', () => {
    expect(canRunShortcuts(IPAD_AS_MAC, 0)).toBe(false)
    expect(canRunShortcuts(IPAD_AS_MAC, 1)).toBe(false)
  })

  it('is false on other desktops and on Android', () => {
    expect(canRunShortcuts(WINDOWS, 0)).toBe(false)
    expect(canRunShortcuts(WINDOWS, 10)).toBe(false)
    expect(canRunShortcuts(ANDROID, 5)).toBe(false)
  })
})

const syncedStatus = status({
  lastSync: {
    at: '2026-11-30T10:00:00Z',
    weights: { saved: 2, unchanged: 1, skipped: 0 },
    bodyFat: { saved: 2, unchanged: 0, skipped: 1 },
  },
})

describe('appleHealthStatusText in English', () => {
  beforeEach(() => setLanguage('en'))

  it('says there is no sync yet', () => {
    expect(appleHealthStatusText(status({}), format)).toBe('No sync yet')
  })

  it('shows the time and both sets of counts', () => {
    expect(appleHealthStatusText(syncedStatus, format)).toBe(
      'Last sync: <2026-11-30T10:00:00Z>. Weight: 2 saved, 1 unchanged, 0 skipped. Body fat: 2 saved, 0 unchanged, 1 skipped.',
    )
  })
})

describe('appleHealthStatusText in Estonian', () => {
  beforeEach(() => setLanguage('et'))

  it('says there is no sync yet', () => {
    expect(appleHealthStatusText(status({}), format)).toBe('Sünkroonitud veel pole')
  })

  it('shows the time and both sets of counts with Rasvaprotsent', () => {
    const text = appleHealthStatusText(syncedStatus, format)
    expect(text).toContain('Rasvaprotsent: 2 salvestatud, 0 muutmata, 1 vahele jäetud')
    expect(text).not.toContain('Keharasv')
  })
})

describe('installSteps', () => {
  it('returns five filled-in texts in English', () => {
    setLanguage('en')
    const steps = installSteps()
    expect(steps).toHaveLength(5)
    expect(steps[0]).toContain(t('appleHealth.shortcut.add'))
    expect(steps[3]).toContain(t('appleHealth.syncNow'))
    expect(steps[0]).toBe('On your iPhone, press "Add the Shortcut" below. Safari downloads a file.')
    for (const step of steps) expect(step).not.toContain('{')
  })

  it('returns five filled-in texts in Estonian', () => {
    setLanguage('et')
    const steps = installSteps()
    expect(steps).toHaveLength(5)
    expect(steps[0]).toContain(t('appleHealth.shortcut.add'))
    expect(steps[3]).toContain(t('appleHealth.syncNow'))
    for (const step of steps) expect(step).not.toContain('{')
  })
})
