export const LOGIN_ROUTE = '/login'
export const DASHBOARD_ROUTE = '/'
export const ACTIVITIES_ROUTE = '/activities'
export const DIET_ROUTE = '/diet'
export const AEROBIC_ROUTE = '/aerobic'
export const SHARES_ROUTE = '/shares'
export const IMPORT_ROUTE = '/import'
export const GARMIN_ROUTE = '/garmin'
export const APPLE_HEALTH_ROUTE = '/apple-health'
export const SHARED_ROUTE = '/shared/:ownerId'
export const ACTIVITY_ROUTE = '/activities/:id'
export const FALLBACK_ROUTE = '*'

export function activityPath(id: number): string {
  return `/activities/${id}`
}

export const ROUTE_PATTERNS: readonly string[] = [
  LOGIN_ROUTE,
  DASHBOARD_ROUTE,
  ACTIVITIES_ROUTE,
  DIET_ROUTE,
  AEROBIC_ROUTE,
  SHARES_ROUTE,
  IMPORT_ROUTE,
  GARMIN_ROUTE,
  APPLE_HEALTH_ROUTE,
  SHARED_ROUTE,
  ACTIVITY_ROUTE,
  FALLBACK_ROUTE,
]
