import type { Role } from '../api/types'
import { navKeysFor } from './demo'

const VIEWER_NAV_KEYS: readonly string[] = ['/shares']

export function roleFrom(stored: string | null): Role {
  return stored === 'VIEWER' ? 'VIEWER' : 'USER'
}

export function navKeysForRole(role: Role, demo: boolean): readonly string[] {
  if (role === 'VIEWER' && !demo) return VIEWER_NAV_KEYS
  return navKeysFor(demo)
}

export function isPathAllowedFor(role: Role, pathname: string): boolean {
  if (role !== 'VIEWER') return true
  return pathname === '/shares' || pathname.startsWith('/shared/')
}

export function landingPathFor(role: Role, from: string): string {
  if (role !== 'VIEWER') return from
  return isPathAllowedFor(role, from) ? from : '/shares'
}

export function showsGivenShares(role: Role): boolean {
  return role !== 'VIEWER'
}
