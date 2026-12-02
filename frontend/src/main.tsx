import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import { App as AntApp, ConfigProvider } from 'antd'
import '@fontsource-variable/manrope'
import './index.css'
import './styles/motion.css'
import App from './App'
import { AuthProvider } from './auth/AuthContext'
import { LanguageProvider } from './i18n/LanguageContext'
import { sendClientError } from './api/clientErrors'
import { tokenForCurrentPath } from './api/client'
import { createClientErrorReporter, routePatternOf } from './lib/clientErrors'
import { ROUTE_PATTERNS } from './lib/routes'
import { appTheme } from './theme'

const reportClientError = createClientErrorReporter(sendClientError, () => !!tokenForCurrentPath())
const currentRoute = () => routePatternOf(window.location.pathname, ROUTE_PATTERNS)
window.addEventListener('error', (event) => reportClientError(event.error, currentRoute()))
window.addEventListener('unhandledrejection', (event) =>
  reportClientError(event.reason, currentRoute()),
)

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <LanguageProvider>
      <ConfigProvider theme={appTheme}>
        <AntApp>
          <BrowserRouter>
            <AuthProvider>
              <App />
            </AuthProvider>
          </BrowserRouter>
        </AntApp>
      </ConfigProvider>
    </LanguageProvider>
  </StrictMode>,
)
