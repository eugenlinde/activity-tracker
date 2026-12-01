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
  shortcutInstallUrl,
  shortcutNameFrom,
  syncNowUrl,
} from '../lib/appleHealth'
import { formatDateTime } from '../lib/datetime'

export function AppleHealthPage() {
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
          <div className="page-kicker">Weight and body fat arrive from your iPhone.</div>
          <h1>Apple Health</h1>
        </div>
      </header>
      <ErrorMessage error={error} />

      <section className="panel">
        <div className="panel-head">
          <h2>How it works</h2>
        </div>
        <ol>
          <li>On your iPhone, press "Add the Shortcut" below. Safari downloads a file.</li>
          <li>
            Open the downloaded file (the download arrow in Safari, or the Files app under Downloads). It
            opens in the Shortcuts app: press "Add Shortcut" there.
          </li>
          <li>Come back to this page.</li>
          <li>Press "Sync now". This page hands the Shortcut a fresh sync token each time.</li>
          <li>On the first run, allow reading Health and sending to this app.</li>
        </ol>
      </section>

      <section className="panel">
        <div className="panel-head">
          <h2>Shortcut</h2>
        </div>
        <div className="stack">
          <p>
            <a href={shortcutInstallUrl(shortcutName)}>Add the Shortcut</a>
          </p>
          {iPhoneOrIPad ? (
            <div>
              <Button type="primary" onClick={syncNow} loading={busy}>
                Sync now
              </Button>
            </div>
          ) : (
            <p>Open this page on your iPhone to sync.</p>
          )}
        </div>
      </section>

      <section className="panel">
        <div className="panel-head">
          <h2>Last sync</h2>
        </div>
        {status === null ? null : (
          <div className="stack">
            <p>{appleHealthStatusText(status, formatDateTime)}</p>
            {status.tokenExists && (
              <div>
                <Popconfirm
                  title="Disconnect? The Shortcut stops working until the next Sync now. Data already synced stays."
                  okText="Disconnect"
                  okButtonProps={{ danger: true }}
                  onConfirm={remove}
                >
                  <Button danger icon={<DeleteOutlined />} loading={busy}>
                    Disconnect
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
