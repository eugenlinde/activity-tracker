import { useRef, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { Button } from 'antd'
import { DeleteOutlined, DownOutlined, EditOutlined, UpOutlined } from '@ant-design/icons'
import type { ActivityResponse } from '../api/types'
import { ActivityMedia } from './ActivityMedia'
import { ExerciseDetails } from './ExerciseDetails'
import { useLanguage } from '../i18n/LanguageContext'
import { isDemoPath, pathFor } from '../lib/demo'
import { exerciseCount } from '../lib/details'
import { formatDuration } from '../lib/duration'
import { t } from '../lib/i18n'
import { activityLabel, formatDay, formatWeekdayTime } from '../lib/labels'
import { staggerDelay } from '../lib/motion'
import { activityPath } from '../lib/routes'

interface Props {
  activities: ActivityResponse[]
  onEdit?: (activity: ActivityResponse) => void
  onDelete?: (activity: ActivityResponse) => void
  linkWeights?: boolean
}

function summaryOf(activity: ActivityResponse): string {
  const names = (activity.details?.exerciseList ?? []).map((exercise) => exercise.name)
  if (names.length > 0) return names.join(' · ')
  return activity.notes ?? t('workouts.noDetails')
}

function titleOf(activity: ActivityResponse): string {
  const label = activityLabel(activity.activityType)
  return activity.duration === null
    ? label
    : t('workouts.titleWithDuration', { type: label, duration: formatDuration(activity.duration) })
}

export function ActivityList({ activities, onEdit, onDelete, linkWeights }: Props) {
  useLanguage()
  const demo = isDemoPath(useLocation().pathname)
  const [expanded, setExpanded] = useState<ReadonlySet<number>>(new Set())
  const delays = useRef(new Map<number, number>())

  function toggle(id: number) {
    setExpanded((current) => {
      const next = new Set(current)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  if (activities.length === 0) return <div className="empty">{t('workouts.empty')}</div>

  return (
    <div className="stack">
      {activities.map((a, index) => {
        let delay = delays.current.get(a.id)
        if (delay === undefined) {
          delay = staggerDelay(index)
          delays.current.set(a.id, delay)
        }
        const linked = Boolean(linkWeights) && a.activityType === 'WEIGHTS'
        const open = !linked && expanded.has(a.id)
        const rowContent = (
          <>
            <span>
              <span className="workout-day">{formatDay(a.startedAt)}</span>
              <br />
              <span className="workout-weekday">{formatWeekdayTime(a.startedAt)}</span>
            </span>
            <span style={{ minWidth: 0 }}>
              <span className="workout-title">{titleOf(a)}</span>
              <span className="workout-summary">{summaryOf(a)}</span>
            </span>
          </>
        )
        return (
          <article key={a.id} className="workout m-rise m-hover-row" style={{ animationDelay: `${delay}ms` }}>
            <div className="workout-head">
              {linked ? (
                <Link to={pathFor(activityPath(a.id), demo)} className="workout-toggle">
                  {rowContent}
                </Link>
              ) : (
                <button
                  type="button"
                  className="workout-toggle"
                  onClick={() => toggle(a.id)}
                  aria-expanded={open}
                >
                  {rowContent}
                  <span className="muted" aria-hidden="true">
                    {open ? <UpOutlined /> : <DownOutlined />}
                  </span>
                </button>
              )}
              {(onEdit || onDelete) && (
                <div className="workout-actions">
                  {onEdit && (
                    <Button type="text" aria-label={t('workouts.edit')} icon={<EditOutlined />} onClick={() => onEdit(a)} />
                  )}
                  {onDelete && (
                    <Button
                      type="text"
                      danger
                      aria-label={t('workouts.delete')}
                      icon={<DeleteOutlined />}
                      onClick={() => onDelete(a)}
                    />
                  )}
                </div>
              )}
            </div>
            {open && (
              <div className="workout-body m-fade">
                {a.notes && (
                  <div>
                    <h3 className="subhead">{t('workouts.notes')}</h3>
                    {a.notes}
                  </div>
                )}
                <div>
                  <h3 className="subhead">
                    {exerciseCount(a.details) > 0
                      ? t('workouts.exercises.count', { count: exerciseCount(a.details) })
                      : t('workouts.exercises.title')}
                  </h3>
                  <ExerciseDetails details={a.details} />
                </div>
                <div>
                  <h3 className="subhead">{t('workouts.media.title')}</h3>
                  <ActivityMedia activityId={a.id} editable={Boolean(onEdit)} />
                </div>
              </div>
            )}
          </article>
        )
      })}
    </div>
  )
}
