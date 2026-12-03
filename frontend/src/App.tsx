import { useEffect } from 'react'
import { Navigate, Route, Routes, useLocation } from 'react-router-dom'
import { useLanguage } from './i18n/LanguageContext'
import { pageNameKey, pageTitle } from './lib/pageTitle'
import { DemoGate } from './auth/DemoGate'
import { RequireAuth } from './auth/RequireAuth'
import { RequireOwner } from './auth/RequireOwner'
import { Layout } from './components/Layout'
import {
  ACTIVITIES_ROUTE,
  ACTIVITY_ROUTE,
  AEROBIC_ROUTE,
  APPLE_HEALTH_ROUTE,
  DASHBOARD_ROUTE,
  DEMO_ACTIVITIES_ROUTE,
  DEMO_ACTIVITY_ROUTE,
  DEMO_AEROBIC_ROUTE,
  DEMO_DIET_ROUTE,
  DEMO_FALLBACK_ROUTE,
  DEMO_ROUTE,
  DIET_ROUTE,
  FALLBACK_ROUTE,
  GARMIN_ROUTE,
  IMPORT_ROUTE,
  LOGIN_ROUTE,
  SHARED_ROUTE,
  SHARES_ROUTE,
} from './lib/routes'
import { ActivitiesPage } from './pages/ActivitiesPage'
import { AerobicPage } from './pages/AerobicPage'
import { AppleHealthPage } from './pages/AppleHealthPage'
import { DashboardPage } from './pages/DashboardPage'
import { DietPage } from './pages/DietPage'
import { GarminPage } from './pages/GarminPage'
import { ImportPage } from './pages/ImportPage'
import { LoginPage } from './pages/LoginPage'
import { SharedLogPage } from './pages/SharedLogPage'
import { SharesPage } from './pages/SharesPage'
import { WorkoutPage } from './pages/WorkoutPage'

export default function App() {
  const location = useLocation()
  const { t, language } = useLanguage()

  useEffect(() => {
    const key = pageNameKey(location.pathname)
    document.title = pageTitle(key ? t(key) : null)
  }, [location.pathname, language, t])

  return (
    <Routes>
      <Route path={LOGIN_ROUTE} element={<LoginPage />} />
      <Route element={<DemoGate />}>
        <Route element={<Layout />}>
          <Route path={DEMO_ROUTE} element={<DashboardPage />} />
          <Route path={DEMO_ACTIVITIES_ROUTE} element={<ActivitiesPage />} />
          <Route path={DEMO_ACTIVITY_ROUTE} element={<WorkoutPage />} />
          <Route path={DEMO_AEROBIC_ROUTE} element={<AerobicPage />} />
          <Route path={DEMO_DIET_ROUTE} element={<DietPage />} />
          <Route path={DEMO_FALLBACK_ROUTE} element={<Navigate to={DEMO_ROUTE} replace />} />
        </Route>
      </Route>
      <Route element={<RequireAuth />}>
        <Route element={<Layout />}>
          <Route path={SHARES_ROUTE} element={<SharesPage />} />
          <Route path={SHARED_ROUTE} element={<SharedLogPage />} />
          <Route element={<RequireOwner />}>
            <Route path={DASHBOARD_ROUTE} element={<DashboardPage />} />
            <Route path={ACTIVITIES_ROUTE} element={<ActivitiesPage />} />
            <Route path={DIET_ROUTE} element={<DietPage />} />
            <Route path={AEROBIC_ROUTE} element={<AerobicPage />} />
            <Route path={IMPORT_ROUTE} element={<ImportPage />} />
            <Route path={GARMIN_ROUTE} element={<GarminPage />} />
            <Route path={APPLE_HEALTH_ROUTE} element={<AppleHealthPage />} />
            <Route path={ACTIVITY_ROUTE} element={<WorkoutPage />} />
            <Route path={FALLBACK_ROUTE} element={<Navigate to={DASHBOARD_ROUTE} replace />} />
          </Route>
        </Route>
      </Route>
    </Routes>
  )
}
