import { useCallback, useEffect, useState } from 'react'
import { Button, Input, Popconfirm } from 'antd'
import { DeleteOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons'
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
  const [newToken, setNewToken] = useState<string | null>(null)
  const [copied, setCopied] = useState(false)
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

  async function createOrReplace() {
    setError(null)
    setBusy(true)
    try {
      const created = await appleHealthApi.createToken()
      setNewToken(created.token)
      setCopied(false)
      setStatus(created.status)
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
      setNewToken(null)
      setCopied(false)
      await reload()
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  async function copy() {
    if (newToken === null) return
    try {
      await navigator.clipboard.writeText(newToken)
      setCopied(true)
    } catch (err) {
      setError(err)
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
          <li>Create the sync token below and copy it.</li>
          <li>On your iPhone, press "Add the Shortcut" below and add it to the Shortcuts app.</li>
          <li>It asks for the sync token: paste it.</li>
          <li>On the first run, allow reading Health and sending to this app.</li>
          <li>Press "Sync now".</li>
        </ol>
      </section>

      <section className="panel">
        <div className="panel-head">
          <h2>Sync token</h2>
        </div>
        {status === null ? null : status.tokenExists ? (
          <div className="stack">
            <p>
              Sync token created on {status.tokenCreatedAt ? formatDateTime(status.tokenCreatedAt) : ''}.
            </p>
            {newToken !== null && (
              <div className="stack">
                <Input readOnly value={newToken} aria-label="Sync token" />
                <div>
                  <Button onClick={copy}>{copied ? 'Copied' : 'Copy'}</Button>
                </div>
                <p>This is the only time the token is shown. Copy it now.</p>
              </div>
            )}
            <div>
              <Popconfirm
                title="Replace the sync token? The old one stops working at once."
                okText="Replace"
                onConfirm={createOrReplace}
              >
                <Button icon={<ReloadOutlined />} loading={busy}>
                  Replace token
                </Button>
              </Popconfirm>{' '}
              <Popconfirm
                title="Remove the sync token? Data already synced stays."
                okText="Remove"
                okButtonProps={{ danger: true }}
                onConfirm={remove}
              >
                <Button danger icon={<DeleteOutlined />} loading={busy}>
                  Remove token
                </Button>
              </Popconfirm>
            </div>
          </div>
        ) : (
          <div className="stack">
            <p>
              Create a sync token for the Shortcut. It can only send weight and body fat to this app; it
              cannot read anything.
            </p>
            <div>
              <Button type="primary" icon={<PlusOutlined />} onClick={createOrReplace} loading={busy}>
                Create token
              </Button>
            </div>
          </div>
        )}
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
              <Button type="primary" href={syncNowUrl(shortcutName)}>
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
        {status === null ? null : <p>{appleHealthStatusText(status, formatDateTime)}</p>}
      </section>
    </>
  )
}
