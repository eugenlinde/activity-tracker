import { describe, expect, it } from 'vitest'
import { pageNameKey, pageTitle } from './pageTitle'

describe('pageNameKey', () => {
  it('maps owner paths to their menu keys', () => {
    expect(pageNameKey('/')).toBe('common.nav.dashboard')
    expect(pageNameKey('/activities')).toBe('common.nav.workouts')
    expect(pageNameKey('/diet')).toBe('common.nav.diet')
    expect(pageNameKey('/aerobic')).toBe('common.nav.aerobic')
    expect(pageNameKey('/shares')).toBe('common.nav.shares')
    expect(pageNameKey('/import')).toBe('common.nav.import')
    expect(pageNameKey('/garmin')).toBe('common.nav.garmin')
    expect(pageNameKey('/apple-health')).toBe('common.nav.appleHealth')
  })

  it('maps demo paths like the owner paths', () => {
    expect(pageNameKey('/demo')).toBe('common.nav.dashboard')
    expect(pageNameKey('/demo/activities')).toBe('common.nav.workouts')
    expect(pageNameKey('/demo/activities/5')).toBe('common.nav.workouts')
    expect(pageNameKey('/demo/diet')).toBe('common.nav.diet')
    expect(pageNameKey('/demo/aerobic')).toBe('common.nav.aerobic')
  })

  it('uses the menu section for pages without an entry', () => {
    expect(pageNameKey('/activities/5')).toBe('common.nav.workouts')
    expect(pageNameKey('/shared/3')).toBe('common.nav.shares')
  })

  it('has no name for login and falls back to the dashboard for unknown paths', () => {
    expect(pageNameKey('/login')).toBeNull()
    expect(pageNameKey('/nope')).toBe('common.nav.dashboard')
  })
})

describe('pageTitle', () => {
  it('puts the page name before the app name', () => {
    expect(pageTitle('Trennid')).toBe('Trennid · tracker')
    expect(pageTitle('Töölaud')).toBe('Töölaud · tracker')
  })

  it('shows the plain app name without a page name', () => {
    expect(pageTitle(null)).toBe('tracker')
    expect(pageTitle('')).toBe('tracker')
  })
})
