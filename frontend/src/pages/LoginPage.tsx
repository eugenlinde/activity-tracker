import { useState, type FormEvent } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { Button, Input } from 'antd'
import { authApi } from '../api/auth'
import { useAuth } from '../auth/AuthContext'
import { ErrorMessage } from '../components/ErrorMessage'
import { Field } from '../components/Field'
import { LanguageSwitch } from '../components/LanguageSwitch'
import { useLanguage } from '../i18n/LanguageContext'
import { loginGridCells } from '../lib/loginGrid'
import { landingPathFor } from '../lib/roles'
import { DEMO_ROUTE } from '../lib/routes'
import '../styles/login.css'

const GRID_CELLS = loginGridCells()

export function LoginPage() {
  const { login } = useAuth()
  const { t } = useLanguage()
  const navigate = useNavigate()
  const location = useLocation()
  const from = (location.state as { from?: { pathname: string } } | null)?.from?.pathname ?? '/'

  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)
  const [failures, setFailures] = useState(0)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setBusy(true)
    try {
      const { token, role } = await authApi.login({ email, password })
      login(token, role)
      navigate(landingPathFor(role, from), { replace: true })
    } catch (err) {
      setError(err)
      setFailures((n) => n + 1)
    } finally {
      setBusy(false)
    }
  }

  const formClass =
    'login-form' + (failures > 0 ? (failures % 2 === 1 ? ' login-shake-a' : ' login-shake-b') : '')

  return (
    <div className="login-page">
      <div className="login-visual">
        <div className="login-grid" aria-hidden="true">
          {GRID_CELLS.map((c) => (
            <div key={c.week * 7 + c.day} className="login-cell" style={{ animationDelay: c.enterDelayMs + 'ms' }}>
              <div className="login-cell-glow" style={{ background: c.color, animationDelay: c.glowDelayMs + 'ms' }} />
            </div>
          ))}
        </div>
        <div className="login-tagline">
          <h2>{t('login.tagline.title')}</h2>
          <div className="login-tagline-sub">{t('login.tagline.sub')}</div>
        </div>
      </div>
      <div className="login-main">
      <div className="login-language">
        <LanguageSwitch />
      </div>
      <form className={formClass} onSubmit={onSubmit}>
        <div className="logo" style={{ padding: 0 }}>
          <span className="logo-dot" />
          tracker
        </div>
        <div>
          <h1 className="login-title">{t('login.signIn')}</h1>
          <div className="login-subtitle">{t('login.subtitle.login')}</div>
        </div>
        <Field label={t('login.email')}>
          <Input
            size="large"
            type="email"
            autoComplete="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
          />
        </Field>
        <Field label={t('login.password')}>
          <Input.Password
            size="large"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
        </Field>
        {error != null && (
          <div className="login-error">
            <ErrorMessage error={error} />
          </div>
        )}
        <Button type="primary" htmlType="submit" loading={busy} size="large" block>
          {t('login.signIn')}
        </Button>
        <Link to={DEMO_ROUTE}>{t('login.tryDemo')}</Link>
      </form>
      </div>
    </div>
  )
}
