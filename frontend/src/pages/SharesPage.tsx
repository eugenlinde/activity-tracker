import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { Alert, App, Button, Input, Typography } from 'antd'
import { PlusOutlined, RightOutlined } from '@ant-design/icons'
import { sharesApi } from '../api/shares'
import type { ShareResponse } from '../api/types'
import { useAuth } from '../auth/AuthContext'
import { ErrorMessage } from '../components/ErrorMessage'
import { Field } from '../components/Field'
import { useLanguage } from '../i18n/LanguageContext'
import { t } from '../lib/i18n'
import { staggerDelay } from '../lib/motion'
import { showsGivenShares } from '../lib/roles'
import { logsCountText, peopleCountText, shareLabel } from '../lib/shares'
import '../styles/people.css'

function initialOf(email: string): string {
  return email.charAt(0).toUpperCase()
}

interface CreatedNotice {
  email: string
  password: string
}

export function SharesPage() {
  useLanguage()
  const { role } = useAuth()
  const showGiven = showsGivenShares(role)
  const { modal } = App.useApp()
  const navigate = useNavigate()
  const [given, setGiven] = useState<ShareResponse[]>([])
  const [received, setReceived] = useState<ShareResponse[]>([])
  const [email, setEmail] = useState('')
  const [name, setName] = useState('')
  const [notice, setNotice] = useState<CreatedNotice | null>(null)
  const [copied, setCopied] = useState(false)
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)

  const reload = useCallback(async () => {
    try {
      if (showGiven) {
        const [g, r] = await Promise.all([sharesApi.given(), sharesApi.received()])
        setGiven(g)
        setReceived(r)
      } else {
        setReceived(await sharesApi.received())
      }
      setError(null)
    } catch (err) {
      setError(err)
    }
  }, [showGiven])

  useEffect(() => {
    void reload()
  }, [reload])

  async function grant(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setBusy(true)
    try {
      const trimmedName = name.trim()
      const created = await sharesApi.grant(trimmedName ? { email, name: trimmedName } : { email })
      setEmail('')
      setName('')
      setCopied(false)
      setNotice(created.password ? { email: created.email, password: created.password } : null)
      await reload()
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  async function copyPassword(password: string) {
    try {
      await navigator.clipboard.writeText(password)
      setCopied(true)
    } catch (err) {
      setError(err)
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

      {notice && (
        <Alert
          type="success"
          showIcon
          closable
          onClose={() => setNotice(null)}
          title={t('shares.created.title', { email: notice.email })}
          description={
            <div className="stack">
              <span>{t('shares.created.text')}</span>
              <div className="row" style={{ alignItems: 'center' }}>
                <Typography.Text code>{notice.password}</Typography.Text>
                <Button size="small" onClick={() => void copyPassword(notice.password)}>
                  {copied ? t('shares.created.copied') : t('shares.created.copy')}
                </Button>
              </div>
            </div>
          }
        />
      )}

      {showGiven && (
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
            <div style={{ flex: '1 1 200px' }}>
              <Field label={t('shares.nameLabel')}>
                <Input
                  placeholder={t('shares.namePlaceholder')}
                  value={name}
                  maxLength={100}
                  onChange={(e) => setName(e.target.value)}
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
                      {initialOf(s.name?.trim() || s.email)}
                    </span>
                    <span className="person-name">{shareLabel(s.email, s.name)}</span>
                  </div>
                  <Button danger onClick={() => revoke(s)}>
                    {t('shares.revoke')}
                  </Button>
                </div>
              ))}
            </div>
          )}
        </section>
      )}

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
