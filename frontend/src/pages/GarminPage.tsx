import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { Button, Input, Popconfirm } from 'antd'
import { DeleteOutlined, PlusOutlined } from '@ant-design/icons'
import { garminApi } from '../api/garmin'
import type { GarminStatusResponse } from '../api/types'
import { ErrorMessage } from '../components/ErrorMessage'
import { Field } from '../components/Field'
import { useLanguage } from '../i18n/LanguageContext'
import { formatDateTime } from '../lib/datetime'
import { garminStatusText } from '../lib/garmin'
import { t } from '../lib/i18n'
import { staggerDelay } from '../lib/motion'

export function GarminPage() {
  useLanguage()
  const [status, setStatus] = useState<GarminStatusResponse | null>(null)
  const [apiKey, setApiKey] = useState('')
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)

  const reload = useCallback(async () => {
    try {
      setStatus(await garminApi.status())
      setError(null)
    } catch (err) {
      setError(err)
    }
  }, [])

  useEffect(() => {
    void reload()
  }, [reload])

  async function add(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setBusy(true)
    try {
      const added = await garminApi.add({ apiKey })
      setApiKey('')
      setStatus(added)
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
      await garminApi.remove()
      await reload()
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <header className="page-header">
        <div>
          <div className="page-kicker">{t('garmin.kicker')}</div>
          <h1>Garmin</h1>
        </div>
      </header>
      <ErrorMessage error={error} />

      <section className="panel">
        <div className="panel-head">
          <h2>{t('garmin.key.title')}</h2>
        </div>
        {status === null ? null : status.connected ? (
          <div className="stack">
            <p className="m-rise" style={{ animationDelay: `${staggerDelay(0, { baseMs: 200, stepMs: 50, maxMs: 700 })}ms` }}>
              {t('garmin.key.addedOn', {
                date: status.connectedAt ? formatDateTime(status.connectedAt) : '',
              })}
            </p>
            <p className="m-rise" style={{ animationDelay: `${staggerDelay(1, { baseMs: 200, stepMs: 50, maxMs: 700 })}ms` }}>
              {garminStatusText(status, formatDateTime)}
            </p>
            <div className="m-rise" style={{ animationDelay: `${staggerDelay(2, { baseMs: 200, stepMs: 50, maxMs: 700 })}ms` }}>
              <Popconfirm
                title={t('garmin.remove.confirm')}
                okText={t('garmin.remove.ok')}
                okButtonProps={{ danger: true }}
                onConfirm={remove}
              >
                <Button danger icon={<DeleteOutlined />} loading={busy}>
                  {t('garmin.remove.button')}
                </Button>
              </Popconfirm>
            </div>
          </div>
        ) : (
          <form className="stack" onSubmit={add}>
            <p>{t('garmin.instructions')}</p>
            <Field label={t('garmin.key.title')}>
              <Input.Password
                visibilityToggle={false}
                autoComplete="off"
                value={apiKey}
                onChange={(e) => setApiKey(e.target.value)}
                required
              />
            </Field>
            <div>
              <Button type="primary" htmlType="submit" icon={<PlusOutlined />} loading={busy}>
                {t('garmin.add')}
              </Button>
            </div>
          </form>
        )}
      </section>
    </>
  )
}
