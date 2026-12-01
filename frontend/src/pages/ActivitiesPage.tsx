import { useCallback, useEffect, useState } from 'react'
import { App, Button, Modal } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { activitiesApi } from '../api/activities'
import type { ActivityRequest, ActivityResponse } from '../api/types'
import { ActivityForm } from '../components/ActivityForm'
import { ActivityList } from '../components/ActivityList'
import { ErrorMessage } from '../components/ErrorMessage'
import { useLanguage } from '../i18n/LanguageContext'
import { formatSessionCount } from '../lib/workout'

export function ActivitiesPage() {
  const { t } = useLanguage()
  const { modal } = App.useApp()
  const [activities, setActivities] = useState<ActivityResponse[]>([])
  const [editing, setEditing] = useState<ActivityResponse | null>(null)
  const [creating, setCreating] = useState(false)
  const [error, setError] = useState<unknown>(null)

  const reload = useCallback(async () => {
    try {
      setActivities(await activitiesApi.list())
      setError(null)
    } catch (err) {
      setError(err)
    }
  }, [])

  useEffect(() => {
    void reload()
  }, [reload])

  async function create(body: ActivityRequest) {
    await activitiesApi.create(body)
    setCreating(false)
    await reload()
  }

  async function update(body: ActivityRequest) {
    if (!editing) return
    await activitiesApi.update(editing.id, body)
    setEditing(null)
    await reload()
  }

  function remove(activity: ActivityResponse) {
    modal.confirm({
      title: t('workouts.deleteConfirm'),
      okText: t('workouts.deleteOk'),
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          await activitiesApi.remove(activity.id)
          await reload()
        } catch (err) {
          setError(err)
        }
      },
    })
  }

  function closeForm() {
    setCreating(false)
    setEditing(null)
  }

  const sorted = activities
    .filter((activity) => activity.activityType === 'WEIGHTS')
    .sort((a, b) => b.startedAt.localeCompare(a.startedAt))
  const formOpen = creating || editing !== null

  return (
    <>
      <header className="page-header">
        <div>
          <div className="page-kicker">
            {formatSessionCount(sorted.length)}
          </div>
          <h1>{t('workouts.title')}</h1>
        </div>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreating(true)}>
          {t('workouts.new')}
        </Button>
      </header>
      <ErrorMessage error={error} />
      <ActivityList activities={sorted} onEdit={setEditing} onDelete={remove} linkWeights />
      <Modal
        open={formOpen}
        title={editing ? t('workouts.edit') : t('workouts.new')}
        onCancel={closeForm}
        footer={null}
        destroyOnHidden
        width={640}
      >
        {editing ? (
          <ActivityForm key={editing.id} initial={editing} onSubmit={update} onCancel={closeForm} />
        ) : (
          <ActivityForm key="new" onSubmit={create} onCancel={closeForm} />
        )}
      </Modal>
    </>
  )
}
