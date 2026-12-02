import { useCallback, useEffect, useState, type ChangeEvent } from 'react'
import { useLocation } from 'react-router-dom'
import { App, Button } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { mediaApi } from '../api/media'
import type { MediaResponse } from '../api/types'
import { useLanguage } from '../i18n/LanguageContext'
import { canUploadMedia, isDemoPath } from '../lib/demo'
import { ErrorMessage } from './ErrorMessage'
import { MediaThumbnail } from './MediaThumbnail'

interface Props {
  activityId: number
  editable: boolean
}

export function ActivityMedia({ activityId, editable }: Props) {
  const { t } = useLanguage()
  const { modal } = App.useApp()
  const uploadAllowed = canUploadMedia(editable, isDemoPath(useLocation().pathname))
  const [media, setMedia] = useState<MediaResponse[]>([])
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)

  const reload = useCallback(async () => {
    try {
      setMedia(await mediaApi.list(activityId))
      setError(null)
    } catch (err) {
      setError(err)
    }
  }, [activityId])

  useEffect(() => {
    void reload()
  }, [reload])

  async function upload(e: ChangeEvent<HTMLInputElement>) {
    const input = e.currentTarget
    const file = input.files?.[0]
    if (!file) return
    setBusy(true)
    try {
      await mediaApi.upload(activityId, file)
      await reload()
    } catch (err) {
      setError(err)
    } finally {
      input.value = ''
      setBusy(false)
    }
  }

  function remove(id: number) {
    modal.confirm({
      title: t('workouts.media.deleteConfirm'),
      okText: t('workouts.deleteOk'),
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          await mediaApi.remove(id)
          await reload()
        } catch (err) {
          setError(err)
        }
      },
    })
  }

  return (
    <div className="stack">
      <div className="row">
        {media.map((m) => (
          <div key={m.id} className="media-item">
            <MediaThumbnail mediaId={m.id} />
            {editable && (
              <Button type="link" size="small" danger onClick={() => remove(m.id)}>
                {t('workouts.media.remove')}
              </Button>
            )}
          </div>
        ))}
        {uploadAllowed && (
          <label className="upload">
            <PlusOutlined aria-hidden="true" />
            {busy ? t('workouts.media.uploading') : t('workouts.media.add')}
            <input type="file" accept="image/jpeg" onChange={upload} disabled={busy} hidden />
          </label>
        )}
        {!uploadAllowed && media.length === 0 && <span className="muted">{t('workouts.media.empty')}</span>}
      </div>
      <ErrorMessage error={error} />
    </div>
  )
}
