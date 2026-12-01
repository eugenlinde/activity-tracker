import { useCallback, useEffect, useState } from 'react'
import { Button, Popconfirm } from 'antd'
import { DeleteOutlined } from '@ant-design/icons'
import { appleHealthApi } from '../api/appleHealth'
import type { AppleHealthStatusResponse } from '../api/types'
import { ErrorMessage } from '../components/ErrorMessage'
import {
  appleHealthStatusText,
  canRunShortcuts,
  DEFAULT_SHORTCUT_NAME,
  installSteps,
  shortcutInstallUrl,
  shortcutNameFrom,
  syncNowUrl,
} from '../lib/appleHealth'
import { useLanguage } from '../i18n/LanguageContext'
import { formatDateTime } from '../lib/datetime'
import { t } from '../lib/i18n'

export function AppleHealthPage() {
  useLanguage()
  const [status, setStatus] = useState<AppleHealthStatusResponse | null>(null)
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)
  const [shortcutName, setShortcutName] = useState(DEFAULT_SHORTCUT_NAME)

  const reload = useCallback(async () => {
    try {
      setStatus(await appleHealthApi.status())
      setError(null)
    } catch (err) {
      setError(err)
    }
  }, [])

  useEffect(() => {
    void reload()
  }, [reload])

  useEffect(() => {
    appleHealthApi
      .shortcutNameAnswer()
      .then((answer) => setShortcutName(shortcutNameFrom(answer)))
      .catch(() => setShortcutName(DEFAULT_SHORTCUT_NAME))
  }, [])

  async function syncNow() {
    setError(null)
    setBusy(true)
    try {
      const created = await appleHealthApi.createToken()
      setStatus(created.status)
      window.location.assign(syncNowUrl(shortcutName, created.token))
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  async function remove() {
    setError(null)
    setBusy(true)
    try {
      await appleHealthApi.removeToken()
      await reload()
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  const iPhoneOrIPad = canRunShortcuts(navigator.userAgent, navigator.maxTouchPoints)

  return (
    <>
      <header className="page-header">
        <div>
          <div className="page-kicker">{t('appleHealth.kicker')}</div>
          <h1>Apple Health</h1>
        </div>
      </header>
      <ErrorMessage error={error} />

      <section className="panel">
        <div className="panel-head">
          <h2>{t('appleHealth.how.title')}</h2>
        </div>
        <ol>
          {installSteps().map((step, index) => (
            <li key={index}>{step}</li>
          ))}
        </ol>
      </section>

      <section className="panel">
        <div className="panel-head">
          <h2>{t('appleHealth.shortcut.title')}</h2>
        </div>
        <div className="stack">
          <p>
            <a href={shortcutInstallUrl(shortcutName)}>{t('appleHealth.shortcut.add')}</a>
          </p>
          {iPhoneOrIPad ? (
            <div>
              <Button type="primary" onClick={syncNow} loading={busy}>
                {t('appleHealth.syncNow')}
              </Button>
            </div>
          ) : (
            <p>{t('appleHealth.openOnIphone')}</p>
          )}
        </div>
      </section>

      <section className="panel">
        <div className="panel-head">
          <h2>{t('appleHealth.lastSync.title')}</h2>
        </div>
        {status === null ? null : (
          <div className="stack">
            <p>{appleHealthStatusText(status, formatDateTime)}</p>
            {status.tokenExists && (
              <div>
                <Popconfirm
                  title={t('appleHealth.disconnect.confirm', { syncNow: t('appleHealth.syncNow') })}
                  okText={t('appleHealth.disconnect')}
                  okButtonProps={{ danger: true }}
                  onConfirm={remove}
                >
                  <Button danger icon={<DeleteOutlined />} loading={busy}>
                    {t('appleHealth.disconnect')}
                  </Button>
                </Popconfirm>
              </div>
            )}
          </div>
        )}
      </section>
    </>
  )
}
