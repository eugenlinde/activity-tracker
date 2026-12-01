import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { App, Button, Input } from 'antd'
import { PlusOutlined, RightOutlined } from '@ant-design/icons'
import { sharesApi } from '../api/shares'
import type { ShareResponse } from '../api/types'
import { ErrorMessage } from '../components/ErrorMessage'
import { Field } from '../components/Field'
import { useLanguage } from '../i18n/LanguageContext'
import { t } from '../lib/i18n'
import { staggerDelay } from '../lib/motion'
import { logsCountText, peopleCountText } from '../lib/shares'
import '../styles/people.css'

function initialOf(email: string): string {
  return email.charAt(0).toUpperCase()
}

export function SharesPage() {
  useLanguage()
  const { modal } = App.useApp()
  const navigate = useNavigate()
  const [given, setGiven] = useState<ShareResponse[]>([])
  const [received, setReceived] = useState<ShareResponse[]>([])
  const [email, setEmail] = useState('')
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)

  const reload = useCallback(async () => {
    try {
      const [g, r] = await Promise.all([sharesApi.given(), sharesApi.received()])
      setGiven(g)
      setReceived(r)
      setError(null)
    } catch (err) {
      setError(err)
    }
  }, [])

  useEffect(() => {
    void reload()
  }, [reload])

  async function grant(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setBusy(true)
    try {
      await sharesApi.grant({ email })
      setEmail('')
      await reload()
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  function revoke(share: ShareResponse) {
    modal.confirm({
      title: t('shares.revoke.confirm', { email: share.email }),
      okText: t('shares.revoke'),
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          await sharesApi.revoke(share.id)
          await reload()
        } catch (err) {
          setError(err)
        }
      },
    })
  }

  return (
    <>
      <header className="page-header">
        <div>
          <div className="page-kicker">{t('shares.kicker')}</div>
          <h1>{t('shares.title')}</h1>
        </div>
      </header>
      <ErrorMessage error={error} />

      <section className="panel">
        <div className="panel-head">
          <h2>{t('shares.given.title')}</h2>
          <span>{peopleCountText(given.length)}</span>
        </div>
        <form className="row" style={{ alignItems: 'flex-end' }} onSubmit={grant}>
          <div style={{ flex: '1 1 260px' }}>
            <Field label={t('shares.emailLabel')}>
              <Input
                type="email"
                placeholder={t('shares.emailPlaceholder')}
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
              />
            </Field>
          </div>
          <Button type="primary" htmlType="submit" icon={<PlusOutlined />} loading={busy}>
            {t('shares.share')}
          </Button>
        </form>
        {given.length === 0 ? (
          <div className="empty">{t('shares.given.empty')}</div>
        ) : (
          <div className="stack">
            {given.map((s, index) => (
              <div
                key={s.id}
                className="person m-rise m-hover-row"
                style={{ animationDelay: `${staggerDelay(index, { baseMs: 200, stepMs: 50, maxMs: 700 })}ms` }}
              >
                <div className="person-id">
                  <span className="person-avatar person-avatar-given" aria-hidden="true">
                    {initialOf(s.email)}
                  </span>
                  <span className="person-name">{s.email}</span>
                </div>
                <Button danger onClick={() => revoke(s)}>
                  {t('shares.revoke')}
                </Button>
              </div>
            ))}
          </div>
        )}
      </section>

      <section className="panel">
        <div className="panel-head">
          <h2>{t('shares.received.title')}</h2>
          <span>{logsCountText(received.length)}</span>
        </div>
        {received.length === 0 ? (
          <div className="empty">{t('shares.received.empty')}</div>
        ) : (
          <div className="stack">
            {received.map((s, index) => (
              <div
                key={s.id}
                className="person m-rise m-hover-row"
                style={{ animationDelay: `${staggerDelay(index, { baseMs: 200, stepMs: 50, maxMs: 700 })}ms` }}
              >
                <div className="person-id">
                  <span className="person-avatar person-avatar-received" aria-hidden="true">
                    {initialOf(s.email)}
                  </span>
                  <span className="person-name">{s.email}</span>
                </div>
                <Button
                  icon={<RightOutlined />}
                  iconPlacement="end"
                  onClick={() => navigate(`/shared/${s.ownerId}`)}
                >
                  {t('shares.viewLog')}
                </Button>
              </div>
            ))}
          </div>
        )}
      </section>
    </>
  )
}
