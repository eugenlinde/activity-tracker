import { useState, type FormEvent } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { Button, Input } from 'antd'
import { authApi } from '../api/auth'
import { useAuth } from '../auth/AuthContext'
import { ErrorMessage } from '../components/ErrorMessage'
import { Field } from '../components/Field'

import { loginGridCells } from '../lib/loginGrid'
import '../styles/login.css'

type Mode = 'login' | 'signup'

const GRID_CELLS = loginGridCells()

export function LoginPage() {
  const { login } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const from = (location.state as { from?: { pathname: string } } | null)?.from?.pathname ?? '/'

  const [mode, setMode] = useState<Mode>('login')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [firstName, setFirstName] = useState('')
  const [lastName, setLastName] = useState('')
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)
  const [failures, setFailures] = useState(0)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setBusy(true)
    try {
      if (mode === 'signup') {
        await authApi.signup({ email, password, firstName, lastName })
      }
      const { token } = await authApi.login({ email, password })
      login(token)
      navigate(from, { replace: true })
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
          <h2>Your training, quietly kept.</h2>
          <div className="login-tagline-sub">
            Workouts, aerobic, diet and body metrics in one log — seen only by the people you choose.
          </div>
        </div>
      </div>
      <div className="login-main">
      <form className={formClass} onSubmit={onSubmit}>
        <div className="logo" style={{ padding: 0 }}>
          <span className="logo-dot" />
          tracker
        </div>
        <div>
          <h1 className="login-title">{mode === 'login' ? 'Sign in' : 'Create account'}</h1>
          <div className="login-subtitle">
            {mode === 'login'
              ? 'Pick up where you left off.'
              : 'Takes a minute. Your log stays private until you share it.'}
          </div>
        </div>
        {mode === 'signup' && (
          <div className="form-grid">
            <Field label="First name">
              <Input size="large" value={firstName} onChange={(e) => setFirstName(e.target.value)} required minLength={2} />
            </Field>
            <Field label="Last name">
              <Input size="large" value={lastName} onChange={(e) => setLastName(e.target.value)} required minLength={2} />
            </Field>
          </div>
        )}
        <Field label="Email">
          <Input
            size="large"
            type="email"
            autoComplete="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
          />
        </Field>
        <Field label="Password">
          <Input.Password
            size="large"
            autoComplete={mode === 'signup' ? 'new-password' : 'current-password'}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            minLength={mode === 'signup' ? 8 : undefined}
          />
        </Field>
        {error != null && (
          <div className="login-error">
            <ErrorMessage error={error} />
          </div>
        )}
        <Button type="primary" htmlType="submit" loading={busy} size="large" block>
          {mode === 'login' ? 'Sign in' : 'Create account'}
        </Button>
        <div className="login-switch">
          {mode === 'login' ? 'No account yet? ' : 'Already registered? '}
          <Button type="link" htmlType="button" onClick={() => setMode(mode === 'login' ? 'signup' : 'login')}>
            {mode === 'login' ? 'Create one' : 'Sign in'}
          </Button>
        </div>
      </form>
      </div>
    </div>
  )
}
