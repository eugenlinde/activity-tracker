import { selectedNavKey } from './demo'
import { LOGIN_ROUTE } from './routes'

export const APP_NAME = 'tracker'

const NAV_TEXT_KEYS: Record<string, string> = {
  '/': 'common.nav.dashboard',
  '/activities': 'common.nav.workouts',
  '/diet': 'common.nav.diet',
  '/aerobic': 'common.nav.aerobic',
  '/shares': 'common.nav.shares',
  '/import': 'common.nav.import',
  '/garmin': 'common.nav.garmin',
  '/apple-health': 'common.nav.appleHealth',
}

export function pageNameKey(pathname: string): string | null {
  if (pathname === LOGIN_ROUTE) return null
  return NAV_TEXT_KEYS[selectedNavKey(pathname)] ?? null
}

export function pageTitle(pageName: string | null): string {
  if (!pageName) return APP_NAME
  return `${pageName} · ${APP_NAME}`
}
