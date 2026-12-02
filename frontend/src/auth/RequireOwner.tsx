import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { isPathAllowedFor } from '../lib/roles'
import { SHARES_ROUTE } from '../lib/routes'
import { useAuth } from './AuthContext'

export function RequireOwner() {
  const { role } = useAuth()
  const location = useLocation()
  if (!isPathAllowedFor(role, location.pathname)) return <Navigate to={SHARES_ROUTE} replace />
  return <Outlet />
}
