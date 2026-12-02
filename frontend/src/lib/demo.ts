const DEMO_PREFIX = '/demo'

const OWNER_NAV_KEYS: readonly string[] = [
  '/',
  '/activities',
  '/diet',
  '/aerobic',
  '/shares',
  '/import',
  '/garmin',
  '/apple-health',
]

const DEMO_NAV_KEYS: readonly string[] = ['/', '/activities', '/diet', '/aerobic']

export function isDemoPath(pathname: string): boolean {
  return pathname === DEMO_PREFIX || pathname.startsWith(`${DEMO_PREFIX}/`)
}

export function tokenKindFor(pathname: string): 'demo' | 'owner' {
  return isDemoPath(pathname) ? 'demo' : 'owner'
}

export function pathFor(path: string, demo: boolean): string {
  if (!demo) return path
  return path === '/' ? DEMO_PREFIX : `${DEMO_PREFIX}${path}`
}

export function navKeysFor(demo: boolean): readonly string[] {
  return demo ? DEMO_NAV_KEYS : OWNER_NAV_KEYS
}

export function selectedNavKey(pathname: string): string {
  const path = isDemoPath(pathname) ? pathname.slice(DEMO_PREFIX.length) : pathname
  if (path.startsWith('/shares') || path.startsWith('/shared')) return '/shares'
  if (path.startsWith('/activities')) return '/activities'
  if (path.startsWith('/diet')) return '/diet'
  if (path.startsWith('/aerobic')) return '/aerobic'
  if (path.startsWith('/import')) return '/import'
  if (path.startsWith('/garmin')) return '/garmin'
  if (path.startsWith('/apple-health')) return '/apple-health'
  return '/'
}

export function canUploadMedia(editable: boolean, demo: boolean): boolean {
  return editable && !demo
}
