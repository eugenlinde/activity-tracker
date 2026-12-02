import { describe, expect, it } from 'vitest'
import { canUploadMedia, isDemoPath, navKeysFor, pathFor, selectedNavKey, tokenKindFor } from './demo'

describe('isDemoPath', () => {
  it('is true for the demo paths', () => {
    for (const path of ['/demo', '/demo/', '/demo/activities', '/demo/activities/5']) {
      expect(isDemoPath(path)).toBe(true)
    }
  })

  it('is false for everything else', () => {
    for (const path of ['/', '/login', '/activities', '/demonstration']) {
      expect(isDemoPath(path)).toBe(false)
    }
  })
})

describe('tokenKindFor', () => {
  it('uses the demo token on demo paths', () => {
    for (const path of ['/demo', '/demo/', '/demo/activities/5', '/demo/aerobic']) {
      expect(tokenKindFor(path)).toBe('demo')
    }
  })

  it('uses the owner token everywhere else', () => {
    for (const path of ['/', '/login', '/shares', '/demonstration']) {
      expect(tokenKindFor(path)).toBe('owner')
    }
  })
})

describe('pathFor', () => {
  it('moves paths under /demo when demo is true', () => {
    expect(pathFor('/', true)).toBe('/demo')
    expect(pathFor('/activities', true)).toBe('/demo/activities')
    expect(pathFor('/activities/5', true)).toBe('/demo/activities/5')
    expect(pathFor('/aerobic', true)).toBe('/demo/aerobic')
    expect(pathFor('/diet', true)).toBe('/demo/diet')
  })

  it('leaves paths unchanged when demo is false', () => {
    for (const path of ['/', '/activities', '/activities/5', '/aerobic', '/diet']) {
      expect(pathFor(path, false)).toBe(path)
    }
  })
})

describe('navKeysFor', () => {
  it('gives the owner all eight keys', () => {
    expect(navKeysFor(false)).toEqual([
      '/',
      '/activities',
      '/diet',
      '/aerobic',
      '/shares',
      '/import',
      '/garmin',
      '/apple-health',
    ])
  })

  it('gives the demo only its four keys, in order', () => {
    expect(navKeysFor(true)).toEqual(['/', '/activities', '/diet', '/aerobic'])
    for (const hidden of ['/shares', '/import', '/garmin', '/apple-health']) {
      expect(navKeysFor(true)).not.toContain(hidden)
    }
  })
})

describe('selectedNavKey', () => {
  it('ignores the demo prefix', () => {
    expect(selectedNavKey('/demo')).toBe('/')
    expect(selectedNavKey('/demo/')).toBe('/')
    expect(selectedNavKey('/demo/activities/5')).toBe('/activities')
    expect(selectedNavKey('/demo/diet')).toBe('/diet')
    expect(selectedNavKey('/demo/aerobic')).toBe('/aerobic')
  })

  it('keeps the owner paths as before', () => {
    expect(selectedNavKey('/')).toBe('/')
    expect(selectedNavKey('/shared/3')).toBe('/shares')
    expect(selectedNavKey('/shares')).toBe('/shares')
    expect(selectedNavKey('/activities/5')).toBe('/activities')
    expect(selectedNavKey('/diet')).toBe('/diet')
    expect(selectedNavKey('/aerobic')).toBe('/aerobic')
    expect(selectedNavKey('/import')).toBe('/import')
    expect(selectedNavKey('/garmin')).toBe('/garmin')
    expect(selectedNavKey('/apple-health')).toBe('/apple-health')
  })
})

describe('canUploadMedia', () => {
  it('is true only when editable and not demo', () => {
    expect(canUploadMedia(true, false)).toBe(true)
    expect(canUploadMedia(true, true)).toBe(false)
    expect(canUploadMedia(false, false)).toBe(false)
    expect(canUploadMedia(false, true)).toBe(false)
  })
})
