import { describe, expect, it } from 'vitest'
import { navKeysFor } from './demo'
import { isPathAllowedFor, landingPathFor, navKeysForRole, roleFrom, showsGivenShares } from './roles'

describe('roleFrom', () => {
  it('keeps a stored viewer', () => {
    expect(roleFrom('VIEWER')).toBe('VIEWER')
  })

  it('treats a missing or unknown stored role as a user', () => {
    expect(roleFrom(null)).toBe('USER')
    expect(roleFrom('')).toBe('USER')
    expect(roleFrom('USER')).toBe('USER')
    expect(roleFrom('DEMO')).toBe('USER')
    expect(roleFrom('ADMIN')).toBe('USER')
    expect(roleFrom('viewer')).toBe('USER')
  })
})

describe('navKeysForRole', () => {
  it('shows a viewer only the shares entry', () => {
    expect(navKeysForRole('VIEWER', false)).toEqual(['/shares'])
  })

  it('shows the owner menu to a user', () => {
    expect(navKeysForRole('USER', false)).toEqual(navKeysFor(false))
  })

  it('shows the demo menu on demo paths whatever the role', () => {
    expect(navKeysForRole('USER', true)).toEqual(navKeysFor(true))
    expect(navKeysForRole('DEMO', true)).toEqual(navKeysFor(true))
    expect(navKeysForRole('VIEWER', true)).toEqual(navKeysFor(true))
  })

  it('shows the owner menu to the demo role outside the demo paths', () => {
    expect(navKeysForRole('DEMO', false)).toEqual(navKeysFor(false))
  })
})

describe('isPathAllowedFor', () => {
  it('lets a viewer reach only the shares page and shared logs', () => {
    expect(isPathAllowedFor('VIEWER', '/shares')).toBe(true)
    expect(isPathAllowedFor('VIEWER', '/shared/7')).toBe(true)
  })

  it('keeps a viewer away from every other page', () => {
    expect(isPathAllowedFor('VIEWER', '/')).toBe(false)
    expect(isPathAllowedFor('VIEWER', '/activities')).toBe(false)
    expect(isPathAllowedFor('VIEWER', '/activities/3')).toBe(false)
    expect(isPathAllowedFor('VIEWER', '/diet')).toBe(false)
    expect(isPathAllowedFor('VIEWER', '/import')).toBe(false)
    expect(isPathAllowedFor('VIEWER', '/sharesx')).toBe(false)
    expect(isPathAllowedFor('VIEWER', '/shared')).toBe(false)
  })

  it('allows everything for the other roles', () => {
    for (const role of ['USER', 'DEMO'] as const) {
      expect(isPathAllowedFor(role, '/')).toBe(true)
      expect(isPathAllowedFor(role, '/activities/3')).toBe(true)
      expect(isPathAllowedFor(role, '/demo/diet')).toBe(true)
      expect(isPathAllowedFor(role, '/shares')).toBe(true)
    }
  })
})

describe('landingPathFor', () => {
  it('sends a viewer to the shares page unless they came from an allowed page', () => {
    expect(landingPathFor('VIEWER', '/')).toBe('/shares')
    expect(landingPathFor('VIEWER', '/activities/3')).toBe('/shares')
    expect(landingPathFor('VIEWER', '/shares')).toBe('/shares')
    expect(landingPathFor('VIEWER', '/shared/7')).toBe('/shared/7')
  })

  it('keeps where the other roles came from', () => {
    expect(landingPathFor('USER', '/')).toBe('/')
    expect(landingPathFor('USER', '/activities/3')).toBe('/activities/3')
    expect(landingPathFor('DEMO', '/demo/diet')).toBe('/demo/diet')
  })
})

describe('showsGivenShares', () => {
  it('hides the sharing form and list from a viewer only', () => {
    expect(showsGivenShares('VIEWER')).toBe(false)
    expect(showsGivenShares('USER')).toBe(true)
    expect(showsGivenShares('DEMO')).toBe(true)
  })
})
