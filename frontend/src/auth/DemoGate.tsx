import { useEffect, useState } from 'react'
import { Link, Outlet } from 'react-router-dom'
import { Spin } from 'antd'
import { authApi } from '../api/auth'
import { demoTokenStore, onDemoUnauthorized } from '../api/client'
import { LanguageSwitch } from '../components/LanguageSwitch'
import { useLanguage } from '../i18n/LanguageContext'
import { LOGIN_ROUTE } from '../lib/routes'
import '../styles/demo.css'

type GateState = 'loading' | 'ready' | 'failed'

export function DemoGate() {
  const { t } = useLanguage()
  const [state, setState] = useState<GateState>('loading')
  const [generation, setGeneration] = useState(0)

  useEffect(() => {
    let cancelled = false
    authApi
      .demo()
      .then(({ token }) => {
        if (cancelled) return
        demoTokenStore.set(token)
        setState('ready')
      })
      .catch(() => {
        if (cancelled) return
        demoTokenStore.clear()
        setState('failed')
      })
    return () => {
      cancelled = true
    }
  }, [generation])

  useEffect(
    () =>
      onDemoUnauthorized(() => {
        setState('loading')
        setGeneration((current) => current + 1)
      }),
    [],
  )

  if (state === 'loading') {
    return (
      <div className="demo-loading">
        <Spin />
      </div>
    )
  }

  if (state === 'failed') {
    return (
      <div className="demo-unavailable">
        <LanguageSwitch />
        <p>{t('common.demo.unavailable')}</p>
        <Link to={LOGIN_ROUTE}>{t('common.demo.signIn')}</Link>
      </div>
    )
  }

  return <Outlet key={generation} />
}
